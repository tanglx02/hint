# hint

**终端命令速查工具 —— 把「看不懂、记不住、不沉淀」一次解决。**

![release](https://img.shields.io/github/v/release/tanglx02/hint?color=2ea043)
![license](https://img.shields.io/github/license/tanglx02/hint?color=blue)
![go](https://img.shields.io/badge/Go-1.22%2B-00ADD8?logo=go)

A tiny offline CLI that renders your own notes about other CLI tools — Chinese help translation, examples, and pitfalls — with proper CJK-aware terminal layout. **Read-only by design: it never executes anything.**

- **帮助翻译** — 英文 `--help` 的中文版，参数与说明对齐成两栏
- **示例** — 常用命令 + 中文说明，命令单独成块，方便照着敲
- **笔记** — 你自己的踩坑记录，自由 markdown（标题/粗体/列表/表格/引用都能渲染）
- 长内容分页、可搜索、窗口缩放自动重排，中英文混排按 2 列宽算
- **零第三方依赖**，纯 Go 标准库，静态单文件；Windows / Linux（含 ARM64）/ macOS
- 数据就是 markdown：**加文件 = 加内容，加目录 = 加分类**，不用重新编译

```
hint                       # 分类 → 工具 → 详情
hint nmap                  # 直接看某个工具
hint nmap 笔记              # 直接跳到笔记那一节
```

---

## 目录

- [它解决什么问题](#它解决什么问题)
- [安装](#安装)
  - [Windows](#windows)
  - [Linux（含 ARM64）](#linux含-arm64)
  - [macOS](#macos)
  - [从源码编译](#从源码编译)
- [环境变量配置](#环境变量配置)
  - [Windows 配 PATH 和 HINT_HOME](#windows-配-path-和-hint_home)
  - [Linux 配 PATH 和 HINT_HOME](#linux-配-path-和-hint_home)
  - [数据到底读的是哪一份](#数据到底读的是哪一份)
- [用法](#用法)
- [加内容](#加内容)
- [数据格式](#数据格式)
- [备份](#备份)
- [安全边界](#安全边界)
- [设计取舍](#设计取舍)
- [开发](#开发)
- [已知限制](#已知限制)

---

## 它解决什么问题

1. 常用工具（渗透测试、Linux 命令、运维工具）的 help 是英文的，读起来慢、容易误解
2. 参数记不住，每次都要重新 `--help` 翻一遍
3. 自己踩过的坑没有沉淀，换个工具又忘

所以这个工具只做三件事：把英文 help 翻成中文给你看、把常用命令连说明一起列出来、把你自己的笔记存在同一个地方。它**不执行任何命令**，也不联网。

自带 5 个渗透方向的样例（nmap / nuclei / ffuf / certipy / secretsdump），可以直接当录入模板用。

---

## 安装

### Windows

**1. 下载**

从 [Releases](https://github.com/tanglx02/hint/releases/latest) 下载 `hint-windows-amd64.exe`，重命名为 `hint.exe`。

**2. 放到一个固定目录**

建议不要放桌面、不要放下载目录，找个干净的位置，比如：

```
E:\tools\hint\
  hint.exe
  data\        ← 首次运行可以不带，程序会自动释放样例数据
```

**3. 配环境变量**（见下面的 [Windows 配 PATH 和 HINT_HOME](#windows-配-path-和-hint_home)）

**4. 验证**

```cmd
hint version
hint where -a
hint
```

> ⚠️ Windows 10 1511 之前的老系统不支持虚拟终端序列，颜色和方向键可能不正常，功能不受影响。

### Linux（含 ARM64）

**1. 下载对应架构**

```bash
# x86_64 / amd64
wget https://github.com/tanglx02/hint/releases/latest/download/hint-linux-amd64

# ARM64（Armbian、树莓派、鲲鹏等）
wget https://github.com/tanglx02/hint/releases/latest/download/hint-linux-arm64
```

**2. 装到 PATH 里**

```bash
# 只给自己用（推荐，不需要 root）
mkdir -p ~/.local/bin
install -m 755 hint-linux-amd64 ~/.local/bin/hint

# 或者全局，需要 sudo
sudo install -m 755 hint-linux-amd64 /usr/local/bin/hint
```

`install` 比 `cp` 好：一步搞定权限，不用再 `chmod +x`。

**3. 配环境变量**（见下面的 [Linux 配 PATH 和 HINT_HOME](#linux-配-path-和-hint_home)）

**4. 验证**

```bash
hint version
hint where -a
file $(command -v hint)     # 确认是 ARM64/aarch64 还是 x86-64
```

### macOS

```bash
wget https://github.com/tanglx02/hint/releases/latest/download/hint-darwin-arm64   # Apple Silicon
# 或 hint-darwin-amd64（Intel）
install -m 755 hint-darwin-arm64 /usr/local/bin/hint
```

首次运行会被 Gatekeeper 拦（未签名），执行一次：

```bash
xattr -d com.apple.quarantine /usr/local/bin/hint
```

### 从源码编译

需要 Go 1.22+，无第三方依赖：

```bash
git clone https://github.com/tanglx02/hint.git
cd hint

go build -o hint .        # 当前平台
./build.sh                # 一次性交叉编译 5 个平台到 dist/
```

交叉编译 ARM64（比如给 Armbian 板子）：

```bash
GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go build -trimpath -ldflags "-s -w" -o hint-arm64 .
```

---

## 环境变量配置

只涉及两样东西：`PATH`（让任意目录都能敲 `hint`）和 `HINT_HOME`（把数据目录钉死）。

| 变量 | 作用 | 必须吗 |
|---|---|---|
| `PATH` | 让任意目录都能敲 `hint` | 想要的话 |
| `HINT_HOME` | 把数据目录钉死在指定位置 | 建议 |
| `NO_COLOR` | 关掉颜色（任何非空值都生效） | 可选 |

另有 `COLUMNS`：非终端输出（管道、重定向）时用来决定折行宽度，默认 100。

> **配完必须新开一个终端** —— 环境变量不会影响已经打开的窗口。

### Windows 配 PATH 和 HINT_HOME

推荐先按这个布局放好：`E:\tools\hint\hint.exe` + `E:\tools\hint\data\`。

#### 方式一：图形界面（最稳，推荐）

1. `Win + R` → 输入 `sysdm.cpl` → 回车
2. **高级** 标签 → **环境变量**
3. 上半部分「用户变量」里选中 `Path` → **编辑** → **新建** → 填 `E:\tools\hint` → 一路确定
4. 再点 **新建**：变量名 `HINT_HOME`，变量值 `E:\tools\hint\data` → 确定
5. **关掉所有 cmd / PowerShell 窗口，重新打开**

#### 方式二：命令行 `setx`

```cmd
:: 加 PATH（用户级，不影响系统）
setx PATH "%PATH%;E:\tools\hint"

:: 钉死数据目录
setx HINT_HOME "E:\tools\hint\data"
```

> ⚠️ **`setx PATH "%PATH%;..."` 有个坑**：`setx` 会把结果截断在 1024 个字符，PATH 很长时会把后半段吃掉。
> PATH 已经很长的话，用图形界面，或者改用下面的 PowerShell 写法（不受字符限制）。

#### 方式三：PowerShell（不受长度限制）

```powershell
# 追加到用户 PATH
$old = [Environment]::GetEnvironmentVariable("PATH", "User")
[Environment]::SetEnvironmentVariable("PATH", "$old;E:\tools\hint", "User")

# 钉死数据目录
[Environment]::SetEnvironmentVariable("HINT_HOME", "E:\tools\hint\data", "User")
```

#### 验证

```cmd
where hint
echo %HINT_HOME%
hint where -a
```

`hint where -a` 会打印完整查找链，能看到 `HINT_HOME` 那一行被打勾：

```
E:\tools\hint\data
来源: HINT_HOME

查找顺序（先命中先用）:
  ✓ HINT_HOME           E:\tools\hint\data
  · ./data              C:\Users\you\data
  · <exe 同级>/data     E:\tools\hint\data
  · ~/.hint/data        C:\Users\you\.hint\data
```

#### 只想临时试一下

```cmd
:: 只对当前窗口有效，关掉就没了
set PATH=%PATH%;E:\tools\hint
set HINT_HOME=E:\tools\hint\data
hint
```

### Linux 配 PATH 和 HINT_HOME

#### 装到已在 PATH 里的目录（最省事）

`/usr/local/bin` 和 `~/.local/bin` 通常已经在 PATH 里，装进去就不用配：

```bash
sudo install -m 755 hint-linux-arm64 /usr/local/bin/hint   # 全局
install -m 755 hint-linux-arm64 ~/.local/bin/hint          # 仅当前用户
```

确认一下有没有在 PATH 里：

```bash
echo $PATH | tr ':' '\n' | grep -E 'local/bin'
```

没有就往下看。

#### 自定义目录 + 写进 shell 配置

```bash
# 1. 放二进制
mkdir -p ~/apps/hint && install -m 755 hint-linux-arm64 ~/apps/hint/hint

# 2. 写进 shell 配置（bash 用 .bashrc，zsh 用 .zshrc）
cat >> ~/.bashrc <<'EOF'

# hint 终端命令速查
export PATH="$HOME/apps/hint:$PATH"
export HINT_HOME="$HOME/apps/hint/data"
EOF

# 3. 立即生效
source ~/.bashrc
```

想对所有用户生效就写 `/etc/profile.d/hint.sh`（内容同上，路径换成全局路径，比如 `export HINT_HOME=/var/lib/hint/data`）。

#### Armbian / 树莓派这类板子

```bash
uname -m            # 确认是 aarch64
wget https://github.com/tanglx02/hint/releases/latest/download/hint-linux-arm64
install -m 755 hint-linux-arm64 ~/.local/bin/hint
hint version
```

如果是 32 位 ARMv7 系统（`armv7l`），用源码自己编：

```bash
GOOS=linux GOARCH=arm GOARM=7 CGO_ENABLED=0 go build -o hint .
```

#### 验证

```bash
command -v hint
echo $HINT_HOME
hint where -a
```

#### 只想临时试一下

```bash
export PATH="$PWD:$PATH"
export HINT_HOME="$PWD/data"
./hint
```

### 数据到底读的是哪一份

`hint where` 给路径，`hint where -a` 告诉你**为什么**是这一份。四个位置按优先级找，先命中先用：

| 顺序 | 位置 | 什么时候命中 |
|---|---|---|
| 1 | `$HINT_HOME` | 设了就用它；指向不存在的目录会自动释放样例数据 |
| 2 | `./data` | 在仓库目录里运行 |
| 3 | `<exe 同级>/data` | exe 和 data 放在一起，拷到哪都能用 |
| 4 | `~/.hint/data` | 以上都没找到 —— **会自动新建** |

**第 4 条是兜底，也是最容易踩坑的一条**：把 exe 单独拷到别处运行（丢桌面、放进 PATH），
数据就会落到用户目录 —— Windows 上是 `C:\Users\<你>\.hint\data`，而不是你以为的位置。
命中它时程序会在 stderr 打一行提示，不会闷声跑偏。

跑偏了想搬回来：

```bash
hint move E:\hint-data          # 复制过去（不删旧目录）
setx HINT_HOME "E:\hint-data"   # 钉死，新开终端生效
```

`hint move` 只复制不删除 —— 旧目录确认无误后自己删。数据这事不该由程序动手。

---

## 用法

| 命令 | 作用 |
|---|---|
| `hint` | 交互菜单（分类 → 工具 → 详情） |
| `hint <工具>` | 直接进详情，跳过菜单 |
| `hint <工具> <段落>` | 段落可写 `帮助` / `示例` / `笔记` / `全部` |
| `hint list` | 列出全部收录内容 |
| `hint search <关键词>` | 在名称、别名、标签、描述、正文里搜 |
| **`hint --web`** | **起本地网页编辑器（127.0.0.1:7788），批量录入更快** |
| `hint new [名字]` | 新建条目：选分类 → 自动生成骨架 |
| `hint newcat [中文名]` | 新建分类 |
| `hint save` | 自检 + git add/commit/push 一条龙 |
| `hint export [文件.zip]` | 打成 zip 备份（不走 git 时用） |
| `hint check` | 扫描数据里疑似凭据的写法 |
| `hint hooks install` | 给当前 git 仓库装 pre-commit 凭据检查 |
| `hint where` | 打印数据目录（`-a` 看查找顺序） |
| `hint move <目录>` | 把数据搬到别处（只复制，不删旧目录） |

选项：`-a/--all` 三类一起看，`-p/--print` 强制纯文本输出，`-w/--width N` 指定宽度，
`-d/--dir PATH` 临时换数据目录，`-c/--cat` 指定分类，`-s/--summary` 一句话描述，
`-m/--message` 提交说明，`--no-push`，`--no-color`，`--json`。

### 交互界面按键

```
↑↓ / j k     移动            ↵        进入
← / esc      返回上层         /        搜索 / 筛选
1 2 3 4      帮助/示例/笔记/全部
空格 / b     翻页            g / G    跳到首尾
n / N        下一个/上一个匹配
q            退出
```

> 交互界面需要真实终端。管道/重定向时自动退回纯文本输出（不会吐 ANSI 控制符）。

---

## 加内容

不用改代码、不用重新编译。

### 用网页录入（`hint --web`）

条目多了以后，在终端里手敲 markdown 有点慢。起一个本地网页工作台：

```bash
hint --web                 # http://127.0.0.1:7788
hint --web --port 8080     # 换端口（被占用会自动往后找）
```

改完 `Ctrl+S` 直接写回 `data/`，回终端 `hint save` 就提交了。

### 界面

- **顶栏**：全局搜索框，搜工具名、标签，也会搜「帮助 / 示例 / 笔记」的正文，结果带命中的段落和上下文
- **左侧**：分类树（按 `categories.json` 的 order 排序，可折叠、可拖宽），每个分类标题上有 `↑ ↓ ✎ ✕`：上移 / 下移 / 改名改说明 / 删除；列表筛选，黄点表示有未保存改动
- **多标签**：同时打开多个条目互相参照，`Ctrl+W` 关闭；未保存的改动会写进浏览器本地草稿，刷新页面能恢复
- **编辑区**：带行号，三种视图 —— 编辑 / 分屏 / 预览；分屏时右侧是**终端里的真实排版**，边写边看，宽度默认按面板自适应
- **四段落**：帮助 / 示例 / 笔记 / 全部；「全部」按 `hint nmap` 的顺序合并预览
- **源码模式**：不想用表单就点「源码」，直接编辑整份 markdown，保存时原样写回

### 常用操作

| 操作 | 怎么做 |
|---|---|
| 新建条目 | 右上「＋ 新建条目」或 `Ctrl+N` |
| 新建分类 | 左下「＋ 分类」 |
| 改名 / 改说明 / 删除分类 | 分类标题右侧的 `✎` / `✕`；删除时若分类下有条目会先二次确认 |
| 调整分类顺序 | 分类标题右侧 `↑` / `↓`，写入 `categories.json`，与终端顺序一致 |
| 快速跳转到任意条目 / 命令 | `Ctrl+K` 命令面板，支持名称、描述、标签模糊匹配 |
| 移动 / 改名、复制条目 | 条目右上「移动」/「复制」 |
| 插入参数、代码块、列表模板 | 工具栏「插入模板 ▾」 |
| 切换段落 | `Alt+1/2/3/4`（帮助 / 示例 / 笔记 / 全部） |
| 切视图 | `Ctrl+P` 在分屏和纯预览之间切 |
| 收起侧栏 | `Ctrl+B` |
| 深浅主题 | 顶栏 ◐ 按钮，或 `Ctrl+K` 搜「主题」 |

也可以直接贴链接：`http://127.0.0.1:7788/?open=recon/nmap.md` 会打开指定条目。

### 安全边界

- 保存前自动跑凭据自检，命中先弹警告，确认后才写（`force`）；原文模式同样拦
- 保留你自己往 frontmatter 里加的自定义字段，移动 / 复制条目也不会丢
- 服务只监听 `127.0.0.1`，不对外网开放，也没有账号密码（本机工具，同机用户可见）
- 所有写操作都要求 `application/json` 并校验 `Origin`，别的网页没法跨站往你的数据里塞东西
- 路径做双重校验，只接受数据目录内的 `.md`，`../` 穿越直接 400

### 加工具：一条命令

```bash
hint new                    # 交互式：问名字 → 列分类让你选 → 生成文件
hint new sqlmap             # 名字先给，剩下的还是问
hint new sqlmap -c vulnscan -s "SQL 注入检测"    # 全参数，脚本里用
```

```
选择分类（直接回车 = 1）
  1) 信息收集         recon
  2) 漏洞扫描         vulnscan
  ...
  n) 新建分类
```

生成后直接告诉下一步怎么走：

```
✓ 已创建 sqlmap  （分类：漏洞扫描）
  文件  data/vulnscan/sqlmap.md

    写内容   notepad "E:\tools\hint\data\vulnscan\sqlmap.md"
    看效果   hint sqlmap
    备份     hint save
```

骨架来自 `data/_template.md` —— **嫌格式不顺眼就改那个文件**，以后 `hint new` 生成的就是你的风格。

### 加分类：一条命令

```bash
hint newcat 云原生                # 目录名自动生成，中文名进配置
hint newcat 云原生 cloud           # 自己指定 ASCII 目录名
hint newcat 云原生 cloud -s "K8s 与容器编排"
```

建目录 + 写 `categories.json` 一步做完。新建的空分类会立刻出现在 `hint new` 的分类列表里。

> **为什么目录名必须 ASCII**：Windows 控制台默认 GBK 代码页，中文目录名在老 cmd、部分 SSH 客户端下会读不到或乱码。中文名一律放 JSON 配置里。

### 也可以手写：直接丢 md 文件

在 `data/<分类目录>/` 下丢一个 md 文件即可，下次运行就出现在列表里：

````markdown
---
name: sqlmap
aliases: [sqlmap, smap]
tags: [注入, SQL, 数据库]
summary: 自动化 SQL 注入检测与利用
order: 100
---

## 帮助

### 目标指定

-u <URL>
  目标地址。说明缩进两个空格，写多行会自动折行对齐。

--batch  一行写法也可以，键和说明之间空两格以上

## 示例

### 最省事的用法

```bash
sqlmap -u "http://target/item?id=1" --batch
```

`--batch` 全程用默认答案，不打断你。

## 笔记

自由写。标题、**粗体**、`行内代码`、列表、表格、引用都能渲染。
````

---

## 数据格式

### frontmatter（极简 YAML 子集）

支持 `key: value`、`key: [a, b]`、短横线列表三种写法。程序**只认识**这几个键：
`name` / `aliases` / `tags` / `summary` / `order`，其余忽略（可以随便备注）。`name` 缺省时用文件名。

### 三节正文

`## 帮助` / `## 示例` / `## 笔记`，按标题关键词识别（也认 `## help`、`## 参数`、`## 用法`、`## examples`）。
识别不出的二级标题会被并入笔记，不会丢内容。

### 「帮助」节的结构化格式

这一节不是普通 markdown —— 程序按固定规则解析成**参数 → 说明**的对应关系，所以才能排成对齐的两栏（而不是在终端里必然错位的表格）：

```
### 分组名            ← 可选，给参数分组

-p <端口范围>          ← 顶格写的是「键」
  说明文字…            ← 缩进 2 空格起的是「说明」，可以多行

-sV  一行写法          ← 键和说明之间用 2 个以上空格（或 Tab）分隔
```

规则：

- `###` 开头 = 分组标题
- 顶格行 = 一个键；后面缩进的行 = 该键的说明
- 键 + 说明写一行：中间 2 个以上空格 / Tab / 或「1 个空格 + 中文」
- 不像键的行（整句中文）当作分组说明，灰色显示
- 缩进但没有归属的行，能拆成「键 + 中文说明」就自动升级成子参数条目

写错了不会崩，只会排得丑 —— 跑一次 `hint <工具>` 看一眼就知道。

---

## 备份

数据全在 `data/` 下，用 git 管起来就能 push 到 GitHub / Gitee / 自建 git。

```bash
hint save                          # 自检 + 提交 + 推送，说明自动带时间戳
hint save -m "加了 sqlmap 的笔记"   # 自己写说明
hint save --no-push                # 只提交，不推
```

`hint save` 会先跑一遍凭据自检，扫到疑似凭据就**拒绝提交**。

第一次用先配远端：

```bash
git init && hint hooks install
git remote add origin https://github.com/<你>/hint-data.git
hint save
```

不走 git 的话：

```bash
hint export                        # → hint-backup-20261201-1541.zip
hint export D:\backup\hint.zip
```

zip 里是完整的 `data/`（带 `data/` 前缀），解压到任意仓库根目录就是一份可用数据。

> **关于隐私**：这个仓库本身就可以当你的速查仓库用 —— 里面存的是「命令怎么用」，
> 公开没有负担，别人还能受益。只有一类东西要注意：**具体项目的目标信息**
> （真实域名、内网网段、客户名、跑出来的凭据）。`hint check` 能扫出凭据类的写法，
> 但扫不出「这台机器是谁的」。真需要记这类东西，再开一个私有仓库，用 `HINT_HOME` 指过去：
>
> ```bash
> setx HINT_HOME "D:\hint-notes\data"    # 之后 hint 只读写这一份
> ```

---

## 安全边界

这是**查**的工具，不是**跑**的工具。

- **笔记里的命令永远不会被执行**：程序里没有任何地方把数据内容当成命令去跑，也没有 shell 调用
- 唯一的 `os/exec` 用在 `hint save`：只调 `git`，只跑 `add` / `commit` / `push` 三个写死的子命令，
  参数以 argv 数组传递、不经过 shell、不做字符串拼接。就算提交信息里带了 `; rm -rf /`，那也只是一句文案
- 完全离线，不联网、不调用任何 LLM
- 帮助翻译是**人写的**内容，不是机器翻译

### 凭据自检

笔记里容易记下 `password=xxx`、目标 IP、哈希这类东西。`hint check` 会扫这些模式：

明文密码 / 中文密码 / 令牌 / API Key / 私钥 / SSH 密钥 / NTLM 哈希 / bcrypt / 连接串凭据 / AWS Key

命中时**只显示类型和遮蔽后的片段**（`passwo******456`），不会把完整凭据打到终端或日志里。

临时放行：在该行任意位置加 `hint:allow`。

```bash
hint hooks install     # 装 pre-commit 钩子，有命中就拦下提交
```

---

## 设计取舍

| 项 | 选择 | 理由 |
|---|---|---|
| 依赖 | **零第三方**（仅 Go 标准库） | 「纯净电脑 clone 就 run」。终端 raw 模式自己用 `syscall` 调 console/termios，代价是三个平台各一个小文件 |
| 帮助节 | 固定排版，不用 markdown 表格 | 表格在终端里宽度不可控、参数说明又长，必然错位。改成「键列 + 说明列」自适应两栏，窄屏（<52 列）自动转上下堆叠 |
| 笔记节 | 自写 markdown 渲染器 | 引第三方库会带一堆用不上的语法和依赖树；自己写只实现真正会用到的语法，还能把「中文按 2 列、标点不落行首」做进去 |
| 数据 | 纯 markdown + frontmatter | 程序坏了也能 `cat` 出来读，git diff 可读 |
| 分类 | `categories.json` + 目录自描述 + 目录名兜底 | 「加分类 = 加目录或加配置」，两种都支持，不加也能跑 |
| 数据目录 | 四级查找 + 内置样例自动释放 | 单 exe 也能跑；命中兜底时给提示，避免数据分叉 |
| 分页 | 自己实现的滚动视图 | 调系统 `less` 在 Windows 上不一定有；自己画还能保住颜色和重排 |
| 窗口变化 | 每次重绘都按当前宽度重新渲染 | 比缓存结果 + 重新折行简单，也不会出现折行后颜色丢失 |

---

## 开发

```bash
go build -o hint .        # 编译
go test ./...             # 测试
go vet ./...              # 静态检查
./build.sh                # 交叉编译 5 个平台到 dist/
```

```
main.go              命令行入口、参数解析、子命令分发
cmd_new.go           hint new / newcat：生成骨架、选分类、登记分类
cmd_save.go          hint save / export：git 提交与 zip 打包
cmd_move.go          hint move：数据目录搬迁
cmd_web.go           hint --web：起本地网页编辑器
paths.go             数据目录查找 + 内置样例释放
data/                ★ 数据（唯一需要维护的部分）
  categories.json    分类定义
  _template.md       hint new 用的骨架模板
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
  scaffold/          条目骨架生成
  web/               本地网页编辑器（net/http + embed，单页无框架）
```

依赖单向：`main → tui → render → md → width/theme`，`store` 不依赖渲染层。
想换 UI 只动 `tui`，想换排版只动 `render`/`md`。

测试覆盖：数据加载与别名解析、加文件即时生效、新建分类不丢原有字段、生成的骨架能直接被识别、
凭据自检四类模式、界面在 5 种窗口尺寸下不超宽不崩、
Web 接口的增删改查与路径穿越/跨站拦截。

发版（任选其一）：

```bash
./release.sh v1.0.1 "修了 xxx"   # 本地一键：测试 → 编译 → 打 tag → 建 Release
```

或者手动：

```bash
git tag v1.0.1 && git push origin v1.0.1
```

脚本会依次跑：`go vet` → `go test` → 交叉编译 5 个平台 → 生成 `SHA256SUMS` → 打 tag → `gh release create`。

---

## 已知限制

- 交互界面需要真实终端；管道/重定向自动退回纯文本
- 极窄窗口（< 46 列）下个别超长选项名（`--min-parallelism / --max-parallelism <数量>`）会超出边界 —— 选项名不能断行，断一半反而没法读
- 中文输入法在交互界面搜索框里输入中文，取决于终端本身（Windows Terminal 正常，老 conhost 不稳）。命令行参数传中文没问题
- 没做全文索引，`hint search` 是线性扫描 —— 几百个文件规模下毫秒级，不值得上索引
- 样例数据是渗透测试方向的，中文翻译由项目作者手写，如有偏差欢迎提 issue 修正

---

## License

[MIT](LICENSE)

## 免责声明

这个工具只用于**查阅**命令用法，不执行任何命令，也不提供攻击能力。
收录的样例内容仅作学习与授权测试参考。请勿在未授权的目标上使用文中提到的任何工具 —— 后果自负。
