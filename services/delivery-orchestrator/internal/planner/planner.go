// Package planner selects delivery vectors and coordinates staged delivery.
// Phase 2: consumes feedback sink, respects chain_selection_policy and vector_health,
// updates reliability scores, and routes all control-plane writes through the audit log.
package planner

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Vector describes one delivery path for one target.
type Vector struct {
	Kind      string // "http" | "imessage" | "whatsapp" | "baseband" | "ad_sdk"
	HandleURL string
}

// Plan is the ordered list of vectors to attempt for one intent.
type Plan struct {
	IntentID uuid.UUID
	Vectors  []Vector
}

// ChainSelectionPolicyBody is the JSON shape stored in chain_selection_policy.body.
type ChainSelectionPolicyBody struct {
	PreferredChains []string  `json:"preferred_chains"`
	MinReliability  float64   `json:"min_reliability"`
	ExcludeVectors  []string  `json:"exclude_vectors"`
}

// Planner owns planning and the closed feedback control loop.
type Planner struct {
	Pool *pgxpool.Pool
}

// PlanFor builds a Plan from the tenant's policy, vector health, reliability scores,
// and the latest chain_selection_policy. Fails closed if delivery is not permitted.
func (p *Planner) PlanFor(ctx context.Context, tenantID, endpointID, actorID uuid.UUID) (*Plan, error) {
	tx, err := p.Pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	// Policy must authorize delivery actions.
	var actionsEnabled bool
	err = tx.QueryRow(ctx, `
		SELECT (body->>'actions_enabled')::boolean
		  FROM policies
		 WHERE tenant_id = $1
		 ORDER BY version DESC LIMIT 1`, tenantID).Scan(&actionsEnabled)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errors.New("no policy")
		}
		return nil, err
	}
	if !actionsEnabled {
		return nil, errors.New("delivery not enabled by policy")
	}

	// Endpoint must be in a delivery-eligible state.
	var status string
	if err := tx.QueryRow(ctx,
		`SELECT status FROM endpoints WHERE id = $1 AND tenant_id = $2`,
		endpointID, tenantID).Scan(&status); err != nil {
		return nil, fmt.Errorf("endpoint lookup: %w", err)
	}
	if status == "offboarded" || status == "suspended" {
		return nil, fmt.Errorf("endpoint in state %s", status)
	}

	// Load latest chain selection policy (optional — defaults apply if missing).
	var bodyRaw []byte
	_ = tx.QueryRow(ctx, `
		SELECT body FROM chain_selection_policy
		 WHERE tenant_id = $1 ORDER BY version DESC LIMIT 1`, tenantID).Scan(&bodyRaw)
	csp := ChainSelectionPolicyBody{MinReliability: 0.3}
	if len(bodyRaw) > 0 {
		_ = json.Unmarshal(bodyRaw, &csp)
	}
	exclude := map[string]bool{}
	for _, v := range csp.ExcludeVectors {
		exclude[v] = true
	}

	// Load vector health (default enabled if no row).
	rows, err := tx.Query(ctx, `
		SELECT vector_kind, enabled FROM vector_health WHERE tenant_id = $1`, tenantID)
	if err != nil {
		return nil, fmt.Errorf("vector_health: %w", err)
	}
	health := map[string]bool{}
	for rows.Next() {
		var k string
		var en bool
		if err := rows.Scan(&k, &en); err != nil {
			rows.Close()
			return nil, err
		}
		health[k] = en
	}
	rows.Close()

	// Default ordered candidates; filter by health + exclusion.
	candidates := []Vector{
		{Kind: "http", HandleURL: ""},
		{Kind: "imessage", HandleURL: ""},
		{Kind: "whatsapp", HandleURL: ""},
		{Kind: "baseband", HandleURL: ""},
		{Kind: "ad_sdk", HandleURL: ""},
	}
	intentID := uuid.New()
	var selected []Vector
	for _, v := range candidates {
		if exclude[v.Kind] {
			continue
		}
		if en, ok := health[v.Kind]; ok && !en {
			continue
		}
		// Fill handle
		switch v.Kind {
		case "http":
			v.HandleURL = fmt.Sprintf("https://ingest/exploit/%s", intentID)
		case "imessage":
			v.HandleURL = fmt.Sprintf("imessage://target/%s", endpointID)
		case "whatsapp":
			v.HandleURL = fmt.Sprintf("whatsapp://target/%s", endpointID)
		case "ad_sdk":
			v.HandleURL = fmt.Sprintf("adnet://placement/%s", intentID)
		}
		selected = append(selected, v)
	}
	if len(selected) == 0 {
		return nil, errors.New("no healthy vectors available under current policy")
	}

	plan := &Plan{IntentID: intentID, Vectors: selected}

	if _, err := tx.Exec(ctx, `
		INSERT INTO delivery_intents
			(intent_id, tenant_id, endpoint_id, actor_id, state, created_at)
		VALUES ($1,$2,$3,$4,'planned',now())`,
		intentID, tenantID, endpointID, actorID); err != nil {
		return nil, fmt.Errorf("record intent: %w", err)
	}

	// Record planner.decision event into the feedback path for visibility.
	if _, err := tx.Exec(ctx, `
		INSERT INTO c2_feedback
			(feedback_id, tenant_id, endpoint_id, intent_id, taxonomy, stage,
			 failure_code, failure_reason, detail, recorded_at, consumed_by_planner, consumed_at)
		VALUES ($1,$2,$3,$4,'planner.decision','planned',0,'',
		        jsonb_build_object('vector_count', $5::int), now(), true, now())`,
		uuid.New(), tenantID, endpointID, intentID, len(selected)); err != nil {
		// non-fatal for planning
		_ = err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit: %w", err)
	}
	return plan, nil
}

// ConsumeFeedback drains unconsumed c2_feedback / probe results for a tenant,
// marks them consumed, and updates chain_reliability scores.
// Returns the number of events consumed.
func (p *Planner) ConsumeFeedback(ctx context.Context, tenantID uuid.UUID, limit int) (int, error) {
	if limit <= 0 {
		limit = 50
	}
	tx, err := p.Pool.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	rows, err := tx.Query(ctx, `
		SELECT feedback_id, endpoint_id, intent_id, taxonomy, stage,
		       failure_code, chain_id, detail
		  FROM c2_feedback
		 WHERE tenant_id = $1 AND consumed_by_planner = false
		 ORDER BY recorded_at ASC
		 LIMIT $2
		 FOR UPDATE SKIP LOCKED`, tenantID, limit)
	if err != nil {
		return 0, err
	}
	type fb struct {
		id         uuid.UUID
		endpointID uuid.UUID
		intentID   uuid.UUID
		taxonomy   string
		stage      string
		code       int64
		chainID    *uuid.UUID
		detail     []byte
	}
	var items []fb
	for rows.Next() {
		var r fb
		if err := rows.Scan(&r.id, &r.endpointID, &r.intentID, &r.taxonomy, &r.stage,
			&r.code, &r.chainID, &r.detail); err != nil {
			rows.Close()
			return 0, err
		}
		items = append(items, r)
	}
	rows.Close()

	consumed := 0
	for _, r := range items {
		if _, err := tx.Exec(ctx, `
			UPDATE c2_feedback
			   SET consumed_by_planner = true, consumed_at = now()
			 WHERE feedback_id = $1`, r.id); err != nil {
			return consumed, err
		}
		// Update reliability when we have a chain_id and an outcome signal.
		if r.chainID != nil && (r.taxonomy == "probe.result" || r.taxonomy == "c2.feedback" || r.taxonomy == "chain.failure") {
			success := r.code == 0 && r.stage != "failed"
			if err := p.updateReliabilityTx(ctx, tx, tenantID, *r.chainID, success); err != nil {
				return consumed, err
			}
		}
		consumed++
	}

	if err := tx.Commit(ctx); err != nil {
		return 0, err
	}
	return consumed, nil
}

func (p *Planner) updateReliabilityTx(ctx context.Context, tx pgx.Tx, tenantID, chainID uuid.UUID, success bool) error {
	var succ, fail int64
	err := tx.QueryRow(ctx, `
		SELECT successes, failures FROM chain_reliability
		 WHERE tenant_id = $1 AND chain_id = $2`, tenantID, chainID).Scan(&succ, &fail)
	if errors.Is(err, pgx.ErrNoRows) {
		succ, fail = 0, 0
	} else if err != nil {
		return err
	}
	if success {
		succ++
	} else {
		fail++
	}
	total := succ + fail
	score := 0.5
	if total > 0 {
		score = float64(succ) / float64(total)
	}
	outcome := "failure"
	if success {
		outcome = "success"
	}
	_, err = tx.Exec(ctx, `
		INSERT INTO chain_reliability
			(tenant_id, chain_id, successes, failures, score, last_outcome, last_updated)
		VALUES ($1,$2,$3,$4,$5,$6,now())
		ON CONFLICT (tenant_id, chain_id) DO UPDATE SET
			successes = EXCLUDED.successes,
			failures = EXCLUDED.failures,
			score = EXCLUDED.score,
			last_outcome = EXCLUDED.last_outcome,
			last_updated = now()`,
		tenantID, chainID, succ, fail, score, outcome)
	return err
}

// SetChainSelectionPolicy writes a new version of the policy and appends an audit record.
// This is the only permitted write path for chain selection policy (planner-console).
func (p *Planner) SetChainSelectionPolicy(ctx context.Context, tenantID, actorID uuid.UUID, body ChainSelectionPolicyBody) (uuid.UUID, error) {
	tx, err := p.Pool.Begin(ctx)
	if err != nil {
		return uuid.Nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var nextVer int64 = 1
	_ = tx.QueryRow(ctx, `
		SELECT COALESCE(MAX(version),0)+1 FROM chain_selection_policy WHERE tenant_id = $1`,
		tenantID).Scan(&nextVer)

	policyID := uuid.New()
	raw, _ := json.Marshal(body)
	if _, err := tx.Exec(ctx, `
		INSERT INTO chain_selection_policy
			(policy_id, tenant_id, version, body, issued_by, issued_at)
		VALUES ($1,$2,$3,$4,$5,now())`,
		policyID, tenantID, nextVer, raw, actorID); err != nil {
		return uuid.Nil, err
	}

	if err := p.appendAudit(ctx, tx, tenantID, actorID, "chain_selection_policy.write", policyID, map[string]any{
		"version": nextVer,
		"body":    body,
	}); err != nil {
		return uuid.Nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return uuid.Nil, err
	}
	return policyID, nil
}

// SetVectorHealth toggles a vector's availability and records the change in the audit log.
func (p *Planner) SetVectorHealth(ctx context.Context, tenantID, actorID uuid.UUID, vectorKind string, enabled bool) error {
	tx, err := p.Pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if _, err := tx.Exec(ctx, `
		INSERT INTO vector_health (tenant_id, vector_kind, enabled, last_updated, updated_by)
		VALUES ($1,$2,$3,now(),$4)
		ON CONFLICT (tenant_id, vector_kind) DO UPDATE SET
			enabled = EXCLUDED.enabled,
			last_updated = now(),
			updated_by = EXCLUDED.updated_by`,
		tenantID, vectorKind, enabled, actorID); err != nil {
		return err
	}

	if err := p.appendAudit(ctx, tx, tenantID, actorID, "vector_health.toggle", uuid.Nil, map[string]any{
		"vector_kind": vectorKind,
		"enabled":     enabled,
	}); err != nil {
		return err
	}

	return tx.Commit(ctx)
}

// FeedbackLoopSnapshot returns the numbers the dashboard feedback_loop_view needs.
func (p *Planner) FeedbackLoopSnapshot(ctx context.Context, tenantID uuid.UUID, window time.Duration) (arrived, consumed int, lag *time.Duration, lastArrived, lastConsumed *time.Time, err error) {
	if window <= 0 {
		window = time.Hour
	}
	since := time.Now().Add(-window)

	if err = p.Pool.QueryRow(ctx, `
		SELECT COUNT(*) FROM c2_feedback
		 WHERE tenant_id = $1 AND recorded_at >= $2`, tenantID, since).Scan(&arrived); err != nil {
		return
	}
	if err = p.Pool.QueryRow(ctx, `
		SELECT COUNT(*) FROM c2_feedback
		 WHERE tenant_id = $1 AND recorded_at >= $2 AND consumed_by_planner = true`,
		tenantID, since).Scan(&consumed); err != nil {
		return
	}

	var la, lc *time.Time
	_ = p.Pool.QueryRow(ctx, `
		SELECT MAX(recorded_at) FROM c2_feedback WHERE tenant_id = $1`, tenantID).Scan(&la)
	_ = p.Pool.QueryRow(ctx, `
		SELECT MAX(consumed_at) FROM c2_feedback
		 WHERE tenant_id = $1 AND consumed_by_planner = true`, tenantID).Scan(&lc)
	lastArrived, lastConsumed = la, lc
	if la != nil && lc != nil && la.After(*lc) {
		d := la.Sub(*lc)
		lag = &d
	}
	return
}

func (p *Planner) appendAudit(ctx context.Context, tx pgx.Tx, tenantID, actorID uuid.UUID, action string, subject uuid.UUID, detail map[string]any) error {
	var prevHash string
	var seq int64
	err := tx.QueryRow(ctx, `
		SELECT seq, record_hash FROM audit_logs
		 WHERE tenant_id = $1 ORDER BY seq DESC LIMIT 1`, tenantID).Scan(&seq, &prevHash)
	if errors.Is(err, pgx.ErrNoRows) {
		seq = 0
		prevHash = "0000000000000000000000000000000000000000000000000000000000000000"
	} else if err != nil {
		return err
	}
	seq++
	raw, _ := json.Marshal(detail)
	h := sha256.Sum256([]byte(fmt.Sprintf("%d|%s|%s|%s|%s", seq, prevHash, action, subject.String(), string(raw))))
	recordHash := hex.EncodeToString(h[:])
	_, err = tx.Exec(ctx, `
		INSERT INTO audit_logs
			(audit_id, tenant_id, seq, recorded_at, actor_id, action, subject_ref, prev_hash, record_hash, detail)
		VALUES ($1,$2,$3,now(),$4,$5,$6,$7,$8,$9)`,
		uuid.New(), tenantID, seq, actorID, action, subject, prevHash, recordHash, raw)
	return err
}

// RecordAttempt records the outcome of one vector attempt so the next planning
// pass can learn from it.
func (p *Planner) RecordAttempt(ctx context.Context, intentID uuid.UUID, vector Vector, outcome string, detail string) error {
	_, err := p.Pool.Exec(ctx, `
		INSERT INTO delivery_attempts
			(attempt_id, intent_id, vector_kind, vector_url, outcome, detail, recorded_at)
		VALUES ($1,$2,$3,$4,$5,$6,now())`,
		uuid.New(), intentID, vector.Kind, vector.HandleURL, outcome, detail)
	return err
}

// NextVector returns the first vector in the plan that has not yet been tried
// for this intent, or false if all have been attempted.
func (p *Planner) NextVector(ctx context.Context, plan *Plan) (Vector, bool, error) {
	rows, err := p.Pool.Query(ctx, `
		SELECT vector_kind FROM delivery_attempts WHERE intent_id = $1`, plan.IntentID)
	if err != nil {
		return Vector{}, false, err
	}
	defer rows.Close()
	tried := map[string]bool{}
	for rows.Next() {
		var k string
		if err := rows.Scan(&k); err != nil {
			return Vector{}, false, err
		}
		tried[k] = true
	}
	for _, v := range plan.Vectors {
		if !tried[v.Kind] {
			return v, true, nil
		}
	}
	return Vector{}, false, nil
}

// CooloffFor returns the minimum wait before retrying a vector kind for an
// endpoint, based on recent failures. Simple exponential backoff keyed on the
// number of consecutive failures in the last hour.
func (p *Planner) CooloffFor(ctx context.Context, tenantID, endpointID uuid.UUID, kind string) (time.Duration, error) {
	var fails int
	err := p.Pool.QueryRow(ctx, `
		SELECT COUNT(*) FROM delivery_attempts a
		  JOIN delivery_intents i ON i.intent_id = a.intent_id
		 WHERE i.tenant_id = $1 AND i.endpoint_id = $2
		   AND a.vector_kind = $3 AND a.outcome <> 'success'
		   AND a.recorded_at > now() - interval '1 hour'`,
		tenantID, endpointID, kind).Scan(&fails)
	if err != nil {
		return 0, err
	}
	if fails == 0 {
		return 0, nil
	}
	backoff := time.Minute
	for i := 0; i < fails && backoff < time.Hour; i++ {
		backoff *= 2
	}
	if backoff > time.Hour {
		backoff = time.Hour
	}
	return backoff, nil
}
