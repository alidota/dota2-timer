import "./style.css";
import "./themes.css";
import { Call, Events } from "@wailsio/runtime";
import {
	Bell,
	Cable,
	CircleCheck,
	CircleDot,
	History,
	LayoutDashboard,
	ListOrdered,
	Moon,
	PanelsTopLeft,
	Play,
	RefreshCw,
	Settings,
	Square,
	StepForward,
	Sun,
	Timer,
	Trash2,
	Volume2,
	Wrench,
} from "lucide-react";
import { useEffect, useState } from "react";
import { createRoot } from "react-dom/client";
import { clock } from "./clock";
import { Dashboard, Switch } from "./Dashboard";
import { Editor } from "./Editor";
import { EventIcon } from "./EventIcon";
import { Overlay } from "./Overlay";
import type { Config } from "./rules";
import {
	AudioSettings,
	OverlaySettings,
	ThemeChoice,
	Welcome,
} from "./Settings";

export type Reminder = {
	ID: string;
	Trigger: number;
	Name: string;
	Target: number;
	Lead: number;
};
export type View = {
	Prefs: {
		Theme: "jade" | "river";
		Welcomed: boolean;
		Muted: boolean;
		Hidden: boolean;
		Tone: boolean;
		CuesOnly: boolean;
		Volume: number;
		Size: number;
		Opacity: number;
		Position: number;
		QuitOnClose: boolean;
	};
	Build: string;
	HasVoice: boolean;
	Paused: boolean;
	Autostart: boolean;
	StartupAvailable: boolean;
	Overlay: {
		Available: boolean;
		Preview: boolean;
		Hidden: boolean;
		ShortcutError: boolean;
		Current: Reminder[] | null;
	};
	Running: boolean;
	Launching: boolean;
	Preset: string;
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
const pages = ["比赛概览", "提醒设置", "语音设置", "浮窗设置", "通用设置"];
const icons = [LayoutDashboard, Bell, Volume2, PanelsTopLeft, Settings];
function Timeline({
	past = false,
	previous = false,
	items,
}: {
	past?: boolean;
	previous?: boolean;
	items: Reminder[] | null;
}) {
	return (
		<section className="events">
			<h2>
				{past ? <History /> : <ListOrdered />}
				{previous ? "上局触发" : past ? "本局触发" : "即将提醒"}
				<small>{items?.length ?? 0}</small>
			</h2>
			{items?.length ? (
				<ol>
					{items.map((r) => (
						<li key={`${r.ID}-${r.Target}-${r.Lead}`}>
							<time>{clock(r.Trigger)}</time>
							<span className="name">
								<EventIcon id={r.ID} />
								{r.Name}
							</span>
							<small>{r.Lead ? `提前 ${r.Lead} 秒` : "到点"}</small>
						</li>
					))}
				</ol>
			) : (
				<p className="empty">
					{past ? "本局尚未触发提醒" : "暂无待触发的提醒"}
				</p>
			)}
		</section>
	);
}
const isOverlay = new URLSearchParams(location.search).has("overlay");
if (isOverlay) document.documentElement.classList.add("overlay");

function App() {
	const [v, set] = useState<View>();
	const [saved, save] = useState<Config>();
	const [page, setPage] = useState(0);
	function go(n: number) {
		setPage(n);
		document.querySelector(".body")?.scrollTo(0, 0);
	}
	const [path, input] = useState("");
	const [error, report] = useState("");
	const [busy, lock] = useState(false);
	const [confirm, ask] = useState(false);
	useEffect(() => {
		const update = (next: View) =>
			set((prev) => (prev && prev.Revision > next.Revision ? prev : next));
		const off = Events.On("snapshot", (ev) => update(ev.data));
		Call.ByName("main.Desktop.Snapshot")
			.then(update)
			.catch((e) => report(String(e)));
		if (!isOverlay)
			Call.ByName("main.Desktop.Rules", "current")
				.then((text) => save(JSON.parse(text)))
				.catch((e) => report(String(e)));
		return off;
	}, []);
	if (isOverlay) return <Overlay view={v} act={act} />;
	async function act(op: string, value = path.trim()) {
		lock(true);
		report("");
		ask(false);
		try {
			await Call.ByName("main.Desktop.Action", op, value);
		} catch (e) {
			report(String(e));
		} finally {
			lock(false);
		}
	}
	if (!v) return <main>{error || "正在连接桌面服务…"}</main>;
	const connected = v.Match.Connection === "已连接";
	const running = !v.Demo && (connected || v.Running);
	const record = (
		<button
			type="button"
			disabled={busy}
			className={v.Recording ? "danger" : ""}
			onClick={() => act("record")}
		>
			{v.Recording ? (
				<>
					<Square />
					停止录制
				</>
			) : (
				<>
					<CircleDot />
					录制脱敏数据
				</>
			)}
		</button>
	);
	const dark = v.Prefs.Theme === "river";
	const guide = !v.Prefs.Welcomed && !v.Demo;
	const controls = { v, act, busy };
	const nav = (
		<nav aria-label="主导航">
			{pages.map((name, i) => {
				const Icon = icons[i];
				return (
					<button
						key={name}
						className="navItem"
						title={name}
						aria-label={name}
						type="button"
						aria-pressed={page === i}
						onClick={() => {
							go(i);
							ask(false);
						}}
					>
						<Icon className="navIcon" />
						{name}
					</button>
				);
			})}
		</nav>
	);
	return (
		<main className={dark ? "app dark" : "app"}>
			<header>
				<div className="brand">
					<Timer /> Dota Timer
				</div>
				<span className="spacer" />
				{!guide && (
					<button
						className="link"
						type="button"
						onClick={() => go(4)}
						title="连接诊断"
					>
						<i
							className={connected && !v.Blocked && v.Enabled ? "online" : ""}
						/>
						{v.Demo
							? "离线回放"
							: v.Recording
								? "正在录制"
								: v.Paused
									? "播报暂停"
									: !connected
										? v.Match.Connection
										: !v.Enabled
											? "规则关闭"
											: v.Blocked
												? "提醒受限"
												: "提醒正常"}
					</button>
				)}
				{!guide && v.HasVoice && !v.Demo && (
					<button
						type="button"
						disabled={busy}
						onClick={() => act(v.Paused ? "resume" : "pause")}
					>
						{v.Paused ? "恢复播报" : "暂停播报"}
					</button>
				)}
				{!guide && page === 0 && (
					<button
						type="button"
						title="设置"
						aria-label="设置"
						onClick={() => go(1)}
					>
						<Settings />
					</button>
				)}
				<button
					type="button"
					className="themeFlip"
					title="切换主题"
					disabled={busy}
					onClick={() => act("theme", dark ? "jade" : "river")}
				>
					{dark ? <Sun /> : <Moon />}
				</button>
				{!guide && !running && (
					<button
						className="primary"
						type="button"
						disabled={busy || v.Launching}
						onClick={() => act(v.Demo ? "step" : "launch")}
					>
						{v.Demo ? (
							<>
								<StepForward />
								下一帧
							</>
						) : v.Launching ? (
							"启动中…"
						) : (
							<>
								<Play />
								启动 Dota 2
							</>
						)}
					</button>
				)}
			</header>
			<div className={guide ? "workspace guide" : "workspace"}>
				{!guide && page !== 0 && nav}
				<div className="body">
					{(error || v.Message) && (
						<p className={error ? "feedback danger" : "feedback"} role="status">
							{error || v.Message}
						</p>
					)}
					{guide ? (
						<Welcome {...controls} go={go} />
					) : (
						<>
							{page === 0 && (
								<>
									<Dashboard {...controls} go={go} config={saved} />
									{!!v.History?.length && (
										<details className="panel history">
											<summary>触发记录 · {v.History.length}</summary>
											<Timeline
												past
												previous={
													v.Match.Connection !== "已连接" ||
													v.Match.Phase === "无比赛"
												}
												items={v.History}
											/>
										</details>
									)}
								</>
							)}
							<div className="panel settings" hidden={page !== 1}>
								{saved && (
									<Editor preset={v.Preset} saved={saved} onSave={save} />
								)}
							</div>
							{page === 2 && (
								<div className="panel settings">
									<AudioSettings {...controls} />
								</div>
							)}
							{page === 3 && (
								<div className="panel settings">
									<OverlaySettings {...controls} />
								</div>
							)}
							{page === 4 && (
								<section className="panel settings">
									<h1>通用设置</h1>
									<ThemeChoice {...controls} />
									{v.StartupAvailable && (
										<div className="setting">
											登录 Windows 后启动 Dota Timer
											<Switch
												label="登录后启动"
												disabled={busy}
												checked={v.Autostart}
												onChange={() => act("autostart")}
											/>
										</div>
									)}
									<div className="setting">
										关闭窗口时保留在托盘
										<Switch
											label="关闭窗口时保留在托盘"
											checked={!v.Prefs.QuitOnClose}
											disabled={busy}
											onChange={() => act("quit-on-close")}
										/>
									</div>
									<div className="setting">
										Dota Timer · {v.Build}
										<button
											type="button"
											disabled={busy || v.Demo}
											onClick={() => {
												go(0);
												act("welcome", "false");
											}}
										>
											重新查看引导
										</button>
									</div>
									<div className="heading">
										<h1>连接诊断</h1>
										<small>规则 {v.Version}</small>
									</div>
									<h2>
										<Cable />
										游戏状态
									</h2>
									<dl>
										<dt>GSI 配置</dt>
										<dd>
											{v.Setup === "配置正常" && <CircleCheck />}
											{v.Setup || "未知"}
										</dd>
										<dt>本地监听</dt>
										<dd>{v.Listener}</dd>
										<dt>比赛状态</dt>
										<dd>
											{v.Match.Connection} · {v.Match.Phase} ·{" "}
											{v.Match.Mode || "视角未识别"}
										</dd>
										<dt>提醒状态</dt>
										<dd>{!v.Enabled ? "未启用规则" : v.Blocked || "运行中"}</dd>
										<dt>浮窗快捷键</dt>
										<dd>
											{v.Overlay.ShortcutError ? "快捷键冲突" : "未报告冲突"}
										</dd>
										<dt>启动参数</dt>
										<dd>未检测</dd>
									</dl>
									{!v.Demo && (
										<>
											<h2>
												<Wrench />
												安装与配置
											</h2>
											<dl>
												<dt>Steam</dt>
												<dd>{v.Install.Steam || "未发现"}</dd>
												<dt>Dota 2</dt>
												<dd>{v.Install.Game || "未发现"}</dd>
											</dl>
											<div className="tools">
												{record}
												<button
													type="button"
													disabled={busy}
													onClick={() => act("folder")}
												>
													打开目录
												</button>
											</div>
											<form
												onSubmit={(e) => {
													e.preventDefault();
													act("discover");
												}}
											>
												<input
													aria-label="安装目录"
													value={path}
													onChange={(e) => input(e.target.value)}
													placeholder="Steam、游戏库或游戏目录，留空自动查找"
												/>
												<button type="submit" disabled={busy}>
													<RefreshCw />
													重新发现
												</button>
											</form>
											<div className="tools">
												<button
													type="button"
													disabled={busy}
													onClick={() => act("install")}
												>
													安装 / 修复 GSI
												</button>
												<button
													type="button"
													disabled={busy}
													className="danger"
													onClick={() => (confirm ? act("remove") : ask(true))}
												>
													<Trash2 />
													{confirm ? "确认移除" : "移除专属配置"}
												</button>
												{confirm && (
													<button type="button" onClick={() => ask(false)}>
														取消
													</button>
												)}
											</div>
											<p className="hint">
												修改配置后请重新启动 Dota 2。启动选项中请保留已有参数。
											</p>
										</>
									)}
								</section>
							)}
						</>
					)}
				</div>
			</div>
		</main>
	);
}
const root = document.getElementById("root");
if (root) createRoot(root).render(<App />);
