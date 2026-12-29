---
name: grill-me
description: Entrevista o usuário em blocos de perguntas com opções, até fechar as decisões de uma issue, RFC, spec ou ADR. Use quando o usuário pedir /grill-me, pedir para ser questionado, ou quando outra skill do fluxo precisar de uma decisão humana.
argument-hint: assunto da entrevista
when-to-use: grill-me, me questione, fechar decisões, pergunta humana, /grill-me
---

# Grill me

Entrevista com o usuário no loop. O objetivo é uma decisão dele, registrada, e não um plano que ele só confirma.

Pedido: `$ARGUMENTS`

Leia esta skill por inteiro. Não delegue a entrevista para outra skill.

## Regras

- Junte num bloco as decisões abertas da etapa que não dependem umas das outras. Espere as respostas do bloco antes do próximo.
- Pergunta cuja opção muda com outra resposta fica para o bloco seguinte.
- Apresente o bloco como opções da IA. Cada pergunta tem pelo menos duas opções concretas. A primeira é a recomendação, com o motivo em uma frase. O usuário pode selecionar uma opção ou descrever outra resposta.
- Quando o agente tiver formulário de opções, use esse formulário. Sem ele, mostre o mesmo bloco em texto, com as perguntas numeradas e as opções de cada uma.
- Fato se busca. Leia a issue, o código, `AGENTS.md`, a RFC, a spec e os ADRs antes de perguntar. Não pergunte o que o repositório já responde.
- Decisão é do usuário. Não escolha rota, default, erro, banco, tradeoff ou recorte de escopo no lugar dele.
- Resposta vaga não fecha a decisão. Devolva só essa pergunta, de novo em opções, com a recomendação mais concreta.
- "Não sei" é resposta válida. Registre a lacuna e não invente o contrato.
- Se a pergunta depender de ver ou sentir o resultado, pare a entrevista, diga o que precisa ser visto, e retome depois.
- Não implemente código, não escreva teste e não abra PR durante a entrevista.
- A etapa que chamou esta skill grava o documento. Esta skill só conduz a pergunta e devolve a decisão.

## Formato

No formulário, cada pergunta do bloco leva as opções e deixa o usuário descrever outra resposta.

Sem o formulário:

```text
1. <uma decisão>
Recomendação: <resposta> — <motivo em uma frase>
- <opção recomendada>
- <outra opção>
```

## Fim

A entrevista termina quando não resta decisão que mude o documento da etapa. Então mostre o entendimento em poucas linhas e pergunte, em opções, se pode gravar ou avançar. Só siga depois dessa confirmação.
