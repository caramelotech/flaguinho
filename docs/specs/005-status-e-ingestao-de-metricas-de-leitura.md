# 005 — Status e ingestão de métricas de leitura

- **Status:** Pronta para implementar
- **Autor:** IsaacDSC
- **Data:** 2026-12-27
- **RFC relacionada:** [RFC 001](../rfc/001-banco-de-metricas-de-leitura.md)
- **Specs relacionadas:** [004](004-persistencia-e-boot-das-metricas-de-leitura.md), [006](006-histograma-de-uso-de-flags.md), [007](007-coleta-e-envio-de-metricas-no-sdk.md)
- **BDD:** [005-status-e-ingestao-de-metricas-de-leitura.feature](005-status-e-ingestao-de-metricas-de-leitura.feature)

## 1. Contexto e problema

O SDK avalia a flag em memória. Para enviar leituras, precisa saber se as métricas estão ativas e de uma rota que grave o lote. Hoje `GET /featureflag/{project}/{key}` em `internal/featureflag/featureflag_handle.go` trataria `metrics` como nome de flag. `RequireReaderOrLogin` aceita `SDK_CLIENT_AT`, `SERVICE_CLIENT_AT` ou login. O limite de corpo é 1 MiB em `internal/app/router.go`.

A spec 004 entrega `flagmetrics.Store`. Esta spec entrega o status e o POST de ingestão. O histograma fica na spec 006. O SDK fica na spec 007.

## 2. Objetivos e não-objetivos

**Objetivos**
- `GET /featureflag/{project}/metrics/status` informa se as métricas estão ativas.
- `POST /featureflag/{project}/metrics` grava o lote com merge por `project + eventId`.
- Com métricas desligadas, as duas rotas respondem `404` e o texto `metrics_disabled`.
- Evento grotesco sai do lote com log `WARN`. O restante grava.
- Login sem acesso ao project recebe `403`.

**Não-objetivos**
- Histograma.
- Coleta no SDK.
- Rate limit além do teto de 1 MiB.
- Token de SDK por project.

## 3. Solução

Handler próprio em `internal/flagmetrics`, registrado em `internal/app/router.go`. As rotas de métricas são mais específicas que `GET /featureflag/{project}/{key}`. O `project` vem da URL. A ingestão chama `Store.Merge`.

## 4. Fluxo

```mermaid
sequenceDiagram
    participant SDK
    participant API as Backend
    participant DB as MongoDB

    SDK->>API: GET /featureflag/checkout/metrics/status
    alt métricas ativas
        API-->>SDK: 200 enabled true
    else METRICS_STORE off
        API-->>SDK: 404 metrics_disabled
    end
    SDK->>API: POST /featureflag/checkout/metrics
    API->>API: grava evento válido e descarta inválido com WARN
    API->>DB: upsert só se project e eventId ainda não existem
    API-->>SDK: 202
```

## 5. Contratos

Auth das duas rotas: `middlewares.RequireReaderOrLogin`, depois `RequirePasswordChanged`, depois a checagem de acesso ao project no mesmo critério de `requireProjectAccess` das flags. `SDK_CLIENT_AT` e `SERVICE_CLIENT_AT` passam sem escopo de project. Login de membro só no project liberado. Sem credencial: `401`. Login sem acesso: `403` e corpo `no access to this project`.

`project` inválido: `400` com o texto de `featureflag.ValidateProject`.

### GET /featureflag/{project}/metrics/status

Também em `/v1/featureflag/{project}/metrics/status`.

Métricas ativas: `200`

```json
{ "enabled": true }
```

Métricas desligadas: `404` e corpo `metrics_disabled`.

### POST /featureflag/{project}/metrics

Também em `/v1`. Corpo:

```json
{
  "events": [
    {
      "eventId": "550e8400-e29b-41d4-a716-446655440000",
      "flagName": "checkout_v2",
      "type": "read",
      "eventAt": "2026-12-22T00:00:00.000Z",
      "value": true
    }
  ]
}
```

Sucesso, inclusive com duplicata ou evento descartado: `202` e corpo vazio.

JSON inválido: `400` e `invalid JSON body`.

Corpo acima de 1 MiB: `413` e `request body too large`. A API registra log com o tamanho do corpo.

Falha ao gravar no MongoDB: `503` e corpo `metrics store unavailable`.

Métricas desligadas: `404` e `metrics_disabled`.

Evento grotesco, descartado sem derrubar o lote: `eventId`, `flagName`, `type` ou `eventAt` vazio. `type` diferente de `read`. `eventAt` fora da janela de 24 horas em relação ao horário do servidor, para trás ou para frente. `eventAt` que não parseia como RFC 3339. Cada descarte gera `WARN` com `project`, `eventId` e o motivo. `value` ausente vale `false`. `sessionId` no JSON é ignorado e não é gravado.

Um POST pode misturar flags. Chave repetida no mesmo lote: a primeira ocorrência válida grava, as seguintes contam como duplicata.

## 6. Detalhes de implementação

Pode começar em paralelo com a spec 004 usando mock de `flagmetrics.Store`. A integração usa o store da spec 004.

### 6.1 Handler — `internal/flagmetrics/handle.go`

`NewHandler(store Store, checker ProjectAccessChecker)`. `store` nulo significa métricas desligadas.

Rotas:

```go
"GET /featureflag/{project}/metrics/status":  reader(handler.status),
"POST /featureflag/{project}/metrics":        reader(handler.ingest),
```

`reader` é `RequireReaderOrLogin` + `RequirePasswordChanged` + acesso ao project. Não registrar essas rotas em `featureflag_handle.go`.

`GET /featureflag/{project}/metrics/status` precisa estar no mux. No `ServeMux` do Go 1.22, o padrão mais específico ganha de `GET /featureflag/{project}/{key}`.

`internal/app/router.go`: incluir `flagmetrics.NewHandler(...)` na lista de providers. `ServiceContainer` ganha o checker de project. `user.Service` já implementa `HasProjectAccess` e `MustChangePassword`.

A spec 006 acrescenta `GET /featureflag/{project}/metrics/{flag}` neste mesmo handler. Esta spec deixa o método `histogram` ausente e não registra essa rota.

### 6.2 Status — `internal/flagmetrics/status.go`

Se `store == nil`, `404 metrics_disabled`. Senão, `200` e `{ "enabled": true }`. Não consulta o MongoDB.

### 6.3 Ingestão — `internal/flagmetrics/ingest.go`

Ordem:
1. Se `store == nil`, `404 metrics_disabled`.
2. `ValidateProject`.
3. `DecodeJSON` do lote.
4. Separar eventos válidos e grotescos. Log `WARN` de cada descarte.
5. Deduplicar o lote por `eventId`, mantendo a primeira ocorrência.
6. `store.Merge`.
7. Erro do store: `503 metrics store unavailable`.
8. Sucesso: `202`.

Janela de 24 horas: `eventAt` antes de `now-24h` ou depois de `now+24h` é grotesco. A API grava o `eventAt` do SDK. Não grava `receivedAt`.

`MaxBytesHandler` já responde `413` antes do handler quando o corpo passa de 1 MiB. Esta spec acrescenta o log da API nesse caso, no ponto em que o erro chega ao handler ou no middleware de log já existente, com tamanho do corpo quando estiver disponível.

### 6.4 Erro `metrics_disabled`

Texto plano `metrics_disabled`, status `404`, via `http.Error`. Não usar `not found featureflag`.

### 6.5 Bruno e docs

- `.bruno/feature-flags/metrics-status.yml`
- `.bruno/feature-flags/metrics-ingest.yml`
- `site/feature-flags.html`: status e POST, auth e `metrics_disabled`.
- `AGENTS.md`: as duas rotas e a auth.

## 7. Impactos

- SDK passa a ter rota de status e de ingestão. Sem esta spec, a spec 007 não fecha o envio contra o servidor.
- `SDK_CLIENT_AT` grava métrica em qualquer project. Débito da RFC.
- Login não grava em project alheio.
- Falha do MongoDB na ingestão responde `503`. A leitura de flag no SDK não passa por esta rota.
- `GET /featureflag/{project}/metrics` sem `/status` continua caindo na rota de flag, com a auth dessa rota.

## 8. BDD

O comportamento está em [005-status-e-ingestao-de-metricas-de-leitura.feature](005-status-e-ingestao-de-metricas-de-leitura.feature).

| ID | Cenário |
| --- | --- |
| 005-01 | Status com métricas ativas responde enabled true |
| 005-02 | Status com métricas desligadas responde metrics_disabled |
| 005-03 | Status sem credencial responde 401 |
| 005-04 | Status com token do SDK responde 200 |
| 005-05 | Ingestão grava leitura e responde 202 |
| 005-06 | Reenvio do mesmo eventId responde 202 e não altera o valor |
| 005-07 | Lote com flags diferentes grava cada flagName |
| 005-08 | Evento sem eventId é descartado e o restante grava |
| 005-09 | eventAt fora da janela de 24 horas é descartado |
| 005-10 | POST com métricas desligadas responde metrics_disabled |
| 005-11 | POST sem credencial responde 401 |
| 005-12 | Login sem acesso ao project responde 403 |
| 005-13 | Corpo acima de 1 MiB responde 413 |
| 005-14 | Falha do MongoDB na ingestão responde 503 |
| 005-15 | JSON inválido responde 400 |
| 005-16 | project inválido responde 400 |

## 9. Rollout

Servidor com spec 004 e esta spec antes de ligar o SDK da spec 007 em produção. SDK antigo ignora essas rotas.

Sem migração. Rollback: remover as rotas. Documentos já gravados permanecem até o TTL.

## 10. Questões em aberto

Nenhuma.

## 11. Débitos aceitos

- `SDK_CLIENT_AT` global grava métrica em qualquer project. Os testes desta spec cobrem login em project alheio. Token por project fica para depois.
- Sem rate limit de ingestão. O teto é 1 MiB. Observar `413` e volume da collection. O limite fica para gateway ou proxy.
