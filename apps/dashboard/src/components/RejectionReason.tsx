export function RejectionReason({ status, reason }: { status: number; reason: string }) {
  return (
    <span>
      <span className="badge badge-danger">{status}</span>{" "}
      <span className="muted">{reason}</span>
    </span>
  );
}
