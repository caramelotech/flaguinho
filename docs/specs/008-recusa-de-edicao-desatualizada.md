# 008 — Recusa de edição desatualizada

- **Status:** Implementada
- **Autor:** IsaacDSC
- **Data:** 2026-12-27
- **RFC relacionada:** nenhuma
- **Specs relacionadas:** [003](003-login-e-trilha-de-auditoria.md)
- **BDD:** [008-recusa-de-edicao-desatualizada.feature](008-recusa-de-edicao-desatualizada.feature)

## 1. Contexto e problema

`PATCH /featureflag/{project}` em `internal/featureflag/featureflag_handle.go` grava por cima do registro atual. `Service.CreateOrUpdate` lê o documento, altera e chama `SaveFF`. Não existe campo de versão. Duas pessoas que leem o mesmo valor e gravam em seguida perdem uma das escritas, sem aviso.

`DELETE /featureflag/{project}/{key}` apaga a flag sem comparar a leitura. Uma exclusão no meio da edição remove o registro que a outra pessoa ainda está alterando.

`GET /featureflag/{project}/all` serializa `featureflag.Entity`. `GET /featureflag/{project}/{key}` serializa `Dto` depois de `SetStrategy`. `GET /featureflag/{project}/sdk/{key}` devolve só `{"status": true}` ou `{"status": false}`, com `status` booleano.

O painel atual fica em `GET /dashboard/`, arquivos de `internal/dashboard/static/`. `loadFlags` em `internal/dashboard/static/app.js` lê `GET /featureflag/{project}/all`. `saveFlag`, `toggleFlag` e `deleteFlag` chamam a API da flag sem marca de versão.

Restrições que o código já impõe: auth por rota, corpo limitado a 1 MiB, persistência `jsonfile` e `mongodb`, SDK sem importar `internal/`. O servidor não guarda lock de quem está editando. Content Hub fica fora desta entrega.

## 2. Objetivos e não-objetivos

**Objetivos**
- Recusar `PATCH` de flag quando a escrita parte de uma leitura que já não é a atual.
- Recusar `DELETE` de flag quando a exclusão parte de uma leitura que já não é a atual.
- Exigir `id` e `version` no JSON da atualização e da exclusão, inclusive com `SERVICE_CLIENT_AT` e na coleção Bruno.
- Recusar edição e exclusão de uma flag que foi apagada e recriada com o mesmo nome.
- Recusar edição de uma flag apagada, sem criar a flag de novo.
- Aceitar criação nova sem `id` e sem `version` no body.
- Tratar documento antigo sem versão como `version` 1, para leitura, primeira atualização e primeira exclusão seguirem funcionando.
- Devolver `version` no JSON de todas as leituras de flag, inclusive a rota de SDK, e `id` nas leituras que servem à edição.
- No `PATCH` aceito, responder `200` com `version` e o registro salvo como está no banco.
- No `DELETE` aceito, responder `204`.
- No conflito de `PATCH` ou de `DELETE`, responder `409` com o registro como está no banco.
- Aceitar `?force=true` para gravar ou apagar sem comparar `id` e `version`.
- Incrementar `version` a cada escrita aceita.
- Fazer o `/dashboard` atual ler `id` e `version` e enviar os dois no JSON do save, do toggle e do delete da flag.

**Não-objetivos**
- Content Hub, em qualquer rota, campo, persistência, Bruno, site ou SDK.
- Lock, presença ou aviso de quem está com o editor aberto.
- Histórico com valor antes e depois (issue 9).
- Tela React nova (issue 12) e aviso visual do piloto (issue 15).
- `ETag` de resposta e header `If-Match`.

## 3. Solução

Cada flag ganha `version` persistida, começando em 1. A leitura devolve essa `version` no JSON. A atualização e a exclusão enviam no body o `id` e a `version` lidos. Se um deles for outro no banco, ou faltar no body, a API responde `409` e o body traz o registro atual. O `id` entra na comparação porque a flag apagada e recriada com o mesmo nome volta para a `version` 1, mas ganha `id` novo. Criação não pede `id` nem `version`. `PATCH` com `id` ou `version` para uma flag que não existe responde `404`, porque a intenção era atualizar. `PATCH /featureflag/{project}?force=true` e `DELETE /featureflag/{project}/{key}?force=true` gravam ou apagam sem essa comparação. O `/dashboard` guarda o `id` e a `version` da listagem e reenvia no JSON do `PATCH` de edição e de toggle e do `DELETE`.

## 4. Fluxo

```mermaid
sequenceDiagram
    participant Ana
    participant Bruno
    participant API
    participant Banco

    Ana->>API: GET da flag checkout_v2
    API->>Banco: lê o registro atual
    Banco-->>API: version 1
    API-->>Ana: JSON com version 1
    Bruno->>API: GET da flag checkout_v2
    API-->>Bruno: JSON com version 1
    Ana->>API: PATCH com version 1 no body
    API->>Banco: grava e sobe version para 2
    API-->>Ana: 200 com version 2 e registro salvo
    Bruno->>API: PATCH com version 1 no body
    API->>Banco: lê version atual
    API-->>Bruno: 409 com o registro atual
    Bruno->>API: GET da flag checkout_v2
    API-->>Bruno: JSON com version 2
```

```mermaid
sequenceDiagram
    participant Ana
    participant Bruno
    participant API
    participant Banco

    Ana->>API: GET da flag checkout_v2
    API-->>Ana: JSON com version 2
    Bruno->>API: GET da flag checkout_v2
    API-->>Bruno: JSON com version 2
    Ana->>API: PATCH com version 2 no body
    API->>Banco: grava e sobe version para 3
    API-->>Ana: 200 com version 3
    Bruno->>API: DELETE com version 2 no body
    API->>Banco: lê version atual
    API-->>Bruno: 409 com o registro atual
    Bruno->>API: DELETE com version 3 no body
    API->>Banco: apaga a flag
    API-->>Bruno: 204
```

Nos diagramas, todo `PATCH` e `DELETE` leva também o `id` lido.

Criação de flag que ainda não existe segue sem `id` e sem `version` no body e grava `version` 1. `PATCH /featureflag/{project}?force=true` grava a flag mesmo com `version` ausente ou velha, e a `version` também sobe. `DELETE /featureflag/{project}/{key}?force=true` apaga a flag mesmo com `version` ausente ou velha.

## 5. Contratos

Auth das rotas abaixo permanece a atual. Toda rota desta spec também vale sob o prefixo `/v1`.

`version` no `PATCH` e no `DELETE` é o inteiro JSON lido. Exemplo: `"version": 1`. Campo ausente, body ausente ou `0` conta como marca ausente.

`id` no `PATCH` e no `DELETE` é o UUID lido em `GET /featureflag/{project}/all` ou em `GET /featureflag/{project}/{key}`. `id` ausente conta como marca ausente. `id` que não é UUID responde `400`. Documento antigo sem `id` sai na leitura com o UUID zero, e esse valor é aceito na escrita.

Documento antigo sem `version`, ou com `version` 0, sai na leitura com `version` 1. A leitura não regrava o documento.

### Leituras que passam a incluir `version`

| Rota | Auth | Body |
| --- | --- | --- |
| `GET /featureflag/{project}/all` | `RequireReaderOrLogin` | array de `Entity`, cada item com `version` |
| `GET /featureflag/{project}/{key}` | `RequireServiceOrLogin` | `Dto` com `id`, `active` já avaliado e `version` |
| `GET /featureflag/{project}/sdk/{key}` | `Authorization` + `CheckPermission` SDK | `{"status":true,"version":1}` ou `{"status":false,"version":1}` |

Exemplo de item em `GET /featureflag/checkout/all`:

```json
{
  "id": "7c9e6679-7425-40de-944b-e07fc1f90ae7",
  "project": "checkout",
  "flag_name": "checkout_v2",
  "strategy": { "with_strategy": false, "session_id": {}, "percent": 0, "qtd_call": 0 },
  "active": true,
  "created_at": "2026-12-27T12:00:00Z",
  "version": 1
}
```

Exemplo de `GET /featureflag/checkout/sdk/checkout_v2`:

```json
{ "status": true, "version": 1 }
```

### `PATCH /featureflag/{project}`

- Auth: `RequireServiceOrLogin`, depois troca de senha e acesso ao project.
- Query: `force=true` dispensa `id` e `version` no body e a comparação dos dois. Qualquer outro valor, ou query ausente, mantém a regra.
- Body de atualização: `id` e `version` lidos, junto de `flag_name` e dos demais campos já aceitos.
- Criação: flag inexistente, sem `id` e sem `version`. Grava `id` novo e `version` 1. Com `force=true`, a flag inexistente é criada mesmo com `id` ou `version` no body, e os dois são ignorados.
- Sucesso: `200` e body JSON com `version` nova e o registro salvo como está no banco, no mesmo formato de item de `GET /featureflag/{project}/all`.
- `404`: flag inexistente com `id` ou `version` no body, sem `force`. A flag não é criada.
- `409`: atualização com `id` ou `version` diferente do atual, ou sem um dos dois no body. Body JSON com o registro atual como está no banco, no mesmo formato de item de `GET /featureflag/{project}/all`.
- Demais erros atuais permanecem: `400`, `401`, `403`.

Exemplo de atualização:

```http
PATCH /featureflag/checkout
Authorization: service
Content-Type: application/json

{ "flag_name": "checkout_v2", "active": false, "id": "7c9e6679-7425-40de-944b-e07fc1f90ae7", "version": 1 }
```

Exemplo de sucesso:

```http
HTTP/1.1 200 OK
Content-Type: application/json

{
  "id": "7c9e6679-7425-40de-944b-e07fc1f90ae7",
  "project": "checkout",
  "flag_name": "checkout_v2",
  "strategy": { "with_strategy": false, "session_id": {}, "percent": 0, "qtd_call": 0 },
  "active": false,
  "created_at": "2026-12-27T12:00:00Z",
  "version": 2
}
```

Exemplo de `force`:

```http
PATCH /featureflag/checkout?force=true
Authorization: service
Content-Type: application/json

{ "flag_name": "checkout_v2", "active": false }
```

### `DELETE /featureflag/{project}/{key}`

- Auth: `RequireServiceOrLogin`, depois troca de senha e acesso ao project.
- Query: `force=true` dispensa `id` e `version` no body e a comparação dos dois. Qualquer outro valor, ou query ausente, mantém a regra.
- Body da exclusão: `id` e `version` lidos. `Content-Type` `application/json`.
- Body ausente, vazio, sem `id`, ou com `"version": 0` conta como marca ausente.
- JSON inválido responde `400`.
- Flag inexistente permanece o comportamento atual: `jsonfile` responde `204`, MongoDB responde `404`.
- Sucesso: `204` sem body.
- `409`: exclusão de flag existente com `id` ou `version` diferente do atual, ou sem um dos dois. Body JSON com o registro atual como está no banco, no mesmo formato de item de `GET /featureflag/{project}/all`.
- Demais erros atuais permanecem: `400`, `401`, `403`.

Exemplo de exclusão:

```http
DELETE /featureflag/checkout/checkout_v2
Authorization: service
Content-Type: application/json

{ "id": "7c9e6679-7425-40de-944b-e07fc1f90ae7", "version": 1 }
```

Exemplo de `force`:

```http
DELETE /featureflag/checkout/checkout_v2?force=true
Authorization: service
```

### `/dashboard`

- `GET /dashboard/` continua exigindo login.
- A listagem lê `id` e `version` de `GET /featureflag/{project}/all`.
- Criação de flag nova segue sem `id` e sem `version` no body.
- Save de edição, toggle e delete enviam no JSON o `id` e a `version` da flag na lista.
- `409` ou `404` no save, no toggle ou no delete mostra o erro no fluxo atual de `alert` ou `formError` e recarrega a lista.
- `409` no modal de edição mantém o que a pessoa digitou e troca só o `id` e a `version` pelos atuais. A mensagem mostra o valor atual da flag e avisa que salvar de novo sobrescreve esse valor.
- `404` no modal de edição mantém o que a pessoa digitou e avisa que a flag foi apagada. Salvar de novo continua respondendo `404`.

### Sem mudança

- `GET /featureflag/{project}/sdk/{key}` não devolve `id`, porque não serve à edição.
- Rotas, JSON, persistência e status do Content Hub permanecem os atuais.
- Nenhuma env nova.

## 6. Detalhes de implementação

### Persistência

- `internal/featureflag/featureflag.go`: `Version` é `type Version int`, com `func (v Version) Normalize() Version`. `Entity` ganha `Version Version` com tags `json:"version"` e `bson:"version"`.
- `internal/featureflag/featureflag_fields.go`: constante `version = "version"`.
- `internal/featureflag/featureflag_repository.go` e `featureflag_repository_mongodb.go`: `SaveFF` e `SaveFFIfVersion` gravam `version` já com `Version.Normalize()`. No MongoDB, o `$set` inclui essa `version`. `SaveFFIfVersion` e `DeleteFFIfVersion` só gravam ou apagam quando o `id` e a `version` persistidos casam com os esperados.
- Depois de `GetFF` e `GetAllFF`, `entity.Version = entity.Version.Normalize()` troca `0` por `1` em memória. A leitura não chama `Save`.
- No `PATCH` e no `DELETE`, `featureflag.Version` `0` continua marca ausente. Essa comparação não chama `Normalize`, porque `0` viraria `1`.
- Índice novo não entra. A unicidade continua `project + flag_name`.
- A comparação do `id` e da versão e a gravação da versão seguinte, ou a exclusão, acontecem na mesma seção crítica do `jsonfile` (o mutex do repositório) e, no MongoDB, no mesmo `UpdateOne` ou `DeleteOne`. Duas atualizações simultâneas com a mesma `version` não podem as duas responder `200`. Duas exclusões simultâneas com a mesma `version` removem a flag uma vez só. No MongoDB, a exclusão que encontra a flag já ausente responde `404`. No `jsonfile`, essa exclusão responde `204`, o mesmo status de flag inexistente.
- No MongoDB, toda atualização usa filtro `project + flag_name + id + version`, inclusive com `force`. Documento antigo com campo ausente ou `version` 0 casa com a primeira atualização de `"version": 1` pelo filtro `version: {$in: [1, 0, null]}`. Documento sem `id` casa por `id: {$in: [<UUID zero>, null]}`. `MatchedCount` 0 devolve `ErrVersionMismatch`.
- No MongoDB, exclusão sem `force` usa o mesmo filtro. Se `DeletedCount` for 0 e o documento ainda existir, o service relê e devolve conflito. Exclusão com `force` chama `DeleteFF`, que filtra só `project + flag_name`.
- Nenhum arquivo de `internal/contenthub` muda.

### Serviço

- `internal/featureflag/featureflag_service.go`: `CreateOrUpdate` recebe o `Entity` com o `id` e a `version` lidos e o flag `force`, e devolve o `Entity` salvo. Flag ausente segue em `create`. Flag existente segue em `update`. Se outra escrita entra entre a leitura e a gravação (`ErrVersionMismatch` ou `ErrFlagExists`), o service relê e tenta de novo, com no máximo 3 tentativas no total. Se as 3 falharem, a API responde `500` e nada é gravado.
- Criação: flag ausente, grava `id` novo e `version` 1. Sem `force`, `id` ou `version` no body de uma flag ausente devolve `NotFoundError`.
- Atualização sem `force`: só grava se o `id` persistido e a `version` persistida, já normalizada para 1 quando vier 0, forem iguais aos recebidos. `version` 0 conta como marca ausente. Sucesso incrementa `version` em 1. `keepStrategy` permanece.
- Atualização com `force`: não compara `id` e `version` do body, mas grava com `SaveFFIfVersion` sobre a `version` que o service leu. Assim uma escrita com `force` e outra sem `force` nunca gravam a mesma `version`.
- Conflito devolve o `Entity` atual, sem gravar e sem auditar.
- `RemoveFeatureFlag` recebe o `id` e a `version` lidos e o flag `force`. Flag ausente segue o `DeleteFF` atual. Flag existente sem `force` só apaga se o `id` e a `version` persistida, já normalizada, forem iguais aos recebidos. `version` 0 conta como marca ausente. Flag existente com `force` apaga sem comparar. Conflito devolve o `Entity` atual, sem apagar e sem auditar.
- `GetFeatureFlagBySDK` devolve o `Entity` com `active` já avaliado e a `version` normalizada do registro.
- Auditoria continua best-effort depois da escrita aceita, como hoje.

Assinaturas:

```go
func (ff Service) CreateOrUpdate(ctx context.Context, project string, incoming Entity, keepStrategy bool, force bool) (Entity, error)

func (ff Service) RemoveFeatureFlag(ctx context.Context, project, key string, flagID uuid.UUID, version Version, force bool) error

func (ff Service) GetFeatureFlagBySDK(ctx context.Context, project, key string, sessionID string) (Entity, error)
```

### Handler e DTO

- `internal/featureflag/featureflag_handle.go`: `createOrUpdate` lê `r.URL.Query().Get("force") == "true"` e passa o `Entity` de `ToDomain`, já com `ID` e `Version`. Sucesso escreve `200` e JSON do `Entity` salvo. Conflito escreve `409` e JSON do `Entity` atual. `delete` lê o mesmo `force`, lê `id` e `version` do JSON quando o body existe, e chama `RemoveFeatureFlag`. Sucesso escreve `204`. Conflito escreve `409` e JSON do `Entity` atual. `getAll` já serializa `Entity`. `get` passa `id` e `version` em `DtoFromDomain`. `getFeatureFlagBySDK` escreve o JSON de `SdkResponse` (`status` booleano e `version`) a partir de `flag.Active` e `flag.Version`.
- `internal/featureflag/featureflag_dto.go`: `Dto` ganha `ID uuid.UUID \`json:"id"\`` e `Version int \`json:"version"\``. `ToDomain` copia os dois para o `Entity`, e o `id` novo da criação é gerado no service. O `DELETE` lê só `id` e `version`.
- `errorutils.WriteHTTP` continua texto puro. O `409` desta spec não passa por ele, porque o body é o registro JSON.
- `Content-Type` do `200` e do `409` é `application/json`.

### Dashboard, Bruno, site, SDK

- `internal/dashboard/static/app.js`: `state.flags` guarda `id` e `version`. `saveFlag(payload, readFlag)` coloca `payload.id` e `payload.version` quando `readFlag` existe. Criação chama `saveFlag` sem `readFlag`. Edição e `toggleFlag` passam a flag lida. `deleteFlag` envia `id` e `version` no JSON. `fetchJSON` em `409` e `404` continua lançando erro. O submit do modal mostra `formError`. O toggle e o delete usam `alert`. Os três recarregam `loadFlags` depois do `409` e do `404`. No modal, `refreshEditModalAfterConflict` não preenche o formulário de novo.
- `.bruno/feature-flags/save-flag.yml`, `save-percent-flag.yml`, `save-session-flag.yml`: o script anterior à requisição lê a flag e, se ela existir, coloca `id` e `version` no JSON. O `bru.sendRequest` usa callback, porque sem ele o `404` lança erro. A asserção de sucesso passa de `204` para `200`. Criação continua sem `id` e sem `version` no body e também espera `200`.
- `.bruno/feature-flags/delete-flag.yml`: o script anterior à requisição lê a flag e, se ela existir, envia `id` e `version` no JSON. A asserção de sucesso continua `204`.
- `.bruno/feature-flags/list-flags.yml`, `get-flag.yml`, `get-flag-for-sdk.yml`: a documentação passa a citar `version`. A asserção de `get-flag-for-sdk.yml` passa a aceitar `version` numérica junto de `status`.
- `site/feature-flags.html`: o `PATCH` deixa de ser descrito como resposta sem corpo. Entram `200`, `id` e `version` no JSON, `404`, `409` e `force=true`. O `DELETE` passa a enviar `id` e `version` no JSON e a documentar `409` e `force=true`.
- SDK Go: `sdk/featureflag.Flag` ignora campo JSON desconhecido. Esta entrega não muda a assinatura do SDK. O poll de `GET /featureflag/{project}/all` continua válido com `version` a mais. `GET /featureflag/{project}/sdk/{key}` não é chamado pelo SDK Go atual.
- `examples/featureflag/main.go` só lê pelo SDK. Sem mudança de chamada.
- `AGENTS.md`: a arquitetura de poll e auth não muda. Sem edição obrigatória nesta spec.

## 7. Impactos

- Breaking change de escrita: `PATCH` de atualização de flag sem `id` ou sem `version` no body responde `409`, salvo `force=true`. Automação com `SERVICE_CLIENT_AT`, Bruno e o `/dashboard` precisam enviar o `id` e a `version` lidos.
- Breaking change de exclusão: `DELETE` de flag existente sem `id` ou sem `version` no body responde `409`, salvo `force=true`.
- Breaking change de sucesso do `PATCH` de flag: a resposta passa a ser `200` com body. Hoje responde `204`.
- Leitura de flag ganha campo `version`, e `GET /featureflag/{project}/{key}` ganha também `id`. Cliente JSON que ignora campo desconhecido segue igual. O SDK Go já ignora. `GET /featureflag/{project}/sdk/{key}` ganha `version` ao lado de `status`.
- Sucesso do `DELETE` continua `204`.
- Auth igual.
- Content Hub igual.
- Conflito: o cliente recebe `409` e o registro atual, relê e decide se grava ou apaga de novo.
- Log: o conflito segue o caminho HTTP normal. Sem lock em memória.
- Dado antigo sem `version` continua legível como `version` 1. A primeira atualização grava `version` 2. A primeira exclusão com `version` 1 apaga o documento.

## 8. BDD

O comportamento está em [008-recusa-de-edicao-desatualizada.feature](008-recusa-de-edicao-desatualizada.feature).

| ID | Cenário |
| --- | --- |
| 008-01 | Criação de flag sem version no body grava version 1 |
| 008-02 | Atualização de flag com version atual incrementa version e devolve o registro salvo |
| 008-03 | Atualização de flag com version velha responde 409 com o registro atual |
| 008-04 | PATCH de flag com force=true grava mesmo com version velha |
| 008-05 | GET da listagem de flags devolve version |
| 008-06 | GET da flag por chave devolve id e version |
| 008-07 | Documento antigo de flag sem version aceita atualização com version 1 |
| 008-17 | PATCH de flag sem auth responde 401 |
| 008-19 | Documento antigo de flag sem version é lido com version 1 |
| 008-20 | Atualização de flag sem version no body responde 409 com o registro atual |
| 008-22 | GET /featureflag/{project}/sdk/{key} devolve status e version |
| 008-23 | Dashboard edita flag enviando version lida no JSON |
| 008-24 | Dashboard em 409 recarrega a lista e mantém o que foi digitado |
| 008-26 | DELETE de flag com version atual responde 204 |
| 008-27 | DELETE de flag com version velha responde 409 com o registro atual |
| 008-28 | DELETE de flag sem version no body responde 409 com o registro atual |
| 008-29 | DELETE de flag com force=true apaga mesmo com version velha |
| 008-30 | Documento antigo de flag sem version aceita DELETE com version 1 |
| 008-31 | Dashboard apaga flag enviando version lida no JSON |
| 008-32 | Dashboard em 409 no delete recarrega a lista da flag |
| 008-33 | PATCH de flag apagada responde 404 e não recria a flag |
| 008-34 | PATCH com id de flag apagada e recriada responde 409 |
| 008-35 | DELETE com id de flag apagada e recriada responde 409 |
| 008-36 | PATCH e DELETE de flag sem id no body respondem 409 |
| 008-37 | PATCH com force=true não reaproveita a version de outra escrita |
| 008-38 | Dashboard em 404 recarrega a lista e avisa que a flag foi apagada |

Os identificadores `008-08` a `008-16`, `008-18`, `008-21` e `008-25` saíram desta entrega e não voltam a outro comportamento.

## 9. Rollout

Sobe o servidor primeiro. Cliente de escrita, Bruno, `/dashboard` e qualquer automação de `PATCH /featureflag/{project}` ou `DELETE /featureflag/{project}/{key}` passam a enviar `id` e `version` no JSON. A flag pode usar `?force=true` enquanto o cliente não envia os dois.

Não há migração de arquivo nem de collection. Documento antigo sem `version` é lido como `version` 1.

Rollback do servidor volta a aceitar `PATCH` de flag sem `version` e volta `204` no `PATCH`. Volta a aceitar `DELETE` sem `version`. Campo `version` extra no JSON de leitura é ignorado pelo SDK atual.

Se só o cliente novo subir contra servidor antigo, `id` e `version` no body são ignorados e a sobrescrita silenciosa continua. Se só o servidor novo subir, atualização ou exclusão de flag sem `id` ou `version` no body responde `409`, salvo `force=true`. O `/dashboard` antigo, sem os dois no JSON, deixa de conseguir editar ou apagar flag até receber esta entrega ou até o cliente usar `force=true`.

## 10. Questões em aberto

Nenhuma.

## 11. Débitos aceitos

- Content Hub permanece last-write-wins nesta entrega.
- O servidor não informa quem gravou por último. Isso fica no histórico do issue 9.
- Sem lock de edição. Duas pessoas podem abrir o mesmo registro. Só a segunda escrita ou exclusão é recusada.
