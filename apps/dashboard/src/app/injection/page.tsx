import { InjectionControlPanel } from "@/components/InjectionControlPanel";

export const dynamic = "force-dynamic";

export default function InjectionPage() {
  return (
    <div>
      <h1>Injection backends</h1>
      <p className="muted">
        P0 stock surfaces · P1 encrypted lab bridge · P2 Zygisk research module — one console for the fleet.
      </p>
      <InjectionControlPanel />
    </div>
  );
}
