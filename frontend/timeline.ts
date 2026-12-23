export function axis(now: number) {
	const start =
		Math.max(Math.floor(now / 60) - 2, Math.min(0, Math.floor(now / 60))) * 60;
	return {
		start,
		end: start + 360,
		position: (time: number) => ((time - start) * 100) / 360,
	};
}
export function markers(
	range: ReturnType<typeof axis>,
	items: { Trigger: number; Name: string }[],
) {
	const groups = new Map<number, string[]>();
	for (const item of items) {
		if (item.Trigger < range.start || item.Trigger > range.end) continue;
		const names = groups.get(item.Trigger) ?? [];
		names.push(item.Name);
		groups.set(item.Trigger, names);
	}
	return [...groups].map(([time, names]) => ({
		time,
		names,
		pct: range.position(time),
	}));
}
