package sub

// F-UI / AnodE Panel: Serverless DPI-bypass and Panel-Relay configs.
//
// Two lightweight, zero-overhead modes built on sing-box's native Go engine:
//
//  1. Direct Serverless -> Free Internet (?format=serverless):
//     Zero-VPS sing-box profile combining clean Cloudflare/Fastly anycast DNS
//     bootstrap, DoH, QUIC blocking (so browsers fall back to TCP/TLS),
//     TLS ClientHello fragmentation (segment / record / disorder), and Iran
//     direct routing.
//
//  2. Serverless Relay -> Blocked Panel Inbounds -> Free Internet
//     (?format=json&serverless=1[&edge=188.114.99.0][&mode=segment|record|disorder]):
//     Wraps the client's AnodE Panel sing-box subscription so TLS-based
//     inbounds dial with TLS fragmentation (and optional clean CDN edge IP
//     fronting while preserving SNI and Host), and appends a Direct Serverless
//     fallback outbound in the same profile.

import (
	"encoding/json"
	"net"
	"strings"
)

const (
	fuiCleanCFEdgeIP   = "188.114.99.0"
	fuiServerlessTag   = "Serverless · Direct Internet"
	fuiServerlessFragB = "Serverless · Record Fragment"
)

func fuiNormalizeFragMode(mode string) string {
	switch strings.ToLower(strings.TrimSpace(mode)) {
	case "record", "fragb":
		return "record"
	case "disorder":
		return "disorder"
	default:
		return "segment"
	}
}

func fuiCleanEdgeIP(raw string) string {
	s := strings.TrimSpace(raw)
	if s == "" {
		return ""
	}
	if ip := net.ParseIP(s); ip != nil {
		return ip.String()
	}
	return ""
}

// fuiServerlessDirectJSON builds a standalone zero-VPS sing-box JSON config
// that reaches the free internet directly via native Go TLS fragmentation and
// clean Cloudflare DoH bootstrap.
func fuiServerlessDirectJSON(iranMode, fragMode string) (string, error) {
	mode := fuiNormalizeFragMode(fragMode)

	dnsServers := []interface{}{
		map[string]interface{}{
			"tag":         "cf-doh",
			"type":        "https",
			"server":      fuiCleanCFEdgeIP,
			"server_port": 443,
			"path":        "/dns-query",
			"tls": map[string]interface{}{
				"enabled":     true,
				"server_name": "cloudflare-dns.com",
				"fragment":    mode,
			},
		},
		map[string]interface{}{
			"tag":  "local-dns",
			"type": "local",
		},
	}

	dnsRules := []interface{}{}
	routeRuleSets := []interface{}{}
	routeRules := []interface{}{
		map[string]interface{}{"action": "sniff"},
		map[string]interface{}{"protocol": "dns", "action": "hijack-dns"},
		// Reject QUIC so browsers & apps fall back to fragmented TCP/TLS.
		map[string]interface{}{"network": "udp", "port": 443, "action": "reject"},
	}

	if iranMode == fuiIranDirect || iranMode == fuiIranBlock {
		routeRuleSets = append(routeRuleSets,
			map[string]interface{}{
				"type":            "remote",
				"tag":             "fui-geosite-ir",
				"format":          "binary",
				"url":             fuiIranSrsGeosite,
				"update_interval": "1d",
			},
			map[string]interface{}{
				"type":            "remote",
				"tag":             "fui-geoip-ir",
				"format":          "binary",
				"url":             fuiIranSrsGeoip,
				"update_interval": "1d",
			},
		)
		if iranMode == fuiIranDirect {
			dnsRules = append(dnsRules, map[string]interface{}{
				"rule_set": []string{"fui-geosite-ir"},
				"server":   "local-dns",
			})
			routeRules = append(routeRules, map[string]interface{}{
				"rule_set": []string{"fui-geosite-ir", "fui-geoip-ir"},
				"action":   "route",
				"outbound": "direct",
			})
		} else {
			routeRules = append(routeRules, map[string]interface{}{
				"rule_set": []string{"fui-geosite-ir", "fui-geoip-ir"},
				"action":   "reject",
			})
		}
	}

	// Apply native Go TLS fragmentation to direct outbound traffic.
	routeOpt := map[string]interface{}{
		"action":       "route-options",
		"tls_fragment": mode,
	}
	if mode == "segment" || mode == "disorder" {
		routeOpt["tls_fragment_fallback_delay"] = "500ms"
	}
	routeRules = append(routeRules, routeOpt)

	outbounds := []interface{}{
		map[string]interface{}{
			"type": "direct",
			"tag":  fuiServerlessTag,
		},
		map[string]interface{}{
			"type": "direct",
			"tag":  "direct",
		},
		map[string]interface{}{
			"type":      "selector",
			"tag":       "proxy",
			"outbounds": []string{fuiServerlessTag},
			"default":   fuiServerlessTag,
		},
	}

	route := map[string]interface{}{
		"rules":                 routeRules,
		"final":                 "proxy",
		"auto_detect_interface": true,
	}
	if len(routeRuleSets) > 0 {
		route["rule_set"] = routeRuleSets
	}

	cfg := map[string]interface{}{
		"log": map[string]interface{}{
			"level": "warn",
		},
		"dns": map[string]interface{}{
			"servers":           dnsServers,
			"rules":             dnsRules,
			"final":             "cf-doh",
			"independent_cache": true,
		},
		"outbounds": outbounds,
		"route":     route,
	}

	out, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return "", err
	}
	return string(out), nil
}

// fuiServerlessRelayJSON upgrades an existing sing-box JSON subscription so its
// Panel inbounds dial through TLS fragmentation (and an optional clean CDN edge
// IP for CDN-fronted transports while preserving SNI and Host), and appends a
// Direct Serverless fallback node so the user can switch seamlessly if the VPS
// itself is unreachable.
func fuiServerlessRelayJSON(config, fragMode, edgeIP string) (string, error) {
	var cfg map[string]interface{}
	if err := json.Unmarshal([]byte(config), &cfg); err != nil {
		return "", err
	}
	mode := fuiNormalizeFragMode(fragMode)
	edge := fuiCleanEdgeIP(edgeIP)

	outbounds, _ := cfg["outbounds"].([]interface{})
	hasFallback := false

	for _, entry := range outbounds {
		out, ok := entry.(map[string]interface{})
		if !ok {
			continue
		}
		tag, _ := out["tag"].(string)
		if tag == fuiServerlessTag {
			hasFallback = true
		}
		kind, _ := out["type"].(string)

		// Apply native sing-box TLS fragmentation to every TLS-enabled proxy outbound.
		if tlsObj, ok := out["tls"].(map[string]interface{}); ok {
			if enabled, _ := tlsObj["enabled"].(bool); enabled {
				if _, already := tlsObj["fragment"]; !already {
					tlsObj["fragment"] = mode
					if mode == "segment" || mode == "disorder" {
						tlsObj["fragment_fallback_delay"] = "500ms"
					}
				}
				// Optional clean CDN edge IP override for CDN-compatible transports
				// (WS / HTTPUpgrade / XHTTP / gRPC / HTTP): keeps original SNI and Host
				// intact for clean zero-MITM CDN fronting.
				if edge != "" && fuiIsCDNFrontable(out) {
					if srv, _ := out["server"].(string); srv != "" {
						if _, hasSNI := tlsObj["server_name"]; !hasSNI {
							tlsObj["server_name"] = srv
						}
						out["server"] = edge
					}
				}
			}
		}

		// Add the Direct Serverless fallback node to selector groups.
		if kind == "selector" {
			if list, ok := out["outbounds"].([]interface{}); ok {
				if !fuiContainsString(list, fuiServerlessTag) {
					out["outbounds"] = append(list, fuiServerlessTag)
				}
			}
		}
	}

	if !hasFallback {
		outbounds = append(outbounds, map[string]interface{}{
			"type": "direct",
			"tag":  fuiServerlessTag,
		})
	}
	cfg["outbounds"] = outbounds

	// Ensure route-options enables TLS fragmentation for the Direct Serverless
	// fallback outbound as well.
	route, _ := cfg["route"].(map[string]interface{})
	if route == nil {
		route = map[string]interface{}{}
	}
	rules, _ := route["rules"].([]interface{})
	fragRule := map[string]interface{}{
		"action":       "route-options",
		"tls_fragment": mode,
	}
	if mode == "segment" || mode == "disorder" {
		fragRule["tls_fragment_fallback_delay"] = "500ms"
	}
	// Insert right after sniff/hijack-dns rules so both direct fallback and
	// outbound dials benefit without overriding Iran direct/block rules.
	at := len(rules)
	for i, entry := range rules {
		r, _ := entry.(map[string]interface{})
		act, _ := r["action"].(string)
		if act == "sniff" || act == "hijack-dns" || act == "resolve" {
			continue
		}
		at = i
		break
	}
	nextRules := make([]interface{}, 0, len(rules)+1)
	nextRules = append(nextRules, rules[:at]...)
	nextRules = append(nextRules, fragRule)
	nextRules = append(nextRules, rules[at:]...)
	route["rules"] = nextRules
	cfg["route"] = route

	out, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return "", err
	}
	return string(out), nil
}

func fuiIsCDNFrontable(out map[string]interface{}) bool {
	tr, ok := out["transport"].(map[string]interface{})
	if !ok {
		return false
	}
	t, _ := tr["type"].(string)
	switch strings.ToLower(t) {
	case "ws", "httpupgrade", "xhttp", "grpc", "http":
		return true
	}
	return false
}

func fuiContainsString(list []interface{}, target string) bool {
	for _, item := range list {
		if s, ok := item.(string); ok && s == target {
			return true
		}
	}
	return false
}

func fuiWantsServerlessRelay(val string, present bool) bool {
	if !present {
		return false
	}
	switch strings.ToLower(strings.TrimSpace(val)) {
	case "", "0", "false", "off", "no":
		return false
	default:
		return true
	}
}

// fuiMasqueAetherLinks returns ready-to-import native aether:// Cloudflare MASQUE
// links (HTTP/3 Auto-Scan, HTTP/2 + TLS Fragment for UDP-blocked networks, and
// MASQUE + WireGuard double-hop) supported directly by AnodE & Hiddify v6.4.0+.
func fuiMasqueAetherLinks() string {
	lines := []string{
		"aether://?protocol=masque&transport=h3&ip=v4&scan=balanced#Cloudflare%20MASQUE%20(HTTP%2F3)",
		"aether://?protocol=masque&transport=h2&ip=v4&scan=balanced&fragment=1#Cloudflare%20MASQUE%20(HTTP%2F2%20%2B%20Frag)",
		"aether://?protocol=wg-over-masque&transport=h3&ip=v4&scan=balanced#Cloudflare%20MASQUE%20%2B%20WireGuard",
	}
	return strings.Join(lines, "\n")
}
