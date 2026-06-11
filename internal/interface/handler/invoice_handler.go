package handler

import (
	"net/http"
	"time"

	"github.com/Kotaro-Yamagishi/expense-ddd/internal/application/command"
	"github.com/Kotaro-Yamagishi/expense-ddd/internal/application/query"
)

type InvoiceHandler struct {
	receiveUC          *command.ReceiveInvoiceUsecase
	submitUC           *command.SubmitInvoiceUsecase
	approveUC          *command.ApproveInvoiceUsecase
	rejectUC           *command.RejectInvoiceUsecase
	confirmJournalUC   *command.ConfirmJournalUsecase
	generateTransferUC *command.GenerateTransferUsecase
	completeTransferUC *command.CompleteTransferUsecase
	listInvoicesUC     *query.ListInvoicesUsecase
	getInvoiceDetailUC *query.GetInvoiceDetailUsecase
}

func NewInvoiceHandler(
	receiveUC *command.ReceiveInvoiceUsecase,
	submitUC *command.SubmitInvoiceUsecase,
	approveUC *command.ApproveInvoiceUsecase,
	rejectUC *command.RejectInvoiceUsecase,
	confirmJournalUC *command.ConfirmJournalUsecase,
	generateTransferUC *command.GenerateTransferUsecase,
	completeTransferUC *command.CompleteTransferUsecase,
	listInvoicesUC *query.ListInvoicesUsecase,
	getInvoiceDetailUC *query.GetInvoiceDetailUsecase,
) *InvoiceHandler {
	return &InvoiceHandler{
		receiveUC:          receiveUC,
		submitUC:           submitUC,
		approveUC:          approveUC,
		rejectUC:           rejectUC,
		confirmJournalUC:   confirmJournalUC,
		generateTransferUC: generateTransferUC,
		completeTransferUC: completeTransferUC,
		listInvoicesUC:     listInvoicesUC,
		getInvoiceDetailUC: getInvoiceDetailUC,
	}
}

type receiveInvoiceRequest struct {
	UploadedBy         string                      `json:"uploaded_by"`
	VendorName         string                      `json:"vendor_name"`
	InvoiceNumber      string                      `json:"invoice_number"`
	DueDate            string                      `json:"due_date"`
	Lines              []receiveInvoiceLineRequest `json:"lines"`
	RegistrationNumber *string                     `json:"registration_number"`
}

type receiveInvoiceLineRequest struct {
	Description        string `json:"description"`
	TaxRate            int    `json:"tax_rate"`
	AmountExcludingTax int64  `json:"amount_excluding_tax"`
	TaxAmount          int64  `json:"tax_amount"`
	Currency           string `json:"currency"`
}

func (h *InvoiceHandler) HandleReceive(w http.ResponseWriter, r *http.Request) error {
	var req receiveInvoiceRequest
	if err := readJSON(r, &req); err != nil {
		return err
	}

	dueDate, err := time.Parse("2006-01-02", req.DueDate)
	if err != nil {
		return err
	}

	var lines []command.InvoiceLineInput
	for _, l := range req.Lines {
		lines = append(lines, command.InvoiceLineInput{
			Description:        l.Description,
			TaxRate:            l.TaxRate,
			AmountExcludingTax: l.AmountExcludingTax,
			TaxAmount:          l.TaxAmount,
			Currency:           l.Currency,
		})
	}

	invoiceID, err := h.receiveUC.Execute(r.Context(), command.ReceiveInvoiceInput{
		UploadedBy:         req.UploadedBy,
		VendorName:         req.VendorName,
		InvoiceNumber:      req.InvoiceNumber,
		DueDate:            dueDate,
		Lines:              lines,
		RegistrationNumber: req.RegistrationNumber,
	})
	if err != nil {
		return err
	}

	WriteSuccess(w, http.StatusCreated, map[string]string{"invoice_id": invoiceID})
	return nil
}

func (h *InvoiceHandler) HandleSubmit(w http.ResponseWriter, r *http.Request) error {
	invoiceID := r.PathValue("id")
	if err := h.submitUC.Execute(r.Context(), invoiceID); err != nil {
		return err
	}
	WriteSuccess(w, http.StatusOK, map[string]string{"status": "submitted"})
	return nil
}

type approveRequest struct {
	ApproverID string `json:"approver_id"`
	Role       string `json:"role"`
}

func (h *InvoiceHandler) HandleApprove(w http.ResponseWriter, r *http.Request) error {
	invoiceID := r.PathValue("id")
	var req approveRequest
	if err := readJSON(r, &req); err != nil {
		return err
	}
	if err := h.approveUC.Execute(r.Context(), invoiceID, req.ApproverID, req.Role); err != nil {
		return err
	}
	WriteSuccess(w, http.StatusOK, map[string]string{"status": "approved"})
	return nil
}

type rejectRequest struct {
	RejectedBy string `json:"rejected_by"`
	Reason     string `json:"reason"`
}

func (h *InvoiceHandler) HandleReject(w http.ResponseWriter, r *http.Request) error {
	invoiceID := r.PathValue("id")
	var req rejectRequest
	if err := readJSON(r, &req); err != nil {
		return err
	}
	if err := h.rejectUC.Execute(r.Context(), invoiceID, req.RejectedBy, req.Reason); err != nil {
		return err
	}
	WriteSuccess(w, http.StatusOK, map[string]string{"status": "rejected"})
	return nil
}

func (h *InvoiceHandler) HandleConfirmJournal(w http.ResponseWriter, r *http.Request) error {
	journalID := r.PathValue("id")
	if err := h.confirmJournalUC.Execute(r.Context(), journalID); err != nil {
		return err
	}
	WriteSuccess(w, http.StatusOK, map[string]string{"status": "confirmed"})
	return nil
}

type generateTransferRequest struct {
	InvoiceID     string `json:"invoice_id"`
	BankName      string `json:"bank_name"`
	BranchName    string `json:"branch_name"`
	AccountNumber string `json:"account_number"`
	AccountHolder string `json:"account_holder"`
	ScheduledDate string `json:"scheduled_date"`
}

func (h *InvoiceHandler) HandleGenerateTransfer(w http.ResponseWriter, r *http.Request) error {
	var req generateTransferRequest
	if err := readJSON(r, &req); err != nil {
		return err
	}

	scheduledDate, err := time.Parse("2006-01-02", req.ScheduledDate)
	if err != nil {
		return err
	}

	transferID, err := h.generateTransferUC.Execute(r.Context(), command.GenerateTransferInput{
		InvoiceID:     req.InvoiceID,
		BankName:      req.BankName,
		BranchName:    req.BranchName,
		AccountNumber: req.AccountNumber,
		AccountHolder: req.AccountHolder,
		ScheduledDate: scheduledDate,
	})
	if err != nil {
		return err
	}

	WriteSuccess(w, http.StatusCreated, map[string]string{"transfer_id": transferID})
	return nil
}

func (h *InvoiceHandler) HandleCompleteTransfer(w http.ResponseWriter, r *http.Request) error {
	transferID := r.PathValue("id")
	if err := h.completeTransferUC.Execute(r.Context(), transferID); err != nil {
		return err
	}
	WriteSuccess(w, http.StatusOK, map[string]string{"status": "completed"})
	return nil
}

func (h *InvoiceHandler) HandleList(w http.ResponseWriter, r *http.Request) error {
	rows, err := h.listInvoicesUC.Execute(r.Context())
	if err != nil {
		return err
	}
	WriteSuccess(w, http.StatusOK, rows)
	return nil
}

func (h *InvoiceHandler) HandleGetByID(w http.ResponseWriter, r *http.Request) error {
	id := r.PathValue("id")
	detail, err := h.getInvoiceDetailUC.Execute(r.Context(), id)
	if err != nil {
		return err
	}
	WriteSuccess(w, http.StatusOK, detail)
	return nil
}
