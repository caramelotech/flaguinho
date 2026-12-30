# 011 — Content Hub no painel

- **Status:** Em implementação
- **Autor:** Yuri Mota
- **Data:** 2026-12-29
- **RFC relacionada:** nenhuma
- **Specs relacionadas:** [009](009-painel-em-react-embutido-no-binario.md)
- **Issues:** parte da [#19](https://github.com/caramelotech/flaguinho/issues/19) que a API atual já permite
- **BDD:** [011-content-hub-no-painel.feature](011-content-hub-no-painel.feature)

## 1. Contexto e problema

O painel da spec 009 opera flags, métricas e usuários. O Content Hub continua só na API: `GET /contenthubs`, `GET /contenthub/{key}`, `PATCH /contenthub` e `DELETE /contenthub/{key}`. Qualquer login lê. Só admin cria, altera e remove.

A issue #19 pede também separar o Content Hub por `project`. Essa definição ainda está pendente. Esta spec cobre a tela na API global de hoje.

## 2. Objetivos e não-objetivos

**Objetivos**
- Listar conteúdos com busca e filtro por estado.
- Abrir um conteúdo e ver valor, sessões e pesos.
- Admin cria, edita, liga, desliga e apaga.
- Recusar JSON inválido e pesos que não somam 100 antes de enviar.
- Member só lê.
- Seguir a identidade e os padrões da spec 009.

**Não-objetivos**
- Separar Content Hub por `project`.
- Histórico do conteúdo. A rota entra no PR #38; a tela fica para depois do merge.
- Rota nova, campo novo ou mudança de erro na API.
- Testes em navegador real (issue #16).

## 3. Solução

A navegação ganha **Conteúdos**. A lista lê `GET /contenthubs`. A página lê `GET /contenthub/{key}`. A escrita envia o registro inteiro em `PATCH /contenthub`, como a API pede. `web/src/api.ts` continua o único `fetch`.

O valor, cada resposta de sessão e cada resposta de peso são JSON. A tela formata o JSON na leitura e recusa texto inválido na escrita. Se houver sessão, a lista precisa de `default`.

## 4. Rotas da tela

| Rota | Quem acessa |
| --- | --- |
| `/dashboard/contents` | qualquer login |
| `/dashboard/contents/new` | admin; member vê o aviso |
| `/dashboard/contents/{key}` | qualquer login; escrita só para admin |

## 5. Critério de pronto

Um admin cria, edita e apaga um conteúdo pela tela, sem `curl`. Um member abre a lista e o detalhe e não vê as ações de escrita.
