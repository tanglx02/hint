---
name: nuclei
aliases: [nuclei, nuc]
tags: [漏洞扫描, 模板, POC, 批量验证]
summary: 基于 YAML 模板的批量漏洞验证器
order: 20
---

## 帮助

### 目标输入

-u <URL>
  单个目标。nuclei -u https://example.com

-l <文件>
  目标列表文件，一行一个 URL。批量资产核查的常规姿势。

-ih <文件>
  从文件读 HTTP 原始请求（配合 -request 做自定义请求）。

-resume <文件>
  断点续跑。跑到一半断了不用从头再来，尤其扫大清单时必用。

### 模板选择

-t <模板路径>
  指定模板，可以是单个 yaml、目录、或通配符。可重复写多个：-t cves/ -t exposures/

-tl
  列出所有可用的模板标签，先看看手上有哪些牌。

-tid <模板ID>
  按模板 ID 精确指定，比如 -tid CVE-2021-44228。

-tags <标签>
  按标签筛选，逗号分隔：-tags cve,rce,apache。

-etags <标签>
  排除标签，比如 -etags dos,fuzz（fuzz 类模板噪音大）。

-severity <级别>
  按危害级别筛：-severity critical,high。实战常用，先看要命的。

-exclude-severity <级别>
  反向排除。

-exclude <模板>
  排除指定模板或目录。

-include <模板>
  在已有筛选结果里再包含指定模板（优先级高于排除）。

-nt / -ntm / -ntex
  新版/老版写法：只跑指定类型模板、只跑标记模板等，具体看 --help，版本间有差异。

-automatic-scan
  自动按技术栈挑模板（识别到 nginx 就跑 nginx 相关模板）。省事但会漏。

### 请求与网络

-H <"头: 值">
  自定义请求头，可重复：-H "Cookie: session=xxx" -H "X-Forwarded-For: 127.0.0.1"

-H 里的常见用法：拿登录态跑认证后的漏洞、伪造 XFF 绕 IP 白名单。

-rl <每秒请求数>
  全局限速。默认 150，护网期间务必压低，打崩业务要担责。

-c <并发>
  并发模板数，默认 25。

-bs <批量大小>
  同时处理的 hosts 数，默认 25。

-timeout <秒>
  单请求超时，默认 10。

-retries <次数>
  失败重试次数，默认 1。不稳定目标可以调到 2-3。

-proxy <代理>
  走代理，如 -proxy http://127.0.0.1:8080，方便挂 Burp 看流量。

-P <文件>
  从文件读 HTTP 原始请求，用于完全自定义的探测。

### 变量与模板参数

-var <键=值>
  给模板传变量，可重复：-var user=admin -var pass=123456。

-V <文件>
  变量文件，一行一个 键=值。

### 输出

-o <文件>
  结果写文件。

-jsonl / -je <文件>
  JSON Lines 输出，一个结果一行，方便丢给 jq 或后端解析。

-markdown-export <目录>
  按主机导出 markdown 报告，交付时很好用。

-silent
  只打印结果，去掉 banner 和统计。脚本化必加。

-nc
  关掉输出颜色。

-stats
  实时显示进度统计。扫大清单时想知道跑到哪了。

-si <秒>
  统计刷新间隔。

-v / -debug
  详细输出 / 调试输出。排查"为什么这个模板没命中"时用 -debug。

### 模板管理与调试

-update-templates / -ut
  更新模板库。

-validate
  校验模板语法，自己写的模板跑之前先过一遍。

-tl / -tgl
  列出标签 / 列出模板。

-ns
  不检查模板更新（离线环境用）。

-dast
  DAST 模式，对目标做主动 fuzz（表单、参数），比被动匹配模板更主动，但流量大得多。

-fuzz
  对 fuzz 类模板做批量参数注入。

-headless
  启用无头浏览器，跑需要 JS 渲染的模板。

-code
  启用多协议代码模板（Go 写的本地检查逻辑），能做的事更多，也意味着模板能执行代码，注意来源。

### 配置与杂项

-config <文件>
  用配置文件代替一长串参数。

-env-vars
  把环境变量暴露给模板。

-s <会话文件>
  会话文件，配合 -resume 用。

-duc
  禁用runner的更新检查（老版本参数）。新版统一用 -ns / 环境变量。

## 示例

### 最小可用：单目标跑高危

```bash
nuclei -u https://target.com -severity critical,high -silent
```

先看要命的，出结果再回头看中低危。别一上来就跑全量，浪费时间也浪费时间窗口。

### 批量资产扫描并落盘

```bash
nuclei -l urls.txt -severity critical,high,medium -rl 100 -c 20 -o result.txt -jsonl -je result.jsonl
```

-rl 100 是给生产环境的礼貌值。结果同时存文本和 JSON，后者方便二次处理。

### 按技术栈挑模板

```bash
nuclei -l urls.txt -tags apache,nginx,spring -silent
```

已知目标跑 Spring，就别浪费时间在 WordPress 模板上。

### 带认证态扫后台

```bash
nuclei -l urls.txt -H "Cookie: JSESSIONID=xxxx" -H "Authorization: Bearer xxx" -severity high,critical
```

认证后的漏洞（越权、任意文件读取）只有带登录态才能测出来。

### 排除噪音大的模板

```bash
nuclei -l urls.txt -etags dos,fuzz,brute-force -rl 50
```

fuzz 和 brute-force 类模板请求量极大，且经常是误报，生产环境直接排掉。

### 挂 Burp 看流量

```bash
nuclei -u https://target.com -proxy http://127.0.0.1:8080 -nc
```

想搞清楚某个模板到底发了什么，用代理抓一遍比读 yaml 快。

### 只跑单个 CVE

```bash
nuclei -l urls.txt -t cves/2021/CVE-2021-44228.yaml -silent
```

确认资产版本范围后精确打击，比全量扫快得多也安静得多。

### 出交付报告

```bash
nuclei -l urls.txt -severity critical,high -markdown-export ./report -o summary.txt
```

markdown-export 按主机分文件，稍微整理就能交付。

### 断点续跑

```bash
nuclei -l urls.txt -resume resume.cfg -severity high,critical
```

扫几千个 URL 时，中途被打断是常态。加上 -resume 就不用重头再来。

### 离线/内网环境

```bash
nuclei -l urls.txt -ns -t ./my-templates/ -silent
```

-ns 关掉模板更新检查，-t 指本地模板目录。完全断网也能跑。

## 笔记

### 先降速再谈覆盖

`-rl` 默认 150，看着不高，但每个模板可能发好几个请求，实际 QPS 是几倍。**在客户生产环境一律从 -rl 30 起步**，观察业务监控没有异常再往上加。

打挂了业务，报告写得再漂亮也没用。

### 误报怎么处理

nuclei 的模板质量参差不齐，`fuzz` 和 `default-login` 类误报率最高。处理顺序：

1. `-severity` 只跑 high/critical
2. `-etags fuzz,dos` 排掉噪音
3. 出结果后人工复核：`curl` 一遍验证，别看报告直接下结论

模板里带 `matchers-condition: and` 的相对可信，单个 `word` 匹配的基本都要复核。

### 模板版本很重要

新版模板用了新的 DSL 语法，老版 nuclei 会直接报错跳过。跑之前先确认：

```bash
nuclei -version
nuclei -ut        # 更新模板
```

反过来，老模板在新版上一般还能跑。所以"更新到最新"通常是安全的。

### -silent 会藏掉错误

`-silent` 只输出结果，模板加载失败、目标连不上这些都不显示。**第一次跑一个新清单时不要加 -silent**，先看看有没有大批量的连接错误（可能是网络策略挡了，或者目标全是 403）。

### 授权与合规

这个工具在护网/授权测试里是标配，但它本质是自动化扫描器。运行前确认：

- 有书面授权，且授权范围包含"漏洞扫描"
- 限速参数已设置
- 结果落盘位置符合数据管理要求

## 输出格式提醒

`-jsonl` 出来的每行是一个完整 JSON，用 jq 处理很顺手：

- 看命中的主机：`jq -r '.host' result.jsonl | sort -u`
- 看模板分布：`jq -r '.template-id' result.jsonl | sort | uniq -c | sort -rn`
- 只要高危：`jq -c 'select(.info.severity=="critical")' result.jsonl`
