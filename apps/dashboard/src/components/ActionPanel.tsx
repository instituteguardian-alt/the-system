"use client";
import { useState } from "react";

const KINDS = [
  "action_message_mutate",
  "action_file_inject",
  "action_trigger_send",
] as const;

export function ActionPanel() {
  const [endpoint, setEndpoint] = useState("");
  const [kind, setKind] = useState<(typeof KINDS)[number]>("action_trigger_send");
  const [payload, setPayload] = useState("{}");
  const [status, setStatus] = useState<{ kind: "ok" | "err"; msg: string } | null>(null);

  async function submit() {
    try {
      const body = {
        endpoint_id: endpoint,
        kind,
        payload: JSON.parse(payload) as Record<string, unknown>,
      };
      const res = await fetch("/api/proxy/v1/actions", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify(body),
      });
      if (!res.ok) throw new Error(`HTTP ${res.status}`);
      setStatus({ kind: "ok", msg: "Action authorized" });
    } catch (e) {
      setStatus({ kind: "err", msg: (e as Error).message });
    }
  }

  return (
    <div className="panel">
      <h2>Dispatch action</h2>
      <label>Endpoint ID: <input value={endpoint} onChange={(e) => setEndpoint(e.target.value)} /></label>
      <div style={{ marginTop: 8 }}>
        <label>Kind:{" "}
          <select value={kind} onChange={(e) => setKind(e.target.value as (typeof KINDS)[number])}>
            {KINDS.map((k) => <option key={k} value={k}>{k}</option>)}
          </select>
        </label>
      </div>
      <textarea
        value={payload}
        onChange={(e) => setPayload(e.target.value)}
        rows={4}
        style={{ width: "100%", marginTop: 8, fontFamily: "monospace", fontSize: 12 }}
      />
      <div style={{ marginTop: 8 }}>
        <button className="btn" onClick={submit}>Dispatch</button>
      </div>
      {status && (
        <p className={status.kind === "ok" ? "muted" : "error"} style={{ marginTop: 8 }}>
          {status.msg}
        </p>
      )}
    </div>
  );
}
