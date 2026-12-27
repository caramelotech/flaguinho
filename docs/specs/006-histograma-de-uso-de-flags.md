# 006 — Histograma de uso de flags

- **Status:** Pronta para implementar
- **Autor:** IsaacDSC
- **Data:** 2026-12-27
- **RFC relacionada:** [RFC 001](../rfc/001-banco-de-metricas-de-leitura.md)
- **Specs relacionadas:** [004](004-persistencia-e-boot-das-metricas-de-leitura.md), [005](005-status-e-ingestao-de-metricas-de-leitura.md), [007](007-coleta-e-envio-de-metricas-no-sdk.md)
- **BDD:** [006-histograma-de-uso-de-flags.feature](006-histograma-de-uso-de-flags.feature)

## 1. Contexto e problema

A RFC 001 pede consulta de uso por flag, em histograma, contando cada leitura bem-sucedida. O token do SDK não pode ler essa consulta. Flag apagada permanece na collection até o TTL, e a leitura não devolve essa métrica.

A spec 004 entrega `Store.Histogram`. A spec 005 entrega o handler de métricas com status e ingestão. Esta spec acrescenta `GET /featureflag/{project}/metrics/{flag}`.

## 2. Objetivos e não-objetivos

**Objetivos**
- Expor o histograma com `from`, `to` e `step`.
- Contar `true`, `false` e `total` por bucket, inclusive buckets vazios em zero.
- Recusar o token do SDK.
- Não devolver histograma de flag apagada.
- Limitar a janela a 48 horas e o passo a `5m` ou `1h`.

**Não-objetivos**
- Dashboard ou Grafana.
- Ingestão e status.
- Consulta além de 48 horas, mesmo com retenção de 30 dias.
- `sessionId` na resposta.

## 3. Solução

A rota entra no handler de `internal/flagmetrics`. Auth: `RequireServiceOrLogin` e acesso ao project. A flag precisa existir em `featureflag.Adapter.GetFF`. O store filtra pelo índice `(project, flag_name, event_at)` e agrupa. O handler completa os buckets vazios.

## 4. Fluxo

```mermaid
sequenceDiagram
    participant Client as Serviço ou login
    participant API as Backend
    participant Flags as Flags
    participant DB as MongoDB

    Client->>API: GET /featureflag/checkout/metrics/checkout_v2?from&to&step
    API->>API: confere acesso ao project
    API->>Flags: GetFF checkout checkout_v2
    alt flag apagada
        API-->>Client: 404 not found featureflag
    else flag existe
        API->>DB: filtra project flag_name event_at e agrupa
        API-->>Client: histograma com buckets vazios em zero
    end
```

## 5. Contratos

`GET /featureflag/{project}/metrics/{flag}` e o mesmo caminho sob `/v1`.

Auth: `RequireServiceOrLogin`, `RequirePasswordChanged`, acesso ao project. `SDK_CLIENT_AT` recebe `401`. Login sem acesso: `403` e `no access to this project`. Sem credencial: `401`.

| Parâmetro | Padrão | Limite |
| --- | --- | --- |
| `from` / `to` | últimas 24 horas, RFC 3339 | intervalo máximo de 48 horas. `from` anterior a `to`. |
| `step` | `1h` | `5m` ou `1h` |

`from` e `to` omitidos: `to = agora`, `from = agora - 24h`. Só um dos dois presente: `400`. `step` omitido: `1h`.

Sucesso: `200`

```json
{
  "flagName": "checkout_v2",
  "project": "checkout",
  "from": "2026-12-22T00:00:00Z",
  "to": "2026-12-23T00:00:00Z",
  "step": "1h",
  "buckets": [
    { "at": "2026-12-22T00:00:00Z", "true": 10, "false": 3, "total": 13 }
  ]
}
```

Buckets cobrem `[from, to)` no passo pedido, alinhados ao passo. Com `5m` e 48 horas, no máximo 576 buckets.

| Caso | Status | Corpo |
| --- | --- | --- |
| Métricas desligadas | 404 | `metrics_disabled` |
| Flag inexistente ou apagada | 404 | `not found featureflag` |
| `project` inválido | 400 | texto de `ValidateProject` |
| `from`/`to`/`step` inválidos ou janela acima de 48 horas | 400 | `invalid histogram query` |
| Falha do MongoDB | 503 | `metrics store unavailable` |

A resposta não inclui `sessionId`.

## 6. Detalhes de implementação

Pode começar em paralelo com as specs 004 e 005, com mock de `Store` e de `GetFF`. A rota no handler da spec 005 entra quando os dois códigos estiverem na branch. Se 006 chegar antes de 005, 006 cria `internal/flagmetrics/handle.go` com esta rota, e 005 acrescenta status e ingestão no mesmo arquivo.

### 6.1 Rota — `internal/flagmetrics/handle.go`

```go
"GET /featureflag/{project}/metrics/{flag}": service(handler.histogram),
```

`service` é `RequireServiceOrLogin` + `RequirePasswordChanged` + acesso ao project.

Registrar esta rota junto das rotas da spec 005. `metrics` como `{flag}` não se aplica, porque o caminho tem o segmento `metrics` fixo. `GET .../metrics/status` continua na rota de status, mais específica.

### 6.2 Handler — `internal/flagmetrics/histogram.go`

Ordem:
1. `store == nil`: `404 metrics_disabled`.
2. `ValidateProject`.
3. `flag` vazio: `400`.
4. Parse de `from`, `to`, `step`. Inválido: `400 invalid histogram query`.
5. `GetFF(ctx, project, flag)`. Não encontrada: `404 not found featureflag`.
6. `store.Histogram`.
7. Completar buckets vazios com zero.
8. Erro do store: `503 metrics store unavailable`.
9. `200` com o JSON da seção 5.

`internal/flagmetrics.Handler` recebe `featureflag.Adapter` só para `GetFF`. Não importar o service de flags.

Alinhamento: `5m` trunca no minuto múltiplo de 5. `1h` trunca na hora UTC. `at` sai em RFC 3339 UTC.

### 6.3 Bruno e docs

- `.bruno/feature-flags/metrics-histogram.yml`
- `site/feature-flags.html`: consulta do histograma, auth e limites.
- `AGENTS.md`: a rota e a recusa do token do SDK.

## 7. Impactos

- Serviço ou login com acesso ao project passam a ler volume de uso.
- Token do SDK continua sem ler histograma.
- Flag apagada some da consulta e permanece na collection até o TTL.
- Consulta usa o índice da spec 004. Sem esse índice, a janela de 48 horas varre mais documentos.

## 8. BDD

O comportamento está em [006-histograma-de-uso-de-flags.feature](006-histograma-de-uso-de-flags.feature).

| ID | Cenário |
| --- | --- |
| 006-01 | Histograma padrão cobre as últimas 24 horas em passo de 1h |
| 006-02 | Bucket sem leitura sai com zero |
| 006-03 | Passo 5m agrupa em 5 minutos |
| 006-04 | Janela acima de 48 horas responde 400 |
| 006-05 | Step diferente de 5m e 1h responde 400 |
| 006-06 | Flag apagada responde 404 e não devolve métrica |
| 006-07 | Token do SDK responde 401 |
| 006-08 | Login sem acesso ao project responde 403 |
| 006-09 | Métricas desligadas respondem metrics_disabled |
| 006-10 | Sem credencial responde 401 |
| 006-11 | Duas leituras com eventId diferentes contam duas vezes |
| 006-12 | Reenvio do mesmo eventId não aumenta o total |

## 9. Rollout

Pode subir junto com a spec 005 ou depois. Não depende do SDK. Sem migração.

Rollback: remover a rota. Os documentos permanecem.

## 10. Questões em aberto

Nenhuma.

## 11. Débitos aceitos

- Consulta máxima de 48 horas, retenção de 30 dias. Sem tela no dashboard nesta versão.
- Token de SDK global. A recusa do histograma vale para qualquer project.
