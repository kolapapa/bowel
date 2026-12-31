//go:build !android

package gateway

import (
	"net"
	"net/netip"
)

// LocalAddrs are this Mac's addresses, on every interface (TUN's too: the
// Mac's own connections through TUN come from it).
func LocalAddrs() []netip.Addr {
	addrs, _ := net.InterfaceAddrs()
	out := make([]netip.Addr, 0, len(addrs))
	for _, ad := range addrs {
		if n, ok := ad.(*net.IPNet); ok {
			if a, ok := netip.AddrFromSlice(n.IP); ok {
				out = append(out, a.Unmap())
			}
		}
	}
	return out
}
