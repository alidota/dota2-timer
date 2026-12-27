import { ArrowRight, Check, Moon, Play, Square, Sun } from "lucide-react";
import { type Controls, Switch } from "./Dashboard";
import { Overlay } from "./Overlay";

export function ThemeChoice({ v, act, busy }: Controls) {
	return (
		<div className="themes">
			{(["jade", "river"] as const).map((id) => (
				<button
					key={id}
					type="button"
					className={`choice ${id}`}
					aria-pressed={id === v.Prefs.Theme}
					disabled={busy}
					onClick={() => act("theme", id)}
				>
					{id === "jade" ? <Sun /> : <Moon />}
					{id === "jade" ? "浅色" : "深色"}
					{id === v.Prefs.Theme && <Check />}
				</button>
			))}
		</div>
	);
}
export function Welcome({
	v,
	act,
	busy,
	go,
}: Controls & { go: (n: number) => void }) {
	const ready = v.Setup === "配置正常" && v.Listener.startsWith("127.");
	return (
		<section className="panel welcome">
			<h1>欢迎使用 Dota Timer</h1>
			<p>选择比赛概览的样式，之后可在顶部随时切换。</p>
			<ThemeChoice v={v} act={act} busy={busy} />
			<h2>游戏连接</h2>
			<p>
				{v.Install.Game ? "已找到 Dota 2" : "尚未找到 Dota 2"} ·{" "}
				{v.Setup || "等待配置"} · {v.Listener}
			</p>
			<p>
				{ready
					? "进入玩家视角后，提醒会随比赛时钟自动开始。"
					: "在通用设置中检查安装目录和 GSI，配置后请重启游戏。"}
			</p>
			<h2>提醒方式</h2>
			<p>
				{v.HasVoice
					? "已加载语音模块，可在语音设置中试听。"
					: "当前版本不含可用语音包。"}
				{v.Overlay.Available && "按 Ctrl+Alt+O 开关浮窗，Ctrl+Alt+P 更换位置。"}
			</p>
			<div className="tools">
				<button
					type="button"
					className="primary"
					disabled={busy}
					onClick={() => {
						act("welcome", "true");
						go(ready ? 0 : 4);
					}}
				>
					{ready ? "进入概览" : "检查连接"}
					<ArrowRight />
				</button>
				<button
					type="button"
					disabled={busy}
					onClick={() => act("welcome", "true")}
				>
					跳过引导
				</button>
			</div>
		</section>
	);
}
export function AudioSettings({ v, act, busy }: Controls) {
	const p = v.Prefs;
	return (
		<section>
			<h1>语音设置</h1>
			{v.HasVoice && (
				<p>昼夜切换需在提醒设置中启用。暂停仅本次有效，静音会保存。</p>
			)}
			<div className="setting">
				语音播报
				<Switch
					label="语音播报"
					disabled={busy || !v.HasVoice}
					checked={v.HasVoice && !p.Muted}
					onChange={() => act("mute")}
				/>
			</div>
			{!v.HasVoice ? (
				<p>
					{v.Demo
						? "回放模式保持静音。"
						: "当前无可用语音包。请使用 Windows 内置语音版 DotaTimer-Voice.exe。"}
				</p>
			) : (
				<>
					<label className="setting">
						声音
						<select
							value={p.Tone ? "tone" : "voice"}
							disabled={busy}
							onChange={() => act("tone")}
						>
							<option value="voice">中文语音</option>
							<option value="tone">短提示音</option>
						</select>
					</label>
					<label className="setting">
						播报音量
						<select
							disabled={busy}
							value={p.Volume}
							onChange={(e) => act("volume", e.target.value)}
						>
							{[25, 50, 65, 75, 85, 100].map((n) => (
								<option key={n} value={n}>
									{n}%
								</option>
							))}
						</select>
					</label>
					<div className="auditionHead">
						<div>
							<h2>试听</h2>
							<p className="hint">静音时也可试听。比赛提醒优先播放。</p>
						</div>
						<button
							type="button"
							disabled={busy}
							onClick={() => act("stop-audio")}
						>
							<Square />
							停止试听
						</button>
					</div>
					<div className="auditionList">
						{Object.entries({
							"rune.water.prepare": "圣水符",
							"rune.power.prepare": "强化符（功能符）",
							"day.execute": "常规天亮",
							"night.execute": "常规入夜",
							"lotus.prepare": "莲花 · 提前 15 秒",
							"wisdom.execute": "经验符 · 提前提醒",
							"tormentor.execute": "魔方 · 到点",
							"pull.execute": "拉野 · 到点",
						}).map(([id, label]) => (
							<div key={id} className="setting">
								{label}
								<button
									type="button"
									disabled={busy}
									onClick={() => act("audition", id)}
								>
									<Play />
									试听
								</button>
							</div>
						))}
					</div>
				</>
			)}
		</section>
	);
}
export function OverlaySettings({ v, act, busy }: Controls) {
	return (
		<section>
			<h1>浮窗设置</h1>
			<div className="sample">
				<Overlay view={{ ...v, Overlay: { ...v.Overlay, Preview: true } }} />
			</div>
			{!v.Overlay.Available ? (
				<p>游戏浮窗仅支持 Windows。</p>
			) : (
				<>
					<div className="setting">
						游戏浮窗
						<Switch
							label="游戏浮窗"
							checked={!v.Prefs.Hidden}
							disabled={busy}
							onChange={() => act("overlay")}
						/>
					</div>
					<div className="setting">
						持续显示倒计时
						<Switch
							label="持续显示倒计时"
							checked={!v.Prefs.CuesOnly}
							disabled={busy}
							onChange={() => act("cues-only")}
						/>
					</div>
					{(["Opacity", "Size"] as const).map((key) => (
						<label key={key} className="setting">
							{key === "Size" ? "浮窗大小" : "背景不透明度"}
							<select
								value={v.Prefs[key]}
								disabled={busy}
								onChange={(e) => act(key.toLowerCase(), e.target.value)}
							>
								{(key === "Size"
									? [70, 85, 100]
									: [35, 50, 65, 80, 92, 100]
								).map((n) => (
									<option key={n} value={n}>
										{n}%
									</option>
								))}
							</select>
						</label>
					))}
					<div className="setting">
						预设{" "}
						{v.Prefs.Position < 4
							? "主屏"
							: `屏幕 ${Math.floor(v.Prefs.Position / 4) + 1}`}{" "}
						· {["右上", "右下", "左下", "左上"][v.Prefs.Position % 4]}
						<div className="tools">
							<button
								type="button"
								disabled={busy}
								onClick={() => act("overlay-preview")}
							>
								{v.Overlay.Preview ? "结束预览" : "预览浮窗"}
							</button>
							<button
								type="button"
								disabled={busy}
								onClick={() => act("overlay-move")}
							>
								换位置
							</button>
							<button
								type="button"
								disabled={busy}
								onClick={() => act("overlay-primary")}
							>
								回到主屏
							</button>
						</div>
					</div>
					<p>
						{v.Overlay.ShortcutError
							? "快捷键注册失败，请使用按钮。"
							: "Ctrl+Alt+O 开关浮窗 · Ctrl+Alt+P 轮换屏幕与四角"}
					</p>
					<p className="hint">
						拖动提醒行调整位置。关闭持续显示后，仅在触发时显示约 5
						秒。浮窗会接收鼠标点击。推荐使用无边框窗口，切到其他应用时浮窗仍可能置顶。
					</p>
				</>
			)}
		</section>
	);
}
