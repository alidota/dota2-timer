import { Call, Events } from "@wailsio/runtime";
import {
	ArrowRight,
	Cable,
	ChevronRight,
	CircleAlert,
	CircleCheck,
	CircleDot,
	Clock3,
	History,
	ListOrdered,
	Play,
	Radio,
	RefreshCw,
	SlidersHorizontal,
	Square,
	StepForward,
	Trash2,
	Wrench,
} from "lucide-react";
import { useEffect, useState } from "react";
import { createRoot } from "react-dom/client";
import { clock } from "./clock";
import { Editor } from "./Editor";
import { EventIcon } from "./EventIcon";
import { type Config, schedule } from "./rules";
import "./style.css";
import { Overlay } from "./Overlay";

type Reminder = {
	ID: string;
	Trigger: number;
	Name: string;
	Target: number;
	Lead: number;
};
export type View = {
	Overlay: {
		Available: boolean;
		Preview: boolean;
		Hidden: boolean;
		ShortcutError: boolean;
		Current: Reminder[] | null;
		Next: Reminder[] | null;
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
const pages = ["比赛概览", "提醒规则", "连接诊断"];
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
function Overview({
	v,
	config,
	go,
}: {
	v: View;
	config?: Config;
	go: (n: number) => void;
}) {
	const m = v.Match;
	const now = m.Clock;
	const next = v.Next?.[0];
	const idle = now === null && !v.History?.length;
	const ready = v.Setup === "配置正常" && v.Listener.startsWith("127.");
	const needsSetup = !v.Demo && !ready;
	const waiting = m.Connection === "等待游戏" || m.Phase === "无比赛";
	const warn =
		needsSetup ||
		!v.Enabled ||
		(!waiting && v.Blocked && m.Phase !== "已结束" && m.Phase !== "准备中");
	return (
		<section>
			<div className="heading">
				<h1>
					{v.Demo ? `合成回放 · ${m.Phase}` : waiting ? "等待比赛" : m.Phase}
				</h1>
				<button type="button" className="link" onClick={() => go(1)}>
					<SlidersHorizontal />
					已启用 {v.Enabled} 条规则
					<ChevronRight />
				</button>
			</div>
			<div className="readout">
				<div>
					<span className="muted">
						{m.Connection === "数据中断" ? "比赛时钟 · 已冻结" : "比赛时钟"}
					</span>
					<strong className="digits">
						{now === null ? "--:--" : clock(now)}
					</strong>
				</div>
				<div>
					<span className="muted">下一条提醒</span>
					<strong>
						{next ? (
							<>
								<EventIcon id={next.ID} />
								{next.Name}
							</>
						) : (
							"—"
						)}
					</strong>
				</div>
				<div>
					<span className="muted">距离提醒</span>
					<strong className="blue">
						{next && now !== null ? clock(next.Trigger - now) : "—"}
					</strong>
				</div>
			</div>
			<div className={warn ? "notice warn" : "notice"}>
				{warn ? <CircleAlert /> : <Radio />}
				<span>
					{!v.Enabled
						? "请至少启用一条提醒规则"
						: needsSetup
							? `连接需要检查 · ${v.Setup === "配置正常" ? v.Listener : v.Setup || v.Listener}`
							: waiting
								? "进入比赛后，将根据游戏时钟自动开始提醒。"
								: v.Blocked || `提醒运行中 · ${m.Mode}视角`}
				</span>
				<button
					type="button"
					className="link"
					onClick={() => go(v.Enabled ? 2 : 1)}
				>
					{v.Enabled ? "查看诊断" : "编辑规则"}
					<ArrowRight />
				</button>
			</div>
			{idle ? (
				<section className="standby">
					<h2>
						<Clock3 />
						已启用的提醒
					</h2>
					<div className="catalog">
						{config?.Rules?.filter((r) => r.Enabled).map((r) => (
							<div key={r.ID}>
								<span className="name">
									<EventIcon id={r.ID} />
									{r.Name}
								</span>
								<small>{schedule(r)}</small>
							</div>
						))}
					</div>
					{!v.Enabled && <p className="empty">暂无启用的规则</p>}
				</section>
			) : (
				<div className="split">
					<Timeline items={v.Next} />
					<Timeline
						past
						previous={waiting || m.Phase === "准备中"}
						items={v.History}
					/>
				</div>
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
	if (isOverlay) return <Overlay view={v} />;
	async function act(op: string) {
		lock(true);
		report("");
		ask(false);
		try {
			await Call.ByName("main.Desktop.Action", op, path.trim());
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
	return (
		<main>
			<header>
				<div className="brand">
					<img src="/timer.png" width="26" height="26" alt="" />
					Dota Timer
				</div>
				<nav aria-label="主导航">
					{pages.map((name, i) => (
						<button
							type="button"
							key={name}
							aria-pressed={page === i}
							onClick={() => {
								go(i);
								ask(false);
							}}
						>
							{name}
						</button>
					))}
				</nav>
				<button
					className={running ? "gameRunning" : "primary"}
					type="button"
					disabled={busy || running || v.Launching}
					onClick={() => act(v.Demo ? "step" : "launch")}
				>
					{v.Demo ? (
						<>
							<StepForward />
							下一帧
						</>
					) : running ? (
						<>
							<CircleCheck />
							游戏运行中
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
			</header>
			<div className="body">
				{(error || v.Message) && (
					<p className={error ? "feedback danger" : "feedback"} role="status">
						{error || v.Message}
					</p>
				)}
				{page === 0 && <Overview v={v} config={saved} go={go} />}
				<div hidden={page !== 1}>
					{saved && <Editor preset={v.Preset} saved={saved} onSave={save} />}
				</div>
				{page === 2 && (
					<section>
						<div className="heading">
							<h1>连接诊断</h1>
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
			</div>
			<footer>
				<button className="link" type="button" onClick={() => go(2)}>
					<i className={connected ? "online" : ""} />
					{v.Demo ? "离线回放" : v.Match.Connection}
				</button>
				{!v.Demo && record}
				<span className="spacer" />
				<span>规则 {v.Version}</span>
				{v.Overlay.Available && (
					<>
						{v.Overlay.ShortcutError && <span>快捷键冲突，请用按钮</span>}
						{(v.Match.Connection === "等待游戏" ||
							(v.Match.Connection === "已连接" &&
								v.Match.Phase === "无比赛")) && (
							<button
								className="link"
								type="button"
								onClick={() => act("overlay-preview")}
							>
								{v.Overlay.Preview ? "结束预览" : "预览浮窗"}
							</button>
						)}
						<button
							type="button"
							className="link"
							onClick={() => act("overlay")}
						>
							{v.Overlay.Hidden ? "开启浮窗" : "关闭浮窗"}
							{!v.Overlay.ShortcutError && " · Ctrl+Alt+O"}
						</button>
						<button
							type="button"
							className="link"
							onClick={() => act("overlay-move")}
						>
							换位置{!v.Overlay.ShortcutError && " · Ctrl+Alt+P"}
						</button>
					</>
				)}
			</footer>
		</main>
	);
}
const root = document.getElementById("root");
if (root) createRoot(root).render(<App />);
