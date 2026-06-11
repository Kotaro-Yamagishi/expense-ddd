package handler

import (
	"net/http"

	"github.com/Kotaro-Yamagishi/expense-ddd/internal/infrastructure/repository"
)

type ApprovalRuleHandler struct {
	repo *repository.MySQLApprovalRuleRepository
}

func NewApprovalRuleHandler(repo *repository.MySQLApprovalRuleRepository) *ApprovalRuleHandler {
	return &ApprovalRuleHandler{repo: repo}
}

func (h *ApprovalRuleHandler) HandleList(w http.ResponseWriter, r *http.Request) error {
	rules, err := h.repo.FindAll(r.Context())
	if err != nil {
		return err
	}
	WriteSuccess(w, http.StatusOK, rules)
	return nil
}

type createApprovalRuleRequest struct {
	TenantID      string   `json:"tenant_id"`
	MinAmount     int64    `json:"min_amount"`
	MaxAmount     *int64   `json:"max_amount"`
	RequiredRoles []string `json:"required_roles"`
}

func (h *ApprovalRuleHandler) HandleCreate(w http.ResponseWriter, r *http.Request) error {
	var req createApprovalRuleRequest
	if err := readJSON(r, &req); err != nil {
		return err
	}
	if req.TenantID == "" {
		req.TenantID = "00000000-0000-7000-8000-000000000100"
	}
	id, err := h.repo.Create(r.Context(), req.TenantID, req.MinAmount, req.MaxAmount, req.RequiredRoles)
	if err != nil {
		return err
	}
	WriteSuccess(w, http.StatusCreated, map[string]string{"id": id})
	return nil
}

type updateApprovalRuleRequest struct {
	MinAmount     int64    `json:"min_amount"`
	MaxAmount     *int64   `json:"max_amount"`
	RequiredRoles []string `json:"required_roles"`
}

func (h *ApprovalRuleHandler) HandleUpdate(w http.ResponseWriter, r *http.Request) error {
	id := r.PathValue("id")
	var req updateApprovalRuleRequest
	if err := readJSON(r, &req); err != nil {
		return err
	}
	if err := h.repo.Update(r.Context(), id, req.MinAmount, req.MaxAmount, req.RequiredRoles); err != nil {
		return err
	}
	WriteSuccess(w, http.StatusOK, map[string]string{"status": "updated"})
	return nil
}

func (h *ApprovalRuleHandler) HandleDelete(w http.ResponseWriter, r *http.Request) error {
	id := r.PathValue("id")
	if err := h.repo.Delete(r.Context(), id); err != nil {
		return err
	}
	WriteSuccess(w, http.StatusOK, map[string]string{"status": "deleted"})
	return nil
}
