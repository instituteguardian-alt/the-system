# layer0-vuln-supply (Phase 5)

Upstream intelligence that drives chain coverage and patch-gap views.
Layer 0 is the **single source of truth** for viable chains.

```
layer0-vuln-supply/
├── research/           # patch-diff-tracker, primitive-catalog
├── chain-development/  # per-target chains + chain_registry
├── broker/             # minimal broker-interface for downstream consumers
└── pipeline/           # offline analysis: rank + register chains
```

## Rules
- Offline only for AI-assisted primitive generation / ranking.
- Never called directly by Layer 6 dashboard (data flows via data-plane metrics/events).
- Chain registry here is authoritative; Layer 2 `chain_matcher` consumes it.
