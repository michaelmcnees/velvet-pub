// Package mcp serves Velvet's organizer over the Model Context Protocol, so Claude can help tidy
// creators, tags, folders and duplicates. It speaks the stateless form of Streamable HTTP: each
// POST carries one JSON-RPC message and gets one JSON answer.
package mcp

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"go.laravel.com/web"
)

const serverVersion = "0.1.0"

var protocolVersions = []string{"2025-11-25", "2025-06-18", "2025-03-26"}

const instructions = `Velvet is a private, self-hosted media library. These tools organize its general libraries: ` +
	`homemade libraries are never visible here. Look before changing anything (list_libraries, list_folders, find_files, list_names), ` +
	`then describe the plan and get the person's go-ahead before moving, merging or trashing in bulk. ` +
	`Every change can be reversed: moves return a batch id for undo_move, trashed files stay restorable for 30 days, ` +
	`and merged creators keep their old names as aliases.`

type request struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type response struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Result  any             `json:"result,omitempty"`
	Error   *rpcError       `json:"error,omitempty"`
}

func Store(r *web.Request) *web.Response {
	body, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil {
		return web.Fail(err)
	}

	var message request
	if err := json.Unmarshal(body, &message); err != nil || message.Method == "" {
		return web.JSON(response{JSONRPC: "2.0", ID: json.RawMessage("null"), Error: &rpcError{-32700, "send one JSON-RPC request per POST"}})
	}
	if len(message.ID) == 0 {
		// Notifications such as notifications/initialized need no answer.
		return web.NoContent().WithStatus(http.StatusAccepted)
	}

	result, failure := answer(r, message)

	return web.JSON(response{JSONRPC: "2.0", ID: message.ID, Result: result, Error: failure})
}

// Index refuses the optional event stream: this server never pushes messages.
func Index(*web.Request) *web.Response {
	return web.Text("Velvet's MCP server takes POST requests only.").WithStatus(http.StatusMethodNotAllowed)
}

func answer(r *web.Request, message request) (any, *rpcError) {
	switch message.Method {
	case "initialize":
		var params struct {
			ProtocolVersion string `json:"protocolVersion"`
		}
		_ = json.Unmarshal(message.Params, &params)
		version := protocolVersions[0]
		for _, supported := range protocolVersions {
			if supported == params.ProtocolVersion {
				version = supported
			}
		}

		return map[string]any{
			"protocolVersion": version,
			"capabilities":    map[string]any{"tools": map[string]any{}},
			"serverInfo":      map[string]any{"name": "velvet", "title": "Velvet organizer", "version": serverVersion},
			"instructions":    instructions,
		}, nil
	case "ping":
		return map[string]any{}, nil
	case "tools/list":
		list := make([]map[string]any, len(tools))
		for i, tool := range tools {
			list[i] = map[string]any{"name": tool.Name, "description": tool.Description, "inputSchema": tool.Schema}
		}

		return map[string]any{"tools": list}, nil
	case "tools/call":
		var params struct {
			Name      string          `json:"name"`
			Arguments json.RawMessage `json:"arguments"`
		}
		if err := json.Unmarshal(message.Params, &params); err != nil {
			return nil, &rpcError{-32602, "invalid tools/call params"}
		}
		tool, ok := toolNamed(params.Name)
		if !ok {
			return nil, &rpcError{-32602, "unknown tool " + params.Name}
		}
		if len(params.Arguments) == 0 {
			params.Arguments = json.RawMessage("{}")
		}

		output, err := tool.Run(r, params.Arguments)
		if err != nil {
			var bad *json.UnmarshalTypeError
			if errors.As(err, &bad) {
				err = errors.New("argument " + bad.Field + " has the wrong type")
			}
			return toolResult(map[string]string{"error": err.Error()}, true), nil
		}

		return toolResult(output, false), nil
	}

	return nil, &rpcError{-32601, "method not found: " + message.Method}
}

func toolResult(output any, isError bool) map[string]any {
	text, err := json.Marshal(output)
	if err != nil {
		text = []byte(`{"error":"could not encode the result"}`)
		isError = true
	}

	return map[string]any{
		"content": []map[string]any{{"type": "text", "text": string(text)}},
		"isError": isError,
	}
}
