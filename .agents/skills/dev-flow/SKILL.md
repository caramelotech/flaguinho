---
name: dev-flow
description: Conduz o fluxo de desenvolvimento do Flaguinho com o usuário no loop, da issue até o PR. Use quando o usuário pedir o fluxo, desenvolver uma issue com IA, ou rodar /run.
argument-hint: link ou número da issue, e a descrição
when-to-use: fluxo de desenvolvimento, desenvolver issue, /run
---

# Fluxo de desenvolvimento

Uma issue entra com link e descrição. Cada etapa espera o usuário. A entrevista segue `.agents/skills/grill-me/SKILL.md`: blocos de perguntas com opções, e o usuário seleciona ou descreve.

Pedido: `$ARGUMENTS`

## Harness

- Skills deste fluxo: `grill-me`, `write-rfc`, `write-spec`, `write-adr`, `tdd`, `implement-from-spec`.
- Leia `AGENTS.md` antes de propor desenho ou código.
- Se houver MCP de contexto Go disponível, use-o para ler o projeto. Sem o MCP, leia o repositório direto.
- A entrega fica numa branch `feature/` da issue, criada a partir da branch padrão. Não grave RFC, spec, ADR, teste nem código na branch padrão nem numa branch de outro trabalho.

## Etapas

Não pule etapa. Não avance sem a confirmação do usuário na etapa atual. Essa confirmação também sai em opções, pela skill `grill-me`: seguir, ou descrever o ajuste.

1. **Issue.** Leia o link ou o número com `gh issue view` e a descrição recebida. Repita o entendimento em poucas linhas e pergunte se pode abrir a RFC. Com o sim, crie a branch da issue se a branch atual ainda não for essa.
2. **RFC.** Siga `write-rfc`. A RFC compara as abordagens e só fica `Decidida` com confirmação. Sem RFC decidida, não escreva a spec.
3. **Spec.** Siga `write-spec`. A spec desce ao arquivo, à rota, ao default e ao erro. Status `Pronta para implementar` só com a seção 10 fechada e com confirmação.
4. **ADR.** Siga `write-adr`. Grave só decisão difícil de reverter, surpreendente e fruto de tradeoff. Se nenhuma passar, diga isso e peça confirmação para seguir.
5. **TDD.** Siga `tdd`. Os cenários viram testes, e os testes novos falham. Mostre a tabela e peça confirmação. O código ainda não começa.
6. **PR em draft.** Com a RFC decidida, a spec `Pronta para implementar`, o ADR resolvido e os testes de TDD falhando, proponha título e corpo. Depois do sim, faça commit só dos arquivos desta entrega, push e `gh pr create --draft`. Se o draft desta branch já existir, reutilize. O corpo, em português, usa Summary e Test plan e diz que a documentação e os testes que falham estão no PR. CI vermelho aqui é esperado. Não implemente código nesta etapa.
7. **Desenvolvimento.** Siga `implement-from-spec` na branch do draft. Se a spec tiver fatias independentes, proponha o corte e só paralelize depois do sim. Fatia que compartilha arquivo fica em sequência. No fim, integre antes de julgar os testes. Depois do sim, commit e push nesta branch atualizam o mesmo PR.
8. **Testes.** Rode os testes da entrega. Se falhar, volte ao desenvolvimento, corrija e rode de novo. Se a mesma falha voltar depois da correção, pare e pergunte.
9. **`make ci`.** Rode `make ci` na raiz. Se falhar, volte ao desenvolvimento, corrija e rode de novo. Não pule fmt, teste, build ou govulncheck.
10. **PR para review.** Com `make ci` verde e a spec `Implementada`, faça push do que faltar e proponha o título e o corpo atualizados. Depois do sim, atualize o PR e tire o draft com `gh pr ready`. Não abra um segundo PR. O corpo segue o padrão do repositório: Summary e Test plan em português.

## Parada

Pare e mostre o que falta quando uma etapa depender de decisão ainda aberta. Não complete contrato, RFC ou spec em silêncio.
