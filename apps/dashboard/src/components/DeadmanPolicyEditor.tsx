"use client";
import { useState } from "react";
import { useSession } from "next-auth/react";
import { ApiClient } from "@/lib/api-client";

export function DeadmanPolicyEditor({
  initialTTLSecs,
  initialWipeOnExpiry,
}: {
  initialTTLSecs: number;
  initialWipeOnExpiry: boolean;
}) {
  const { data: session } = useSession();
  const [ttl, setTTL] = useState(initialTTLSecs);
  const [wipe, setWipe] = useState(initialWipeOnExpiry);
  const [status, setStatus] = useState<{ kind: "ok" | "err"; msg: string } | null>(null);

  async function save() {
    try {
      if (!session?.user?.accessToken) throw new Error("no session");
      const c = new ApiClient(process.env.NEXT_PUBLIC_INGESTION_API_URL ?? "", () => session.user.accessToken);
      await c.post("/v1/delivery/deadman-policy", {
        ttl_secs: ttl,
        wipe_on_expiry: wipe,
      });
      setStatus({ kind: "ok", msg: "saved" });
    } catch (e) {
      setStatus({ kind: "err", msg: (e as Error).message });
    }
  }

  const days = Math.round(ttl / 86400);
  return (
    <div className="panel">
      <h2>Dead-man&apos;s switch</h2>
      <p className="muted">
        If the agent cannot reach C2 for this duration, it wipes local state and idles.
      </p>
      <label>
        TTL (days):{" "}
        <input
          type="number"
          value={days}
          min={1}
          max={365}
          onChange={(e) => setTTL(Number(e.target.value) * 86400)}
        />
      </label>
      <div style={{ marginTop: 8 }}>
        <label>
          <input type="checkbox" checked={wipe} onChange={(e) => setWipe(e.target.checked)} />{" "}
          Wipe local state on expiry
        </label>
      </div>
      <div style={{ marginTop: 8 }}>
        <button className="btn" onClick={save} disabled={!session}>Save</button>
      </div>
      {status && (
        <p className={status.kind === "ok" ? "muted" : "error"}>{status.msg}</p>
      )}
    </div>
  );
}
