import Link from "next/link";
import { getServerSession } from "next-auth";
import { authOptions } from "@/lib/auth";
import { can } from "@/lib/rbac";
import { seedDevData, queryMetrics } from "@/lib/query_layer";

/**
 * Phase 5 — overview feeds chain_coverage and patch_gap_heatmap from Layer 0
 * data-plane metrics (broker emit_data_plane_snapshot shape).
 */

// Snapshot shaped like layer0 broker output (in production read from metrics_store)
function layer0Coverage() {
  return {
    activeChains: 3,
    totalWeight: 2.25,
    stageCoverage: { renderer: 3, escape: 2, kernel: 1, persistence: 1 },
    chains: [
      {
        name: "renderer-escape-kernel-v1",
        reliability: 0.72,
        notes: "low detection on webview path; avoid chrome 120+",
      },
      {
        name: "renderer-escape-persist-v2",
        reliability: 0.66,
        notes: "persistence via native bridge; soft-reboot resilient",
      },
      {
        name: "renderer-only-fallback",
        reliability: 0.45,
        notes: "no kernel; limited residency",
      },
    ],
  };
}

function layer0PatchGap() {
  return {
    bands: { "<7d": 4, "7-30d": 3, "30-90d": 3, ">90d": 2 },
    total: 12,
  };
}

export default async function HomePage() {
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

  const roles = session.user.roles;
  if (!can(roles, "overview.read")) {
    return (
      <div className="panel">
        <h2>Forbidden</h2>
        <p className="muted">Your role cannot view the overview.</p>
      </div>
    );
  }

  seedDevData(session.user.tenantId);
  const funnel = await queryMetrics(session.user.tenantId, "delivery.funnel");
  const byName = Object.fromEntries(funnel.map((m) => [m.name.split(".").pop()!, m.value]));

  const coverage = layer0Coverage();
  const gap = layer0PatchGap();
  const maxBand = Math.max(...Object.values(gap.bands), 1);

  const cards = [
    {
      href: "/planner",
      label: "Planner / Feedback Loop",
      desc: "Closed control loop — arrived vs consumed",
    },
    { href: "/endpoints", label: "Endpoints", desc: "Fleet map & per-endpoint state" },
    { href: "/delivery", label: "Delivery", desc: "Vector status & delivery funnel" },
    { href: "/exploitation", label: "Exploitation", desc: "Chain registry, probes, failures" },
    { href: "/implant", label: "Implant", desc: "Residency, collection, anti-forensics" },
    { href: "/c2", label: "C2", desc: "Tasking queue, exfil, channel health" },
    { href: "/operations", label: "Operations", desc: "Alerting, runbooks, compliance export" },
    { href: "/policies", label: "Policies", desc: "Signed policy versions" },
    { href: "/audit", label: "Audit", desc: "Immutable chain verification" },
  ];

  return (
    <div>
      <div className="panel">
        <h2>Overview</h2>
        <p className="muted">
          tenant <code>{session.user.tenantId}</code> · roles{" "}
          <code>{session.user.roles.join(",")}</code>
        </p>
      </div>

      <div
        style={{
          display: "grid",
          gridTemplateColumns: "repeat(auto-fill, minmax(160px, 1fr))",
          gap: 12,
          marginBottom: 16,
        }}
      >
        {[
          ["Attempts", byName.attempt ?? 0],
          ["Profiled", byName.profiled ?? 0],
          ["Matched", byName.chain_matched ?? 0],
          ["Executed", byName.executed ?? 0],
          ["Implanted", byName.implanted ?? 0],
        ].map(([label, val]) => (
          <div className="panel" key={label as string}>
            <div className="muted">{label}</div>
            <h2 style={{ margin: "4px 0" }}>{val as number}</h2>
          </div>
        ))}
      </div>

      <div className="panel" style={{ marginBottom: 16 }}>
        <h2>Chain coverage</h2>
        <p className="muted">
          Source: Layer 0 chain_registry (single source of truth). Active chains:{" "}
          <strong>{coverage.activeChains}</strong> · coverage weight:{" "}
          <strong>{coverage.totalWeight}</strong>
        </p>
        <table style={{ width: "100%", borderCollapse: "collapse", marginTop: 8 }}>
          <thead>
            <tr style={{ textAlign: "left", borderBottom: "1px solid #232a38" }}>
              <th style={{ padding: 8 }}>Chain</th>
              <th style={{ padding: 8 }}>Reliability</th>
              <th style={{ padding: 8 }}>Notes</th>
            </tr>
          </thead>
          <tbody>
            {coverage.chains.map((c) => (
              <tr key={c.name} style={{ borderBottom: "1px solid #1a1f2a" }}>
                <td style={{ padding: 8 }}>
                  <code>{c.name}</code>
                </td>
                <td style={{ padding: 8 }}>{(c.reliability * 100).toFixed(0)}%</td>
                <td style={{ padding: 8 }} className="muted">
                  {c.notes}
                </td>
              </tr>
            ))}
          </tbody>
        </table>
        <p className="muted" style={{ marginTop: 8 }}>
          Stage coverage:{" "}
          {Object.entries(coverage.stageCoverage)
            .map(([s, n]) => `${s}=${n}`)
            .join(" · ")}
        </p>
      </div>

      <div className="panel" style={{ marginBottom: 16 }}>
        <h2>Patch-gap heatmap</h2>
        <p className="muted">
          Source: Layer 0 patch-diff-tracker · {gap.total} sampled builds
        </p>
        <div style={{ display: "flex", gap: 8, flexWrap: "wrap", marginTop: 8 }}>
          {Object.entries(gap.bands).map(([band, count], i) => {
            const intensity = 0.25 + (0.75 * count) / maxBand;
            const colors = ["#1a3a2a", "#3a3a1a", "#3a2a1a", "#3a1a1a"];
            return (
              <div
                key={band}
                style={{
                  padding: "10px 16px",
                  borderRadius: 6,
                  background: colors[i] ?? "#232a38",
                  opacity: intensity,
                  color: "#e8e8e8",
                  fontSize: 13,
                  minWidth: 72,
                  textAlign: "center",
                }}
              >
                <div>{band}</div>
                <strong>{count}</strong>
              </div>
            );
          })}
        </div>
      </div>

      <div
        style={{
          display: "grid",
          gridTemplateColumns: "repeat(auto-fill,minmax(220px,1fr))",
          gap: 12,
        }}
      >
        {cards.map((c) => (
          <Link
            key={c.href}
            href={c.href}
            className="panel"
            style={{ display: "block" }}
          >
            <h2 style={{ fontSize: 16, margin: "0 0 6px" }}>{c.label}</h2>
            <p className="muted" style={{ margin: 0 }}>
              {c.desc}
            </p>
          </Link>
        ))}
      </div>
    </div>
  );
}
