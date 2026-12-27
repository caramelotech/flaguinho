# 004 — Persistência e boot das métricas de leitura

- **Status:** Pronta para implementar
- **Autor:** IsaacDSC
- **Data:** 2026-12-27
- **RFC relacionada:** [RFC 001](../rfc/001-banco-de-metricas-de-leitura.md)
- **Specs relacionadas:** [005](005-status-e-ingestao-de-metricas-de-leitura.md), [006](006-histograma-de-uso-de-flags.md), [007](007-coleta-e-envio-de-metricas-no-sdk.md)
- **BDD:** [004-persistencia-e-boot-das-metricas-de-leitura.feature](004-persistencia-e-boot-das-metricas-de-leitura.feature)

## 1. Contexto e problema

O servidor ainda não guarda leitura de flag. `GET /metrics` em `internal/health/handler.go` expõe só `expvar`. A persistência das flags usa `REPOSITORY_TYPE` (`jsonfile` ou `mongodb`) em `internal/env/env.go` e `cmd/flaguinho/main.go`. `/ready` chama `repositories.Ready`, que no MongoDB faz `client.Ping`.

A RFC 001 escolheu MongoDB, collection `flag_read_metrics`, no mesmo `MONGODB_URI` das flags. Esta spec entrega o boot, a collection, os índices e o `/ready`. As rotas HTTP ficam nas specs 005 e 006. O SDK fica na spec 007.

Restrições: métrica não vai para arquivo JSON. `METRICS_STORE` é independente de `REPOSITORY_TYPE`. Auth continua por rota.

## 2. Objetivos e não-objetivos

**Objetivos**
- Ligar métricas com `METRICS_STORE=mongodb` e desligar com `off` ou vazio.
- Encerrar o boot quando `METRICS_STORE` for inválido, ou quando `mongodb` estiver sem URI ou sem nome efetivo.
- Criar a collection `flag_read_metrics` com índice único `(project, event_id)`, índice de consulta `(project, flag_name, event_at)` e TTL de 30 dias em `event_at`.
- Expor `flagmetrics.Store` com `Merge`, `Histogram` e `Ready`, para as specs 005 e 006.
- Com métricas ligadas, `/ready` falha se o MongoDB das métricas não responder.

**Não-objetivos**
- Rotas `GET .../metrics/status`, `POST .../metrics` e `GET .../metrics/{flag}`.
- Coleta no SDK.
- QuestDB, PostgreSQL, dashboard e métrica de Content Hub.
- Banco de métricas em URI separada.

## 3. Solução

Novo pacote `internal/flagmetrics`. No boot, `METRICS_STORE=mongodb` abre a mesma `MONGODB_URI` e grava no nome efetivo `METRICS_MONGODB_NAME` ou `MONGODB_NAME`. `METRICS_STORE=off` ou vazio deixa o store nulo e o boot segue. As specs 005 e 006 leem esse store.

## 4. Fluxo

```mermaid
flowchart TD
    Boot[Boot] --> Store{METRICS_STORE}
    Store -->|off ou vazio| Off[Store nulo, boot segue]
    Store -->|outro valor| FatalStore[Encerra o boot]
    Store -->|mongodb| URI{MONGODB_URI preenchida?}
    URI -->|não| FatalURI[Encerra o boot e diz que falta MONGODB_URI]
    URI -->|sim| Name{nome efetivo preenchido?}
    Name -->|não| FatalName[Encerra o boot e diz que falta o nome]
    Name -->|sim| Mongo[Abre flag_read_metrics e cria índices]
    Mongo --> Ready["/ready faz ping nesse MongoDB"]
```

## 5. Contratos

Nenhuma rota nova nesta spec.

| Variável | Padrão | Papel |
| --- | --- | --- |
| `METRICS_STORE` | `off` | `off` ou `mongodb`. Vazio vale `off`. Outro valor encerra o boot. |
| `METRICS_MONGODB_NAME` | vazio | Se vazia, usa `MONGODB_NAME`. |
| `MONGODB_URI` | vazio | Com `METRICS_STORE=mongodb`, precisa estar preenchida. |
| `MONGODB_NAME` | vazio | Fallback do nome do database. |

Mensagens de boot, em stderr, encerrando o processo:

- `METRICS_STORE` inválido: `Invalid METRICS_STORE %q: use %q or %q` com `off` e `mongodb`.
- URI vazia: `METRICS_STORE=mongodb requires MONGODB_URI`.
- Nome efetivo vazio: `METRICS_STORE=mongodb requires METRICS_MONGODB_NAME or MONGODB_NAME`.

`GET /ready` permanece o contrato atual: `200` e corpo `ready`, ou `503` e corpo `not ready`.

Documento BSON:

```json
{
  "project": "checkout",
  "event_id": "550e8400-e29b-41d4-a716-446655440000",
  "flag_name": "checkout_v2",
  "type": "read",
  "event_at": "2026-12-22T00:00:00.000Z",
  "value": true
}
```

`sessionId` não entra no documento.

Interface pública do pacote:

```go
type Event struct {
    EventID  string
    FlagName string
    Type     string
    EventAt  time.Time
    Value    bool
}

type MergeResult struct {
    Accepted   int
    Duplicates int
    Discarded  int
}

type Bucket struct {
    At    time.Time
    True  int
    False int
    Total int
}

type Store interface {
    Merge(ctx context.Context, project string, events []Event) (MergeResult, error)
    Histogram(ctx context.Context, project, flagName string, from, to time.Time, step time.Duration) ([]Bucket, error)
    Ready(ctx context.Context) error
}
```

`Merge` e `Histogram` desta spec implementam a persistência. A validação HTTP e o JSON ficam nas specs 005 e 006.

## 6. Detalhes de implementação

Pacote novo: `internal/flagmetrics`. Não colocar métrica em `internal/featureflag` nem em `internal/health`.

### 6.1 Env — `internal/env/env.go`

Acrescentar em `Environment`:

```go
MetricsStore        string `env:"METRICS_STORE" env-default:"off"`
MetricsMongoDBName  string `env:"METRICS_MONGODB_NAME"`
```

Constantes `MetricsStoreOff = "off"` e `MetricsStoreMongoDB = "mongodb"`.

`Init` continua validando `REPOSITORY_TYPE`. A validação de `METRICS_STORE` fica numa função `func (e Environment) MetricsMongo() (uri, name string, enabled bool, err error)`:

- `MetricsStore` vazio ou `off`: `enabled=false`, `err=nil`.
- `mongodb`: `uri = MongoDBURI`. `name = MetricsMongoDBName`, ou `MongoDBName` se o primeiro estiver vazio. URI vazia ou nome vazio devolve erro com a mensagem da seção 5.
- outro valor: erro de store inválido.

`main` chama essa função e dá `log.Fatal` no erro. Não usar `cleanenv` `env-required` em `METRICS_STORE`, porque o padrão é desligado.

### 6.2 Índices — `internal/mongodb/db.go`

Hoje existem `CreateUniqueIndex`, `CreateUniqueCompoundIndex` e `CreateIndex`. Acrescentar:

- `CreateCompoundIndex(collection, fields ...IndexModel)` — composto, não único, para `(project, flag_name, event_at)`.
- `CreateTTLIndex(collection, field IndexModel, expireAfter time.Duration)` — TTL em `event_at` com `2592000s` (30 dias).

Timeout desses helpers: o mesmo `2s` dos helpers atuais.

### 6.3 Repositório — `internal/flagmetrics/store_mongodb.go`

`NewMongoDBStore(database *mongo.Database) (*MongoDBStore, error)` abre `flag_read_metrics` e cria, nesta ordem:

1. único `(project, event_id)`
2. consulta `(project, flag_name, event_at)`
3. TTL `event_at`

`Merge`:
- upsert com filtro `{project, event_id}` e `$setOnInsert` do documento completo.
- chave já existente conta como duplicata e não altera `value` nem `event_at`.
- falha de escrita devolve erro. A spec 005 traduz isso em `503`.

`Histogram`:
- filtro `project`, `flag_name`, `event_at >= from` e `event_at < to`, usando o índice de consulta.
- agrupa com `$dateTrunc` no passo recebido (`5m` ou `1h`).
- devolve só buckets com evento. A spec 006 completa buckets vazios com zero.

`Ready`: `database.Client().Ping`.

Não criar repositório jsonfile de métrica.

### 6.4 Boot — `cmd/flaguinho/main.go` e containers

`openRepositories` passa a devolver também o `flagmetrics.Store`.

- Métricas desligadas: store nulo. `REPOSITORY_TYPE=jsonfile` continua sem MongoDB.
- Métricas ligadas e `REPOSITORY_TYPE=mongodb`: reutilizar o `mongo.Client` já aberto com `MONGODB_URI`. Database das métricas: nome efetivo. Se o nome efetivo for igual a `MONGODB_NAME`, é o mesmo database das flags.
- Métricas ligadas e `REPOSITORY_TYPE=jsonfile`: abrir `mongodb.Connect` só para métricas, com `MONGODB_URI`. Sem URI, o boot já falhou na validação da seção 6.1.

`internal/app/container_repository.go`: campo `MetricsStore flagmetrics.Store`.

`internal/app/container_service.go`: campo `MetricsStore flagmetrics.Store`, copiado do repositório. As specs 005 e 006 leem daqui.

`/ready`:
- métricas desligadas: comportamento atual.
- métricas ligadas: `Ready` faz o ping atual das flags, quando houver, e também `MetricsStore.Ready`. Qualquer falha devolve erro, e `/ready` responde `503`.
- `REPOSITORY_TYPE=jsonfile` com métricas ligadas: `/ready` passa a pingar o MongoDB das métricas. Hoje, com jsonfile, `/ready` sempre passa.

`internal/app/router.go` e `NewRouter` não mudam nesta spec. O handler de métricas entra nas specs 005 e 006.

### 6.5 Ambiente local

- `.env_example`: `METRICS_STORE=off` e `METRICS_MONGODB_NAME` comentado.
- `docker-compose.yml`: `METRICS_STORE=mongodb` no serviço `app`, porque o compose já sobe MongoDB. Sem isso, o exemplo local não grava métrica.
- `AGENTS.md`: `METRICS_STORE`, collection `flag_read_metrics`, e `/ready` com métricas ligadas.

## 7. Impactos

- Boot novo: `METRICS_STORE=mongodb` sem URI ou sem nome derruba o processo. Antes, essas variáveis não existiam.
- Com métricas ligadas, queda do MongoDB tira a instância de rotação, inclusive quando as flags estão em jsonfile.
- `GET /metrics` operacional não muda.
- Flags, usuários e auditoria continuam nas collections atuais.
- Specs 005 e 006 dependem de `flagmetrics.Store`. A spec 007 não depende deste pacote.

## 8. BDD

O comportamento está em [004-persistencia-e-boot-das-metricas-de-leitura.feature](004-persistencia-e-boot-das-metricas-de-leitura.feature).

| ID | Cenário |
| --- | --- |
| 004-01 | `METRICS_STORE` vazio sobe com métricas desligadas |
| 004-02 | `METRICS_STORE=off` sobe com métricas desligadas |
| 004-03 | `METRICS_STORE` inválido encerra o boot |
| 004-04 | `mongodb` sem `MONGODB_URI` encerra o boot |
| 004-05 | `mongodb` sem nome efetivo encerra o boot |
| 004-06 | `mongodb` com URI e nome cria a collection e os índices |
| 004-07 | `jsonfile` com métricas ligadas e URI sobe |
| 004-08 | `/ready` responde 503 quando o MongoDB das métricas não responde |
| 004-09 | `/ready` com métricas desligadas e jsonfile continua 200 |
| 004-10 | merge da mesma chave não altera o valor gravado |

## 9. Rollout

Ordem nesta branch: esta spec primeiro no servidor. 005 e 006 podem começar em paralelo contra `flagmetrics.Store`, com mock, e integram quando 004 estiver na branch. 007 não espera esta spec.

Sem migração de dado. A collection nasce vazia.

Rollback: voltar o binário e `METRICS_STORE=off`. A collection pode ficar. `/ready` volta ao ping anterior.

Subir só o binário novo com `METRICS_STORE=mongodb` e sem MongoDB impede o boot.

## 10. Questões em aberto

Nenhuma.

## 11. Débitos aceitos

- Métricas no mesmo `mongod` das flags, pela `MONGODB_URI` já existente. Queda desse MongoDB derruba `/ready`. Database separado fica para depois.
- TTL do MongoDB é eventual. O documento pode permanecer um pouco além de 30 dias. Acompanhar pelo próprio MongoDB. O teste desta spec cobre a criação do índice, não a espera da expiração.
