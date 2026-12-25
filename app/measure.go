package app

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"sync"
	"time"
)

// maxRequests is how many latency requests run at once.
const maxRequests = 10

// Measurement is the outcome of one latency request.
type Measurement struct {
	Latency time.Duration
	Err     error
}

// Measure requests url through the HTTP proxy on each loopback port and times
// the whole request, connection setup included. The results are in the order of
// the ports. A request succeeds on a status 200-299. done, if not nil, is called
// as each request ends, with the index of its port; the calls may be concurrent.
func Measure(ctx context.Context, ports []uint16, url string, timeout time.Duration,
	done func(index int, m Measurement)) []Measurement {
	results := make([]Measurement, len(ports))
	slots := make(chan struct{}, maxRequests)
	var group sync.WaitGroup
	for i, port := range ports {
		slots <- struct{}{}
		group.Go(func() {
			defer func() { <-slots }()
			results[i] = measure(ctx, port, url, timeout)
			if done != nil {
				done(i, results[i])
			}
		})
	}
	group.Wait()
	return results
}

func measure(ctx context.Context, port uint16, target string, timeout time.Duration) Measurement {
	// The proxy is set explicitly, so the environment has no say.
	transport := &http.Transport{
		Proxy:             http.ProxyURL(&url.URL{Scheme: "http", Host: net.JoinHostPort(loopback, strconv.Itoa(int(port)))}),
		DisableKeepAlives: true,
	}
	defer transport.CloseIdleConnections()
	client := &http.Client{
		Transport: transport,
		Timeout:   timeout,
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
	if err != nil {
		return Measurement{Err: withoutURL(err)}
	}
	start := time.Now()
	response, err := client.Do(request)
	latency := time.Since(start)
	if err != nil {
		return Measurement{Err: withoutURL(err)}
	}
	// Only the status matters; the body is not read.
	response.Body.Close()
	if response.StatusCode < 200 || response.StatusCode > 299 {
		return Measurement{Err: fmt.Errorf("HTTP status %d", response.StatusCode)}
	}
	return Measurement{Latency: latency}
}

// withoutURL drops the URL from an error of package net/http: a URL may hold a
// secret.
func withoutURL(err error) error {
	var urlError *url.Error
	if errors.As(err, &urlError) {
		return urlError.Err
	}
	return err
}
