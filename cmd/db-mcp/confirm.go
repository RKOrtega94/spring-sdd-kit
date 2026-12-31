package main

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// plan is a change that was tried on a copy and waits for the user.
type plan struct {
	message  string // what the user reads
	database string // what the user types to confirm
	apply    func(context.Context) (string, error)
	made     time.Time
}

const planLife = time.Hour

// confirmed registers a tool that changes the database. The server itself asks the user, through the
// client's dialog: the model neither sees the question nor can answer it in its arguments. A client that
// cannot ask gets an error and nothing is applied.
func confirmed[In any](s *mcp.Server, name, desc string, prepare func(context.Context, In) (plan, error)) {
	var mu sync.Mutex
	waiting := map[string]plan{}
	yes := true
	mcp.AddTool(s, &mcp.Tool{Name: name, Description: desc + " The server asks the user to confirm each call.",
		Annotations: &mcp.ToolAnnotations{DestructiveHint: &yes}},
		func(ctx context.Context, req *mcp.CallToolRequest, in In) (*mcp.CallToolResult, any, error) {
			ctx, cancel := context.WithTimeout(ctx, 15*time.Minute)
			defer cancel()
			if id := req.Params.RequestState; id != "" {
				mu.Lock()
				p, ok := waiting[id]
				delete(waiting, id) // one answer, one use
				mu.Unlock()
				if !ok || time.Since(p.made) > planLife {
					return nil, nil, errors.New("nothing was applied: the confirmation expired, call the tool again")
				}
				answer, _ := req.Params.InputResponses["confirm"].(*mcp.ElicitResult)
				if answer == nil || answer.Action != "accept" {
					return nil, nil, errors.New("nothing was applied: the user did not confirm. Do not try again unless the user asks")
				}
				if answer.Content["database"] != p.database {
					return nil, nil, errors.New("nothing was applied: the name typed is not the database's")
				}
				out, err := p.apply(ctx)
				if err != nil {
					return nil, nil, err
				}
				return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: out}}}, nil, nil
			}
			p, err := prepare(ctx, in)
			if err != nil {
				return nil, nil, err
			}
			p.made = time.Now()
			id := rand.Text()
			mu.Lock()
			for k, old := range waiting {
				if time.Since(old.made) > planLife {
					delete(waiting, k)
				}
			}
			waiting[id] = p
			mu.Unlock()
			return &mcp.CallToolResult{RequestState: id, InputRequests: mcp.InputRequestMap{"confirm": &mcp.ElicitParams{
				Mode:    "form",
				Message: p.message,
				RequestedSchema: map[string]any{
					"type":     "object",
					"required": []string{"database"},
					"properties": map[string]any{"database": map[string]any{
						"type": "string", "title": "Database",
						"description": fmt.Sprintf("Type %s to apply this change", p.database),
					}},
				},
			}}}, nil, nil
		})
}
