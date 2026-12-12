"use client";
import { useState } from "react";
import { useSession } from "next-auth/react";
import { ApiClient } from "@/lib/api-client";

export function DeliveryIntentPanel({ endpointId }: { endpointId: string }) {
  const { data: session } = useSession();
  const [fingerprint, setFingerprint] = useState("");
  const [status, setStatus] = useState<{ kind: "ok" | "err"; msg: string } | null>(null);

  async function submit() {
    try {
      if (!session?.user?.accessToken) throw new Error("no session");
      const client = new ApiClient(process.env.NEXT_PUBLIC_INGESTION_API_URL ?? "", () => session.user.accessToken);
      const res = await client.post<{ intent_id: string }>("/v1/delivery/intents", {
        endpoint_id: endpointId,
        fingerprint,
      });
      setStatus({ kind: "ok", msg: `Intent ${res.intent_id.slice(0, 8)} planned` });
    } catch (e) {
      setStatus({ kind: "err", msg: (e as Error).message });
    }
  }

  return (
    <div className="panel">
      <h2>Plan delivery</h2>
      <label>
        Fingerprint:{" "}
        <input
          value={fingerprint}
          onChange={(e) => setFingerprint(e.target.value)}
          placeholder="OS|app|arch|vendor"
          style={{ width: 320 }}
        />
      </label>
      <div style={{ marginTop: 8 }}>
        <button className="btn" onClick={submit} disabled={!session || !fingerprint}>
          Plan
        </button>
      </div>
      {status && (
        <p className={status.kind === "ok" ? "muted" : "error"} style={{ marginTop: 8 }}>
          {status.msg}
        </p>
      )}
    </div>
  );
}
