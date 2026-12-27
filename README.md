# Dota Timer

Windows 11 x64 用户可从 [GitHub Releases](https://github.com/alidota/dota2-timer/releases) 下载 DotaTimer-Voice.exe。升级前请先从托盘退出旧版。需要 WebView2 Evergreen。

## Dota Timer · Community 开发版
Windows 11 x64 + WebView2 Evergreen。使用 Go 1.27.5、Node 24.11.1、pnpm 12。Wails Go 与 JS 均固定为 3.1.0，按官方 react 模板直接用 Go 构建，不需要全局 CLI。

```sh
pnpm --dir frontend install --frozen-lockfile
pnpm --dir frontend check
pnpm --dir frontend build
go test ./...
go vet ./...
go run .
```

修改前端后重新 build，再启动。Windows x64 首次构建前执行 `go generate .` 生成图标资源（仅构建时需要 go-winres v0.3.3）。修改图标后先重新生成再构建前端。Windows PowerShell 构建用 `go build -tags production -ldflags="-H windowsgui" -o bin/DotaTimer.exe .`。窗口关闭后从托盘菜单恢复或退出。应用数据位于 Windows 的 %APPDATA%/DotaTimer。

源码沿用仓库 MIT。真人语音与品牌独立授权，不随公开代码提供或许可。第三方依赖遵循各自许可证。源码构建不含真人录音。项目与 Valve 无官方合作声明，不保证游戏政策或反作弊兼容性。

## 语音署名与版权声明

语音作者：[我问燕子他为什么来他说管好你自己](https://www.opendota.com/players/185616505)（OpenDota）

内置语音包受版权保护，版权归原权利人所有，不适用本项目源码的 MIT 许可证。

**仅限在 Dota Timer 内试听和播放提醒。** 未经权利人事先书面许可，禁止将语音包或其中任何片段用于其他用途，包括提取、复制、修改、转载、再分发、商业使用、模型训练或声音克隆。

## 0.1.16-dev · 比赛概览与设置

先从托盘退出旧版。首次打开时选择浅色或深色，确认安装检测和 GSI 状态。点击右上角太阳或月亮切换外观。点齿轮进入设置，点顶部状态进入连接诊断。等待比赛时点「查看示例」预览静态数据，示例不会触发提醒。

- 时间轴展示六分钟内的提醒触发时刻。同秒提醒合并显示数量，悬停查看详情。下方列出最近三条和可展开的历史。概览倒计时指向提醒，浮窗倒计时指向事件。
- 在提醒设置勾选各规则的语音与浮窗通道，至少保留一个。改好后点「保存规则」。语音设置可切换中文语音和短提示音，调整应用音量。语音版可随时试听，即使自动播报已静音。点击试听会切换当前声音。新的比赛播报会接管播放，此时「停止试听」不会打断比赛播报。
- 浮窗设置可预览、换位置、调整大小和背景不透明度。两套主题共用同一透明浮窗和快捷键。
- 通用设置包含连接诊断、安装与配置、重新查看引导和关闭窗口行为。Windows 登录启动默认关闭，仅主动开启时为当前可执行文件注册，移动或删除前先关闭。
- 偏好自动存入应用数据目录的 preferences.json，规则单独存入 rules.json。切换主题不修改规则。普通版与语音版共用偏好。

## M1 验收

普通版默认静音，保留文字记录，Windows 实局默认开启浮窗。Windows 可单独启用本地试听。先从托盘退出已有实例再切换启动模式。

### 离线回放

- 桌面执行 `go run . --demo` 或 Windows PowerShell `.\bin\DotaTimer.exe --demo`，点击「下一帧」。不监听端口，不读写游戏配置。末帧之后从头开始。演示使用本地规则，编辑保存也会影响正式连接模式。
- 命令行执行以下命令。CLI 默认使用内置规则，可在文件名前加 `-rules 路径` 指定 rules.json。回放文件每行是相对毫秒、空格和精简 GSI JSON。非法 JSON 只推进断流检查。

```sh
go run ./tools/replay testdata/match.replay
go run ./tools/replay -speed 1 testdata/match.replay
go run ./tools/replay -speed 10 testdata/match.replay
pnpm --dir frontend test
```

首条命令使用虚拟时间。合成样例从 −00:02 开始，01:39 跳到 01:41 时触发一次圣水符提醒，暂停、重复和回退不会重复触发。第二局重新触发，共 2 条。

### Windows 11 实局

1. 安装 WebView2 Evergreen，确保 Steam 和 Dota 2 可正常运行。退出游戏后运行 `.\bin\DotaTimer.exe`。开发包未签名。核对 Steam、游戏目录和本地监听 127.0.0.1:45720。若端口被占用，解决冲突后点「重新发现」。
2. 首次发现会自动安装缺失的专属配置。若目录不正确，输入可信的 Steam、库、游戏或其内部目录完整路径，点「重新发现」和「安装 / 修复」。文件为游戏根目录下的 `game/dota/cfg/gamestate_integration/gamestate_integration_dotatimer.cfg`。本应用按完整模板校验，修复会替换该文件。其他工具文件应保持不变。移动游戏前先移除原配置，移动后重新发现和安装。
3. 点「启动 Dota 2」测试 `steam.exe -applaunch 570 -gamestateintegration`。也可在 Steam 库 → Dota 2 → 属性 → 通用 → 启动选项，保留已有内容并用空格追加 `-gamestateintegration`。程序不修改 Steam 用户文件，永久参数显示未知。配置变动后重启游戏。
4. 先检查主菜单连接，再以玩家身份进入标准模式。核对赛前负时间、开局、时钟、暂停恢复、断线重连、结束和下一局。确认观战、录像和训练不误报。若模式未知或无提醒，记录当前阶段和客户端补丁号。不要把 Turbo 的时刻当成标准模式。
5. 在「提醒设置」中切换开关、填写提前秒数或载入预设，点击「保存规则」。如需调整周期或新增规则，进入「高级编辑」。Before 为提前秒数数组，0 表示到点。Type 取 once、list 或 recurring，Start、Times、Interval、Until 均为比赛秒。Late 为允许迟到秒数，周期必须大于 Late。ID 与 Clip 使用稳定英文标识。可复制规则并更改 ID 新增规则。若需恢复默认，选默认并保存。
6. 关闭窗口后验证托盘恢复、后台记录和再次启动恢复原实例。托盘退出后检查端口释放。重新打开并移除专属配置，确认重启应用后不会自行重装。若要卸载，先关闭登录启动并移除配置，退出后删除程序，按需清理应用数据和手动添加的启动选项。
7. 可在通用设置中的连接诊断区选择「录制脱敏数据」，完成后点停止。点通用设置中的连接诊断区「打开目录」，在 %APPDATA%/DotaTimer 查看时间戳命名的 .replay、timer.log 和 rules.json。回放不写令牌和 Steam ID，比赛 ID 映射为序号。分享前人工复核，勿提交个人录制、token、真实 cfg 或整个数据目录。

## 代码入口
main.go 管理 Wails 窗口与托盘，desktop.go、rules.go 连接服务与界面。internal 下按 steam、gsi、match、reminder、replay、voicepack 划分。frontend 为开发界面，tools/replay 为 CLI，testdata 仅含合成数据。见 [路线图](docs/roadmap.md)、[架构](docs/architecture.md)、[规则与决策](docs/decisions.md)。

## 0.1.5 开发版
启动按钮在发送请求后显示启动中，检测到游戏进程或 GSI 连接后隐藏启动按钮。游戏退出后等数秒即可恢复。通用设置中的连接诊断区可开始或停止脱敏录制。
所有预设默认关闭野怪提醒。手动开启后仅覆盖 01:00 至 08:00 的刷新，最后两次提醒为 07:45 和 08:00。标准预设中圣水符提前 20 秒，强化符、经验符提前 30 秒，默认不重复到点提醒。莲花仅在 02:45、05:45、08:45 提醒。赏金符在所有预设中关闭并隐藏，仍可在高级编辑中将 bounty 的 Enabled 改为 true。加载旧配置时在内存中更新旧默认值，保留其他自定义提前量，保存后写入新版配置。

### Phase 04 本地试听（Windows 11）

从托盘退出旧进程，双击 DotaTimer-Voice.exe 即可在实局启用内置语音。只需这一个 EXE。演示模式静音。内置版优先使用内置资源。

维护者在构建前端和图标后，可在本机运行 `python3 tools/build_voice.py /path/to/preview-04` 生成 `bin/DotaTimer-Voice.exe`。也可在 macOS 上给原有四段 WAV 的目录参数后面依次附加功能符、圣水符、天亮、入夜四个音频路径，由 afconvert 在临时目录转码。录音仅随经授权的可执行文件分发，不纳入源码、日志或 CI。发布时须附语音署名。

普通版 DotaTimer.exe 仍可选配外部目录。仅使用已获准本地试听的独立 WAV 目录，保留在仓库外。PowerShell 中将示例路径替换为实际绝对路径，再启动实局模式。

```powershell
$env:DOTA_TIMER_VOICE_DIR = 'D:\private\preview-04'
.\bin\DotaTimer.exe
```

试听目录采用 24 kHz 单声道 16 位 PCM WAV。短版莲花用 lotus.prepare.wav（提前 15 秒，预留 3 秒），经验符、魔方、拉野分别用 wisdom.execute.wav、tormentor.execute.wav、pull.execute.wav（各预留 6 秒，经验符也在提前提醒时复用）。圣水符、强化符（功能符）、天亮、入夜分别使用 rune.water.prepare.wav、rune.power.prepare.wav、day.execute.wav、night.execute.wav，最长各 6 秒。两种河道符缺少录音时回退到短提示音。强化符与经验符同时提前提醒时依次合播。默认预设关闭拉野、常规天亮、常规入夜，按需在提醒设置启用。仅启用含 audio 通道且匹配上述资源与提前量的事件。文件缺失或启动播放失败时保留文字记录。普通版移除环境变量并重启可关闭试听。演示模式始终静音。

执行 `go run ./tools/replay -audio preview testdata/match.replay` 可按局统计模拟播放、跳过、过期、取消和剩余条数。改用 `-audio all` 模拟每条音频占用 3 秒。两者均无需音频文件，也不会发声。

### Phase 05 浮窗与 M2 验收（Windows 11）

1. 从托盘退出旧版，双击 DotaTimer-Voice.exe 或普通版。在概览或浮窗设置中点「预览浮窗」，应显示一条静态示例，不发声。点「结束预览」清除。准备、观战、比赛、暂停、断流时都可操作。开启比赛浮窗时，下一条浮窗提醒会自动结束预览。
2. 按 Ctrl+Alt+P 或点「换位置」，依次检查每个显示器的右上、右下、左下、左上角。按 Ctrl+Alt+O 切换浮窗开关，语音独立。快捷键冲突时用主窗口按钮。位置与开关自动保存。
3. 先用无边框窗口人机测试。拖动提醒行调整位置（本次运行有效），检查暂停、恢复、静音按钮，浮窗显示时接收点击，消失后检查游戏点击和焦点，主窗口收进托盘后浮窗仍更新。独占全屏覆盖不保证。切换应用时只要 GSI 仍处于有效比赛，浮窗可能继续置顶。
4. 默认规则下看 01:40 圣水符，02:45 莲花提示与语音。浮窗只在触发后显示约 5 个比赛秒，「N 秒后」指向事件目标。只显示 overlay 通道，最多三条。暂停、断流、比赛结束时应清空，恢复不补播。
5. 检查不同 DPI、负坐标副屏、切屏、快捷键冲突、耳机切换和托盘退出。记录游戏帧率与程序 CPU、内存变化。退出后确认窗口消失、快捷键释放。

### 双屏浮窗排查（0.1.13-dev）

1. 退出托盘旧进程，打开「浮窗设置」→「回到主屏」→「预览浮窗」。默认从 Windows 主屏右上角开始，已经保存的角落预设优先。手动拖动仅本次运行有效。
2. 在桌面拖住提醒文字或六点手柄，跨屏后松手，再次按下拖回。然后在无边框游戏中重复，分别测试截图前后。记录两屏系统缩放比例及浮窗大小。遇到卡住可按 Ctrl+Alt+P 或在主窗口点「回到主屏」。
3. 用通用设置中的连接诊断区「打开目录」查看 timer.log，仅筛选 overlay drag press 和 overlay window。按下无记录时先对照按钮是否响应、截图选区是否已关闭。按下有记录但明显拖动后没有 move 时，检查拖动命中和原生窗口响应。move 会合并连续移动，place 为程序定位，dpi 表示缩放改变。相同缩放跨屏不一定产生 dpi。primary 表示当前是否为主屏，scale 为系统缩放倍数。100% 浮窗单行预期 220×70 逻辑像素，跨 DPI 换算可能取整。

0.1.14-dev 起，暂停和恢复共用同一按钮。拖动时按住浮窗文字或六点手柄，松开后立即停止。停住 2 秒或单次拖动达到 15 秒会自动结束，需重新按下。若游戏内出现点击失效，可按 Win 键恢复，再用「换位置」或 Ctrl+Alt+P 定位。

### 界面字体

前端随包提供 [更纱黑体 UI SC Light 1.0.44](https://github.com/be5invis/Sarasa-Gothic/releases/tag/v1.0.44) 和 [JetBrains Mono Regular 2.304](https://github.com/JetBrains/JetBrainsMono/releases/tag/v2.304) 的 WOFF2 子集，无需安装字体。字体按 SIL OFL 1.1 授权，许可见 frontend/public/fonts，随前端嵌入。新增静态文案后，在装有 fonttools 和 brotli 的 Python 环境运行 `python3 tools/subset_fonts.py /path/to/SarasaUiSC-Light.ttf /path/to/JetBrainsMono-Regular.ttf`，再构建前端。动态输入和缺字使用系统字体。
