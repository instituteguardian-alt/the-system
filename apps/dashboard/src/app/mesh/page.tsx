import { getServerSession } from "next-auth";
import { authOptions } from "@/lib/auth";
import { apiForSession } from "@/lib/server-api";
import { MeshGraph } from "@/components/MeshGraph";

type Pivot = {
  pivot_id: string;
  source_endpoint_id: string;
  target_endpoint_id: string;
  transport: string;
  observed_at: string;
};

export default async function MeshPage() {
  const session = await getServerSession(authOptions);
  if (!session) return <div className="panel"><h2>Sign in required</h2></div>;

  const api = apiForSession(session);
  let pivots: Pivot[] = [];
  let loadError: string | null = null;
  try {
    const res = await api.get<any>("/v1/mesh/pivots");
    // API may return array or {pivots:[]}
    const list = Array.isArray(res) ? res : (res.pivots ?? []);
    pivots = list.map((p: any) => ({
      pivot_id: p.id ?? p.pivot_id,
      source_endpoint_id: p.endpoint_id ?? p.source_endpoint_id,
      target_endpoint_id: p.peer_endpoint_id ?? p.target_endpoint_id,
      transport: p.transport ?? "unknown",
      observed_at: p.discovered_at ?? p.observed_at,
    }));
  } catch (e) {
    loadError = (e as { message?: string }).message ?? "failed to load mesh";
    pivots = [];
  }

  return (
    <div>
      <h1>Mesh</h1>
      {loadError && <div className="panel"><p className="muted">API error: {loadError}</p></div>}
      <div className="panel">
        <MeshGraph pivots={pivots} />
      </div>
      <div className="panel">
        <table>
          <thead>
            <tr><th>Source</th><th>Target</th><th>Transport</th><th>Observed</th></tr>
          </thead>
          <tbody>
            {pivots.map((p) => (
              <tr key={p.pivot_id}>
                <td><code>{p.source_endpoint_id.slice(0, 8)}</code></td>
                <td><code>{p.target_endpoint_id.slice(0, 8)}</code></td>
                <td>{p.transport}</td>
                <td className="muted">{p.observed_at}</td>
              </tr>
            ))}
            {pivots.length === 0 && (
              <tr><td colSpan={4} className="muted">No pivots recorded.</td></tr>
            )}
          </tbody>
        </table>
      </div>
    </div>
  );
}
