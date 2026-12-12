import { notFound } from "next/navigation";
import { getServerSession } from "next-auth";
import { authOptions } from "@/lib/auth";
import { apiForSession } from "@/lib/server-api";
import { EventTimeline } from "@/components/EventTimeline";
import { FilterBar } from "@/components/FilterBar";
import { DeliveryIntentPanel } from "@/components/DeliveryIntentPanel";
import { KillSwitchPanel } from "@/components/KillSwitchPanel";

type Endpoint = {
  id: string;
  status: string;
  epoch: number;
  policy_version: number;
  device_model: string;
  os_version: string;
  enrolled_at: string;
  updated_at: string;
};

type EventRow = {
  event_id: string;
  channel: string;
  captured_at: string;
  ingested_at: string;
};

export default async function EndpointDetail({ params }: { params: { id: string } }) {
  const session = await getServerSession(authOptions);
  if (!session) return <div className="panel"><h2>Sign in required</h2></div>;

  const api = apiForSession(session);
  let endpoint: Endpoint;
  try {
    endpoint = await api.get<Endpoint>(`/v1/endpoints/${params.id}`);
  } catch {
    notFound();
  }

  let events: EventRow[] = [];
  try {
    const res = await api.get<{ events: EventRow[] }>(
      `/v1/endpoints/${params.id}/events?limit=50`,
    );
    events = res.events ?? [];
  } catch {
    events = [];
  }

  return (
    <div>
      <h1>Endpoint {endpoint.id.slice(0, 8)}</h1>
      <div className="panel">
        <p><strong>Status:</strong> {endpoint.status}</p>
        <p><strong>Epoch:</strong> {endpoint.epoch}</p>
        <p><strong>Policy version:</strong> {endpoint.policy_version}</p>
        <p><strong>Model:</strong> {endpoint.device_model} · {endpoint.os_version}</p>
        <p className="muted">Enrolled {endpoint.enrolled_at} · updated {endpoint.updated_at}</p>
      </div>
      <DeliveryIntentPanel endpointId={endpoint.id} />
      <KillSwitchPanel endpointId={endpoint.id} />
      <div className="panel">
        <h2>Events</h2>
        <FilterBar channels={["session", "sensor", "input", "storage", "state", "firmware"]} />
        <EventTimeline events={events} />
      </div>
    </div>
  );
}
