import { getServerSession } from "next-auth";
import { authOptions } from "@/lib/auth";
import { apiForSession } from "@/lib/server-api";
import { ActionPanel } from "@/components/ActionPanel";

type ActionRow = {
  action_id: string;
  endpoint_id: string;
  actor_id: string;
  policy_id: string;
  kind: string;
  state: string;
  recorded_at: string;
};

export default async function ActionsPage() {
  const session = await getServerSession(authOptions);
  if (!session) return <div className="panel"><h2>Sign in required</h2></div>;

  const api = apiForSession(session);
  let rows: ActionRow[] = [];
  let loadError: string | null = null;
  try {
    const res = await api.get<any>("/v1/actions");
    rows = Array.isArray(res) ? res : (res.actions ?? []);
  } catch (e) {
    loadError = (e as { message?: string }).message ?? "failed to load actions";
    rows = [];
  }

  return (
    <div>
      <h1>Actions</h1>
      {loadError && <div className="panel"><p className="muted">API error: {loadError}</p></div>}
      <ActionPanel />
      <div className="panel">
        <table>
          <thead>
            <tr>
              <th>ID</th><th>Endpoint</th><th>Kind</th><th>State</th><th>Recorded</th>
            </tr>
          </thead>
          <tbody>
            {rows.map((a) => (
              <tr key={a.action_id}>
                <td><code>{a.action_id.slice(0, 8)}</code></td>
                <td><code>{a.endpoint_id.slice(0, 8)}</code></td>
                <td>{a.kind}</td>
                <td><span className={`badge ${a.state === "applied" ? "badge-ok" : ""}`}>{a.state}</span></td>
                <td className="muted">{a.recorded_at}</td>
              </tr>
            ))}
            {rows.length === 0 && (
              <tr><td colSpan={5} className="muted">No actions yet.</td></tr>
            )}
          </tbody>
        </table>
      </div>
    </div>
  );
}
