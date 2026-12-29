# Product

<!-- impeccable:product-schema 1 -->

## Platform

web

## Users

Dois públicos principais:

- **Times que precisam de um serviço de feature flags**, para liberar uma feature aos poucos e desligá-la sem redeploy.
- **Pessoas desenvolvedoras backend em Go**, que integram o SDK na aplicação e consultam as flags no código.

## Product Purpose

O Flaguinho liga, libera para uma parte dos usuários e desliga features sem redeploy. Também serve conteúdo dinâmico em JSON pelo Content Hub.

O sucesso tem quatro medidas, sem ordem de prioridade definida:

- Times usando o Flaguinho em produção.
- Mais issues e pull requests da comunidade.
- Quem chega cria e lê a primeira flag em poucos minutos.
- O projeto serve para aprender e como trabalho público de quem contribui.

## Positioning

A aplicação decide sem rede. O SDK guarda as flags em memória, avalia cada uma no próprio processo e as atualiza por polling. Se o servidor cair, vale o último valor conhecido.

## Operating Context

- **Integração:** SDK em Go, instalado com `go get`, ou API HTTP.
- **Execução:** Docker, Docker Compose, binário Go ou sidecar no Kubernetes.
- **Gestão das flags:** API HTTP ou painel em `/dashboard`.
- **Avaliação do produto:** README, exemplos, site do guia e código aberto no GitHub.

## Capabilities and Constraints

- **Feature Flag (AP):** kill switch, rollout por percentual ou por `session_id`, com flags separadas por `project`.
- **Content Hub (CP na API):** conteúdo por peso ou por `session_id`, sem separação por `project`. No SDK, a leitura usa cache e tem consistência eventual.
- **Propagação:** a mudança chega no próximo polling. Não há server-push.
- **Escala indicada:** dezenas a centenas de flags por `project`. Não é indicado para consistência imediata em todas as flags nem para milhares de flags com segmentação avançada.
- **Persistência:** arquivos JSON ou MongoDB.
- **SDK:** só em Go.
- **Site:** HTML estático em `site/`, sem etapa de build e publicado no GitHub Pages.
- **Painel:** em React com TypeScript, com código em `web/` e embutido no binário Go por `internal/dashboard`. Organiza as flags por `project`, gerencia flags e usuários e mostra as métricas de leitura.
- **Termos mantidos em inglês:** feature flag, rollout, kill switch, polling, `project`, SDK.

## Brand Commitments

- Projeto da família Caramelo Tech. O manual fica em `brand/`, no repositório `caramelotech/.github`, e a seção "Família de projetos" define o que é comum e o que é próprio do Flaguinho.
- Assinatura "um projeto Caramelo Tech" no rodapé do site e no README.
- Voz próxima, clara, direta e honesta. Botões, instalação, erros e segurança trazem só a instrução.
- Conteúdo em português do Brasil.
- O gopher do banner é baseado no Go gopher, de Renée French (CC BY 4.0), e o crédito deve ser mantido.

## Evidence on Hand

- Exemplos executáveis em `examples/`.
- Decisões de projeto em `docs/specs/`.
- Teste de carga manual em `loadtest/`, sem resultados publicados.
- Imagem no Docker Hub: `caramelotech/flaguinho`.
- Licença MIT e código aberto.

Não há depoimentos, clientes, números de uso, benchmarks nem métricas de disponibilidade registrados. Não invente nenhum deles.

## Product Principles

1. **A aplicação sempre tem uma resposta.** A falha do servidor de flags não pode virar falha de quem o usa.
2. **Desligar é tão fácil quanto ligar.** O caminho de volta aparece junto com o de ida.
3. **A primeira flag vem rápido.** A documentação começa pelo que a pessoa precisa fazer.
4. **Os limites ficam à vista.** Atraso do polling, escala e casos em que não usar são ditos com clareza.
5. **Quem está começando também lê.** O projeto serve para produção e para aprender.

## Accessibility & Inclusion

Requisitos do manual de marca:

- Contraste de pelo menos 4,5:1 em texto normal e 3:1 em texto grande e ícones.
- Foco visível pelo teclado e altura mínima de 44 px nos botões.
- Transições somem para quem pede menos movimento.
- Temas claro e escuro, conferidos também em 375 px.
- Erros sempre com texto, nunca só com cor.
- Linguagem neutra, sem trocar letras.
