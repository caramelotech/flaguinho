# 009 — Painel em React embutido no binário

- **Status:** Pronta para implementar
- **Autor:** IsaacDSC
- **Data:** 2026-12-28
- **RFC relacionada:** nenhuma
- **Specs relacionadas:** [003](003-login-e-trilha-de-auditoria.md), [006](006-histograma-de-uso-de-flags.md), [008](008-recusa-de-edicao-desatualizada.md)
- **Issues:** [#12](https://github.com/caramelotech/flaguinho/issues/12), [#13](https://github.com/caramelotech/flaguinho/issues/13), [#14](https://github.com/caramelotech/flaguinho/issues/14) e a tela de usuários da [#20](https://github.com/caramelotech/flaguinho/issues/20)
- **BDD:** [009-painel-em-react-embutido-no-binario.feature](009-painel-em-react-embutido-no-binario.feature)

## 1. Contexto e problema

O painel atual são arquivos estáticos em `internal/dashboard/static/`, sem build e em inglês. `NewDashboardHandler` em `internal/dashboard/dashboard_handle.go` serve `GET /dashboard/` atrás de `middlewares.RequireLogin`. O login é outra página estática, em `internal/auth/static/`, servida por `GET /auth/login/` em `internal/auth/auth_handler.go`. As duas telas não seguem a identidade visual do site.

A issue #12 pede um projeto React com TypeScript, com login, embutido no binário Go. Ela previa manter o `/dashboard` antigo até a fase 3. Em 28/12/2026 ficou decidido que a tela nova assume o próprio `/dashboard`, substitui o login antigo e já nasce como painel de gestão.

A API que o painel precisa já existe: login, `GET /me`, troca de senha, flags com `id` e `version`, histograma de leituras e usuários com papel e projects.

Restrições que o código já impõe:

- Um servidor só, na mesma porta. Auth é por rota, e toda rota também vale sob `/v1`.
- Corpo limitado a 1 MiB.
- Quem está com `must_change_password` recebe `403` em tudo, menos `GET /me`, `PATCH /me/password` e `POST /auth/logout`.
- Erros da API são texto puro em inglês, e `409` de flag traz o registro atual em JSON.
- `go:embed` não alcança pasta acima do pacote e não compila se o padrão não casar com nenhum arquivo.
- `GET /featureflag/projects` só lista project que já teve flag.
- Os testes `008-23`, `008-24`, `008-31`, `008-32` e `008-38` em `internal/app/spec_008_test.go` executam o `app.js` antigo com `node`.

## 2. Objetivos e não-objetivos

**Objetivos**
- Criar o projeto React com TypeScript em `web/`, neste repositório.
- Servir a tela em `/dashboard/`, pelo mesmo binário e na mesma porta da API.
- Gerar a tela no build da imagem Docker. O Node não entra na imagem final.
- Manter `go build` e `go test` funcionando sem Node e sem a tela gerada.
- Login, logout e fim de sessão na tela nova.
- Troca de senha obrigatória do primeiro acesso na tela nova.
- Tela de projects como página inicial, com as flags ligadas de cada um, e tela própria para criar project com a primeira flag.
- Lista de flags por project, com busca por nome e filtro por estado. Clicar em uma flag abre a página dela.
- Criar flag a partir da lista. Editar, ligar, desligar e apagar na página da flag, com percentual e sessões.
- Métricas de leitura na página da flag, com o histograma da spec 006.
- Tratar `409` e `404` de flag como a spec 008 definiu.
- Gestão de usuários, papéis e projects liberados, só para admin.
- Seguir a identidade visual de https://caramelotech.com.br/flaguinho/, com temas claro e escuro.
- Usar só a API JSON que já existe.
- Remover o painel e o login antigos.

**Não-objetivos**
- Cadastro próprio de projects, com criar, descrever e apagar (issue #17). Fica para a spec 010. Aqui o project passa a existir na primeira flag, como hoje.
- Ambientes (dev, staging, produção). Não existem na API, e falta definir o que são. Um servidor por ambiente, como recomenda a issue #17, só pede links entre painéis. Um valor por ambiente na mesma flag muda chave no banco, rotas, token e SDK, e pede uma RFC antes.
- Tela de Content Hub (issue #19) e histórico por flag (issue #15).
- Usuários únicos por flag. As métricas contam leituras.
- Papel só de leitura (issue #20) e chave de SDK por project (issue #18).
- Encerrar a sessão no servidor ao remover um usuário (issue #10) e cabeçalhos extras do navegador (issue #11).
- Testes em navegador real (issue #16).
- Rota nova, campo novo ou mudança de erro na API.

## 3. Solução

O código fica em `web/`, com React, React Router e Vite. O build grava em `internal/dashboard/dist/`, que o Go embute com `go:embed`. O handler serve arquivos com hash em cache longo e devolve `index.html` para as rotas da tela.

O HTML, o JS e o CSS passam a ser públicos, porque a página de login faz parte da mesma aplicação. Eles não contêm dado nenhum. A proteção continua onde já está: em cada rota da API.

O conteúdo de `dist/` não entra no git. Só um `.gitkeep` fica versionado, para o `go:embed` compilar. Sem a tela gerada, a API funciona e `/dashboard/` responde `503` com a instrução de build.

Cores, logo e favicon são importados de `site/assets/`, sem cópia. Uma mudança de identidade no site chega ao painel no build seguinte.

## 4. Fluxo

```mermaid
flowchart LR
    subgraph imagem["Build da imagem"]
        W[web e site/assets] --> V[Node 26 com Vite]
        V --> D[internal/dashboard/dist]
        D --> G[go build com go:embed]
    end
    G --> B[Binário único na porta 3000]
    B --> T["/dashboard/ entrega a tela"]
    B --> A["/v1 entrega a API"]
```

```mermaid
sequenceDiagram
    participant Pessoa
    participant Tela
    participant API

    Pessoa->>Tela: abre /dashboard/flags/checkout
    Tela->>API: GET /v1/me
    API-->>Tela: 401
    Tela-->>Pessoa: página de login
    Pessoa->>Tela: email e senha
    Tela->>API: POST /v1/auth/login
    API-->>Tela: 204 com cookie ff_session
    Tela->>API: GET /v1/me
    alt must_change_password true
        API-->>Tela: 200 com must_change_password true
        Tela-->>Pessoa: página de troca de senha
        Pessoa->>Tela: senha atual, nova e confirmação
        Tela->>API: PATCH /v1/me/password
        API-->>Tela: 204
    else senha já trocada
        API-->>Tela: 200 com must_change_password false
    end
    Tela-->>Pessoa: /dashboard/flags/checkout
```

```mermaid
sequenceDiagram
    participant Pessoa
    participant Tela
    participant API

    Pessoa->>Tela: salva checkout_v2
    Tela->>API: PATCH com id e version lidos
    alt aceito
        API-->>Tela: 200 com version nova
        Tela->>API: GET /v1/featureflag/checkout/all
        Tela-->>Pessoa: página da flag atualizada
    else outra pessoa alterou
        API-->>Tela: 409 com o registro atual
        Tela->>API: GET /v1/featureflag/checkout/all
        Tela-->>Pessoa: formulário preservado e valor atual na mensagem
    else outra pessoa apagou
        API-->>Tela: 404
        Tela->>API: GET /v1/featureflag/checkout/all
        Tela-->>Pessoa: aviso de flag apagada
    end
```

## 5. Contratos

Nenhuma env nova no servidor. Nenhuma mudança no SDK.

### Rotas do servidor

| Rota | Auth | Resposta |
| --- | --- | --- |
| `GET /dashboard` | nenhuma | `301` para `/dashboard/`, como hoje |
| `GET /dashboard/` | nenhuma. Hoje é `RequireLogin` | `200` com `index.html` |
| `GET /dashboard/{arquivo}` | nenhuma | `200` com o arquivo embutido |
| `GET /auth/login` | nenhuma | `302` para `/dashboard/login`. Hoje é `301` para `/auth/login/` |
| `GET /auth/login/` | nenhuma | `302` para `/dashboard/login`. Hoje é a página antiga |

Regras de `GET /dashboard/`, nesta ordem:

1. Sem `index.html` embutido: `503`, `text/plain`, corpo `dashboard not built: run "make web" and rebuild the server`. Vale para qualquer caminho abaixo de `/dashboard/`.
2. O caminho é um arquivo embutido: `200` com o arquivo. Pasta não conta como arquivo, e não há listagem.
3. O caminho está em `assets/`, ou o último segmento tem ponto e o caminho não começa com `flags/`: `404`. A exceção existe porque a API aceita nome de flag com ponto.
4. Qualquer outro caminho: `200` com `index.html`. É o que permite recarregar `/dashboard/flags/checkout/checkout_v2`.

| Conteúdo | `Cache-Control` |
| --- | --- |
| `assets/*`, com hash no nome | `public, max-age=31536000, immutable` |
| `index.html` e demais arquivos | `no-cache` |

`POST /auth/login`, `POST /auth/logout` e `POST /auth` não mudam. `redirectOrUnauthorized` continua enviando para `/auth/login`, que agora leva ao login novo.

### Rotas da tela

| Rota | Quem vê | Conteúdo |
| --- | --- | --- |
| `/dashboard/login` | sem sessão. Com sessão, vai para `/dashboard/projects` | login |
| `/dashboard/password` | `must_change_password` true. Os demais vão para `/dashboard/projects` | troca de senha |
| `/dashboard/` e `/dashboard/flags` | com sessão | vai para `/dashboard/projects` |
| `/dashboard/projects` | com sessão | projects, com o estado das flags de cada um |
| `/dashboard/projects/new` | admin. Member vê um aviso | project novo com a primeira flag |
| `/dashboard/flags/{project}` | com sessão | flags do project |
| `/dashboard/flags/{project}/{flag}` | com sessão | página da flag, aba Visão geral |
| `/dashboard/flags/{project}/{flag}/metrics` | com sessão | página da flag, aba Métricas |
| `/dashboard/users` | admin. Member vê um aviso | usuários |
| outra | com sessão | "Página não encontrada", com link para os projects |

Com `must_change_password` true, toda rota leva a `/dashboard/password`. Sem sessão, toda rota leva a `/dashboard/login`, e o login devolve a pessoa à rota pedida. Essa rota fica só na memória do navegador, nunca em parâmetro da URL.

A tela não funciona sob `/v1/dashboard/`. Aberta ali, ela vai para `/dashboard/`.

### API usada

Todas com o prefixo `/v1` e o cookie `ff_session`. Nenhuma muda.

| Uso | Rota | Sucesso |
| --- | --- | --- |
| Entrar | `POST /auth/login` | `204` |
| Sair | `POST /auth/logout` | `204` |
| Sessão atual | `GET /me` | `200` |
| Trocar senha | `PATCH /me/password` | `204` |
| Projects com flag | `GET /featureflag/projects` | `200` |
| Flags do project | `GET /featureflag/{project}/all` | `200` |
| Criar, editar, ligar e desligar | `PATCH /featureflag/{project}` | `200` |
| Apagar | `DELETE /featureflag/{project}/{key}` | `204` |
| Métricas da flag | `GET /featureflag/{project}/metrics/{flag}?from&to&step` | `200` |
| Listar usuários | `GET /users` | `200` |
| Criar usuário | `POST /users` | `201` |
| Alterar acesso | `PATCH /users/{email}` | `204` |
| Exigir troca de senha | `POST /users/{email}/require-password-change` | `204` |
| Remover usuário | `DELETE /users/{email}` | `204` |

A tela nunca envia `force=true`.

A página da flag lê a lista do project e procura pelo nome. `GET /featureflag/{project}/{key}` não serve, porque devolve o resultado da avaliação, e não o que está gravado.

Exemplo de edição. A leitura traz `session_id` como mapa, e a escrita envia lista:

```json
{
  "id": "7c9e6679-7425-40de-944b-e07fc1f90ae7",
  "version": 1,
  "flag_name": "checkout_v2",
  "active": true,
  "strategy": { "percent": 10, "session_id": ["ana", "bia"] }
}
```

### Erros na tela

O texto da API está em inglês e não vai direto para a pessoa. A tela decide pelo status e, onde indicado, pelo corpo.

| Situação | Resposta | Texto na tela |
| --- | --- | --- |
| Login | `401` | Email ou senha incorretos. |
| Login | `429` | Muitas tentativas. Aguarde um minuto e tente de novo. |
| Login | outro status ou falha de rede | Não foi possível entrar. Tente de novo. |
| Fora do login | `401` | Vai para o login: Sua sessão terminou. Entre de novo. |
| `GET /me` | `404`, usuário removido | Chama o logout e vai para o login: Sua conta não tem mais acesso. |
| `GET /me` | outro status ou falha de rede | Não foi possível carregar o painel. Botão Tentar de novo |
| Qualquer uma | `403` com `password change required` | Vai para `/dashboard/password` |
| Flags | `403` com `no access to this project` | Você não tem acesso a este project. |
| Usuários | `403` com `admin role required` | Só administradores acessam esta página. |
| Trocar senha | `400` com `current password is incorrect` | A senha atual está incorreta. |
| Trocar senha | `400` com `new password must be different from the current password` | A senha nova precisa ser diferente da atual. |
| Criar project | o nome já está na lista, ou `409` | Já existe um project com esse nome. |
| Cartão de um project | qualquer falha nas flags dele | Não foi possível carregar as flags. |
| Criar flag | `409` | Já existe uma flag com esse nome neste project. |
| Editar flag | `409` | Outra pessoa alterou esta flag. Valor atual: {estado}, {percentual}, {sessões}, versão {version}. Salvar de novo substitui esse valor. |
| Ligar, desligar ou apagar | `409` | Outra pessoa alterou esta flag. A tela mostra o valor atual. |
| Editar, ligar, desligar ou apagar | `404` | Outra pessoa apagou esta flag. |
| Página da flag | a flag não está na lista do project | Esta flag não existe neste project. |
| Métricas | `404` com `metrics_disabled` | As métricas estão desligadas neste servidor. Para ligar, defina METRICS_STORE=mongodb e reinicie o servidor. |
| Métricas | `503` | O banco de métricas não respondeu. Tente de novo. |
| Criar usuário | `409` | Já existe um usuário com este email. |
| Alterar acesso ou remover | `409` | O último administrador não pode ser removido nem virar member. |
| Alterar ou remover usuário | `404` | Este usuário não existe mais. A lista foi atualizada. |
| Demais | qualquer | Não foi possível concluir. Tente de novo. |

Validação antes do envio. O servidor continua validando:

| Campo | Regra | Texto |
| --- | --- | --- |
| Project novo | `^[a-z0-9][a-z0-9-]{0,63}$`, igual a `ValidateProject` | Use letras minúsculas, números e hífen, até 64 caracteres. |
| Nome da flag nova | `^[a-zA-Z0-9_-]+$`, igual ao painel atual | Use letras, números, hífen e sublinhado. |
| Percentual | 0 a 100, aceita decimal. Vazio vale 0 | Informe um percentual entre 0 e 100. |
| Senha nova | regras de `ValidatePassword` | Lista das regras, sempre visível |
| Confirmação | igual à senha nova | A confirmação não confere com a senha nova. |

### Comportamento das telas

- **Projects:** a lista é a união de `GET /featureflag/projects` com `me.projects`, sem repetição e em ordem alfabética. Assim o member vê um project liberado que ainda não tem flag. Cada project é um cartão com até quatro linhas de flags (nome, estado e distribuição) e o texto "3 de 4 flags ligadas". Com mais de quatro flags, a última linha diz quantas faltam. O cartão inteiro é o link para as flags.
- **Barra lateral:** Projects, Usuários (só admin), atalho para cada project, conta, tema e Sair. Até 860 px de largura, vira um menu aberto pelo topo.
- **Project novo:** nome do project, nome da primeira flag e Ligada. A API só faz um project existir quando ele tem flag, então a tela cria os dois com um `PATCH`. Percentual e sessões ficam para a página da flag. Depois de criar, a tela abre as flags do project.
- **Flags:** colunas nome, estado e distribuição, em ordem alfabética. A lista só mostra. A linha inteira é o link para a página da flag, e a única ação é Nova flag. A busca filtra por parte do nome, sem diferenciar maiúsculas. O filtro Todas, Ligadas e Desligadas mostra a quantidade de cada uma. Nenhum dos dois chama a API.
- **Página da flag:** o interruptor, Editar e Apagar ficam no topo e valem nas duas abas. Depois de apagar, a tela volta à lista do project.
- **Visão geral:** quem recebe a feature, percentual, sessões, data de criação e versão. O texto de quem recebe segue a ordem de decisão do SDK: desligada, sessões, percentual, todos. Com a flag desligada, a tela também diz quem recebe ao ligar.
- **Métricas:** períodos Última hora (passo `5m`), Últimas 24 horas (padrão, passo `1h`) e Últimas 48 horas (passo `1h`). Mostra exposição, leituras, ligada e desligada, um gráfico de barras e a tabela dos intervalos com leitura, do mais novo para o mais antigo. Exposição é ligada dividido por leituras. Os números só mudam ao abrir a aba, trocar o período ou usar Atualizar.
- **Ligar e desligar:** interruptor na página da flag, sem confirmação. O `PATCH` leva a estratégia lida, sem alterá-la.
- **Sessões:** texto separado por vírgula. Espaços nas pontas, itens vazios e repetidos são descartados.
- **Apagar flag e remover usuário:** pedem confirmação com o nome do item.
- **Usuário novo:** email, senha temporária, papel e projects. O papel inicial é member. A tela informa que a pessoa trocará a senha no primeiro acesso.
- **Projects do usuário:** as opções são a união dos projects com flag e dos já liberados para a pessoa. Hoje o painel antigo perde, ao salvar, o project liberado que ainda não tem flag.
- **Admin:** envia `projects: []`, porque acessa todos.

### Identidade visual e acessibilidade

- `<html lang="pt-BR" data-projeto="flaguinho">`, que ativa a cor Mar da família Caramelo Tech.
- Tokens `--ct-*` e `--site-*` de `site/assets/css/tokens/`. A tela não declara cor própria: as poucas variações são `color-mix` de tokens.
- Barra lateral e login com fundo Mar no tema claro e Mar sobre grafite no escuro. O conteúdo deles usa sempre as cores do tema escuro.
- O interruptor do logo é a forma que se repete: liga a flag, marca os formulários e decora o login. Nos cartões e na lista, o estado é só leitura, então aparece como um ponto cheio ou vazado com texto, sem parecer clicável.
- IBM Plex Sans e IBM Plex Mono embutidas, sem chamada ao Google Fonts. O painel abre em rede fechada.
- Tema do sistema por padrão. O botão de tema grava `claro` ou `escuro` em `localStorage["ct-tema"]`, como no site.
- Textos em português, com os termos feature flag, rollout, `project` e SDK em inglês, como pede o `PRODUCT.md`. Rodapé com "um projeto Caramelo Tech".
- Contraste de 4,5:1, foco visível, altura mínima de 44 px, uso em 375 px de largura e respeito a `prefers-reduced-motion`.
- Todo campo tem `label`. Erro aparece em texto com `role="alert"`. O interruptor usa `role="switch"` com o nome da flag.
- O gráfico é só visual, com `aria-hidden`. A tabela logo abaixo traz os mesmos números em texto.

## 6. Detalhes de implementação

O build foi testado fora do repositório com as versões abaixo: `tsc`, Vite, `go:embed` com `all:` e os imports de `site/assets/`.

### Projeto `web/`

- `web/package.json`: `private`, `type: module`, `engines.node: ">=22.22.2"` (mínimo do React Router 8 e do jsdom 31). Scripts `dev`, `build` (`tsc --noEmit && vite build`) e `test` (`vitest run`).
- Dependências: `react` 19, `react-dom` 19, `react-router` 8, `@fontsource/ibm-plex-sans` 6, `@fontsource/ibm-plex-mono` 6.
- Dependências de desenvolvimento: `vite` 8, `@vitejs/plugin-react` 6, `typescript` 7, `vitest` 5, `jsdom` 31, `@testing-library/react` 16, `@testing-library/dom` 10, `@testing-library/user-event` 14, `@types/react` 19, `@types/react-dom` 19. Sem biblioteca de componentes, de estado ou de CSS.
- `web/package-lock.json` versionado. `web/.nvmrc` com `26`, a LTS ativa.
- `web/tsconfig.json`: `strict`, `moduleResolution: bundler`, `jsx: react-jsx`, `types: ["vite/client"]`.
- `web/vite.config.ts`: `base: "/dashboard/"`, `build.outDir: "../internal/dashboard/dist"`, `build.emptyOutDir: true`, `build.assetsInlineLimit: 0`, `build.cssTarget` com navegadores que têm `light-dark()` nativo, `server.fs.allow: [".."]`, `server.proxy` de `/v1` para `http://localhost:3000` e Vitest com `environment: "jsdom"` e `setupFiles: ["src/test/setup.ts"]`.
- `web/index.html`: favicon de `../site/assets/img/favicon.svg` e `<script src="/theme.js">` no `<head>`. Sem script embutido no HTML, para a issue #11 poder aplicar CSP.
- `web/public/theme.js`: lê `ct-tema` e define `data-tema` antes da primeira pintura, sem piscar.
- `web/public/.gitkeep`: o Vite o copia para `dist/`. Sem ele, `emptyOutDir` apagaria o arquivo versionado a cada build.

### Código da tela

| Arquivo | Papel |
| --- | --- |
| `web/src/main.tsx` | Importa fontes (`latin-400` e `latin-600` da Sans e da Mono), tokens e estilos. Fora de `/dashboard`, faz `location.replace("/dashboard/")`. Monta `BrowserRouter` com `basename="/dashboard"` |
| `web/src/App.tsx` | Rotas e desvio por sessão, troca de senha e papel |
| `web/src/api.ts` | `request` e `ApiError`. Único lugar que chama `fetch` e que conhece `/v1` |
| `web/src/session.tsx` | Contexto com `me`, `reload` e `logout`. Trata `401`, `404` de `/me` e `403` de senha |
| `web/src/projects.tsx` | Contexto com a lista de projects, usada pela barra lateral e pelas páginas |
| `web/src/flags.ts` | Tipos da flag, conversão de `session_id`, validações, texto de quem recebe e textos de conflito |
| `web/src/metrics.ts` | Períodos, janela da consulta, totais e escala do gráfico |
| `web/src/password.ts` | Regras da senha |
| `web/src/pages/LoginPage.tsx`, `PasswordPage.tsx`, `ProjectsPage.tsx`, `NewProjectPage.tsx`, `FlagsPage.tsx`, `FlagPage.tsx`, `UsersPage.tsx` | Páginas |
| `web/src/components/Layout.tsx`, `AuthLayout.tsx` | Moldura do painel, com a barra lateral, e moldura do login e da troca de senha |
| `web/src/components/Dialog.tsx`, `FlagForm.tsx`, `UserForm.tsx`, `FlagMetrics.tsx`, `LoadError.tsx` | `<dialog>` nativo, formulários, aba Métricas e erro com Tentar de novo |
| `web/src/components/PageHead.tsx`, `Segmented.tsx`, `Toggle.tsx`, `State.tsx`, `Loading.tsx`, `Icon.tsx`, `ThemeButton.tsx`, `LogoutButton.tsx`, `Signature.tsx` | Peças comuns das páginas |
| `web/src/styles.css` | Estilos da tela, só com tokens |

```ts
export class ApiError extends Error {
  constructor(readonly status: number, readonly body: string)
}

export function request<T>(method: string, path: string, body?: unknown): Promise<T>

export function toWriteStrategy(strategy: FlagStrategy): { percent: number; session_id: string[] }

export function brokenPasswordRules(password: string): PasswordRule[]
```

- `request` monta `/v1` + `path`, envia JSON quando há `body`, devolve o JSON quando o `Content-Type` é `application/json` e `null` nos demais sucessos. Resposta fora de 2xx vira `ApiError`. Quem monta o caminho aplica `encodeURIComponent` em project, flag e email.
- Regras da senha em JavaScript, equivalentes às do Go: 8 caracteres, `\p{Lu}`, `\p{Ll}`, `\p{Nd}` e `[\p{P}\p{S}]`, com a flag `u`.
- Depois de `409` ou `404` na edição, a ordem é: recarregar a flag, trocar `id` e `version` guardados pelos atuais e só então mostrar a mensagem. O que foi digitado não muda.
- Depois do `404`, salvar de novo repete o `404`, porque a tela não recria a flag.
- Durante um envio, o botão fica desabilitado, para não repetir a escrita.
- A janela das métricas começa no início de um intervalo e termina agora: 12, 24 ou 48 intervalos, contando o atual. Assim a primeira barra não sai pela metade e a janela nunca passa das 48 horas da spec 006.
- Se o período muda antes de a resposta chegar, só a última consulta vale.
- O gráfico é HTML e CSS, sem biblioteca.
- `ff_dashboard_last_project` e `ff_dashboard_theme`, do painel antigo, deixam de ser lidas no `localStorage`. O painel abre sempre nos projects.

### Servidor

- `internal/dashboard/dashboard_handle.go`: troca `//go:embed static` por `//go:embed all:dist`. O `all:` é necessário porque o `embed` ignora arquivo que começa com ponto. A pasta `static/` é apagada.

```go
func NewDashboardHandler() *Handler

// newHandler recebe os arquivos para o teste não depender do build do Node.
func newHandler(dist fs.FS) *Handler
```

- `index.html` é lido uma vez em `newHandler`. A rota deixa de usar `RequireLogin`.
- `internal/dashboard/dist/.gitkeep`: arquivo novo, vazio e versionado.
- `internal/auth/auth_handler.go`: saem o `embed`, o `fileServer` e a pasta `internal/auth/static/`. `GET /auth/login` e `GET /auth/login/{$}` respondem `http.Redirect(w, r, "/dashboard/login", http.StatusFound)`. É `302` para o navegador não guardar o destino.
- `internal/middlewares/middlewares.go`: sem mudança. `loginRedirectPath` continua `/auth/login`, e `/dashboard` já está em `noLogPrefixes`.
- `internal/app/router.go`: sem mudança.

### Build, imagem e CI

- `.gitignore`: `/web/node_modules/`, `/internal/dashboard/dist/*` e `!/internal/dashboard/dist/.gitkeep`.
- `.dockerignore`: `web/node_modules`, `internal/dashboard/dist/*` e `!internal/dashboard/dist/.gitkeep`. O `*.json` que já existe só vale na raiz e não atinge `web/package.json`.
- `Dockerfile`: estágio novo antes do `builder`, e a cópia depois do `COPY . .`:

```dockerfile
FROM --platform=$BUILDPLATFORM node:26-alpine AS web
WORKDIR /build
COPY web/package.json web/package-lock.json ./web/
RUN npm --prefix web ci
COPY site/assets ./site/assets
COPY web ./web
RUN npm --prefix web run build

# no estágio builder, depois de COPY . .
COPY --from=web /build/internal/dashboard/dist ./internal/dashboard/dist
```

- `Makefile`: `web` (`npm --prefix web ci` e `npm --prefix web run build`), `web-dev` (`npm --prefix web run dev`) e `web-test` (`npm --prefix web test`). `ci` passa a ser `fmt web web-test test build vulncheck`. `run` não gera a tela. O arquivo tem uma mudança local em `vulncheck` que deve ser preservada.
- `.github/workflows/ci.yml`, job `validate`: `actions/setup-node@v7` com `node-version-file: web/.nvmrc`, `cache: npm` e `cache-dependency-path: web/package-lock.json`. Depois do `gofmt`: `npm --prefix web ci`, `npm --prefix web run build` e `npm --prefix web test`.
- `.github/workflows/ci.yml`, job novo `image`, em pull request e push: gera a imagem, sobe com `SECRET_KEY`, `SERVICE_CLIENT_AT`, `SDK_CLIENT_AT` e o `ADMIN_USERS` do `docker-compose.yml`, espera `/ping` e roda `DASHBOARD_TEST_URL=http://localhost:3000 go test ./internal/app -run Spec009_07`. O job `docker` passa a depender de `validate` e `image`.

### Testes

- Servidor em Go. Testes de `internal/dashboard` chamam `newHandler` com `fstest.MapFS`. Nenhum teste em Go depende de a tela ter sido gerada.
- `009-07` lê `DASHBOARD_TEST_URL` e é pulado sem ela, como já acontece com `MONGODB_TEST_URI`. A variável é só de teste.
- Tela em Vitest com Testing Library, em `web/src/**/*.test.tsx`. `web/src/test/fakeApi.ts` substitui o `fetch` por uma API em memória que segue as regras de `id` e `version` da spec 008. `web/src/test/setup.ts` implementa `showModal` e `close` do `<dialog>`, que o jsdom 31 não tem.
- `internal/app/router_test.go`: `testOperationalRoutes` deixa de esperar `200` em `/auth/login/` e `401` ou `200` em `/dashboard/`. O redirecionamento e a rota da tela passam a ser cobertos por `009-01` a `009-06`.
- `internal/app/spec_008_test.go`: `008-23`, `008-24`, `008-31`, `008-32` e `008-38` saem do Go com `runDashboardScenario` e `internal/app/testdata/spec_008_dashboard.js`. Passam para o Vitest, no mesmo teste do cenário equivalente e com as duas tags: `009-34`, `009-36`, `009-41`, `009-43` e `009-38`. O `.feature` da spec 008 não muda.

### Documentação e fluxo de spec

- `.agents/skills/tests-from-spec/SKILL.md`, `.agents/commands/spec-tests.md`, `.agents/skills/write-spec/references/bdd.md`, `.agents/skills/write-spec/references/template.md` e `usage-ai.md`: cenário de tela vira teste em Vitest, em `web/`, com a tag no nome. Cenário de servidor e de SDK continua em Go.
- `AGENTS.md`: `internal/dashboard` e `web/` na arquitetura, comandos `make web`, `make web-dev` e `make web-test`, os jobs do CI e a rota `/dashboard/` pública. Sai a menção à página de login em `internal/auth`.
- `README.md`: com `make run`, o painel precisa de `make web` antes, com Node 22.22.2 ou mais novo. Com Docker, nada muda.
- `PRODUCT.md`: a linha "Painel" passa a descrever o painel em React como o atual.
- `.bruno/`, `examples/`, `site/` e `sdk/`: sem mudança, porque a API não muda.

## 7. Impactos

- **Breaking change de rota:** `GET /dashboard/` sem sessão deixa de responder `401` ou `302` e responde `200` com a tela. `/auth/login/` deixa de ter página própria. Quem salvou os endereços antigos chega ao login novo.
- **API, dados e SDK:** nada muda. Sessão aberta antes do deploy continua válida.
- **Auth:** a tela esconde o que a pessoa não pode usar, mas quem barra é a API.
- **Falha:** servidor fora do ar mostra erro com texto e opção de tentar de novo. O formulário não perde o que foi digitado.
- **Log:** requisições de `/dashboard` continuam fora do log. As da API aparecem sem `/v1`, como hoje.
- **Build:** quem só mexe no Go não precisa de Node. O CI e a imagem demoram mais, pelo `npm ci` e pelo job `image`.
- **Tamanho:** no teste, a base com React, roteador e fontes completas somou 456 KB em `dist/`. A versão final usa só o subconjunto latino das fontes.
- **Roadmap:** antecipa as issues #13 e #14 e parte da #20. O texto da #12 sobre manter o `/dashboard` antigo até a fase 3 deixa de valer.

## 8. BDD

O comportamento está em [009-painel-em-react-embutido-no-binario.feature](009-painel-em-react-embutido-no-binario.feature). Cenários `009-01` a `009-07` e `009-65` são do servidor, testados em Go. Os demais são da tela, testados em Vitest.

| ID | Cenário |
| --- | --- |
| 009-01 | A tela abre sem sessão |
| 009-02 | Recarregar uma rota da tela devolve a tela |
| 009-03 | Arquivo com hash tem cache longo |
| 009-04 | Arquivo que não existe responde 404 |
| 009-05 | Servidor sem a tela gerada avisa como gerar e mantém a API |
| 009-06 | Endereço antigo de login leva ao login novo |
| 009-07 | A imagem Docker abre a tela e aceita o login |
| 009-08 | Quem não tem sessão vê o login |
| 009-09 | Login correto abre os projects |
| 009-10 | Senha incorreta mostra o erro e mantém o email |
| 009-11 | Excesso de tentativas pede para aguardar |
| 009-12 | Falha do servidor no login tem mensagem própria |
| 009-13 | O login devolve a pessoa à página pedida |
| 009-14 | Sessão terminada durante o uso volta ao login com aviso |
| 009-15 | Usuário removido volta ao login |
| 009-16 | Sair encerra a sessão |
| 009-17 | Primeiro acesso exige a troca de senha |
| 009-18 | Troca de senha aceita libera o painel |
| 009-19 | Senha fora das regras não é enviada |
| 009-20 | Confirmação diferente não é enviada |
| 009-21 | Senha atual incorreta mostra o erro |
| 009-22 | Senha nova igual à atual mostra o erro |
| 009-23 | Troca exigida durante o uso leva à troca de senha |
| 009-24 | Falha ao carregar o painel permite tentar de novo |
| 009-25 | Escolher um project lista as flags dele |
| 009-26 | O painel abre na tela de projects |
| 009-27 | A busca filtra as flags pelo nome |
| 009-28 | Project novo passa a existir na primeira flag |
| 009-29 | Nome de project inválido é recusado |
| 009-30 | Member vê o project liberado que ainda não tem flag |
| 009-31 | Project sem acesso mostra o aviso |
| 009-32 | Criar flag com percentual e sessões |
| 009-33 | Percentual fora do intervalo não é enviado |
| 009-34 | Editar flag envia o id e a version lidos |
| 009-35 | Desligar na página da flag mantém a estratégia |
| 009-36 | Conflito na edição mantém o que foi digitado e mostra o valor atual |
| 009-37 | Conflito ao desligar mostra o valor atual |
| 009-38 | Editar flag apagada por outra pessoa mostra o aviso |
| 009-39 | Criar flag com nome repetido não altera a existente |
| 009-40 | Nome de flag inválido não é enviado |
| 009-41 | Apagar flag depois da confirmação |
| 009-42 | Cancelar a confirmação não apaga |
| 009-43 | Conflito ao apagar mantém a flag |
| 009-44 | Admin lista os usuários |
| 009-45 | Admin cria um member com project liberado |
| 009-46 | Email repetido mostra o erro |
| 009-47 | Editar o acesso preserva project sem flag |
| 009-48 | Admin exige a troca de senha de um usuário |
| 009-49 | Admin remove um usuário |
| 009-50 | O último administrador não pode ser removido |
| 009-51 | Member não acessa os usuários |
| 009-52 | O tema escolhido continua depois de recarregar |
| 009-53 | A tela aberta sob /v1 vai para o endereço certo |
| 009-54 | Alterar usuário já removido atualiza a lista |
| 009-55 | Endereço desconhecido mostra página não encontrada |
| 009-56 | Falha ao salvar mantém o formulário |
| 009-57 | Clicar na linha da lista abre a página da flag |
| 009-58 | A visão geral diz quem recebe a feature |
| 009-59 | Endereço de flag que não existe mostra o aviso |
| 009-60 | A aba Métricas mostra as leituras das últimas 24 horas |
| 009-61 | Trocar o período consulta a janela certa |
| 009-62 | Flag sem leitura mostra o período vazio |
| 009-63 | Métricas desligadas no servidor mostram como ligar |
| 009-64 | Banco de métricas fora do ar permite tentar de novo |
| 009-65 | Recarregar a página de uma flag com ponto no nome devolve a tela |
| 009-66 | Project que já existe não é criado de novo |
| 009-67 | Member não cria project |
| 009-68 | Falha nas flags de um project não derruba os demais |
| 009-69 | Painel sem projects orienta o primeiro passo |
| 009-70 | O filtro separa as flags ligadas e desligadas |

## 9. Rollout

Um deploy só: a tela e a API estão no mesmo binário. Não há env nova no servidor nem migração de dado.

Antes do deploy, automação que use `GET /dashboard/` para saber se há sessão precisa trocar para `GET /me`.

Rollback é voltar à imagem anterior, que traz o painel e o login antigos. Os dados e as sessões servem às duas versões.

Aba aberta durante o deploy continua funcionando, porque já carregou todo o JS. Ao recarregar, o `no-cache` do `index.html` traz a versão nova.

## 10. Questões em aberto

Nenhuma.

## 11. Débitos aceitos

- **A tela de projects faz uma requisição por project** para contar as flags ligadas, porque a API não tem esse resumo. Atende dezenas de projects. Acima disso, vale uma rota própria, junto com o cadastro da spec 010.
- **A página da flag baixa a lista inteira do project** para mostrar uma flag, porque a API não tem leitura do valor gravado de uma só.
- **A tela é testada contra uma API em memória.** Os cenários de painel da spec 008 rodavam contra o servidor real e deixam de rodar. Uma diferença entre a API simulada e a real só aparece no `009-07` ou em uso, até a issue #16.
- **Identidade visual, contraste, 375 px e teclado** são conferidos à mão no pull request, sem teste automático.
- **Usuário removido** continua com o cookie válido por até 24 horas. A API já nega o acesso a flags e usuários. O encerramento imediato é a issue #10.
- **Safari em `http://localhost`** pode recusar o cookie `Secure`. O comportamento já existe hoje.
- **Textos de erro da API** servem de chave para seis mensagens da tela. Se o texto mudar no Go, a pessoa vê a mensagem genérica. A issue #22 cria o formato único de erro.
- **Limite de login por IP** continua em memória e por instância.
