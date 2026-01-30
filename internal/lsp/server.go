package lsp

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"os"
	"strconv"
	"strings"
	"sync"
)

// Server is the LSP server.
type Server struct {
	reader      *bufio.Reader
	writer      io.Writer
	writeMu     sync.Mutex
	documents   *DocumentStore
	initialized bool
	shutdown    bool
	logger      *slog.Logger
}

// NewServer creates a new LSP server.
func NewServer() *Server {
	// Log to stderr since stdout is used for LSP communication
	logger := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))

	return &Server{
		reader:    bufio.NewReader(os.Stdin),
		writer:    os.Stdout,
		documents: NewDocumentStore(),
		logger:    logger,
	}
}

// Run starts the LSP server and processes messages until exit.
func (s *Server) Run() error {
	s.logger.Info("givego LSP server starting")

	for {
		msg, err := s.readMessage()
		if err != nil {
			if err == io.EOF {
				s.logger.Info("client disconnected")
				return nil
			}

			s.logger.Error("failed to read message", "error", err)

			return err
		}

		if err := s.handleMessage(msg); err != nil {
			s.logger.Error("failed to handle message", "error", err)
			// Continue processing, don't exit on handler errors
		}

		if s.shutdown {
			s.logger.Info("shutdown complete")
			return nil
		}
	}
}

// readMessage reads a single LSP message from the input.
func (s *Server) readMessage() ([]byte, error) {
	// Read headers
	var contentLength int

	for {
		line, err := s.reader.ReadString('\n')
		if err != nil {
			return nil, err
		}

		line = strings.TrimSpace(line)
		if line == "" {
			// Empty line marks end of headers
			break
		}

		if after, ok := strings.CutPrefix(line, "Content-Length:"); ok {
			lengthStr := strings.TrimSpace(after)

			contentLength, err = strconv.Atoi(lengthStr)
			if err != nil {
				return nil, fmt.Errorf("invalid Content-Length: %w", err)
			}
		}
	}

	if contentLength == 0 {
		return nil, fmt.Errorf("missing Content-Length header")
	}

	// Read content
	content := make([]byte, contentLength)

	_, err := io.ReadFull(s.reader, content)
	if err != nil {
		return nil, err
	}

	return content, nil
}

// writeMessage writes an LSP message to the output.
func (s *Server) writeMessage(content []byte) error {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()

	header := fmt.Sprintf("Content-Length: %d\r\n\r\n", len(content))
	if _, err := s.writer.Write([]byte(header)); err != nil {
		return err
	}

	if _, err := s.writer.Write(content); err != nil {
		return err
	}

	return nil
}

// sendResponse sends a JSON-RPC response.
func (s *Server) sendResponse(id any, result any, respErr *ResponseError) error {
	resp := Response{
		JSONRPC: "2.0",
		ID:      id,
		Result:  result,
		Error:   respErr,
	}

	content, err := json.Marshal(resp)
	if err != nil {
		return err
	}

	return s.writeMessage(content)
}

// sendNotification sends a JSON-RPC notification.
func (s *Server) sendNotification(method string, params any) error {
	req := Request{
		JSONRPC: "2.0",
		Method:  method,
		Params:  params,
	}

	content, err := json.Marshal(req)
	if err != nil {
		return err
	}

	return s.writeMessage(content)
}

// handleMessage dispatches a message to the appropriate handler.
func (s *Server) handleMessage(msg []byte) error {
	var req Request
	if err := json.Unmarshal(msg, &req); err != nil {
		return s.sendResponse(nil, nil, &ResponseError{
			Code:    ParseError,
			Message: "failed to parse request",
		})
	}

	s.logger.Debug("received message", "method", req.Method, "id", req.ID)

	// Check initialization state
	if !s.initialized && req.Method != "initialize" && req.Method != "exit" {
		if req.ID != nil {
			return s.sendResponse(req.ID, nil, &ResponseError{
				Code:    ServerNotInitialized,
				Message: "server not initialized",
			})
		}

		return nil
	}

	// Dispatch to handler
	switch req.Method {
	case "initialize":
		return s.handleInitialize(req)
	case "initialized":
		return s.handleInitialized(req)
	case "shutdown":
		return s.handleShutdown(req)
	case "exit":
		return s.handleExit(req)
	case "textDocument/didOpen":
		return s.handleDidOpen(req)
	case "textDocument/didChange":
		return s.handleDidChange(req)
	case "textDocument/didClose":
		return s.handleDidClose(req)
	case "textDocument/formatting":
		return s.handleFormatting(req)
	case "textDocument/hover":
		return s.handleHover(req)
	case "textDocument/completion":
		return s.handleCompletion(req)
	default:
		// Unknown method
		if req.ID != nil {
			return s.sendResponse(req.ID, nil, &ResponseError{
				Code:    MethodNotFound,
				Message: fmt.Sprintf("method not found: %s", req.Method),
			})
		}

		return nil // Ignore unknown notifications
	}
}

// handleInitialize handles the initialize request.
func (s *Server) handleInitialize(req Request) error {
	result := InitializeResult{
		Capabilities: ServerCapabilities{
			TextDocumentSync: &TextDocumentSyncOptions{
				OpenClose: true,
				Change:    SyncFull,
			},
			CompletionProvider: &CompletionOptions{
				TriggerCharacters: []string{"|", ":", " "},
			},
			HoverProvider:              true,
			DocumentFormattingProvider: true,
		},
		ServerInfo: &ServerInfo{
			Name:    "givego-lsp",
			Version: "0.1.0",
		},
	}

	s.initialized = true
	s.logger.Info("initialized")

	return s.sendResponse(req.ID, result, nil)
}

// handleInitialized handles the initialized notification.
func (s *Server) handleInitialized(_ Request) error {
	s.logger.Info("client initialized")
	return nil
}

// handleShutdown handles the shutdown request.
func (s *Server) handleShutdown(req Request) error {
	s.logger.Info("shutdown requested")
	return s.sendResponse(req.ID, nil, nil)
}

// handleExit handles the exit notification.
func (s *Server) handleExit(_ Request) error {
	s.shutdown = true
	return nil
}

// handleDidOpen handles textDocument/didOpen notification.
func (s *Server) handleDidOpen(req Request) error {
	var params DidOpenTextDocumentParams
	if err := unmarshalParams(req.Params, &params); err != nil {
		s.logger.Error("failed to parse didOpen params", "error", err)
		return nil
	}

	s.documents.Open(params.TextDocument.URI, params.TextDocument.Text, params.TextDocument.Version)
	s.logger.Debug("document opened", "uri", params.TextDocument.URI)

	// Publish diagnostics
	return s.publishDiagnostics(params.TextDocument.URI)
}

// handleDidChange handles textDocument/didChange notification.
func (s *Server) handleDidChange(req Request) error {
	var params DidChangeTextDocumentParams
	if err := unmarshalParams(req.Params, &params); err != nil {
		s.logger.Error("failed to parse didChange params", "error", err)
		return nil
	}

	if len(params.ContentChanges) > 0 {
		// We use full sync, so take the last change which is the full content
		content := params.ContentChanges[len(params.ContentChanges)-1].Text
		s.documents.Update(params.TextDocument.URI, content, params.TextDocument.Version)
		s.logger.Debug("document changed", "uri", params.TextDocument.URI)

		// Publish diagnostics
		return s.publishDiagnostics(params.TextDocument.URI)
	}

	return nil
}

// handleDidClose handles textDocument/didClose notification.
func (s *Server) handleDidClose(req Request) error {
	var params DidCloseTextDocumentParams
	if err := unmarshalParams(req.Params, &params); err != nil {
		s.logger.Error("failed to parse didClose params", "error", err)
		return nil
	}

	s.documents.Close(params.TextDocument.URI)
	s.logger.Debug("document closed", "uri", params.TextDocument.URI)

	// Clear diagnostics
	return s.sendNotification("textDocument/publishDiagnostics", PublishDiagnosticsParams{
		URI:         params.TextDocument.URI,
		Diagnostics: []Diagnostic{},
	})
}

// handleFormatting handles textDocument/formatting request.
func (s *Server) handleFormatting(req Request) error {
	var params DocumentFormattingParams
	if err := unmarshalParams(req.Params, &params); err != nil {
		return s.sendResponse(req.ID, nil, &ResponseError{
			Code:    InvalidParams,
			Message: err.Error(),
		})
	}

	doc, ok := s.documents.Get(params.TextDocument.URI)
	if !ok {
		return s.sendResponse(req.ID, nil, &ResponseError{
			Code:    InvalidParams,
			Message: "document not found",
		})
	}

	edits, err := formatDocument(doc.Content)
	if err != nil {
		// If formatting fails (e.g., syntax error), return empty edits
		return s.sendResponse(req.ID, []TextEdit{}, nil)
	}

	return s.sendResponse(req.ID, edits, nil)
}

// handleHover handles textDocument/hover request.
func (s *Server) handleHover(req Request) error {
	var params TextDocumentPositionParams
	if err := unmarshalParams(req.Params, &params); err != nil {
		return s.sendResponse(req.ID, nil, &ResponseError{
			Code:    InvalidParams,
			Message: err.Error(),
		})
	}

	doc, ok := s.documents.Get(params.TextDocument.URI)
	if !ok {
		return s.sendResponse(req.ID, nil, nil)
	}

	hover := computeHover(doc.Content, params.Position)

	return s.sendResponse(req.ID, hover, nil)
}

// handleCompletion handles textDocument/completion request.
func (s *Server) handleCompletion(req Request) error {
	var params CompletionParams
	if err := unmarshalParams(req.Params, &params); err != nil {
		return s.sendResponse(req.ID, nil, &ResponseError{
			Code:    InvalidParams,
			Message: err.Error(),
		})
	}

	doc, ok := s.documents.Get(params.TextDocument.URI)
	if !ok {
		return s.sendResponse(req.ID, nil, nil)
	}

	items := computeCompletions(doc.Content, params.Position)

	return s.sendResponse(req.ID, items, nil)
}

// publishDiagnostics computes and publishes diagnostics for a document.
func (s *Server) publishDiagnostics(uri string) error {
	doc, ok := s.documents.Get(uri)
	if !ok {
		return nil
	}

	diagnostics := computeDiagnostics(doc.Content)
	version := doc.Version

	return s.sendNotification("textDocument/publishDiagnostics", PublishDiagnosticsParams{
		URI:         uri,
		Version:     &version,
		Diagnostics: diagnostics,
	})
}

// unmarshalParams unmarshals request params into the given struct.
func unmarshalParams(params any, target any) error {
	if params == nil {
		return nil
	}

	data, err := json.Marshal(params)
	if err != nil {
		return err
	}

	return json.Unmarshal(data, target)
}
