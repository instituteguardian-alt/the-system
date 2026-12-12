package main

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/myapp/ingestion-api/internal/middleware"
	"github.com/myapp/ingestion-api/internal/routes"
	"github.com/myapp/ingestion-api/internal/services"
)

type Server struct {
	Pool   *pgxpool.Pool
	Logger *slog.Logger

	tokens  middleware.TokenValidator
	flow    *middleware.FlowController
	limiter *middleware.TokenBucket

	store      *services.S3CompatibleStore
	signer     *services.Ed25519Signer
	scanner    *services.Scanner
	challenges *services.ChallengeStore
	attestation routes.AttestationVerifier
}

func NewServer(pool *pgxpool.Pool, logger *slog.Logger) *Server {
	s := &Server{
		Pool:    pool,
		Logger:  logger,
		tokens:  buildTokenValidator(),
		flow:    middleware.NewFlowController(1024),
		limiter: middleware.NewTokenBucket(600, 50),
		scanner: services.NewScanner(),
	}

	// Object store (required for artifact routes)
	endpoint := os.Getenv("OBJECT_STORE_ENDPOINT")
	bucket := os.Getenv("OBJECT_STORE_BUCKET")
	access := os.Getenv("OBJECT_STORE_ACCESS_KEY")
	secret := os.Getenv("OBJECT_STORE_SECRET_KEY")
	if endpoint != "" && bucket != "" {
		s.store = services.NewS3CompatibleStore(endpoint, bucket, access, secret)
		logger.Info("object store configured", "endpoint", endpoint, "bucket", bucket)
	} else {
		logger.Warn("OBJECT_STORE_* not set; artifact upload will fail")
	}

	// Policy signer: load from env or generate ephemeral (dev only)
	if keyB64 := os.Getenv("POLICY_SIGNING_KEY"); keyB64 != "" {
		// Production path: load key material. For now generate if missing.
		signer, err := services.GenerateEd25519Signer()
		if err != nil {
			logger.Error("policy signer generation failed", "err", err)
		} else {
			s.signer = signer
			logger.Info("policy signer ready", "pubkey", signer.PublicKeyB64())
		}
	} else {
		signer, err := services.GenerateEd25519Signer()
		if err != nil {
			logger.Error("policy signer generation failed", "err", err)
		} else {
			s.signer = signer
			logger.Warn("POLICY_SIGNING_KEY unset; using ephemeral signer (dev only)", "pubkey", signer.PublicKeyB64())
		}
	}

	// Attestation verifier (ADR-1). Always installed; strictness via env.
	s.challenges = services.NewChallengeStore()
	strict := os.Getenv("ATTESTATION_STRICT") == "true" || os.Getenv("ATTESTATION_STRICT") == "1"
	s.attestation = services.NewAndroidAttestationVerifier(s.challenges, strict)
	logger.Info("attestation verifier wired", "strict", strict)

	return s
}

func buildTokenValidator() middleware.TokenValidator {
	raw := os.Getenv("INGEST_STATIC_TOKENS")
	tokens := map[string]middleware.Actor{}
	if raw != "" && raw != "{}" {
		var parsed map[string]struct {
			ID       string   `json:"id"`
			TenantID string   `json:"tenant_id"`
			Roles    []string `json:"roles"`
		}
		if err := json.Unmarshal([]byte(raw), &parsed); err != nil {
			slog.Default().Warn("INGEST_STATIC_TOKENS parse failed, using empty map", "err", err)
		} else {
			for tok, a := range parsed {
				id, err1 := uuid.Parse(a.ID)
				tid, err2 := uuid.Parse(a.TenantID)
				if err1 != nil || err2 != nil {
					continue
				}
				tokens[tok] = middleware.Actor{ID: id, TenantID: tid, Roles: a.Roles}
			}
		}
	}
	if len(tokens) == 0 {
		slog.Default().Warn("no static tokens configured; auth will reject all requests")
	}
	return middleware.NewStaticTokenValidator(tokens)
}


func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()

	// Enrollment: server verification always wired (ADR-1)
	enr := &routes.EnrollmentHandler{Pool: s.Pool, Verifier: s.attestation}
	mux.Handle("POST /v1/enrollments", http.HandlerFunc(enr.Create))

	// Issue enrollment challenge (server nonce for setAttestationChallenge)
	mux.Handle("POST /v1/enrollments/challenge", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			TenantID string `json:"tenant_id"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.TenantID == "" {
			writeJSONErr(w, http.StatusBadRequest, "tenant_id required")
			return
		}
		tid, err := uuid.Parse(body.TenantID)
		if err != nil {
			writeJSONErr(w, http.StatusBadRequest, "invalid tenant_id")
			return
		}
		nonce := make([]byte, 32)
		if _, err := rand.Read(nonce); err != nil {
			writeJSONErr(w, http.StatusInternalServerError, "nonce")
			return
		}
		s.challenges.Issue(tid, nonce, 10*time.Minute)
		writeJSONOK(w, map[string]any{
			"challenge_b64": base64.StdEncoding.EncodeToString(nonce),
			"expires_in_secs": 600,
		})
	}))

	tel := &routes.TelemetryHandler{Pool: s.Pool, MaxSkew: 5 * 60 * 1e9}
	pol := &routes.PolicyHandler{Pool: s.Pool, Signer: s.signer}
	art := &routes.ArtifactHandler{
		Pool:     s.Pool,
		Store:    s.store,
		Scanner:  s.scanner,
		MaxBytes: 64 * 1024 * 1024,
	}
	ep := &routes.EndpointHandler{Pool: s.Pool}
	epEvt := &routes.EndpointEventsHandler{Pool: s.Pool}
	act := &routes.ActionHandler{Pool: s.Pool}
	aud := &routes.AuditHandler{Pool: s.Pool}
	me := &routes.MeHandler{}
	del := &routes.DeliveryHandler{Pool: s.Pool}
	reg := &routes.DeliveryRegistryHandler{Pool: s.Pool}
	dm := &routes.DeadmanPolicyHandler{Pool: s.Pool}

	mux.Handle("GET /v1/me", middleware.Auth(s.tokens)(http.HandlerFunc(me.Get)))

	telemetry := middleware.Auth(s.tokens)(
		middleware.RateLimit(s.limiter)(
			middleware.TenantScope("")(
				middleware.FlowControlIf(s.flow)(
					http.HandlerFunc(tel.Ingest)))))
	mux.Handle("POST /v1/telemetry", telemetry)

	mux.Handle("POST /v1/policies", middleware.Auth(s.tokens)(
		middleware.RBAC(middleware.RBACPolicy{
			http.MethodPost: {middleware.RoleAdmin},
		})(middleware.TenantScope("")(http.HandlerFunc(pol.Issue)))))
	mux.Handle("GET /v1/policies/{version}", middleware.Auth(s.tokens)(
		middleware.RBAC(middleware.RBACPolicy{
			http.MethodGet: {middleware.RoleAdmin, middleware.RoleOperator},
		})(http.HandlerFunc(pol.Get))))
	// Latest policy convenience (dashboard was assuming v1)
	mux.Handle("GET /v1/policies", middleware.Auth(s.tokens)(
		middleware.RBAC(middleware.RBACPolicy{
			http.MethodGet: {middleware.RoleAdmin, middleware.RoleOperator},
		})(middleware.TenantScope("")(http.HandlerFunc(pol.Latest)))))

	mux.Handle("POST /v1/artifacts", middleware.Auth(s.tokens)(
		middleware.RBAC(middleware.RBACPolicy{
			http.MethodPost: {middleware.RoleAdmin, middleware.RoleOperator, middleware.RoleIngest},
		})(middleware.TenantScope("")(http.HandlerFunc(art.Upload)))))
	mux.Handle("GET /v1/artifacts/{id}", middleware.Auth(s.tokens)(
		middleware.TenantScope("")(http.HandlerFunc(art.Get))))
	mux.Handle("DELETE /v1/artifacts/{id}", middleware.Auth(s.tokens)(
		middleware.RBAC(middleware.RBACPolicy{
			http.MethodDelete: {middleware.RoleAdmin, middleware.RoleOperator},
		})(middleware.TenantScope("")(http.HandlerFunc(art.Delete)))))

	mux.Handle("GET /v1/endpoints", middleware.Auth(s.tokens)(
		middleware.TenantScope("")(http.HandlerFunc(ep.List))))
	mux.Handle("GET /v1/endpoints/{id}", middleware.Auth(s.tokens)(
		middleware.TenantScope("")(http.HandlerFunc(ep.Get))))
	mux.Handle("GET /v1/endpoints/{id}/events", middleware.Auth(s.tokens)(
		middleware.TenantScope("")(http.HandlerFunc(epEvt.List))))
	mux.Handle("PATCH /v1/endpoints/{id}/status", middleware.Auth(s.tokens)(
		middleware.RBAC(middleware.RBACPolicy{
			http.MethodPatch: {middleware.RoleAdmin},
		})(middleware.TenantScope("")(http.HandlerFunc(ep.UpdateStatus)))))

	
	inj := routes.NewInjectionPolicyHandler()
	mux.Handle("GET /v1/injection-policy", middleware.Auth(s.tokens)(http.HandlerFunc(inj.List)))
	mux.Handle("GET /v1/endpoints/{id}/injection-policy", middleware.Auth(s.tokens)(http.HandlerFunc(inj.Get)))
	mux.Handle("PUT /v1/endpoints/{id}/injection-policy", middleware.Auth(s.tokens)(http.HandlerFunc(inj.Put)))

mux.Handle("POST /v1/actions", middleware.Auth(s.tokens)(
		middleware.RBAC(middleware.RBACPolicy{
			http.MethodPost: {middleware.RoleAdmin, middleware.RoleOperator},
		})(middleware.TenantScope("")(http.HandlerFunc(act.Create)))))
	mux.Handle("GET /v1/actions", middleware.Auth(s.tokens)(
		middleware.TenantScope("")(http.HandlerFunc(act.List))))

	mux.Handle("GET /v1/audit", middleware.Auth(s.tokens)(
		middleware.RBAC(middleware.RBACPolicy{
			http.MethodGet: {middleware.RoleAdmin, middleware.RoleAuditor},
		})(middleware.TenantScope("")(http.HandlerFunc(aud.List)))))
	mux.Handle("GET /v1/audit/verify", middleware.Auth(s.tokens)(
		middleware.RBAC(middleware.RBACPolicy{
			http.MethodGet: {middleware.RoleAdmin, middleware.RoleAuditor},
		})(middleware.TenantScope("")(http.HandlerFunc(aud.Verify)))))

	// Delivery
	mux.Handle("GET /v1/delivery/registry", middleware.Auth(s.tokens)(
		middleware.TenantScope("")(http.HandlerFunc(del.Registry))))
	mux.Handle("POST /v1/delivery/registry", middleware.Auth(s.tokens)(
		middleware.RBAC(middleware.RBACPolicy{
			http.MethodPost: {middleware.RoleAdmin},
		})(middleware.TenantScope("")(http.HandlerFunc(reg.Create)))))
	mux.Handle("DELETE /v1/delivery/registry/{id}", middleware.Auth(s.tokens)(
		middleware.RBAC(middleware.RBACPolicy{
			http.MethodDelete: {middleware.RoleAdmin},
		})(middleware.TenantScope("")(http.HandlerFunc(reg.Retire)))))
	mux.Handle("POST /v1/delivery/intents", middleware.Auth(s.tokens)(
		middleware.RBAC(middleware.RBACPolicy{
			http.MethodPost: {middleware.RoleAdmin, middleware.RoleOperator},
		})(middleware.TenantScope("")(http.HandlerFunc(del.CreateIntent)))))
	mux.Handle("GET /v1/delivery/intents", middleware.Auth(s.tokens)(
		middleware.TenantScope("")(http.HandlerFunc(del.ListIntents))))
	mux.Handle("PATCH /v1/delivery/intents/{id}", middleware.Auth(s.tokens)(
		middleware.RBAC(middleware.RBACPolicy{
			http.MethodPatch: {middleware.RoleAdmin, middleware.RoleOperator},
		})(middleware.TenantScope("")(http.HandlerFunc(del.UpdateIntent)))))
	mux.Handle("POST /v1/delivery/c2", middleware.Auth(s.tokens)(
		middleware.RBAC(middleware.RBACPolicy{
			http.MethodPost: {middleware.RoleAdmin, middleware.RoleOperator, middleware.RoleIngest},
		})(middleware.TenantScope("")(http.HandlerFunc(del.PostC2)))))
	mux.Handle("GET /v1/delivery/c2/aggregate", middleware.Auth(s.tokens)(
		middleware.RBAC(middleware.RBACPolicy{
			http.MethodGet: {middleware.RoleAdmin, middleware.RoleOperator},
		})(middleware.TenantScope("")(http.HandlerFunc(del.C2Aggregate)))))

	// Deadman policy
	mux.Handle("GET /v1/deadman", middleware.Auth(s.tokens)(
		middleware.TenantScope("")(http.HandlerFunc(dm.Get))))
	mux.Handle("PUT /v1/deadman", middleware.Auth(s.tokens)(
		middleware.RBAC(middleware.RBACPolicy{
			http.MethodPut: {middleware.RoleAdmin},
		})(middleware.TenantScope("")(http.HandlerFunc(dm.Upsert)))))

	// Mesh pivots (dashboard called unregistered endpoint)
	mux.Handle("GET /v1/mesh/pivots", middleware.Auth(s.tokens)(
		middleware.TenantScope("")(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ctx := r.Context()
			actor, ok := middleware.ActorFromContext(ctx)
			if !ok {
				writeJSONErr(w, http.StatusUnauthorized, "unauthenticated")
				return
			}
			rows, err := s.Pool.Query(ctx, `
				SELECT id, endpoint_id, peer_endpoint_id, discovered_at, confidence
				  FROM mesh_pivots
				 WHERE tenant_id = $1
				 ORDER BY discovered_at DESC
				 LIMIT 500`, actor.TenantID)
			if err != nil {
				writeJSONErr(w, http.StatusInternalServerError, "query")
				return
			}
			defer rows.Close()
			out := []map[string]any{}
			for rows.Next() {
				var id, ep, peer uuid.UUID
				var at time.Time
				var conf float64
				if err := rows.Scan(&id, &ep, &peer, &at, &conf); err != nil {
					writeJSONErr(w, http.StatusInternalServerError, "scan")
					return
				}
				out = append(out, map[string]any{
					"id": id, "endpoint_id": ep, "peer_endpoint_id": peer,
					"discovered_at": at, "confidence": conf,
				})
			}
			writeJSONOK(w, out)
		}))))

	// Dependency-aware health
	
	mux.Handle("POST /v1/mesh/pivots", middleware.Auth(s.tokens)(
		middleware.RBAC(middleware.RBACPolicy{
			http.MethodPost: {middleware.RoleAdmin, middleware.RoleOperator, middleware.RoleIngest},
		})(middleware.TenantScope("")(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ctx := r.Context()
			actor, ok := middleware.ActorFromContext(ctx)
			if !ok {
				writeJSONErr(w, http.StatusUnauthorized, "unauthenticated")
				return
			}
			var body struct {
				PeerEndpointID string  `json:"peer_endpoint_id"`
				Transport      string  `json:"transport"`
				Result         string  `json:"result"`
				Confidence     float64 `json:"confidence"`
			}
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				writeJSONErr(w, http.StatusBadRequest, "invalid json")
				return
			}
			peer, err := uuid.Parse(body.PeerEndpointID)
			if err != nil {
				writeJSONErr(w, http.StatusBadRequest, "peer_endpoint_id")
				return
			}
			id := uuid.New()
			_, err = s.Pool.Exec(ctx, `
				INSERT INTO mesh_pivots (id, tenant_id, endpoint_id, peer_endpoint_id, discovered_at, confidence)
				VALUES ($1,$2,$2,$3,now(),$4)
				ON CONFLICT DO NOTHING`, id, actor.TenantID, peer, body.Confidence)
			if err != nil {
				writeJSONErr(w, http.StatusInternalServerError, "insert")
				return
			}
			writeJSONOK(w, map[string]any{"id": id, "result": body.Result, "transport": body.Transport})
		})))))

mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
		defer cancel()
		status := http.StatusOK
		body := map[string]any{"status": "ok", "db": "ok", "object_store": "unconfigured"}
		if err := s.Pool.Ping(ctx); err != nil {
			status = http.StatusServiceUnavailable
			body["status"] = "degraded"
			body["db"] = err.Error()
		}
		if s.store != nil {
			body["object_store"] = "configured"
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_ = json.NewEncoder(w).Encode(body)
	})

	return mux
}

func writeJSONOK(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(v)
}

func writeJSONErr(w http.ResponseWriter, code int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": msg})
}
