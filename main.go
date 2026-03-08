package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// ── Types ──────────────────────────────────────────────────────────────────

type Priority string

const (
	PriorityLow    Priority = "low"
	PriorityMedium Priority = "medium"
	PriorityHigh   Priority = "high"
)

type Task struct {
	ID        string   `json:"id"`
	Title     string   `json:"title"`
	Done      bool     `json:"done"`
	Priority  Priority `json:"priority"`
	CreatedAt string   `json:"createdAt"`
}

// ── Storage helpers ────────────────────────────────────────────────────────

var tasksFile string

func init() {
	cwd, err := os.Getwd()
	if err != nil {
		cwd = "."
	}
	tasksFile = filepath.Join(cwd, "tasks.json")
}

func loadTasks() ([]Task, error) {
	if _, err := os.Stat(tasksFile); os.IsNotExist(err) {
		if err := os.WriteFile(tasksFile, []byte("[]"), 0644); err != nil {
			return nil, fmt.Errorf("failed to create tasks.json: %w", err)
		}
		return []Task{}, nil
	}
	data, err := os.ReadFile(tasksFile)
	if err != nil {
		return nil, fmt.Errorf("failed to read tasks.json: %w", err)
	}
	var tasks []Task
	if err := json.Unmarshal(data, &tasks); err != nil {
		return nil, fmt.Errorf("failed to parse tasks.json: %w", err)
	}
	return tasks, nil
}

func saveTasks(tasks []Task) error {
	data, err := json.MarshalIndent(tasks, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to serialize tasks: %w", err)
	}
	if err := os.WriteFile(tasksFile, data, 0644); err != nil {
		return fmt.Errorf("failed to write tasks.json: %w", err)
	}
	return nil
}

func findTaskIndex(tasks []Task, id string) int {
	for i, t := range tasks {
		if t.ID == id {
			return i
		}
	}
	return -1
}

func errResult(msg string) *mcp.CallToolResult {
	return &mcp.CallToolResult{
		Content: []mcp.Content{&mcp.TextContent{Text: msg}},
		IsError: true,
	}
}

// ── Tool input types ───────────────────────────────────────────────────────

type AddTaskInput struct {
	Title    string `json:"title"              jsonschema:"Task title"`
	Priority string `json:"priority,omitempty" jsonschema:"Task priority: low, medium, or high"`
}

type TaskIDInput struct {
	ID string `json:"id" jsonschema:"Task ID"`
}

type EmptyInput struct{}

// ── Tool handlers ──────────────────────────────────────────────────────────

func addTaskHandler(_ context.Context, _ *mcp.CallToolRequest, input AddTaskInput) (*mcp.CallToolResult, any, error) {
	title := strings.TrimSpace(input.Title)
	if title == "" {
		return errResult("title is required"), nil, nil
	}
	priority := Priority(input.Priority)
	if priority == "" {
		priority = PriorityMedium
	}
	task := Task{
		ID:        uuid.New().String(),
		Title:     title,
		Done:      false,
		Priority:  priority,
		CreatedAt: time.Now().UTC().Format(time.RFC3339),
	}
	tasks, err := loadTasks()
	if err != nil {
		return errResult(err.Error()), nil, nil
	}
	tasks = append(tasks, task)
	if err := saveTasks(tasks); err != nil {
		return errResult(err.Error()), nil, nil
	}
	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{Text: fmt.Sprintf("Task added: [%s] %s (%s)", task.ID, task.Title, task.Priority)},
		},
	}, nil, nil
}

func completeTaskHandler(_ context.Context, _ *mcp.CallToolRequest, input TaskIDInput) (*mcp.CallToolResult, any, error) {
	tasks, err := loadTasks()
	if err != nil {
		return errResult(err.Error()), nil, nil
	}
	idx := findTaskIndex(tasks, input.ID)
	if idx == -1 {
		return errResult(fmt.Sprintf("Task not found: %s", input.ID)), nil, nil
	}
	tasks[idx].Done = true
	if err := saveTasks(tasks); err != nil {
		return errResult(err.Error()), nil, nil
	}
	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{Text: fmt.Sprintf("Task completed: %s", tasks[idx].Title)},
		},
	}, nil, nil
}

func deleteTaskHandler(_ context.Context, _ *mcp.CallToolRequest, input TaskIDInput) (*mcp.CallToolResult, any, error) {
	tasks, err := loadTasks()
	if err != nil {
		return errResult(err.Error()), nil, nil
	}
	idx := findTaskIndex(tasks, input.ID)
	if idx == -1 {
		return errResult(fmt.Sprintf("Task not found: %s", input.ID)), nil, nil
	}
	removed := tasks[idx]
	tasks = append(tasks[:idx], tasks[idx+1:]...)
	if err := saveTasks(tasks); err != nil {
		return errResult(err.Error()), nil, nil
	}
	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{Text: fmt.Sprintf("Task deleted: %s", removed.Title)},
		},
	}, nil, nil
}

func listTasksHandler(_ context.Context, _ *mcp.CallToolRequest, _ EmptyInput) (*mcp.CallToolResult, any, error) {
	tasks, err := loadTasks()
	if err != nil {
		return errResult(err.Error()), nil, nil
	}
	if len(tasks) == 0 {
		return &mcp.CallToolResult{
			Content: []mcp.Content{&mcp.TextContent{Text: "No tasks yet."}},
		}, nil, nil
	}
	lines := make([]string, len(tasks))
	for i, t := range tasks {
		done := " "
		if t.Done {
			done = "x"
		}
		lines[i] = fmt.Sprintf("[%s] %s | %-6s | %s", done, t.ID, t.Priority, t.Title)
	}
	return &mcp.CallToolResult{
		Content: []mcp.Content{&mcp.TextContent{Text: strings.Join(lines, "\n")}},
	}, nil, nil
}

// ── Resource handler ───────────────────────────────────────────────────────

func allTasksResource(_ context.Context, _ *mcp.ReadResourceRequest) (*mcp.ReadResourceResult, error) {
	tasks, err := loadTasks()
	if err != nil {
		return nil, err
	}
	data, err := json.MarshalIndent(tasks, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("failed to serialize tasks: %w", err)
	}
	return &mcp.ReadResourceResult{
		Contents: []*mcp.ResourceContents{
			{URI: "tasks://all", MIMEType: "application/json", Text: string(data)},
		},
	}, nil
}

// ── Prompt handler ─────────────────────────────────────────────────────────

func dailyFocusPrompt(_ context.Context, _ *mcp.GetPromptRequest) (*mcp.GetPromptResult, error) {
	tasks, err := loadTasks()
	if err != nil {
		return nil, err
	}
	var pending []Task
	for _, t := range tasks {
		if !t.Done {
			pending = append(pending, t)
		}
	}
	taskSummary := "No pending tasks."
	if len(pending) > 0 {
		lines := make([]string, len(pending))
		for i, t := range pending {
			lines[i] = fmt.Sprintf("- [%s] %s", t.Priority, t.Title)
		}
		taskSummary = strings.Join(lines, "\n")
	}
	text := fmt.Sprintf(
		"Here are my current pending tasks:\n\n%s\n\nGiven these tasks and their priorities, what should I focus on today? Please suggest a focused plan for getting the most important things done.",
		taskSummary,
	)
	return &mcp.GetPromptResult{
		Description: "Daily focus recommendation",
		Messages: []*mcp.PromptMessage{
			{Role: "user", Content: &mcp.TextContent{Text: text}},
		},
	}, nil
}

// ── Main ───────────────────────────────────────────────────────────────────

func main() {
	server := mcp.NewServer(&mcp.Implementation{
		Name:    "todo-mcp",
		Version: "1.0.0",
	}, nil)

	// Tools
	mcp.AddTool(server, &mcp.Tool{
		Name:        "add_task",
		Description: "Add a new task to the todo list",
	}, addTaskHandler)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "complete_task",
		Description: "Mark a task as done",
	}, completeTaskHandler)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "delete_task",
		Description: "Delete a task by ID",
	}, deleteTaskHandler)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "list_tasks",
		Description: "List all tasks",
	}, listTasksHandler)

	// Resource
	server.AddResource(&mcp.Resource{
		URI:         "tasks://all",
		Name:        "All Tasks",
		Description: "Full task list as JSON",
		MIMEType:    "application/json",
	}, allTasksResource)

	// Prompt
	server.AddPrompt(&mcp.Prompt{
		Name:        "daily-focus",
		Description: "Get a recommendation on what to focus on today based on your task list",
	}, dailyFocusPrompt)

	// Start
	fmt.Fprintln(os.Stderr, "todo-mcp server running on stdio")
	if err := server.Run(context.Background(), &mcp.StdioTransport{}); err != nil {
		fmt.Fprintf(os.Stderr, "Fatal: %v\n", err)
		os.Exit(1)
	}
}
