package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

var (
	ech0URL   string
	ech0Token string
)

func init() {
	ech0URL = strings.TrimRight(os.Getenv("ECH0_URL"), "/")
	ech0Token = os.Getenv("ECH0_API_KEY")
	if ech0URL == "" {
		ech0URL = "http://localhost:6277"
	}
}

func apiRequest(method, path string, body io.Reader) (map[string]any, error) {
	url := ech0URL + "/api" + path
	req, err := http.NewRequest(method, url, body)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	if ech0Token != "" {
		req.Header.Set("Authorization", "Bearer "+ech0Token)
	}

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read body failed: %w", err)
	}

	var result map[string]any
	if err := json.Unmarshal(data, &result); err != nil {
		return nil, fmt.Errorf("parse response failed: %s", string(data))
	}
	return result, nil
}

func jsonStr(v any) string {
	b, _ := json.MarshalIndent(v, "", "  ")
	return string(b)
}

func handleCreateEcho(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	content := req.GetString("content", "")
	if content == "" {
		return mcp.NewToolResultError("content is required"), nil
	}

	payload := map[string]any{"content": content}
	if tags := req.GetString("tags", ""); tags != "" {
		payload["tags"] = tags
	}

	body, _ := json.Marshal(payload)
	result, err := apiRequest("POST", "/echo", strings.NewReader(string(body)))
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	return mcp.NewToolResultText(jsonStr(result)), nil
}

func handleUpdateEcho(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	content := req.GetString("content", "")
	id := req.GetString("id", "")
	if id == "" || content == "" {
		return mcp.NewToolResultError("id and content are required"), nil
	}

	payload := map[string]any{"id": id, "content": content}
	body, _ := json.Marshal(payload)
	result, err := apiRequest("PUT", "/echo", strings.NewReader(string(body)))
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	return mcp.NewToolResultText(jsonStr(result)), nil
}

func handleDeleteEcho(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	id := req.GetString("id", "")
	if id == "" {
		return mcp.NewToolResultError("id is required"), nil
	}

	result, err := apiRequest("DELETE", "/echo/"+id, nil)
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	return mcp.NewToolResultText(jsonStr(result)), nil
}

func handleGetEcho(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	id := req.GetString("id", "")
	if id == "" {
		return mcp.NewToolResultError("id is required"), nil
	}

	result, err := apiRequest("GET", "/echo/"+id, nil)
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	return mcp.NewToolResultText(jsonStr(result)), nil
}

func getArgs(req mcp.CallToolRequest) map[string]any {
	if m, ok := req.Params.Arguments.(map[string]any); ok {
		return m
	}
	return map[string]any{}
}

func getIntArg(req mcp.CallToolRequest, key string, def int) int {
	args := getArgs(req)
	if v, ok := args[key]; ok {
		if f, ok := v.(float64); ok {
			return int(f)
		}
	}
	return def
}

func handleListEchoes(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	page := getIntArg(req, "page", 1)
	size := getIntArg(req, "size", 20)

	path := fmt.Sprintf("/echo/page?page=%d&size=%d", page, size)
	result, err := apiRequest("GET", path, nil)
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	return mcp.NewToolResultText(jsonStr(result)), nil
}

func handleTodayEchoes(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	result, err := apiRequest("GET", "/echo/today", nil)
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	return mcp.NewToolResultText(jsonStr(result)), nil
}

func handleLikeEcho(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	id := req.GetString("id", "")
	if id == "" {
		return mcp.NewToolResultError("id is required"), nil
	}

	result, err := apiRequest("PUT", "/echo/like/"+id, nil)
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	return mcp.NewToolResultText(jsonStr(result)), nil
}

func handleListTags(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	result, err := apiRequest("GET", "/tags", nil)
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	return mcp.NewToolResultText(jsonStr(result)), nil
}

func handleGetInbox(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	result, err := apiRequest("GET", "/inbox", nil)
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	return mcp.NewToolResultText(jsonStr(result)), nil
}

func handleGetHeatmap(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	result, err := apiRequest("GET", "/heatmap", nil)
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	return mcp.NewToolResultText(jsonStr(result)), nil
}

func handleSearchEchoes(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	keyword := req.GetString("keyword", "")
	if keyword == "" {
		return mcp.NewToolResultError("keyword is required"), nil
	}

	page := getIntArg(req, "page", 1)
	size := getIntArg(req, "size", 20)

	payload := map[string]any{
		"keyword": keyword,
		"page":    page,
		"size":    size,
	}
	body, _ := json.Marshal(payload)
	result, err := apiRequest("POST", "/echo/page", strings.NewReader(string(body)))
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	return mcp.NewToolResultText(jsonStr(result)), nil
}

func handleGetEchoesByTag(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	tagID := req.GetString("tag_id", "")
	if tagID == "" {
		return mcp.NewToolResultError("tag_id is required"), nil
	}

	result, err := apiRequest("GET", "/echo/tag/"+tagID, nil)
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	return mcp.NewToolResultText(jsonStr(result)), nil
}

func main() {
	s := server.NewMCPServer(
		"ech0-mcp",
		"1.0.0",
		server.WithToolCapabilities(true),
		server.WithRecovery(),
		server.WithInstructions("MCP server for Ech0 — a self-hosted microblog platform. Provides tools to create, read, update, delete posts (echoes), manage tags, search, and more."),
	)

	s.AddTool(mcp.NewTool("create_echo",
		mcp.WithDescription("Create a new Echo post. Supports markdown content."),
		mcp.WithString("content", mcp.Required(), mcp.Description("Post content (supports markdown)")),
		mcp.WithString("tags", mcp.Description("Comma-separated tags")),
	), handleCreateEcho)

	s.AddTool(mcp.NewTool("update_echo",
		mcp.WithDescription("Update an existing Echo post."),
		mcp.WithString("id", mcp.Required(), mcp.Description("Echo ID to update")),
		mcp.WithString("content", mcp.Required(), mcp.Description("New content")),
	), handleUpdateEcho)

	s.AddTool(mcp.NewTool("delete_echo",
		mcp.WithDescription("Delete an Echo post."),
		mcp.WithString("id", mcp.Required(), mcp.Description("Echo ID to delete")),
	), handleDeleteEcho)

	s.AddTool(mcp.NewTool("get_echo",
		mcp.WithDescription("Get a specific Echo post by ID."),
		mcp.WithString("id", mcp.Required(), mcp.Description("Echo ID")),
	), handleGetEcho)

	s.AddTool(mcp.NewTool("list_echoes",
		mcp.WithDescription("List Echo posts with pagination."),
		mcp.WithNumber("page", mcp.Description("Page number (default 1)")),
		mcp.WithNumber("size", mcp.Description("Items per page (default 20)")),
	), handleListEchoes)

	s.AddTool(mcp.NewTool("search_echoes",
		mcp.WithDescription("Search Echo posts by keyword."),
		mcp.WithString("keyword", mcp.Required(), mcp.Description("Search keyword")),
		mcp.WithNumber("page", mcp.Description("Page number (default 1)")),
		mcp.WithNumber("size", mcp.Description("Items per page (default 20)")),
	), handleSearchEchoes)

	s.AddTool(mcp.NewTool("get_today_echoes",
		mcp.WithDescription("Get today's Echo posts for review."),
	), handleTodayEchoes)

	s.AddTool(mcp.NewTool("get_echoes_by_tag",
		mcp.WithDescription("Get Echo posts filtered by tag ID."),
		mcp.WithString("tag_id", mcp.Required(), mcp.Description("Tag ID to filter by")),
	), handleGetEchoesByTag)

	s.AddTool(mcp.NewTool("like_echo",
		mcp.WithDescription("Like/unlike an Echo post."),
		mcp.WithString("id", mcp.Required(), mcp.Description("Echo ID to like")),
	), handleLikeEcho)

	s.AddTool(mcp.NewTool("list_tags",
		mcp.WithDescription("List all tags."),
	), handleListTags)

	s.AddTool(mcp.NewTool("get_inbox",
		mcp.WithDescription("Get inbox messages (notifications, updates, etc)."),
	), handleGetInbox)

	s.AddTool(mcp.NewTool("get_heatmap",
		mcp.WithDescription("Get posting heatmap data for activity visualization."),
	), handleGetHeatmap)

	transport := os.Getenv("MCP_TRANSPORT")
	port := os.Getenv("MCP_PORT")
	if port == "" {
		port = "8080"
	}

	switch transport {
	case "sse":
		log.Printf("Starting Ech0 MCP SSE server on :%s", port)
		sseServer := server.NewSSEServer(s)
		if err := sseServer.Start(":" + port); err != nil {
			log.Fatal(err)
		}
	case "http":
		log.Printf("Starting Ech0 MCP HTTP server on :%s", port)
		httpServer := server.NewStreamableHTTPServer(s)
		if err := httpServer.Start(":" + port); err != nil {
			log.Fatal(err)
		}
	default:
		log.Println("Starting Ech0 MCP server (stdio)")
		if err := server.ServeStdio(s); err != nil {
			log.Fatal(err)
		}
	}

}
