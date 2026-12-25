package pipeline

import (
	"errors"
	"net/netip"
	"sync"

	"anysub/core/model"
)

// maxLookups is how many hosts are looked up at a time.
const maxLookups = 16

type lookup struct {
	host string
	addr netip.Addr
	err  error
}

// resolveDNS replaces the domain of each matched node with an address. A host
// is looked up once; warnings come out in node order.
func (r *run) resolveDNS(matched []*model.Node) error {
	if r.options.Resolver == nil {
		return errors.New("resolve-dns needs a resolver")
	}
	var targets []*model.Node
	var lookups []*lookup
	byHost := map[string]*lookup{}
	for _, node := range matched {
		if node.Protocol == model.ProtocolURLTest {
			continue
		}
		if _, err := netip.ParseAddr(node.Server); err == nil {
			continue
		}
		targets = append(targets, node)
		if byHost[node.Server] == nil {
			l := &lookup{host: node.Server}
			byHost[l.host] = l
			lookups = append(lookups, l)
		}
	}

	var wait sync.WaitGroup
	slots := make(chan struct{}, maxLookups)
	for _, l := range lookups {
		slots <- struct{}{}
		wait.Go(func() {
			defer func() { <-slots }()
			l.addr, l.err = r.options.Resolver.Resolve(r.ctx, l.host)
		})
	}
	wait.Wait()
	if err := r.ctx.Err(); err != nil {
		return err
	}

	for _, node := range targets {
		l := byHost[node.Server]
		if l.err != nil || !l.addr.IsValid() {
			// The error of the resolver is not repeated: it may hold a URL.
			r.warn(model.WarningDNSFailed, node, "resolve-dns: lookup failed, the domain is kept")
			continue
		}
		// INV COR-4: only a domain is replaced; OriginServer keeps it.
		node.Server = l.addr.Unmap().String()
		if node.Transport != nil && node.Transport.Host == "" {
			r.warn(model.WarningResolveDNSEmptyHost, node,
				"resolve-dns: the "+node.Transport.Type+" host is empty, the Host header may hold the IP")
		}
	}
	return nil
}
