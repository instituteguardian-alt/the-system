import Link from "next/link";
import { getServerSession } from "next-auth";
import { authOptions } from "@/lib/auth";
import { apiForSession } from "@/lib/server-api";
import { DeadmanPolicyEditor } from "@/components/DeadmanPolicyEditor";

type Intent = {
  intent_id: string;
  endpoint_id: string;
  actor_id: string;
  state: string;
  created_at: string;
};

type Aggregate = { taxonomy: string; count: number };
type DeadmanPolicy = { ttl_secs: number; wipe_on_expiry: boolean };

export default async function DeliveryPage() {
  const session = await getServerSession(authOptions);
  if (!session) return <div className="panel"><h2>Sign in required</h2></div>;

  const api = apiForSession(session);
  let intents: Intent[] = [];
  let aggregates: Aggregate[] = [];
  let deadman: DeadmanPolicy = { ttl_secs: 60 * 24 * 60 * 60, wipe_on_expiry: true };
  let error: string | null = null;

  try {
    const res = await api.get<{ intents: Intent[] }>("/v1/delivery/intents?state=planned");
    intents = res.intents;
  } catch (e) {
    error = (e as { message?: string }).message ?? "failed to load intents";
  }
  try {
    const res = await api.get<{ aggregates: Aggregate[] }>("/v1/delivery/c2/aggregate");
    aggregates = res.aggregates;
  } catch {
    aggregates = [];
  }
  try {
    deadman = await api.get<DeadmanPolicy>("/v1/deadman");
  } catch {
    // keep default
  }

  return (
    <div>
      <h1>Delivery</h1>
      {error && <div className="panel error">{error}</div>}

      <div className="panel">
        <p>
          <Link href="/delivery/registry">Exploit registry →</Link>
        </p>
      </div>

      <DeadmanPolicyEditor initialTTLSecs={deadman.ttl_secs} initialWipeOnExpiry={deadman.wipe_on_expiry} />

      <div className="panel">
        <h2>C2 feedback (last 24h)</h2>
        {aggregates.length === 0 ? (
          <p className="muted">No feedback in the window.</p>
        ) : (
          <table>
            <thead><tr><th>Taxonomy</th><th>Count</th></tr></thead>
            <tbody>
              {aggregates.map((a) => (
                <tr key={a.taxonomy}><td><code>{a.taxonomy}</code></td><td>{a.count}</td></tr>
              ))}
            </tbody>
          </table>
        )}
      </div>

      <div className="panel">
        <h2>Planned intents</h2>
        {intents.length === 0 ? (
          <p className="muted">None.</p>
        ) : (
          <table>
            <thead><tr><th>Intent</th><th>Endpoint</th><th>State</th><th>Created</th></tr></thead>
            <tbody>
              {intents.map((i) => (
                <tr key={i.intent_id}>
                  <td><code>{i.intent_id.slice(0, 8)}</code></td>
                  <td><code>{i.endpoint_id.slice(0, 8)}</code></td>
                  <td><span className="badge">{i.state}</span></td>
                  <td className="muted">{i.created_at}</td>
                </tr>
              ))}
            </tbody>
          </table>
        )}
      </div>
    </div>
  );
}
