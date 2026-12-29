# 010 — Histórico com valor antes e depois

- **Status:** Implementada
- **Autor:** IsaacDSC
- **Data:** 2026-12-29
- **RFC relacionada:** [RFC 002](../rfc/002-historico-com-valor-antes-e-depois.md)
- **Specs relacionadas:** [003](003-login-e-trilha-de-auditoria.md), [008](008-recusa-de-edicao-desatualizada.md), [009](009-painel-em-react-embutido-no-binario.md)
- **BDD:** [010-historico-com-valor-antes-e-depois.feature](010-historico-com-valor-antes-e-depois.feature)

## 1. Contexto e problema

`internal/audit.Service.RecordChange` grava, depois de uma criação, atualização ou remoção bem-sucedida, quem, a ação, o domínio, o project, a chave e o horário. `audit.Entity` não guarda o valor antes nem o valor depois. `audit.Adapter` só tem `Record`. O arquivo é `data/audit_log.json`. No MongoDB a collection é `audit_log`, com índice não único em `created_at`.

`featureflag.Service.recordChange` e `contenthub.Service.recordChange` chamam o auditor depois da escrita de negócio. A falha vai para o log e a escrita continua válida. A leitura de flag, a leitura de conteúdo e o incremento de contador de estratégia não chamam `RecordChange`. Alteração de usuário também não entra.

Não existe rota de consulta. `AGENTS.md` descreve `internal/audit` como trilha sem rotas. A página da flag em `web/src/pages/FlagPage.tsx` tem as abas Visão geral e Métricas. A spec 009 deixou o histórico por flag para a issue 15.

`GET /featureflag/{project}/{key}` usa `RequireServiceOrLogin`, `requirePasswordChanged` e `requireProjectAccess`. `GET /contenthub/{key}` usa `RequireServiceOrLogin` e `requirePasswordChanged`. `RequireServiceOrLogin` recusa `SDK_CLIENT_AT` com `401`. A escrita de conteúdo continua atrás de `RequireAdmin`.

Restrições que o código já impõe: auth por rota, corpo limitado a 1 MiB, persistência `jsonfile` e `mongodb`, SDK sem importar `internal/`, JSON de handler só por `errorutils.WriteJSON` e erro só por `errorutils.WriteHTTP`.

## 2. Objetivos e não-objetivos

**Objetivos**
- Gravar, em cada alteração de flag e de Content Hub que hoje chama `RecordChange`, o instantâneo antes e o instantâneo depois no `audit_log`.
- Na criação, gravar `before` nulo. Na remoção, gravar `after` nulo.
- Expor `GET /featureflag/{project}/history/{key}` com a mesma permissão de `GET /featureflag/{project}/{key}`.
- Expor `GET /contenthub/history/{key}` com a mesma permissão de `GET /contenthub/{key}`.
- Paginar as duas consultas com `page`, `limit` e `total_pages`, da entrada mais recente para a mais antiga.
- Devolver em cada entrada só `email`, `action`, `created_at`, `before` e `after`.
- Manter consultável o histórico de flag ou conteúdo apagado, inclusive depois de recriar o mesmo nome ou a mesma chave.
- Devolver lista vazia quando o nome ou a chave nunca teve evento.
- Responder as duas rotas com `REPOSITORY_TYPE=jsonfile` e com `REPOSITORY_TYPE=mongodb`.
- Mostrar a aba Histórico em `/dashboard/flags/{project}/{flag}/history`, com quem, quando e a ação. O antes e o depois abrem ao clicar na entrada.
- Manter a gravação da trilha em melhor-esforço: falha na trilha não desfaz a escrita de negócio.

**Não-objetivos**
- Segunda collection ou segundo arquivo de histórico.
- `GET /audit` global e tela de Content Hub. A issue 19 continua fora.
- O restante da issue 15 que esta aba não cobre.
- Auditar leitura, contador de estratégia ou alteração de usuário.
- Reverter flag ou conteúdo a partir de uma entrada.
- Retenção ou expurgo.
- Tornar a trilha transacional com a escrita de negócio.
- Mudar o contrato das rotas de escrita, das leituras atuais ou do SDK.

## 3. Solução

O `audit_log` continua sendo a única fonte, nos dois armazenamentos. Cada evento novo acrescenta `before` e `after` e não reescreve evento antigo. As rotas de histórico leem só essa fonte, filtram domínio, project e chave, ordenam e paginam. A página da flag ganha a aba Histórico. O Content Hub ganha a rota e não ganha tela.

## 4. Fluxo

```mermaid
sequenceDiagram
    participant Cliente
    participant API
    participant Servico
    participant Registro
    participant Trilha as audit_log
    Cliente->>API: PATCH ou DELETE da flag ou do conteudo
    API->>Servico: grava a alteracao
    Servico->>Registro: le o registro atual
    Servico->>Registro: grava ou apaga
    Servico->>Trilha: acrescenta o evento com before e after
    API-->>Cliente: resposta da escrita
    Cliente->>API: GET do historico
    API->>Trilha: filtra ordena e pagina
    API-->>Cliente: entries page limit total_pages
```

```mermaid
sequenceDiagram
    participant Pessoa
    participant Painel
    participant API
    Pessoa->>Painel: abre a aba Historico da flag
    Painel->>API: GET /v1/featureflag/checkout/history/checkout_v2
    API-->>Painel: entradas da mais recente para a mais antiga
    Painel-->>Pessoa: quem quando acao before e after
```

A escrita de negócio é a que vale. O evento entra só depois dela ter sucesso. A consulta não altera flag nem conteúdo. Flag ou conteúdo apagado some da leitura atual e continua na rota de histórico. A página da flag some quando a flag é apagada.

## 5. Contratos

As duas rotas também valem sob `/v1`. Não há env nova. O SDK não muda.

### 5.1 `GET /featureflag/{project}/history/{key}`

Auth: `RequireServiceOrLogin`, `requirePasswordChanged` e `requireProjectAccess`, os mesmos de `GET /featureflag/{project}/{key}`.

| Quem | Resultado |
| --- | --- |
| `SERVICE_CLIENT_AT` | `200` |
| Login admin, senha já trocada | `200` |
| Login member, senha já trocada, project liberado | `200` |
| Login member sem o project | `403` e `no access to this project` |
| Login com senha ainda não trocada | `403` e `password change required` |
| `SDK_CLIENT_AT` | `401` |
| Sem token e sem sessão | `401` |

`project` fora de `^[a-z0-9][a-z0-9-]{0,63}$`: `400` e `project is required and must match ^[a-z0-9][a-z0-9-]{0,63}$`. `key` vazio: `400` e `required key params`. A flag não precisa existir. Nome que nunca teve evento, ou flag apagada, não vira `404`.

Query:

| Parâmetro | Omitido | Recusa |
| --- | --- | --- |
| `page` | `1` | inteiro menor que 1, ou texto que não é inteiro: `400` e `invalid history query` |
| `limit` | `50` | inteiro fora de 1 a 200, ou texto que não é inteiro: `400` e `invalid history query` |

`limit` não é cortado para 200. `page` acima de `total_pages` responde `200` com `entries` vazio e os mesmos `page`, `limit` e `total_pages`. Sem entradas, `total_pages` é `0`, então a página 1 devolve `entries` vazio.

Sucesso: `200`.

```json
{
  "entries": [
    {
      "email": "ana@example.com",
      "action": "updated",
      "created_at": "2026-12-29T19:00:00Z",
      "before": {
        "id": "11111111-1111-1111-1111-111111111111",
        "project": "checkout",
        "flag_name": "checkout_v2",
        "strategy": { "with_strategy": true, "session_id": {}, "percent": 10, "qtd_call": 0 },
        "active": true,
        "created_at": "2026-12-29T18:00:00Z",
        "version": 1
      },
      "after": {
        "id": "11111111-1111-1111-1111-111111111111",
        "project": "checkout",
        "flag_name": "checkout_v2",
        "strategy": { "with_strategy": true, "session_id": {}, "percent": 50, "qtd_call": 0 },
        "active": true,
        "created_at": "2026-12-29T18:00:00Z",
        "version": 2
      }
    }
  ],
  "page": 1,
  "limit": 50,
  "total_pages": 1
}
```

`created_at` sai em RFC 3339. `action` é `created`, `updated` ou `deleted`. O token de serviço grava `email` `service-account`. A entrada não devolve `id`, `domain`, `project` nem `entity_key`.

`before` e `after` da flag levam o instantâneo gravado: `id`, `project`, `flag_name`, `strategy`, `active`, `created_at` e `version`. `strategy` usa os campos JSON já gravados na flag: `with_strategy`, `session_id`, `percent` e `qtd_call`. A consulta não recalcula a estratégia e não devolve o `active` avaliado para uma sessão. Criação: `before` é `null`. Remoção: `after` é `null`. Evento gravado antes desta entrega: os dois são `null`. `entries` vazio é `[]`.

Ordem: `created_at` decrescente. Empate de horário desempata pelo `id` do evento, também decrescente, comparando o UUID no texto canônico. O `id` não sai na resposta.

Falha de leitura da trilha: `500` e `internal server error`.

### 5.2 `GET /contenthub/history/{key}`

Auth: `RequireServiceOrLogin` e `requirePasswordChanged`, os mesmos de `GET /contenthub/{key}`. Qualquer login válido consulta, inclusive member. A escrita de conteúdo continua exigindo `RequireAdmin`.

| Quem | Resultado |
| --- | --- |
| `SERVICE_CLIENT_AT` | `200` |
| Login admin ou member, senha já trocada | `200` |
| Login com senha ainda não trocada | `403` e `password change required` |
| `SDK_CLIENT_AT` | `401` |
| Sem token e sem sessão | `401` |

A chave vem só de `PathValue("key")`. `?key=` não troca a chave desta rota. Chave vazia: `400` e `required key params`. Conteúdo apagado continua consultável. Chave que nunca teve evento devolve lista vazia. `page`, `limit`, ordem, `total_pages` e erros de query são os mesmos da flag.

`before` e `after` do conteúdo levam `id`, `key`, `value`, `description`, `active`, `created_at`, `session_strategy` e `balancer_strategy`, no JSON que `GET /contenthub/{key}` já usa. Criação, remoção e evento antigo seguem a mesma regra de `null` da flag.

```json
{
  "entries": [
    {
      "email": "service-account",
      "action": "created",
      "created_at": "2026-12-29T19:00:00Z",
      "before": null,
      "after": {
        "id": "22222222-2222-2222-2222-222222222222",
        "key": "banner",
        "value": "novo",
        "description": "texto",
        "active": true,
        "created_at": "2026-12-29T19:00:00Z",
        "session_strategy": [{ "session_id": "default", "response": "novo" }],
        "balancer_strategy": []
      }
    }
  ],
  "page": 1,
  "limit": 50,
  "total_pages": 1
}
```

### 5.3 Painel

A rota da tela é `/dashboard/flags/{project}/{flag}/history`. A aba Histórico fica ao lado de Visão geral e Métricas, e só aparece enquanto a página consegue carregar a flag. Cada entrada mostra o email, o horário e a ação. O antes e o depois ficam fechados e só aparecem quando a pessoa abre essa linha. A aba pede `limit=50` e a página atual, começando em 1. Com mais de uma página, Anterior e Próxima mudam a página. Histórico vazio mostra `Esta flag ainda não tem alterações registradas.` Entrada com `before` e `after` nulos mostra `Esta entrada não tem o valor antes e o valor depois.` Quando o instantâneo é `null`, o lugar dele mostra `Sem valor`. A ação aparece como `Criada`, `Alterada` ou `Removida`. O painel não ganha tela de histórico de conteúdo.

## 6. Detalhes de implementação

### 6.1 Entidade e gravação — `internal/audit`

`audit.Entity` ganha `Before` e `After` como `json.RawMessage`, com tags `json` e `bson` `before` e `after`. `nil` grava e lê como ausência e a consulta devolve JSON `null`.

```go
Record(ctx context.Context, entry Entity) error
History(ctx context.Context, domain, project, entityKey string, page, limit int) (entries []Entity, total int, err error)
```

`Record` continua append. No arquivo, relê a lista, acrescenta e regrava. No MongoDB, `InsertOne` passa a incluir `before` e `after`. Evento antigo não é atualizado.

```go
func (s Service) RecordChange(ctx context.Context, action, project, entityKey string, before, after json.RawMessage) error
func (s Service) History(ctx context.Context, project, entityKey string, page, limit int) (HistoryPage, error)
```

`RecordChange` continua lendo o email do contexto, gerando `uuid.New()` e `time.Now()`, e gravando o domínio fixo do serviço. `History` usa esse mesmo domínio. `HistoryPage` leva `Entries`, `Page`, `Limit` e `TotalPages`. Cada entrada pública leva só `Email`, `Action`, `CreatedAt`, `Before` e `After`.

`total_pages` é `0` quando `total` é `0`. Nos outros casos é o teto de `total / limit`. Se `page` é maior que `total_pages`, `Entries` volta vazio.

`ParseHistoryQuery` lê `page` e `limit`. Ausente usa o padrão. Valor que não é inteiro, `page` menor que 1 ou `limit` fora de 1 a 200 devolve `invalid history query`.

### 6.2 Repositório jsonfile — `internal/audit/audit_repository.go`

`History` lê `data/audit_log.json`, filtra `domain`, `project` e `entity_key`, ordena por `created_at` decrescente e `id` decrescente, e corta a página. A lista inteira é relida a cada consulta. Arquivo ausente ou vazio equivale a zero entradas. Documento antigo sem `before` e `after` entra na lista com os dois nulos.

### 6.3 Repositório MongoDB — `internal/audit/audit_repository_mongodb.go`

`NewMongoDBAuditRepository` mantém o índice de `created_at` e cria o índice composto não único `domain`, `project`, `entity_key`, `created_at` com `mongodb.CreateCompoundIndex`. A consulta filtra esses três primeiros campos, conta o total, ordena `created_at` decrescente e `id` decrescente, e aplica `skip` e `limit`. Documento antigo sem os dois campos devolve `before` e `after` nulos. O instantâneo é gravado com os nomes JSON do contrato, inclusive `strategy.with_strategy`, e não com as chaves BSON minúsculas da collection de flags.

### 6.4 Serviços

`featureflag.Auditor` e `contenthub.Auditor` passam a receber `before` e `after` em `RecordChange` e ganham `History`.

Flag, em `internal/featureflag/featureflag_service.go`:

1. Criação: depois de `CreateFF` com sucesso, `before` é `nil` e `after` é o JSON da entidade gravada, com `id`, `created_at` e `version` 1.
2. Atualização: `before` é o JSON de `current` com `version` já normalizada. `after` é o JSON da entidade devolvida por `applyUpdate`, com a `version` nova e o `created_at` preservado. `409` ou falha de gravação não chama o auditor.
3. Remoção: se `GetFF` achou a flag e a exclusão teve sucesso, `before` é o JSON dessa flag normalizada e `after` é `nil`. Flag já ausente continua no caminho atual de `DeleteFF` e não grava evento.

Conteúdo, em `internal/contenthub/contenthub_service.go`:

1. Criação: depois de `SaveContentHub`, `before` é `nil` e `after` é o JSON da entidade salva, com o `id` e o `created_at` de `NewEntity`.
2. Atualização: `before` é o JSON do registro lido. O serviço preserva `id` e `created_at` antes de salvar. `after` é o JSON da entidade efetivamente salva, já com esses dois campos preservados.
3. Remoção: lê `GetContentHub` antes de apagar. Se o registro existe e a exclusão tem sucesso, `before` é esse JSON e `after` é `nil`. Se a leitura não acha o conteúdo e o `jsonfile` ainda conclui o `DELETE`, o evento sai com `before` e `after` nulos, porque esse `DELETE` já chamava `RecordChange`. No MongoDB, conteúdo ausente continua `404` e não grava evento.

`recordChange` continua best-effort: erro do auditor é logado com `failed to record audit trail` e a escrita de negócio segue. O JSON do instantâneo é montado antes da chamada. Falha ao montar esse JSON também só é logada e não desfaz a escrita.

Os dois serviços ganham `History`, que delega ao auditor do próprio domínio. A consulta de conteúdo passa project vazio.

### 6.5 Handlers

`internal/featureflag/featureflag_handle.go` registra:

```go
"GET /featureflag/{project}/history/{key}": middlewares.RequireServiceOrLogin(handler.requirePasswordChanged(handler.requireProjectAccess(handler.history))),
```

O handler valida o project, exige `key`, chama `audit.ParseHistoryQuery`, chama `Service.History` e responde com `errorutils.WriteJSON`.

`internal/contenthub/contenthub_handle.go` registra:

```go
"GET /contenthub/history/{key}": middlewares.RequireServiceOrLogin(handler.requirePasswordChanged(handler.history)),
```

O segmento fixo `history` vem antes da chave, no mesmo formato de `/sdk/{key}`, para o `ServeMux` não conflitar com a rota do SDK. A rota não usa `contentKey`, então `?key=` não altera o path. `NewRouter` não muda: as rotas continuam nas tabelas dos dois handlers. `NewFeatureFlagHandler` e `NewContenthubHandler` mantêm a assinatura atual.

### 6.6 Painel — `web/`

`web/src/App.tsx` ganha a rota filha `history` em `flags/:project/:flag`. `FlagPage` ganha o `NavLink` Histórico para `history`. `FlagHistoryTab` lê o contexto da flag e renderiza `web/src/components/FlagHistory.tsx`. O componente chama `GET /featureflag/{project}/history/{flag}?page={page}&limit=50` por `session.call`, que já prefixa `/v1` em `web/src/api.ts`. Textos, paginação e estados vazios seguem a seção 5.3. Falha de carga usa o mesmo `LoadError` das outras leituras da página. Flag inexistente continua mostrando `Esta flag não existe neste project.` e não mostra a aba.

### 6.7 Bruno, site e `AGENTS.md`

- `.bruno/feature-flags/history.yml`: `GET /featureflag/{project}/history/{flag}`, com `page` e `limit` opcionais. Auth de serviço ou login. SDK recebe `401`.
- `.bruno/content-hub/history.yml`: `GET /contenthub/history/{key}`, mesma query. Qualquer login válido. Escrita de conteúdo continua admin.
- `site/feature-flags.html`: a tabela de rotas ganha `GET /featureflag/{project}/history/{key}`, com a auth de leitura da flag e a paginação.
- `site/content-hub.html`: a tabela ganha `GET /contenthub/history/{key}`. A nota de autenticação diz que a consulta aceita qualquer login e que a escrita continua só de admin.
- `AGENTS.md`: `internal/audit` deixa de ser descrito como trilha sem rotas. As rotas de histórico ficam nas tabelas de flag e de conteúdo e leem o `audit_log`.

`examples/` e `sdk/` não mudam. Os mocks `noopAuditor` e os `Auditor` de teste acompanham a assinatura nova quando a implementação começar. Esta spec não escreve esses testes.

## 7. Impactos

As rotas novas não mudam o JSON das leituras e escritas atuais. Evento novo no `audit_log` ganha `before` e `after`. Cliente antigo que só lia o arquivo não faz parte do contrato público. Leitor do arquivo passa a ver campos a mais nos eventos novos.

Auth das consultas novas é a da leitura da entidade. Token do SDK recebe `401`. Membro sem o project recebe `403` no histórico da flag e `200` no histórico de conteúdo.

Falha ao gravar o evento deixa a alteração sem histórico e registra `failed to record audit trail`. Falha ao ler a trilha responde `500`. Paginação pode repetir ou pular item se entrar evento novo entre duas páginas.

`jsonfile` e `mongodb` gravam e consultam. Não existe resposta `history_disabled`.

## 8. BDD

O comportamento está em [010-historico-com-valor-antes-e-depois.feature](010-historico-com-valor-antes-e-depois.feature).

| ID | Cenário |
| --- | --- |
| 010-01 | Criar flag grava before nulo e o instantâneo depois |
| 010-02 | Atualizar flag grava o instantâneo antes e o depois com a version nova |
| 010-03 | Apagar flag grava o instantâneo antes e after nulo |
| 010-04 | Criar conteúdo grava before nulo e o instantâneo depois |
| 010-05 | Atualizar conteúdo grava o instantâneo antes e o depois |
| 010-06 | Apagar conteúdo grava o instantâneo antes e after nulo |
| 010-07 | Histórico da flag sai da entrada mais recente para a mais antiga |
| 010-08 | Histórico do conteúdo sai da entrada mais recente para a mais antiga |
| 010-09 | Consulta sem page e sem limit usa a página 1 e o limite 50 |
| 010-10 | Página e limite pedidos recortam o histórico |
| 010-11 | Limite 200 é aceito |
| 010-12 | Histórico sem entradas devolve total_pages 0 |
| 010-13 | Página acima de total_pages devolve entries vazio |
| 010-14 | Flag apagada continua com histórico consultável |
| 010-15 | Flag recriada com o mesmo nome mantém os dois ciclos |
| 010-16 | Nome de flag que nunca teve evento devolve lista vazia |
| 010-17 | Conteúdo apagado continua com histórico consultável |
| 010-18 | Conteúdo recriado com a mesma chave mantém os dois ciclos |
| 010-19 | Chave de conteúdo que nunca teve evento devolve lista vazia |
| 010-20 | Evento antigo devolve before e after nulos |
| 010-21 | Token de serviço consulta o histórico da flag |
| 010-22 | Login admin consulta o histórico da flag |
| 010-23 | Member consulta o histórico da flag do project liberado |
| 010-24 | Member sem o project recebe 403 no histórico da flag |
| 010-25 | Token do SDK recebe 401 no histórico da flag |
| 010-26 | Histórico da flag sem credencial recebe 401 |
| 010-27 | Login sem trocar a senha recebe 403 no histórico da flag |
| 010-28 | Member consulta o histórico do conteúdo |
| 010-29 | Token do SDK recebe 401 no histórico do conteúdo |
| 010-30 | Project inválido recebe 400 no histórico da flag |
| 010-31 | Limite fora de 1 a 200 recebe 400 |
| 010-32 | Page menor que 1 recebe 400 |
| 010-33 | Page ou limit que não é inteiro recebe 400 |
| 010-34 | jsonfile grava e responde as rotas de histórico |
| 010-35 | mongodb grava e responde as rotas de histórico |
| 010-36 | Falha ao gravar a trilha não desfaz a alteração da flag |
| 010-37 | Falha ao gravar a trilha não desfaz a alteração do conteúdo |
| 010-38 | Leitura de flag não acrescenta entrada no histórico |
| 010-39 | Leitura de conteúdo pelo SDK não acrescenta entrada no histórico |
| 010-40 | PATCH de flag recusado com 409 não acrescenta entrada |
| 010-41 | A página da flag mostra a aba Histórico |
| 010-42 | A aba mostra quem, quando, a ação e o antes e o depois |
| 010-43 | A aba de flag sem evento mostra o histórico vazio |
| 010-44 | A aba mostra entrada antiga sem o valor antes e depois |
| 010-45 | A aba avança e volta a página do histórico |
| 010-46 | Flag apagada não abre a aba Histórico |
| 010-47 | Member consulta o histórico do conteúdo e continua sem poder gravar |
| 010-48 | Empate de horário desempata pelo id do evento |
| 010-49 | A entrada não devolve id, domain, project nem entity_key |
| 010-50 | Limite 1 separa a entrada mais recente da anterior |
| 010-51 | Histórico do conteúdo sem credencial recebe 401 |
| 010-52 | Login sem trocar a senha recebe 403 no histórico do conteúdo |
| 010-53 | Token de serviço consulta o histórico do conteúdo |
| 010-54 | Conflito de exclusão de flag não acrescenta entrada |

## 9. Rollout

Sobe o servidor e o painel juntos. Não há env nova e não há migração: evento antigo continua no `audit_log` e a consulta devolve `before` e `after` nulos. O índice composto do MongoDB é criado na subida do repositório de auditoria.

Rollback do servidor tira as rotas novas. Campos `before` e `after` já gravados permanecem no arquivo e na collection. O servidor antigo ignora esses campos ao ler a trilha e volta a gravar evento sem eles. Rollback só do painel esconde a aba e deixa as rotas no ar. Painel novo contra servidor antigo recebe `404` na consulta e a aba mostra a falha de carga.

SDK, exemplos e clientes das rotas atuais não precisam mudar.

## 10. Questões em aberto

Nenhuma.

## 11. Débitos aceitos

- Evento gravado antes desta entrega continua sem valor antes e depois. A consulta devolve os dois nulos.
- A gravação continua melhor-esforço. Alteração válida pode ficar sem evento, e o log registra `failed to record audit trail`.
- Não há retenção. O `audit_log` cresce com cada alteração.
- Página pode repetir ou pular entrada se chegar evento novo durante a navegação.
- O arquivo JSON relê a lista inteira do `audit_log` para filtrar e paginar. A consulta fica mais lenta quando a trilha cresce nesse modo.
- A página da flag apagada não mostra o histórico. A consulta desse nome fica só na rota.
