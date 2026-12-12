import { render, screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";
import { ActionPanel } from "@/components/ActionPanel";

describe("ActionPanel", () => {
  it("renders kind selector and dispatch button", () => {
    render(<ActionPanel />);
    expect(screen.getByText("Dispatch action")).toBeInTheDocument();
    expect(screen.getByText("Dispatch")).toBeInTheDocument();
    expect(screen.getByText("action_trigger_send")).toBeInTheDocument();
  });
});
