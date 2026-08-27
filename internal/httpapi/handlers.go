package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"certlifecycle/internal/domain"
	"certlifecycle/internal/repository"
	"certlifecycle/internal/service"
)

// Server holds dependencies for HTTP handlers.
type Server struct {
	svc *service.Service
}

// NewServer builds a Server.
func NewServer(svc *service.Service) *Server {
	return &Server{svc: svc}
}

func decode(r *http.Request, v any) error {
	defer r.Body.Close()
	return json.NewDecoder(r.Body).Decode(v)
}

func page(r *http.Request) repository.Page {
	p := repository.Page{Page: 1, PageSize: 20}
	if n, err := strconv.Atoi(r.URL.Query().Get("page")); err == nil && n > 0 {
		p.Page = n
	}
	if n, err := strconv.Atoi(r.URL.Query().Get("page_size")); err == nil && n > 0 {
		p.PageSize = n
	}
	return p
}

// mapError converts service errors to API errors.
func mapError(err error, r *http.Request) *APIError {
	rid := rid(r.Context())
	switch {
	case errors.Is(err, service.ErrNotFound), errors.Is(err, repository.ErrNotFound):
		return NewError(CodeNotFound, "resource not found", rid)
	case errors.Is(err, service.ErrConflict), errors.Is(err, repository.ErrConflict):
		return NewError(CodeConflict, "conflict", rid)
	case errors.Is(err, service.ErrInvalidState):
		return NewError(CodeInvalidState, "invalid state", rid)
	case errors.Is(err, service.ErrAlreadyExists):
		return NewError(CodeConflict, "already exists", rid)
	case errors.Is(err, service.ErrInvalidInput):
		return NewError(CodeValidation, err.Error(), rid)
	default:
		// Validation package errors carry meaningful messages.
		if strings.HasPrefix(err.Error(), "domain name") ||
			strings.HasPrefix(err.Error(), "SAN") ||
			strings.HasPrefix(err.Error(), "validity") ||
			strings.HasPrefix(err.Error(), "csr") ||
			strings.HasPrefix(err.Error(), "common_name") {
			return NewError(CodeValidation, err.Error(), rid)
		}
		return NewError(CodeInternal, "internal error", rid)
	}
}

// --- Domains ---

type createDomainReq struct {
	Name        string `json:"name"`
	OwnerTeam   string `json:"owner_team"`
	Description string `json:"description"`
}

func (s *Server) handleCreateDomain(w http.ResponseWriter, r *http.Request) {
	var in createDomainReq
	if err := decode(r, &in); err != nil {
		writeError(w, NewError(CodeValidation, "invalid json body", rid(r.Context())))
		return
	}
	d, err := s.svc.CreateDomain(r.Context(), in.Name, in.OwnerTeam, in.Description, operator(r.Context()), rid(r.Context()))
	if err != nil {
		writeError(w, mapError(err, r))
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"id": d.ID, "name": d.Name, "owner_team": d.OwnerTeam})
}

func (s *Server) handleListDomains(w http.ResponseWriter, r *http.Request) {
	list, err := s.svc.ListDomains(r.Context(), page(r))
	if err != nil {
		writeError(w, mapError(err, r))
		return
	}
	if list == nil {
		list = []*domain.Domain{}
	}
	writeJSON(w, http.StatusOK, list)
}

// --- Certificate requests ---

func (s *Server) handleSubmitRequest(w http.ResponseWriter, r *http.Request) {
	var in service.SubmitRequestInput
	if err := decode(r, &in); err != nil {
		writeError(w, NewError(CodeValidation, "invalid json body", rid(r.Context())))
		return
	}
	cert, err := s.svc.SubmitRequest(r.Context(), in, operator(r.Context()), rid(r.Context()))
	if err != nil {
		writeError(w, mapError(err, r))
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"request_id": cert.RequestID, "status": string(cert.Status)})
}

// --- Certificates ---

func (s *Server) handleListCertificates(w http.ResponseWriter, r *http.Request) {
	status := domain.CertStatus(r.URL.Query().Get("status"))
	domainID := r.URL.Query().Get("domain_id")
	list, err := s.svc.ListCertificates(r.Context(), status, domainID, page(r))
	if err != nil {
		writeError(w, mapError(err, r))
		return
	}
	if list == nil {
		list = []*domain.Certificate{}
	}
	writeJSON(w, http.StatusOK, list)
}

func (s *Server) handleGetCertificate(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/api/v1/certificates/")
	if id == "" {
		writeError(w, NewError(CodeValidation, "missing certificate id", rid(r.Context())))
		return
	}
	cert, err := s.svc.GetCertificate(r.Context(), id)
	if err != nil {
		writeError(w, mapError(err, r))
		return
	}
	writeJSON(w, http.StatusOK, cert)
}

func (s *Server) handleListExpiring(w http.ResponseWriter, r *http.Request) {
	days := 30
	if n, err := strconv.Atoi(r.URL.Query().Get("days")); err == nil && n > 0 {
		days = n
	}
	list, err := s.svc.ListExpiring(r.Context(), days)
	if err != nil {
		writeError(w, mapError(err, r))
		return
	}
	if list == nil {
		list = []*domain.Certificate{}
	}
	writeJSON(w, http.StatusOK, list)
}

// --- Renewal plans ---

func (s *Server) handleGetRenewalPlan(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimSuffix(strings.TrimPrefix(r.URL.Path, "/api/v1/certificates/"), "/renewal-plan")
	rp, err := s.svc.GetRenewalPlan(r.Context(), id)
	if err != nil {
		writeError(w, mapError(err, r))
		return
	}
	writeJSON(w, http.StatusOK, rp)
}

// --- Revoke ---

type revokeReq struct {
	Reason   string `json:"reason"`
	Operator string `json:"operator"`
}

func (s *Server) handleRevoke(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimSuffix(strings.TrimPrefix(r.URL.Path, "/api/v1/certificates/"), "/revoke")
	var in revokeReq
	if err := decode(r, &in); err != nil {
		writeError(w, NewError(CodeValidation, "invalid json body", rid(r.Context())))
		return
	}
	cert, err := s.svc.RevokeCertificate(r.Context(), id, service.RevokeInput{Reason: in.Reason, Operator: in.Operator}, rid(r.Context()))
	if err != nil {
		writeError(w, mapError(err, r))
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"id": cert.ID, "status": string(cert.Status)})
}

// --- Events ---

func (s *Server) handleListEvents(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimSuffix(strings.TrimPrefix(r.URL.Path, "/api/v1/certificates/"), "/events")
	events, err := s.svc.ListEvents(r.Context(), id, page(r))
	if err != nil {
		writeError(w, mapError(err, r))
		return
	}
	if events == nil {
		events = []*domain.LifecycleEvent{}
	}
	writeJSON(w, http.StatusOK, events)
}
