type Endpoint = { status: string };

export function FleetSummaryCards({ endpoints }: { endpoints: Endpoint[] }) {
  const counts = new Map<string, number>();
  for (const e of endpoints) counts.set(e.status, (counts.get(e.status) ?? 0) + 1);
  const entries = Array.from(counts.entries()).sort((a, b) => a[0].localeCompare(b[0]));

  return (
    <div style={{ display: "grid", gridTemplateColumns: "repeat(auto-fill,minmax(150px,1fr))", gap: 12, marginBottom: 16 }}>
      <div className="panel" style={{ margin: 0 }}>
        <div className="muted">Total</div>
        <div style={{ fontSize: 24 }}>{endpoints.length}</div>
      </div>
      {entries.map(([status, n]) => (
        <div key={status} className="panel" style={{ margin: 0 }}>
          <div className="muted">{status}</div>
          <div style={{ fontSize: 24 }}>{n}</div>
        </div>
      ))}
    </div>
  );
}
