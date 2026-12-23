import { clock } from "./clock.ts";

export type Rule = {
	ID: string;
	Channels: string[];
	Name: string;
	Enabled: boolean;
	Before: number[];
	Start: number;
	Type: string;
	Interval: number;
	Times: number[] | null;
	Until: number | null;
};
export type Config = { Version: string; Rules: Rule[] | null };
export function schedule(r: Rule) {
	const when =
		r.Type === "list"
			? r.Times?.map(clock).join("、")
			: r.Type === "once"
				? clock(r.Start)
				: clock(r.Start) +
					" 起，每 " +
					(r.Interval % 60 === 0
						? `${r.Interval / 60} 分钟`
						: `${r.Interval} 秒`);
	return r.Until != null ? `${when}，至 ${clock(r.Until)}` : when;
}
export function leads(value: string) {
	const parts = value.split(/[,，]/).map((s) => s.trim());
	const values = parts.map(Number);
	if (
		parts.some((s) => !/^\d+$/.test(s)) ||
		values.some((n) => n > 3600) ||
		parts.length > 12 ||
		new Set(values).size !== parts.length
	)
		throw new Error("请填写 1 至 12 个不重复的整数，范围为 0–3600 秒。");
	return values;
}

export function serializeRules(config: Config, inputs: Record<string, string>) {
	return JSON.stringify(
		{
			...config,
			Rules: (config.Rules ?? []).map((r) => {
				const value = Object.hasOwn(inputs, r.ID)
					? inputs[r.ID]
					: r.Before.join(",");
				try {
					return { ...r, Before: leads(value) };
				} catch (e) {
					throw new Error(`${r.Name} · ${String(e)}`);
				}
			}),
		},
		null,
		2,
	);
}
