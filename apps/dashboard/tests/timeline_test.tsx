import { render, screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";
import { EventTimeline } from "@/components/EventTimeline";

describe("EventTimeline", () => {
  it("shows empty state", () => {
    render(<EventTimeline events={[]} />);
    expect(screen.getByText("No events.")).toBeInTheDocument();
  });
  it("renders events", () => {
    render(<EventTimeline events={[
      { event_id: "abcdef00-0000-4000-8000-000000000000", channel: "session",
        captured_at: "2026-12-12T10:00:00Z", ingested_at: "2026-12-12T10:00:01Z" },
    ]} />);
    expect(screen.getByText("session")).toBeInTheDocument();
  });
});
