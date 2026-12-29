---
name: write-adr
description: Grava em docs/adr a decisão técnica difícil de reverter, surpreendente e fruto de tradeoff, depois da RFC e da spec. Use quando o usuário pedir ADR, registrar decisão técnica, ou rodar /adr ou /write-adr.
argument-hint: número da spec, da RFC, ou caminho do ADR
when-to-use: ADR, decisão técnica, /adr
---

# Gravar ADR

Pedido: `$ARGUMENTS`

Leia `.agents/skills/write-adr/references/template.md` e `.agents/skills/grill-me/SKILL.md`.

## Passos

1. Leia a RFC decidida, a spec e os ADRs que já existem em `docs/adr/`.
2. Liste só as decisões que passam nas três condições do modelo. Mostre a lista ao usuário, inclusive quando a lista estiver vazia.
3. Pergunte com `grill-me`, num bloco: para cada candidata, gravar este ADR? Cada pergunta traz a recomendação e o motivo em uma frase, em opções. Espere as respostas do bloco.
4. Grave um arquivo por decisão confirmada, no modelo. Não grave ADR de decisão fácil de reverter, óbvia, ou sem alternativa real.
5. Se a spec ou a RFC ainda tiver a decisão só na conversa, pare e peça para fechar o documento antes do ADR.
6. Não implemente código e não escreva teste.
7. Responda em português com os caminhos gravados, ou com a frase de que nenhuma decisão desta entrega pede ADR.

O ADR aponta para a RFC e para a spec. Ele não substitui esses documentos.
