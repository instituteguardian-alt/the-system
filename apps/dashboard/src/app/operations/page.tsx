import { getServerSession } from "next-auth";
import { authOptions } from "@/lib/auth";
import Link from "next/link";
import { can } from "@/lib/rbac";

const RUNTIME = [
  { name: "evasion", healthy: true, critical: true },
  { name: "persistence", healthy: true, critical: true },
  { name: "beacon", healthy: true, critical: true },
  { name: "watchdog", healthy: true, critical: false },
  { name: "collection", healthy: true, critical: false },
  { name: "exfil", healthy: true, critical: false },
  { name: "selfprotect", healthy: true, critical: false },
];

export default async function OperationsPage() {
  const session = await getServerSession(authOptions);
  if (!session) {
    return (
      <div className="panel">
        <h2>Not signed in</h2>
        <p><Link href="/api/auth/signin">Sign in</Link></p>
      </div>
    );
  }
  if (!can(session.user.roles, "operations.read")) {
    return <div className="panel"><h2>Forbidden</h2></div>;
  }

  const canExport = can(session.user.roles, "compliance.export");
  const canAlert = can(session.user.roles, "alerting.manage");
  const critDown = RUNTIME.some((r) => r.critical && !r.healthy);
  const anyDown = RUNTIME.some((r) => !r.healthy);
  const overall = critDown ? "degraded" : anyDown ? "partial" : "healthy";

  return (
    <div>
      <div className="panel">
        <h2>Operations</h2>
        <p className="muted">
          Hardened runtime health (per-component). Overall is not a single boolean —
          critical failures degrade; non-critical leave the system partial but operable.
        </p>
      </div>

      <div className="panel">
        <h2>
          Runtime overall:{" "}
          <span
            style={{
              color:
                overall === "healthy"
                  ? "#3dd68c"
                  : overall === "partial"
                    ? "#f5a524"
                    : "#f31260",
            }}
          >
            {overall}
          </span>
        </h2>
        <table style={{ width: "100%", borderCollapse: "collapse" }}>
          <thead>
            <tr style={{ textAlign: "left", borderBottom: "1px solid #232a38" }}>
              <th style={{ padding: 8 }}>Component</th>
              <th style={{ padding: 8 }}>Critical</th>
              <th style={{ padding: 8 }}>Health</th>
            </tr>
          </thead>
          <tbody>
            {RUNTIME.map((r) => (
              <tr key={r.name} style={{ borderBottom: "1px solid #1a1f2a" }}>
                <td style={{ padding: 8 }}><code>{r.name}</code></td>
                <td style={{ padding: 8 }}>{r.critical ? "yes" : "no"}</td>
                <td style={{ padding: 8 }}>
                  {r.healthy ? (
                    <span style={{ color: "#3dd68c" }}>healthy</span>
                  ) : (
                    <span style={{ color: "#f31260" }}>down</span>
                  )}
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>

      <div className="panel">
        <h2>Alerting</h2>
        {canAlert ? (
          <p>You can manage alert rules. Changes use the audited control path.</p>
        ) : (
          <p className="muted">View-only. Alert management requires admin.</p>
        )}
        <ul>
          <li>Feedback loop stalled — severity high</li>
          <li>Beacon circuit open — severity high</li>
          <li>Vector success rate &lt; 20% for 15m — severity medium</li>
          <li>Implant residency loss spike — severity high</li>
          <li>Critical runtime component down — severity high</li>
        </ul>
      </div>

      <div className="panel">
        <h2>Runbooks</h2>
        <ul>
          <li><Link href="/planner">Close stalled feedback loop</Link></li>
          <li>Restart beacon path after circuit open (watchdog auto-recovers)</li>
          <li>Rotate C2 channel after detection event</li>
          <li>Export audit chain for compliance window</li>
        </ul>
      </div>

      <div className="panel">
        <h2>Compliance export</h2>
        {canExport ? (
          <form action="/api/proxy/compliance/export" method="post">
            <button type="submit" className="btn">Export audit trail (audited)</button>
          </form>
        ) : (
          <p className="muted">Export requires admin or auditor role.</p>
        )}
      </div>
    </div>
  );
}
