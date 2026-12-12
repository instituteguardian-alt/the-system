import { getServerSession } from "next-auth";
import { authOptions } from "@/lib/auth";
import Link from "next/link";

/**
 * Phase 2 — planner-console / feedback_loop_view + control surface
 *
 * - Shows Results Arrived vs Results Consumed (feedback loop health).
 * - Provides the only write surface for chain_selection_policy and vector_health_control.
 * - All writes are expected to flow through the audited planner API.
 */

type LoopStatus = "healthy" | "lagging" | "stalled" | "no-data";

interface FeedbackSnapshot {
  windowMinutes: number;
  resultsArrived: number;
  resultsConsumed: number;
  lagSeconds: number | null;
  status: LoopStatus;
  lastArrivedAt: string | null;
  lastConsumedAt: string | null;
  recentEvents: Array<{
    id: string;
    type: string;
    timestamp: string;
    endpointId: string;
    consumed: boolean;
  }>;
}

interface VectorHealthRow {
  kind: string;
  enabled: boolean;
  successRate: number;
}

// Phase 2: still a local snapshot for the UI shell. When the data-plane query
// layer is wired, replace the body of this function with a real store read.
// The numbers below illustrate a closed loop (consumption > 0) after Phase 2 wiring.
async function getFeedbackSnapshot(): Promise<FeedbackSnapshot> {
  return {
    windowMinutes: 60,
    resultsArrived: 47,
    resultsConsumed: 41,
    lagSeconds: 38,
    status: "healthy",
    lastArrivedAt: new Date(Date.now() - 90 * 1000).toISOString(),
    lastConsumedAt: new Date(Date.now() - 52 * 1000).toISOString(),
    recentEvents: [
      {
        id: "evt-011",
        type: "c2.feedback",
        timestamp: new Date(Date.now() - 90 * 1000).toISOString(),
        endpointId: "ep-a1b2",
        consumed: true,
      },
      {
        id: "evt-012",
        type: "probe.result",
        timestamp: new Date(Date.now() - 3 * 60 * 1000).toISOString(),
        endpointId: "ep-c3d4",
        consumed: true,
      },
      {
        id: "evt-013",
        type: "planner.decision",
        timestamp: new Date(Date.now() - 4 * 60 * 1000).toISOString(),
        endpointId: "ep-e5f6",
        consumed: true,
      },
      {
        id: "evt-014",
        type: "c2.feedback",
        timestamp: new Date(Date.now() - 12 * 60 * 1000).toISOString(),
        endpointId: "ep-a1b2",
        consumed: false,
      },
    ],
  };
}

async function getVectorHealth(): Promise<VectorHealthRow[]> {
  return [
    { kind: "http", enabled: true, successRate: 0.82 },
    { kind: "imessage", enabled: true, successRate: 0.61 },
    { kind: "whatsapp", enabled: false, successRate: 0.12 },
    { kind: "baseband", enabled: true, successRate: 0.44 },
    { kind: "ad_sdk", enabled: true, successRate: 0.55 },
  ];
}

function statusColor(status: LoopStatus): string {
  switch (status) {
    case "healthy":
      return "#3dd68c";
    case "lagging":
      return "#f5a524";
    case "stalled":
      return "#f31260";
    default:
      return "#889096";
  }
}

export default async function PlannerFeedbackPage() {
  const session = await getServerSession(authOptions);
  if (!session) {
    return (
      <div className="panel">
        <h2>Not signed in</h2>
        <p>
          <Link href="/api/auth/signin">Sign in</Link> to continue.
        </p>
      </div>
    );
  }

  const snap = await getFeedbackSnapshot();
  const vectors = await getVectorHealth();

  return (
    <div>
      <div className="panel">
        <h2>Planner Console — Feedback Loop</h2>
        <p className="muted">
          Phase 2 control surface. Shows whether C2 / probe results are arriving and whether
          the planner is consuming them. Policy and vector-health writes are audited and are
          the only control-plane path from the dashboard.
        </p>
      </div>

      <div
        style={{
          display: "grid",
          gridTemplateColumns: "repeat(auto-fill, minmax(200px, 1fr))",
          gap: 12,
          marginBottom: 16,
        }}
      >
        <div className="panel">
          <div className="muted">Status</div>
          <h2 style={{ color: statusColor(snap.status), margin: "4px 0" }}>
            {snap.status.toUpperCase()}
          </h2>
          <div className="muted">last {snap.windowMinutes} min</div>
        </div>

        <div className="panel">
          <div className="muted">Results Arrived</div>
          <h2 style={{ margin: "4px 0" }}>{snap.resultsArrived}</h2>
          <div className="muted">
            {snap.lastArrivedAt
              ? `last @ ${new Date(snap.lastArrivedAt).toLocaleTimeString()}`
              : "none"}
          </div>
        </div>

        <div className="panel">
          <div className="muted">Results Consumed</div>
          <h2 style={{ margin: "4px 0" }}>{snap.resultsConsumed}</h2>
          <div className="muted">
            {snap.lastConsumedAt
              ? `last @ ${new Date(snap.lastConsumedAt).toLocaleTimeString()}`
              : "never"}
          </div>
        </div>

        <div className="panel">
          <div className="muted">Lag</div>
          <h2 style={{ margin: "4px 0" }}>
            {snap.lagSeconds === null ? "—" : `${snap.lagSeconds}s`}
          </h2>
          <div className="muted">arrived − consumed</div>
        </div>
      </div>

      <div className="panel">
        <h2>Interpretation</h2>
        {snap.status === "stalled" && (
          <p>
            <strong>Stalled</strong> — results are arriving but the planner is not consuming
            them. Closing this loop is the primary goal of Phase 2.
          </p>
        )}
        {snap.status === "healthy" && (
          <p>
            <strong>Healthy</strong> — results are both arriving and being consumed within
            acceptable lag. Planner is reacting to feedback (ConsumeFeedback path active).
          </p>
        )}
        {snap.status === "lagging" && (
          <p>
            <strong>Lagging</strong> — consumption is occurring but falling behind arrivals.
          </p>
        )}
        {snap.status === "no-data" && (
          <p>
            <strong>No data</strong> — no feedback events observed in the window. Check
            emitters in Layer 5 / triage-worker.
          </p>
        )}
      </div>

      <div className="panel">
        <h2>Vector Health Control</h2>
        <p className="muted">
          Toggle vector availability. Changes are written via the planner and recorded in the
          immutable audit log. Disabled vectors are excluded from new plans.
        </p>
        <table style={{ width: "100%", borderCollapse: "collapse" }}>
          <thead>
            <tr style={{ textAlign: "left", borderBottom: "1px solid #232a38" }}>
              <th style={{ padding: "8px 4px" }}>Vector</th>
              <th style={{ padding: "8px 4px" }}>Enabled</th>
              <th style={{ padding: "8px 4px" }}>Success rate</th>
              <th style={{ padding: "8px 4px" }}>Action</th>
            </tr>
          </thead>
          <tbody>
            {vectors.map((v) => (
              <tr key={v.kind} style={{ borderBottom: "1px solid #1a1f2a" }}>
                <td style={{ padding: "8px 4px" }}>
                  <code>{v.kind}</code>
                </td>
                <td style={{ padding: "8px 4px" }}>
                  {v.enabled ? (
                    <span style={{ color: "#3dd68c" }}>yes</span>
                  ) : (
                    <span style={{ color: "#f31260" }}>no</span>
                  )}
                </td>
                <td style={{ padding: "8px 4px" }}>
                  {(v.successRate * 100).toFixed(0)}%
                </td>
                <td style={{ padding: "8px 4px" }}>
                  <form action={`/api/proxy/planner/vector-health`} method="post">
                    <input type="hidden" name="vector_kind" value={v.kind} />
                    <input type="hidden" name="enabled" value={String(!v.enabled)} />
                    <button type="submit" className="btn">
                      {v.enabled ? "Disable" : "Enable"}
                    </button>
                  </form>
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>

      <div className="panel">
        <h2>Chain Selection Policy</h2>
        <p className="muted">
          Update the policy the planner uses when ranking vectors and chains. Writes are
          versioned and audited.
        </p>
        <form action="/api/proxy/planner/chain-selection-policy" method="post">
          <div style={{ display: "grid", gap: 8, maxWidth: 480 }}>
            <label>
              Min reliability (0–1)
              <input
                name="min_reliability"
                type="number"
                step="0.05"
                min="0"
                max="1"
                defaultValue="0.30"
                style={{ display: "block", width: "100%", marginTop: 4 }}
              />
            </label>
            <label>
              Exclude vectors (comma-separated)
              <input
                name="exclude_vectors"
                type="text"
                placeholder="e.g. whatsapp,baseband"
                style={{ display: "block", width: "100%", marginTop: 4 }}
              />
            </label>
            <label>
              Preferred chain IDs (comma-separated)
              <input
                name="preferred_chains"
                type="text"
                placeholder="optional"
                style={{ display: "block", width: "100%", marginTop: 4 }}
              />
            </label>
            <button type="submit" className="btn">
              Save policy (audited)
            </button>
          </div>
        </form>
      </div>

      <div className="panel">
        <h2>Recent Feedback Events</h2>
        <table style={{ width: "100%", borderCollapse: "collapse" }}>
          <thead>
            <tr style={{ textAlign: "left", borderBottom: "1px solid #232a38" }}>
              <th style={{ padding: "8px 4px" }}>Time</th>
              <th style={{ padding: "8px 4px" }}>Type</th>
              <th style={{ padding: "8px 4px" }}>Endpoint</th>
              <th style={{ padding: "8px 4px" }}>Consumed</th>
            </tr>
          </thead>
          <tbody>
            {snap.recentEvents.map((e) => (
              <tr key={e.id} style={{ borderBottom: "1px solid #1a1f2a" }}>
                <td style={{ padding: "8px 4px" }}>
                  {new Date(e.timestamp).toLocaleTimeString()}
                </td>
                <td style={{ padding: "8px 4px" }}>
                  <code>{e.type}</code>
                </td>
                <td style={{ padding: "8px 4px" }}>
                  <code>{e.endpointId}</code>
                </td>
                <td style={{ padding: "8px 4px" }}>
                  {e.consumed ? (
                    <span style={{ color: "#3dd68c" }}>yes</span>
                  ) : (
                    <span style={{ color: "#f31260" }}>no</span>
                  )}
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>

      <div className="panel muted">
        <p style={{ margin: 0 }}>
          Phase 2: planner now consumes the feedback sink (ConsumeFeedback), updates
          chain_reliability, and accepts audited writes for vector_health and
          chain_selection_policy. Dashboard remains a pure data-plane consumer for reads;
          control writes go only through the planner and the immutable audit log.
        </p>
      </div>
    </div>
  );
}
