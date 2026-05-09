package dns

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
)

type Server struct {
	manager *Manager
	logger  *log.Logger
}

func NewHTTPServer(manager *Manager, logger *log.Logger) *Server {
	return &Server{manager: manager, logger: logger}
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/dns", s.handleDNS)
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("ok"))
	})
	return mux
}

type dnsRequest struct {
	Server string `json:"server"`
}

type errorResponse struct {
	Error string `json:"error"`
}

func (s *Server) handleDNS(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	switch r.Method {
	case http.MethodGet:
		servers, err := s.manager.List()
		if err != nil {
			s.logger.Printf("list failed: %v", err)
			writeErr(w, http.StatusInternalServerError, "internal error")
			return
		}
		json.NewEncoder(w).Encode(map[string][]string{"servers": servers})
	case http.MethodPost:
		var req dnsRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeErr(w, http.StatusBadRequest, "invalid json")
			return
		}
		if err := s.manager.Add(req.Server); err != nil {
			handleManagerErr(w, err)
			return
		}
		w.WriteHeader(http.StatusCreated)
	case http.MethodDelete:
		var req dnsRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeErr(w, http.StatusBadRequest, "invalid json")
			return
		}
		if err := s.manager.Delete(req.Server); err != nil {
			handleManagerErr(w, err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	default:
		writeErr(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

func handleManagerErr(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrInvalidIP):
		writeErr(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, ErrAlreadyExists):
		writeErr(w, http.StatusConflict, err.Error())
	case errors.Is(err, ErrNotFound):
		writeErr(w, http.StatusNotFound, err.Error())
	default:
		writeErr(w, http.StatusInternalServerError, "internal error")
	}
}

func writeErr(w http.ResponseWriter, code int, msg string) {
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(errorResponse{Error: msg})
}
