package dns

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/netip"
	"net/url"

	"anysub/app"
	"anysub/core"
)

const (
	typeA    = 1
	typeAAAA = 28

	// Status values of a DNS answer.
	statusOK         = 0
	statusNameAbsent = 3

	// maxAnswer bounds the size of a response.
	maxAnswer = 64 << 10
)

// Resolver looks up addresses with DNS over HTTPS through JSON API endpoints.
// It is safe for concurrent use.
type Resolver struct {
	settings app.DNSSettings
	client   *http.Client
}

var _ core.Resolver = (*Resolver)(nil)

// New returns a resolver.
func New(settings app.DNSSettings) *Resolver {
	return &Resolver{settings: settings, client: &http.Client{}}
}

type answer struct {
	Status int `json:"Status"`
	Answer []struct {
		Type int    `json:"type"`
		Data string `json:"data"`
	} `json:"Answer"`
}

// Resolve returns an IPv4 address of the host, or an IPv6 one if it has no
// IPv4 address.
func (r *Resolver) Resolve(ctx context.Context, host string) (netip.Addr, error) {
	for _, recordType := range []string{"A", "AAAA"} {
		response, err := r.ask(ctx, host, recordType)
		if err != nil {
			return netip.Addr{}, err
		}
		for _, record := range response.Answer {
			if record.Type != typeA && record.Type != typeAAAA {
				continue
			}
			if addr, err := netip.ParseAddr(record.Data); err == nil {
				return addr, nil
			}
		}
	}
	return netip.Addr{}, errors.New("the name has no address")
}

// ask queries the endpoints in order until one answers.
func (r *Resolver) ask(ctx context.Context, host, recordType string) (answer, error) {
	for _, endpoint := range r.settings.DoH {
		response, err := r.query(ctx, endpoint, host, recordType)
		if err == nil && (response.Status == statusOK || response.Status == statusNameAbsent) {
			return response, nil
		}
		if err := ctx.Err(); err != nil {
			return answer{}, err
		}
	}
	return answer{}, errors.New("no DNS over HTTPS endpoint answered")
}

// query sends one request. Its errors may hold the host name and are not shown.
func (r *Resolver) query(ctx context.Context, endpoint, host, recordType string) (answer, error) {
	var result answer
	ctx, cancel := context.WithTimeout(ctx, r.settings.Timeout)
	defer cancel()

	target, err := url.Parse(endpoint)
	if err != nil {
		return result, err
	}
	values := target.Query()
	values.Set("name", host)
	values.Set("type", recordType)
	target.RawQuery = values.Encode()

	request, err := http.NewRequestWithContext(ctx, http.MethodGet, target.String(), nil)
	if err != nil {
		return result, err
	}
	request.Header.Set("Accept", "application/dns-json")
	response, err := r.client.Do(request)
	if err != nil {
		return result, err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return result, errors.New("unexpected HTTP status")
	}
	err = json.NewDecoder(io.LimitReader(response.Body, maxAnswer)).Decode(&result)
	return result, err
}
