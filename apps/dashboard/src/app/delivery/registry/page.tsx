import { getServerSession } from "next-auth";
import { authOptions } from "@/lib/auth";
import { apiForSession } from "@/lib/server-api";
import { ExploitRegistryEditor } from "@/components/ExploitRegistryEditor";

export default async function DeliveryRegistryPage() {
  const session = await getServerSession(authOptions);
  if (!session) return <div className="panel"><h2>Sign in required</h2></div>;

  const api = apiForSession(session);
  let entries: unknown[] = [];
  try {
    entries = await api.get<unknown[]>("/v1/delivery/registry");
  } catch {
    entries = [];
  }

  return (
    <div>
      <h1>Exploit registry</h1>
      <p className="muted">
        Register a compiled exploit <code>.so</code> against a target fingerprint.
        The orchestrator loads it by fingerprint; no code change is needed to
        activate it.
      </p>
      <ExploitRegistryEditor initialEntries={entries} />
    </div>
  );
}
