# 更新日志 / Changelog

记录已交付的桌面功能、修复、平台支持及兼容性变化。GitHub Release 从对应 Tag 的本文件生成。

This file records shipped desktop features, fixes, platform support, and compatibility changes. Release notes are generated from the matching tagged version.

## [Unreleased]

### 简体中文

### English

## [0.1.0] - 2026-11-28

### 简体中文

**修复**
- 修复自定义快捷键保存失败的问题（补齐 Go 端对 `quickCd` 动作的校验与冲突处理）。
- 修复保存快速选择规则后主题加载误报 `quick-select.json` 错误的问题。
- 修复 Daemon 收到停止请求后在响应未写出或客户端提前断开时可能无法退出的问题，并将新会话创建与 SSH 主机列表读取移出单连接读循环以避免阻塞同窗口其他终端输入。
- 修复 SSH 远程目录浏览在远端 `stderr` 超过 4 KiB 时误判失败以及长错误信息按字节截断的问题。
- 修复专注模式下通过外部目录启动新会话时新终端被隐藏在后台的问题。

### English

**Fixed**
- Fixed custom shortcut saving failing due to missing Go-side validation and conflict handling for the `quickCd` action.
- Fixed theme loading falsely reporting `quick-select.json` errors after saving Quick Select rules.
- Fixed the Daemon potentially failing to exit after a stop request when the response is unwritten or the client disconnects early, and moved session creation and SSH host list reads out of the single-connection read loop to avoid blocking input to other terminals in the same window.
- Fixed SSH remote directory browsing falsely failing when remote `stderr` exceeds 4 KiB and truncating long error messages by bytes.
- Fixed new sessions launched from an external directory in focus mode remaining hidden in the background.

## [0.0.9] - 2026-11-20

### 简体中文

**新增**
- 新增专注模式，仅显示当前终端，并提供只调整终端字体、字号、行高、光标与内边距的专注设置页；展开侧栏会先确认退出专注模式。
- 启动后每 24 小时最多在后台检查一次 GitHub 最新版本；可在帮助设置中关闭，发现更新后显示下载入口。

**修复**
- 修复终端右侧滚动条拖动与滚轮滚动不一致的问题。
- 修复专注模式仍可通过工作区快捷键或命令面板分屏、切换会话、关闭面板和执行快速 CD 的问题。
- 将专注模式入口移到侧栏底部，并使用双态图标支持在专注模式中直接退出。
- 专注模式不再拦截终端的右键、鼠标报告、键盘和链接交互，并关闭 DiggerTerm 的搜索、快速选择、复制模式与普通提示。

**改进**
- 侧栏可拖拽的最小宽度缩小到 160 px，收起宽度缩小到 40 px。

### English

**Added**
- Added focus mode to show only the active terminal, with a dedicated settings page limited to terminal font, size, line height, cursor, and padding; expanding the sidebar asks before leaving focus mode.
- Added an automatic background check for the latest GitHub release at most once every 24 hours, with a Help settings toggle and a download entry when an update is available.

**Fixed**
- Fixed the terminal scrollbar thumb not matching wheel scrolling behavior.
- Fixed focus mode still allowing workspace shortcuts or the command palette to split panes, switch sessions, close panes, or run Quick CD.
- Moved the focus-mode entry to the sidebar footer and added a two-state icon that exits focus mode directly.
- Focus mode no longer intercepts terminal context menus, mouse reporting, keyboard shortcuts, or links, and closes DiggerTerm search, Quick Select, copy mode, and informational notices.

**Improved**
- Reduced the draggable sidebar minimum width to 160 px and its collapsed width to 40 px.

## [0.0.8] - 2026-11-01

### 简体中文

**新增**
- 快速 CD 支持收藏和最近目录；托管会话可添加备注与颜色，本地 Shell 和 SSH 连接可保存会话预设。
- Windows 开始菜单和文件夹右键菜单支持按需以管理员身份启动；管理员与普通窗口的 Daemon 和会话相互隔离。
- Windows 安装程序为当前用户添加开始菜单快捷方式及资源管理器文件夹右键入口，在所选目录创建 PowerShell 会话；卸载保留用户数据。

**修复**
- 修复资源管理器右键启动的绑定错误，并将后续 Windows 启动请求转交给已有窗口，避免重复 GUI。

**安全**
- 更新 Go 图像和加密依赖，修复 VP8L 内存分配及 SSH 源地址限制漏洞。

**改进**
- 收起终端低频操作和非活动会话的操作按钮，精简日常工作区界面。
- 快速 CD 选择目录后可直接发送并执行切换目录命令。
- Linux 发布打包工具固定到指定上游版本并校验 SHA-256。
- 将验证链整合为 ci 与 publish 共用的可复用 verify 工作流；发布构建不再重复运行测试；检查工作流更名为 ci、发布工作流更名为 publish；ci 支持手动触发并取消非 main 分支的过期并发运行；产物 Action 升级到 Node 24 版本。

### English

**Added**
- Quick CD supports favorite and recent directories; managed sessions can have notes and colors, and local shells and SSH connections can be saved as session presets.
- Windows Start menu and folder context menu support on-demand administrator launch; elevated and standard windows use separate daemons and sessions.
- The per-user Windows installer adds a Start menu shortcut and Explorer folder context menu to create a PowerShell session in the selected directory; uninstall preserves user data.

**Fixed**
- Fixed Explorer context-menu launch binding and forwarded subsequent Windows launches to the existing window to prevent duplicate GUIs.

**Security**
- Updated Go image and crypto dependencies to address VP8L memory allocation and SSH source-address restriction vulnerabilities.

**Improved**
- Grouped less frequent terminal actions and concealed inactive session actions to simplify the workspace.
- Quick CD sends and executes the directory change command after a directory is selected.
- Pinned Linux release packaging tools to specific upstream versions with SHA-256 verification.
- Consolidated the verification chain into a reusable verify workflow shared by ci and publish; release builds no longer rerun tests; the check workflow is renamed ci and the release workflow publish; ci supports manual dispatch and cancels superseded runs on non-main branches; artifact actions upgraded to Node 24 versions.

## [0.0.7] - 2026-10-24

### 简体中文

**新增**
- 托管终端 Quick CD 提供原生本地文件夹选择和独立的只读 SSH 远程目录浏览，也可手动输入路径；支持可配置快捷键及 Windows 盘符到默认 WSL/Git Bash 挂载路径的转换。命令仅插入、不自动执行，本地路径可设为新会话默认目录。

**修复**
- 阻止其他 GUI 在会话已由一个 GUI 控制时绕过控制租约终止该会话；无控制者的托管会话仍可显式终止。
- 修复切换或关闭终端面板时已排队输入被丢弃的问题，确保这些输入先于视图分离发送。

**改进**
- 为 Daemon IPC 请求增加有界超时与可取消等待；超时不代表操作已撤销，重试创建或终止前应先检查会话状态。
- 将文档链接、开发文档中英文配对、CHANGELOG 双语分类及版本一致性检查接入 PR CI，并校验项目 PR 模板同步。

### English

**Added**
- Quick CD for managed sessions supports a native local folder picker, a separate read-only SSH directory browser, and manual path entry, with a configurable shortcut and Windows-drive translation to default WSL/Git Bash mounts. Commands are inserted without auto-execution; local paths can become the default for new sessions.

**Fixed**
- Prevented another GUI from bypassing the active controller's lease to terminate a managed session; unowned sessions remain explicitly terminable.
- Kept already-queued terminal input in order ahead of pane detach when switching or closing a pane.

**Improved**
- Bounded daemon IPC requests with timeouts and cancelable waits; a timeout does not roll back an action, so clients should inspect session state before retrying a create or termination.
- Added PR CI checks for documentation links, paired translations, bilingual CHANGELOG categories, version alignment, and PR-template synchronization.

## [0.0.6] - 2026-10-18

### 简体中文

**新增**
- 新增终端缓冲区搜索、键盘快速选择和命令面板，支持在工作区内定位并执行可用操作。
- 新增 Dig 进程观察的变化提示与关注状态，保持不同 Windows/WSL 来源及进程身份的边界。
- 新增会话输出活动提示，改善终端搜索、选区操作和外部链接处理。

**改进**
- 改进终端工作区控件布局、焦点边框和快捷键相关设置。

### English

**Added**
- Added terminal-buffer search, keyboard-driven Quick Select, and a command palette for finding and invoking available workspace actions.
- Added Dig process-observation change indicators and watch state while preserving Windows/WSL source and process-identity boundaries.
- Added session-output activity indicators and improved terminal search, text selection, and external-link handling.

**Improved**
- Refined terminal workspace controls, focused-pane borders, and shortcut settings.

## [0.0.5] - 2026-10-16

### 简体中文

**新增**
- Dig 新增 Windows 及已运行 WSL 的只读进程树，提供终端/Agent 名称标记、父链推断、搜索、筛选和元数据详情。

**改进**
- 搜索进程时自动展开命中项的祖先，保留手动折叠偏好，并在进程身份变化或消失后清理旧状态。
- 托盘退出菜单区分停止空闲 Daemon 和确认后终止全部托管会话；批量终止前重新检查目标会话。
- 慢速只读进程扫描不会阻塞同一 GUI 连接的会话请求；并发扫描有限制，客户端断开时取消扫描。

### English

**Added**
- Dig adds a read-only Windows/WSL process tree with terminal/Agent name labels, inferred parent chains, search, filters, and metadata details.

**Improved**
- Search expands matching ancestors, preserves manual fold preferences, and clears stale state when process identities change or disappear.
- Tray quit actions distinguish stopping an idle daemon from confirming termination of all managed sessions; targets are rechecked before bulk termination.
- Slow read-only process scans no longer block session requests over the same GUI connection; scans are concurrency-limited and canceled on disconnect.

## [0.0.4] - 2026-10-16

### 简体中文

**新增**
- 设置增加帮助页，展示主题 JSON/CSS、全局 `custom.css` 和快捷键配置路径，并提供版本检查。
- 快捷键支持逐项恢复默认值，快捷键模式移入快捷键设置。

**改进**
- 优化首页空状态和托盘退出菜单；无会话时分屏后隐藏欢迎层。

**使用说明**
- 主题与快捷键配置保存在当前用户主目录下的 `DiggerTerm/`。

### English

**Added**
- Added a Help page with theme JSON/CSS, global `custom.css`, keybinding locations, and version checks.
- Added per-shortcut reset to defaults and moved keyboard mode into shortcut settings.

**Improved**
- Improved the home empty state and tray quit actions; the welcome view hides after an empty workspace is split.

**Usage notes**
- Theme and keybinding files share `DiggerTerm/` under the current user's home directory.

## [0.0.3] - 2026-10-15

### 简体中文

**新增**
- 新增用户 JSON/CSS 配色主题、外观刷新及快捷键录制、冲突检测和保存。
- 新增嵌套终端分屏与布局恢复；每个托管会话由一个 GUI 控制端持有，关闭面板仅分离视图。
- 新增 Daemon 手动重连、会话退出码、PTY 流诊断和输出截断提示。
- Windows 新增 Git Bash，未安装时不会自动转到 WSL；Linux/macOS 使用本机 Bash。

**改进**
- 改进全屏程序选区复制，增加工具栏、右键操作和只读复制模式；Windows 剪贴板具备原生后备处理。

**使用限制**
- 终端重连回放最近 256 KiB 原始输出，全屏程序的历史画面可能无法精确还原。SSH 空闲连接依赖远端主机及网络策略。

### English

**Added**
- Added user JSON/CSS themes, refresh, and recording, conflict detection, and persistence for shortcuts.
- Added nested terminal panes and layout recovery; only one GUI controls each managed session, while closing a pane detaches the view.
- Added manual daemon reconnect, session exit codes, PTY stream diagnostics, and output-truncation warnings.
- Added Git Bash on Windows without falling back to WSL if not installed; Linux/macOS use native Bash.

**Improved**
- Improved fullscreen-program selection copying with toolbar, context menu, read-only copy mode, and a native Windows clipboard fallback.

**Limitations**
- Reconnection replays the latest 256 KiB of raw output, so historical fullscreen views may not be restored exactly. Idle SSH sessions depend on remote host and network policy.

## [0.0.2] - 2026-10-15

### 简体中文

**新增**
- Windows/WSL 支持同用户外部终端与 Agent 进程的只读元信息观察，只扫描已经运行的 WSL 发行版；不接管外部 PTY。
- 使用系统 OpenSSH 建立 Daemon 托管的 SSH 会话，支持 ssh_config 别名、端口及系统原生认证方式；不存储 SSH 凭据。
- 支持托管会话重命名与侧栏搜索，从本机 OpenSSH 配置提供 Host 别名建议。

**改进**
- 优化界面布局和设置：分栏拖动、终端/界面字号、字体、回滚行数、光标、滚动、Shell 和工作路径等。

**修复**
- 改进 Ctrl+C、Ctrl+V 与终端程序的快捷键处理，修复 Windows ConPTY 前台进程接收 Ctrl+C 的问题。

### English

**Added**
- Added read-only metadata observation for same-user external terminal/Agent processes on Windows and running WSL distributions, without external PTY control.
- Added daemon-managed SSH sessions through system OpenSSH, supporting ssh_config aliases, ports, and native authentication without storing credentials.
- Added managed-session renaming, sidebar search, and OpenSSH Host alias suggestions.

**Improved**
- Improved layout and settings for splitters, UI/terminal fonts, scrollback, cursor, scrolling, Shell, and working directory.

**Fixed**
- Improved Ctrl+C/Ctrl+V shortcut handling for terminal programs and fixed foreground Ctrl+C delivery for Windows ConPTY.

## [0.0.1] - 2026-10-14

### 简体中文

首个公开预览版本，提供 Windows x64 便携包。

**新增**
- 基于 Go、Wails 3、Vue 3/TypeScript 和 xterm.js 的桌面终端工作区与侧栏。
- 支持 Windows PowerShell、CMD 和默认 WSL 的 PTY/ConPTY 交互、切换、调整大小与显式终止。
- 独立 Session Daemon、当前用户专属本地 IPC、GUI 退出后重新连接，以及托盘隐藏功能。

**使用限制**
- Daemon 有活跃会话时拒绝停止；Daemon 或操作系统终止后不保证恢复会话，原始输出回放无法完整恢复屏幕状态。
- Windows 启动需 Microsoft Edge WebView2 Runtime；WSL 会话需要已安装并初始化的 WSL 发行版。

### English

Initial public preview with a Windows x64 portable build.

**Added**
- Added a Go/Wails 3 desktop terminal workspace with Vue 3/TypeScript and xterm.js.
- Supported PowerShell, CMD, and default WSL PTY/ConPTY interaction, switching, resizing, and explicit termination.
- Added a separate Session Daemon, user-private local IPC, GUI reconnection, and system tray hiding.

**Limitations**
- Daemon refuses to stop while managed sessions remain active. Sessions do not survive daemon or OS termination, and raw replay is not a full screen snapshot.
- Windows requires Microsoft Edge WebView2 Runtime; WSL sessions require an installed and initialized WSL distribution.

[Unreleased]: https://github.com/xswt442-cmd/diggerterm/compare/v0.1.0...dev
[0.1.0]: https://github.com/xswt442-cmd/diggerterm/compare/v0.0.9...v0.1.0
[0.0.9]: https://github.com/xswt442-cmd/diggerterm/compare/v0.0.8...v0.0.9
[0.0.8]: https://github.com/xswt442-cmd/diggerterm/compare/v0.0.7...v0.0.8
[0.0.7]: https://github.com/xswt442-cmd/diggerterm/compare/v0.0.6...v0.0.7
[0.0.6]: https://github.com/xswt442-cmd/diggerterm/compare/v0.0.5...v0.0.6
[0.0.5]: https://github.com/xswt442-cmd/diggerterm/compare/v0.0.4...v0.0.5
[0.0.4]: https://github.com/xswt442-cmd/diggerterm/compare/v0.0.3...v0.0.4
[0.0.3]: https://github.com/xswt442-cmd/diggerterm/compare/v0.0.2...v0.0.3
[0.0.2]: https://github.com/xswt442-cmd/diggerterm/compare/v0.0.1...v0.0.2
[0.0.1]: https://github.com/xswt442-cmd/diggerterm/releases/tag/v0.0.1
