export function clock(n: number | null) {
	if (n === null) return "—:—";
	const sec = Math.abs(n);
	return (
		(n < 0 ? "−" : "") +
		String(Math.floor(sec / 60)).padStart(2, "0") +
		":" +
		String(sec % 60).padStart(2, "0")
	);
}

export function remaining(seconds: number) {
	if (seconds <= 0) return "现在";
	return (
		(seconds >= 60 ? `${Math.floor(seconds / 60)} 分 ` : "") +
		(seconds % 60) +
		" 秒后"
	);
}
