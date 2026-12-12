import { getServerSession } from "next-auth";
import { authOptions } from "@/lib/auth";
import Link from "next/link";
import { can } from "@/lib/rbac";
import { seedDevData, queryEvents } from "@/lib/query_layer";

const TASK_TYPES = [
  "shell", "file_download", "file_upload", "screenshot", "live_audio",
  "screen_record", "process_list", "task_control", "implant_control",
];

const CHANNELS = [
  { id: "exfil.https.v1", name: "https_beacon", health: true, latency: 120 },
  { id: "exfil.dns.v1", name: "dns_tunnel", health: true, latency: 800 },
  { id: "exfil.domain_front.v1", name: "domain_fronting", health: true, latency: 200 },
  { id: "exfil.stego.v1", name: "image_steganography", health: false, latency: 0 },
  { id: "exfil.cloud.v1", name: "cloud_storage", health: true, latency: 350 },
  { id: "exfil.icmp.v1", name: "icmp_echo", health: false, latency: 0 },
  { id: "exfil.smb.v1", name: "smb_share", health: true, latency: 90 },
  { id: "exfil.email.v1", name: "email", health: true, latency: 1500 },
];

export default async function C2Page() {
  const session = await getServerSession(authOptions);
  if (!session) {
    return (
      <div className="panel">
        <h2>Not signed in</h2>
        <p><Link href="/api/auth/signin">Sign in</Link></p>
      </div>
    );
  }
  if (!can(session.user.roles, "c2.read")) {
    return <div className="panel"><h2>Forbidden</h2></div>;
  }

  const canTask = can(session.user.roles, "action.create");
  seedDevData(session.user.tenantId);
  const feedback = await queryEvents(session.user.tenantId, ["c2.feedback", "exfil.chunk"], 15);

  return (
    <div>
      <div className="panel">
        <h2>C2 — Tasking, Exfil & Channel Health</h2>
        <p className="muted">
          Phase 9. Tasking is issued only through the audited control path (never from read views).
          Exfil uses health-driven failover across registered channels. Payloads use versioned framing.
        </p>
      </div>

      <div className="panel">
        <h2>Tasking queue</h2>
        {canTask ? (
          <p className="muted">
            Operator may enqueue tasks (RBAC: action.create). Writes are audited.
          </p>
        ) : (
          <p className="muted">View-only — tasking requires operator/admin.</p>
        )}
        <div style={{ display: "flex", flexWrap: "wrap", gap: 8, marginTop: 8 }}>
          {TASK_TYPES.map((t) => (
            <form key={t} action="/api/proxy/c2/task" method="post">
              <input type="hidden" name="task_type" value={t} />
              <button type="submit" className="btn" disabled={!canTask}>
                {t}
              </button>
            </form>
          ))}
        </div>
      </div>

      <div className="panel">
        <h2>Channel health</h2>
        <table style={{ width: "100%", borderCollapse: "collapse" }}>
          <thead>
            <tr style={{ textAlign: "left", borderBottom: "1px solid #232a38" }}>
              <th style={{ padding: 8 }}>Channel</th>
              <th style={{ padding: 8 }}>Health</th>
              <th style={{ padding: 8 }}>Latency</th>
            </tr>
          </thead>
          <tbody>
            {CHANNELS.map((c) => (
              <tr key={c.id} style={{ borderBottom: "1px solid #1a1f2a" }}>
                <td style={{ padding: 8 }}><code>{c.name}</code></td>
                <td style={{ padding: 8 }}>
                  {c.health ? (
                    <span style={{ color: "#3dd68c" }}>healthy</span>
                  ) : (
                    <span style={{ color: "#f31260" }}>down</span>
                  )}
                </td>
                <td style={{ padding: 8 }}>{c.health ? `${c.latency}ms` : "—"}</td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>

      <div className="panel">
        <h2>Exfil stream / recent events</h2>
        <table style={{ width: "100%", borderCollapse: "collapse" }}>
          <thead>
            <tr style={{ textAlign: "left", borderBottom: "1px solid #232a38" }}>
              <th style={{ padding: 8 }}>Time</th>
              <th style={{ padding: 8 }}>Type</th>
              <th style={{ padding: 8 }}>Payload</th>
            </tr>
          </thead>
          <tbody>
            {feedback.map((e) => (
              <tr key={e.id} style={{ borderBottom: "1px solid #1a1f2a" }}>
                <td style={{ padding: 8 }}>{new Date(e.timestamp).toLocaleString()}</td>
                <td style={{ padding: 8 }}><code>{e.type}</code></td>
                <td style={{ padding: 8 }}><code>{JSON.stringify(e.payload)}</code></td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </div>
  );
}
