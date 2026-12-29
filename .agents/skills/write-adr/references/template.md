# Modelo de ADR

O ADR vive em `docs/adr/NNNN-titulo-em-kebab.md`. O próximo número é o maior `NNNN` de `docs/adr/` mais 1, com quatro dígitos. Crie a pasta só quando o primeiro ADR for gravado.

Um ADR registra que a decisão foi tomada e por quê. Pode ser um parágrafo.

```markdown
# NNNN — Título curto

- **Status:** Aceita
- **Data:** AAAA-MM-DD
- **RFC:** [RFC NNN](../rfc/NNN-....md)
- **Spec:** [NNN](../specs/NNN-....md)
- **Issue:** <url ou número>

<1 a 3 frases: o contexto, o que foi decidido e por quê.>
```

Inclua `## Opções consideradas` só quando a alternativa rejeitada precisar ser lembrada. Inclua `## Consequências` só quando o efeito colateral não for óbvio.

## Quando gravar

As três condições precisam ser verdade:

1. Difícil de reverter.
2. Surpreendente sem o contexto.
3. Resultado de um tradeoff real.

Se qualquer uma faltar, não grave ADR. A decisão permanece na RFC ou na spec.

RFC 001 e as specs já decididas não são reescritas como ADR, salvo pedido do usuário.
