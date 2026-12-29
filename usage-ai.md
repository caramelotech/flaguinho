# Uso com IA

Fluxo compartilhado para escrever spec de implementação, implementar o código e gerar os testes a partir do BDD. As regras ficam em `.agents/`, sem pasta de um agente específico.

Rode estes comandos na raiz do repositório. Um agente que carrega `.agents/commands/` e `.agents/skills/` expõe os atalhos `/spec`, `/implement-spec` e `/spec-tests`. Qualquer outro agente segue os mesmos arquivos a partir de `AGENTS.md`.

## Fluxo

1. `/spec` escreve a spec e o BDD.
2. `/implement-spec` implementa o código da spec fechada.
3. `/spec-tests` gera os testes a partir do `.feature`: Go para servidor e SDK, Vitest para o painel.

RFC continua em `docs/rfc/`. A spec só começa depois que a RFC relacionada estiver decidida.

## Arquivos da spec

Cada spec nova é um par com o mesmo número e o mesmo título:

| Arquivo | Conteúdo |
| --- | --- |
| `docs/specs/NNN-titulo-em-kebab.md` | Contexto, contratos, detalhes de implementação, impactos e rollout |
| `docs/specs/NNN-titulo-em-kebab.feature` | BDD em Gherkin. Fonte do comportamento e dos testes |

A próxima spec usa o próximo número livre, com três dígitos. Specs `001`, `002` e `003` são registro histórico.

O `.feature` usa `# language: pt`. Cada cenário leva a tag `@NNN-NN`. A seção 8 do Markdown só aponta o `.feature` e lista esses identificadores.

Status da spec:

| Status | Quando |
| --- | --- |
| `Rascunho` | Ainda há pergunta que muda arquivo, rota, campo, erro ou cenário |
| `Pronta para implementar` | Contratos e detalhes de implementação fechados, com cenário para cada objetivo e cada erro |
| `Implementada` | Código pronto e todos os cenários com teste passando |

## `/spec`

Cria ou atualiza o par `.md` + `.feature`.

```text
/spec métricas de leitura de flags a partir da RFC 001
/spec docs/specs/004-metricas-de-leitura.md
/spec 004
```

O pedido pode ser a descrição da entrega, o caminho da spec ou o número.

O comando lê o código atual, a RFC relacionada e as specs que a mudança toca. Se faltar decisão que muda o contrato, ele pergunta antes de gravar.

A spec Markdown segue estas seções:

1. Contexto e problema
2. Objetivos e não-objetivos
3. Solução
4. Fluxo
5. Contratos
6. Detalhes de implementação
7. Impactos
8. BDD
9. Rollout
10. Questões em aberto
11. Débitos aceitos

A seção 6 cita arquivo, rota, middleware, assinatura, env, índice e ordem das operações. Esse texto é o roteiro de `/implement-spec`.

`/spec` não implementa código e não escreve teste.

Skill correspondente: `/write-spec`.

## `/implement-spec`

Implementa no código o que a spec já fechou.

```text
/implement-spec 004
/implement-spec docs/specs/004-metricas-de-leitura.md
```

O comando só segue se o status for `Pronta para implementar` e a seção 10 não tiver pergunta aberta. Specs `001`, `002` e `003` no formato histórico precisam ser reescritas com `/spec` antes.

Ele altera só o que a spec descreve, roda os testes que já existem e deixa o status em `Pronta para implementar`. Os testes dos cenários ficam para `/spec-tests`.

Skill correspondente: `/implement-from-spec`.

## `/spec-tests`

Gera testes a partir do `.feature`. Cenário de servidor e de SDK vira teste em Go. Cenário de tela vira teste em Vitest, em `web/`.

```text
/spec-tests 004
/spec-tests docs/specs/004-metricas-de-leitura.feature
```

Cada tag `@NNN-NN` vira pelo menos um teste. O nome ou o comentário do caso contém `NNN-NN`. O teste afirma o `Então` do cenário.

Os testes seguem o padrão do repositório: `testing`, `httptest`, mocks e `mongodbtest` quando o pacote já usa isso. Servidor: `go test ./... --race`. SDK: `go -C sdk test ./... --race`. Painel: Vitest com Testing Library, em `web/src/**/*.test.tsx`, com `make web-test`.

Quando todos os cenários tiverem teste passando, o status da spec passa a `Implementada`.

Skill correspondente: `/tests-from-spec`.

## Exemplo

```text
/spec métricas de leitura de flags a partir da RFC 001
```

Revise `docs/specs/004-....md` e `docs/specs/004-....feature`. Com a spec em `Pronta para implementar`:

```text
/implement-spec 004
/spec-tests 004
```

## Onde está cada regra

| Assunto | Arquivo |
| --- | --- |
| Comando `/spec` | `.agents/commands/spec.md` |
| Comando `/implement-spec` | `.agents/commands/implement-spec.md` |
| Comando `/spec-tests` | `.agents/commands/spec-tests.md` |
| Modelo da spec | `.agents/skills/write-spec/references/template.md` |
| Formato do BDD | `.agents/skills/write-spec/references/bdd.md` |
