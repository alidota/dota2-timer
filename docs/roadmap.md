# Dota Timer 开发状态

目标是 Windows 11 x64 离线比赛提醒。以公开 GSI 比赛时钟驱动中文语音和小浮窗，无账号、上传或远程服务。阶段按表中顺序依赖，里程碑须维护者验收后继续。

|阶段|任务与验收标准|状态|
|---|---|---|
|00 Project Planning|核查仓库、环境和技术方案，建立开发约定|完成|
|01 Project Foundation|构建桌面应用，验证托盘、单实例、退出和资源隔离|双平台编译通过，待实机|
|02 Game Integration|发现安装、管理专属配置、启动游戏、接收 GSI、回放验证会话、暂停和断连|模拟通过，待实局|
|03 Reminder Engine · M1 Functional|规则调度、去重、过期、诊断和开发界面，回放及实局核对|候选版，等待 M1 人工验收|
|04 Audio & Voice Packs|盘点授权录音、协议和署名、提前量匹配，测试队列、超时、设备切换和回退|等待 M1|
|05 In-game Overlay · M2 Playable|小窗口和快捷键，实测穿透、焦点、多屏、DPI、性能和比赛体验|待开发|
|06 Product Design|探索桌面工具、时间轴、品牌三方向，确认后实现首次使用与设置|等待 M2|
|07 Production Hardening|配置迁移恢复、脱敏 doctor、日志轮转、安全、资源和性能测试|待开发|
|08 Release & Licensing · M3 Release|检查权属、第三方许可、私有注入、签名与 WebView2，验证安装及卸载，交付候选包|待开发|

## 环境和人工验收
macOS arm64，Go 1.27.5、Node 24.11.1、pnpm 12.18、Git 2.50.1。未发现全局 wails3、MinGW、NSIS。Windows WebView2 和真实游戏不可在本机验证。M3 公开发布须单独确认。
Phase 01 已通过 tsc、Biome、Vite、go vet、Go 编译和 Windows x64 交叉构建。此时 Go 尚无测试用例。macOS 链接器提示目标版本差异。未做视觉检查。
Phase 02 已通过模拟库、配置、HTTP、脱敏回放测试及前端检查、双平台构建。待实测路径、Steam 启动参数、令牌回传、模式字段及心跳。

## M1 候选 · 2026-12-22
- 已交付可编辑的版本化规则、角色预设、预览和触发历史、CLI 与桌面合成回放。真实配置与启动行为按 README 人工验收。没有进入 Phase 04。
- Go 14 个测试和 race 通过，包括回环监听、端口冲突和 HTTP 到界面快照。语句覆盖率 reminder 93.9%、match 78.8%、gsi 77.4%、steam 84.5%、replay 85.4%。CLI 用合成回放实跑，默认和 100 倍速均触发 6 条。前端时钟测试、类型检查、Biome、Vite、双平台 vet 和构建通过。
- 已知限制见 decisions.md。Vite 对 Lucide 的 use client 指令有警告。未启动图形窗口，跳过视觉检查；托盘、单实例、WebView2、Windows 权限、GSI 字段及规则均未实机确认。Windows 包未签名。未导入或发布私有资源。
- 下一步由维护者验收 M1，反馈客户端版本、异常时间和经复核的脱敏样本。确认后才进入音频方案、录音清点、语义 ID 和署名授权核对。
