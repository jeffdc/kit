import { describe, expect, test } from "bun:test";
import * as fs from "node:fs";
import * as os from "node:os";
import * as path from "node:path";
import { _internal } from "./fallback-log";

const { entry, install } = _internal;
const ctx = { cwd: "/home/u/dev/project", sessionManager: { getSessionId: () => "s1" } };

describe("entry", () => {
	test("applied", () =>
		expect(entry({ type: "retry_fallback_applied", from: "a/x", to: "b/y", role: "default", reason: "usage limit" }, ctx, new Date(0))).toEqual({
			at: "1970-01-01T00:00:00.000Z",
			event: "applied",
			from: "a/x",
			to: "b/y",
			role: "default",
			reason: "usage limit",
			cwd: "/home/u/dev/project",
			session: "s1",
		}));
	test("succeeded", () =>
		expect(entry({ type: "retry_fallback_succeeded", model: "b/y", role: "default" }, {}, new Date(0))).toEqual({
			at: "1970-01-01T00:00:00.000Z",
			event: "succeeded",
			model: "b/y",
			role: "default",
			cwd: undefined,
			session: undefined,
		}));
});

describe("hook wiring", () => {
	type Handler = (event: Record<string, unknown>, ctx: unknown) => unknown;
	const load = (file: string) => {
		const handlers = new Map<string, Handler>();
		install({ on: (name, h) => handlers.set(name, h as Handler) }, file);
		return handlers;
	};

	test("appends one line per event", () => {
		const file = path.join(fs.mkdtempSync(path.join(os.tmpdir(), "fallback-log-")), "fallbacks.jsonl");
		const handlers = load(file);
		handlers.get("retry_fallback_applied")!({ type: "retry_fallback_applied", from: "a/x", to: "b/y", role: "slow" }, ctx);
		handlers.get("retry_fallback_succeeded")!({ type: "retry_fallback_succeeded", model: "b/y", role: "slow" }, ctx);
		const lines = fs.readFileSync(file, "utf8").trim().split("\n").map((l) => JSON.parse(l));
		expect(lines.map((l) => l.event)).toEqual(["applied", "succeeded"]);
		expect(lines[0]).toMatchObject({ from: "a/x", to: "b/y", role: "slow", session: "s1" });
	});

	test("a write failure does not throw", () => {
		const handlers = load("/nonexistent-dir/fallbacks.jsonl");
		expect(() => handlers.get("retry_fallback_applied")!({ type: "retry_fallback_applied" }, ctx)).not.toThrow();
	});
});
