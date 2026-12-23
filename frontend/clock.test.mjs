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
