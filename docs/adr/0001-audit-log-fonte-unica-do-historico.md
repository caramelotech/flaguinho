# 0001 — Audit log como fonte única do histórico

- **Status:** Aceita
- **Data:** 2026-12-29
- **RFC:** [RFC 002](../rfc/002-historico-com-valor-antes-e-depois.md)
- **Spec:** [010](../specs/010-historico-com-valor-antes-e-depois.md)
- **Issue:** https://github.com/caramelotech/flaguinho/issues/9

O histórico com valor antes e depois precisa de uma fonte consultável. Em 2026-12-29 a entrega chegou a escolher um log separado, gravado só no MongoDB. No mesmo dia a decisão mudou: o `audit_log` já existente passa a guardar `before` e `after`, em arquivo JSON e no MongoDB, e a consulta lê só essa fonte. Uma segunda collection duplicaria a escrita e poderia divergir da trilha.

## Opções consideradas

- Ampliar o `audit_log` com o instantâneo antes e depois, nos dois armazenamentos.
- Guardar só o estado novo e reconstruir o anterior na consulta.
- Criar um histórico próprio, separado da trilha.

## Consequências

Evento gravado antes desta entrega continua sem `before` e `after`, e a consulta devolve os dois nulos. Arquivo JSON e MongoDB respondem as rotas de histórico. Não existe `history_log` nem `history_disabled`.
