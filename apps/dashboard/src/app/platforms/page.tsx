import { getServerSession } from "next-auth";
import { authOptions } from "@/lib/auth";
import Link from "next/link";
import { can } from "@/lib/rbac";

/**
 * Phase 10 — Cross-platform capability matrix.
 * Generated from Layer 0 platform profiles (authoritative registry).
 */

const PLATFORMS = ["android", "ios", "windows", "linux"] as const;

const MATRIX: Record<string, Record<string, string>> = {
  "Exploitation": {
    android: "renderer-escape, UAF, race, type-confusion, info-leak",
    ios: "jailbreak-esc, launchd",
    windows: "userland esc, UAC, token manip",
    linux: "kernel LPE, sudo abuse, container escape",
  },
  "Collection": {
    android: "SMS, calls, contacts, location, audio, keylog, clipboard, apps, browser, creds",
    ios: "contacts, SMS, calls, photos, keychain, location, apps, Safari",
    windows: "DPAPI, filesystem, registry, screenshot, keylog, browser",
    linux: "SSH keys, cred files, filesystem, process, network",
  },
  "Persistence": {
    android: "boot, accessibility, WorkManager, JobScheduler, dual-instance, system-adjacent",
    ios: "LaunchDaemon, LaunchAgent, tweak-adjacent, container",
    windows: "scheduled task, service, Run key, WMI, COM, startup",
    linux: "systemd user/system, cron, shell rc, LD_PRELOAD",
  },
  "Evasion": {
    android: "root, Frida, emulator, debugger, SSL pin, integrity",
    ios: "jailbreak bypass, file mask, SSL pin, anti-debug",
    windows: "ETW, AMSI, EDR hooks, LOLBin",
    linux: "proc mask, timestomp, log bypass",
  },
  "Tasking": {
    android: "shell, file up/down, screenshot, live audio, screen record, control",
    ios: "shell, file up/down, screenshot, control",
    windows: "shell, file up/down, screenshot, keylog stream, control",
    linux: "shell, file up/down, control",
  },
  "Exfil": {
    android: "HTTPS, DNS, domain front, stego, cloud, ICMP",
    ios: "HTTPS, DNS, domain front",
    windows: "HTTPS, DNS, SMB, cloud",
    linux: "HTTPS, DNS, ICMP",
  },
  "C2 transport": {
    android: "HTTPS, DNS tunnel",
    ios: "HTTPS",
    windows: "HTTPS, SMB pipe, DNS tunnel",
    linux: "HTTPS, DNS tunnel, ICMP",
  },
};

export default async function PlatformsPage() {
  const session = await getServerSession(authOptions);
  if (!session) {
    return (
      <div className="panel">
        <h2>Not signed in</h2>
        <p><Link href="/api/auth/signin">Sign in</Link></p>
      </div>
    );
  }
  if (!can(session.user.roles, "overview.read")) {
    return <div className="panel"><h2>Forbidden</h2></div>;
  }

  return (
    <div>
      <div className="panel">
        <h2>Capability matrix — end of Phase 10</h2>
        <p className="muted">
          Authoritative surface by target platform. Cells reflect registered capabilities
          from Layer 0 platform profiles. Core control plane is platform-agnostic.
        </p>
      </div>

      <div className="panel" style={{ overflowX: "auto" }}>
        <table style={{ width: "100%", borderCollapse: "collapse", fontSize: 13 }}>
          <thead>
            <tr style={{ textAlign: "left", borderBottom: "1px solid #232a38" }}>
              <th style={{ padding: 8 }}>Capability family</th>
              {PLATFORMS.map((p) => (
                <th key={p} style={{ padding: 8 }}>
                  {p}
                </th>
              ))}
            </tr>
          </thead>
          <tbody>
            {Object.entries(MATRIX).map(([family, cells]) => (
              <tr key={family} style={{ borderBottom: "1px solid #1a1f2a", verticalAlign: "top" }}>
                <td style={{ padding: 8 }}>
                  <strong>{family}</strong>
                </td>
                {PLATFORMS.map((p) => (
                  <td key={p} style={{ padding: 8 }} className="muted">
                    {cells[p]}
                  </td>
                ))}
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </div>
  );
}
