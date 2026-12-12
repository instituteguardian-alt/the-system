# Delivery orchestrator / planner — implementation steps

1. Apply DB migrations including `030_phase2_control_loop.sql`.
2. Construct `Planner{Pool: pool}`.
3. Background worker (every N seconds):
   - `ConsumeFeedback(ctx, tenantID, 50)`
   - emit metrics arrived/consumed if available
4. On plan request: `PlanFor(ctx, tenant, endpoint, actor)`.
5. On console write: `SetVectorHealth` / `SetChainSelectionPolicy` only.

## Verify
```sql
SELECT consumed_by_planner, count(*) FROM c2_feedback GROUP BY 1;
SELECT action FROM audit_logs ORDER BY seq DESC LIMIT 5;
```
