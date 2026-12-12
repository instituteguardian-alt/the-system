type EventRow = {
  event_id: string;
  channel: string;
  captured_at: string;
  ingested_at: string;
};

export function EventTimeline({ events }: { events: EventRow[] }) {
  if (events.length === 0) return <p className="muted">No events.</p>;
  return (
    <ul style={{ listStyle: "none", padding: 0, margin: 0 }}>
      {events.map((e) => (
        <li key={e.event_id} style={{ padding: "8px 0", borderBottom: "1px solid #232a38" }}>
          <span className="badge">{e.channel}</span>{" "}
          <code style={{ fontSize: 12 }}>{e.event_id.slice(0, 8)}</code>{" "}
          <span className="muted" style={{ fontSize: 12 }}>
            captured {e.captured_at} · ingested {e.ingested_at}
          </span>
        </li>
      ))}
    </ul>
  );
}
