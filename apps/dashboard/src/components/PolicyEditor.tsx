"use client";
import { useState } from "react";

export function PolicyEditor() {
  const [version, setVersion] = useState(2);
  const [json, setJson] = useState(
    JSON.stringify(
      {
        budgets: { bytes_per_day: 1_000_000, events_per_hour: 10_000 },
        shed: { critical: 0, high: 80, normal: 60, low: 40 },
        allowed_channels: ["session", "sensor", "input", "storage", "state", "firmware"],
        actions_enabled: true,
      },
      null,
      2,
    ),
  );
  const [status, setStatus] = useState<{ kind: "ok" | "err"; msg: string } | null>(null);

  async function submit() {
    try {
      const body = JSON.parse(json) as Record<string, unknown>;
      const res = await fetch("/api/proxy/v1/policies", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ version, ...body }),
      });
      if (!res.ok) throw new Error(`HTTP ${res.status}`);
      setStatus({ kind: "ok", msg: "Policy issued" });
    } catch (e) {
      setStatus({ kind: "err", msg: (e as Error).message });
    }
  }

  return (
    <div className="panel">
      <h2>Issue new policy</h2>
      <label>
        Version:{" "}
        <input
          type="number"
          value={version}
          onChange={(e) => setVersion(Number(e.target.value))}
        />
      </label>
      <textarea
        value={json}
        onChange={(e) => setJson(e.target.value)}
        rows={14}
        style={{ width: "100%", marginTop: 8, fontFamily: "monospace", fontSize: 12 }}
      />
      <div style={{ marginTop: 8 }}>
        <button className="btn" onClick={submit}>Issue</button>
      </div>
      {status && (
        <p className={status.kind === "ok" ? "muted" : "error"} style={{ marginTop: 8 }}>
          {status.msg}
        </p>
      )}
    </div>
  );
}
