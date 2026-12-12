import { render, screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";
import { MeshGraph } from "@/components/MeshGraph";

describe("MeshGraph", () => {
  it("shows empty state", () => {
    render(<MeshGraph pivots={[]} />);
    expect(screen.getByText("No pivot edges.")).toBeInTheDocument();
  });
  it("renders an edge for each pivot", () => {
    const { container } = render(<MeshGraph pivots={[
      { pivot_id: "p1", source_endpoint_id: "aaaa1111-0000-4000-8000-000000000000",
        target_endpoint_id: "bbbb2222-0000-4000-8000-000000000000", transport: "ble" },
    ]} />);
    expect(container.querySelectorAll("line").length).toBe(1);
    expect(container.querySelectorAll("circle").length).toBe(2);
  });
});
