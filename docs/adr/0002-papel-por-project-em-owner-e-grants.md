# 0002 — Papel por project em owner e grants

- **Status:** Aceita
- **Data:** 2026-12-31
- **RFC:** [RFC 003](../rfc/003-granularidade-de-permissoes-de-usuarios.md)
- **Spec:** [013](../specs/013-granularidade-de-permissoes-de-usuarios.md)
- **Issue:** https://github.com/caramelotech/flaguinho/issues/20

A conta gravava um `role` e uma lista de `projects`, e o admin via todos os projects. A entrega precisa da mesma pessoa viewer num project e writer em outro. Ficou decidido gravar `owner` e `grants`, cada grant com project e papel. Voltar ao par `role` e `projects` exige migrar de novo o dado já regravado.

O número 0002 evita colidir com o ADR 0001, que já existe na branch da issue 9.

## Opções consideradas

- Manter um papel na conta e a lista de projects. Mais simples, e não permite papéis diferentes por project.
- Gravar o papel junto de cada project, e `owner` para quem alcança todos. Escolhida.

## Consequências

- `GET /me` e `GET /users` deixam de devolver `role` e `projects`.
- A subida regrava `admin` como owner e `member` como writer antes de atender pedido.
