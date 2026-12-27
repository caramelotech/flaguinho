package middlewares

import "net/http"

// JSON define o tipo de conteúdo para handlers que respondem em JSON.
// Deve ser aplicado após autenticação e autorização; http.Error continua
// definindo seu próprio tipo de conteúdo para respostas de erro em texto.
func JSON(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		h.ServeHTTP(w, r)
	}
}
