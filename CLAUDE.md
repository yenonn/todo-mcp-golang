# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Commands

```bash
go run main.go          # Run the MCP server
go build -o todo-mcp . # Compile to a binary
go vet ./...            # Static analysis
go mod tidy             # Sync dependencies
```

There is no test suite and no lint config.

## Architecture

This is a single-file MCP (Model Context Protocol) server — all logic lives in `main.go`.

**Transport:** `mcp.StdioTransport` — communicates over stdin/stdout, suitable for use as an MCP server in Claude Desktop or other MCP clients.

**Storage:** Tasks are persisted to `tasks.json` in `process.cwd()`. Created automatically on first use. All reads/writes happen on every tool call (no in-memory cache).

**SDK:** Uses `github.com/modelcontextprotocol/go-sdk/mcp` (official Go SDK, v1.4.0). Key patterns:
- `mcp.AddTool(server, &mcp.Tool{...}, handler)` — generic function; input schema is auto-inferred from the handler's typed input struct via `jsonschema` tags. Handler signature: `func(context.Context, *mcp.CallToolRequest, InputType) (*mcp.CallToolResult, any, error)`
- `server.AddResource(&mcp.Resource{...}, handler)` — handler signature: `func(context.Context, *mcp.ReadResourceRequest) (*mcp.ReadResourceResult, error)`
- `server.AddPrompt(&mcp.Prompt{...}, handler)` — handler signature: `func(context.Context, *mcp.GetPromptRequest) (*mcp.GetPromptResult, error)`

**Error handling for tools:** Return `errResult(msg)` (sets `IsError: true` in the result content) rather than returning a Go `error`, which would be a protocol-level error. Only return a Go `error` for unrecoverable failures.

**Adding a new tool:** Define an input struct with `json` and `jsonschema` tags, write a handler function, then call `mcp.AddTool` in `main`. No dispatch map or schema registration needed.

**SDK quirk:** `mcp.Role` has no exported constants — use the string literal `"user"` or `"assistant"` directly.
