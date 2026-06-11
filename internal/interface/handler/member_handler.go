package handler

import (
	"net/http"

	"github.com/Kotaro-Yamagishi/expense-ddd/internal/application/query"
)

type MemberHandler struct {
	createMemberUC *query.CreateMemberUsecase
	listMembersUC  *query.ListMembersUsecase
}

func NewMemberHandler(createUC *query.CreateMemberUsecase, listUC *query.ListMembersUsecase) *MemberHandler {
	return &MemberHandler{createMemberUC: createUC, listMembersUC: listUC}
}

type createMemberRequest struct {
	Name           string `json:"name"`
	Email          string `json:"email"`
	Role           string `json:"role"`
	OrganizationID string `json:"organization_id"`
}

func (h *MemberHandler) HandleCreate(w http.ResponseWriter, r *http.Request) error {
	var req createMemberRequest
	if err := readJSON(r, &req); err != nil {
		return err
	}
	memberID, err := h.createMemberUC.Execute(r.Context(), req.OrganizationID, req.Name, req.Email, req.Role)
	if err != nil {
		return err
	}
	WriteSuccess(w, http.StatusCreated, map[string]string{"member_id": memberID})
	return nil
}

func (h *MemberHandler) HandleList(w http.ResponseWriter, r *http.Request) error {
	rows, err := h.listMembersUC.Execute(r.Context())
	if err != nil {
		return err
	}
	WriteSuccess(w, http.StatusOK, rows)
	return nil
}
