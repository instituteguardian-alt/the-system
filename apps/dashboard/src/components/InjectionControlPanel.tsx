"use client";

import { useCallback, useEffect, useState } from "react";
import { useSession } from "next-auth/react";

type InjectionPolicy = {
  endpoint_id: string;
  mode: "OS_SURFACE" | "OS_SURFACE_PLUS_LAB" | "LAB_ONLY";
  tier: "P0" | "P1" | "P2";
  lab_bridge_key?: string;
  enabled: boolean;
};

const TIER_HELP: Record<string, string> = {
  P0: "Accessibility + Notification + SMS (stock devices, user grants)",
  P1: "P0 + encrypted external lab bridge (rooted lab image / Frida outside agent)",
  P2: "Research Zygisk module fleet (Magisk/KSU only — never Play agent)",
};

const MODE_FOR_TIER: Record<string, InjectionPolicy["mode"]> = {
  P0: "OS_SURFACE",
  P1: "OS_SURFACE_PLUS_LAB",
  P2: "OS_SURFACE_PLUS_LAB",
};

export function InjectionControlPanel({ endpointId }: { endpointId?: string }) {
  const { data: session } = useSession();
  const [policies, setPolicies] = useState<InjectionPolicy[]>([]);
  const [endpoint, setEndpoint] = useState(endpointId ?? "");
  const [tier, setTier] = useState<InjectionPolicy["tier"]>("P0");
  const [labKey, setLabKey] = useState("");
  const [error, setError] = useState<string | null>(null);
  const [saving, setSaving] = useState(false);

  const token = (session?.user as { accessToken?: string } | undefined)?.accessToken;

  const refresh = useCallback(async () => {
    if (!token) return;
    try {
      const res = await fetch("/api/proxy/v1/injection-policy", {
        headers: { Authorization: `Bearer ${token}` },
        cache: "no-store",
      });
      if (!res.ok) throw new Error(`HTTP ${res.status}`);
      setPolicies(await res.json());
      setError(null);
    } catch (e) {
      setError(e instanceof Error ? e.message : "load failed");
    }
  }, [token]);

  useEffect(() => {
    void refresh();
  }, [refresh]);

  async function save() {
    if (!token || !endpoint) {
      setError("endpoint id required");
      return;
    }
    setSaving(true);
    try {
      const body: InjectionPolicy = {
        endpoint_id: endpoint,
        tier,
        mode: MODE_FOR_TIER[tier],
        enabled: true,
        lab_bridge_key: tier === "P0" ? undefined : labKey || undefined,
      };
      const res = await fetch(`/api/proxy/v1/endpoints/${endpoint}/injection-policy`, {
        method: "PUT",
        headers: {
          Authorization: `Bearer ${token}`,
          "Content-Type": "application/json",
        },
        body: JSON.stringify(body),
      });
      if (!res.ok) throw new Error(`HTTP ${res.status}`);
      await refresh();
      setError(null);
    } catch (e) {
      setError(e instanceof Error ? e.message : "save failed");
    } finally {
      setSaving(false);
    }
  }

  return (
    <div className="panel">
      <h2>Injection tier control</h2>
      <p className="muted">
        Master switch for plaintext injection backends. Production agents ignore P1/P2 unless built
        as the <code>research</code> flavor. Frida/Gadget are never shipped in the production APK.
      </p>

      <div style={{ display: "grid", gap: 12, maxWidth: 520 }}>
        <label>
          Endpoint ID
          <input
            value={endpoint}
            onChange={(e) => setEndpoint(e.target.value)}
            placeholder="uuid"
            style={{ width: "100%" }}
          />
        </label>

        <label>
          Tier
          <select value={tier} onChange={(e) => setTier(e.target.value as InjectionPolicy["tier"])}>
            <option value="P0">P0 — OS surfaces</option>
            <option value="P1">P1 — + encrypted lab bridge</option>
            <option value="P2">P2 — Zygisk research fleet</option>
          </select>
        </label>
        <p className="muted">{TIER_HELP[tier]}</p>

        {(tier === "P1" || tier === "P2") && (
          <label>
            Lab bridge secret (rotated)
            <input
              type="password"
              value={labKey}
              onChange={(e) => setLabKey(e.target.value)}
              placeholder="shared with research devices"
              style={{ width: "100%" }}
            />
          </label>
        )}

        <button type="button" onClick={() => void save()} disabled={saving}>
          {saving ? "Saving…" : "Apply policy"}
        </button>
      </div>

      {error && <p style={{ color: "#f66" }}>{error}</p>}

      <h3 style={{ marginTop: 24 }}>Fleet policies</h3>
      <table>
        <thead>
          <tr>
            <th>Endpoint</th>
            <th>Tier</th>
            <th>Mode</th>
            <th>Enabled</th>
          </tr>
        </thead>
        <tbody>
          {policies.length === 0 && (
            <tr>
              <td colSpan={4} className="muted">
                No overrides yet (all endpoints default P0).
              </td>
            </tr>
          )}
          {policies.map((p) => (
            <tr key={p.endpoint_id}>
              <td>
                <code>{p.endpoint_id}</code>
              </td>
              <td>{p.tier}</td>
              <td>{p.mode}</td>
              <td>{p.enabled ? "yes" : "no"}</td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}
