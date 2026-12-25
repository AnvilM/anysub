package dns

import (
	"context"
	"net/netip"
	"sync"

	"anysub/core"
)

// Cache keeps successful answers between builds, for a client that lives long.
// Failures are not kept, so the next build asks again. It is safe for
// concurrent use; the zero value is ready.
type Cache struct {
	mutex   sync.Mutex
	entries map[string]netip.Addr
	// generation changes on Reset, so that a lookup started before it does not
	// bring its answer back.
	generation uint64
}

// Wrap returns a resolver that asks next only for hosts the cache does not hold.
// The resolver of every new App can be wrapped by the same cache.
func (c *Cache) Wrap(next core.Resolver) core.Resolver {
	return cachedResolver{cache: c, next: next}
}

// Reset forgets all answers.
func (c *Cache) Reset() {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	c.entries = nil
	c.generation++
}

type cachedResolver struct {
	cache *Cache
	next  core.Resolver
}

// Resolve implements core.Resolver.
func (r cachedResolver) Resolve(ctx context.Context, host string) (netip.Addr, error) {
	c := r.cache
	c.mutex.Lock()
	addr, found := c.entries[host]
	generation := c.generation
	c.mutex.Unlock()
	if found {
		return addr, nil
	}

	addr, err := r.next.Resolve(ctx, host)
	if err != nil {
		return addr, err
	}

	c.mutex.Lock()
	defer c.mutex.Unlock()
	if c.generation != generation {
		return addr, nil
	}
	// INV ADP-5: the first answer stored for a host is the one everyone gets.
	if stored, found := c.entries[host]; found {
		return stored, nil
	}
	if c.entries == nil {
		c.entries = map[string]netip.Addr{}
	}
	c.entries[host] = addr
	return addr, nil
}
