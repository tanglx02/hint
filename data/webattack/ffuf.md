---
name: ffuf
aliases: [ffuf]
tags: [爆破, 目录扫描, fuzz, 参数]
summary: 用 Go 写的高速 Web fuzz 器，目录和参数一把梭
order: 30
---

## 帮助

### 核心输入

-u <URL>
  目标 URL，用 FUZZ 标出要替换的位置：-u https://target.com/FUZZ

  位置随意，路径、参数值、子域名、Header 里都能插：https://FUZZ.target.com、https://t.com/?id=FUZZ

-w <字典>
  字典文件。多字典用法：-w dirs.txt:DIR -w ext.txt:EXT，然后在 -u 里用 DIR/EXT 占位。

-X <方法>
  HTTP 方法，默认 GET。POST 时配合 -d。

-d <数据>
  请求体。POST 表单：-d "user=admin&pass=FUZZ"

-H <头>
  自定义头，可重复：-H "X-Forwarded-For: 127.0.0.1"

-b <Cookie>
  Cookie，测后台路径时常用。

### 输出过滤（ffuf 的真正核心）

-mc <状态码>
  只显示这些状态码：-mc 200,204,301,302,403。默认只显示 200-299、301、302、307、401、403、405、500。

-fc <状态码>
  过滤掉这些状态码：-fc 404。最常用的一条。

-fs <大小>
  过滤指定响应大小。404 页面统一返回 162 字节时，-fs 162 一次干掉全部噪音。

-fl <行数>
  按响应行数过滤。

-fw <单词数>
  按响应单词数过滤。

-fr <正则>
  响应体匹配该正则的结果不显示：-fr "not found"。

-mr <正则>
  只在响应体匹配该正则时显示。

-ms <大小范围>
  只显示响应大小在范围内的：-ms 100-200。

-ac
  自动校准。先发一批随机路径，学出"默认响应"的特征再自动过滤。**面对自定义 404 页面时这是最省事的做法。**

-acc <自定义校准串>
  自定义校准用的字符串。

-ach
  按响应大小自动校准（老版本参数，新版用 -ac 即可）。

### 递归与扫描控制

-recursion
  递归扫描。发现目录就继续往里扫。

-recursion-depth <层数>
  递归深度，默认 0（无限，别这么用）。实际给 2-3 就够。

-recursion-strategy default|greedy
  递归策略：default 只对目录递归，greedy 对任何命中都递归（更全面，也更容易失控）。

-e <扩展名>
  自动追加扩展名：-e .php,.bak,.zip。会显著增加请求量。

-ic
  忽略字典里的注释行（# 开头）。

-request <文件>
  从文件读原始 HTTP 请求。想完全复刻 Burp 里的一个请求时用（把请求存成文件，FUZZ 标位置）。

-request-proto https
  请求文件里的协议，配合 -request 用。

-ignore-body
  不读响应体，只看状态码和头。提速明显，但用不了 -fs/-fr。

### 并发与速率

-t <线程>
  并发线程数，默认 40。内网 100 也扛得住，公网 30-50 比较稳。

-p <延迟>
  每个请求之间的延迟，支持范围随机：-p 0.1-0.5。过 WAF 必加。

-rate <每秒请求数>
  全局限速。-rate 50 比调 -t 更精确。

-timeout <秒>
  单请求超时，默认 10。

-maxtime <秒>
  整个任务最长跑多久，到点强制停。

-maxtime-job <秒>
  单个 job（一轮字典遍历）最长多久。

-sa
  遇到错误（连接失败等）直接停。

### 匹配模式

-mode clusterbomb|sniper|pitchfork
  多字典组合方式：

- clusterbomb：笛卡尔积，所有组合都试（默认）
- sniper：逐个字典轮换
- pitchfork：多个字典同步推进

### 输出

-o <文件>
  结果写文件。

-of <格式>
  输出格式：json / ejson / html / md / csv / all。

-od <目录>
  把所有响应体存到目录，逐个看。

-or
  不要每次运行都重建输出文件（追加模式）。

-v
  详细模式，把每个请求和响应都打出来（慢，但排查问题必需）。

-silent
  只输出结果。

-noninteractive
  关掉交互式控制台（CI/脚本里用）。

-c
  彩色输出。

## 示例

### 基础目录扫描

```bash
ffuf -u https://target.com/FUZZ -w /usr/share/wordlists/dirb/common.txt -mc 200,301,302,403 -fc 404
```

先用中小字典过一遍，看有没有东西。别一上来就上几万条的字典。

### 面对自定义 404 页面

```bash
ffuf -u https://target.com/FUZZ -w dirs.txt -ac
```

自动校准把"什么都返回 200 但内容一样"的假象过滤掉。比手工试 -fs 快得多。

### 扫后台常见路径 + 指定扩展名

```bash
ffuf -u https://target.com/FUZZ -w dirs.txt -e .php,.bak,.zip,.old -fc 404 -t 50
```

-e 会让请求量翻好几倍，只在确认目标是 PHP 或有备份文件习惯时用。

### 虚拟主机发现

```bash
ffuf -u https://target.com -H "Host: FUZZ.target.com" -w subdomains.txt -fs 0
```

不解析 DNS，直接打同一台 IP 上不同 Host 头，能扫出没做 DNS 记录的内部站点。-fs 0 过滤掉空响应。

### 参数名 fuzz

```bash
ffuf -u "https://target.com/api?FUZZ=1" -w params.txt -mr "success|true" -fc 400
```

找隐藏参数。响应过滤用 -mr 抓关键字，比按大小猜准得多。

### 参数值爆破

```bash
ffuf -u "https://target.com/item?id=FUZZ" -w ids.txt -mc all -fs 1024
```

攻击 IDOR。用 -fs 排掉"默认无权限页"那个固定大小。

### POST 登录爆破

```bash
ffuf -u https://target.com/login -X POST -d "user=admin&pass=FUZZ" -H "Content-Type: application/x-www-form-urlencoded" -mr "登录成功" -t 10 -p 0.3
```

关键在 -mr 定位成功特征，以及 -p 0.3 降速避免触发账号锁定。

### 递归扫目录

```bash
ffuf -u https://target.com/FUZZ -w dirs.txt -recursion -recursion-depth 2 -fc 404 -t 30
```

深度给 2 层就够。3 层以上请求量指数增长，且大多是无意义的空目录。

### 从 Burp 请求文件复现

```bash
ffuf -request req.txt -request-proto https -w params.txt -mc all
```

把 Burp 里的请求原样存文件，FUZZ 标在想变的位置。认证态、特殊头全部原样带上。

### 多字典组合

```bash
ffuf -u https://target.com/DIR/FILE -w dirs.txt:DIR -w files.txt:FILE -mode clusterbomb -fc 404
```

笛卡尔积会非常慢，确定要这么做再用。多数情况下分两轮扫更快。

### 存响应体逐个看

```bash
ffuf -u https://target.com/FUZZ -w dirs.txt -mc 200 -od ./responses
```

命中的响应全部落盘，后面慢慢看内容，不用重新请求。

## 笔记

### -fs 是效率的关键

刚用 ffuf 的人最容易犯的错：扫完几百条结果，全是一样的 404 页面。

**正确流程**：

1. 先请求一个肯定不存在的路径，记下响应大小
2. 或者直接 `-ac` 让它自己学

```bash
curl -s -o /dev/null -w "%{size_download}\n" https://target.com/this-does-not-exist-12345
```

拿到大小就 `-fs <大小>`，噪音立刻消失，结果一眼看完。

### 状态码不是判断标准

很多 WAF 会返回 `200` + 一个"访问被拦截"页面。这时候 -mc 200 反而把垃圾全捞进来了。

**判断依据优先级**：响应大小 → 响应内容关键字 → 状态码。用 `-ms` 或 `-mr` 配合，别只信状态码。

### 线程数别贪

`-t 200` 看着爽，实际后果：

- 目标限速，后半段全是超时（假阴性）
- WAF 直接封 IP
- 自己出口带宽打满

内网 100、公网 40、有 WAF 时 20 + `-p 0.2`，这是比较稳的三档。

### 大字典要先裁

几百万条的字典直接上，绝大多数请求是无意义的。先用响应快的小字典找规律（路径规则、扩展名习惯），再用针对性字典。

`/usr/share/seclists/Discovery/Web-Content/` 下面按场景分好了，比用通用大字典强。

### 中文路径的坑

字典里有中文时，ffuf 会按 UTF-8 直接拼进 URL，多数情况下自动编码没问题。但字典文件本身的编码要对：**UTF-8 无 BOM**。GBK 字典读进来会变成乱码路径，扫出来全是 404。

Windows 上用记事本另存为时注意选 UTF-8，别用"ANSI"。

### 交互模式很有用

运行中按回车进入交互控制台，可以：

- 重新调整过滤器（`fc 404`）
- 看当前进度和命中数
- 保存当前结果

扫到一半发现过滤器写错了，不用重跑，进控制台改就行。

### 合规提醒

目录爆破在授权测试里是常规操作，但它请求量大、日志特征明显。运行前确认授权范围，限速参数必须设，扫描时间尽量避开业务高峰。
