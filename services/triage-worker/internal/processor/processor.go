package processor

import (
	"context"
	"encoding/json"

	"github.com/jackc/pgx/v5"
)

type Input struct {
	TenantID string
	EventID  string
	Channel  string
	Payload  json.RawMessage
}

type Processor interface {
	Process(ctx context.Context, tx pgx.Tx, in Input) error
}

type Chain struct {
	steps []Processor
}

func NewChain() *Chain {
	return &Chain{
		steps: []Processor{
			&Normalizer{},
			&Deduplicator{},
			&Enricher{},
			&Retention{},
			&ArtifactVerify{},
			&SessionNormalizer{},
			&SensorNormalizer{},
			&InputNormalizer{},
			&FirmwareStateWriter{},
		},
	}
}

func NewChainWith(steps ...Processor) *Chain {
	return &Chain{steps: steps}
}

func (c *Chain) Process(ctx context.Context, tx pgx.Tx, in Input) error {
	for _, p := range c.steps {
		if err := p.Process(ctx, tx, in); err != nil {
			return err
		}
	}
	return nil
}
