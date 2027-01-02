# 013 — Granularidade de permissões de usuários

- **Status:** Implementada
- **Autor:** IsaacDSC
- **Data:** 2026-12-31
- **RFC relacionada:** [RFC 003](../rfc/003-granularidade-de-permissoes-de-usuarios.md)
- **Specs relacionadas:** [003](003-login-e-trilha-de-auditoria.md), [008](008-recusa-de-edicao-desatualizada.md), [009](009-painel-em-react-embutido-no-binario.md)
- **BDD:** [013-granularidade-de-permissoes-de-usuarios.feature](013-granularidade-de-permissoes-de-usuarios.feature)

O número 013 evita colidir com as specs 010, 011 e 012, que já existem em outras branches.

## 1. Contexto e problema

Hoje `internal/user/user.go` só conhece `admin` e `member`. `admin` acessa todos os projects. `member` acessa a lista `projects` e, nesses projects, lê e escreve flag. `POST /users` e `PATCH /users/{email}` em `internal/user/user_handle.go` exigem login e papel admin. `GET /me` devolve `role` e `projects`.

As rotas de flag em `internal/featureflag/featureflag_handle.go` checam só o acesso ao project. Quem entra no project escreve flag. O Content Hub em `internal/contenthub/contenthub_handle.go` deixa qualquer login ler e só admin escrever. As métricas em `internal/flagmetrics/handle.go` seguem o acesso ao project.

A auth de máquina está em `internal/middlewares/middlewares.go`. `SERVICE_CLIENT_AT` escreve qualquer project e o Content Hub. `SDK_CLIENT_AT` lê qualquer project e o Content Hub. O header `Authorization` leva o token cru. O SDK manda esse header em `sdk/featureflag/sdk.go` e `sdk/contenthub/sdk.go`.

`internal/env/env.go` exige `SECRET_KEY`, `SERVICE_CLIENT_AT` e `SDK_CLIENT_AT`. O boot em `cmd/flaguinho/main.go` chama `SeedFirstAdmins` quando não há usuário.

O painel em `web/src/session.tsx` trata `role` como `admin` ou `member`. A tela de usuários está em `web/src/pages/UsersPage.tsx`.

A RFC 003 troca isso por papel por project, dois caminhos de auth e segredo de máquina em JSON no ambiente.

Restrições que o código já impõe: auth por rota, corpo de 1 MiB, `jsonfile` e `mongodb`, SDK sem importar `internal/`.

## 2. Objetivos e não-objetivos

**Objetivos**

- Gravar e devolver `owner` e `grants`, com papel `viewer`, `writer` ou `admin` por project.
- Recusar escrita de flag quando o papel daquele project não permite.
- Deixar o writer criar flag, inclusive com estratégia, e só ativar ou desativar depois.
- Deixar admin do project e owner fazerem a escrita completa da flag.
- Separar auth do SDK, pelo JSON do ambiente, da auth do backoffice, pelo login e pelo banco de usuários.
- Aceitar `PROJECT_SDK_SECRETS` como JSON obrigatório, admitindo `{}`.
- Fazer qualquer segredo de `PROJECT_SDK_SECRETS` ler o Content Hub, e fechar a escrita de máquina do Content Hub.
- Migrar contas antigas na subida do servidor, antes de atender pedido, e também com `go run ./cmd/flaguinho-seed` e `make seed`.
- Ajustar painel, SDK, exemplos, Bruno, site e ambiente local a esse contrato.

**Não-objetivos**

- Cadastro próprio de project.
- Content Hub com project.
- Encerrar sessão ao remover usuário.
- Aprovação de mudança em produção.
- Rota nova de histórico. Se a rota existir, ela segue a leitura da flag.
- Guardar segredo de máquina no banco.

## 3. Solução

A conta passa a ter `owner` e `grants`. O handler de flag passa a checar o papel daquele project, além do vínculo. O SDK autentica com o segredo do project e só lê flag, lê Content Hub e grava métrica. A escrita de flag fica no login. O backoffice continua no cookie de sessão. O seed regrava usuário antigo. O painel mostra a ação conforme o papel daquele project.

## 4. Fluxo

```mermaid
sequenceDiagram
    participant SDK
    participant API
    participant Env as Ambiente
    SDK->>API: GET /featureflag/checkout/all com o segredo de checkout
    API->>Env: confere PROJECT_SDK_SECRETS
    API-->>SDK: 200 com as flags de checkout
    SDK->>API: GET /featureflag/billing/all com o segredo de checkout
    API-->>SDK: 401
```

```mermaid
sequenceDiagram
    participant Painel
    participant API
    participant Banco
    Painel->>API: PATCH /featureflag/checkout com a sessão
    API->>Banco: lê owner e grants
    API-->>Painel: 403 se o papel de checkout for viewer
```

```mermaid
flowchart TD
    seed[Subida ou make seed] --> le[Lê usuários]
    le --> admin[admin ou papel vazio vira owner]
    le --> member[member vira writer em cada project]
    admin --> grava[Regrava owner e grants]
    member --> grava
```

## 5. Contratos

O header `Authorization` continua com o segredo cru, sem `Bearer`. Toda rota abaixo também vale sob `/v1`.

### Variáveis

| Nome | Obrigatória | Valor | Se faltar ou for inválida |
| --- | --- | --- | --- |
| `PROJECT_SDK_SECRETS` | sim | JSON objeto `project` → segredo, por exemplo `{"checkout":"sdk-checkout"}`. `{}` é válido | o processo não sobe |
| `SDK_CLIENT_AT` | não | deixa de ser lido | — |
| `SERVICE_CLIENT_AT` | não | deixa de ser lido | — |

`SECRET_KEY` continua obrigatório. Segredo vazio no JSON, project repetido com outro valor, ou JSON que não é objeto de strings impede a subida.

### Usuário

`GET /me` e `GET /users` devolvem:

```json
{
  "email": "ana@example.com",
  "owner": false,
  "grants": [{"project": "checkout", "role": "writer"}],
  "must_change_password": false
}
```

Owner devolve `"owner": true` e `"grants": []`. `role` e `projects` saem da resposta.

`POST /users` recebe `email`, `password`, `owner` e `grants`. `PATCH /users/{email}` recebe `owner` e `grants`. Papel fora de `viewer`, `writer` e `admin`, project inválido ou grant repetido responde `400`.

| Quem chama | Pode |
| --- | --- |
| Owner | criar qualquer conta, inclusive outro owner; listar todas; alterar grants e owner; apagar conta; forçar troca de senha |
| Admin de um project | criar conta com `owner` falso e grants só de `viewer` ou `writer` nos projects em que é admin; listar quem tem grant nesses projects; alterar só esses grants; tirar o grant daquele project |
| Writer e viewer | `403` e `no permission for this action` nas rotas de usuário |

Admin que tenta conceder `admin`, marcar `owner`, apagar conta ou forçar senha recebe `403` e `no permission for this action`. O último owner não pode ser apagado nem perder `owner`: `409` e `cannot remove the last remaining owner`. As rotas de usuário continuam só com login, senha já trocada, salvo `GET /me` e `PATCH /me/password`.

### Feature flag humana

Login com senha já trocada.

| Papel no project | Lê flag e métrica | Cria flag | Ativa ou desativa | Edita estratégia ou apaga |
| --- | --- | --- | --- | --- |
| viewer | sim | não | não | não |
| writer | sim | sim | sim | não |
| admin | sim | sim | sim | sim |
| owner | sim, em qualquer project | sim | sim | sim |

Sem grant e sem ser owner: `403` e `no access to this project`. Com grant, mas papel insuficiente: `403` e `no permission for this action`.

Criação de writer pode trazer `strategy`. Alteração de writer que traga `strategy` responde `403` e `no permission for this action`, e a flag não muda. Alteração e exclusão continuam exigindo `id` e `version`, como a spec 008.

Quem já é writer ou admin em algum project, e o owner, cria a primeira flag de um project que ainda não existe. Viewer e conta sem grant recebem `403` e `no permission for this action`. Quem cria essa primeira flag ganha grant `admin` nesse project. O owner não ganha grant.

`GET /featureflag/projects` lista, para quem não é owner, só os projects do próprio grant.

### Feature flag de máquina

| Rota | Segredo |
| --- | --- |
| `GET /featureflag/{project}/all` | `PROJECT_SDK_SECRETS[project]` ou login com leitura |
| `GET /featureflag/{project}/sdk/{key}` | `PROJECT_SDK_SECRETS[project]` |
| `GET /featureflag/{project}/metrics/status` e `POST /featureflag/{project}/metrics` | `PROJECT_SDK_SECRETS[project]` ou login com leitura |
| `GET /featureflag/{project}/metrics/{flag}` | login com leitura |
| `GET /featureflag/{project}/{key}`, `PATCH /featureflag/{project}`, `DELETE /featureflag/{project}/{key}`, `GET /featureflag/projects` | login com o papel da tabela acima |

Segredo de outro project ou token antigo `sdk` ou `service`: `401`. O segredo do SDK não cria, altera nem apaga flag. As rotas `/sdk/{key}` continuam para quem lê uma flag por HTTP; o SDK Go não as chama.

O SDK Go chama hoje:

- `GET /featureflag/{project}/all`
- `GET /featureflag/{project}/metrics/status`
- `POST /featureflag/{project}/metrics`
- `GET /contenthubs`

### Content Hub

Leitura humana continua para qualquer login com senha trocada. Escrita humana só para owner: os demais logins recebem `403` e `no permission for this action`.

`GET /contenthubs` e `GET /contenthub/sdk/{key}` aceitam qualquer valor de `PROJECT_SDK_SECRETS`. `PATCH /contenthub` e `DELETE /contenthub/{key}` não aceitam segredo de máquina: `401`.

### SDK

`WithToken` continua com a mesma assinatura. A aplicação passa o segredo daquele project, o mesmo que está em `PROJECT_SDK_SECRETS`. O SDK do Content Hub passa qualquer um desses segredos. Token recusado continua erro de leitura, e o cache anterior permanece.

### Seed

Na subida, depois de `SeedFirstAdmins` e antes de atender pedido, o servidor chama a mesma migração. Se ainda houver conta `admin`, `member` ou sem papel, regrava `admin` e papel vazio como owner, e `member` como writer em cada project da lista antiga. Se a regravação falhar, o servidor não sobe. `go run ./cmd/flaguinho-seed` e `make seed` fazem a mesma troca. Rodar de novo não muda conta já migrada. A leitura ainda traduz conta antiga sem gravar, para o caso de um registro legado aparecer depois da subida.

## 6. Detalhes de implementação

- `internal/user/user.go`: `Entity` ganha `Owner bool` e `Grants []Grant`. `Grant` tem `Project` e `Role`. `Role` e `Projects` ficam só para ler dado antigo. `normalizeLegacy` traduz na leitura: `admin` ou papel vazio vira owner; `member` vira writer em cada project. Não grava nessa tradução. A gravação fica com `MigrateLegacyUsers`.
- `internal/user/user_dto.go`: `CreateUserDto` e `UpdateAccessDto` passam a `Owner` e `Grants`.
- `internal/user/user_handle.go`: as rotas de gestão deixam de usar só `RequireAdmin`. O handler aplica a tabela de quem pode. `GET /users` filtra a lista para o admin. `GET /me` devolve o formato novo.
- `internal/user/user_service.go`: `Register`, `UpdateAccess`, `IsAdmin` e `HasProjectAccess` passam a usar `Owner` e `Grants`. Entram `RoleOnProject` e `MigrateLegacyUsers`. `Seed` grava owner. `SeedFirstAdmins` continua só quando não há usuário.
- `internal/user/user_repository.go` e `internal/user/user_repository_mongodb.go`: persistem `owner` e `grants`. O seed regrava o documento sem `role` e sem `projects`. Sem índice novo.
- `internal/env/env.go`: remove a obrigatoriedade de `SERVICE_CLIENT_AT` e `SDK_CLIENT_AT`. Lê `PROJECT_SDK_SECRETS`. JSON inválido encerra o processo.
- `internal/middlewares/middlewares.go`: a auth de máquina de feature flag compara o header com o segredo daquele project. A leitura do Content Hub aceita qualquer valor de `PROJECT_SDK_SECRETS`. Login continua no cookie.
- `internal/featureflag/featureflag_handle.go`: depois do acesso ao project, a escrita confere o papel. A criação da primeira flag de project novo segue a regra da seção 5 e, se quem criou não for owner, grava o grant `admin`.
- `internal/flagmetrics/handle.go`: status e ingestão aceitam o segredo de `PROJECT_SDK_SECRETS` daquele project. O histograma aceita só login com leitura.
- `internal/contenthub/contenthub_handle.go`: escrita exige owner. Leitura de máquina usa qualquer segredo de `PROJECT_SDK_SECRETS`.
- `cmd/flaguinho/main.go`: depois de `SeedFirstAdmins` e antes de `serve`, chama `MigrateLegacyUsers`. Erro nessa migração encerra o processo.
- `cmd/flaguinho-seed/main.go`: comando novo. Chama `MigrateLegacyUsers` e termina. Não sobe HTTP.
- `Makefile`: alvo `seed`. `make run` deixa de exportar `SERVICE_CLIENT_AT` e `SDK_CLIENT_AT` e passa a exigir `PROJECT_SDK_SECRETS`.
- `sdk/featureflag/sdk.go` e `sdk/contenthub/sdk.go`: a assinatura de `WithToken` não muda. Os testes passam a usar o segredo do project.
- `examples/featureflag/main.go` e `examples/contenthub/main.go`: o token do exemplo passa a ser o segredo configurado para aquele uso.
- `web/src/session.tsx`, `web/src/pages/UsersPage.tsx`, `web/src/components/UserForm.tsx`, `web/src/pages/ProjectsPage.tsx`, `web/src/pages/NewProjectPage.tsx`, `web/src/pages/FlagsPage.tsx`, `web/src/pages/FlagPage.tsx` e `web/src/test/fakeApi.ts`: leem `owner` e `grants`. A tela de usuários edita grant por project. Criar project aparece para owner e para quem já é writer ou admin em algum project. Viewer não vê criar, editar estratégia nem apagar. Writer vê criar e o interruptor, e não vê estratégia nem apagar.
- `.bruno/`: as leituras de SDK mandam o segredo de `PROJECT_SDK_SECRETS`. A escrita de flag, o histograma e a escrita do Content Hub usam a sessão de login. Os pedidos de usuário mandam `owner` e `grants`.
- `.env_example`, `docker-compose.yml`, `.github/workflows/ci.yml`, `README.md`, `site/feature-flags.html`, `site/content-hub.html` e `AGENTS.md`: trocam os tokens globais por `PROJECT_SDK_SECRETS` e descrevem o seed.

Ordem na subida e no seed: ler todos os usuários, traduzir, gravar cada conta antiga. Na subida, só então abrir a porta. Conta já migrada fica como está.

## 7. Impactos

- Breaking change de JSON de usuário: `role` e `projects` saem, entram `owner` e `grants`.
- Breaking change de env: `SERVICE_CLIENT_AT` e `SDK_CLIENT_AT` deixam de autenticar. `PROJECT_SDK_SECRETS` passa a ser obrigatório. Escrita de flag deixa de aceitar segredo de máquina.
- Breaking change de permissão: member que escrevia estratégia e apagava flag vira writer e perde essas duas ações.
- SDK, exemplos, Bruno e teste de carga precisam do segredo do project.
- Login, cookie, limite de corpo e os dois repositórios continuam.
- Erro de papel é texto puro, como os outros erros da API.

## 8. BDD

O comportamento está em [013-granularidade-de-permissoes-de-usuarios.feature](013-granularidade-de-permissoes-de-usuarios.feature).

| ID | Cenário |
| --- | --- |
| 013-01 | GET /me devolve owner e grants |
| 013-02 | Owner cria viewer e writer |
| 013-03 | Admin cria conta só com grant do project dele |
| 013-04 | Admin não concede admin |
| 013-05 | Writer não lista usuários |
| 013-06 | Admin lista só quem tem grant nos projects dele |
| 013-07 | Admin tira o grant e a conta permanece |
| 013-08 | Owner apaga conta |
| 013-09 | Último owner não é apagado |
| 013-10 | Viewer lê flag do project dele |
| 013-11 | Viewer não cria flag |
| 013-12 | Viewer não lê project sem grant |
| 013-13 | Writer cria flag com estratégia |
| 013-14 | Writer ativa flag sem mudar estratégia |
| 013-15 | Writer não altera estratégia de flag existente |
| 013-16 | Writer não apaga flag |
| 013-17 | Admin do project edita estratégia e apaga flag |
| 013-18 | Owner escreve flag em qualquer project |
| 013-19 | Writer de outro project abre project novo e vira admin |
| 013-20 | Viewer não abre project novo |
| 013-21 | Segredo de leitura do project lê as flags dele |
| 013-22 | Segredo de leitura de um project não lê outro |
| 013-23 | Token global antigo não lê feature flag |
| 013-24 | Segredo do SDK não altera flag do project |
| 013-25 | Segredo do SDK não altera flag de outro project |
| 013-26 | Qualquer segredo de leitura lê o Content Hub |
| 013-27 | Segredo de máquina não escreve Content Hub |
| 013-28 | Owner escreve Content Hub pelo login |
| 013-29 | Admin não escreve Content Hub |
| 013-30 | Servidor sobe com PROJECT_SDK_SECRETS vazio |
| 013-31 | Servidor não sobe sem PROJECT_SDK_SECRETS |
| 013-32 | Servidor não sobe com JSON inválido |
| 013-33 | Primeira subida transforma admin em owner e member em writer |
| 013-34 | Seed repetido não altera conta já migrada |
| 013-35 | Subida com conta antiga regrava antes de atender pedido |
| 013-36 | SDK lê flag com o segredo do project |
| 013-37 | SDK do Content Hub lê com um segredo de project |
| 013-38 | Painel de viewer não mostra escrita de flag |
| 013-39 | Painel de writer mostra criar e ativar, sem estratégia e sem apagar |
| 013-40 | Painel de admin do project mostra usuários daquele project |
| 013-41 | Grant com papel inválido responde 400 |
| 013-42 | Viewer lê métrica do project dele |
| 013-43 | Segredo do SDK consulta e envia métrica do project |

## 9. Rollout

1. Publicar `PROJECT_SDK_SECRETS` no ambiente, com o segredo de cada project que já existe.
2. Subir o servidor novo. A subida regrava conta `admin`, `member` ou sem papel antes de atender pedido.
3. `make seed` fica disponível se for preciso repetir a migração.
4. Atualizar SDK, exemplos e Bruno para o segredo do project.
5. Rollback: voltar o binário anterior e os tokens `SERVICE_CLIENT_AT` e `SDK_CLIENT_AT`. Conta já regravada pelo seed precisa voltar a `role` e `projects` no banco, senão o binário antigo não reconhece o papel.

Só o servidor novo, sem os JSON, não sobe. Só o SDK novo, com o servidor antigo, falha a leitura porque o token do project não é o `SDK_CLIENT_AT`.

## 10. Questões em aberto

## 11. Débitos aceitos

- Um segredo de `PROJECT_SDK_SECRETS` lê o Content Hub inteiro. O teste 013-26 cobre essa leitura, e o 013-22 cobre que o mesmo segredo não lê flag de outro project.
- Segredo novo de project só vale depois do redeploy. O teste de máquina falha enquanto o JSON não tiver aquele project.
- Aprovação de mudança em produção fica fora, como na RFC 003.
