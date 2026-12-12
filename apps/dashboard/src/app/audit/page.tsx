import { getServerSession } from "next-auth";
import { authOptions } from "@/lib/auth";
import { apiForSession } from "@/lib/server-api";

type AuditVerify = { verified: boolean; records: number; broken: number[] };

export default async function AuditPage() {
  const session = await getServerSession(authOptions);
  if (!session) return <div className="panel"><h2>Sign in required</h2></div>;

  const api = apiForSession(session);
  let result: AuditVerify | null = null;
  let error: string | null = null;
  try {
    result = await api.get<AuditVerify>("/v1/audit/verify");
  } catch (e) {
    error = (e as { message?: string }).message ?? "verify failed";
  }

  return (
    <div>
      <h1>Audit</h1>
      {error && <div className="panel error">{error}</div>}
      {result && (
        <div className="panel">
          <p>
            <strong>Verified:</strong>{" "}
            <span className={`badge ${result.verified ? "badge-ok" : "badge-danger"}`}>
              {result.verified ? "ok" : "broken"}
            </span>
          </p>
          <p><strong>Records:</strong> {result.records}</p>
          {result.broken.length > 0 && (
            <p className="error">Broken seqs: {result.broken.join(", ")}</p>
          )}
        </div>
      )}
    </div>
  );
}
