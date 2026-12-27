---
name: write-spec
description: Escreve ou atualiza uma spec de implementação do Flaguinho em docs/specs, com detalhes de código e o BDD em Gherkin no arquivo .feature irmão. Use quando o usuário pedir para criar spec, escrever spec, padronizar spec, gerar BDD, ou rodar /spec ou /write-spec.
argument-hint: descrição da entrega, ou caminho da spec
when-to-use: criar spec, escrever spec, atualizar spec, gerar BDD, spec de implementação, /spec
---

# Escrever spec de implementação

Leia e siga estes dois arquivos antes de gravar:

- `.agents/skills/write-spec/references/template.md` — seções, status e o que entra em detalhes de implementação
- `.agents/skills/write-spec/references/bdd.md` — formato do `.feature`

Pedido: `$ARGUMENTS`

## Quando usar

Use para spec nova e para atualizar spec que já segue o modelo. Specs `001`, `002` e `003` permanecem como registro histórico, salvo se o usuário pedir para reescrever uma delas no modelo novo.

RFC não é spec. Se o pedido for decisão de banco, tradeoff ou RFC, pare e diga que isso fica em `docs/rfc/`. Se existir RFC relacionada ainda sem decisão, não escreva a spec.

## Passos

1. Leia `AGENTS.md`, a RFC relacionada se houver, e as specs que a mudança toca.
2. Leia o código atual dos arquivos que a entrega vai alterar. A spec cita caminho real, rota real e middleware real.
3. Se faltar decisão que muda arquivo, rota, campo, default, erro ou cenário, pergunte antes de gravar. Não invente o contrato.
4. Escolha o número: liste `docs/specs/`, pegue o maior `NNN` e some 1. Arquivo novo: `docs/specs/NNN-titulo-em-kebab.md` e `docs/specs/NNN-titulo-em-kebab.feature`. Título em português, minúsculas, sem acento.
5. Escreva os dois arquivos na mesma passagem. A spec segue o modelo. O `.feature` segue o BDD. A seção 8 da spec só aponta o `.feature` e lista os identificadores.
6. Status `Rascunho` se a seção 10 ainda tiver pergunta aberta. Status `Pronta para implementar` só com detalhes de implementação fechados e um cenário para cada objetivo e cada erro do contrato.
7. Não implemente código e não escreva teste Go nesta skill. Isso é `/implement-spec` e `/spec-tests`.
8. Responda em português com os dois caminhos, o status, e as perguntas que ainda impedem implementar.

## Atualizar spec existente

Se `$ARGUMENTS` for um caminho ou um número de spec já no modelo novo, edite o par `.md` + `.feature`. Mudança de comportamento atualiza o cenário e o detalhe de implementação na mesma passagem. Identificador de cenário já usado não muda de significado.
