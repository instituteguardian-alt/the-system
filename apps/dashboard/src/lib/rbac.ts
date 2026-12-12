import type { Role } from "./auth";

/**
 * Phase 3 RBAC matrix — least privilege.
 * Viewing a page never grants control by default.
 * Control actions are narrow and always audited.
 */
export type Action =
  // reads
  | "overview.read"
  | "endpoint.read"
  | "policy.read"
  | "action.read"
  | "audit.read"
  | "delivery.read"
  | "exploitation.read"
  | "implant.read"
  | "c2.read"
  | "operations.read"
  | "planner.read"
  | "artifact.read"
  // control (narrow, audited)
  | "policy.issue"
  | "endpoint.update"
  | "action.create"
  | "planner.policy.write"
  | "planner.vector.toggle"
  | "vector.health.write"
  | "chain.selection.write"
  | "artifact.upload"
  | "artifact.delete"
  | "alerting.manage"
  | "compliance.export";

const MATRIX: Record<Action, Role[]> = {
  // reads — broader
  "overview.read": ["admin", "operator", "auditor"],
  "endpoint.read": ["admin", "operator", "auditor"],
  "policy.read": ["admin", "operator", "auditor"],
  "action.read": ["admin", "operator", "auditor"],
  "audit.read": ["admin", "auditor"],
  "delivery.read": ["admin", "operator", "auditor"],
  "exploitation.read": ["admin", "operator", "auditor"],
  "implant.read": ["admin", "operator", "auditor"],
  "c2.read": ["admin", "operator", "auditor"],
  "operations.read": ["admin", "operator", "auditor"],
  "planner.read": ["admin", "operator", "auditor"],
  "artifact.read": ["admin", "operator", "auditor"],

  // control — least privilege
  "policy.issue": ["admin"],
  "endpoint.update": ["admin"],
  "action.create": ["admin", "operator"],
  "planner.policy.write": ["admin"],
  "planner.vector.toggle": ["admin", "operator"],
  "vector.health.write": ["admin", "operator"],
  "chain.selection.write": ["admin"],
  "artifact.upload": ["admin", "operator"],
  "artifact.delete": ["admin"],
  "alerting.manage": ["admin"],
  "compliance.export": ["admin", "auditor"],
};

export function can(roles: Role[], action: Action): boolean {
  const allowed = MATRIX[action] ?? [];
  return roles.some((r) => allowed.includes(r));
}

export function requireRole(roles: Role[], action: Action): void {
  if (!can(roles, action)) {
    throw new Error(`forbidden: role ${roles.join(",")} cannot ${action}`);
  }
}

/** Helper for pages: return true if any of the listed actions are allowed. */
export function canAny(roles: Role[], actions: Action[]): boolean {
  return actions.some((a) => can(roles, a));
}
