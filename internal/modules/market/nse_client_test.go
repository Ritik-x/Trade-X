package market

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) {
	return f(r)
}

func newTestResponse(status int, contentType, sessionID, body string) *http.Response {
	header := make(http.Header)
	if contentType != "" {
		header.Set("Content-Type", contentType)
	}
	if sessionID != "" {
		header.Set("Mcp-Session-Id", sessionID)
	}
	return &http.Response{
		StatusCode: status,
		Header:     header,
		Body:       io.NopCloser(strings.NewReader(body)),
	}
}

func TestNSEClientGetStockQuote_StatelessJSON(t *testing.T) {
	client := &NSEClient{
		httpClient: &http.Client{
			Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
				if r.Header.Get("Mcp-Session-Id") != "" {
					t.Fatalf("unexpected Mcp-Session-Id header: %s", r.Header.Get("Mcp-Session-Id"))
				}

				var req nseRequest
				if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
					t.Fatalf("decode request: %v", err)
				}

				switch req.Method {
				case "initialize":
					return newTestResponse(http.StatusOK, "application/json", "", `{"jsonrpc":"2.0","id":1,"result":{"protocolVersion":"2025-03-26"}}`), nil
				case "notifications/initialized":
					return newTestResponse(http.StatusAccepted, "", "", ""), nil
				case "tools/call":
					return newTestResponse(http.StatusOK, "application/json", "", `{"jsonrpc":"2.0","id":2,"result":{"content":[{"type":"text","text":"{\"updatedAt\":\"2026-12-11T19:40:26Z\",\"stock\":{\"symbol\":\"INFY\",\"lastTradedPrice\":1204.0,\"openPrice\":1215.0,\"highPrice\":1220.0,\"lowPrice\":1201.8,\"preClosePrice\":1228.0,\"change\":-24.0,\"perChange\":-1.95,\"volume\":17554732,\"latestTimestamp\":\"2026-12-11 16:00:28\"}}"}],"isError":false}}`), nil
				default:
					t.Fatalf("unexpected method: %s", req.Method)
					return nil, nil
				}
			}),
		},
		baseURL: nseMCPURL,
	}

	quote, err := client.GetStockQuote(context.Background(), "infy")
	if err != nil {
		t.Fatalf("GetStockQuote returned error: %v", err)
	}
	if quote.Stock.Symbol != "INFY" || quote.Stock.LastTradedPrice != 1204.0 {
		t.Fatalf("unexpected quote: %+v", quote.Stock)
	}
}

func TestNSEClientGetStockQuote_StatefulSSE(t *testing.T) {
	const testSession = "session-123"
	client := &NSEClient{
		httpClient: &http.Client{
			Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
				var req nseRequest
				if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
					t.Fatalf("decode request: %v", err)
				}

				switch req.Method {
				case "initialize":
					return newTestResponse(http.StatusOK, "application/json", testSession, `{"jsonrpc":"2.0","id":1,"result":{"protocolVersion":"2025-03-26"}}`), nil
				case "notifications/initialized":
					if got := r.Header.Get("Mcp-Session-Id"); got != testSession {
						t.Fatalf("expected session %q, got %q", testSession, got)
					}
					return newTestResponse(http.StatusAccepted, "", "", ""), nil
				case "tools/call":
					if got := r.Header.Get("Mcp-Session-Id"); got != testSession {
						t.Fatalf("expected session %q, got %q", testSession, got)
					}
					return newTestResponse(http.StatusOK, "text/event-stream", "", "event: message\ndata: {\"jsonrpc\":\"2.0\",\"id\":2,\"result\":{\"content\":[{\"type\":\"text\",\"text\":\"{\\\"stock\\\":{\\\"symbol\\\":\\\"TCS\\\",\\\"lastTradedPrice\\\":2646.6,\\\"latestTimestamp\\\":\\\"2026-12-11 16:00:28\\\"}}\"}],\"isError\":false}}\n\n"), nil
				default:
					t.Fatalf("unexpected method: %s", req.Method)
					return nil, nil
				}
			}),
		},
		baseURL: nseMCPURL,
	}

	quote, err := client.GetStockQuote(context.Background(), "TCS")
	if err != nil {
		t.Fatalf("GetStockQuote returned error: %v", err)
	}
	if quote.Stock.Symbol != "TCS" || quote.Stock.LastTradedPrice != 2646.6 {
		t.Fatalf("unexpected quote: %+v", quote.Stock)
	}
}
