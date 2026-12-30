package auth

import (
	"errors"
	"fmt"
	"net"
	"net/http"
	"strings"
)

// ProxyConfig authenticates requests via headers set by a trusted reverse
// proxy (e.g. Authelia forward auth). Headers are only honoured when the
// direct peer address is inside TrustedProxies.
type ProxyConfig struct {
	userHeader     string
	groupsHeader   string
	requiredGroup  string // empty: any authenticated user is allowed
	trustedProxies []*net.IPNet
}

// ParseProxyConfig validates the settings. trustedProxies is a comma-separated
// list of IPs or CIDRs and must not be empty (fail closed).
func ParseProxyConfig(userHeader, groupsHeader, requiredGroup, trustedProxies string) (*ProxyConfig, error) {
	if userHeader == "" {
		return nil, errors.New("AUTH_PROXY_USER_HEADER must not be empty (e.g. Remote-User)")
	}
	nets, err := parseNets(trustedProxies)
	if err != nil {
		return nil, err
	}
	if len(nets) == 0 {
		return nil, errors.New("TRUSTED_PROXIES must list at least one proxy IP or CIDR when AUTH_MODE=proxy")
	}
	if requiredGroup != "" && groupsHeader == "" {
		return nil, errors.New("AUTH_PROXY_GROUPS_HEADER is required when AUTH_PROXY_REQUIRED_GROUP is set (e.g. Remote-Groups)")
	}
	return &ProxyConfig{
		userHeader:     userHeader,
		groupsHeader:   groupsHeader,
		requiredGroup:  requiredGroup,
		trustedProxies: nets,
	}, nil
}

func parseNets(list string) ([]*net.IPNet, error) {
	var nets []*net.IPNet
	for _, item := range strings.Split(list, ",") {
		item = strings.TrimSpace(item)
		if item == "" {
			continue
		}
		if !strings.Contains(item, "/") {
			ip := net.ParseIP(item)
			if ip == nil {
				return nil, fmt.Errorf("TRUSTED_PROXIES: %q is not an IP or CIDR", item)
			}
			bits := 32
			if ip.To4() == nil {
				bits = 128
			}
			item = fmt.Sprintf("%s/%d", ip.String(), bits)
		}
		_, n, err := net.ParseCIDR(item)
		if err != nil {
			return nil, fmt.Errorf("TRUSTED_PROXIES: %q is not an IP or CIDR: %w", item, err)
		}
		nets = append(nets, n)
	}
	return nets, nil
}

func (p *ProxyConfig) isTrusted(remoteAddr string) bool {
	host, _, err := net.SplitHostPort(remoteAddr)
	if err != nil {
		host = remoteAddr
	}
	ip := net.ParseIP(host)
	if ip == nil {
		return false
	}
	for _, n := range p.trustedProxies {
		if n.Contains(ip) {
			return true
		}
	}
	return false
}

func (p *ProxyConfig) inRequiredGroup(groupsHeader string) bool {
	if p.requiredGroup == "" {
		return true
	}
	for _, g := range strings.Split(groupsHeader, ",") {
		if strings.TrimSpace(g) == p.requiredGroup {
			return true
		}
	}
	return false
}

// isExempt mirrors the paths Manager.Middleware leaves open: MCP (own bearer
// token), webhook and signed file downloads.
func isExempt(path string) bool {
	return path == "/mcp" || strings.HasPrefix(path, "/mcp/") ||
		path == "/api/webhook" ||
		strings.HasPrefix(path, "/files/")
}

// Middleware lets a request pass if it came from a trusted proxy and carries
// the user header (and required group, if configured).
func (p *ProxyConfig) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if isExempt(r.URL.Path) {
			next.ServeHTTP(w, r)
			return
		}
		if !p.isTrusted(r.RemoteAddr) {
			http.Error(w, "Forbidden: request did not come through a trusted proxy (check TRUSTED_PROXIES)", http.StatusForbidden)
			return
		}
		if r.Header.Get(p.userHeader) == "" {
			http.Error(w, "Unauthorized: proxy did not provide a user ("+p.userHeader+" header missing)", http.StatusUnauthorized)
			return
		}
		if !p.inRequiredGroup(r.Header.Get(p.groupsHeader)) {
			http.Error(w, "Forbidden: user is not in group "+p.requiredGroup, http.StatusForbidden)
			return
		}
		next.ServeHTTP(w, r)
	})
}
