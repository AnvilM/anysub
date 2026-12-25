package app

import (
	"context"
	"net/netip"
	"sync"

	"anysub/core"
)

// cachingResolver looks up each host once and keeps the answer or the error. It
// lives as long as one build and is safe for concurrent use.
//
// INV APP-6: all Build calls of one build see the same addresses.
type cachingResolver struct {
	next    core.Resolver
	mutex   sync.Mutex
	entries map[string]*dnsEntry
}

type dnsEntry struct {
	once sync.Once
	addr netip.Addr
	err  error
}

// cached wraps a resolver; nil stays nil.
func cached(next core.Resolver) core.Resolver {
	if next == nil {
		return nil
	}
	return &cachingResolver{next: next, entries: map[string]*dnsEntry{}}
}

// Resolve implements core.Resolver.
func (r *cachingResolver) Resolve(ctx context.Context, host string) (netip.Addr, error) {
	r.mutex.Lock()
	entry := r.entries[host]
	if entry == nil {
		entry = &dnsEntry{}
		r.entries[host] = entry
	}
	r.mutex.Unlock()
	entry.once.Do(func() {
		entry.addr, entry.err = r.next.Resolve(ctx, host)
	})
	return entry.addr, entry.err
}
