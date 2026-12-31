package gateway

import (
	"net/netip"

	"github.com/oboo/moho/internal/droidtv"
)

// LocalAddrs are this device's own addresses: the Android VPN TUN address
// (Droidvpn.kt, core.BuildConfig) plus the current network's addresses from
// ConnectivityManager. Android 11 and later refuse apps the netlink request
// of Go's net.InterfaceAddrs (#804).
func LocalAddrs() []netip.Addr {
	var lan string
	var v6 []string
	if d, err := droidtv.NewDevice(); err == nil {
		lan = d.LANAddress()
		v6 = d.LinkIPv6().Addrs
	}
	return androidLocalAddrs(lan, v6)
}
