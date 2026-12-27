---
name: implement-from-spec
description: Implementa no código do Flaguinho o que a spec de docs/specs já fechou, seguindo os detalhes de implementação e sem gerar os testes BDD. Use quando o usuário pedir para implementar a spec, codar a spec, ou rodar /implement-spec ou /implement-from-spec.
argument-hint: número ou caminho da spec
when-to-use: implementar spec, implementar a spec, codar a spec, /implement-spec
---

# Implementar a partir da spec

A spec é o contrato. O código segue a seção 6 e os contratos da seção 5. O BDD em `.feature` descreve o comportamento que os testes vão cobrir depois.

Pedido: `$ARGUMENTS`

## Passos

1. Resolva o arquivo: número `NNN`, caminho `.md`, ou caminho `.feature`. Leia o par `docs/specs/NNN-....md` e `docs/specs/NNN-....feature`.
2. Se a spec for `001`, `002` ou `003` e ainda estiver no formato histórico, pare e peça para reescrever no modelo de `/spec` antes de implementar.
3. Se o status não for `Pronta para implementar`, ou se a seção 10 tiver pergunta aberta, pare e mostre o que falta. Não complete o contrato no código.
4. Leia `AGENTS.md` e os arquivos citados na seção 6.
5. Implemente só o que a spec descreve. Rota nova entra na tabela de rotas do handler, com o middleware que a spec nomeou. SDK não importa `internal/`.
6. Se o código atual impedir um detalhe da spec, pare e diga o conflito. Não mude a spec em silêncio.
7. Atualize Bruno, exemplo, `site/` e `AGENTS.md` somente quando a seção 6 pedir.
8. Não escreva os testes dos cenários nesta skill. Rode os testes que já existem e que a mudança pode quebrar: `go test ./... --race` no servidor, e `go -C sdk test ./... --race` se o SDK mudou.
9. Deixe o status da spec em `Pronta para implementar`. `Implementada` só depois que `/spec-tests` cobrir os cenários.
10. Responda em português com os arquivos alterados, o resultado dos testes existentes, e o lembrete de rodar `/spec-tests` com o mesmo número.
