/**
 * Lightweight API gateway helpers for Layer 6 (Phase 3).
 * - Read-mostly routes
 * - Simple in-process rate limit (per-token token bucket)
 * - All sensitive operations still audited at the planner / ingestion boundary
 */

const buckets = new Map<string, { tokens: number; updated: number }>();

const RATE = 60; // requests
const WINDOW_MS = 60_000;

export function rateLimit(key: string): boolean {
  const now = Date.now();
  let b = buckets.get(key);
  if (!b || now - b.updated > WINDOW_MS) {
    b = { tokens: RATE, updated: now };
    buckets.set(key, b);
  }
  if (b.tokens <= 0) return false;
  b.tokens -= 1;
  return true;
}

export function assertRateLimit(key: string): void {
  if (!rateLimit(key)) {
    throw new Error("rate_limited");
  }
}
