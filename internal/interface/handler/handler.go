package handler

import (
	"encoding/json"
	"log/slog"
	"net/http"

	"github.com/Kotaro-Yamagishi/expense-ddd/internal/apperrors"
)

// AppHandlerFunc はエラーを返せるハンドラ関数型
type AppHandlerFunc func(w http.ResponseWriter, r *http.Request) error

// ErrorMiddleware はハンドラのエラーを HTTP レスポンスに変換する
func ErrorMiddleware(h AppHandlerFunc, logger *slog.Logger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := h(w, r); err != nil {
			if appErr, ok := err.(*apperrors.AppError); ok {
				writeJSON(w, appErr.StatusCode, map[string]string{"error": appErr.Message})
			} else {
				logger.Error("unhandled error", "error", err, "path", r.URL.Path)
				writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			}
		}
	}
}

func readJSON(r *http.Request, v interface{}) error {
	if err := json.NewDecoder(r.Body).Decode(v); err != nil {
		return apperrors.BadRequest("リクエストボディの解析に失敗しました")
	}
	return nil
}

func writeJSON(w http.ResponseWriter, status int, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v) //nolint:errcheck
}

func WriteSuccess(w http.ResponseWriter, status int, v interface{}) {
	writeJSON(w, status, v)
}
