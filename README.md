# dota2-timer
dota2-timer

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

修改前端后重新 build，再启动。Windows PowerShell 构建用 `go build -tags production -ldflags="-H windowsgui" -o bin/DotaTimer.exe .`。窗口关闭后从托盘菜单恢复或退出。应用数据位于 Windows 的 %APPDATA%/DotaTimer。

源码沿用仓库 MIT。真人语音与品牌独立授权，不随公开代码提供或许可。第三方依赖遵循各自许可证。仅含合成提示音生成器，Official 构建尚未开放。项目与 Valve 无官方合作声明，不保证游戏政策或反作弊兼容性。
