import { Call } from "@wailsio/runtime";
import { GripHorizontal, Pause, Play, Volume2, VolumeX } from "lucide-react";
import { useEffect, useRef } from "react";
import { remaining } from "./clock";
import { beginDrag } from "./drag";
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
	const endDrag = useRef<(() => void) | undefined>(undefined);
	const visible =
		!!view &&
		(view.Overlay.Preview ||
			(!view.Overlay.Hidden &&
				!view.Blocked &&
				!!view.Overlay.Current?.length));
	useEffect(() => {
		if (visible) return () => endDrag.current?.();
	}, [visible]);
	const live = !!act && visible && !view?.Overlay.Preview;
	useEffect(() => {
		if (!live) return;
		const frame = requestAnimationFrame(() => {
			void Call.ByName("main.Desktop.Action", "overlay-live-frame", "").catch(
				() => {},
			);
		});
		return () => cancelAnimationFrame(frame);
	}, [live]);
	if (!view || !visible) return null;
	const { Preview, Current } = view.Overlay;
	const now = view.Match.Clock ?? 0;
	const muted = view.Prefs.Muted;
	const controls = [
		view.Paused
			? { op: "resume", title: "恢复播报", icon: <Play /> }
			: { op: "pause", title: "暂停播报", icon: <Pause /> },
		{
			op: "mute",
			title: muted ? "取消静音" : "静音",
			icon: muted ? <VolumeX /> : <Volume2 />,
		},
	];
	return (
		<aside
			className="hud"
			onPointerDown={(event) => {
				if (
					act &&
					event.isPrimary &&
					event.button === 0 &&
					!(event.target as Element).closest("button")
				) {
					event.preventDefault();
					endDrag.current?.();
					const dx = Math.round(event.clientX);
					const dy = Math.round(event.clientY);
					endDrag.current = beginDrag(
						event.currentTarget,
						window,
						event.pointerId,
						() => Call.ByName("main.Desktop.DragOverlay", dx, dy),
					);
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
					<strong>30 秒后</strong>
				</div>
			) : (
				Current?.map((e) => (
					<div className="hudRow" key={`${e.ID}-${e.Target}-${e.Lead}`}>
						<EventIcon id={e.ID} />
						<b>{e.ID === "rune.power.late" ? "强化符" : e.Name}</b>
						<strong className={e.Trigger > now ? "upcoming" : undefined}>
							{remaining(e.Target - now)}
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
						disabled={!act || !view.HasVoice}
						onClick={() => act?.(c.op, "")}
					>
						{c.icon}
					</button>
				))}
			</div>
		</aside>
	);
}
