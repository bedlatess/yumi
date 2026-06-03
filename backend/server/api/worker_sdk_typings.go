package api

// WorkerSDKTypings is the canonical TypeScript declaration shipped to
// developers writing yumi.worker.run / cron job / HTTP trigger scripts.
// Served verbatim from /api/worker/yumi.d.ts so users can drop it next to
// their script and get full IDE completion.
//
// Keep this in sync with worker.go (RunJSWorkerWithRequest).
const WorkerSDKTypings = `// Yumi Worker Runtime — TypeScript declarations
//
// Drop this file next to your script and reference it with:
//   /// <reference path="./yumi.d.ts" />
//
// Scripts run in a goja-based sandbox. They MUST return a JSON-serializable
// value (object / array / string / number / boolean / null). The returned
// value becomes the JSON-RPC result, the trigger HTTP response, or the
// stored cron-job result, depending on the entry point.

declare global {
  /**
   * Tenant-scoped runtime injected into every worker script. All KV
   * operations are silently namespaced under the owning token, so
   * different tenants cannot collide on keys nor read each other's data.
   */
  const yumi: YumiRuntime;

  /**
   * HTTP request payload — only present in scripts invoked through an
   * HTTP trigger (POST /api/triggers/<slug>). undefined for cron jobs
   * and direct yumi.worker.run calls.
   */
  const request: HTTPRequest | undefined;

  /**
   * Captured into per-run logs viewable in the dashboard. Up to 64KB of
   * output is stored; further writes are dropped silently. log/info/warn/
   * error/debug all write to the same buffer with a level tag.
   */
  const console: {
    log(...args: unknown[]): void;
    info(...args: unknown[]): void;
    warn(...args: unknown[]): void;
    error(...args: unknown[]): void;
    debug(...args: unknown[]): void;
  };

  interface YumiRuntime {
    /** Read a value from the tenant KV store. Returns "" if unset. */
    kvGet(key: string): string;

    /** Write a value to the tenant KV store. Overwrites silently. */
    kvSet(key: string, value: string): void;

    /** Delete a key. No-op if the key does not exist. */
    kvDelete(key: string): void;

    /**
     * List keys whose tenant-scoped name starts with the given prefix.
     * The prefix and returned keys are user-facing (no tenant header).
     * Default limit is 100, capped at 1000.
     */
    kvList(prefix: string, limit?: number): string[];

    /** Server-side milliseconds since epoch. */
    now(): number;

    /**
     * Owning token info. undefined only on legacy global-namespace runs
     * (no token attached).
     */
    token: { id: number; name: string; type: string } | undefined;

    /**
     * Make an outbound HTTP request. The destination host MUST appear in
     * the site setting worker_allowed_hosts (exact host or *.suffix).
     * Body is capped to 256KB; per-fetch timeout and total-fetch count
     * are configurable site-wide. fetch is synchronous — it blocks the
     * script until completion or timeout.
     */
    fetch(url: string, init?: FetchInit): FetchResult;
  }

  interface FetchInit {
    method?: string; // default "GET"
    headers?: Record<string, string>;
    body?: string; // strings only — JSON.stringify your payload
  }

  interface FetchResult {
    ok: boolean;
    status?: number;
    headers?: Record<string, string>;
    body?: string;
    error?: string; // non-empty when ok=false
  }

  interface HTTPRequest {
    method: string; // "GET", "POST", ...
    path: string;   // request URL path
    query: Record<string, string>;
    headers: Record<string, string>; // Authorization/Cookie/X-Yumi-Signature stripped
    body: string;          // raw body (utf-8, capped at 256KB)
    json: any | null;      // pre-parsed body if Content-Type was JSON
    remote_ip: string;     // client IP as Yumi observed it
    received_at: number;   // unix milliseconds
  }
}

export {};
`
