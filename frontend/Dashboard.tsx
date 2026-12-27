import {
	ArrowRight,
	Bell,
	Monitor,
	PanelsTopLeft,
	Timer,
	Volume2,
} from "lucide-react";
import { useEffect, useState } from "react";
import { clock, remaining } from "./clock";
import { EventIcon } from "./EventIcon";
import type { Reminder, View } from "./main";
import type { Config } from "./rules";
import { axis, markers } from "./timeline";

export type Controls = {
	v: View;
	act: (op: string, value?: string) => void;
	busy: boolean;
};
export function Switch({
	label,
	checked,
	disabled,
	onChange,
}: {
	label: string;
	checked: boolean;
	disabled?: boolean;
	onChange: () => void;
}) {
	return (
		<button
			type="button"
			className="toggle"
			role="switch"
			aria-label={label}
			aria-checked={checked}
			disabled={disabled}
			onClick={onChange}
		>
			<span />
		</button>
	);
}
export function waiting(v: View) {
	return (
		v.Match.Connection === "等待游戏" ||
		(v.Match.Connection === "已连接" && v.Match.Phase === "无比赛")
	);
}
export function Quick({ v, act, busy }: Controls) {
	return (
		<div className="quick">
			<div>
				<Volume2 />
				语音播报
				<Switch
					label="语音播报"
					checked={v.HasVoice && !v.Prefs.Muted}
					disabled={busy || !v.HasVoice}
					onChange={() => act("mute")}
				/>
			</div>
			<div>
				<PanelsTopLeft />
				游戏浮窗
				<Switch
					label="游戏浮窗"
					checked={v.Overlay.Available && !v.Overlay.Hidden}
					disabled={busy || !v.Overlay.Available}
					onChange={() => act("overlay")}
				/>
			</div>
			<button
				className="previewButton"
				type="button"
				disabled={busy || !v.Overlay.Available}
				onClick={() => act("overlay-preview")}
			>
				<Monitor />
				{v.Overlay.Preview ? "结束预览" : "预览浮窗"}
			</button>
		</div>
	);
}

function Ruler({ now, next }: { now: number; next: Reminder[] }) {
	const range = axis(now);
	const points = markers(range, next);
	const lanes = [-100, -100];
	return (
		<div className="ruler">
			<div className="axis">
				{Array.from({ length: 61 }, (_, i) => range.start + i * 6).map(
					(tick, i) => (
						<span
							key={tick}
							className={i % 10 ? "tick" : "tick major"}
							style={{ left: `${(i / 60) * 100}%` }}
						>
							{i % 10 === 0 && <time>{clock(tick)}</time>}
						</span>
					),
				)}
				{points.map(({ pct, names, time }) => {
					const id = next.find((e) => e.Trigger === time)?.ID;
					const lane = lanes.findIndex((last) => pct - last >= 5);
					if (lane >= 0) lanes[lane] = pct;
					return (
						<div
							key={time}
							className="mark"
							data-event={id}
							title={`${clock(time)} ${names.join(" · ")}`}
							style={{ left: `${pct}%` }}
						>
							{lane >= 0 && (
								<span style={{ bottom: 13 + lane * 21 }}>
									{names.length > 1 ? (
										<b>{names.length}</b>
									) : (
										<EventIcon id={id ?? ""} />
									)}
								</span>
							)}
						</div>
					);
				})}
				<div className="needle" style={{ left: `${range.position(now)}%` }} />
			</div>
		</div>
	);
}

const slots: Record<string, number> = {
	lotus: 0,
	"rune.water": 1,
	"rune.power": 2,
	neutral: 3,
	wisdom: 4,
	tormentor: 5,
	bounty: 6,
	day: 7,
	night: 8,
};
// Local display samples only. Never sent to the scheduler, audio or HUD.
const example: Reminder[] = [
	{ ID: "lotus", Name: "莲花", Trigger: 165, Target: 180, Lead: 15 },
	{ ID: "rune.water", Name: "圣水符", Trigger: 225, Target: 240, Lead: 15 },
	{ ID: "rune.power", Name: "强化符", Trigger: 330, Target: 360, Lead: 30 },
];

export function Dashboard({
	v,
	act,
	busy,
	go,
	config,
}: Controls & { go: (page: number) => void; config?: Config }) {
	const [showSample, setSample] = useState(false);
	const available = waiting(v);
	useEffect(() => {
		if (!available) setSample(false);
	}, [available]);
	const preview = available && showSample;
	const now = preview ? 157 : v.Match.Clock;
	const next = preview ? example : (v.Next ?? []);
	const first = next[0];
	const idle = available && !preview;
	const count = next.filter((e) => e.Trigger === first?.Trigger).length;
	const ready =
		v.Demo || (v.Setup === "配置正常" && v.Listener.startsWith("127."));
	const events = next.slice(0, 3);
	const enabled = config?.Rules?.filter((r) => r.Enabled) ?? [];
	const sample = enabled
		.filter((r) => ["lotus", "rune.water", "rune.power"].includes(r.ID))
		.sort((a, b) => slots[a.ID] - slots[b.ID]);
	const standby = [
		...sample,
		...enabled.filter((r) => !sample.includes(r)),
	].slice(0, 3);
	const status = preview
		? ""
		: !v.Enabled
			? "尚未启用提醒规则"
			: !ready
				? "请检查游戏安装与 GSI 配置"
				: idle
					? "等待比赛开始"
					: v.Blocked;
	return (
		<section className="dashboard">
			{available && (
				<div className="demoBar">
					<span>
						{preview
							? "静态示例 · 不会触发语音和浮窗"
							: "等待比赛 · 可预览实局布局"}
					</span>
					<button
						type="button"
						className="link"
						onClick={() => setSample(!preview)}
					>
						{preview ? "退出示例" : "查看示例"}
					</button>
				</div>
			)}
			<div className="hero">
				<div className="badge" data-event={first?.ID}>
					{first ? <EventIcon id={first.ID} /> : <Bell />}
				</div>
				<div>
					<small>下一条提醒</small>
					<h1>
						{first?.Name ?? (idle ? "等待比赛" : "暂无提醒")}
						{count > 1 && ` 等 ${count} 项`}
						{first && now !== null && (
							<span>{remaining(first.Trigger - now)}</span>
						)}
					</h1>
				</div>
				<div className="clockFace">
					<small>{preview ? "模拟时钟" : "比赛时间"}</small>
					<strong>{clock(now)}</strong>
				</div>
			</div>
			{(!status || (idle && ready && v.Enabled > 0)) &&
				(now !== null && (preview || !v.Blocked) ? (
					<Ruler now={now} next={next} />
				) : (
					<div className="panel idleAxis">
						<Timer />
						<strong>{status || "等待比赛"}</strong>
						<span>接收游戏时钟后显示实时刻度与事件</span>
					</div>
				))}
			{status && (!idle || !ready || !v.Enabled) && (
				<div className="notice warn">
					{status}
					<button
						className="link"
						type="button"
						onClick={() => go(v.Enabled ? 4 : 1)}
					>
						{v.Enabled ? "连接诊断" : "提醒设置"}
						<ArrowRight />
					</button>
				</div>
			)}
			<div className="lower">
				<section className="panel upcoming">
					<h2>{idle ? "已启用的提醒" : "接下来"}</h2>
					<div className="entries">
						{(idle ? standby : events).map((e) => (
							<div
								className="entry"
								key={"Trigger" in e ? `${e.ID}-${e.Target}-${e.Lead}` : e.ID}
							>
								<span className="badge" data-event={e.ID}>
									<EventIcon id={e.ID} />
								</span>
								<b>{e.Name}</b>
								{"Trigger" in e ? (
									<>
										<time>{clock(e.Trigger)}</time>
										{now !== null && (
											<small>{remaining(e.Trigger - now)}</small>
										)}
									</>
								) : (
									<small>
										{e.Before.map((t) => (t ? `提前 ${t} 秒` : "到点")).join(
											" · ",
										)}
									</small>
								)}
							</div>
						))}
					</div>
					{!idle && !events.length && <p className="empty">暂无待触发提醒</p>}
					{idle && (
						<button className="link" type="button" onClick={() => go(1)}>
							查看全部 {v.Enabled} 条规则 <ArrowRight />
						</button>
					)}
				</section>
				<section className="panel controls">
					<Quick v={v} act={act} busy={busy} />
				</section>
			</div>
		</section>
	);
}
