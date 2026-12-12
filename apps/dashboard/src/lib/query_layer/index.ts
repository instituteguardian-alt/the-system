/**
 * query_layer — Phase 3
 *
 * Dashboard reads ONLY from the data plane (metrics_store / event_store contracts).
 * Never call Layers 2–4 services directly from here.
 * Control-plane writes still go through the planner / audited paths only.
 */

export type MetricPoint = {
  name: string;
  timestamp: string;
  tenantId: string;
  labels: Record<string, string>;
  value: number;
};

export type DataPlaneEvent = {
  id: string;
  type: string;
  timestamp: string;
  tenantId: string;
  actor?: string;
  payload: Record<string, unknown>;
};

// In-memory / stub backend for development. Swap for real stores later.
// Emission remains independent of this process (CONSTRAINTS.md).

const metricStore: MetricPoint[] = [];
const eventStore: DataPlaneEvent[] = [];

export function emitMetric(m: MetricPoint): void {
  metricStore.push(m);
}

export function emitEvent(e: DataPlaneEvent): void {
  eventStore.push(e);
}

export async function queryMetrics(
  tenantId: string,
  namePrefix: string,
  since?: Date
): Promise<MetricPoint[]> {
  const t = since?.getTime() ?? 0;
  return metricStore.filter(
    (m) =>
      m.tenantId === tenantId &&
      m.name.startsWith(namePrefix) &&
      new Date(m.timestamp).getTime() >= t
  );
}

export async function queryEvents(
  tenantId: string,
  types: string[],
  limit = 50
): Promise<DataPlaneEvent[]> {
  return eventStore
    .filter((e) => e.tenantId === tenantId && types.includes(e.type))
    .slice(-limit)
    .reverse();
}

/** Seed a few realistic points so views are not empty in dev. */
export function seedDevData(tenantId: string): void {
  if (metricStore.some((m) => m.tenantId === tenantId)) return;
  const now = Date.now();
  const mk = (name: string, value: number, labels: Record<string, string> = {}) => {
    metricStore.push({
      name,
      timestamp: new Date(now - Math.random() * 3600_000).toISOString(),
      tenantId,
      labels,
      value,
    });
  };
  mk("delivery.funnel.attempt", 128);
  mk("delivery.funnel.profiled", 97);
  mk("delivery.funnel.chain_matched", 64);
  mk("delivery.funnel.executed", 41);
  mk("delivery.funnel.implanted", 29);
  mk("feedback.loop.results_arrived", 47);
  mk("feedback.loop.results_consumed", 41);
  mk("vector.health.success_rate", 0.82, { vector: "http" });
  mk("vector.health.success_rate", 0.61, { vector: "imessage" });
  mk("chain.reliability.score", 0.71, { chain_id: "ch-001" });
  mk("implant.residency.persistent", 22);
  mk("implant.residency.lost", 3);

  const evt = (type: string, payload: Record<string, unknown>) => {
    eventStore.push({
      id: `evt-${Math.random().toString(36).slice(2, 9)}`,
      type,
      timestamp: new Date(now - Math.random() * 7200_000).toISOString(),
      tenantId,
      actor: "system",
      payload,
    });
  };
  evt("probe.result", { endpoint_id: "ep-a1", status: "success" });
  evt("chain.failure", { chain_id: "ch-002", reason: "patch_mismatch" });
  evt("c2.feedback", { endpoint_id: "ep-b2", consumed_by_planner: true });
  evt("anti_forensics.event", { endpoint_id: "ep-c3", kind: "log_wipe" });
  evt("exfil.chunk", { endpoint_id: "ep-a1", bytes: 4096 });
}
