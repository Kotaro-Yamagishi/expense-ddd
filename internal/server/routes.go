package server

import (
	"log/slog"
	"net/http"

	"github.com/Kotaro-Yamagishi/expense-ddd/internal/interface/handler"
)

func RegisterRoutes(mux *http.ServeMux, invoiceHandler *handler.InvoiceHandler, memberHandler *handler.MemberHandler, approvalRuleHandler *handler.ApprovalRuleHandler, logger *slog.Logger) {
	wrap := func(h handler.AppHandlerFunc) http.HandlerFunc {
		return handler.ErrorMiddleware(h, logger)
	}

	// 請求書（読み取り）
	mux.HandleFunc("GET /invoices", wrap(invoiceHandler.HandleList))
	mux.HandleFunc("GET /invoices/{id}", wrap(invoiceHandler.HandleGetByID))

	// 請求書
	mux.HandleFunc("POST /invoices", wrap(invoiceHandler.HandleReceive))
	mux.HandleFunc("POST /invoices/{id}/submit", wrap(invoiceHandler.HandleSubmit))
	mux.HandleFunc("POST /invoices/{id}/approve", wrap(invoiceHandler.HandleApprove))
	mux.HandleFunc("POST /invoices/{id}/reject", wrap(invoiceHandler.HandleReject))

	// 仕訳
	mux.HandleFunc("POST /journals/{id}/confirm", wrap(invoiceHandler.HandleConfirmJournal))

	// 振込
	mux.HandleFunc("POST /transfers", wrap(invoiceHandler.HandleGenerateTransfer))
	mux.HandleFunc("POST /transfers/{id}/complete", wrap(invoiceHandler.HandleCompleteTransfer))

	// メンバー
	mux.HandleFunc("POST /members", wrap(memberHandler.HandleCreate))
	mux.HandleFunc("GET /members", wrap(memberHandler.HandleList))

	// 承認ルール
	mux.HandleFunc("GET /approval-rules", wrap(approvalRuleHandler.HandleList))
	mux.HandleFunc("POST /approval-rules", wrap(approvalRuleHandler.HandleCreate))
	mux.HandleFunc("PUT /approval-rules/{id}", wrap(approvalRuleHandler.HandleUpdate))
	mux.HandleFunc("DELETE /approval-rules/{id}", wrap(approvalRuleHandler.HandleDelete))

	// ヘルスチェック
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status":"ok"}`)) //nolint:errcheck
	})
}
