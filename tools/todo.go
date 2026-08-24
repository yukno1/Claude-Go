package tools

import (
	"fmt"
	"strings"
)

type Todo struct {
	Status  string `json:"status"`
	Content string `json:"content"`
}

type TodoStatus int

const (
	Pending TodoStatus = iota
	InProgress
	Completed
	Canceled
)

func (ts TodoStatus) String() string {
	switch ts {
	case Pending:
		return "pending"
	case InProgress:
		return "in_progress"
	case Completed:
		return "completed"
	case Canceled:
		return "canceled"
	default:
		return "unknown"
	}
}

var icons = map[string]string{
	"pending":     " ",
	"in_progress": "▸",
	"completed":   "✓",
	"canceled":    "✗",
}

func RunTodoWrite(todos []Todo) (string, error) {
	lines := []string{"\n## Current Tasks"}

	for _, t := range todos {
		lines = append(lines, fmt.Sprintf("  [%s] {%s}", icons[t.Status], t.Content))
	}
	fmt.Println(strings.Join(lines, "\n"))
	return fmt.Sprintf("Updated {%d} tasks", len(todos)), nil
}
