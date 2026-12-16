// SPDX-License-Identifier: GPL-3.0-only
package main

import "fmt"

const ruleSource = "https://raw.githubusercontent.com/MetaCubeX/meta-rules-dat/meta/geo/"

type serviceRoute struct {
	name string
	direct bool
	domains []string
	ips []string
}

// More specific services precede broad vendor and country rules.
var serviceRoutes = []serviceRoute{
	{"人工智能", false, []string{"category-ai-!cn", "openai"}, nil},
	{"YouTube", false, []string{"youtube"}, nil},
	{"GitHub", false, []string{"github"}, nil},
	{"Google", false, []string{"google"}, []string{"google"}},
	{"Telegram", false, []string{"telegram"}, []string{"telegram"}},
	{"海外流媒体", false, []string{"netflix", "disney", "spotify"}, []string{"netflix"}},
	{"Apple", true, []string{"apple"}, nil},
	{"Microsoft", true, []string{"microsoft"}, nil},
	{"游戏平台", true, []string{"category-games"}, nil},
}

func routingPreset(preset string) (string, error) {
	switch preset {
	case "", "global":
		return "global", nil
	case "gfw", "cn", "detailed":
		return preset, nil
	default:
		return "", fmt.Errorf("未知分流模式。")
	}
}

func reserveRoutingNames(used map[string]bool, preset string) {
	used["PROXY"] = true
	used["GLOBAL"] = true
	if preset == "detailed" {
		for _, service := range serviceRoutes {
			used[service.name] = true
		}
		used["中国大陆"] = true
		used["其他流量"] = true
	}
}

func fullConfig(nodes []any, names []string, preset string) map[string]any {
	groups := []any{map[string]any{"name": "PROXY", "type": "select", "proxies": names}}
	cfg := map[string]any{
		"mixed-port": 7890, "allow-lan": false, "mode": "rule", "log-level": "info",
		"proxies": nodes, "proxy-groups": groups, "rules": []string{"MATCH,PROXY"},
	}
	// Preserve the original full-config output (no remote rules).
	if preset == "global" {
		return cfg
	}
	providers := map[string]any{}
	rules := []string{
		"DOMAIN,localhost,DIRECT",
		"DOMAIN-SUFFIX,local,DIRECT",
		"IP-CIDR,127.0.0.0/8,DIRECT,no-resolve",
		"IP-CIDR,10.0.0.0/8,DIRECT,no-resolve",
		"IP-CIDR,172.16.0.0/12,DIRECT,no-resolve",
		"IP-CIDR,192.168.0.0/16,DIRECT,no-resolve",
		"IP-CIDR,169.254.0.0/16,DIRECT,no-resolve",
		"IP-CIDR6,::1/128,DIRECT,no-resolve",
		"IP-CIDR6,fc00::/7,DIRECT,no-resolve",
		"IP-CIDR6,fe80::/10,DIRECT,no-resolve",
	}
	add := func(kind, category, target string, noResolve bool) {
		id := kind + "-" + category
		behavior := "domain"
		if kind == "geoip" {
			behavior = "ipcidr"
		}
		providers[id] = map[string]any{
			"type": "http", "behavior": behavior, "format": "mrs",
			"url": ruleSource + kind + "/" + category + ".mrs",
			"interval": 86400, "proxy": "PROXY",
		}
		rule := "RULE-SET," + id + "," + target
		if noResolve {
			rule += ",no-resolve"
		}
		rules = append(rules, rule)
	}
	addGroup := func(name string, direct bool) {
		options := []string{"PROXY", "DIRECT"}
		if direct {
			options = []string{"DIRECT", "PROXY"}
		}
		options = append(options, names...)
		groups = append(groups, map[string]any{"name": name, "type": "select", "proxies": options})
	}

	add("geosite", "private", "DIRECT", false)
	add("geoip", "private", "DIRECT", true)
	if preset == "gfw" {
		add("geosite", "gfw", "PROXY", false)
		rules = append(rules, "MATCH,DIRECT")
	} else {
		china, fallback := "DIRECT", "PROXY"
		if preset == "detailed" {
			for _, service := range serviceRoutes {
				addGroup(service.name, service.direct)
				for _, category := range service.domains {
					add("geosite", category, service.name, false)
				}
			}
			addGroup("中国大陆", true)
			addGroup("其他流量", false)
			china, fallback = "中国大陆", "其他流量"
		}
		add("geosite", "cn", china, false)
		add("geosite", "geolocation-!cn", fallback, false)
		if preset == "detailed" {
			for _, service := range serviceRoutes {
				for _, category := range service.ips {
					add("geoip", category, service.name, true)
				}
			}
		}
		add("geoip", "cn", china, false)
		rules = append(rules, "MATCH,"+fallback)
	}
	cfg["proxy-groups"] = groups
	cfg["rules"] = rules
	cfg["rule-providers"] = providers
	return cfg
}
