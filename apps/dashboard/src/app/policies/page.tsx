import { getServerSession } from "next-auth";
import { authOptions } from "@/lib/auth";
import { apiForSession } from "@/lib/server-api";
import { PolicyEditor } from "@/components/PolicyEditor";
import { can } from "@/lib/rbac";

type PolicyRow = {
  version: number;
  issued_at?: string;
  body: Record<string, unknown>;
  signature: string;
};

export default async function PoliciesPage() {
  const session = await getServerSession(authOptions);
  if (!session) return <div className="panel"><h2>Sign in required</h2></div>;

  const roles = session.user.roles ?? [];
  if (!can(roles, "policy.read")) {
    return <div className="panel"><h2>Forbidden</h2><p className="muted">policy.read required</p></div>;
  }

  const api = apiForSession(session);
  let latest: PolicyRow | null = null;
  let loadError: string | null = null;
  try {
    // Use latest endpoint instead of hardcoding version 1
    latest = await api.get<PolicyRow>("/v1/policies");
  } catch (e) {
    loadError = (e as Error).message ?? "failed to load policy";
    latest = null;
  }

  return (
    <div>
      <h1>Policies</h1>
      {loadError && (
        <div className="panel" style={{ borderColor: "var(--danger, #c44)" }}>
          <p className="muted">API error: {loadError}</p>
        </div>
      )}
      <div className="panel">
        <h2>Latest {latest ? `(v${latest.version})` : ""}</h2>
        {latest ? (
          <pre style={{ whiteSpace: "pre-wrap", fontSize: 12 }}>
            {JSON.stringify(latest, null, 2)}
          </pre>
        ) : (
          <p className="muted">No policy found.</p>
        )}
      </div>
      {can(roles, "policy.issue") ? <PolicyEditor /> : (
        <p className="muted">You do not have permission to issue policies.</p>
      )}
    </div>
  );
}
