package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/caramelotech/flaguinho/sdk/featureflag"
)

const sdkClientToken = "sdk-checkout"

func main() {
	flags := featureflag.NewFeatureFlagSDK("http://localhost:3000", "checkout").
		WithToken(sdkClientToken).
		WithEventualConsistency(5 * time.Second)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go func() {
		if err := flags.Listen(ctx); err != nil {
			log.Printf("flags sem atualização, usando os valores padrão: %v", err)
		}
	}()

	http.HandleFunc("GET /checkout", func(w http.ResponseWriter, r *http.Request) {
		user := r.URL.Query().Get("user")

		fg := flags.GetFeatureFlag("checkout_v2", user)
		log.Printf("[*] FlagResponse::%t", fg.Val())
		// O mesmo usuário recebe sempre o mesmo resultado. Sem a flag no cache, vale o padrão.
		if fg.WithDefault(false) {
			fmt.Fprintln(w, "checkout novo")
			return
		}
		fmt.Fprintln(w, "checkout atual")
	})

	server := &http.Server{Addr: ":8080"}
	go func() {
		log.Println("exemplo em http://localhost:8080/checkout?user=ana")
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal(err)
		}
	}()

	<-ctx.Done()
	_ = server.Shutdown(context.Background())

	closeCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := flags.Close(closeCtx); err != nil {
		log.Printf("métricas sem envio no encerramento: %v", err)
	}
}
