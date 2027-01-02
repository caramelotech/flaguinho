# 0003 — Segredo de máquina por project no ambiente

- **Status:** Aceita
- **Data:** 2026-12-31
- **RFC:** [RFC 003](../rfc/003-granularidade-de-permissoes-de-usuarios.md)
- **Spec:** [013](../specs/013-granularidade-de-permissoes-de-usuarios.md)
- **Issue:** https://github.com/caramelotech/flaguinho/issues/20

`SERVICE_CLIENT_AT` e `SDK_CLIENT_AT` autenticavam a máquina em qualquer project. A entrega separa o SDK do backoffice e prende o segredo ao project. Ficou decidido guardar só `PROJECT_SDK_SECRETS` em JSON no ambiente. Esse segredo lê flag, lê Content Hub e grava métrica. A escrita de flag fica no login. O hash no banco permitiria emitir o segredo pelo painel, e foi recusado. Trocar o project ou o segredo passa a exigir redeploy.

## Opções consideradas

- Manter os dois tokens globais. Cliente atual continua, e um segredo vazado abre todos os projects.
- Guardar o segredo por project no banco, com hash. O painel emitiria sem redeploy.
- Guardar o JSON por project no ambiente. Escolhida.

## Consequências

- Os tokens globais deixam de autenticar feature flag.
- Qualquer segredo de `PROJECT_SDK_SECRETS` também lê o Content Hub.
- O segredo do SDK não escreve flag. A escrita fica na sessão de login.
- SDK, exemplos e o ambiente local precisam do segredo do project no mesmo corte.
