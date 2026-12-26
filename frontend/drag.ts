// Use only pointer events delivered to this HUD. Never enter the native caption move loop.
export function beginDrag(
	el: HTMLElement,
	host: Window,
	id: number,
	move: () => Promise<unknown>,
) {
	const listeners = new AbortController();
	const options = { signal: listeners.signal };
	let busy = false;
	let idle: number;
	function stop() {
		if (listeners.signal.aborted) return;
		listeners.abort();
		clearTimeout(idle);
		clearTimeout(limit);
		if (el.hasPointerCapture(id)) el.releasePointerCapture(id);
	}
	function arm() {
		clearTimeout(idle);
		idle = globalThis.setTimeout(stop, 2000);
	}
	function finish(event: PointerEvent) {
		if (event.pointerId === id) stop();
	}
	el.setPointerCapture(id);
	const limit = globalThis.setTimeout(stop, 15000);
	arm();
	el.addEventListener("pointerup", finish, options);
	el.addEventListener("pointercancel", finish, options);
	el.addEventListener("lostpointercapture", finish, options);
	host.addEventListener("blur", stop, options);
	host.addEventListener("pagehide", stop, options);
	el.addEventListener(
		"pointermove",
		(event) => {
			if (event.pointerId !== id) return;
			if (!(event.buttons & 1)) return stop();
			arm();
			if (busy) return;
			busy = true;
			void move().then(() => {
				busy = false;
			}, stop);
		},
		options,
	);
	return stop;
}
