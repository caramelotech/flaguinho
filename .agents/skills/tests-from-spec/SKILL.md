---
name: tests-from-spec
description: Gera testes Go do Flaguinho a partir do BDD .feature da spec em docs/specs, um caso por cenário, no padrão de teste que o repositório já usa. Use quando o usuário pedir para gerar testes da spec, testes a partir do BDD, ou rodar /spec-tests ou /tests-from-spec.
argument-hint: número ou caminho da spec
when-to-use: gerar testes da spec, testes do BDD, testes a partir da spec, /spec-tests
---

# Gerar testes a partir do BDD

O `.feature` é a fonte. Cada cenário vira teste Go. A spec Markdown entra só para achar arquivos, rotas e o pacote.

Pedido: `$ARGUMENTS`

Leia `.agents/skills/write-spec/references/bdd.md` para o significado das tags e da cobertura.

## Passos

1. Resolva o par `docs/specs/NNN-....md` e `docs/specs/NNN-....feature`. Sem `.feature`, pare e peça `/spec` para gerar o BDD.
2. Leia os testes do pacote que a spec altera. Siga o estilo que já existe: `testing`, tabela quando o pacote já usa tabela, `httptest` no handler, mock no service, `mongodbtest` quando o repositório MongoDB já é testado assim.
3. Não introduza Godog, Cucumber nem outra dependência. O repositório testa em Go.
4. Para cada tag `@NNN-NN`, escreva pelo menos um teste. O nome ou o comentário do caso contém `NNN-NN`. Um cenário observado no servidor e no SDK vira teste em cada módulo.
5. O teste afirma o `Então` do cenário: status, corpo, erro, valor persistido, ou efeito que não acontece. Não afirme detalhe que o cenário e a spec não pedem.
6. Teste de servidor: `go test ./... --race`. Teste de SDK: `go -C sdk test ./... --race`. MongoDB só com `MONGODB_TEST_URI`, como o restante do repositório.
7. Se um cenário não puder ser testado com o código atual, pare e diga qual tag ficou sem teste. Não marque a spec como implementada.
8. Quando todos os cenários tiverem teste passando, mude o status da spec para `Implementada`.
9. Responda em português com a tabela tag → teste, o comando que rodou, e qualquer cenário que ficou de fora.
