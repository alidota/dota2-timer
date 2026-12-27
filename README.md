# Dota Timer

一个给 Dota 2 玩家用的计时提醒工具，可以提前提醒控符、抢莲花、经验符等游戏内关键时间节点。

[![下载](https://img.shields.io/badge/Windows_11-x64-087f70)](https://github.com/alidota/dota2-timer/releases)
[![GitHub Release](https://img.shields.io/github/v/release/alidota/dota2-timer?label=Release)](https://github.com/alidota/dota2-timer/releases)
[![源码许可](https://img.shields.io/badge/Code_License-MIT-496788)](LICENSE)

Dota Timer 通过 Dota 2 公开的 Game State Integration（GSI）接口读取比赛时间并在关键节点做出提醒。无需注册、联网，不会上传任何玩家数据。

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/images/overview-dark.png">
  <img src="docs/images/overview-light.png" alt="比赛概览，当前 05:20，10 秒后提醒强化符，接下来是莲花和智慧神龛" width="840">
</picture>

*[浅色](docs/images/overview-light.png) · [深色](docs/images/overview-dark.png)*

## 开始使用

1. 退出 Dota 2，从 [Releases](https://github.com/alidota/dota2-timer/releases) 下载 **DotaTimer-Voice.exe**，双击运行。如果是升级新版本，请先从系统托盘退出旧版。
2. 打开 **通用设置 → 连接诊断**。首次运行会尝试找到游戏目录并安装专用配置。看到 **GSI 配置正常** 后就可以启动游戏。
3. 在 Dota Timer 里点 **启动 Dota 2**，会自动加入 `-gamestateintegration` 启动项。如果习惯从 Steam 启动，请按下面的方法设置一次。

### Windows 提示“已保护你的电脑”

当前版本未签名，[Microsoft Defender SmartScreen](https://learn.microsoft.com/windows/apps/package-and-deploy/smartscreen-reputation) Windows 可能因文件信誉不足而提示“发布者未知”。请先确认文件来自本项目的 Releases，并在下载目录的 PowerShell 中运行 `Get-FileHash .\DotaTimer-Voice.exe -Algorithm SHA256`，与对应版本发布页的 SHA-256 核对。

在来源可信、校验一致时，可以点击 **更多信息 → 仍要运行** 来启动工具。

### 从 Steam 启动

打开 **Steam 库 → 右键 Dota 2 → 属性 → 通用 → 启动选项**，在末尾追加下面的参数。

```text
-gamestateintegration
```

已有的启动参数请保留，用空格隔开。例如原来有 `-perfectworld`，就写成 `-perfectworld -gamestateintegration`。Dota Timer 不会替你改写 Steam 的启动项。改完后请完全退出并重新启动游戏。

进入一局标准模式的人机对战，看看概览里的时间是否和游戏同步。按默认规则，**01:30** 会收到第一条圣水符提醒，距离 **02:00** 刷符还有 30 秒。

> 运行环境为 Windows 10/11 x64 和 [Microsoft Edge WebView2 Evergreen](https://developer.microsoft.com/microsoft-edge/webview2/)。如需使用游戏内浮窗提醒，建议使用无边框窗口模式游玩 Dota2。

## 设置提醒

在 **提醒设置** 里选中需要的事件，勾选语音或浮窗，填好提前秒数后点 **保存规则**。填 `0` 表示时间到了准时提醒。下面是标准预设里的几个例子。

| 事件 | 首次提醒 | 提前量 |
| --- | --- | --- |
| 圣水符 | 01:30 | 30 秒 |
| 莲花 | 02:45 | 15 秒 |
| 强化符（6、8 分钟） | 05:30 | 30 秒 |
| 强化符（10 分钟起） | 09:52 | 8 秒 |
| 智慧神龛（经验符） | 06:30 | 30 秒 |

概览倒计时显示**还有多久提醒你**，游戏浮窗显示**离事件发生还有多久**。拉野、常规天亮和常规入夜默认关闭，可以单独开启。

| 快捷键 | 操作 |
| --- | --- |
| <kbd>Ctrl</kbd> + <kbd>Alt</kbd> + <kbd>O</kbd> | 显示或隐藏游戏浮窗，不影响语音 |
| <kbd>Ctrl</kbd> + <kbd>Alt</kbd> + <kbd>P</kbd> | 在各显示器的四个角之间切换 |

实际提醒需要打开 **游戏浮窗**，并在 **提醒设置** 勾选相应事件的浮窗通道并保存。预览独立于这个开关。有效对局中，浮窗默认持续显示下一项事件的倒计时，触发时数字变为金色。关闭 **持续显示倒计时** 后，仅在提醒触发时显示约 5 秒。

在 **浮窗设置** 里点 **预览浮窗**，可以拖动提醒文字来试位置。拖动只对本次运行有效。

## 常见问题

**游戏开了，为什么时钟不走？**

先检查启动选项是否拼写正确，再到 **连接诊断** 核对 Dota 2 目录和本地监听地址 `127.0.0.1:45720`。目录不对就点 **重新发现**。如果提示缺少配置或需要修复，点 **安装 / 修复 GSI**，然后重启游戏。

**时钟在走，为什么没有提醒？**

观战、录像或无法确认玩家视角时，工具会暂停提醒。实局中请检查规则是否已启用、语音是否静音，以及是否暂停了播报。自行从源码构建的版本不含真人录音。

**怎么退出或卸载？**

默认关闭窗口后程序仍在托盘运行。右键托盘图标即可退出。卸载前，在通用设置中关闭登录启动、移除专属 GSI 配置，再从托盘退出并删除 EXE 文件即可。偏好和规则保存在 `%APPDATA%\DotaTimer`。手动添加的启动项可以自行移除。

## 从源码运行

安装 Go、Node.js 和 pnpm 后，在仓库根目录执行以下命令。

```sh
pnpm --dir frontend install --frozen-lockfile
pnpm --dir frontend build
go run . --demo
```

演示模式用内置样例逐帧回放，不需要启动 Dota 2。去掉 `--demo` 即可连接游戏。

[开发、构建与测试](docs/development.md) · [项目架构](docs/architecture.md) · [路线图](docs/roadmap.md) · [设计决策](docs/decisions.md)

反馈问题时，请附上工具版本、游戏模式、比赛时间和复现步骤。

## 许可与署名

**源码**采用 [MIT 许可证](LICENSE)。真人录音和品牌素材不在 MIT 授权范围内。

**语音作者**：[我问燕子他为什么来他说管好你自己](https://www.opendota.com/players/185616505)（OpenDota）

语音包版权归原权利人所有，**仅限在 Dota Timer 内试听和播放提醒**。未经权利人事先书面许可，禁止将语音包或其中任何片段用于其他用途，包括提取、复制、修改、转载、再分发、商业使用、模型训练或声音克隆。

界面使用[更纱黑体](frontend/public/fonts/Sarasa-LICENSE.txt)和 [JetBrains Mono](frontend/public/fonts/JetBrainsMono-LICENSE.txt) 的字体子集，均按 SIL Open Font License 1.1 授权。
