import { describe, expect, it } from "vitest";
import { can, requireRole } from "@/lib/rbac";

describe("rbac", () => {
  it("admin can issue policies", () => {
    expect(can(["admin"], "policy.issue")).toBe(true);
  });
  it("operator cannot issue policies", () => {
    expect(can(["operator"], "policy.issue")).toBe(false);
  });
  it("auditor cannot create actions", () => {
    expect(can(["auditor"], "action.create")).toBe(false);
  });
  it("requireRole throws when denied", () => {
    expect(() => requireRole(["auditor"], "action.create")).toThrow();
  });
});
