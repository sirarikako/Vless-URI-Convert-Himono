// SPDX-License-Identifier: GPL-3.0-only
// W0: exercise the unmodified upstream Mihomo converter natively and in WASM.
package main

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"

	"github.com/metacubex/mihomo/common/convert"
)

const fixture = "vless://12345678-1234-4234-8234-123456789abc@example.invalid:443?encryption=none&security=tls&sni=tls.example.invalid&fp=chrome&type=xhttp&host=host.example.invalid&path=%2Ftest&mode=auto&extra=%7B%22xPaddingBytes%22%3A%22100-1000%22%7D#Example"

func fail(message string) {
	fmt.Fprintln(os.Stderr, message)
	os.Exit(1)
}

func main() {
	raw := fixture + "\n" + fixture
	nodes, err := convert.ConvertsV2Ray([]byte(raw))
	if err != nil || len(nodes) != 2 {
		fail("raw URI conversion failed")
	}
	first := nodes[0]
	if first["type"] != "vless" || first["network"] != "xhttp" || first["tls"] != true ||
		first["server"] != "example.invalid" || first["servername"] != "tls.example.invalid" ||
		first["uuid"] != "12345678-1234-4234-8234-123456789abc" {
		fail("unexpected VLESS fields")
	}
	opts, ok := first["xhttp-opts"].(map[string]any)
	if !ok || opts["path"] != "/test" || opts["host"] != "host.example.invalid" || opts["mode"] != "auto" {
		fail("unexpected XHTTP options")
	}
	if opts["x-padding-bytes"] == nil {
		fail("XHTTP extra padding missing")
	}
	if nodes[0]["name"] == nodes[1]["name"] {
		fail("duplicate names")
	}
	encoded := base64.StdEncoding.EncodeToString([]byte(raw))
	fromBase64, err := convert.ConvertsV2Ray([]byte(encoded))
	if err != nil {
		fail("base64 conversion failed")
	}
	a, err := json.Marshal(nodes)
	if err != nil {
		fail("JSON serialization failed")
	}
	b, err := json.Marshal(fromBase64)
	if err != nil || string(a) != string(b) {
		fail("raw and base64 results differ")
	}
	if _, err := convert.ConvertsV2Ray([]byte("not a URI")); err == nil {
		fail("invalid input was accepted")
	}
	fmt.Println(string(a))
}
