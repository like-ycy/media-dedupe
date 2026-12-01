# media-dedupe 更新机制改造方案

日期：2026-12-01。状态：已实施；本文保留评审时的设计，运行与发布约定见 [统一更新机制](update-mechanism.md)。源码基线：`ad838d6`。

工作区总方案：[四项目统一更新方案](../../docs/unified-update-plan.md)。本文件保留本仓独立可读的改造范围；未来公共协议文档随核心版本同步进各仓。

## 1. 本仓目标

“设置 → 更新中心”只更新 Go 主程序，替换当前 exe / macOS `.app`。FFmpeg/ffprobe 作为外部工具：未配置路径时默认探测系统 PATH，有可用程序即使用；找不到时提示安装并加入 PATH，或在设置中选择可执行文件，不提供下载和更新。

沿用四仓公共规则：GitHub/镜像用于检查及下载；启动异步检查、用户主动应用；包必须通过签名清单和 SHA-256 验证；应用前等待相关任务；备份、替换、健康确认失败时恢复；配置、数据库、媒体文件不属于更新目标。

## 2. 当前已有实现

| 源码 | 核对结果 |
| --- | --- |
| [updater.go](https://github.com/like-ycy/media-dedupe/blob/ad838d68a76586f49f51ecfd4343f3e90c8f7c88/go/internal/updater/updater.go) | GitHub latest 检查、`ghfast.top` 镜像前缀；下载、进度、取消；使用 API digest 或同 Release 的 SHA256SUMS 验证 |
| [apply_windows.go](https://github.com/like-ycy/media-dedupe/blob/ad838d68a76586f49f51ecfd4343f3e90c8f7c88/go/internal/updater/apply_windows.go) / [apply_darwin.go](https://github.com/like-ycy/media-dedupe/blob/ad838d68a76586f49f51ecfd4343f3e90c8f7c88/go/internal/updater/apply_darwin.go) | 后台脚本等待主进程退出，替换 exe / `.app` 并启动；已考虑替换步骤失败恢复，但没有新版健康确认后再提交事务 |
| [appapi.go](../go/internal/appapi/appapi.go) | 启动检查、缓存待更新信息、Wails 更新 API；扫描过程中拒绝应用更新 |
| [App.tsx](../go/frontend/src/App.tsx) | 现有更新弹窗；立即更新直接调用 `DownloadUpdate(true)`，没有与其他项目一致的来源选择 |
| [tools.go](../go/internal/video/tools.go) | FFmpeg/ffprobe 通过配置、PATH、常见系统目录定位，需要统一检测、设置与实际调用 |
| [config.env](../tools/config.env) / [release.yml](../.github/workflows/release.yml) | `HAS_PYTHON=0`，组件为空；发主程序三平台 zip 和 SHA256SUMS |

## 3. 改造内容

1. 将可靠的下载、校验、替换能力抽为无业务依赖的 `go/internal/updatecore/`。本仓作为公共核心唯一维护源；三仓按锁定提交同步，不在核心里导入本仓业务包。
2. `internal/appapi` 保留项目适配：只注册 `app` 更新单元，提供主程序路径、扫描/抽帧/预览等在用锁和健康检查。
3. 扫描与应用更新共享任务准入控制，消除“先检查没有扫描，随后新扫描启动”的窗口。下载阶段可继续扫描；替换阶段停止接受相关新任务并等待已有任务结束。
4. 主程序包按清单精确入口匹配，保留 `media-dedupe_<ver>_<goos>_<goarch>.zip` 文件名和现有根部 exe / `.app` 布局。
5. FFmpeg/ffprobe 统一为“显式可执行文件路径优先，否则探测 PATH”。无效显式路径明确报错，清空恢复自动探测。设置提供选择文件、重新检测和缺失提示；检测与抽帧/探测共用解析入口，新任务使用保存后的配置。修改系统 PATH 后提示可能需重启应用。
6. 更新中心替换现有零散弹窗逻辑；前端版本、状态和进度来自同一后端 DTO，不维护第二份更新结果。
7. 核心迁移完成后删除旧 updater 重复实现；旧 API 可短期做薄转发，待前端接完移除。

## 4. 发布与迁移

- 主程序继续使用 `vX.Y.Z` 标签；新增仅含 `app` 的 `updates-stable/update-index.json` 索引。
- 保持纯 Go 发布流程，不新增 Python 构建、FFmpeg/ffprobe 包或媒体工具更新入口。
- 保留旧客户端使用的 latest、主程序文件名和 SHA256SUMS，保证已安装用户能先升级到过渡版。
- 新用户默认 GitHub 直连；老用户迁移时保留已有来源行为，并在更新中心可见、可修改。
- Windows exe / macOS bundle 仍更新原位置；FFmpeg/ffprobe 文件由用户维护，更新过程不覆盖或删除它们。

## 5. 本仓验收

| 场景 | 结果 |
| --- | --- |
| 旧客户端升级到过渡版 | 仍能识别原主程序包并完成替换 |
| 仅更新 Go | 扫描项目、数据库、设置及 FFmpeg 版本保持不变 |
| 媒体工具检测与配置 | PATH 可用即使用；缺失时提示安装；显式路径优先，无效则报错，清空恢复自动探测 |
| 扫描/抽帧中请求应用 | 等待相关任务结束；新任务不能与替换同时进入 |
| 更新包损坏、取消、空间不足 | 正式安装文件不变，错误原因准确 |
| 主程序启动失败 | helper 恢复旧程序；保留恢复日志，不以启动命令返回当成功 |
| 小样本验证 | 运行真实短视频抽帧/扫描，核对实际执行路径和结果 |

覆盖 Windows amd64、macOS arm64/amd64。实现后的本地验证与需实机确认的项目见 [统一更新机制](update-mechanism.md)。
