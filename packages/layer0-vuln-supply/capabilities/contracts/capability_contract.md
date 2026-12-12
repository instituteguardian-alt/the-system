# Capability Contract

Every capability — regardless of type — conforms to this contract so matcher,
planner, reliability scoring, health views, and audit operate uniformly.

## Required fields

| Field | Description |
|-------|-------------|
| `capability_id` | Stable, versioned ID |
| `version` | Semver |
| `category` | exploitation \| collection \| persistence \| evasion \| exfil \| transport \| platform |
| `preconditions` | Profile signals / prior chain success / resident implant required |
| `telemetry` | Events and metrics emitted (always independent of dashboard) |
| `health_signal` | Measurable success / failure / health state |
| `control_surface` | togglable (audited) \| always-on |
| `failure_taxonomy` | Structured failure reasons (not free text) |
| `detection_surface` | What defenders can observe; documented and tested |

## Rules

- Capabilities that do not conform do not ship.
- Control (enable/disable) only through Layer 6 audited write path → Layer 5 planning inputs.
- No capability is switched by dashboard read views.
- Telemetry emission is independent of the dashboard process.
