type Pivot = {
  pivot_id: string;
  source_endpoint_id: string;
  target_endpoint_id: string;
  transport: string;
};

export function MeshGraph({ pivots }: { pivots: Pivot[] }) {
  if (pivots.length === 0) return <p className="muted">No pivot edges.</p>;
  const nodes = new Set<string>();
  for (const p of pivots) {
    nodes.add(p.source_endpoint_id);
    nodes.add(p.target_endpoint_id);
  }
  const nodeList = Array.from(nodes).sort();
  const index = new Map(nodeList.map((n, i) => [n, i] as const));
  const cx = 300;
  const cy = 300;
  const r = 220;
  const angle = (i: number) => (2 * Math.PI * i) / Math.max(1, nodeList.length);
  const pos = (i: number) => ({
    x: cx + r * Math.cos(angle(i)),
    y: cy + r * Math.sin(angle(i)),
  });

  return (
    <svg viewBox="0 0 600 600" width="100%" height="480" role="img" aria-label="mesh graph">
      {pivots.map((p) => {
        const a = pos(index.get(p.source_endpoint_id) ?? 0);
        const b = pos(index.get(p.target_endpoint_id) ?? 0);
        return (
          <line
            key={p.pivot_id}
            x1={a.x} y1={a.y} x2={b.x} y2={b.y}
            stroke="#4f7cff" strokeOpacity="0.6" strokeWidth="1.5"
          />
        );
      })}
      {nodeList.map((n, i) => {
        const { x, y } = pos(i);
        return (
          <g key={n}>
            <circle cx={x} cy={y} r={18} fill="#141822" stroke="#4f7cff" />
            <text x={x} y={y + 4} fill="#e6e9ef" fontSize="10" textAnchor="middle">
              {n.slice(0, 6)}
            </text>
          </g>
        );
      })}
    </svg>
  );
}
