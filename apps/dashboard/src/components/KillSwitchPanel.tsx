"use client";
import { useState } from "react";
import { useSession } from "next-auth/react";
import { ApiClient } from "@/lib/api-client";

/**
 * Operator-facing kill switch. Calling this sets the endpoint's status to
 * `suspended`, which the agent observes on its next poll and turns into a
 * local kill (see DeliveryService: on suspend, it stops polling and reports
 * `cancelled` via C2).
 */
export function KillSwitchPanel({ endpointId }: { endpointId: string }) {
  const { data: session } = useSession();
  const [status, setStatus] = useState<{ kind: "ok" | "err"; msg: string } | null>(null);

  async function trigger() {
    try {
      if (!session?.user?.accessToken) throw new Error("no session");
      const client = new ApiClient(process.env.NEXT_PUBLIC_INGESTION_API_URL ?? "", () => session.user.accessToken);
      await client.patch(`/v1/endpoints/${endpointId}/status`, { status: "suspended" });
      setStatus({ kind: "ok", msg: "Endpoint suspended; agent will kill on next poll" });
    } catch (e) {
      setStatus({ kind: "err", msg: (e as Error).message });
    }
  }

  return (
    <div className="panel">
      <h2>Kill switch</h2>
      <p className="muted">Suspends the endpoint. The agent cancels delivery and reports via C2.</p>
      <button className="btn btn-danger" onClick={trigger} disabled={!session}>
        Suspend endpoint
      </button>
      {status && (
        <p className={status.kind === "ok" ? "muted" : "error"} style={{ marginTop: 8 }}>
          {status.msg}
        </p>
      )}
    </div>
  );
}
