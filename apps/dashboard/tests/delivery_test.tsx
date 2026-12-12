import { render, screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";
import { DeliveryIntentPanel } from "@/components/DeliveryIntentPanel";
import { KillSwitchPanel } from "@/components/KillSwitchPanel";

describe("DeliveryIntentPanel", () => {
  it("renders with disabled submit until input", () => {
    render(<DeliveryIntentPanel endpointId="ep-1" />);
    expect(screen.getByText("Plan delivery")).toBeInTheDocument();
    const btn = screen.getByText("Plan") as HTMLButtonElement;
    expect(btn.disabled).toBe(true);
  });
});

describe("KillSwitchPanel", () => {
  it("renders the suspend button", () => {
    render(<KillSwitchPanel endpointId="ep-1" />);
    expect(screen.getByText("Kill switch")).toBeInTheDocument();
    expect(screen.getByText("Suspend endpoint")).toBeInTheDocument();
  });
});
