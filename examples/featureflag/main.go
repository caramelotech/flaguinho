package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/caramelotech/flaguinho/sdk/featureflag"
)

const sdkClientToken = "sdk"

func main() {
	flags := featureflag.NewFeatureFlagSDK("http://localhost:3000", "checkout").
		WithToken(sdkClientToken).
		WithEventualConsistency(5 * time.Second)

	go func() {
		if err := flags.Listen(context.Background()); err != nil {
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
