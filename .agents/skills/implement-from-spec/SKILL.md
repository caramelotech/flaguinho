---
name: implement-from-spec
description: Implementa no código do Flaguinho o que a spec de docs/specs já fechou, depois dos testes de TDD, e repete até os testes e o make ci passarem. Use quando o usuário pedir para implementar a spec, codar a spec, ou rodar /implement-spec ou /implement-from-spec.
argument-hint: número ou caminho da spec
when-to-use: implementar spec, implementar a spec, codar a spec, /implement-spec
---

# Implementar a partir da spec

A spec é o contrato. O código segue a seção 6 e os contratos da seção 5. Os testes dos cenários já existem e falham, porque `/tdd` rodou antes.

Pedido: `$ARGUMENTS`

## Passos

1. Resolva o arquivo: número `NNN`, caminho `.md`, ou caminho `.feature`. Leia o par `docs/specs/NNN-....md` e `docs/specs/NNN-....feature`.
2. Se a spec for `001`, `002` ou `003` e ainda estiver no formato histórico, pare e peça para reescrever no modelo de `/spec` antes de implementar.
3. Se o status não for `Pronta para implementar`, ou se a seção 10 tiver pergunta aberta, pare e mostre o que falta. Não complete o contrato no código.
4. Se algum cenário `@NNN-NN` ainda não tiver teste, pare e peça `/tdd` com o mesmo número.
5. Se o PR em draft desta entrega já existir, implemente na branch dele. Não abra outro PR e não tire o draft.
6. Leia `AGENTS.md` e os arquivos citados na seção 6.
7. Implemente só o que a spec descreve. Rota nova entra na tabela de rotas do handler, com o middleware que a spec nomeou. SDK não importa `internal/`.
8. Se o código atual impedir um detalhe da spec, pare e diga o conflito. Não mude a spec em silêncio.
9. Atualize Bruno, exemplo, `site/` e `AGENTS.md` somente quando a seção 6 pedir.
10. Rode os testes dos cenários. Servidor: `go test ./... --race`. SDK: `go -C sdk test ./... --race` se o SDK mudou. Painel: `npm --prefix web test` se a tela mudou. Se falhar, corrija o código e rode de novo. Se a mesma falha voltar, pare e pergunte.
11. Com os testes dos cenários verdes, rode `make ci` na raiz. Se falhar, corrija e rode de novo. Não marque a spec como implementada com `make ci` vermelho.
12. Quando todos os cenários tiverem teste passando e `make ci` estiver verde, mude o status da spec para `Implementada`.
13. Responda em português com os arquivos alterados, o resultado dos testes e o resultado de `make ci`. Deixar o PR para review é a última etapa de `/run`, depois da confirmação.
