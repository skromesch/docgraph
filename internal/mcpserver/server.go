// Package mcpserver exposes the service over MCP (stdio): search,
// read_document, list_documents and grep, with instructions for the agent.
package mcpserver

import (
	"context"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/skromesch/docgraph/internal/service"
)

// Instructions are re-read by the agent on every step, as are the tool schemas: keep them short.
const Instructions = "Search the project's documentation. " +
	"Start with `search`. The best hits are whole sections, often enough to answer; the other hits and " +
	"the neighbouring sections are listed with line ranges: read those with `read_document` when the answer " +
	"may span them (procedures, setup guides) or the text was truncated. " +
	"Note that some pages are in English, others in Hungarian: search in both languages unless the first hits " +
	"answer the whole question. If the hits look off-topic or confidence is low, rephrase or `grep` a word stem. " +
	"For a question about a process, states or structure, read the related diagrams. " +
	"Use `grep` for exact codes, word parts, or every mention of a term. Cite answers as path:start-end."

type SearchIn struct {
	Query  string `json:"query" jsonschema:"a question or an exact identifier, Hungarian or English"`
	Mode   string `json:"mode,omitempty" jsonschema:"hybrid (default) | keyword (exact identifiers) | semantic"`
	TopK   int    `json:"top_k,omitempty" jsonschema:"number of hits (default 8, max 20)"`
	Expand string `json:"expand,omitempty" jsonschema:"section (default) | parent (adds the parent section's introduction) | neighbors (the passage and the ones around it, for text without headings) | none (only the passage, to skim many hits)"`
}

type ReadIn struct {
	Path      string `json:"path" jsonschema:"path from the search results"`
	StartLine int    `json:"start_line,omitempty" jsonschema:"first line (default 1)"`
	EndLine   int    `json:"end_line,omitempty" jsonschema:"last line (default: end of file)"`
}

type ListIn struct {
	PathGlob string `json:"path_glob,omitempty" jsonschema:"e.g. 'Docs/*' or '*Transaction*'"`
}

type GrepIn struct {
	Pattern    string `json:"pattern" jsonschema:"text to find, also inside words"`
	Regex      bool   `json:"regex,omitempty" jsonschema:"pattern is a regular expression"`
	PathGlob   string `json:"path_glob,omitempty" jsonschema:"folder or file, e.g. 'Docs'"`
	IgnoreCase *bool  `json:"ignore_case,omitempty" jsonschema:"default true"`
	MaxResults int    `json:"max_results,omitempty" jsonschema:"default 50, max 200"`
	FilesOnly  bool   `json:"files_only,omitempty" jsonschema:"list all matching files with match counts instead of lines"`
}

func text(s string) *mcp.CallToolResult {
	return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: s}}}
}

func Build(svc *service.Service, version string) *mcp.Server {
	server := mcp.NewServer(&mcp.Implementation{Name: "docgraph", Version: version},
		&mcp.ServerOptions{Instructions: Instructions})

	mcp.AddTool(server, &mcp.Tool{Name: "search", Description: "Search the documentation. Returns the best sections " +
		"with path:lines, heading path and text, then the other hits in one line each."},
		func(ctx context.Context, req *mcp.CallToolRequest, in SearchIn) (*mcp.CallToolResult, any, error) {
			mode := in.Mode
			if mode == "default" {
				mode = ""
			}
			k := in.TopK
			if k == 0 {
				k = 8
			}
			return text(svc.Search(in.Query, mode, k, in.Expand)), nil, nil
		})

	mcp.AddTool(server, &mcp.Tool{Name: "read_document", Description: "Read a document or a line range of it, at most 400 lines per call."},
		func(ctx context.Context, req *mcp.CallToolRequest, in ReadIn) (*mcp.CallToolResult, any, error) {
			return text(svc.ReadDocument(in.Path, in.StartLine, in.EndLine)), nil, nil
		})

	mcp.AddTool(server, &mcp.Tool{Name: "list_documents", Description: "List documents as `path | title | sections`."},
		func(ctx context.Context, req *mcp.CallToolRequest, in ListIn) (*mcp.CallToolResult, any, error) {
			return text(svc.ListDocuments(in.PathGlob)), nil, nil
		})

	mcp.AddTool(server, &mcp.Tool{Name: "grep", Description: "Find lines that contain a text, grouped by file. Use files_only=true to find all " +
		"documents that mention a table, component or code (dependency and impact questions)."},
		func(ctx context.Context, req *mcp.CallToolRequest, in GrepIn) (*mcp.CallToolResult, any, error) {
			ic := in.IgnoreCase == nil || *in.IgnoreCase
			n := in.MaxResults
			if n == 0 {
				n = 50
			}
			return text(svc.Grep(in.Pattern, in.Regex, in.PathGlob, ic, n, in.FilesOnly)), nil, nil
		})
	return server
}

// RunStdio serves until the client closes stdin.
func RunStdio(ctx context.Context, server *mcp.Server) error {
	return server.Run(ctx, &mcp.StdioTransport{})
}
