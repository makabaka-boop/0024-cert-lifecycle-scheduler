package httpapi

import (
	"net/http"
	"strings"
	"time"

	"certlifecycle/internal/domain"
	"certlifecycle/internal/service"
)

func timeParam(r *http.Request, key string) time.Time {
	v := r.URL.Query().Get(key)
	if v == "" {
		return time.Time{}
	}
	t, err := time.Parse(time.RFC3339, v)
	if err != nil {
		return time.Time{}
	}
	return t
}

// --- Renewal policies ---

func (s *Server) handleCreatePolicy(w http.ResponseWriter, r *http.Request) {
	var in service.PolicyInput
	if err := decode(r, &in); err != nil {
		writeError(w, NewError(CodeValidation, "invalid json body", rid(r.Context())))
		return
	}
	p, err := s.svc.CreatePolicy(r.Context(), in, operator(r.Context()), rid(r.Context()))
	if err != nil {
		writeError(w, mapError(err, r))
		return
	}
	writeJSON(w, http.StatusCreated, p)
}

func (s *Server) handleListPolicies(w http.ResponseWriter, r *http.Request) {
	list, err := s.svc.ListPolicies(r.Context())
	if err != nil {
		writeError(w, mapError(err, r))
		return
	}
	if list == nil {
		list = []*domain.RenewalPolicy{}
	}
	writeJSON(w, http.StatusOK, list)
}

func (s *Server) handleUpdatePolicy(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/api/v1/policies/")
	var in service.PolicyInput
	if err := decode(r, &in); err != nil {
		writeError(w, NewError(CodeValidation, "invalid json body", rid(r.Context())))
		return
	}
	p, err := s.svc.UpdatePolicy(r.Context(), id, in, operator(r.Context()), rid(r.Context()))
	if err != nil {
		writeError(w, mapError(err, r))
		return
	}
	writeJSON(w, http.StatusOK, p)
}

func (s *Server) handleDeletePolicy(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/api/v1/policies/")
	if err := s.svc.DeletePolicy(r.Context(), id, operator(r.Context()), rid(r.Context())); err != nil {
		writeError(w, mapError(err, r))
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "deleted"})
}

// --- Certificate import ---

func (s *Server) handleImportCertificate(w http.ResponseWriter, r *http.Request) {
	var in service.ImportInput
	if err := decode(r, &in); err != nil {
		writeError(w, NewError(CodeValidation, "invalid json body", rid(r.Context())))
		return
	}
	cert, err := s.svc.ImportCertificate(r.Context(), in, operator(r.Context()), rid(r.Context()))
	if err != nil {
		writeError(w, mapError(err, r))
		return
	}
	writeJSON(w, http.StatusCreated, cert)
}

// --- Notifications ---

func (s *Server) handleCreateNotification(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimSuffix(strings.TrimPrefix(r.URL.Path, "/api/v1/certificates/"), "/notifications")
	var in struct {
		Recipient string `json:"recipient"`
	}
	if err := decode(r, &in); err != nil {
		writeError(w, NewError(CodeValidation, "invalid json body", rid(r.Context())))
		return
	}
	n, err := s.svc.CreateNotification(r.Context(), id, in.Recipient)
	if err != nil {
		writeError(w, mapError(err, r))
		return
	}
	writeJSON(w, http.StatusCreated, n)
}

// --- Stats ---

func (s *Server) handleStats(w http.ResponseWriter, r *http.Request) {
	stats, err := s.svc.GetStats(r.Context())
	if err != nil {
		writeError(w, mapError(err, r))
		return
	}
	writeJSON(w, http.StatusOK, stats)
}

// --- Audit replay ---

func (s *Server) handleListAudit(w http.ResponseWriter, r *http.Request) {
	in := service.AuditQueryInput{
		EntityType: r.URL.Query().Get("entity_type"),
		EntityID:   r.URL.Query().Get("entity_id"),
		Action:     r.URL.Query().Get("action"),
		From:       timeParam(r, "from"),
		To:         timeParam(r, "to"),
	}
	list, err := s.svc.ListAudit(r.Context(), in, page(r))
	if err != nil {
		writeError(w, mapError(err, r))
		return
	}
	if list == nil {
		list = []*domain.AuditLog{}
	}
	writeJSON(w, http.StatusOK, list)
}

// --- CRL export ---

func (s *Server) handleCRL(w http.ResponseWriter, r *http.Request) {
	crl, err := s.svc.GetCRL(r.Context())
	if err != nil {
		writeError(w, mapError(err, r))
		return
	}
	writeJSON(w, http.StatusOK, crl)
}

// --- API key provisioning ---

type apiKeyReq struct {
	Name     string `json:"name"`
	Operator string `json:"operator"`
}

func (s *Server) handleCreateAPIKey(w http.ResponseWriter, r *http.Request) {
	var in apiKeyReq
	if err := decode(r, &in); err != nil {
		writeError(w, NewError(CodeValidation, "invalid json body", rid(r.Context())))
		return
	}
	k, raw, err := s.svc.ProvisionAPIKey(r.Context(), in.Name, in.Operator)
	if err != nil {
		writeError(w, mapError(err, r))
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"id": k.ID, "name": k.Name, "operator": k.Operator, "key": raw})
}
