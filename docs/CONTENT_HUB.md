
## Content Hub

> **Modelo CP (strong consistency).** Diferente do Feature Flag, o Content Hub
> **não** é escopado por `project`, e a API serve sempre o valor mais recente.
> **O SDK Go é a exceção:** ele lê de um cache atualizado por polling, com
> consistência eventual. Quando precisar do valor mais recente, chame
> `GET /contenthub/sdk/{key}`.
>
> O header `Authorization` recebe o valor cru do token: `SERVICE_CLIENT_AT` em todas
> as rotas; `SDK_CLIENT_AT` só na listagem e em `/contenthub/sdk/{key}`.

### Rotas

| Método & Path | Descrição | Chave lida de |
|---|---|---|
| `PATCH /contenthub` | Cria/atualiza um conteúdo | body (`key`) |
| `GET /contenthubs` | Lista todos os conteúdos | — |
| `GET /contenthub/{key}` | Busca um conteúdo | path `{key}` |
| `GET /contenthub/sdk/{key}` | Leitura via SDK | path `{key}` |
| `DELETE /contenthub/{key}` | Remove um conteúdo | path `{key}` |

> - A lista fica em `/contenthub`**s** (plural), não `/contenthub`.
> - `GET` e `DELETE /contenthub/{key}` ainda aceitam o formato antigo, com a chave
>   em `?key=`. Se presente, ele tem prioridade sobre o path.

### Creating a Content Hub

```sh
curl -X PATCH http://localhost:3000/contenthub \
  -H "Authorization: service" \
  -H "Content-Type: application/json" \
  -d '{
  "key": "homepage_banner",
  "value": "enabled",
  "description": "Main homepage banner with weighted distribution",
  "active": true,
  "created_at": "2024-01-15T10:30:00Z",
  "session_strategy": [
    {
      "session_id": "session-primers-123",
      "response": {
        "id": "promo-black-friday",
        "title": "Black Friday - Primers 50% OFF",
        "content": "Take advantage of our Black Friday deals!",
        "imageUrl": "https://example.com/images/black-friday.jpg",
        "ctaText": "Shop Now",
        "ctaUrl": "https://example.com/promo/black-friday",
        "backgroundColor": "#000000",
        "textColor": "#FFD700"
      }
    },
    {
      "session_id": "session-xyz-789",
      "response": {
        "id": "promo-black-friday",
        "title": "Black Friday - 10% OFF",
        "content": "Take advantage of our Black Friday deals!",
        "imageUrl": "https://example.com/images/black-friday.jpg",
        "ctaText": "Shop Now",
        "ctaUrl": "https://example.com/promo/black-friday",
        "backgroundColor": "#000000",
        "textColor": "#333333"
      }
    },
    {
      "session_id": "default",
      "response": {
        "id": "promo-black-friday",
        "title": "Stay tuned for promotions",
        "content": "Don't miss out on our Black Friday deals!",
        "imageUrl": "https://example.com/images/black-friday.jpg",
        "ctaText": "Shop Now",
        "ctaUrl": "https://example.com/promo/black-friday",
        "backgroundColor": "#000000",
        "textColor": "#FFFFFF"
      }
    }
  ],
  "balancer_strategy": [
    {
      "weight": 50,
      "response": {
        "id": "promo-black-friday",
        "title": "Black Friday - 50% OFF",
        "content": "Take advantage of our Black Friday deals!",
        "imageUrl": "https://example.com/images/black-friday.jpg",
        "ctaText": "Shop Now",
        "ctaUrl": "https://example.com/promo/black-friday",
        "backgroundColor": "#000000",
        "textColor": "#FFD700"
      }
    },
    {
      "weight": 10,
      "response": {
        "id": "new-users-welcome",
        "title": "Welcome New User",
        "content": "Get 10% off on your first purchase",
        "imageUrl": "https://example.com/images/welcome.jpg",
        "ctaText": "Get Discount",
        "ctaUrl": "https://example.com/welcome-offer",
        "backgroundColor": "#4A90E2",
        "textColor": "#FFFFFF"
      }
    },
    {
      "weight": 40,
      "response": {
        "id": "seasonal-collection",
        "title": "New Seasonal Collection",
        "content": "Discover the latest trends of the season",
        "imageUrl": "https://example.com/images/seasonal.jpg",
        "ctaText": "View Collection",
        "ctaUrl": "https://example.com/collections/seasonal",
        "backgroundColor": "#F5F5F5",
        "textColor": "#333333"
      }
    }
  ]
}'
```

### Listar / buscar / remover

```sh
# Lista todos os conteúdos (note o plural: /contenthubs)
curl http://localhost:3000/contenthubs \
  -H "Authorization: sdk"

# Busca um conteúdo
curl http://localhost:3000/contenthub/homepage_banner \
  -H "Authorization: service"

# Leitura com o token do SDK
curl http://localhost:3000/contenthub/sdk/homepage_banner \
  -H "Authorization: sdk"

# Remove um conteúdo
curl -X DELETE http://localhost:3000/contenthub/homepage_banner \
  -H "Authorization: service"
```

### Content Hub Usage

O SDK é instanciado apenas com o `host` (não há `project` no Content Hub). Ele
carrega todos os conteúdos na inicialização via `/contenthubs` e mantém o cache
atualizado via polling periódico (`WithEventualConsistency` define o intervalo).
Não há SSE. Se o servidor estiver fora do ar na inicialização, a carga é repetida
com backoff.

```go
package main

import (
	"context"
	"fmt"
	"math/rand"
	"net/http"

	"github.com/caramelotech/flaguinho/sdk/contenthub"
)

func main() {

	ctx := context.Background()
	contenthub := contenthub.NewContenthubSDK("http://localhost:3000").
		WithToken("sdk") // SDK_CLIENT_AT

	go func() {
		_, err := contenthub.Listenner(ctx)
		if err != nil {
			panic(err)
		}
	}()

	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		content := contenthub.Content("invalid_ff").Val()
		fmt.Println("@@@", string(content))

		content1, err := contenthub.Content("invalid_ff").Err()
		fmt.Println("@@@", string(content1), err)

		content2, err := contenthub.Content("homepage_banner").Err()
		fmt.Println("@@@", string(content2), err)

		sessionsID := []string{"promo-black-friday", "new-users-welcome", "seasonal-collection"}
		random := rand.Intn(len(sessionsID))
		sessionID := sessionsID[random]

		content3, err := contenthub.Content("homepage_banner", sessionID).Err()
		fmt.Println("@@@", random, fmt.Sprintf("session_id:%s", sessionID), string(content3), err)

		w.WriteHeader(http.StatusOK)
	})

	if err := http.ListenAndServe(":8080", nil); err != nil {
		panic(err)
	}
}
```
