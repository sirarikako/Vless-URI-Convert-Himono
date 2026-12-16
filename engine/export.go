// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"fmt"
	"strconv"
	"strings"

	"go.yaml.in/yaml/v3"
)

// Preserve official proxy parameters; only disambiguate names for valid config references.
func exportYAML(nodes []map[string]any, mode, template string) (string, error) {
	cfg := map[string]any{}
	used := map[string]bool{"DIRECT": true, "REJECT": true, "REJECT-DROP": true, "PASS": true, "COMPATIBLE": true}
	var existing []any
	if mode == "template" {
		if strings.TrimSpace(template) == "" || yaml.Unmarshal([]byte(template), &cfg) != nil || cfg == nil {
			return "", fmt.Errorf("模板必须为有效的 YAML 对象。")
		}
		if raw, exists := cfg["proxies"]; exists && raw != nil {
			var ok bool
			existing, ok = raw.([]any)
			if !ok { return "", fmt.Errorf("模板 proxies 必须是数组。") }
		}
		for _, key := range []string{"proxies", "proxy-groups"} {
			if raw, exists := cfg[key]; exists && raw != nil {
				entries, ok := raw.([]any)
				if !ok { return "", fmt.Errorf("模板 %s 必须是数组。", key) }
				for _, entry := range entries {
					item, ok := entry.(map[string]any)
					if !ok { return "", fmt.Errorf("模板 %s 包含无效对象。", key) }
					name, ok := item["name"].(string)
					if !ok || strings.TrimSpace(name) == "" { return "", fmt.Errorf("模板 %s 缺少有效名称。", key) }
					used[name] = true
				}
			}
		}
	}
	if mode == "full" { used["PROXY"] = true }
	names := make([]string, 0, len(nodes))
	for _, node := range nodes {
		base, _ := node["name"].(string)
		if strings.TrimSpace(base) == "" { base = "Node" }
		name := base
		for n := 2; used[name]; n++ { name = base + "-" + strconv.Itoa(n) }
		used[name] = true
		node["name"] = name
		names = append(names, name)
		existing = append(existing, node)
	}
	switch mode {
	case "full":
		cfg = map[string]any{
			"mixed-port": 7890, "allow-lan": false, "mode": "rule", "log-level": "info",
			"proxies": existing,
			"proxy-groups": []any{map[string]any{"name":"PROXY", "type":"select", "proxies":names}},
			"rules": []string{"MATCH,PROXY"},
		}
	case "nodes", "provider":
		cfg = map[string]any{"proxies": existing}
	case "template":
		cfg["proxies"] = existing
	default:
		return "", fmt.Errorf("未知输出模式。")
	}
	out, err := yaml.Marshal(cfg)
	if err != nil { return "", fmt.Errorf("无法生成 YAML。") }
	return string(out), nil
}
