import { Call, Events } from "@wailsio/runtime";
import { Activity, Play } from "lucide-react";
import { useEffect, useState } from "react";
import { createRoot } from "react-dom/client";
import "./style.css";

type View = {
	Revision: number;
	Setup: string;
	Listener: string;
	Message: string;
	Recording: boolean;
	Install: { Steam: string; Game: string };
	Match: {
		Connection: string;
		Phase: string;
		Mode: string;
		Clock: number | null;
	};
};
function clock(n: number | null) {
	if (n === null) return "—:—";
	const sec = Math.abs(n);
	return (
		(n < 0 ? "−" : "") +
		String(Math.floor(sec / 60)).padStart(2, "0") +
		":" +
		String(sec % 60).padStart(2, "0")
	);
}
function App() {
	const [v, set] = useState<View>();
	const [path, input] = useState("");
	const [error, report] = useState("");
	useEffect(() => {
		const update = (next: View) =>
			set((prev) => (prev && prev.Revision > next.Revision ? prev : next));
		const off = Events.On("snapshot", (ev) => update(ev.data));
		Call.ByName("main.Desktop.Snapshot")
			.then(update)
			.catch((e) => report(String(e)));
		return off;
	}, []);
	function act(op: string) {
		report("");
		Call.ByName("main.Desktop.Action", op, path.trim()).catch((e) =>
			report(String(e)),
		);
	}
	if (!v) return <main>{error || "正在连接桌面服务…"}</main>;
	return (
		<main>
			<header>
				<Activity /> Dota Timer <small>M1 · 开发版</small>
				<button type="button" onClick={() => act("launch")}>
					<Play size={14} /> 启动 Dota 2
				</button>
			</header>
			<section>
				<small>
					{v.Match.Connection}　/　{v.Match.Phase}　/　
					{v.Match.Mode || "未识别"}
				</small>
				<h1>{clock(v.Match.Clock)}</h1>GSI 比赛时钟{" "}
				{v.Match.Connection === "数据中断" && "· 已冻结"}
			</section>
			<p role="status">{error || v.Message}</p>
			<section>
				<h2>连接诊断</h2>
				<p>
					GSI · {v.Setup}　监听 · {v.Listener}　启动参数 · 未知
				</p>
				<p>
					Steam　{v.Install.Steam || "未发现"}
					<br />
					Dota 2　{v.Install.Game || "未发现"}
				</p>
				<input
					aria-label="安装目录"
					placeholder="Steam、游戏库或游戏目录，留空自动查找"
					value={path}
					onChange={(e) => input(e.target.value)}
				/>
				<button type="button" onClick={() => act("discover")}>
					重新发现
				</button>
				<div>
					<button type="button" onClick={() => act("install")}>
						安装 / 修复
					</button>
					<button type="button" onClick={() => act("remove")}>
						移除专属配置
					</button>
					<button type="button" onClick={() => act("record")}>
						{v.Recording ? "停止录制" : "录制脱敏数据"}
					</button>
				</div>
			</section>
		</main>
	);
}
const root = document.getElementById("root");
if (root) createRoot(root).render(<App />);
