# Uso com IA

Fluxo compartilhado para desenvolver uma issue com o usuário no loop. As regras ficam em `.agents/`, sem pasta de um agente específico.

Rode estes comandos na raiz do repositório. Um agente que carrega `.agents/commands/` e `.agents/skills/` expõe os atalhos. Qualquer outro agente segue os mesmos arquivos a partir de `AGENTS.md`.

## Fluxo

`/run` conduz a issue inteira. Cada etapa espera a sua confirmação. As perguntas saem em blocos, como opções da skill `grill-me`: você seleciona uma opção ou descreve a resposta.

1. Link da issue e descrição.
2. `/rfc` escreve o desenho e o tradeoff de cada abordagem. Toda issue passa por RFC.
3. `/spec` escreve a spec e o BDD, com os detalhes de implementação.
4. `/adr` grava só a decisão difícil de reverter, surpreendente e fruto de tradeoff.
5. `/tdd` transforma os cenários do `.feature` em testes e confirma que eles falham.
6. O PR abre em draft, com a documentação e os testes que ainda falham.
7. `/implement-spec` implementa o código na branch desse PR. Fatias independentes podem andar em paralelo, depois da sua confirmação.
8. Os testes rodam de novo. Falha volta para o desenvolvimento.
9. `make ci` roda na raiz. Falha volta para o desenvolvimento.
10. O mesmo PR sai do draft e fica para review depois da sua confirmação.

```text
/run https://github.com/caramelotech/flaguinho/issues/9
/grill-me o recorte da issue 9
```

RFC em `docs/rfc/`. Spec em `docs/specs/`. ADR em `docs/adr/`, criado só quando a primeira decisão desse tipo for gravada.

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
| `Implementada` | Testes dos cenários passando, código pronto e `make ci` verde |

## `/rfc`

Cria ou atualiza `docs/rfc/NNN-titulo-em-kebab.md`.

```text
/rfc 9
/rfc docs/rfc/001-banco-de-metricas-de-leitura.md
```

A RFC compara as abordagens e registra a solução escolhida. Status `Decidida` só com as perguntas fechadas e com a sua confirmação. A spec não começa antes disso.

Skill correspondente: `/write-rfc`.

## `/spec`

Cria ou atualiza o par `.md` + `.feature`.

```text
/spec métricas de leitura de flags a partir da RFC 001
/spec docs/specs/004-metricas-de-leitura.md
/spec 004
```

O pedido pode ser a descrição da entrega, o caminho da spec ou o número.

O comando lê o código atual, a RFC decidida e as specs que a mudança toca. Se faltar decisão que muda o contrato, ele pergunta antes de gravar, em blocos de opções.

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

## `/adr`

Grava `docs/adr/NNNN-titulo-em-kebab.md` quando a decisão passa nas três condições: difícil de reverter, surpreendente sem contexto e fruto de tradeoff real.

```text
/adr 004
```

Se nenhuma decisão da entrega pedir ADR, o comando diz isso e o fluxo segue.

Skill correspondente: `/write-adr`.

## `/tdd`

Gera os testes a partir do `.feature`, antes do código. Cenário de servidor e de SDK vira teste em Go. Cenário de tela vira teste em Vitest, em `web/`.

```text
/tdd 004
/spec-tests 004
```

`/spec-tests` é o mesmo passo.

Cada tag `@NNN-NN` vira pelo menos um teste. O nome ou o comentário do caso contém `NNN-NN`. O teste afirma o `Então` do cenário. O teste novo deve falhar, porque o comportamento ainda não foi implementado.

Os testes seguem o padrão do repositório: `testing`, `httptest`, mocks e `mongodbtest` quando o pacote já usa isso. Servidor: `go test ./... --race`. SDK: `go -C sdk test ./... --race`. Painel: Vitest com Testing Library, em `web/src/**/*.test.tsx`, com `make web-test`.

O status continua `Pronta para implementar`.

Skill correspondente: `/tdd`.

## `/implement-spec`

Implementa no código o que a spec já fechou, depois dos testes de `/tdd`.

```text
/implement-spec 004
/implement-spec docs/specs/004-metricas-de-leitura.md
```

O comando só segue se o status for `Pronta para implementar`, a seção 10 não tiver pergunta aberta e os testes dos cenários já existirem. Specs `001`, `002` e `003` no formato histórico precisam ser reescritas com `/spec` antes.

Ele altera só o que a spec descreve, roda os testes até passarem e roda `make ci`. Com os dois verdes, o status passa a `Implementada`. O trabalho entra no PR em draft. Esta etapa não tira o draft.

Skill correspondente: `/implement-from-spec`.

## Exemplo

```text
/run 9
```

Ou, etapa por etapa:

```text
/rfc 9
/spec histórico de flags a partir da RFC da issue 9
/adr 010
/tdd 010
/implement-spec 010
```

No `/run`, o PR em draft abre depois do `/tdd`, e o mesmo PR vai para review só depois de `make ci` verde. Revise a RFC, a spec e os testes que falharam antes de confirmar o código.

## Onde está cada regra

| Assunto | Arquivo |
| --- | --- |
| Comando `/run` | `.agents/commands/run.md` |
| Comando `/grill-me` | `.agents/commands/grill-me.md` |
| Comando `/rfc` | `.agents/commands/rfc.md` |
| Comando `/spec` | `.agents/commands/spec.md` |
| Comando `/adr` | `.agents/commands/adr.md` |
| Comando `/tdd` | `.agents/commands/tdd.md` |
| Comando `/implement-spec` | `.agents/commands/implement-spec.md` |
| Comando `/spec-tests` | `.agents/commands/spec-tests.md` |
| Entrevista | `.agents/skills/grill-me/SKILL.md` |
| Modelo da RFC | `.agents/skills/write-rfc/references/template.md` |
| Modelo da spec | `.agents/skills/write-spec/references/template.md` |
| Formato do BDD | `.agents/skills/write-spec/references/bdd.md` |
| Modelo do ADR | `.agents/skills/write-adr/references/template.md` |
