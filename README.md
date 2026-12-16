# media-dedupe

产品名：**文件去重助手**。本机离线去重工具：**Wails 桌面 App**。

扫描目录中的图片/视频/TXT，找出精确重复（SHA-256）、视觉近似重复（pHash / FFmpeg 抽帧多帧 pHash）与正文近似重复，生成可人工审阅的结果。**不会自动删除任何文件**；App 中删除默认移入系统回收站。

支持从 GitHub Releases 检查更新、下载并替换自身后重启。

## 构建

产品只构建桌面 App，不再发布 CLI 工具（仓库中仍保留 `go/cmd/media-dedupe` 与 `go/internal/cli` 便于本地调试）。

依赖：Go 1.27+（见 `go/go.mod`）、Node 22+、Wails v3.1.0 CLI（`go install github.com/wailsapp/wails/v3/cmd/wails3@v3.1.0`）。视频能力需要系统安装 `ffmpeg` / `ffprobe`。macOS 最低支持 12.0。

### 本机构建

所有构建入口都在 `tools/`，CI 调的也是这两个脚本 —— 本地能复现的东西才允许只在 CI 跑一次。

```bash
tools/build.sh                 # 标准构建：wails3 task package → 组装 dist → 归档
tools/build.sh --package-only  # 只组装与归档（复用已有 go/build/bin 产物）
tools/build.sh -v 1.2.3        # 覆盖版本号（默认取 git tag，无 tag 用 0.0.0-dev）
```

产物：

| 路径 | 内容 |
|---|---|
| `go/build/bin/media-dedupe.app` | wails3 原生产物 |
| `dist/media-dedupe/` | 分发目录（运行时路径契约） |
| `dist/release/media-dedupe_{ver}_darwin_{arch}.zip` | 发布归档，解压后就是 `media-dedupe.app` |
| `dist/release/SHA256SUMS.txt` | 校验和 |

版本号规则：

- `tools/build.sh` 从 `go.mod` 所在的 Go 模块注入 `internal/version.Version`，同时更新 `go/build/config.yml`、`go/build/darwin/Info.plist` 与 Windows 资源文件里的版本号
- 本地无 tag 时为 `0.0.0-dev`；要模拟正式版用 `-v`
- 正式发布由 Actions 在打 `v*` tag 后调用同一个脚本

App 入口：
- `go/main.go`（供 `wails3 task package`）
- `go/cmd/app/main.go`（同逻辑入口）

前端源码位于 `go/frontend/src/`，使用 React + TypeScript + Tailwind CSS + shadcn/ui + Radix；构建产物输出到 `go/frontend/dist/`，由 `frontend` 包 embed。Wails v3 的 TypeScript bindings 生成到 `go/frontend/wailsjs/`（不入库，由 `wails3 task` 自动生成）。

```bash
cd go/frontend
npm ci
npm run build   # 首次需先在 go/ 下执行 wails3 generate bindings -ts -i -d frontend/wailsjs
```

浏览器预览（不连接 Wails，仅用于界面检查）：`npm run dev:mock`。开发热重载：`cd go && wails3 dev`（或 `wails3 task dev`）。

### 发布构建（GitHub Actions）

打 `v*` tag 后由 Actions 产出，并附带 `SHA256SUMS.txt`：

| 平台 | 架构 | 产物 |
|---|---|---|
| macOS | arm64 / amd64 | `media-dedupe_{ver}_darwin_{arch}.zip`（内含 `.app`） |
| Windows | amd64 | `media-dedupe_{ver}_windows_amd64.zip`（单文件 exe，无安装包） |

Windows 为便携版：解压后双击 `media-dedupe.exe` 即可使用，不生成 NSIS 安装程序。
归档名里的平台段是 GOOS（`darwin` / `windows`），与 `internal/updater` 的资产匹配规则同源。

Release tag 须匹配 `vMAJOR.MINOR.PATCH`。

### 生成本地测试媒体

```bash
# 默认约 3000 个，输出到 ./testdata
cd go && go run ./cmd/testdata-gen
```

## 桌面 App 使用

1. 启动 App → 项目列表 →「新建项目」
2. 填写项目名称，手动输入扫描目录，或点击「选择目录」在 Windows / macOS 系统窗口中选择文件夹。取消选择会保留已填路径。创建后可以在「扫描配置」里继续添加目录。
3. 扫描配置：阈值、图片 pHash、视频比对方式、TXT 文本与书名分析、并发
4. 开始扫描 → 进度六阶段（发现文件 / 精确哈希 SHA-256 / 图片 pHash / 视频 / TXT 文本与书名分析 / 分组匹配）；简易模式下视频阶段显示为「视频内容指纹」
5. 重复结果 → 勾选重复组 → **批量删除候选**（各组保留推荐文件，需确认）；或打开组详情逐个勾选副本 → **移入系统回收站**
6. 可忽略组、标记已处理、导出 JSON/HTML/TXT 报告
7. 全局设置：默认删除策略、是否允许永久删除（默认关闭）、FFmpeg 路径
8. 关于与更新：启动后自动检查 GitHub Release；也可手动检查、下载（可选国内加速代理）并重启应用完成更新

### 重复结果页

- **选择**：全选；Shift 连续范围（只增不减，不会清掉此前勾选）；Ctrl（Windows）/ ⌘（macOS）逐个加减；也可直接点击整行。macOS 上 Ctrl+单击被系统转成右键菜单，同样按「单行取反」处理且不会重复触发
- **筛选与排序**：按状态（待处理 / 已忽略 / 已处理 / 全部）、组类型、路径关键字筛选；排序默认按置信度，可切换组号、可释放空间、成员数
- **批量操作**：勾选后底部出现操作条，可「删除候选」（删除各组副本、保留推荐文件）或「忽略勾选组」；打开组详情时副本候选自动勾选

### 视频比对方式

视频有两种判重策略，在扫描配置中切换：

| 模式 | 做法 | 单文件成本 | 能发现 | 发现不了 |
|---|---|---|---|---|
| 精细 | 完整哈希确认精确重复，其余视频抽帧比对 pHash | 未命中精确重复的视频及精确组代表默认抽取 8 帧 | 字节相同副本，以及部分重编码、压缩、裁剪版本、换容器（如 mp4/mkv）的同一素材 | 时长或画幅差异过大的剪辑版本 |
| 简易（默认） | 跳过抽帧，按文件内容指纹判重 | 大文件候选读取首/中/尾各 1 MiB；命中组用 ffprobe 读取元数据 | 字节相同副本（含只改扩展名），但仅采样时可能误判 | 换容器、重编码、压缩、裁剪后的版本 |

两种模式的精确阶段都先按相同文件字节大小、相同媒体类型筛选候选，不再按扩展名隔离。图片近似阶段允许同尺寸的 `.jpg` 与 `.png` 比较；视频精细模式允许时长和画幅接近的 `.mp4` 与 `.mkv` 比较。小于 4 MiB 的文件直接计算完整 SHA-256；其余候选先计算采样指纹，每个文件约读取 3 MiB，总读取量随候选文件数量增长。未变化的文件可复用缓存。简易模式适合移动硬盘上的大容量视频库。

仅采样命中的视频组标记为 `confidence=0.99`，这是结果等级，不代表经过统计验证的 99% 准确率；采样窗口之外的差异可能漏检。可在全局设置中开启「简易模式下用完整文件校验指纹」，或使用 CLI 的 `--video-mode simple --verify-sampled-hash`，对采样命中的候选（含保留文件）补充完整 SHA-256 校验。已有完整哈希会直接复用，确认相同的组为 `confidence=1.00`；已知完整哈希不同的文件不会重新合并，若其采样组加入新成员，则只补充校验缺少完整哈希的成员。

### 默认扫描参数

| 参数 | 默认值 |
|---|---|
| 相似度阈值（pHash / 视频帧） | 0.95 |
| 视频比对方式 | 简易（跳抽帧） |
| 图片 / 视频 / TXT 并发 | 1 / 1 / 2 |
| 视频抽帧数 | 8（可用下限 3） |
| TXT 相似度阈值 | 0.92 |
| 启用图片 / 视频 / TXT | 是 / 是 / 否 |

全局设置里修改的是新建项目的默认值；已有项目以自己的配置为准。

### 安全约束

- 从不自动删除；删除必须用户确认
- 默认模式：系统回收站；永久删除需设置开关 + 弹窗勾选「无法恢复」
- 批量删除按批提交（Windows 单次 `SHFileOperationW` 传多路径，macOS 单次 `osascript` 处理一批），整批失败时只重试仍在原位的路径
- 只有确认文件已不存在才算删除成功：权限错误、IO 错误会明确报错并保留文件，不会误报「已删除」
- 删除目标路径原样透传给系统，不做 `..`、软链的词法折叠，避免删到另一个文件
- 永久删除失败不会静默降级路径之外的逻辑；回收站失败返回明确错误
- 缩略图/帧条仅经本地 `127.0.0.1` mediastore 提供，不暴露任意磁盘路径给 WebView

### 自动更新

- 检查源：GitHub Releases（`like-ycy/media-dedupe`），按当前 OS/Arch 匹配 `media-dedupe-app_{ver}_{goos}_{goarch}.zip`
- 流程：检查 → 下载（进度回调，可选 `ghfast.top` 加速）→ 校验 → 替换自身并重启
- 校验：优先用 Release 资产的 `digest`；缺失时回退到同 Release 的 `SHA256SUMS.txt`；两者都拿不到则**拒绝自动安装**并提示手动下载（附发布页链接）
- 版本比较基于 `internal/version`；本地未注入 tag 时为 `v0.0.0-dev`，会提示有新版本

### App 数据目录

除 Windows WebView2 自行维护的 `EBWebView` 外：

| OS | 路径 | 说明 |
|---|---|---|
| Windows（主用） | `<程序目录>/media-dedupe-cache/` | 与 exe 同级，扫完整项目可直接删除 |
| macOS / 其他（调试） | `~/.media-dedupe/` | 本地只跑少量测试文件 |

```
media-dedupe-cache/          # Windows；macOS 为 ~/.media-dedupe
  settings.json
  projects.json
  recent.sqlite
  projects/{id}/
    cache.sqlite
    thumbs/
    frames/
    reports/
```

CLI 默认缓存同样写在上述根目录（可用 `--cache` 覆盖）。

## 行为说明

- **候选范围**：按媒体类型（图片/视频/TXT）而非扩展名筛选；扩展名只决定解码器
- **出错文件处理**：文件级错误（文件已消失、无权限、坏图/坏视频、媒体解码失败）记录后跳过，不写入缓存、不参与比对，扫描结束前清理其缓存记录与派生数据；进度页分别展示「已跳过文件」「TXT 解码警告」和「预览辅助警告」，后者只是缩略图/抽帧预览生成失败，源文件仍正常参与比对；环境级故障（磁盘 IO、空间不足、只读、句柄耗尽）立即中止扫描并报错。TXT 编码错误保留书名和已确认的精确重复，并单列为「TXT 解码警告」；文件级警告不会让进度归零或让「当前文件」停在旧文件上
- **结果排序**：服务端在分页前按置信度稳定排序，因此跨页顺序一致
- **精确重复**：相同文件字节大小 + 同媒体类型 → SHA-256 全量哈希一致（仅改文件名或扩展名也可命中；重新封装容器通常会改变字节内容）
- **图片近似**：宽高分桶 + pHash 汉明距离比较，不同扩展名（jpg/png）之间也参与比较；跨分辨率召回仍不在本批范围内
- **视频近似**：时长/宽高预筛 + FFmpeg 定点抽帧多帧 pHash（默认 8 帧）；帧按**时间戳**配对，空白/解码失败帧保留帧位而不前移；配对为一对一，采样间隔不同的视频不能靠复用一个帧凑够覆盖率；有效配对帧不足「总帧数一半且至少 3 帧」的视频不判重；抽帧数下限为 3，更少的采样无法满足该下限
- **抽帧全为空**：整段视频的采样点都是空白帧、或短于采样窗口时视为「没有近似特征」，只跳过近似比较，不会把已由 SHA-256 确认的精确重复判为读取失败
- **精确组与近似组融合**：每个精确组保留一个代表文件继续参与近似匹配，命中后把同组副本一起并入近似组，避免"多存一份副本反而少报一条重复"；融合沿用组原有的推荐与判定规则（图片/视频看质量分；TXT 关联组仅设置对照文件，逐对核对）；若推荐项所在格式不支持 pHash（如改名成 `.heic` 的 JPEG），改用组内可计算特征的副本参与近似比较
- **相似度含义**：成员相似度指「与推荐保留文件相比」，无直接比较关系的成员显示 `—`，组置信度取组内最弱的一对；手动更换推荐保留后，其余成员与旧推荐的相似度随之失效，同样显示 `—`；精确组保留扫描时的 1.0 / 0.99（采样指纹确认）
- **路径唯一性**：同一路径、同一文件 ID 不会出现在两个组里；不做大小写合并，`A.jpg` 与 `a.jpg` 在区分大小写的文件系统上是两个文件
- **TXT 四层识别**：先确认原始 SHA-256 精确重复，再识别解码后全文一致、正文近似/可能覆盖、仅书名关联；支持 UTF-8、UTF-8 BOM、GB18030-2000（含旧版私用区映射）、UTF-16 BOM。全文一致仅统一编码、开头 BOM 与换行，保留大小写、空白数量、标点和正文内容。
- **TXT 书名解析**：分离网址、来源、作者、章节范围和版本标记，保留数字书名；前传、番外、上下册、改版等信息会显示在核对依据中。正文候选与书名候选取并集，改名不妨碍内容匹配。
- **TXT 覆盖与关联**：内容覆盖依据有界指纹估计，表示“可能包含”或“部分重叠”，不保证全文完整。仅书名命中不显示正文百分比；关联组的对照文件不代表它能替代所有成员，各文件显示成对依据。候选组会再次读取全文核验连续包含，显示字符位置和额外内容数量，并区分保留空白与忽略空白的证据；这些版本仍需人工核对。
- **自动清理候选**：自动勾选、按组批量删除和可释放空间均只计算明确的 `cleanup_candidate`。TXT 非等价版本为待核对项，需要打开原文件核对后显式选择；更换对照文件不会把它们升级为清理候选。
- **TXT 缓存升级**：v5 会在首次重扫时重新计算旧 TXT 指纹，后续复用未变化文件的指纹和确定性解码失败记录；文件变化或算法升级后重新解析，读盘与权限错误不缓存。全文复核结果按两份文本的哈希与复核算法版本缓存，改名可继续复用；TXT 阶段显示解码、候选比较和全文复核的进度。详细设计见 [TXT 四层去重方案](docs/txt-four-layer-dedupe.md)。
- **增量扫描**：`size+mtime` 未变则复用缓存 hash/pHash/TXT 指纹
- **资源设置**：机械硬盘建议图片/哈希并发 1、视频并发 1；TXT 默认并发 2，固态硬盘可先试 4。TXT 仍需 CPU 计算，提高读取并发不一定缩短扫描时间
- **视频缓存**：按抽帧算法版本和帧数区分；首次升级或改变帧数会重新提取视频特征，之后重扫复用缓存；缺少预览时仅补抽缺失帧
- **组状态**：pending / ignored / processed；基于成员路径集合 `stable_key` 在重扫后保留忽略状态
- **推荐保留**：分辨率/大小/时长/编码等启发式质量分，非完整 EXIF 调色评估
- **HEIC/HEIF**：仅精确去重，不做 pHash

## 项目结构

四个项目（media-dedupe / video_cut / video_library / grabber）共用同一套骨架：
根目录只留组织性目录，语言各自一个子树。

```
go/                   # Go 模块根 = Wails 项目根
  main.go             # Wails 桌面入口
  cmd/
    app/              # App 入口（与根 main 等价）
    media-dedupe/     # 本地调试用 CLI 入口（不随 Release 发布）
    testdata-gen/     # 生成测试媒体
  frontend/
    dist/             # 内嵌前端（HTML/CSS/JS + 图标）
    frontend.go       # embed FS
internal/
  appapi/             # Wails 绑定面（唯一 API）
  appmain/            # 启动编排（窗口 + 本地 mediastore）
  project/            # 多项目 CRUD + 设置
  ops/                # 回收站/永久删除/打开路径
  mediastore/         # 缩略图/帧本地服务
  progress/           # 结构化进度事件
  pipeline/           # 扫描编排（context 取消 + 事件）
  cache/              # SQLite + 组状态/删除审计
  discovery/ hashfile/ imagehash/ video/
  textdedupe/         # TXT 正文近似
  candidate/ match/ score/ report/
  config/ model/ version/ fsutil/
  updater/            # GitHub Release 检查/下载/应用更新
  cli/                # 本地调试 CLI 实现（不随 Release 发布）
tools/                # 构建与打包脚本（build.sh / package.sh / *.ps1）
dist/                 # 组装目录与归档（不提交）
docs/                 # 设计与决策文档
```

## 测试

```bash
cd go && go test ./... && go vet ./...
```

## 设计参考

UI 布局对齐 Stitch 设计稿（项目列表 / 配置 / 进度 / 结果 / 组详情 / 设置），文案使用：SHA-256、pHash、汉明距离、FFmpeg 抽帧、默认回收站。
