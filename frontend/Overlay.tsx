import { Call } from "@wailsio/runtime";
import { GripHorizontal, Pause, Play, Volume2, VolumeX } from "lucide-react";
import { EventIcon } from "./EventIcon";
import type { View } from "./main";
import "./overlay.css";

export function Overlay({
	view,
	act,
}: {
	view?: View;
	act?: (op: string, value: string) => void;
}) {
	if (!view) return null;
	const { Preview, Hidden, Current } = view.Overlay;
	if (!Preview && (Hidden || view.Blocked || !Current?.length)) return null;
	const now = view.Match.Clock ?? 0;
	const muted = view.Prefs.Muted;
	const controls = [
		{ op: "pause", title: "暂停播报", disabled: view.Paused, icon: <Pause /> },
		{ op: "resume", title: "恢复播报", disabled: !view.Paused, icon: <Play /> },
		{
			op: "mute",
			title: muted ? "取消静音" : "静音",
			disabled: false,
			icon: muted ? <VolumeX /> : <Volume2 />,
		},
	];
	return (
		<aside
			className="hud"
			onPointerDownCapture={(event) => {
				if (
					act &&
					event.button === 0 &&
					!(event.target as Element).closest("button")
				) {
					void Call.ByName(
						"main.Desktop.Action",
						"overlay-drag-press",
						"",
					).catch(() => {});
				}
			}}
			style={{
				backgroundColor: `rgba(13,22,34,${view.Prefs.Opacity / 100})`,
				transform: `scale(${view.Prefs.Size / 100})`,
				transformOrigin: act
					? "top left"
					: ["top right", "bottom right", "bottom left", "top left"][
							view.Prefs.Position % 4
						],
			}}
		>
			{Preview ? (
				<div className="hudRow">
					<EventIcon id="rune.water" />
					<b>圣水符 · 预览</b>
					<strong>20 秒后</strong>
				</div>
			) : (
				Current?.map((e) => (
					<div className="hudRow" key={`${e.ID}-${e.Target}-${e.Lead}`}>
						<EventIcon id={e.ID} />
						<b>{e.Name}</b>
						<strong>
							{e.Target > now ? `${e.Target - now} 秒后` : "现在"}
						</strong>
					</div>
				))
			)}
			<div className="hudActions">
				<span title="拖动浮窗">
					<GripHorizontal />
				</span>
				{controls.map((c) => (
					<button
						type="button"
						key={c.op}
						title={c.title}
						aria-label={c.title}
						disabled={!act || !view.HasVoice || c.disabled}
						onClick={() => act?.(c.op, "")}
					>
						{c.icon}
					</button>
				))}
			</div>
		</aside>
	);
}
