package embed

import (
	"net/netip"
	"sort"
)

// Routes returns the overlay and routed network prefixes currently claimed by
// the embedded NetBird peer.
func (c *Client) Routes() ([]string, error) {
	if _, err := c.getEngine(); err != nil {
		return nil, err
	}
	st, err := c.Status()
	if err != nil {
		return nil, err
	}

	set := make(map[string]struct{})
	add := func(raw string) {
		if raw == "" {
			return
		}
		if p, err := netip.ParsePrefix(raw); err == nil {
			set[p.Masked().String()] = struct{}{}
			return
		}
		if a, err := netip.ParseAddr(raw); err == nil {
			bits := 128
			if a.Unmap().Is4() {
				bits = 32
			}
			set[netip.PrefixFrom(a.Unmap(), bits).String()] = struct{}{}
		}
	}

	add(st.LocalPeerState.IP)
	add(st.LocalPeerState.IPv6)
	for r := range st.LocalPeerState.Routes {
		add(r)
	}
	for i := range st.Peers {
		p := st.Peers[i]
		add(p.IP)
		add(p.IPv6)
		for r := range p.GetRoutes() {
			add(r)
		}
	}

	out := make([]string, 0, len(set))
	for r := range set {
		out = append(out, r)
	}
	sort.Strings(out)
	return out, nil
}
