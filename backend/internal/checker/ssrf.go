package checker

import (
	"context"
	"net"
	"time"
)

// BlockedError means the target resolved to an address PulseWatch refuses to contact.
type BlockedError struct{ Host string }

func (e *BlockedError) Error() string {
	return "blocked: " + e.Host + " resolves to a private or reserved address"
}

var blockedNets = mustParseCIDRs(
	// IPv4
	"0.0.0.0/8", "10.0.0.0/8", "100.64.0.0/10", "127.0.0.0/8", "169.254.0.0/16", // includes cloud metadata 169.254.169.254
	"172.16.0.0/12", "192.0.0.0/24", "192.0.2.0/24", "192.88.99.0/24", "192.168.0.0/16",
	"198.18.0.0/15", "198.51.100.0/24", "203.0.113.0/24", "224.0.0.0/4", "240.0.0.0/4",
	// IPv6
	"::/128", "::1/128", "64:ff9b::/96", "100::/64", "2001::/32", "2001:db8::/32",
	"2002::/16", "fc00::/7", "fe80::/10", "ff00::/8",
)

func mustParseCIDRs(cidrs ...string) []*net.IPNet {
	out := make([]*net.IPNet, 0, len(cidrs))
	for _, c := range cidrs {
		_, n, err := net.ParseCIDR(c)
		if err != nil {
			panic("bad CIDR " + c)
		}
		out = append(out, n)
	}
	return out
}

// IsBlockedIP reports whether ip is loopback, private, link-local, metadata, multicast or otherwise reserved.
func IsBlockedIP(ip net.IP) bool {
	if ip == nil {
		return true
	}
	if v4 := ip.To4(); v4 != nil { // also unwraps IPv4-mapped IPv6 (::ffff:10.0.0.1)
		ip = v4
	}
	for _, n := range blockedNets {
		if n.Contains(ip) {
			return true
		}
	}
	return false
}

// safeDialContext resolves the host itself, rejects blocked addresses, then dials the
// validated IP directly. Dialing the checked IP (not the hostname) defeats DNS rebinding,
// and because http.Client dials again for every redirect hop, redirects are re-validated too.
func safeDialContext(allowPrivate bool) func(ctx context.Context, network, addr string) (net.Conn, error) {
	dialer := &net.Dialer{Timeout: 10 * time.Second}
	return func(ctx context.Context, network, addr string) (net.Conn, error) {
		host, port, err := net.SplitHostPort(addr)
		if err != nil {
			return nil, err
		}
		ips, err := net.DefaultResolver.LookupIPAddr(ctx, host)
		if err != nil {
			return nil, err
		}
		if len(ips) == 0 {
			return nil, &net.DNSError{Err: "no such host", Name: host, IsNotFound: true}
		}
		if !allowPrivate {
			for _, ia := range ips {
				if IsBlockedIP(ia.IP) {
					return nil, &BlockedError{Host: host}
				}
			}
		}
		var lastErr error
		for _, ia := range ips {
			conn, err := dialer.DialContext(ctx, network, net.JoinHostPort(ia.IP.String(), port))
			if err == nil {
				return conn, nil
			}
			lastErr = err
		}
		return nil, lastErr
	}
}
