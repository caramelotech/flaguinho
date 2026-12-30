# 012 — Testes de navegador do painel

- **Status:** Em implementação
- **Autor:** Yuri Mota
- **Data:** 2026-12-29
- **RFC relacionada:** nenhuma
- **Specs relacionadas:** [009](009-painel-em-react-embutido-no-binario.md)
- **Issues:** [#16](https://github.com/caramelotech/flaguinho/issues/16)
- **BDD:** [012-testes-de-navegador.feature](012-testes-de-navegador.feature)

## 1. Contexto e problema

A spec 009 cobre o painel com Vitest e `fakeApi`. A issue #16 pede o mesmo fluxo no navegador de verdade: login, edição de uma flag e desligamento.

## 2. Objetivos e não-objetivos

**Objetivos**
- Subir o servidor real com o painel gerado.
- Entrar, trocar a senha temporária, criar um project, editar o percentual da flag e desligá-la.
- Rodar esse fluxo no CI depois do build do painel.

**Não-objetivos**
- Recobrir cada cenário da spec 009 no navegador.
- Testar Content Hub, histórico ou visual.

## 3. Solução

Playwright, em `web/e2e`, abre Chromium contra um servidor na porta 3016 com `REPOSITORY_TYPE=jsonfile` e dados novos. `make web-e2e` gera o painel e roda o teste. O CI instala o Chromium e executa o mesmo comando depois de `npm --prefix web test`.
