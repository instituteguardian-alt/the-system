type FirmwareRow = {
  target: string;
  result: string;
  observed_at: string;
};

export function FirmwareStatus({ rows }: { rows: FirmwareRow[] }) {
  if (rows.length === 0) return <p className="muted">No firmware attestations.</p>;
  return (
    <table>
      <thead>
        <tr><th>Target</th><th>Result</th><th>Observed</th></tr>
      </thead>
      <tbody>
        {rows.map((r) => (
          <tr key={`${r.target}-${r.observed_at}`}>
            <td>{r.target}</td>
            <td>
              <span className={`badge ${r.result === "ok" ? "badge-ok" : "badge-danger"}`}>
                {r.result}
              </span>
            </td>
            <td className="muted">{r.observed_at}</td>
          </tr>
        ))}
      </tbody>
    </table>
  );
}
