# Runbook: Feedback loop stalled

## Symptoms
- Dashboard Planner status = STALLED
- results_arrived > 0, results_consumed = 0

## Immediate checks
1. Confirm triage-worker is writing `c2_feedback` rows.
2. Confirm planner process is running ConsumeFeedback on a schedule.
3. Check audit log for recent `planner.decision` events.

## Recovery
1. Restart delivery-orchestrator planner worker.
2. Manually invoke ConsumeFeedback for the affected tenant.
3. Verify feedback_loop_view moves to healthy/lagging.

## Escalation
If consumption remains zero after restart → treat as control-loop regression; open incident and freeze policy writes until green.
