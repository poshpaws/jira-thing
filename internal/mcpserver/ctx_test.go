package mcpserver

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"jira-thing/internal/api"
)

// TestHandler_CancelledContextStopsRequest checks the MCP request context is
// threaded through ops and api: a cancelled ctx means Jira is never called.
func TestHandler_CancelledContextStopsRequest(t *testing.T) {
	var hits atomic.Int32
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		hits.Add(1)
	}))
	t.Cleanup(srv.Close)

	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	result, err := handleDescribeTicket(api.JiraConnection{BaseURL: srv.URL})(ctx,
		newCallToolRequest(map[string]any{"ticket_key": "PROJ-1"}))
	if err != nil {
		t.Fatalf("handler error: %v", err)
	}
	if text := resultText(t, result); !strings.Contains(text, context.Canceled.Error()) {
		t.Errorf("want a %q tool error, got %s", context.Canceled, text)
	}
	if n := hits.Load(); n != 0 {
		t.Errorf("server hit %d times after cancel", n)
	}
}
