import { render, screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";
import { SidebarNav } from "@/components/SidebarNav";
import { FleetSummaryCards } from "@/components/FleetSummaryCards";
import { RejectionReason } from "@/components/RejectionReason";

describe("SidebarNav", () => {
  it("renders all links", () => {
    render(<SidebarNav />);
    for (const label of ["Overview", "Endpoints", "Policies", "Actions", "Delivery", "Mesh", "Audit"]) {
      expect(screen.getByText(label)).toBeInTheDocument();
    }
  });
});

describe("FleetSummaryCards", () => {
  it("counts by status", () => {
    render(
      <FleetSummaryCards
        endpoints={[
          { status: "active" },
          { status: "active" },
          { status: "suspended" },
        ]}
      />,
    );
    expect(screen.getByText("Total")).toBeInTheDocument();
    expect(screen.getAllByText("2").length).toBeGreaterThan(0);
    expect(screen.getByText("1")).toBeInTheDocument();
  });
});

describe("RejectionReason", () => {
  it("renders status and reason", () => {
    render(<RejectionReason status={403} reason="tenant mismatch" />);
    expect(screen.getByText("403")).toBeInTheDocument();
    expect(screen.getByText("tenant mismatch")).toBeInTheDocument();
  });
});
// Phase 5 affected files
// New (11):
