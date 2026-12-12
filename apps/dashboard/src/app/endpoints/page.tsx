import { getServerSession } from "next-auth";
import { authOptions } from "@/lib/auth";
import { FleetSummaryCards } from "@/components/FleetSummaryCards";
import { apiForSession } from "@/lib/server-api";

type Endpoint = {
  id: string;
  tenant_id: string;
  status: string;
  epoch: number;
  policy_version: number;
  device_model: string;
  os_version: string;
  updated_at: string;
};

export default async function EndpointsPage() {
  const session = await getServerSession(authOptions);
  if (!session) return <div className="panel"><h2>Sign in required</h2></div>;

  const api = apiForSession(session);
  let endpoints: Endpoint[] = [];
  let error: string | null = null;
  try {
    const res = await api.get<{ endpoints: Endpoint[] }>("/v1/endpoints");
    endpoints = res.endpoints;
  } catch (e) {
    error = (e as { message?: string }).message ?? "failed to load";
  }

  return (
    <div>
      <h1>Endpoints</h1>
      {error && <div className="panel error">{error}</div>}
      <FleetSummaryCards endpoints={endpoints} />
      <div className="panel">
        <table>
          <thead>
            <tr>
              <th>ID</th><th>Model</th><th>Status</th><th>Epoch</th>
              <th>Policy</th><th>Updated</th><th></th>
            </tr>
          </thead>
          <tbody>
            {endpoints.map((e) => (
              <tr key={e.id}>
                <td><code>{e.id.slice(0, 8)}</code></td>
                <td>{e.device_model}</td>
                <td><span className={`badge ${e.status === "active" ? "badge-ok" : ""}`}>{e.status}</span></td>
                <td>{e.epoch}</td>
                <td>{e.policy_version}</td>
                <td className="muted">{e.updated_at}</td>
                <td><a href={`/endpoints/${e.id}`}>open</a></td>
              </tr>
            ))}
            {endpoints.length === 0 && !error && (
              <tr><td colSpan={7} className="muted">No endpoints yet.</td></tr>
            )}
          </tbody>
        </table>
      </div>
    </div>
  );
}
