import { Call } from "@wailsio/runtime";
import { Braces, List, Save } from "lucide-react";
import { useState } from "react";
import { EventIcon } from "./EventIcon";
import { type Config, schedule, serializeRules } from "./rules";

export function Editor({
	preset,
	saved,
	onSave,
}: {
	saved: Config;
	preset: string;
	onSave: (config: Config) => void;
}) {
	const [draft, set] = useState(saved);
	const [inputs, change] = useState<Record<string, string>>({});
	const [raw, write] = useState<string | null>(null);
	const [message, notify] = useState("");
	const [busy, lock] = useState(false);
	const [dirty, mark] = useState(false);
	const [selection, select] = useState<string | null>(null);
	function edit(role = "custom") {
		select(role);
		mark(true);
		notify("");
	}
	function replace(c: Config) {
		select(null);
		set(c);
		change({});
		write(null);
	}
	function serialize() {
		if (raw !== null) return raw;
		return serializeRules(draft, inputs);
	}
	async function run(task: () => Promise<void>) {
		lock(true);
		notify("");
		try {
			await task();
		} catch (e) {
			notify(String(e));
		} finally {
			lock(false);
		}
	}
	return (
		<section>
			<div className="heading">
				<h1>提醒规则</h1>
				<button
					className="primary"
					type="button"
					disabled={busy || !dirty}
					onClick={() =>
						run(async () => {
							const text = serialize();
							await Call.ByName("main.Desktop.Save", text);
							const current = JSON.parse(
								await Call.ByName("main.Desktop.Rules", "current"),
							);
							replace(current);
							onSave(current);
							mark(false);
							notify("已保存");
						})
					}
				>
					<Save />
					保存规则
				</button>
			</div>
			<div className="tools">
				<label>
					角色预设{" "}
					<select
						disabled={busy}
						value={selection ?? preset}
						onChange={(e) => {
							const role = e.target.value;
							run(async () => {
								const config = JSON.parse(
									await Call.ByName("main.Desktop.Rules", role),
								);
								replace(config);
								edit(role);
							});
						}}
					>
						<option value="custom" disabled>
							自定义
						</option>
						<option value="">默认</option>
						<option value="all">全部</option>
						<option value="support">辅助</option>
						<option value="mid">中单</option>
						<option value="core">核心</option>
					</select>
				</label>
				<button
					type="button"
					disabled={busy || !dirty}
					onClick={() => {
						replace(saved);
						mark(false);
						notify("");
					}}
				>
					撤销更改
				</button>
				<span className="spacer" />
				<button
					type="button"
					disabled={busy}
					onClick={() => {
						try {
							if (raw === null) {
								write(serialize());
								notify("");
							} else if (!dirty) {
								write(null);
							} else notify("请保存或撤销 JSON 更改后返回列表。");
						} catch (e) {
							notify(String(e));
						}
					}}
				>
					{raw === null ? (
						<>
							<Braces />
							高级编辑
						</>
					) : (
						<>
							<List />
							规则列表
						</>
					)}
				</button>
			</div>
			<p className="hint" role="status">
				{message ||
					(dirty
						? "尚未保存 · 载入预设将替换当前编辑内容。"
						: "多个提前量用逗号分隔，0 表示事件发生时提醒。")}
			</p>
			{raw !== null ? (
				<textarea
					spellCheck={false}
					disabled={busy}
					aria-label="规则 JSON"
					value={raw}
					onChange={(e) => {
						edit();
						write(e.target.value);
					}}
				/>
			) : (
				<div className="ruleList">
					<div className="rule labels">
						<span>事件</span>
						<span>比赛时间</span>
						<span>提前量（秒）</span>
						<span>语音</span>
						<span>浮窗</span>
						<span>启用</span>
					</div>
					{draft.Rules?.filter((r) => r.ID !== "bounty" || r.Enabled).map(
						(r) => (
							<div key={r.ID} className="rule">
								<span className="name">
									<EventIcon id={r.ID} />
									{r.Name}
								</span>
								<span className="muted">{schedule(r)}</span>
								<input
									disabled={busy}
									aria-label={`${r.Name}提前秒数`}
									value={
										Object.hasOwn(inputs, r.ID)
											? inputs[r.ID]
											: r.Before.join(", ")
									}
									onChange={(e) => {
										edit();
										change({ ...inputs, [r.ID]: e.target.value });
									}}
								/>
								{["audio", "overlay"].map((ch) => (
									<input
										type="checkbox"
										key={ch}
										aria-label={r.Name + (ch === "audio" ? "语音" : "浮窗")}
										checked={r.Channels.includes(ch)}
										disabled={busy}
										onChange={() => {
											const Channels = r.Channels.includes(ch)
												? r.Channels.filter((c) => c !== ch)
												: [...r.Channels, ch];
											if (!Channels.length) {
												notify("请保留一个提醒通道，或关闭整条规则。");
												return;
											}
											edit();
											set({
												...draft,
												Rules: (draft.Rules ?? []).map((item) =>
													item === r ? { ...r, Channels } : item,
												),
											});
										}}
									/>
								))}
								<input
									type="checkbox"
									role="switch"
									aria-checked={r.Enabled}
									disabled={busy}
									aria-label={`启用${r.Name}`}
									checked={r.Enabled}
									onChange={() => {
										edit();
										set({
											...draft,
											Rules: (draft.Rules ?? []).map((item) =>
												item === r ? { ...r, Enabled: !r.Enabled } : item,
											),
										});
									}}
								/>
							</div>
						),
					)}
				</div>
			)}
		</section>
	);
}
