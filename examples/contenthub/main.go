// Exemplo de uso do SDK do Content Hub. Veja examples/README.md.
package main

import (
	"context"
	"log"
	"net/http"
	"time"

	"github.com/caramelotech/flaguinho/sdk/contenthub"
)

func main() {
	hub := contenthub.NewContenthubSDK("http://localhost:3000").
		WithToken("sdk"). // SDK_CLIENT_AT
		WithEventualConsistency(5 * time.Second)

	// Listenner bloqueia enquanto atualiza o cache, por isso roda em uma goroutine.
	go func() {
		if _, err := hub.Listenner(context.Background()); err != nil {
			log.Printf("conteúdos sem atualização: %v", err)
		}
	}()

	http.HandleFunc("GET /banner", func(w http.ResponseWriter, r *http.Request) {
		// Com sessão, responde a session_strategy. Sem sessão, sorteia pelos pesos.
		var session []string
		if id := r.URL.Query().Get("session"); id != "" {
			session = append(session, id)
		}

		banner, err := hub.Content("homepage_banner", session...).Err()
		if err != nil {
			http.Error(w, err.Error(), http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write(banner)
	})

	log.Println("exemplo em http://localhost:8080/banner?session=cliente-vip")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
