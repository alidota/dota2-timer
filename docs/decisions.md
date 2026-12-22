# 长期决策
- 为保证托盘运行和离线回放，Wails v3 只承担桌面集成，业务逻辑放在 Go。代价是维护前后端事件契约。按 v3.1.0 内置 react 模板精简初始化，运行时同版，避免覆盖已有仓库。Windows 窗口行为待实测。
- 误报会干扰玩家。只用权威比赛秒，跨区间触发，断流后重建基线。可能漏报，优先避免过时提醒。模式识别能力需实包验证。
- 公开代码与授权资源分离，保留现有 MIT 正文。正式构建需额外私有流程，授权范围未确认。

## GSI（2026-12-22）
按 [Dota 接入示例](https://github.com/qqquiu/dota2-webdraft)、[认证配置](https://docs.rs/dota-gsi/latest/dota/) 和 [字段示例](https://github.com/osztenkurden/dota2gsi) 选择 cfg/gamestate_integration 子目录，令牌仅本地保存。社区资料存在目录差异，须实机确认。仅订阅 map 和 player，后者用于区分视角。无有效正数比赛 ID、已知地图、单玩家阵营与 playing 活动或明确暂停状态时不调度。观战嵌套数据可能与录像相同，无法区分时合并显示并禁播。每 2 秒心跳，6 秒冻结。

## 调度与规则基线（2026-12-22）

调度检查 (上次比赛秒, 当前比赛秒]。同一会话、规则 ID、目标秒、提前量仅触发一次。改规则保留已触发键，重新建立基线，修改 ID 或提前量视为新实例。过期上限含最后一秒，提前文案最晚到目标前一秒。暂停、断流、未知模式和结束都撤销预览，恢复不追补。记录为历史，不能用作待播放队列。去重仅限进程内。版本不匹配时保留原文件并使用内置配置，手动保存会替换旧文件。

开发版本 7.42-dev.1 参考 [Valve 7.42](https://www.dota2.com/newsentry/689773669992367212)、[7.42a](https://www.dota2.com/newsentry/689774670193362169) 和 [按补丁整理的时间表](https://senseos.gg/guides/dota-2/objective-timers/)。标准地图普通模式待实局复核，无法确认后续小补丁及特殊模式。只提示时间窗口，不保证场上实际存在资源。

|事件|基线与例外|
|---|---|
|[水符](https://liquipedia.net/dota2/Water_Rune)、[强化符](https://liquipedia.net/dota2/Power_Rune)|02:00、04:00，强化符从 06:00 每两分钟。无法预判位置和种类|
|赏金符、智慧神龛|开局起每四分钟，神龛从第七分钟每七分钟。无法判断是否已领取|
|[野怪](https://liquipedia.net/dota2/Creep_Stacking)、[莲花](https://liquipedia.net/dota2/Lotus_Pool)|第一分钟起每分钟，第三分钟起每三分钟。受封野、池容量影响，Turbo 不适用|
|首次魔方|15:00。后续魔方与 Roshan 依赖实际击杀，本版不推算|
|[昼夜](https://liquipedia.net/dota2/Day)|常规五分钟切换，英雄技能和特殊规则可能改变，默认关闭|
|屯、拉、封|自定义战术示例，首个目标分别为 01:53、01:15、00:55，按分钟重复。具体野点、阵营、英雄及路线待玩家调整，默认关闭，部分预设开启|

仅凭当前字段不能可靠区分所有训练、自定义房、Turbo 与正常比赛。视角判定和 map.name 白名单必须用实际客户端数据校准。单实例通过 Wails 官方 API，开发窗口使用 Call.ByName 和 Events，参见 [Wails v3](https://v3.wails.io/getting-started/your-first-app/)。
