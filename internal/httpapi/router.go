package httpapi

import (
	"net/http"
)

// NewRouter wires all routes with middleware.
func NewRouter(s *Server) http.Handler {
	mux := http.NewServeMux()

	auth := newAuthenticator(s.svc.Store())

	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})

	mux.HandleFunc("/api/v1/domains", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodPost:
			auth.requireAuth(s.handleCreateDomain)(w, r)
		case http.MethodGet:
			s.handleListDomains(w, r)
		default:
			writeError(w, NewError(CodeNotFound, "method not allowed", rid(r.Context())))
		}
	})

	mux.HandleFunc("/api/v1/certificates/requests", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeError(w, NewError(CodeNotFound, "method not allowed", rid(r.Context())))
			return
		}
		auth.requireAuth(s.handleSubmitRequest)(w, r)
	})

	mux.HandleFunc("/api/v1/certificates/import", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeError(w, NewError(CodeNotFound, "method not allowed", rid(r.Context())))
			return
		}
		auth.requireAuth(s.handleImportCertificate)(w, r)
	})

	mux.HandleFunc("/api/v1/certificates/expiring", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			writeError(w, NewError(CodeNotFound, "method not allowed", rid(r.Context())))
			return
		}
		s.handleListExpiring(w, r)
	})

	mux.HandleFunc("/api/v1/certificates/crl", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			writeError(w, NewError(CodeNotFound, "method not allowed", rid(r.Context())))
			return
		}
		s.handleCRL(w, r)
	})

	mux.HandleFunc("/api/v1/certificates", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			writeError(w, NewError(CodeNotFound, "method not allowed", rid(r.Context())))
			return
		}
		s.handleListCertificates(w, r)
	})

	mux.HandleFunc("/api/v1/certificates/", func(w http.ResponseWriter, r *http.Request) {
		s.handleCertificateRoute(w, r)
	})

	mux.HandleFunc("/api/v1/policies", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodPost:
			auth.requireAuth(s.handleCreatePolicy)(w, r)
		case http.MethodGet:
			s.handleListPolicies(w, r)
		default:
			writeError(w, NewError(CodeNotFound, "method not allowed", rid(r.Context())))
		}
	})

	mux.HandleFunc("/api/v1/policies/", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodPut:
			auth.requireAuth(s.handleUpdatePolicy)(w, r)
		case http.MethodDelete:
			auth.requireAuth(s.handleDeletePolicy)(w, r)
		default:
			writeError(w, NewError(CodeNotFound, "method not allowed", rid(r.Context())))
		}
	})

	mux.HandleFunc("/api/v1/stats", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			writeError(w, NewError(CodeNotFound, "method not allowed", rid(r.Context())))
			return
		}
		s.handleStats(w, r)
	})

	mux.HandleFunc("/api/v1/audit", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			writeError(w, NewError(CodeNotFound, "method not allowed", rid(r.Context())))
			return
		}
		s.handleListAudit(w, r)
	})

	mux.HandleFunc("/api/v1/api-keys", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeError(w, NewError(CodeNotFound, "method not allowed", rid(r.Context())))
			return
		}
		s.handleCreateAPIKey(w, r)
	})

	return requestIDMiddleware(mux)
}

func (s *Server) handleCertificateRoute(w http.ResponseWriter, r *http.Request) {
	auth := newAuthenticator(s.svc.Store())
	path := r.URL.Path
	switch {
	case hasSuffix(path, "/events") && r.Method == http.MethodGet:
		s.handleListEvents(w, r)
	case hasSuffix(path, "/renewal-plan") && r.Method == http.MethodGet:
		s.handleGetRenewalPlan(w, r)
	case hasSuffix(path, "/notifications") && r.Method == http.MethodPost:
		auth.requireAuth(s.handleCreateNotification)(w, r)
	case hasSuffix(path, "/revoke") && r.Method == http.MethodPost:
		auth.requireAuth(s.handleRevoke)(w, r)
	case r.Method == http.MethodGet:
		s.handleGetCertificate(w, r)
	default:
		writeError(w, NewError(CodeNotFound, "not found", rid(r.Context())))
	}
}

func hasSuffix(path, suffix string) bool {
	return len(path) >= len(suffix) && path[len(path)-len(suffix):] == suffix
}
