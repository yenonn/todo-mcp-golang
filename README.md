# todo-mcp-golang

A todo list MCP (Model Context Protocol) server written in Go, using the official [modelcontextprotocol/go-sdk](https://github.com/modelcontextprotocol/go-sdk).

## What is MCP?

MCP is a protocol that lets AI assistants (like Claude) interact with external tools and data sources. This server exposes a todo list to any MCP-compatible client over stdin/stdout.

## Prerequisites

- Go 1.22+

## Installation

```bash
git clone <repo>
cd todo-mcp-golang
go mod download
```

## Running

```bash
go run main.go
```

Or build a standalone binary:

```bash
go build -o todo-mcp .
./todo-mcp
```

The server communicates over stdin/stdout and writes logs to stderr. Tasks are persisted to `tasks.json` in the working directory.

## Capabilities

### Tools

| Tool | Description | Input |
|---|---|---|
| `add_task` | Add a new task | `title` (string), `priority` (low/medium/high, default: medium) |
| `complete_task` | Mark a task as done | `id` (UUID string) |
| `delete_task` | Remove a task | `id` (UUID string) |
| `list_tasks` | List all tasks | — |

### Resources

| URI | Description |
|---|---|
| `tasks://all` | Full task list as a JSON array |

### Prompts

| Name | Description |
|---|---|
| `daily-focus` | Generates a prompt asking Claude to suggest what to focus on today based on pending tasks |

## Claude Desktop Integration

### Install

**1. Build the binary and move it to a stable location:**

```bash
go build -o todo-mcp .
mv todo-mcp /usr/local/bin/todo-mcp   # or any directory on your PATH
```

**2. Register it in your Claude Desktop config:**

macOS: `~/Library/Application Support/Claude/claude_desktop_config.json`
Windows: `%APPDATA%\Claude\claude_desktop_config.json`

```json
{
  "mcpServers": {
    "todo": {
      "command": "/usr/local/bin/todo-mcp"
    }
  }
}
```

**3. Restart Claude Desktop.** The todo tools will appear automatically.

### Uninstall

**1. Remove the `todo` entry from your Claude Desktop config:**

```json
{
  "mcpServers": {
    // remove the "todo" block from here
  }
}
```

**2. Restart Claude Desktop.**

**3. Optionally remove the binary and task data:**

```bash
rm /usr/local/bin/todo-mcp   # the compiled binary
rm /path/to/todo-mcp-golang/tasks.json   # stored task data
```

## Tasks Storage

Tasks are stored in `tasks.json` as a flat JSON array in the working directory:

```json
[
  {
    "id": "550e8400-e29b-41d4-a716-446655440000",
    "title": "Write documentation",
    "done": false,
    "priority": "high",
    "createdAt": "2026-03-08T12:00:00Z"
  }
]
```

The file is created automatically on first use.

## Dependencies

| Package | Purpose |
|---|---|
| `github.com/modelcontextprotocol/go-sdk` | Official MCP Go SDK |
| `github.com/google/uuid` | UUID generation for task IDs |
