package mcpserver

import (
	"context"
	"fmt"
	"strings"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"

	"jira-thing/internal/api"
)

func registerConfluenceTools(s *server.MCPServer, conn api.JiraConnection) {
	s.AddTool(confluenceBrowseTool(), handleConfluenceBrowse(conn))
	s.AddTool(confluenceGetPageTool(), handleConfluenceGetPage(conn))
	s.AddTool(confluenceCreatePageTool(), handleConfluenceCreatePage(conn))
	s.AddTool(confluenceUpdatePageTool(), handleConfluenceUpdatePage(conn))
	s.AddTool(confluenceExportPageTool(), handleConfluenceExportPage(conn))
}

// --- confluence_browse ---

func confluenceBrowseTool() mcp.Tool {
	return mcp.NewTool("confluence_browse",
		mcp.WithDescription("List child pages under a Confluence page. Use to navigate the page hierarchy."),
		mcp.WithString("page_id",
			mcp.Required(),
			mcp.Description("Numeric ID of the parent Confluence page"),
		),
	)
}

func handleConfluenceBrowse(conn api.JiraConnection) server.ToolHandlerFunc {
	return func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		pageID, err := req.RequireString("page_id")
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		parent, err := api.FetchConfluencePageByID(ctx, conn, pageID)
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("fetching page: %v", err)), nil
		}
		children, err := api.ListChildPagesSummary(ctx, conn, pageID)
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("listing children: %v", err)), nil
		}
		return mcp.NewToolResultText(formatConfluenceChildren(parent, children)), nil
	}
}

// --- confluence_get_page ---

func confluenceGetPageTool() mcp.Tool {
	return mcp.NewTool("confluence_get_page",
		mcp.WithDescription("Fetch a Confluence page by space key and title, or by page ID. Returns the page's storage-format body."),
		mcp.WithString("page_id",
			mcp.Description("Numeric page ID (use this OR space+title)"),
		),
		mcp.WithString("space",
			mcp.Description("Confluence space key (e.g. ENG). Required with title."),
		),
		mcp.WithString("title",
			mcp.Description("Page title. Required with space."),
		),
	)
}

func handleConfluenceGetPage(conn api.JiraConnection) server.ToolHandlerFunc {
	return func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		pageID := req.GetString("page_id", "")
		space := req.GetString("space", "")
		title := req.GetString("title", "")

		if pageID != "" {
			page, err := api.FetchConfluencePageByID(ctx, conn, pageID)
			if err != nil {
				return mcp.NewToolResultError(fmt.Sprintf("fetching page: %v", err)), nil
			}
			return mcp.NewToolResultText(fmt.Sprintf("Page: %s (ID: %s, version: %d)", page.Title, page.ID, page.Version)), nil
		}

		if space == "" || title == "" {
			return mcp.NewToolResultError("provide either page_id, or both space and title"), nil
		}

		page, err := api.FetchConfluencePage(ctx, conn, space, title)
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("fetching page: %v", err)), nil
		}
		return mcp.NewToolResultText(fmt.Sprintf("Page: %s (ID: %s, version: %d)", page.Title, page.ID, page.Version)), nil
	}
}

// --- confluence_create_page ---

func confluenceCreatePageTool() mcp.Tool {
	return mcp.NewTool("confluence_create_page",
		mcp.WithDescription("Create a new Confluence page under a parent page. Content is provided as markdown and converted to Confluence storage format."),
		mcp.WithString("space",
			mcp.Required(),
			mcp.Description("Confluence space key (e.g. ENG)"),
		),
		mcp.WithString("parent_id",
			mcp.Required(),
			mcp.Description("Numeric ID of the parent page"),
		),
		mcp.WithString("title",
			mcp.Required(),
			mcp.Description("Title for the new page"),
		),
		mcp.WithString("content",
			mcp.Required(),
			mcp.Description("Page content in markdown format"),
		),
	)
}

func handleConfluenceCreatePage(conn api.JiraConnection) server.ToolHandlerFunc {
	return func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		args, err := requireStrings(req, "space", "parent_id", "title", "content")
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		space, parentID, title := args[0], args[1], args[2]
		storage := markdownToStorageBody(args[3])

		// Page already exists under this parent: update instead of create.
		if child, ok := findChildPage(ctx, conn, parentID, title); ok {
			if err := api.UpdateConfluencePage(ctx, conn, child.ID, child.Version, title, storage); err != nil {
				return mcp.NewToolResultError(fmt.Sprintf("updating existing page: %v", err)), nil
			}
			return mcp.NewToolResultText(fmt.Sprintf("Updated existing page: %s (ID: %s, version: %d → %d)", title, child.ID, child.Version, child.Version+1)), nil
		}

		page, err := api.CreateConfluencePage(ctx, conn, space, title, parentID, storage)
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("creating page: %v", err)), nil
		}
		return mcp.NewToolResultText(fmt.Sprintf("Created page: %s (ID: %s)", title, page.ID)), nil
	}
}

// findChildPage returns the child of parentID titled title, if any. A failed
// listing is treated as "not found" so the caller falls back to creating.
func findChildPage(ctx context.Context, conn api.JiraConnection, parentID, title string) (api.ConfluencePage, bool) {
	children, err := api.ListChildPagesSummary(ctx, conn, parentID)
	if err != nil {
		return api.ConfluencePage{}, false
	}
	for _, child := range children {
		if child.Title == title {
			return child, true
		}
	}
	return api.ConfluencePage{}, false
}

// requireStrings reads each named required string argument, in order,
// stopping at the first one that is missing.
func requireStrings(req mcp.CallToolRequest, names ...string) ([]string, error) {
	vals := make([]string, 0, len(names))
	for _, name := range names {
		v, err := req.RequireString(name)
		if err != nil {
			return nil, err
		}
		vals = append(vals, v)
	}
	return vals, nil
}

// --- confluence_update_page ---

func confluenceUpdatePageTool() mcp.Tool {
	return mcp.NewTool("confluence_update_page",
		mcp.WithDescription("Update an existing Confluence page's content. Content is provided as markdown and converted to Confluence storage format."),
		mcp.WithString("page_id",
			mcp.Required(),
			mcp.Description("Numeric ID of the page to update"),
		),
		mcp.WithString("content",
			mcp.Required(),
			mcp.Description("New page content in markdown format"),
		),
	)
}

func handleConfluenceUpdatePage(conn api.JiraConnection) server.ToolHandlerFunc {
	return func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		pageID, err := req.RequireString("page_id")
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		content, err := req.RequireString("content")
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}

		page, err := api.FetchConfluencePageByID(ctx, conn, pageID)
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("fetching page: %v", err)), nil
		}

		storage := markdownToStorageBody(content)
		if err := api.UpdateConfluencePage(ctx, conn, page.ID, page.Version, page.Title, storage); err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("updating page: %v", err)), nil
		}
		return mcp.NewToolResultText(fmt.Sprintf("Updated page: %s (ID: %s, version: %d → %d)", page.Title, page.ID, page.Version, page.Version+1)), nil
	}
}

// --- formatters ---

func formatConfluenceChildren(parent api.ConfluencePage, children []api.ConfluencePage) string {
	var sb strings.Builder
	fmt.Fprintf(&sb, "Page: %s (ID: %s)\n", parent.Title, parent.ID)
	if len(children) == 0 {
		sb.WriteString("\nNo child pages.")
		return sb.String()
	}
	fmt.Fprintf(&sb, "\n%d child page(s):\n", len(children))
	for _, c := range children {
		fmt.Fprintf(&sb, "- %s (ID: %s)\n", c.Title, c.ID)
	}
	return sb.String()
}

// markdownToStorageBody converts markdown to Confluence storage format XHTML.
// Set via SetStorageConverter from main.
var markdownToStorageBody func(md string) string

// SetStorageConverter wires up the markdown→Confluence storage converter.
// Panics if fn is nil — caller must wire before serving.
func SetStorageConverter(fn func(string) string) {
	if fn == nil {
		panic("mcpserver: SetStorageConverter called with nil function")
	}
	markdownToStorageBody = fn
}
