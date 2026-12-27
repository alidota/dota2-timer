import assert from "node:assert/strict";
import test from "node:test";
import { clock } from "./clock.ts";

test("waiting, pre-game, zero and long games", () => {
	assert.equal(clock(null), "—:—");
	assert.equal(clock(-61), "−01:01");
	assert.equal(clock(0), "00:00");
	assert.equal(clock(6001), "100:01");
});

import { readFileSync } from "node:fs";
import { leads, schedule, serializeRules } from "./rules.ts";

test("lead times accept Chinese punctuation and reject invalid values", () => {
	assert.deepEqual(leads("15， 0"), [15, 0]);
	for (const invalid of ["", "15,", "-1", "2.2", "3601", "0,0"])
		assert.throws(() => leads(invalid));
});
test("changes preserve all remaining rule fields", () => {
	const config = JSON.parse(
		readFileSync(
			new URL("../internal/reminder/defaults.json", import.meta.url),
			"utf8",
		),
	);
	assert.equal(
		schedule(config.Rules.find((r) => r.ID === "rune.water")),
		"02:00、04:00",
	);
	const updated = JSON.parse(serializeRules(config, { neutral: "30,0" }));
	config.Rules.find((r) => r.ID === "neutral").Before = [30, 0];
	assert.deepEqual(updated, config);
});

import { axis, markers } from "./timeline.ts";

test("timeline uses trigger seconds, groups collisions and handles pregame", () => {
	const a = axis(157);
	assert.equal(a.start, 0);
	assert.equal(a.end, 360);
	const entries = [
		{ Name: "莲花", Trigger: 165 },
		{ Name: "野怪", Trigger: 165 },
		{ Name: "圣水符", Trigger: 225 },
		{ Name: "强化符", Trigger: 330 },
	];
	const pts = markers(a, entries);
	assert.equal(pts.length, 3);
	assert.equal(pts[0].names.length, 2);
	assert.ok(pts[0].pct < 50 && pts[1].pct < (100 * 4) / 6);
	assert.equal(axis(-10).start, -60);
	assert.ok(axis(5500).end > 5500);
});

import { beginDrag } from "./drag.ts";

test("overlay only moves while held and releases on cancellation", async (t) => {
	t.mock.timers.enable({ apis: ["setTimeout"] });
	class Surface extends EventTarget {
		captured = false;
		setPointerCapture() {
			this.captured = true;
		}
		hasPointerCapture() {
			return this.captured;
		}
		releasePointerCapture() {
			this.captured = false;
		}
	}
	const surface = new Surface();
	const host = new EventTarget();
	let moves = 0;
	const move = (buttons) =>
		surface.dispatchEvent(
			Object.assign(new Event("pointermove"), { buttons, pointerId: 7 }),
		);
	for (const end of [
		"pointerup",
		"pointercancel",
		"lostpointercapture",
		"blur",
		"buttons",
		"cleanup",
		"idle",
		"pagehide",
	]) {
		const stop = beginDrag(surface, host, 7, async () => {
			moves++;
		});
		assert.ok(surface.captured);
		const before = moves;
		move(1);
		await Promise.resolve();
		assert.equal(moves, before + 1);
		if (end === "idle") t.mock.timers.tick(2000);
		else if (end === "blur" || end === "pagehide")
			host.dispatchEvent(new Event(end));
		else if (end === "buttons") move(0);
		else if (end === "cleanup") stop();
		else surface.dispatchEvent(Object.assign(new Event(end), { pointerId: 7 }));
		assert.equal(surface.captured, false);
		move(1);
		assert.equal(moves, before + 1);
	}
});

import { remaining } from "./clock.ts";

test("remaining time uses trigger, including under a minute", () => {
	assert.equal(remaining(70), "1 分 10 秒后");
	assert.equal(remaining(10), "10 秒后");
	assert.equal(remaining(0), "现在");
});
