import { clock } from "./clock";
import { EventIcon } from "./EventIcon";
import type { View } from "./main";
import "./overlay.css";

export function Overlay({ view }: { view?: View }) {
	if (!view) return null;
	const style = {
		backgroundColor: `rgba(13,22,34,${view.Prefs.Opacity / 100})`,
		transform: `scale(${view.Prefs.Size / 100})`,
		transformOrigin: ["top right", "bottom right", "bottom left", "top left"][
			view.Prefs.Position % 4
		],
	};
	if (view.Overlay.Preview)
		return (
			<aside className="hud" style={style}>
				<div className="hudTitle">
					<span>浮窗预览 · 模拟数据</span>
					<span>距离提醒</span>
				</div>
				<div className="hudRow">
					<EventIcon id="rune.water" />
					<b>圣水符</b>
					<strong>00:08</strong>
				</div>
				<div className="hudRow">
					<EventIcon id="neutral" />
					<b>野怪刷新窗口</b>
					<strong>00:08</strong>
				</div>
			</aside>
		);
	if (!view || view.Blocked || view.Overlay.Hidden || view.Match.Clock === null)
		return null;
	const now = view.Match.Clock;
	const current = view.Overlay.Current ?? [];
	const next = view.Overlay.Next ?? [];
	const upcoming = next.filter((e) => e.Trigger === next[0].Trigger);
	const rows = current.length ? current : upcoming;
	if (!rows.length) return null;
	return (
		<aside className="hud" style={style}>
			<div className="hudTitle">
				<span>
					{view.Demo ? "回放" : "比赛"} · {clock(now)}
				</span>
				<span>{current.length ? "当前提醒" : "距离提醒"}</span>
			</div>
			{rows.map((e) => {
				const due = e.Trigger <= now;
				return (
					<div
						key={`${e.ID}-${e.Target}-${e.Lead}`}
						className={due ? "hudRow due" : "hudRow"}
					>
						<EventIcon id={e.ID} />
						<b>{e.Name}</b>
						<strong>
							{due
								? e.Lead
									? `${e.Target - now} 秒后`
									: "现在"
								: clock(e.Trigger - now)}
						</strong>
					</div>
				);
			})}
		</aside>
	);
}
