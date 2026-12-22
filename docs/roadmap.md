# Dota Timer 开发状态

目标是 Windows 11 x64 离线比赛提醒。以公开 GSI 比赛时钟驱动中文语音和小浮窗，无账号、上传或远程服务。阶段按表中顺序依赖，里程碑须维护者验收后继续。

|阶段|任务与验收标准|状态|
|---|---|---|
|00 Project Planning|核查仓库、环境和技术方案，建立开发约定|完成|
|01 Project Foundation|构建桌面应用，验证托盘、单实例、退出和资源隔离|双平台编译通过，待实机|
|02 Game Integration|发现安装、管理专属配置、启动游戏、接收 GSI、回放验证会话、暂停和断连|模拟通过，待实局|
|03 Reminder Engine · M1 Functional|规则调度、去重、过期、诊断和开发界面，回放及实局核对|下一步|
|04 Audio & Voice Packs|盘点授权录音、协议和署名、提前量匹配，测试队列、超时、设备切换和回退|等待 M1|
|05 In-game Overlay · M2 Playable|小窗口和快捷键，实测穿透、焦点、多屏、DPI、性能和比赛体验|待开发|
|06 Product Design|探索桌面工具、时间轴、品牌三方向，确认后实现首次使用与设置|等待 M2|
|07 Production Hardening|配置迁移恢复、脱敏 doctor、日志轮转、安全、资源和性能测试|待开发|
|08 Release & Licensing · M3 Release|检查权属、第三方许可、私有注入、签名与 WebView2，验证安装及卸载，交付候选包|待开发|

## 环境和人工验收
macOS arm64，Go 1.27.5、Node 24.11.1、pnpm 12.18、Git 2.50.1。未发现全局 wails3、MinGW、NSIS。Windows WebView2 和真实游戏不可在本机验证。M3 公开发布须单独确认。
Phase 01 已通过 tsc、Biome、Vite、go vet、Go 编译和 Windows x64 交叉构建。此时 Go 尚无测试用例。macOS 链接器提示目标版本差异。未做视觉检查。
Phase 02 已通过模拟库、配置、HTTP、脱敏回放测试及前端检查、双平台构建。待实测路径、Steam 启动参数、令牌回传、模式字段及心跳。
