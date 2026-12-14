package services

import (
	"errors"
	"net"
	"net/http"
	"syscall"
	"time"

	"go.laravel.com/httpclient"
)

var ErrPrivateAddress = errors.New("that address is on a private network")

// PublicIP reports whether an address is on the public internet.
func PublicIP(ip net.IP) bool {
	return !(ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() ||
		ip.IsUnspecified() || ip.IsMulticast() || ip.IsInterfaceLocalMulticast())
}

// publicWeb fetches pages people bookmark. It refuses to connect anywhere but the public
// internet, checked after DNS, so a pasted link can't reach the home network.
func publicWeb() *httpclient.Client {
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.Proxy = nil
	transport.DialContext = (&net.Dialer{
		Timeout: 5 * time.Second,
		Control: func(_, address string, _ syscall.RawConn) error {
			host, _, err := net.SplitHostPort(address)
			if err != nil {
				return err
			}
			if ip := net.ParseIP(host); ip == nil || !PublicIP(ip) {
				return ErrPrivateAddress
			}
			return nil
		},
	}).DialContext

	return httpclient.Transport(transport).
		Timeout(10*time.Second).
		UserAgent("Mozilla/5.0 (compatible; Velvet bookmarks)").
		Header("Accept-Language", "en")
}
