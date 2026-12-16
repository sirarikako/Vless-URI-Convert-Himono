# Mihomo URI Converter

一个纯静态、浏览器本地运行的 URI → Mihomo YAML 转换工具。

## 使用方式

- 粘贴单个或每行一个分享链接，或者 Base64 编码的订阅文本。
- 选择完整配置、节点集合、Proxy Provider 或本地 YAML 模板。
- 转换后复制或下载 YAML。节点集合和 Provider 都采用 `proxies:` 格式。
- 模板模式只追加节点，保留已有规则和策略组的结构与值（YAML 注释和排版不保留）；需自行把新增节点加入所需策略组。
- Actions 的 converter-site 产物包含 index.html、WASM 及独立 offline.html；离线版无需服务器，直接用支持 WASM 的现代浏览器打开。

## 分流预设

完整配置模式提供四种选择，其他输出模式不受影响：

| 预设 | 行为 |
|---|---|
| 全局代理（默认） | MATCH,PROXY，无远程规则 |
| GFW 模式 | 局域网直连、GFW 域名代理、其余直连 |
| 国内直连 | 局域网及国内域名/IP 直连，其余代理 |
| 精细分流 | AI、YouTube、GitHub、Google、Telegram、海外流媒体、Apple、Microsoft、游戏平台、中国大陆、其他流量各自可选策略 |

分流数据引用 [MetaCubeX/meta-rules-dat](https://github.com/MetaCubeX/meta-rules-dat) 的 meta 分支 MRS 文件，由 Mihomo 客户端通过 PROXY 下载，每 86400 秒更新。转换站不请求这些文件；离线转换也能生成配置，但客户端首次导入非全局模板需要可用的代理与规则下载连接。规则内容随上游变化，GFW 模式不能保证覆盖全部受限站点。全局模式保留旧行为（不排除局域网）。

精细分流默认 Apple、Microsoft、游戏及中国大陆直连，其余代理；具体服务优先于宽泛的国内/海外域名规则。IP 规则仅作为补充，域名匹配优先。客户端可手动调整各策略组。DNS、TUN 和透明代理仍由客户端管理；DNS 污染或客户端覆写可能影响实际分流。目标客户端为 Clash Meta for Android、Clash Verge Rev、OpenClash，要求支持 MRS 与 rule-provider proxy 字段的 Mihomo 内核；尚未进行三端真机导入验证。

## 官方引擎

使用 [Mihomo v1.19.35](https://github.com/MetaCubeX/mihomo/tree/af0c8cd6fe314e01cad8bb6bfbe3df717262a1a0) 的 `common/convert.ConvertsV2Ray`；不重写协议映射。WASM 构建对 sing v0.5.9 的 Unix raw socket 代码做最小平台适配，原生转换对照不使用适配。完整适配和构建指令见 [.github/workflows/w0.yml](.github/workflows/w0.yml)。

W0 第三轮 CI 已通过，原生与 WASM 输出相同；原始探针 WASM 7,149,677 字节，gzip 2,011,838 字节。生产版另行编译并运行 Chromium 测试。

## 隐私及限制

不上传节点，不测速，不获取远程订阅，不使用统计、存储或第三方 CDN。在线版本仅向本站加载静态资源；独立离线版本使用内嵌 WASM，并限制网络请求。输入、模板分别限制 2 MiB。

官方转换器可能跳过无效节点、忽略不支持的参数，输出不是对所有 Xray 参数无损的保证。配置生成不代表真实网络连接可用；完整配置支持四种分流预设；默认保持原有 MATCH,PROXY 行为。模板里的远程资源在浏览器中不会被获取；实际由 Mihomo 导入后可能按原模板配置访问网络。

## 构建与部署

CI 固定上游 commit、Go 1.26.11，执行 W0 原生/WASM 对照、生产 WASM 构建、离线打包及 Chromium 在线/离线测试。参见 workflow 完整命令。启用仓库 Settings → Pages → Build and deployment → Source → GitHub Actions 后，main 的通过测试的工作流会部署静态站点。Draft PR 只构建和测试，不部署。

## 许可证

GPL-3.0。Mihomo 及其依赖的版权归各自作者；对应上游源码、依赖版本及构建适配可通过固定 commit 和 workflow 获取。Go 运行时按其原许可分发。
