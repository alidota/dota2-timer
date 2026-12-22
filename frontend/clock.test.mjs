import assert from "node:assert/strict";
import test from "node:test";
import { clock } from "./clock.ts";

test("waiting, pre-game, zero and long games", () => {
	assert.equal(clock(null), "—:—");
	assert.equal(clock(-61), "−01:01");
	assert.equal(clock(0), "00:00");
	assert.equal(clock(6001), "100:01");
});
