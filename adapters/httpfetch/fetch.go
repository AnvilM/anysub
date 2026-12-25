package httpfetch

import (
	"bytes"
	"compress/gzip"
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"slices"
	"strings"

	"anysub/app"
)

const (
	maxRedirects = 10
	// maxSize bounds the received and the decompressed content.
	maxSize = 10 << 20
)

var redirectCodes = []int{
	http.StatusMovedPermanently, http.StatusFound, http.StatusSeeOther,
	http.StatusTemporaryRedirect, http.StatusPermanentRedirect,
}

// Fetcher downloads subscriptions over HTTP and HTTPS. No error it returns
// holds a URL or a host name: both are secrets.
type Fetcher struct {
	settings app.HTTPSettings
	client   *http.Client
}

var _ app.Fetcher = (*Fetcher)(nil)

// New returns a fetcher. Proxies are taken from the environment.
func New(settings app.HTTPSettings) *Fetcher {
	transport := http.DefaultTransport.(*http.Transport).Clone()
	// gzip is handled here, also when it was not asked for.
	transport.DisableCompression = true
	return &Fetcher{
		settings: settings,
		client: &http.Client{
			Transport: transport,
			CheckRedirect: func(*http.Request, []*http.Request) error {
				return http.ErrUseLastResponse
			},
		},
	}
}

// Fetch downloads the content. One timeout covers all redirects and the body.
func (f *Fetcher) Fetch(ctx context.Context, req app.FetchRequest) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, f.settings.Timeout)
	defer cancel()

	target, err := url.Parse(req.URL)
	if err != nil || !allowed(target) {
		return nil, errors.New("download: not a valid http or https URL")
	}
	// crossed stays set once the origin has changed.
	crossed := false
	for redirects := 0; ; redirects++ {
		response, err := f.get(ctx, target, req, crossed)
		if err != nil {
			return nil, err
		}
		if f.settings.FollowRedirects && slices.Contains(redirectCodes, response.StatusCode) {
			location := response.Header.Get("Location")
			response.Body.Close()
			if redirects == maxRedirects {
				return nil, fmt.Errorf("download: more than %d redirects", maxRedirects)
			}
			next, err := target.Parse(location)
			if location == "" || err != nil || !allowed(next) {
				return nil, errors.New("download: invalid redirect target")
			}
			if origin(next) != origin(target) {
				crossed = true
			}
			target = next
			continue
		}
		defer response.Body.Close()
		if response.StatusCode < 200 || response.StatusCode > 299 {
			return nil, fmt.Errorf("download: the server answered with HTTP status %d", response.StatusCode)
		}
		return readBody(ctx, response)
	}
}

// get sends one request. After a change of origin it carries no credentials,
// no X-HWID and no header of the source.
//
// INV ADP-3: credentials and source headers stay with their origin.
func (f *Fetcher) get(ctx context.Context, target *url.URL, req app.FetchRequest, crossed bool) (*http.Response, error) {
	address := *target
	if crossed {
		address.User = nil
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, address.String(), nil)
	if err != nil {
		return nil, errors.New("download: cannot build the request")
	}
	userAgent := req.UserAgent
	if userAgent == "" {
		userAgent = f.settings.UserAgent
	}
	request.Header.Set("User-Agent", userAgent)
	if f.settings.Gzip {
		request.Header.Set("Accept-Encoding", "gzip")
	}
	if !crossed {
		if req.HWID != "" {
			request.Header.Set("X-HWID", req.HWID)
		}
		for name, value := range req.Headers {
			// net/http takes the Host header from the request itself.
			if strings.EqualFold(name, "Host") {
				request.Host = value
				continue
			}
			request.Header.Set(name, value)
		}
	}
	response, err := f.client.Do(request)
	if err != nil {
		return nil, safeError(ctx, err)
	}
	return response, nil
}

// readBody reads and decompresses the content.
//
// INV ADP-4: both sizes are bounded.
func readBody(ctx context.Context, response *http.Response) ([]byte, error) {
	data, err := readLimited(response.Body)
	if err != nil {
		if errors.Is(err, errTooLarge) {
			return nil, err
		}
		return nil, safeError(ctx, err)
	}
	encoding := strings.ToLower(response.Header.Get("Content-Encoding"))
	compressed := encoding == "gzip" || encoding == "x-gzip" || bytes.HasPrefix(data, []byte{0x1f, 0x8b})
	if !compressed {
		return data, nil
	}
	reader, err := gzip.NewReader(bytes.NewReader(data))
	if err != nil {
		return nil, errors.New("download: invalid gzip data")
	}
	data, err = readLimited(reader)
	if err != nil {
		if errors.Is(err, errTooLarge) {
			return nil, err
		}
		return nil, errors.New("download: invalid gzip data")
	}
	return data, nil
}

var errTooLarge = fmt.Errorf("download: the content is larger than %d MB", maxSize>>20)

func readLimited(r io.Reader) ([]byte, error) {
	data, err := io.ReadAll(io.LimitReader(r, maxSize+1))
	if err != nil {
		return nil, err
	}
	if len(data) > maxSize {
		return nil, errTooLarge
	}
	return data, nil
}

// safeError describes a network error without its text, which may hold the URL.
func safeError(ctx context.Context, err error) error {
	if cause := ctx.Err(); cause != nil {
		return fmt.Errorf("download: %w", cause)
	}
	var dnsError *net.DNSError
	var certificateError *tls.CertificateVerificationError
	switch {
	case errors.As(err, &dnsError):
		return errors.New("download: the server name cannot be resolved")
	case errors.As(err, &certificateError):
		return errors.New("download: the server certificate is not valid")
	default:
		return errors.New("download: the connection failed")
	}
}

func allowed(u *url.URL) bool {
	return (u.Scheme == "http" || u.Scheme == "https") && u.Host != ""
}

// origin is the scheme, host and port of a URL.
func origin(u *url.URL) string {
	port := u.Port()
	if port == "" {
		port = "80"
		if u.Scheme == "https" {
			port = "443"
		}
	}
	return u.Scheme + "://" + net.JoinHostPort(strings.ToLower(u.Hostname()), port)
}
