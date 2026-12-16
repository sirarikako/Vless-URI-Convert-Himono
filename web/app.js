"use strict";
const $ = id => document.getElementById(id);
const input = $("input"), output = $("output"), mode = $("mode"), template = $("template");
const convert = $("convert"), copy = $("copy"), download = $("download");
const routing = $("routing");
const routingHints = {
  global: "全部流量走代理，不下载远程规则。",
  gfw: "已知 GFW 域名走代理，其余直连；未收录的受限网站可能无法访问。",
  cn: "局域网与国内网络直连，其余代理。",
  detailed: "AI、Google、GitHub、YouTube、Telegram、流媒体等独立策略组；可在客户端切换。"
};
function updateRouting() {
  $("routing-panel").hidden = mode.value !== "full";
  $("routing-hint").textContent = routingHints[routing.value] +
    (routing.value === "global" ? "" : " 导入后由 Mihomo 经 PROXY 下载 MetaCubeX MRS 规则，每 24 小时更新；首次下载需要节点可用。");
}
let ready = false;
const fixture = "vless://12345678-1234-4234-8234-123456789abc@example.invalid:443?encryption=none&security=tls&sni=tls.example.invalid&fp=chrome&type=xhttp&host=host.example.invalid&path=%2Ftest&mode=auto#Example";
function status(message) { $("status").textContent = message; }
function invalidate() {
  output.value = "";
  copy.disabled = download.disabled = true;
  $("notice").textContent = "";
}
function changed() { invalidate(); if (ready) status("可以转换。"); }
function fail() { ready = false; invalidate(); convert.disabled = true; convert.textContent = "引擎不可用"; status("转换引擎无法启动，请重新加载页面。"); }
async function initialize() {
  try {
    const go = new Go();
    let bytes;
    if (typeof globalThis.MIHOMO_WASM_BASE64 === "string") {
      bytes = Uint8Array.from(atob(globalThis.MIHOMO_WASM_BASE64), c => c.charCodeAt(0));
      delete globalThis.MIHOMO_WASM_BASE64;
    } else {
      const response = await fetch("converter.wasm", {credentials:"same-origin", redirect:"error"});
      if (!response.ok) throw new Error("load");
      bytes = await response.arrayBuffer();
    }
    const result = await WebAssembly.instantiate(bytes, go.importObject);
    go.run(result.instance).then(fail, fail);
    for (let attempt = 0; typeof globalThis.mihomoConvert !== "function" && attempt < 100; attempt++) {
      await new Promise(resolve => setTimeout(resolve, 20));
    }
    if (typeof globalThis.mihomoConvert !== "function") throw new Error("bridge");
    ready = true; convert.disabled = false; convert.textContent = "转换配置"; status("可以转换。");
  } catch { fail(); }
}
input.addEventListener("input", changed);
template.addEventListener("input", changed);
mode.addEventListener("change", () => { $("template-panel").hidden = mode.value !== "template"; updateRouting(); changed(); });
routing.addEventListener("change", () => { updateRouting(); changed(); });
updateRouting();
$("example").addEventListener("click", () => { input.value = fixture; changed(); });
$("clear").addEventListener("click", () => { input.value = template.value = ""; $("template-file").value = ""; changed(); input.focus(); });
$("template-file").addEventListener("change", async () => {
  const file = $("template-file").files[0];
  if (!file) return;
  if (file.size > 2 * 1024 * 1024) { changed(); status("模板文件超过 2 MiB。"); return; }
  try { template.value = await file.text(); changed(); } catch { status("无法读取模板文件。"); }
});
convert.addEventListener("click", () => {
  invalidate();
  if (!ready) return;
  try {
    const result = JSON.parse(globalThis.mihomoConvert(input.value, mode.value, mode.value === "template" ? template.value : mode.value === "full" ? routing.value : ""));
    if (result.error) { status(result.error); return; }
    output.value = result.yaml;
    copy.disabled = download.disabled = false;
    status("已转换 " + result.count + " 个节点。");
    $("notice").textContent = result.warning || "";
  } catch { status("转换失败，请检查输入。"); }
});
copy.addEventListener("click", async () => {
  if (!output.value) return;
  try { await navigator.clipboard.writeText(output.value); status("已复制 YAML。"); }
  catch {
    output.focus(); output.select();
    if (document.execCommand("copy")) status("已复制 YAML。");
    else status("请手动复制选中的内容。");
  }
});
download.addEventListener("click", () => {
  if (!output.value) return;
  const url = URL.createObjectURL(new Blob([output.value], {type:"application/yaml;charset=utf-8"}));
  const link = document.createElement("a");
  link.href = url; link.download = mode.value === "full" || mode.value === "template" ? "config.yaml" : "proxies.yaml";
  document.body.append(link); link.click(); link.remove();
  setTimeout(() => URL.revokeObjectURL(url), 1000);
});
initialize();
