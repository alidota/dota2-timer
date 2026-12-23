import { Call, Events } from "@wailsio/runtime";
import { Activity, Play } from "lucide-react";
import { useEffect, useState } from "react";
import { createRoot } from "react-dom/client";
import { clock } from "./clock";
import "./style.css";

type Reminder = {
	ID: string;
	Trigger: number;
	Name: string;
	Target: number;
	Lead: number;
};
type View = {
	Blocked: string;
	Enabled: number;
	Version: string;
	Demo: boolean;
	Next: Reminder[] | null;
	History: Reminder[] | null;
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
function Timeline({
	title,
	items,
}: {
	title: string;
	items: Reminder[] | null;
}) {
	return (
		<div>
			<h2>{title}</h2>
			{items?.length ? (
				items.map((r) => (
					<div key={`${r.ID}-${r.Target}-${r.Lead}`}>
						<time>{clock(r.Trigger)}</time>　{r.Name}{" "}
						{r.Lead > 0 && <small>提前 {r.Lead} 秒</small>}
					</div>
				))
			) : (
				<small>暂无记录</small>
			)}
		</div>
	);
}
function Editor() {
	const [text, edit] = useState("");
	const [message, status] = useState("");
	function load(role: string) {
		Call.ByName("main.Desktop.Rules", role)
			.then(edit)
			.catch((e) => status(String(e)));
	}
	return (
		<details>
			<summary>编辑提醒规则与角色预设</summary>
			<p>
				选择预设会替换编辑区。Enabled 控制开关，Before 为提前秒数。保存后应用。
			</p>
			{Object.entries({
				current: "当前配置",
				"": "默认",
				all: "全部",
				support: "辅助",
				mid: "中单",
				core: "核心",
			}).map(([key, name]) => (
				<button type="button" key={key} onClick={() => load(key)}>
					{name}
				</button>
			))}
			<textarea
				aria-label="自定义规则"
				rows={16}
				value={text}
				onChange={(e) => edit(e.target.value)}
			/>
			<button
				type="button"
				onClick={() =>
					Call.ByName("main.Desktop.Save", text)
						.then(() => status("已保存"))
						.catch((e) => status(String(e)))
				}
			>
				保存规则
			</button>
			{message}
		</details>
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
				{v.Demo ? (
					<button type="button" onClick={() => act("step")}>
						合成回放 · 下一帧
					</button>
				) : (
					<button type="button" onClick={() => act("launch")}>
						<Play size={14} /> 启动 Dota 2
					</button>
				)}
			</header>
			<section>
				<small>
					{v.Match.Connection}　/　{v.Match.Phase}　/　
					{v.Match.Mode || "未识别"}
				</small>
				<h1>{clock(v.Match.Clock)}</h1>GSI 比赛时钟{" "}
				{v.Match.Connection === "数据中断" && "· 已冻结"}
			</section>
			<p>
				启用 {v.Enabled} 条规则　
				{v.Enabled === 0
					? "请在下方选择预设并保存"
					: v.Blocked
						? `提醒未运行 · ${v.Blocked}`
						: v.Next?.length
							? "提醒运行中"
							: "提醒运行中 · 当前规则没有后续事件"}
			</p>
			<section className="timeline">
				<Timeline title="即将提醒" items={v.Next} />
				<Timeline title="本局触发" items={v.History} />
			</section>
			<p>标准模式 · {v.Version} · 仅记录文字，暂无声音和浮窗</p>
			<Editor />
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
				{!v.Demo && (
					<>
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
					</>
				)}
			</section>
		</main>
	);
}
const root = document.getElementById("root");
if (root) createRoot(root).render(<App />);
