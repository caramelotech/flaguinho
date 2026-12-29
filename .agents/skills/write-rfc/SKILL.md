---
name: write-rfc
description: Escreve ou atualiza a RFC de uma issue do Flaguinho em docs/rfc, com desenho, tradeoffs e a solução escolhida. Use quando o usuário pedir RFC, tradeoff, desenho de arquitetura, ou rodar /rfc ou /write-rfc.
argument-hint: link ou número da issue, ou caminho da RFC
when-to-use: escrever RFC, tradeoff, desenho de arquitetura, /rfc
---

# Escrever RFC

Toda issue passa por RFC antes da spec. A RFC deixa claro o desenho e o tradeoff de cada abordagem.

Pedido: `$ARGUMENTS`

Leia `.agents/skills/write-rfc/references/template.md` e `.agents/skills/grill-me/SKILL.md` antes de gravar.

## Passos

1. Resolva a issue: URL, número, ou o texto que o usuário passou. Com número ou URL, leia a issue com `gh issue view`.
2. Leia `AGENTS.md`, `docs/rfc/` e o código que a issue toca. Fato do repositório não vira pergunta.
3. Se o pedido já for um caminho ou número de RFC, edite esse arquivo. Senão, crie `docs/rfc/NNN-titulo-em-kebab.md` em `Rascunho`.
4. Conduza as decisões com `grill-me`, em blocos de perguntas com opções. Pergunte só o que muda abordagem, objetivo, não-objetivo, contrato de alto nível ou risco aceito.
5. Depois das respostas do bloco, grave as decisões no arquivo. A solução escolhida e o Como recebem a decisão. Não acumule para o fim da RFC.
6. A seção 4 compara as abordagens. A seção 6 usa diagrama e só o contrato que o diagrama não mostra.
7. Status `Decidida` só com a seção 8 vazia e com o usuário confirmando o entendimento. Senão, mantenha `Rascunho`.
8. Não escreva spec, ADR, teste nem código nesta skill.
9. Responda em português com o caminho, o status e a pergunta que ainda impede a spec.

## Nível

A RFC precisa bastar para discordar do desenho. Arquivo, função, middleware e assinatura ficam para a spec.
