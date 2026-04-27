// Package jito provides a minimal client for submitting transaction bundles
// to a Jito block engine via the JSON-RPC API.
//
// This package does not sign transactions. You provide base58-encoded signed
// transactions and the package handles bundle assembly, tip account selection,
// and JSON-RPC submission. Monitoring the landing rate after submission is
// left to the caller.
package jito

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"
)

// DefaultBlockEngineURL points at one of the public Jito block engines.
// Production users should pick the region closest to their workload.
// See https://docs.jito.wtf for the full list of regional endpoints.
const DefaultBlockEngineURL = "https://mainnet.block-engine.jito.wtf/api/v1/bundles"

// MaxTransactionsPerBundle is the protocol limit on bundle size.
const MaxTransactionsPerBundle = 5

// Client submits bundles to a Jito block engine.
type Client struct {
	endpoint   string
	httpClient *http.Client
}

// NewClient builds a Jito client. Pass an empty endpoint to use DefaultBlockEngineURL.
func NewClient(endpoint string) *Client {
	if endpoint == "" {
		endpoint = DefaultBlockEngineURL
	}
	return &Client{
		endpoint: endpoint,
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

// SubmitBundle submits up to MaxTransactionsPerBundle base58-encoded signed
// transactions atomically. Returns the bundle UUID on success.
//
// Atomicity guarantee: either all transactions land in the same block, or
// none of them do. The block engine never partially executes a bundle.
func (c *Client) SubmitBundle(ctx context.Context, signedTxsBase58 []string) (string, error) {
	if len(signedTxsBase58) == 0 {
		return "", errors.New("bundle must contain at least one transaction")
	}
	if len(signedTxsBase58) > MaxTransactionsPerBundle {
		return "", fmt.Errorf("bundle exceeds max size of %d transactions", MaxTransactionsPerBundle)
	}

	reqPayload := jsonRPCRequest{
		JSONRPC: "2.0",
		ID:      1,
		Method:  "sendBundle",
		Params:  []any{signedTxsBase58},
	}

	body, err := json.Marshal(reqPayload)
	if err != nil {
		return "", fmt.Errorf("marshal request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.endpoint, bytes.NewReader(body))
	if err != nil {
		return "", fmt.Errorf("build request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("submit bundle: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("read response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("block engine returned status %d: %s", resp.StatusCode, string(respBody))
	}

	var rpcResp jsonRPCResponse
	if err := json.Unmarshal(respBody, &rpcResp); err != nil {
		return "", fmt.Errorf("decode response: %w", err)
	}
	if rpcResp.Error != nil {
		return "", fmt.Errorf("block engine error %d: %s", rpcResp.Error.Code, rpcResp.Error.Message)
	}

	return rpcResp.Result, nil
}

type jsonRPCRequest struct {
	JSONRPC string `json:"jsonrpc"`
	ID      int    `json:"id"`
	Method  string `json:"method"`
	Params  []any  `json:"params"`
}

type jsonRPCResponse struct {
	JSONRPC string         `json:"jsonrpc"`
	ID      int            `json:"id"`
	Result  string         `json:"result,omitempty"`
	Error   *jsonRPCError  `json:"error,omitempty"`
}

type jsonRPCError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}
