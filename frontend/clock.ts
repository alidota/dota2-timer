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
