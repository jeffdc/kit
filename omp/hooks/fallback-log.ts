// Logs every model fallback OMP makes, in the main session and in subagents, to
// ~/.omp/agent/fallbacks.jsonl (one JSON object per line). The TUI shows a
// fallback once; this keeps a record of which model took over, when, and why.
// Installed by ../install.sh as ~/.omp/agent/hooks/pre/fallback-log.ts.

import * as fs from "node:fs";
import * as os from "node:os";
import * as path from "node:path";

const LOG_PATH = path.join(os.homedir(), ".omp", "agent", "fallbacks.jsonl");

// The subset of the extension API this hook uses. The fallback events are part
// of the extension API, not the legacy HookAPI types.
type Ctx = { cwd?: string; sessionManager?: { getSessionId?: () => string } };
type Pi = { on(event: string, handler: (event: Record<string, unknown>, ctx: Ctx) => unknown): void };

function record(entry: Record<string, unknown>, file = LOG_PATH): void {
	fs.appendFileSync(file, `${JSON.stringify(entry)}\n`);
}

function entry(event: Record<string, unknown>, ctx: Ctx, now = new Date()): Record<string, unknown> {
	const { type, ...fields } = event;
	return {
		at: now.toISOString(),
		event: type === "retry_fallback_applied" ? "applied" : "succeeded",
		...fields,
		cwd: ctx.cwd,
		session: ctx.sessionManager?.getSessionId?.(),
	};
}

function install(pi: Pi, file: string): void {
	const log = (event: Record<string, unknown>, ctx: Ctx) => {
		// A logging failure must never disturb the session.
		try {
			record(entry(event, ctx), file);
		} catch {}
	};
	pi.on("retry_fallback_applied", log);
	pi.on("retry_fallback_succeeded", log);
}

export default function fallbackLog(pi: Pi): void {
	install(pi, LOG_PATH);
}

// Exported for tests only.
export const _internal = { entry, record, install };
