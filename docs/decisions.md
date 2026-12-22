# 长期决策
- 为保证托盘运行和离线回放，Wails v3 只承担桌面集成，业务逻辑放在 Go。代价是维护前后端事件契约。按 v3.1.0 内置 react 模板精简初始化，运行时同版，避免覆盖已有仓库。Windows 窗口行为待实测。
- 误报会干扰玩家。只用权威比赛秒，跨区间触发，断流后重建基线。可能漏报，优先避免过时提醒。模式识别能力需实包验证。
- 公开代码与授权资源分离，保留现有 MIT 正文。正式构建需额外私有流程，授权范围未确认。

## GSI（2026-12-22）
按 [Dota 接入示例](https://github.com/qqquiu/dota2-webdraft)、[认证配置](https://docs.rs/dota-gsi/latest/dota/) 和 [字段示例](https://github.com/osztenkurden/dota2gsi) 选择 cfg/gamestate_integration 子目录，令牌仅本地保存。社区资料存在目录差异，须实机确认。仅订阅 map 和 player，后者用于区分视角。无有效正数比赛 ID、已知地图、单玩家阵营与 playing 活动或明确暂停状态时不调度。观战嵌套数据可能与录像相同，无法区分时合并显示并禁播。每 2 秒心跳，6 秒冻结。
