# hint — 终端命令速查

把「看不懂、记不住、不沉淀」三件事一次解决的小工具：**只查，不跑**。

```
hint                 # 分类 → 工具 → 详情
hint nmap            # 直接跳到 nmap
hint nmap 笔记        # 直接跳到笔记那一节
```

- **帮助翻译**：英文 help 的中文版，参数和说明对齐成两栏，不靠 markdown 表格（表格在终端必错位）
- **示例**：常用命令 + 中文说明，命令单独成块，方便照着敲
- **笔记**：你自己的踩坑记录，自由 markdown，标题/粗体/列表/表格/引用都能渲染
- 长内容自动分页，可搜索、可跳转；改窗口大小自动重排
- 中英文混排按 2 列宽算，不会错位

零第三方依赖，纯 Go 标准库，静态编译单文件。数据是纯 markdown，程序坏了也能直接 `cat`。

---

## 安装

```bash
git clone <本仓库> && cd hint
./build.sh              # 生成 dist/ 下的多平台二进制
# 或只编当前平台
go build -o hint .
```

Windows 下把 `hint.exe` 放到 `PATH` 里任意目录即可。Linux/ARM64（Armbian 等）：

```bash
GOOS=linux GOARCH=arm64 go build -o hint .
```

### 换电脑

仓库 clone 下来，`go build` 一次就能用 —— 数据就是仓库里的 `data/` 目录，没有数据库、没有安装步骤、没有配置文件目录。

如果只想要「一个 exe + 一份数据」，把 `dist/hint.exe` 和 `data/` 放同一个目录也行。

### 数据到底读的是哪一份

`hint where` 给路径，`hint where -a` 告诉你**为什么**是这一份：

```
D:\hint-data
来源: HINT_HOME

查找顺序（先命中先用）:
  ✓ HINT_HOME            D:\hint-data
  · ./data               E:\work\hint\data
  · <exe 同级>/data      D:\tools\hint\data
  · ~/.hint/data         C:\Users\you\.hint\data
```

四个位置按顺序找，先命中先用：

| 顺序 | 位置 | 什么时候命中 |
|---|---|---|
| 1 | `$HINT_HOME` | 设了就用它；指向不存在的目录会自动释放样例数据 |
| 2 | `./data` | 在仓库目录里运行 |
| 3 | `<exe 同级>/data` | exe 和 data 放在一起，拷到哪都能用 |
| 4 | `~/.hint/data` | 以上都没找到 —— **会自动新建** |

**第 4 条是兜底，也是最容易踩坑的一条**：把 exe 单独拷到别处运行（丢桌面、放进 PATH），数据就会落到用户目录 —— Windows 上是 `C:\Users\<你>\.hint\data`，而不是你以为的仓库里。所以命中它时程序会在 stderr 打一行提示，不会闷声跑偏。

真跑偏了，一条命令搬回来：

```bash
hint move E:\hint-data          # 复制过去（不删旧目录）
setx HINT_HOME "E:\hint-data"   # 钉死，新开终端生效
```

`hint move` 只复制不删除 —— 旧目录确认无误后自己删。数据这事不该由程序动手。

---

## 命令

| 命令 | 作用 |
|---|---|
| `hint` | 交互菜单（分类 → 工具 → 详情） |
| `hint <工具>` | 直接进详情，跳过菜单 |
| `hint <工具> <段落>` | 段落可写 `帮助`/`示例`/`笔记`/`全部` |
| `hint list` | 列出全部收录内容 |
| `hint search <关键词>` | 在名称、别名、标签、描述、正文里搜 |
| **`hint new [名字]`** | **新建条目：选分类 → 自动生成骨架** |
| **`hint newcat [中文名]`** | **新建分类** |
| **`hint save`** | **自检 + git add/commit/push 一条龙** |
| **`hint export [文件.zip]`** | **打成 zip 备份（不走 git 时用）** |
| `hint check` | 扫描数据里疑似凭据的写法 |
| `hint hooks install` | 给当前 git 仓库装 pre-commit 凭据检查 |
| `hint where` | 打印当前生效的数据目录（`-a` 看查找顺序） |
| **`hint move <目录>`** | **把数据搬到别处（只复制，不删旧目录）** |
| `hint init [目录]` | 把内置样例数据释放出来（默认 `./data`） |

选项：`-a/--all` 三类一起看，`-p/--print` 强制纯文本输出，`-w/--width N` 指定宽度，`-d/--dir PATH` 临时换数据目录，`-c/--cat` 指定分类，`-s/--summary` 一句话描述，`-m/--message` 提交说明，`--no-push`，`--no-color`，`--json`（check 用）。

### 交互界面按键

```
↑↓ / j k     移动            ↵        进入
← / esc      返回上层         /        搜索 / 筛选
1 2 3 4      帮助/示例/笔记/全部
空格 / b     翻页            g / G    跳到首尾
n / N        下一个/上一个匹配
q            退出
```

---

## 加内容（不用改代码、不用重新编译）

### 加工具：一条命令，骨架自动生成

```bash
hint new                    # 交互式：问名字 → 列分类让你选 → 生成文件
hint new sqlmap             # 名字先给，剩下的还是问
hint new sqlmap -c vulnscan -s "SQL 注入检测"    # 全参数，脚本里用
hint newcat 云原生           # 新建分类：目录名自动生成，也可手动指定
```

输出长这样：

```
✓ 已创建 sqlmap  （分类：漏洞扫描）
  文件  /path/to/data/vulnscan/sqlmap.md

  下一步：
    写内容   notepad "/path/to/data/vulnscan/sqlmap.md"
    看效果   hint sqlmap
    备份     hint save
```

要点：

- **不用记格式**，写错也不会崩，最差只是排得丑
- 骨架来自 `data/_template.md` —— **想换成自己的格式就改那个文件**，下次 `hint new` 生成的就是你的风格
- 它不会自动打开编辑器（除了 `hint save` 里那几个 git 命令，这个工具不启动任何外部程序），而是把打开命令打出来给你粘
- 分类也可以临时新建：选分类时输入 `n`

### 加分类：一条命令

```bash
hint newcat 云原生              # 目录名自动取 cat6 这种，中文名进配置
hint newcat 云原生 cloud         # 自己指定目录名
hint newcat 云原生 cloud -s "K8s 与容器编排"
```

它会建目录 + 写进 `data/categories.json`，两步都做了。新建的空分类会立刻出现在 `hint new` 的分类列表里（但浏览菜单里只显示有内容的分类，不占地方）。

### 也可以手写：直接丢一个 md 文件

不想用命令就在 `data/<分类目录>/` 下丢一个 md 文件，下次运行就出现在列表里。
下面这份就是最小可用的样子（`hint new` 生成的和它同构）：

````markdown
---
name: nmap
aliases: [nmap, nm]
tags: [扫描, 端口]
summary: 端口扫描与服务识别的事实标准
order: 10
---

## 帮助

### 目标指定

-p <端口范围>
  只扫描指定端口。例：-p 22,80,443 / -p- 全端口

-sV            探测服务版本（一行写法，键和说明之间至少 2 个空格）

## 示例

### 快速扫常见端口

```bash
nmap -sS -Pn -T4 10.0.0.1
```

-Pn 跳过存活检测，-T4 是内网推荐时序。

## 笔记

自由写。标题、**粗体**、`行内代码`、列表、表格、引用都能渲染。
````

### 手写分类（等价于 newcat 干的事）

在 `data/` 下建一个**ASCII 名字**的目录，条目放进去即可。想在菜单里显示中文名，二选一：

1. 在 `data/categories.json` 里登记 `{"id": "recon", "name": "信息收集", "order": 10}`
2. 在该目录里放一个 `category.json`：`{"name": "信息收集", "order": 10, "desc": "扫端口"}`

两处都没有也能用，只是显示名会退回目录名。

> **为什么目录名必须 ASCII**：Windows 控制台默认 GBK 代码页，中文目录名在老 cmd、部分 SSH 客户端下会读不到或乱码。中文名一律放在 JSON 配置里，这是硬约束 C4 的落法。

---

## 数据格式细节

### frontmatter（极简 YAML 子集）

支持 `key: value`、`key: [a, b]`、短横线列表三种写法，`name` 缺省时用文件名。程序**只认识**这几个键：`name` / `aliases` / `tags` / `summary` / `order`，其余忽略（可以随便备注）。

### 三节正文

`## 帮助` / `## 示例` / `## 笔记`，用标题里的关键词识别（也认 `## help`、`## 参数`、`## 用法`、`## examples` 等）。识别不出的二级标题会被并入笔记，不会丢内容。

### 「帮助」节的结构化格式

这一节不是普通 markdown，程序按固定规则解析成**参数 + 说明**的对应关系，所以才能渲染成对齐的两栏：

```
### 分组名            ← 可选，用来给参数分组

-p <端口范围>         ← 顶格写的是「键」
  说明文字…           ← 缩进 2 空格起的是「说明」，可以多行

-sV  一行写法         ← 键和说明之间用 2 个以上空格（或 Tab）分隔
```

规则：

- `###` 开头 = 分组标题
- 顶格行 = 一个键；后面缩进的行 = 该键的说明
- 键后面跟 2 个以上空格 / Tab / 或「1 个空格 + 中文」= 键 + 说明写在一行
- 不像键的行（整句中文）会被当作分组说明文字，灰色显示
- 缩进但没有归属条目的行，如果能被拆成「键 + 中文说明」就自动升级成子参数条目

**写错了不会崩，只会排得丑**：跑一次 `hint <工具>` 看一眼就知道。

---

## 设计取舍（与原需求书的差异）

原需求书第七节留了自由度，这里记下实际做了什么、为什么。

| 项 | 选择 | 理由 |
|---|---|---|
| 名字 | `hint` | 四个字母，Windows/Linux 都好敲，不与常见命令冲突 |
| 依赖 | **零第三方**（仅 Go 标准库） | 需求 C3 要「纯净电脑 clone 就run」。终端 raw 模式自己用 `syscall` 调 console/termios，避免 `x/term` 这类依赖；代价是三个平台各一个小文件（`internal/term/`） |
| 帮助节 | **固定排版，不是 markdown 表格** | 需求书建议的这条直接采纳：表格在终端里宽度不可控，参数说明又长，必然错位。改成「键列 + 说明列」自适应两栏，窄屏（<52 列）自动切成上下堆叠 |
| 笔记节 | 自己写的 markdown 渲染器（约 700 行） | 引第三方 markdown 库会带一堆用不上的语法和一个依赖树；自己写只实现笔记里真正会用到的十来种语法，且能把「中文按 2 列、标点不落行首」这类细节做进去 |
| 分类配置 | `categories.json` + 目录自描述 + 目录名兜底 | 需求要求「加分类 = 加目录或加配置」，两种都支持，不加也能跑 |
| 数据目录 | 多级查找 + 内置样例自动释放 | 需求要求「干净 Windows 机器敲命令就能启动」。把 `data/` 编进二进制，找不到数据目录时自动释放到 `~/.hint/data`，单 exe 也能跑 |
| 分页 | 自己实现的滚动视图，不调 `less` | 调系统 `less` 在 Windows 上不一定有；自己画还能保住颜色和重排 |
| 窗口变化 | 每次重绘都按当前宽度重新渲染 | 比缓存渲染结果 + 重新折行更简单，也不会出现「折行后颜色丢失」。空闲时每 200ms 检测一次尺寸变化 |
| 凭据自检 | 正则 + `hint:allow` 行内豁免 | 需求 C5 要「提供自检 + 配 git hook」，没做加密（会破坏 clone 即用和 diff 可读性） |

### 原需求书里被「加强」的地方

- **示例节也做了结构化解析**：把代码块识别成命令、后面跟着的文字识别成说明，命令单独高亮成一块，方便直接复制
- **`--print` 模式**：非终端环境（管道、日志、截图）自动降级为纯文本，不会吐 ANSI 控制符
- **未知工具名给近似建议**：`hint nmapx` 会提示「你是不是想找: nmap」
- **`hint check --json`**：方便塞进 CI 或别的脚本
- **新增与备份也进了命令行**：原需求书只要求「加文件不改代码」，实际做成了 `hint new` / `hint newcat` / `hint save` / `hint export` —— 记格式和改 JSON 这两件事最容易劝退，交给命令做
- **条目骨架可自定义**：`data/_template.md` 就是模板本身，改它等于改 `hint new` 的产出

### 已知限制

- 交互界面需要真实终端。管道/重定向时自动退回纯文本输出。
- 极窄窗口（< 46 列）下，个别超长选项名（如 `--min-parallelism / --max-parallelism <数量>`）会超出边界 —— 选项名不能断行，断了一半反而没法读。正常宽度下不会出现。
- Windows 老系统（Win10 1511 之前）不支持虚拟终端序列，方向键会退化为扫描码处理，颜色可能不显示，功能不受影响。
- 中文输入法在交互界面的搜索框里输入中文，取决于终端本身是否支持（Windows Terminal 可以，老 conhost 不稳定）。命令行参数传中文没问题。
- 没做全文索引，`hint search` 是线性扫描 —— 几百个文件规模下毫秒级，不值得上索引。

---

## 安全边界

这是**查**的工具，不是**跑**的工具。

- **笔记里的命令永远不会被执行**：程序里没有任何地方把数据内容当成命令去跑，也没有 shell 调用
- 唯一的 `os/exec` 用在 `hint save`：只调 `git`，只跑 `add` / `commit` / `push` 三个写死的子命令，
  参数以 argv 数组传递、不经过 shell、不做字符串拼接（`cmd_save.go` 顶部有边界说明）。
  就算提交信息里带了 `; rm -rf /`，那也只是一句提交文案
- 完全离线，不联网、不调 LLM（需求 C2）
- 帮助翻译是**人写的**内容，不是机器翻译
- `hint check` 只读扫描数据文件，不修改任何内容

### 凭据自检

笔记里容易记下 `password=xxx`、目标 IP、哈希这类东西。`hint check` 会扫出这些模式：

明文密码 / 令牌 / API Key / 私钥 / SSH 密钥 / NTLM 哈希 / bcrypt / 连接串里的凭据 / AWS Key

命中时**只看类型和遮蔽后的片段**（`passwo******456`），不会把完整凭据打到终端或日志里。

临时放行的写法：在该行任意位置加 `hint:allow`。

### 配 git 钩子

```bash
hint hooks install     # 在 .git/hooks/ 下写 pre-commit
```

之后每次 commit 前会自动扫一遍，有命中就拦下来。钩子里调的是 `hint`，所以记得把二进制放进 `PATH`（或者改钩子里的路径）。

---

## 代码结构

```
main.go              命令行入口、参数解析、子命令分发
cmd_new.go           hint new / newcat：生成骨架、选分类、登记分类
cmd_save.go          hint save / export：git 提交与 zip 打包
paths.go             数据目录查找 + 内置样例释放
data/                ★ 数据（唯一需要你维护的部分）
  categories.json    分类定义
  recon/nmap.md      工具条目
internal/
  store/             加载 md、解析 frontmatter 与三节正文、分类登记
  render/            三类内容的终端排版（帮助两栏 / 示例 / 笔记）
  md/                markdown 渲染器（CJK 宽度、折行、标点禁则）
  tui/               交互界面：菜单、阅读器、搜索
  term/              终端底层：raw 模式、尺寸、按键（win/linux/darwin 各一）
  width/             显示宽度计算（CJK 按 2 列）
  theme/             ANSI 样式
  audit/             凭据自检 + pre-commit 钩子内容
  scaffold/          条目骨架生成（读 data/_template.md）
```

依赖关系是单向的：`main → tui → render → md → width/theme`，`store` 不依赖渲染层。想换 UI 只动 `tui`，想换排版只动 `render`/`md`。

## 测试

```bash
go test ./...
```

覆盖：数据加载与别名解析、加文件即时生效、新建分类不丢原有字段、生成的骨架能直接被识别、凭据自检四类模式、界面在 5 种窗口尺寸下不超宽不崩。

## 备份

一条命令，自检 + 提交 + 推送：

```bash
hint save                          # 提交说明自动带时间戳
hint save -m "加了 sqlmap 的笔记"   # 自己写说明
hint save --no-push                # 只提交，不推
```

`hint save` 会先跑一遍凭据自检，扫到疑似凭据就**拒绝提交**（比等你 push 完再发现强）。
第一次用要先配远端：

```bash
git remote add origin https://gitee.com/<你>/hint-data.git
hint save
```

没配 git、或者只是想丢一份到网盘：

```bash
hint export                        # → hint-backup-20261201-1541.zip
hint export D:ackup\hint.zip
```

zip 里是完整的 `data/`（带 `data/` 前缀），解压到任意仓库根目录就是一份可用数据。

不管是 push 到 gitee / github / 自建 git（比如那台 Armbian），还是丢 zip，数据全在 `data/` 下，换机 clone 即用。
