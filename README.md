# 明灯 · 中文古兰经研读

**Mingdeng · Chinese Quran Study** — 单文件 Go 后端 + 内嵌 Web 前端 + 原生服务控制台 + SQLite 研读数据库。

一个可直接运行的离线古兰经研读工具：双击 exe 弹出原生「服务控制台」，自动用系统浏览器打开研读界面；整个程序运行时只有 **一个 exe + 一个数据库文件**，零外部依赖、零网络请求。

<img width="1914" height="932" alt="image" src="https://github.com/user-attachments/assets/2eb5b8cf-8a3a-42df-927b-ec11df6f954c" />

![Go](https://img.shields.io/badge/Go-1.27-00ADD8?logo=go&logoColor=white)
![SQLite](https://img.shields.io/badge/SQLite-FTS5%20trigram-003B57?logo=sqlite&logoColor=white)
![Platform](https://img.shields.io/badge/Platform-Windows-0078D6?logo=windows&logoColor=white)
![Version](https://img.shields.io/badge/Version-1.0.0-b91c1c)

---

## 特性一览

### 研读界面（浏览器打开，内置单页应用）

- **诵读**：114 章目录（按麦加章 / 麦地那章筛选）、章首太斯米、单栏 / 平行对照（最多 4 个译本并排逐节对齐）、研读旁注（当前经节的阿拉伯文乌斯曼体原文）。
- **6 个版本**：马坚、马仲刚、王静斋、仝道章、马金鹏五个中文译本 + 阿拉伯文乌斯曼体原文（哈夫斯传诵，Tanzil 校本）。
- **搜索**：FTS5 trigram 全文索引，中文任意子串检索，支持短语 / AND / OR / 排除语法，按章与启示时期过滤。
- **读经计划**：7 套计划共 730 天——一年 / 半年 / 三月通读、30 卷月读、名篇选读 21 天、短章先读 14 天、主题灵修 30 天；进度打卡与连续诵读统计。
- **主题经文**：15 个主题（认主、礼拜、斋戒、天课、朝觐、坚忍、公义……）各 10 节精选经文。
- **术语与百科**：36 条词条（苏拉、阿亚、太斯米、讨黑德、克而白、希吉拉……）。
- **个人书房**：书签、五色高亮、笔记、章级阅读进度与打卡热力，支持 Markdown 导出。
- **经文卡片**：把经文渲染为可下载的 PNG 海报。
- **界面**：无框架 SPA，明暗主题、衬线显示字体、拱门 / 八角星 / 新月等伊斯兰视觉元素、响应式布局（手机 / 平板 / 桌面）。

### 服务控制台（原生 Win32 窗口，程序打开即见）

- **服务状态**：运行状态、本机 / 局域网访问地址、实时并发、等待队列、累计请求、数据库连接数、运行时长。
- **数据库管理**：`选择数据库…`、`重新载入`；切换前完整校验（结构版本、FTS5 索引），失败自动回退原库并保持服务运行。
- **网络与访问**：`仅本机 127.0.0.1` / `允许局域网 0.0.0.0`；端口（1–65535，`0` 自动分配）；「启动后自动在浏览器打开」开关。
- **性能调优**：`最大并发请求数`（1–512）与 `数据库连接池`（1–64）——修改后**热生效，无需重启**。
- **运维**：`备份数据库`（`VACUUM INTO` 一致性快照）、`打开数据目录`、`恢复默认`、实时运行日志。

---

## 架构

```
┌─────────────────────────── 明灯古兰经.exe（单文件） ───────────────────────────┐
│  main.go                                                                        │
│   ├─ internal/gui      Win32 原生服务控制台（状态、设置、日志、统计）            │
│   ├─ internal/ctrl     服务控制器：配置持久化、启停、热应用、切库/回滚、备份     │
│   ├─ internal/server   HTTP API + 安全头 + 并发限流 + 静态资源（go:embed web）   │
│   └─ internal/database SQLite 访问层：章/节、FTS5 搜索、引用解析、用户数据       │
└─────────────────────────────────────────────────────────────────────────────────┘
                 │ HTTP（127.0.0.1 或 0.0.0.0:17891）
                 ▼
      系统默认浏览器 ── 研读界面 SPA（内嵌于 exe，无外部请求）
                 │
                 ▼
                    quran.db（SQLite，约 15 MB，FTS5 trigram）
```

### 数据库

| 表 | 内容 |
| --- | --- |
| `surahs` | 114 章（阿文名 / 拉丁转写 / 英文名 / 中文名、启示时期、节数、词数、章导读、著名经节、起止卷） |
| `translations` | 6 个译本（含方向 rtl/ltr、许可与来源） |
| `verses` | 37,416 条经文（6 译本 × 6,236 节） |
| `ayah_meta` | 每节的卷（Juz）/ 段（Hizb） / 曼齐勒 / 鲁库 / 叩头标记 |
| `verses_fts` | FTS5 trigram 全文索引（5 个中文译本） |
| `topics` / `topic_ayahs` | 15 主题 150 节 |
| `encyclopedia` | 36 条术语与百科 |
| `reading_plans` / `plan_days` | 7 套计划 730 天 |
| `daily_ayahs` | 31 条每日经文 |
| `bookmarks` / `highlights` / `notes` / `user_plans` / `plan_progress` / `reading_progress` / `reading_activity` / `search_history` | 用户数据 |
| `data_sources` / `meta` | 来源与许可清单、schema 版本 |

---

## 快速开始

### 方式一：下载发行版

1. 从仓库 **Releases** 下载 `明灯古兰经.exe` 与 `quran.db`，放在同一目录。
2. 双击 `明灯古兰经.exe`：弹出「明灯 · 服务控制台」，自动启动本地服务（默认 `http://127.0.0.1:17891/`）并用系统默认浏览器打开研读界面；关闭控制台窗口即退出。
3. 配置文件保存在 `%APPDATA%\MingdengQuran\config.json`。

### 方式二：从源码构建

环境要求：**Go ≥ 1.27**、**CGO 可用的 gcc**；可选 `rsrc`（图标与清单，仓库已含 `rsrc_windows_amd64.syso`）。

```bash
git clone https://github.com/<your-name>/mingdeng.git
cd mingdeng

go mod tidy
go vet -tags "sqlite_fts5" ./...
go test -tags "sqlite_fts5" ./...

# 构建 Windows GUI 发行版（-H=windowsgui 隐藏控制台黑窗）
go build -tags "sqlite_fts5" -trimpath \
  -ldflags "-H=windowsgui -s -w -X main.buildVersion=1.0.0" \
  -o "明灯古兰经.exe" .
```

> `github.com/mattn/go-sqlite3` 需要 `sqlite_fts5` 构建标签，所有 `go build` / `go test` 都必须带 `-tags "sqlite_fts5"`。
> 非 Windows 平台可 `go build -tags "sqlite_fts5" -o mingdeng .` 后用 `-no-gui` 以纯 HTTP 服务方式运行。

### 命令行参数

| 参数 | 说明 |
| --- | --- |
| `-db <路径>` | 指定数据库文件 |
| `-addr <地址>` | 监听地址：`127.0.0.1` 仅本机，`0.0.0.0` 允许局域网访问 |
| `-port <端口>` | 监听端口，`0` 表示自动选择空闲端口 |
| `-concurrency <N>` | 最大并发请求数（1–512） |
| `-no-gui` | 控制台模式：不建窗口、不打开浏览器（Ctrl+C 退出） |
| `-no-browser` | 本次运行不自动打开浏览器（不修改配置） |
| `-web <目录>` | 开发模式：使用磁盘 `web/` 目录而非内嵌资源 |
| `-debug` | 输出请求日志到终端 |
| `-version` | 显示版本号 |

局域网内其他设备访问控制台显示的「局域网访问」地址即可，例如 `http://192.168.1.20:17891/`。

> ⚠️ **安全提示**：`0.0.0.0` 监听模式没有身份认证，请仅在可信内网中开启，并在防火墙中仅对专用网络放行。

---

## 从零重建数据库

```bash
python tools/build_db.py      # 从 data_sources/ 生成 quran.db
python tools/verify_data.py   # 独立校验数据与统计值
```

### 数据来源

| 数据 | 来源 | 许可 / 说明 |
| --- | --- | --- |
| 阿拉伯文乌斯曼体全文与卷/段/叩头标记 | [malekverse/quran-dataset](https://github.com/malekverse/quran-dataset)（v1.2 校正版） | 古兰经原文本身具有公共经典的性质；元数据整理遵循仓库说明 |
| 章元数据（114 章名/转写/启示时期/节数） | [risan/quran-json](https://github.com/risan/quran-json) | 数据集 CC BY-SA 4.0；章元数据源自 Tanzil（CC BY 3.0，逐字使用并保留声明） |
| 五个中文译本（马坚/马仲刚/王静斋/仝道章/马金鹏） | [salaamalykum/quran-semantic-search](https://github.com/salaamalykum/quran-semantic-search) | 仓库代码 MIT；译文权利归各自译者与出版方，转载须署名 |
| 章导读 / 术语百科 / 主题经文 / 每日经文 / 诵读计划 | 本项目自编 `data_sources/curated` | 随项目代码（MIT）一同提供 |

已知缺口（上游如此，不做臆造补写）：马金鹏译本 11 处缺文（53:14 等）、仝道章译本 1 处（24:7），界面显示「此译本此处缺文」。

若将本项目用于公开或商业分发，请按各来源的许可自行核对并保留署名；程序内「关于与数据」页面同样列出了来源与许可。

---

## 仓库结构

```
.
├── main.go                      程序入口：配置、flag、控制器 / GUI / 打开浏览器
├── go.mod / go.sum              Go 模块（module mingdeng）
├── app.manifest                 Windows 应用清单（DPI 感知、长路径）
├── rsrc_windows_amd64.syso      应用图标与清单资源
├── internal/
│   ├── database/                SQLite 访问层（db/models/content/resolve/search/user/system）
│   ├── server/                  HTTP 服务（路由、安全头、并发限流、embed 静态资源）
│   ├── ctrl/                    服务控制器（配置持久化、启停、热应用、备份）
│   └── gui/                     原生 Win32 服务控制台（非 Windows 为占位实现）
├── web/                         前端 SPA（构建时 go:embed 进 exe）
│   ├── index.html  css/  js/  assets/
├── tools/
│   ├── build_db.py              从 data_sources 重建 quran.db
│   └── verify_data.py           数据独立校验
└── data_sources/
    ├── raw/                     原始数据（阿文全文、章元数据、五译本，约 55 MB）
    └── curated/                 自编研读资料 JSON
```

### API 概览

所有接口位于 `/api/v1`，返回 JSON；除 `/api/v1/health` 外均受并发限制保护。

| 分组 | 端点 |
| --- | --- |
| 基础 | `GET /health`、`/bootstrap`、`/daily`、`/daily/{id}`、`/random`、`/resolve?q=` |
| 读经 | `GET /surahs/{id}`、`/passage?surah=&versions=` |
| 搜索 | `GET /search`、`GET/DELETE /search/history` |
| 百科与主题 | `GET /encyclopedia`、`/encyclopedia/{slug}`、`/topics`、`/topics/{slug}` |
| 读经计划 | `GET /plans`、`/plans/{id}`、`POST /plans/{id}/start`、`/plans/{id}/progress`、`DELETE /plans/{id}` |
| 用户数据 | `POST /reading/progress`、`GET /user/summary`、`/annotations`、`/library`、`/export/markdown`、`POST /bookmarks`、`/highlights`、`/notes` |
| 系统 | `GET /system/info`、`POST /system/backup`、`/system/optimize` |

---

## 测试与校验

```bash
go vet -tags "sqlite_fts5" ./...
go test -tags "sqlite_fts5" ./...      # API、限流、控制器测试（需 quran.db）
python tools/verify_data.py            # 校验 quran.db 数据完整性与统计期望值
```

## 说明与限制

- 研读界面面向现代浏览器（Chrome / Edge / Firefox / Safari 近两年版本）。
- 控制台窗口与 GUI 构建仅支持 Windows 10/11 x64；其他平台可用 `-no-gui`。
- 局域网模式无鉴权，请勿暴露到公网。
- 自编章导读、术语、主题等内容仅供参考；译文与原文如有出入，请以阿拉伯原文及学者注释为准。
- 本项目为个人研读工具，不构成宗教教导或教法意见。

## 许可

- 本项目**代码**（Go 源码、前端、构建脚本）与**自编研读资料**以 [MIT License](LICENSE) 开源。
- **经文数据**不适用 MIT 许可：阿拉伯原文按上游声明逐字使用，中文译本权利归各自译者与出版方；再分发时请保留出处与署名。

---

> 若这个项目对你有帮助，欢迎 Star ⭐ 或提交 Issue / PR。
