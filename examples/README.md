# Exemplos

Aplicações mínimas que usam os SDKs. Antes, suba o servidor na raiz do projeto com `docker-compose up -d` ou `make run`. Os dois exemplos usam a porta `8080`: rode um por vez.

## Feature flag

Crie a flag, liberada para 50% dos usuários. A escrita usa a sessão de login. No primeiro acesso, troque a senha antes:

```sh
curl -c /tmp/flaguinho.jar -X POST http://localhost:3000/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"admin@example.com","password":"admin"}'
curl -b /tmp/flaguinho.jar -X PATCH http://localhost:3000/me/password \
  -H "Content-Type: application/json" \
  -d '{"current_password":"admin","new_password":"Admin@123"}'
curl -b /tmp/flaguinho.jar -X PATCH http://localhost:3000/featureflag/checkout \
  -H "Content-Type: application/json" \
  -d '{"flag_name": "checkout_v2", "active": true, "strategy": {"percent": 50}}'
```

Rode o exemplo e, em outro terminal, troque o usuário para ver os dois resultados:

```sh
make ex
curl "http://localhost:8080/checkout?user=ana"
```

No Bruno, use a pasta `examples`: `Save Example Flag`, `Get Example Checkout` e `Get Example Metrics`.

O SDK confirma se as métricas de leitura estão ativas e, nesse caso, envia o lote no intervalo `FLAGUINHO_METRICS_INTERVAL` (padrão `60s`). No encerramento, `Ctrl+C` ou `SIGTERM` chama `Close` com prazo de 5 segundos para enviar o que restou. Sem `Close`, o buffer ainda não enviado se perde.

## Content Hub

A escrita do Content Hub exige a sessão de um owner. No primeiro acesso, troque a senha antes:

```sh
curl -c /tmp/flaguinho.jar -X POST http://localhost:3000/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"admin@example.com","password":"admin"}'
curl -b /tmp/flaguinho.jar -X PATCH http://localhost:3000/me/password \
  -H "Content-Type: application/json" \
  -d '{"current_password":"admin","new_password":"Admin@123"}'
curl -b /tmp/flaguinho.jar -X PATCH http://localhost:3000/contenthub \
  -H "Content-Type: application/json" \
  --data-binary @examples/contenthub/homepage_banner.json
```

Rode o exemplo e, em outro terminal, compare a resposta por sessão com a resposta por peso:

```sh
go run ./examples/contenthub
curl "http://localhost:8080/banner?session=cliente-vip"
curl http://localhost:8080/banner
```
