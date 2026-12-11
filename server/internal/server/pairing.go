package server

import (
	"fmt"
	"net"
	"net/url"
	"strings"
)

// LocalIPv4Addresses returns non-loopback IPv4 addresses (LAN / Tailscale) for startup display.
func LocalIPv4Addresses() []string {
	var ips []string
	ifaces, err := net.Interfaces()
	if err != nil {
		return ips
	}
	for _, iface := range ifaces {
		if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
			continue
		}
		addrs, err := iface.Addrs()
		if err != nil {
			continue
		}
		for _, addr := range addrs {
			var ip net.IP
			switch v := addr.(type) {
			case *net.IPNet:
				ip = v.IP
			case *net.IPAddr:
				ip = v.IP
			}
			if ip == nil || ip.IsLoopback() {
				continue
			}
			v4 := ip.To4()
			if v4 == nil {
				continue
			}
			ips = append(ips, v4.String())
		}
	}
	return ips
}

// PairingURI builds a copy-pasteable pairing URI the client app can import in Settings.
func PairingURI(name, baseURL, token string) string {
	q := url.Values{}
	if strings.TrimSpace(name) != "" {
		q.Set("name", strings.TrimSpace(name))
	}
	q.Set("url", strings.TrimRight(strings.TrimSpace(baseURL), "/"))
	if strings.TrimSpace(token) != "" {
		q.Set("token", strings.TrimSpace(token))
	}
	return "agentapp://connect?" + q.Encode()
}

// FormatListenURLs returns human-readable URLs for the bound address.
func FormatListenURLs(boundAddr string) []string {
	host, port, err := net.SplitHostPort(boundAddr)
	if err != nil {
		return []string{"http://" + boundAddr}
	}
	if host != "" && host != "0.0.0.0" && host != "::" {
		return []string{fmt.Sprintf("http://%s:%s", host, port)}
	}
	urls := []string{fmt.Sprintf("http://127.0.0.1:%s", port)}
	for _, ip := range LocalIPv4Addresses() {
		urls = append(urls, fmt.Sprintf("http://%s:%s", ip, port))
	}
	return urls
}
