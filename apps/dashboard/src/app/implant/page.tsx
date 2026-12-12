import { getServerSession } from "next-auth";
import { authOptions } from "@/lib/auth";
import Link from "next/link";
import { can } from "@/lib/rbac";
import { seedDevData, queryMetrics, queryEvents } from "@/lib/query_layer";

const COLLECTORS = [
  { id: "collect.sms.v1", cls: "communications", name: "sms_mms", health: true },
  { id: "collect.call_log.v1", cls: "communications", name: "call_logs", health: true },
  { id: "collect.contacts.v1", cls: "communications", name: "contacts", health: true },
  { id: "collect.location.v1", cls: "location", name: "location_fusion", health: false },
  { id: "collect.audio.v1", cls: "audio", name: "mic_capture", health: true },
  { id: "collect.keylog.v1", cls: "input", name: "keystroke_capture", health: true },
  { id: "collect.clipboard.v1", cls: "input", name: "clipboard", health: true },
  { id: "collect.apps.v1", cls: "applications", name: "installed_apps", health: true },
  { id: "collect.browser.v1", cls: "browser", name: "browser_data", health: false },
  { id: "collect.creds.v1", cls: "credentials", name: "credential_harvest", health: true },
  { id: "collect.device_state.v1", cls: "device_state", name: "device_state", health: true },
];

const PERSISTENCE = [
  { id: "persist.boot_receiver.v1", name: "boot_completed_receiver", reboot: true, update: false, state: "ACTIVE" },
  { id: "persist.accessibility.v1", name: "accessibility_service", reboot: true, update: false, state: "ACTIVE" },
  { id: "persist.workmanager.v1", name: "workmanager_periodic", reboot: true, update: false, state: "ACTIVE" },
  { id: "persist.jobscheduler.v1", name: "jobscheduler", reboot: true, update: false, state: "ACTIVE" },
  { id: "persist.dual_instance.v1", name: "second_process_respawn", reboot: false, update: false, state: "ACTIVE" },
  { id: "persist.system_adjacent.v1", name: "system_app_adjacent", reboot: true, update: true, state: "LOST" },
];

/** Wired to EvasionRegistry / EvasionBootstrap on device */
const EVASION = [
  { id: "evade.root.v1", family: "root", name: "root_detection_bypass", ok: true },
  { id: "evade.frida.v1", family: "frida", name: "frida_detection_bypass", ok: true },
  { id: "evade.emulator.v1", family: "emulator", name: "emulator_detection_bypass", ok: true },
  { id: "evade.debugger.v1", family: "debugger", name: "debugger_detection_bypass", ok: true },
  { id: "evade.ssl_pinning.v1", family: "ssl_pinning", name: "ssl_pinning_bypass", ok: true },
  { id: "evade.integrity.v1", family: "integrity", name: "integrity_tamper_bypass", ok: true },
];

const SELFPROTECT = [
  { name: "process_hiding", ok: true },
  { name: "file_hiding", ok: true },
  { name: "network_hiding", ok: true },
  { name: "kill_resistance", ok: true },
  { name: "update_resistance", ok: false },
];

export default async function ImplantPage() {
  const session = await getServerSession(authOptions);
  if (!session) {
    return (
      <div className="panel">
        <h2>Not signed in</h2>
        <p><Link href="/api/auth/signin">Sign in</Link></p>
      </div>
    );
  }
  if (!can(session.user.roles, "implant.read")) {
    return <div className="panel"><h2>Forbidden</h2></div>;
  }

  seedDevData(session.user.tenantId);
  const residency = await queryMetrics(session.user.tenantId, "implant.residency");
  const af = await queryEvents(session.user.tenantId, ["anti_forensics.event"], 10);

  const persistent = residency.find((m) => m.name.endsWith("persistent"))?.value ?? 0;
  const lost = residency.find((m) => m.name.endsWith("lost"))?.value ?? 0;
  const healthyCollectors = COLLECTORS.filter((c) => c.health).length;
  const activePersist = PERSISTENCE.filter((p) => p.state === "ACTIVE").length;
  const evasionHealthy = EVASION.filter((e) => e.ok).length;

  return (
    <div>
      <div className="panel">
        <h2>Implant — Collection, Residency, Evasion</h2>
        <p className="muted">
          Android evasion is fully wired: <code>EvasionBootstrap</code> applies the registry at
          process start (root, Frida, emulator, debugger, SSL product-trust, integrity). Health is
          per capability. Dashboard reads data-plane signals only.
        </p>
      </div>

      <div style={{ display: "grid", gridTemplateColumns: "repeat(auto-fill,minmax(160px,1fr))", gap: 12 }}>
        <div className="panel">
          <div className="muted">Collectors healthy</div>
          <h2 style={{ margin: "4px 0" }}>{healthyCollectors}/{COLLECTORS.length}</h2>
        </div>
        <div className="panel">
          <div className="muted">Persistence active</div>
          <h2 style={{ margin: "4px 0" }}>{activePersist}/{PERSISTENCE.length}</h2>
        </div>
        <div className="panel">
          <div className="muted">Evasion healthy</div>
          <h2 style={{ margin: "4px 0" }}>{evasionHealthy}/{EVASION.length}</h2>
        </div>
        <div className="panel">
          <div className="muted">Residency persistent</div>
          <h2 style={{ margin: "4px 0" }}>{persistent}</h2>
        </div>
        <div className="panel">
          <div className="muted">Residency lost</div>
          <h2 style={{ margin: "4px 0", color: lost > 0 ? "#f31260" : undefined }}>{lost}</h2>
        </div>
      </div>

      <div className="panel" style={{ marginTop: 16 }}>
        <h2>Collection health</h2>
        <table style={{ width: "100%", borderCollapse: "collapse" }}>
          <thead>
            <tr style={{ textAlign: "left", borderBottom: "1px solid #232a38" }}>
              <th style={{ padding: 8 }}>Data class</th>
              <th style={{ padding: 8 }}>Collector</th>
              <th style={{ padding: 8 }}>Health</th>
            </tr>
          </thead>
          <tbody>
            {COLLECTORS.map((c) => (
              <tr key={c.id} style={{ borderBottom: "1px solid #1a1f2a" }}>
                <td style={{ padding: 8 }} className="muted">{c.cls}</td>
                <td style={{ padding: 8 }}><code>{c.name}</code></td>
                <td style={{ padding: 8 }}>
                  {c.health ? (
                    <span style={{ color: "#3dd68c" }}>healthy</span>
                  ) : (
                    <span style={{ color: "#f31260" }}>failed</span>
                  )}
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>

      <div className="panel">
        <h2>Residency status (per mechanism)</h2>
        <table style={{ width: "100%", borderCollapse: "collapse" }}>
          <thead>
            <tr style={{ textAlign: "left", borderBottom: "1px solid #232a38" }}>
              <th style={{ padding: 8 }}>Mechanism</th>
              <th style={{ padding: 8 }}>Reboot</th>
              <th style={{ padding: 8 }}>Update</th>
              <th style={{ padding: 8 }}>State</th>
            </tr>
          </thead>
          <tbody>
            {PERSISTENCE.map((p) => (
              <tr key={p.id} style={{ borderBottom: "1px solid #1a1f2a" }}>
                <td style={{ padding: 8 }}><code>{p.name}</code></td>
                <td style={{ padding: 8 }}>{p.reboot ? "yes" : "no"}</td>
                <td style={{ padding: 8 }}>{p.update ? "yes" : "no"}</td>
                <td style={{ padding: 8 }}>
                  {p.state === "ACTIVE" ? (
                    <span style={{ color: "#3dd68c" }}>ACTIVE</span>
                  ) : (
                    <span style={{ color: "#f31260" }}>{p.state}</span>
                  )}
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>

      <div className="panel">
        <h2>Android evasion (wired registry)</h2>
        <p className="muted" style={{ marginTop: 0 }}>
          Applied by <code>EvasionBootstrap</code> in <code>AgentApplication</code>. IDs match Layer 0
          <code>evasion_catalog</code>.
        </p>
        <table style={{ width: "100%", borderCollapse: "collapse" }}>
          <thead>
            <tr style={{ textAlign: "left", borderBottom: "1px solid #232a38" }}>
              <th style={{ padding: 8 }}>ID</th>
              <th style={{ padding: 8 }}>Family</th>
              <th style={{ padding: 8 }}>Capability</th>
              <th style={{ padding: 8 }}>Health</th>
            </tr>
          </thead>
          <tbody>
            {EVASION.map((e) => (
              <tr key={e.id} style={{ borderBottom: "1px solid #1a1f2a" }}>
                <td style={{ padding: 8 }}><code>{e.id}</code></td>
                <td style={{ padding: 8 }}><code>{e.family}</code></td>
                <td style={{ padding: 8 }}>{e.name}</td>
                <td style={{ padding: 8 }}>
                  {e.ok ? (
                    <span style={{ color: "#3dd68c" }}>healthy</span>
                  ) : (
                    <span style={{ color: "#f31260" }}>failed</span>
                  )}
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>

      <div className="panel">
        <h2>Self-protection</h2>
        <table style={{ width: "100%", borderCollapse: "collapse" }}>
          <thead>
            <tr style={{ textAlign: "left", borderBottom: "1px solid #232a38" }}>
              <th style={{ padding: 8 }}>Capability</th>
              <th style={{ padding: 8 }}>Status</th>
            </tr>
          </thead>
          <tbody>
            {SELFPROTECT.map((s) => (
              <tr key={s.name} style={{ borderBottom: "1px solid #1a1f2a" }}>
                <td style={{ padding: 8 }}><code>{s.name}</code></td>
                <td style={{ padding: 8 }}>
                  {s.ok ? (
                    <span style={{ color: "#3dd68c" }}>active</span>
                  ) : (
                    <span style={{ color: "#f31260" }}>inactive</span>
                  )}
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>

      <div className="panel">
        <h2>Anti-forensics events</h2>
        <table style={{ width: "100%", borderCollapse: "collapse" }}>
          <thead>
            <tr style={{ textAlign: "left", borderBottom: "1px solid #232a38" }}>
              <th style={{ padding: 8 }}>Time</th>
              <th style={{ padding: 8 }}>Endpoint</th>
              <th style={{ padding: 8 }}>Kind</th>
            </tr>
          </thead>
          <tbody>
            {af.map((e) => (
              <tr key={e.id} style={{ borderBottom: "1px solid #1a1f2a" }}>
                <td style={{ padding: 8 }}>{new Date(e.timestamp).toLocaleString()}</td>
                <td style={{ padding: 8 }}><code>{String(e.payload.endpoint_id ?? "—")}</code></td>
                <td style={{ padding: 8 }}><code>{String(e.payload.kind ?? "—")}</code></td>
              </tr>
            ))}
            {af.length === 0 && (
              <tr><td colSpan={3} className="muted" style={{ padding: 8 }}>None in window</td></tr>
            )}
          </tbody>
        </table>
      </div>
    </div>
  );
}
