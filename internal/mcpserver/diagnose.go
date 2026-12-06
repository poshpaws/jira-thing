package mcpserver

import (
	"context"
	"fmt"
	"strings"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"

	"jira-thing/internal/api"
	"jira-thing/internal/ops"
)

func registerDiagnoseTools(s *server.MCPServer, conn api.JiraConnection) {
	s.AddTool(diagnoseConnectionTool(), handleDiagnoseConnection(conn))
}

func diagnoseConnectionTool() mcp.Tool {
	return mcp.NewTool("diagnose_connection",
		mcp.WithDescription("Check jira-thing's Jira connection: the configured URL and email, the API token's format "+
			"(no part of the token is returned), and an authenticated API call. Use when other tools fail with auth or "+
			"connection errors; the result suggests a fix for 401/403 failures."),
	)
}

func handleDiagnoseConnection(conn api.JiraConnection) server.ToolHandlerFunc {
	return func(ctx context.Context, _ mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		return mcp.NewToolResultText(formatDiagnosis(ops.Diagnose(ctx, conn))), nil
	}
}

// formatDiagnosis lists each check and its outcome, stopping at the first failure.
func formatDiagnosis(d ops.Diagnosis) string {
	var sb strings.Builder
	// The masked token stays in the CLI's output: no part of a credential
	// belongs in an agent's context.
	fmt.Fprintf(&sb, "Profile: %s (credentials from %s)\nURL: %s\nEmail: %s\n\n", d.Profile, d.Source, d.URL, d.Email)
	if d.TokenErr != nil {
		fmt.Fprintf(&sb, "FAIL token format: %v", d.TokenErr)
		return sb.String()
	}
	sb.WriteString("OK token format\n")
	if d.APIErr != nil {
		fmt.Fprintf(&sb, "FAIL API connection: %v", d.APIErr)
		if d.Hint != "" {
			fmt.Fprintf(&sb, "\nHint: %s", d.Hint)
		}
		return sb.String()
	}
	fmt.Fprintf(&sb, "OK API connection as %s (%s)\nAll checks passed.", d.User.DisplayName, d.User.AccountID)
	return sb.String()
}
