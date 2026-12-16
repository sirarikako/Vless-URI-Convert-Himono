// SPDX-License-Identifier: GPL-3.0-only
//go:build js && wasm

package main

import (
	"encoding/json"
	"strings"
	"syscall/js"

	"github.com/metacubex/mihomo/common/convert"
	"github.com/metacubex/mihomo/log"
)

const maxInput = 2 << 20

type response struct {
	YAML string `json:"yaml,omitempty"`
	Count int `json:"count,omitempty"`
	Warning string `json:"warning,omitempty"`
	Error string `json:"error,omitempty"`
}

func run(input, mode, template string) (result response) {
	defer func() {
		if recover() != nil {
			result = response{Error: "转换失败：输入或参数不符合官方转换器要求。"}
		}
	}()
	if len(input) > maxInput || len(template) > maxInput {
		return response{Error: "输入超过 2 MiB 限制。"}
	}
	input = strings.TrimSpace(input)
	if input == "" {
		return response{Error: "请输入节点链接。"}
	}
	nodes, err := convert.ConvertsV2Ray([]byte(input))
	if err != nil || len(nodes) == 0 {
		return response{Error: "没有可转换的节点。"}
	}
	if len(nodes) > 10000 {
		return response{Error: "节点数量超过 10000。"}
	}
	out, err := exportYAML(nodes, mode, template)
	if err != nil {
		return response{Error: err.Error()}
	}
	return response{YAML: out, Count: len(nodes), Warning: "官方转换器可能忽略不支持或无效的参数；转换成功不等于节点可连通。"}
}

func main() {
	log.SetLevel(log.SILENT)
	fn := js.FuncOf(func(this js.Value, args []js.Value) any {
		var result response
		if len(args) != 3 || args[0].Type() != js.TypeString || args[1].Type() != js.TypeString || args[2].Type() != js.TypeString {
			result = response{Error: "参数错误。"}
		} else {
			result = run(args[0].String(), args[1].String(), args[2].String())
		}
		data, _ := json.Marshal(result)
		return string(data)
	})
	js.Global().Set("mihomoConvert", fn)
	select {}
}
