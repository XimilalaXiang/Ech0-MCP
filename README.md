# Ech0 MCP Server

A [Model Context Protocol (MCP)](https://modelcontextprotocol.io/) server for [Ech0](https://github.com/lin-snow/Ech0) — the self-hosted lightweight microblog platform.

Built with Go using [mcp-go](https://github.com/mark3labs/mcp-go). Docker image is only ~24MB with ~1.5MB RAM usage.

## Features

| Tool | Description |
|------|-------------|
| `create_echo` | Create a new post (supports markdown) |
| `update_echo` | Update an existing post |
| `delete_echo` | Delete a post |
| `get_echo` | Get a specific post by ID |
| `list_echoes` | List posts with pagination |
| `search_echoes` | Search posts by keyword |
| `get_today_echoes` | Get today's posts |
| `get_echoes_by_tag` | Filter posts by tag |
| `like_echo` | Like/unlike a post |
| `list_tags` | List all tags |
| `get_inbox` | Get inbox messages |
| `get_heatmap` | Get posting heatmap data |

## Quick Start

### Docker Compose

```yaml
services:
  ech0-mcp:
    image: ech0-mcp:latest
    container_name: ech0-mcp
    restart: unless-stopped
    ports:
      - "8793:8080"
    environment:
      - ECH0_URL=http://your-ech0-host:6277
      - ECH0_API_KEY=your-access-token
      - MCP_TRANSPORT=sse
      - MCP_PORT=8080
```

### Environment Variables

| Variable | Description | Default |
|----------|-------------|---------|
| `ECH0_URL` | Ech0 instance URL | `http://localhost:6277` |
| `ECH0_API_KEY` | Ech0 access token (generate in Ech0 settings) | — |
| `MCP_TRANSPORT` | Transport mode: `stdio`, `sse`, or `http` | `stdio` |
| `MCP_PORT` | Port for SSE/HTTP transport | `8080` |

### Getting an Access Token

1. Log in to your Ech0 admin panel
2. Navigate to system settings
3. Create a new access token with appropriate scopes

## Build

```bash
docker build -t ech0-mcp:latest .
```

## MCP Client Configuration

### SSE (for RikkaHub, etc.)

```json
{
  "type": "streamable_http",
  "url": "http://your-server:8793/sse",
  "headers": {
    "Authorization": "Bearer your-auth-token"
  }
}
```

### Stdio (for Cursor, etc.)

```json
{
  "mcpServers": {
    "ech0": {
      "command": "docker",
      "args": ["run", "--rm", "-i", "-e", "ECH0_URL=http://host.docker.internal:6277", "-e", "ECH0_API_KEY=your-token", "ech0-mcp:latest"]
    }
  }
}
```

## License

MIT
