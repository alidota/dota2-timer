# Dota Timer
每次任务先读 docs/roadmap.md、相关实现和 docs/decisions.md，检查 git status，核对当前阶段和必要官方文档。维护路线图的进度、测试、限制与人工验收项。重要取舍更新决策。

Go + Wails v3 管理生命周期、托盘和后台服务。internal/steam 发现安装，gsi 接收数据与配置，match 管理会话，reminder 计算事件，tools/replay 回放。frontend 使用 React TS、Vite、pnpm、Biome、原生 CSS、Lucide，仅通过官方绑定和事件交互。核心不依赖窗口和真实时间。保持小模块，先写确定性测试。

开发与构建见 README。运行 go fmt ./...、go test ./...、go vet ./...、pnpm --dir frontend check、pnpm --dir frontend build 和 go build .，复查 diff 后按阶段本地提交。保留用户文件，不破坏历史，不改远程或自动推送。

仅公开 GSI，禁止读内存、注入、Hook、模拟输入、自动操作及修改 Steam 用户配置。无遥测，不承诺反作弊结果或官方认可。独立实现，禁止复用 Dota2-Assistant 代码、测试和素材。MIT 源码范围不包括专有录音与品牌。母带、真人音频、私人协议、凭据、真实原始数据严禁进入公开历史、日志或 CI。权属和署名须确认。

CLI 禁止 Browser、Chrome、Computer Use 或浏览器环境设置，跳过视觉检查并报告。模拟和交叉构建无法替代真实 Windows 游戏验收。M1、M2、M3 停等确认。正式设计、授权和发布先确认。
