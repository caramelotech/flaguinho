package errorutils

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"github.com/caramelotech/flaguinho/internal/ctxlog"
)

// WriteHTTP responde com o status do erro. Erros sem status próprio viram 500 e
// o detalhe vai só para o log, nunca para o cliente.
func WriteHTTP(w http.ResponseWriter, r *http.Request, err error) {
	var tooLarge *http.MaxBytesError
	if errors.As(err, &tooLarge) {
		http.Error(w, "request body too large", http.StatusRequestEntityTooLarge)
		return
	}

	var known interface {
		error
		GetStatusCode() int
	}
	if errors.As(err, &known) {
		http.Error(w, known.Error(), known.GetStatusCode())
		return
	}

	ctxlog.GetLogger(r.Context()).Error("request failed", "error", err)
	http.Error(w, "internal server error", http.StatusInternalServerError)
}

// WriteJSON responde com o status e um corpo já serializado em JSON. Toda
// resposta JSON passa por aqui: é o único lugar que define o Content-Type.
func WriteJSON(w http.ResponseWriter, status int, body []byte) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	w.Write(body)
}

// DecodeJSON lê o body em v e devolve um erro pronto para WriteHTTP.
func DecodeJSON(r *http.Request, v any) error {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			return err
		}
		return NewValidationError("error reading request body")
	}
	if err := json.Unmarshal(body, v); err != nil {
		return NewValidationError("invalid JSON body")
	}
	return nil
}
