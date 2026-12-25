package app

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"slices"
	"time"

	"anysub/core"
	"anysub/core/probe"
)

const (
	defaultTestURL     = "https://www.gstatic.com/generate_204"
	defaultTestTimeout = 5 * time.Second
	sessionStopTimeout = 10 * time.Second
)

// TestOptions sets how latency is measured.
type TestOptions struct {
	URL     string        // empty = https://www.gstatic.com/generate_204
	Timeout time.Duration // zero = 5s
	// OnResult, if set, is called once per outbound: for a refused one as soon
	// as it is known, for a measured one as its request ends. The calls may be
	// concurrent.
	OnResult func(TestResult)
}

// TestResult is the latency of one outbound, or why there is none.
type TestResult struct {
	Tag     string
	Latency time.Duration
	Err     error
}

// Test measures the latency of every outbound of the config of a stored build,
// generated with the saved selection. Nothing is written. The results are in
// config order; an outbound that fails has its own error in its result. The
// warnings are returned also together with an error.
func (a *App) Test(ctx context.Context, build string, opts TestOptions) ([]TestResult, []core.Warning, error) {
	if opts.URL == "" {
		opts.URL = defaultTestURL
	}
	if opts.Timeout == 0 {
		opts.Timeout = defaultTestTimeout
	}
	// The error does not repeat the URL, which may hold a secret.
	if parsed, err := url.Parse(opts.URL); err != nil || parsed.Host == "" ||
		parsed.Scheme != "http" && parsed.Scheme != "https" {
		return nil, nil, errors.New("the test URL must be an http or https URL")
	}
	_, spec, err := a.build(build)
	if err != nil {
		return nil, nil, err
	}
	target, err := a.target(spec)
	if err != nil {
		return nil, nil, err
	}
	engine, err := a.requireEngine(target)
	if err != nil {
		return nil, nil, err
	}
	outcome, err := a.RunBuild(ctx, build, "", true)
	if err != nil {
		return nil, outcome.Warnings, err
	}
	results, err := testConfig(ctx, engine, outcome.Output, opts)
	return results, outcome.Warnings, err
}

// latencyTest is one test of a finished config.
type latencyTest struct {
	engine Engine
	config []byte
	tags   []string // in dependency order
	ports  map[string]uint16
}

func testConfig(ctx context.Context, engine Engine, config []byte, opts TestOptions) ([]TestResult, error) {
	tags, err := probe.Tags(engine.Target(), config)
	if err != nil {
		return nil, err
	}
	if len(tags) == 0 {
		return nil, errors.New("the config has no outbounds to test")
	}
	t := &latencyTest{engine: engine, config: config, tags: tags}
	if err := t.pickPorts(); err != nil {
		return nil, err
	}
	excluded, refused, err := t.refused(ctx)
	if err != nil {
		return nil, err
	}

	order, err := probe.ConfigOrder(engine.Target(), config)
	if err != nil {
		return nil, err
	}
	if opts.OnResult != nil {
		for _, tag := range order {
			if reason := refused[tag]; reason != nil {
				opts.OnResult(TestResult{Tag: tag, Err: reason})
			}
		}
	}

	remaining := t.remaining(excluded)
	measured := map[string]Measurement{}
	if len(remaining) > 0 {
		measurements, err := t.measure(ctx, excluded, remaining, opts)
		if err != nil {
			return nil, err
		}
		for i, tag := range remaining {
			measured[tag] = measurements[i]
		}
	}

	results := make([]TestResult, 0, len(order))
	for _, tag := range order {
		result := TestResult{Tag: tag, Err: refused[tag]}
		if result.Err == nil {
			result.Latency, result.Err = measured[tag].Latency, measured[tag].Err
		}
		results = append(results, result)
	}
	return results, nil
}

func (t *latencyTest) pickPorts() error {
	ports, err := freePorts(len(t.tags))
	if err != nil {
		return err
	}
	t.ports = make(map[string]uint16, len(ports))
	for i, tag := range t.tags {
		t.ports[tag] = ports[i]
	}
	return nil
}

// remaining returns the tags that are not excluded, in dependency order.
func (t *latencyTest) remaining(excluded []string) []string {
	return slices.DeleteFunc(slices.Clone(t.tags), func(tag string) bool {
		return slices.Contains(excluded, tag)
	})
}

// probeConfig builds the probe config without the excluded tags.
func (t *latencyTest) probeConfig(excluded []string) ([]byte, error) {
	pruned, removed, err := probe.Prune(t.engine.Target(), t.config, excluded)
	if err != nil {
		return nil, err
	}
	var inbounds []probe.Inbound
	for _, tag := range t.remaining(removed) {
		inbounds = append(inbounds, probe.Inbound{Tag: tag, Port: t.ports[tag]})
	}
	return probe.Build(t.engine.Target(), pruned, inbounds)
}

// check validates the probe config without the excluded tags. refusal is the
// error of the proxy core; err is any other failure.
func (t *latencyTest) check(ctx context.Context, excluded []string) (refusal, err error) {
	config, err := t.probeConfig(excluded)
	if err != nil {
		return nil, err
	}
	refusal = t.engine.Validate(ctx, config)
	return refusal, ctx.Err()
}

// refused finds the outbounds that the proxy core does not accept. excluded
// holds them and everything that goes with them; reasons says why each is out.
func (t *latencyTest) refused(ctx context.Context) (excluded []string, reasons map[string]error, err error) {
	reasons = map[string]error{}
	baseChecked := false
	for {
		refusal, err := t.check(ctx, excluded)
		if err != nil {
			return nil, nil, err
		}
		if refusal == nil {
			return excluded, reasons, nil
		}
		// Without any tested outbound the config must pass, or no outbound is
		// to blame.
		if !baseChecked {
			baseRefusal, err := t.check(ctx, t.tags)
			if err != nil {
				return nil, nil, err
			}
			if baseRefusal != nil {
				return nil, nil, fmt.Errorf("the probe config is not valid: %w", baseRefusal)
			}
			baseChecked = true
		}

		// The config passes without all of left[low:] and fails without all of
		// left[high:].
		//
		// INV APP-7: in dependency order nothing before an outbound depends on
		// it, so the last of the shortest failing prefix is the culprit.
		left := t.remaining(excluded)
		low, high := 0, len(left)
		for high-low > 1 {
			middle := (low + high) / 2
			found, err := t.check(ctx, slices.Concat(excluded, left[middle:]))
			if err != nil {
				return nil, nil, err
			}
			if found == nil {
				low = middle
			} else {
				high, refusal = middle, found
			}
		}
		if high == 0 {
			// Nothing is left to exclude.
			return nil, nil, fmt.Errorf("the probe config is not valid: %w", refusal)
		}
		culprit := left[high-1]

		// Together with the earlier ones: a group may lose its last member now.
		_, removed, err := probe.Prune(t.engine.Target(), t.config, append(slices.Clone(excluded), culprit))
		if err != nil {
			return nil, nil, err
		}
		for _, tag := range removed {
			switch {
			case slices.Contains(excluded, tag):
			case tag == culprit:
				reasons[tag] = refusal
			default:
				reasons[tag] = fmt.Errorf("depends on %q", culprit)
			}
		}
		excluded = removed
	}
}

// measure runs the probe config and measures the remaining tags. A session that
// is over before it is ready gets one more start with new ports.
func (t *latencyTest) measure(ctx context.Context, excluded, remaining []string, opts TestOptions) ([]Measurement, error) {
	measurements, err := t.session(ctx, excluded, remaining, opts)
	var ended *sessionEnded
	if !errors.As(err, &ended) || ctx.Err() != nil {
		return measurements, err
	}
	// Another process may have taken a port in between.
	if err := t.pickPorts(); err != nil {
		return nil, err
	}
	return t.session(ctx, excluded, remaining, opts)
}

// session starts the probe config, measures and stops it.
//
// INV APP-8: a started session is stopped on every return path.
func (t *latencyTest) session(ctx context.Context, excluded, remaining []string, opts TestOptions) (measurements []Measurement, err error) {
	config, err := t.probeConfig(excluded)
	if err != nil {
		return nil, err
	}
	session, err := t.engine.Start(ctx, config)
	if err != nil {
		return nil, err
	}
	defer func() {
		// The session is stopped also when ctx has ended.
		stopCtx, cancel := context.WithTimeout(context.Background(), sessionStopTimeout)
		defer cancel()
		if stopErr := session.Stop(stopCtx); stopErr != nil && err == nil {
			err = stopErr
		}
	}()

	ports := make([]uint16, len(remaining))
	for i, tag := range remaining {
		ports[i] = t.ports[tag]
	}
	if err := waitReady(ctx, session, ports); err != nil {
		return nil, err
	}
	var done func(int, Measurement)
	if opts.OnResult != nil {
		done = func(i int, m Measurement) {
			// A cancelled request says nothing about its outbound.
			if ctx.Err() == nil {
				opts.OnResult(TestResult{Tag: remaining[i], Latency: m.Latency, Err: m.Err})
			}
		}
	}
	measurements = Measure(ctx, ports, opts.URL, opts.Timeout, done)
	return measurements, ctx.Err()
}
