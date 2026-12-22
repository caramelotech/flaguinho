// Exemplo de uso do SDK de feature flags. Veja examples/README.md.
package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/caramelotech/flaguinho/sdk/featureflag"
)

func main() {
	flags := featureflag.NewFeatureFlagSDK("http://localhost:3000", "checkout").
		WithToken("sdk"). // SDK_CLIENT_AT
		WithEventualConsistency(5 * time.Second)

	// Listenner bloqueia enquanto atualiza o cache, por isso roda em uma goroutine.
	go func() {
		if _, err := flags.Listenner(context.Background()); err != nil {
			log.Printf("flags sem atualização, usando os valores padrão: %v", err)
		}
	}()

	http.HandleFunc("GET /checkout", func(w http.ResponseWriter, r *http.Request) {
		user := r.URL.Query().Get("user")

		// O mesmo usuário recebe sempre o mesmo resultado. Sem a flag no cache, vale o padrão.
		if flags.GetFeatureFlag("checkout_v2", user).WithDefault(false) {
			fmt.Fprintln(w, "checkout novo")
			return
		}
		fmt.Fprintln(w, "checkout atual")
	})

	log.Println("exemplo em http://localhost:8080/checkout?user=ana")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
