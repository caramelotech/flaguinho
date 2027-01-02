# Flaguinho - Collection do Bruno

Requisições da API do Flaguinho para desenvolvimento e testes manuais, nas pastas `auth`, `users`, `feature-flags`, `content-hub`, `health` e `examples`.

## Pré-requisitos

- [Bruno](https://www.usebruno.com/) 3.1 ou superior
- API rodando em `http://localhost:3000`

## Subir o projeto

Na raiz do repositório, com MongoDB local:

```sh
docker-compose up -d mongodb
make run
```

`make run` lê o `.env`. Copie `.env_example` se ainda não existir. Para gravar métricas de leitura, acrescente `METRICS_STORE=mongodb` no `.env` e reinicie o servidor. Sem isso, `Metrics Status`, `Metrics Ingest` e `Metrics Histogram` respondem `404` com `metrics_disabled`.

A stack completa (`docker-compose up -d`) já sobe a API com métricas ligadas.

Confirme com `GET /ping` (`pong`) e `GET /ready` (`ready`).

## Configuração

1. No Bruno, use **Open Collection** e aponte para a pasta `.bruno/`.
2. Selecione o ambiente `local`.

O ambiente `local` já traz os valores de desenvolvimento do `docker-compose.yml`. Eles são públicos: nunca coloque credenciais reais em `environments/`.

## Ordem para testar na mão

1. `health/Get Ping` e `health/Get Readiness`
2. `auth/Login` e `auth/Get Me`
3. No primeiro acesso, `auth/Change Password` antes da escrita de flag, de `users/` e da escrita do Content Hub
4. `feature-flags/Save Flag`, depois as leituras da mesma pasta
5. `content-hub/Save Content`, depois as leituras da mesma pasta
6. `feature-flags/Metrics Status`, `Metrics Ingest` e `Metrics Histogram` (métricas ligadas; a flag precisa existir)
7. Para o exemplo: `examples/Save Example Flag`, `make ex`, `examples/Get Example Checkout` e `examples/Get Example Metrics`

## Autenticação

- **Flags**: as leituras de SDK enviam `sdkToken` no header `Authorization`, sem `Bearer`. O valor deve ser o segredo de `checkout` em `PROJECT_SDK_SECRETS`. Escrita, leitura administrativa e histograma usam a sessão de login.
- **Content Hub**: a lista e `Get Content For SDK` usam `sdkToken`. Gravar, ler por chave e apagar usam a sessão de owner.
- **Usuários e Content Hub**: exigem sessão.
  1. Rode `auth/Login`. A sessão fica em `sessionToken` (runtime) e vale 24 horas.
  2. No primeiro acesso, rode `auth/Change Password`. Até lá, `users/` e a escrita do Content Hub respondem 403.
  3. Depois da troca, mude `userPassword` no ambiente para a senha nova; a collection só se lembra dela até o Bruno fechar.

O owner `admin@example.com` só existe se `ADMIN_USERS` estiver definida quando a base de usuários está vazia. O `docker-compose.yml` já define; com `go run ./cmd/flaguinho`, defina você (veja `.env_example`). A subida regrava conta antiga; `make seed` repete essa migração.

## Variáveis

| Variável | Escopo | Descrição |
| -------- | ------ | --------- |
| `baseUrl` | Ambiente | URL da API |
| `exampleUrl` | Ambiente | URL do exemplo de feature flag (`make ex`) |
| `exampleUser` | Pasta `examples` | Usuário enviado a `GET /checkout` |
| `sdkToken` | Ambiente | Segredo de leitura de `checkout` (`PROJECT_SDK_SECRETS`) |
| `userEmail`, `userPassword` | Ambiente | Login do admin local |
| `newUserPassword` | Ambiente | Senha definida por `auth/Change Password` |
| `sessionToken` | Runtime | Sessão gravada por `auth/Login` |
| `memberEmail`, `memberPassword` | Pasta `users` | Usuário fictício |
| `project`, `flagName`, `sessionId` | Pasta `feature-flags` | Project, flag e sessão de exemplo |
| `contentKey` | Pasta `content-hub` | Conteúdo de exemplo |

## Rodando pelo CLI

```sh
cd .bruno
npx --yes @usebruno/cli run -r --env local --tags smoke
```

Ou, com o CLI instalado (`npm install -g @usebruno/cli`):

```sh
cd .bruno
bru run -r --env local --tags smoke
```

Tags: `smoke` (login e leituras que funcionam numa base vazia), `read` (leituras que dependem de dados ou de permissão), `write` (cria ou altera dados) e `destructive` (apaga dados). Não rode a collection inteira: ela troca a senha do admin e encerra a sessão.

## Manutenção

Ao criar ou alterar um endpoint, atualize a requisição correspondente no mesmo PR.
