package services

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/google/uuid"
)

// PushProvisioner sends a provisioning message to a device over a push
// channel (FCM/APNs/relay). It is the server side of D1; the device side is
// ProvisioningReceiver.kt.
type PushProvisioner struct {
	Channel      string
	EndpointURL  string
	Client       *http.Client
	MaxAttempts  int
}

func NewPushProvisioner(channel, endpointURL string) *PushProvisioner {
	return &PushProvisioner{
		Channel:     channel,
		EndpointURL: endpointURL,
		Client:      &http.Client{Timeout: 15 * time.Second},
		MaxAttempts: 3,
	}
}

type ProvisionRequest struct {
	TenantID   uuid.UUID `json:"tenant_id"`
	EndpointID uuid.UUID `json:"endpoint_id"`
	Purpose    string    `json:"purpose"`
	Token      string    `json:"token"`
	IssuedAt   time.Time `json:"issued_at"`
}

func (p *PushProvisioner) Send(ctx context.Context, req ProvisionRequest) error {
	if p.EndpointURL == "" {
		return fmt.Errorf("push endpoint not configured")
	}
	body, err := json.Marshal(req)
	if err != nil {
		return err
	}

	var last error
	for attempt := 0; attempt < p.MaxAttempts; attempt++ {
		httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, p.EndpointURL, bytes.NewReader(body))
		if err != nil {
			return err
		}
		httpReq.Header.Set("Content-Type", "application/json")
		httpReq.Header.Set("X-Channel", p.Channel)
		resp, err := p.Client.Do(httpReq)
		if err != nil {
			last = err
			time.Sleep(backoff(attempt))
			continue
		}
		resp.Body.Close()
		if resp.StatusCode/100 == 2 {
			return nil
		}
		last = fmt.Errorf("push status %d", resp.StatusCode)
		if resp.StatusCode/100 == 4 && resp.StatusCode != http.StatusTooManyRequests {
			return last // client error, don't retry
		}
		time.Sleep(backoff(attempt))
	}
	return last
}

func backoff(attempt int) time.Duration {
	ms := 250 << attempt
	if ms > 8000 {
		ms = 8000
	}
	return time.Duration(ms) * time.Millisecond
}
