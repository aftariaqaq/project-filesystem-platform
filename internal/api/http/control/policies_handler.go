package control

import (
	"net/http"
	"strings"

	controlpolicies "github.com/minghao/project-filesystem-platform/internal/control/policies"
)

type PoliciesHandler struct {
	policies controlpolicies.Service
}

func NewPoliciesHandler(policies controlpolicies.Service) PoliciesHandler {
	return PoliciesHandler{policies: policies}
}

func (h PoliciesHandler) HandleCurrentPolicyVersion(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	if len(parts) != 4 || parts[0] != "projects" || parts[2] != "policy-version" || parts[3] != "current" {
		http.NotFound(w, r)
		return
	}

	result, err := h.policies.GetCurrent(r.Context(), parts[1])
	if err != nil {
		writeProjectError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, result)
}