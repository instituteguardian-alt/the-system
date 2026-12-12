package processor

import (
	"context"
	"encoding/json"

	"github.com/jackc/pgx/v5"

	"github.com/myapp/triage-worker/internal/writer"
)

// WriterStep adapts a writer.Writer into the processor.Processor interface so
// the chain can persist after normalization. This is the only place that
// couples processor and writer.
type WriterStep struct {
	W writer.Writer
}

func (s *WriterStep) Process(ctx context.Context, tx pgx.Tx, in Input) error {
	return s.W.Write(ctx, tx, in.TenantID, in.EventID, in.Channel, in.Payload)
}

// PersistingChain builds the standard chain: normalizers then writers.
func PersistingChain() *Chain {
	return NewChainWith(
		&Normalizer{},
		&Deduplicator{},
		&Enricher{},
		&Retention{},
		&ArtifactVerify{},
		&SessionNormalizer{},
		&SensorNormalizer{},
		&InputNormalizer{},
		&FirmwareStateWriter{},
		&WriterStep{W: &writer.EventStore{}},
		&WriterStep{W: &writer.EndpointStatus{}},
		&WriterStep{W: &writer.AuditChain{}},
		&WriterStep{W: &writer.Deletions{}},
		&WriterStep{W: &writer.Actions{}},
	)
}

var _ = json.RawMessage{}
