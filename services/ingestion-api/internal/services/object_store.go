package services

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"sort"
	"strings"
	"time"
)

// S3CompatibleStore talks to MinIO / GCS-on-S3 / real S3.
// When SecretKey is set it signs every request with AWS Signature Version 4
// (no SDK dependency). Path-style addressing: {endpoint}/{bucket}/{key}.
type S3CompatibleStore struct {
	Endpoint  string
	Bucket    string
	AccessKey string
	SecretKey string
	Region    string
	Client    *http.Client
}

func NewS3CompatibleStore(endpoint, bucket, accessKey, secretKey string) *S3CompatibleStore {
	region := os.Getenv("AWS_REGION")
	if region == "" {
		region = os.Getenv("S3_REGION")
	}
	if region == "" {
		region = "us-east-1"
	}
	return &S3CompatibleStore{
		Endpoint:  strings.TrimRight(endpoint, "/"),
		Bucket:    bucket,
		AccessKey: accessKey,
		SecretKey: secretKey,
		Region:    region,
		Client:    &http.Client{Timeout: 60 * time.Second},
	}
}

func (s *S3CompatibleStore) Put(ctx context.Context, key string, data []byte, contentType string) error {
	if contentType == "" {
		contentType = "application/octet-stream"
	}
	req, err := s.newRequest(ctx, http.MethodPut, key, bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", contentType)
	s.sign(req, data)
	return s.do(req, "put")
}

func (s *S3CompatibleStore) Delete(ctx context.Context, key string) error {
	req, err := s.newRequest(ctx, http.MethodDelete, key, nil, 0)
	if err != nil {
		return err
	}
	s.sign(req, nil)
	return s.do(req, "delete")
}

func (s *S3CompatibleStore) Get(ctx context.Context, key string) ([]byte, error) {
	req, err := s.newRequest(ctx, http.MethodGet, key, nil, 0)
	if err != nil {
		return nil, err
	}
	s.sign(req, nil)
	resp, err := s.Client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("get: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode/100 != 2 {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		return nil, fmt.Errorf("get status %d: %s", resp.StatusCode, string(body))
	}
	return io.ReadAll(resp.Body)
}

func (s *S3CompatibleStore) newRequest(ctx context.Context, method, key string, body io.Reader, contentLength int64) (*http.Request, error) {
	u := s.Endpoint + "/" + url.PathEscape(s.Bucket) + "/" + escapeKey(key)
	req, err := http.NewRequestWithContext(ctx, method, u, body)
	if err != nil {
		return nil, err
	}
	if contentLength >= 0 && body != nil {
		req.ContentLength = contentLength
	}
	return req, nil
}

func (s *S3CompatibleStore) do(req *http.Request, op string) error {
	resp, err := s.Client.Do(req)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode/100 != 2 && !(op == "delete" && resp.StatusCode == http.StatusNotFound) {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		return fmt.Errorf("%s status %d: %s", op, resp.StatusCode, string(body))
	}
	return nil
}

// sign applies AWS SigV4 (UNSIGNED-PAYLOAD tolerated for GET/DELETE; hashed
// payload for PUT). Falls back to X-Api-Key only when SecretKey is empty
// (local MinIO with anonymous/dev policies).
func (s *S3CompatibleStore) sign(req *http.Request, payload []byte) {
	if s.SecretKey == "" {
		if s.AccessKey != "" {
			req.Header.Set("X-Api-Key", s.AccessKey)
		}
		return
	}

	now := time.Now().UTC()
	amzDate := now.Format("20060102T150405Z")
	dateStamp := now.Format("20060102")
	req.Header.Set("X-Amz-Date", amzDate)
	req.Header.Set("Host", req.URL.Host)

	var payloadHash string
	if payload == nil {
		payloadHash = "UNSIGNED-PAYLOAD"
		req.Header.Set("X-Amz-Content-Sha256", payloadHash)
	} else {
		sum := sha256.Sum256(payload)
		payloadHash = hex.EncodeToString(sum[:])
		req.Header.Set("X-Amz-Content-Sha256", payloadHash)
	}

	// Canonical headers
	headers := map[string]string{
		"host":                 req.URL.Host,
		"x-amz-content-sha256": payloadHash,
		"x-amz-date":           amzDate,
	}
	if ct := req.Header.Get("Content-Type"); ct != "" {
		headers["content-type"] = ct
	}
	var signedKeys []string
	for k := range headers {
		signedKeys = append(signedKeys, k)
	}
	sort.Strings(signedKeys)
	var canonicalHeader strings.Builder
	for _, k := range signedKeys {
		canonicalHeader.WriteString(k)
		canonicalHeader.WriteByte(':')
		canonicalHeader.WriteString(strings.TrimSpace(headers[k]))
		canonicalHeader.WriteByte('\n')
	}
	signedHeaders := strings.Join(signedKeys, ";")

	canonicalURI := req.URL.EscapedPath()
	if canonicalURI == "" {
		canonicalURI = "/"
	}
	canonicalQuery := req.URL.RawQuery
	canonicalRequest := strings.Join([]string{
		req.Method,
		canonicalURI,
		canonicalQuery,
		canonicalHeader.String(),
		signedHeaders,
		payloadHash,
	}, "\n")

	crHash := sha256.Sum256([]byte(canonicalRequest))
	scope := dateStamp + "/" + s.Region + "/s3/aws4_request"
	stringToSign := strings.Join([]string{
		"AWS4-HMAC-SHA256",
		amzDate,
		scope,
		hex.EncodeToString(crHash[:]),
	}, "\n")

	signingKey := sigV4DeriveKey(s.SecretKey, dateStamp, s.Region, "s3")
	sig := hex.EncodeToString(hmacSHA256(signingKey, []byte(stringToSign)))

	auth := fmt.Sprintf(
		"AWS4-HMAC-SHA256 Credential=%s/%s, SignedHeaders=%s, Signature=%s",
		s.AccessKey, scope, signedHeaders, sig,
	)
	req.Header.Set("Authorization", auth)
}

func sigV4DeriveKey(secret, dateStamp, region, service string) []byte {
	kDate := hmacSHA256([]byte("AWS4"+secret), []byte(dateStamp))
	kRegion := hmacSHA256(kDate, []byte(region))
	kService := hmacSHA256(kRegion, []byte(service))
	return hmacSHA256(kService, []byte("aws4_request"))
}

func hmacSHA256(key, data []byte) []byte {
	m := hmac.New(sha256.New, key)
	m.Write(data)
	return m.Sum(nil)
}

func escapeKey(key string) string {
	parts := strings.Split(key, "/")
	for i, p := range parts {
		parts[i] = url.PathEscape(p)
	}
	return strings.Join(parts, "/")
}

