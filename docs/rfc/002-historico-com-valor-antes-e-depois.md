# RFC 002 — Histórico com valor antes e depois

- **Status:** Decidida
- **Autor:** IsaacDSC
- **Data:** 2026-12-29
- **Issue:** https://github.com/caramelotech/flaguinho/issues/9
- **Specs relacionadas:** [010](../specs/010-historico-com-valor-antes-e-depois.md)

## 1. Contexto

A fase 1 pede uma base segura para editar. A recusa de edição desatualizada já está na API e no painel. O critério de pronto da fase ainda pede que a API mostre quem mudou o quê.

A trilha de auditoria grava, depois de cada criação, atualização ou remoção bem-sucedida de flag ou de conteúdo: quem, ação, domínio, project, chave e horário. O valor anterior e o valor novo ficam de fora. A gravação é melhor-esforço: uma falha na trilha é registrada no log e a alteração de negócio segue válida. Leituras de SDK que só incrementam contador de estratégia não entram na trilha. Alterações de conta de usuário também não entram.

Não existe rota para consultar essa trilha. O painel React mostra a flag em Visão geral e Métricas. A tela de histórico por flag ficou para a issue 15, da fase 2. O pedido desta entrega é cobrir backend e frontend.

Uma flag gravada tem identidade, project, nome, estratégia, estado ligado ou desligado, data de criação e version. Um conteúdo do Content Hub tem identidade, chave, valor, descrição, estado, data de criação e estratégias de sessão e de balanceamento. O Content Hub não tem project, e a escrita exige papel de administrador. Um membro só acessa os projects liberados. O token de serviço grava na trilha o sentinela `service-account`.

Os registros já gravados não têm o valor antes nem o valor depois. Flags, conteúdos, usuários e a trilha continuam em arquivo JSON ou MongoDB. O histórico usa essa mesma trilha, `audit_log`.

A issue 9 pede guardar o valor antes e depois de cada alteração e expor uma rota para consultar esse histórico. A issue 15 pede mostrar o histórico de cada flag na tela, com o valor antes e depois e quem alterou, e depende da consulta da fase 1.

## 2. Objetivo

- Gravar, em cada alteração de negócio já auditada de flag e de Content Hub, o valor antes e o valor depois.
- Expor `GET /featureflag/{project}/history/{key}` e `GET /contenthub/history/{key}` para consultar o histórico.
- Mostrar o histórico da flag no painel, numa aba Histórico da página da flag, para a operação da fase 1 não depender de `curl`.
- Deixar o histórico do Content Hub consultável pela rota, sem tela nesta entrega.
- Manter a consulta do histórico da flag na mesma permissão de leitura da configuração da flag: token de serviço ou login, senha já trocada, e membro só no project liberado. O token do SDK fica de fora.
- Manter a consulta do histórico do conteúdo na mesma permissão de leitura da chave: token de serviço ou login, com a senha já trocada. O token do SDK fica de fora. A escrita continua só para administrador.
- Gravar o antes e o depois no `audit_log` já existente, em arquivo JSON e em MongoDB. A consulta lê só essa fonte, nos dois modos.

- Depois de apagar a flag, a consulta desse nome continua devolvendo o histórico, inclusive se a flag for recriada.
- Um nome de flag que nunca teve alteração devolve lista vazia.
- A consulta de conteúdo segue as mesmas regras: conteúdo apagado continua consultável, e chave que nunca existiu devolve lista vazia.
- Paginar a consulta com `page`, `limit` e `total_pages`. A página começa em 1. O limite padrão é 50 e o teto é 200.
- Limite fora de 1 a 200 responde `400`.
- `page` menor que 1 responde `400`. `page` acima de `total_pages` devolve `entries` vazias.
- Histórico sem entradas devolve `total_pages` igual a 0.
- Cada entrada devolve `email`, `action`, `created_at`, `before` e `after`.

## 3. Não-objetivo

- Trocar o armazenamento de flags, conteúdos, usuários ou da trilha.
- Auditar leitura de flag, leitura de conteúdo ou o incremento de contador de estratégia.
- Histórico de métricas de leitura.
- Tela de Content Hub e tela do histórico de conteúdo. A issue 19 continua à parte.
- Reverter uma flag ou um conteúdo a partir de uma entrada do histórico.
- Retenção automática ou expurgo do histórico nesta versão.
- Tornar a gravação do histórico transacional com a escrita de negócio.
- Uma segunda collection ou um segundo arquivo de histórico. A fonte continua sendo o `audit_log`.

## 4. Tradeoffs

### 4.1 Onde guardar o antes e o depois

#### Abordagem A — Ampliar o registro da trilha atual

Cada entrada passa a carregar o estado anterior e o estado novo, no mesmo armazenamento append-only.

| | |
| --- | --- |
| Ganho | Um registro só já responde quem, quando, o quê e os dois valores. A consulta da fase 1 lê a trilha que as escritas já alimentam. |
| Perda | O registro cresce. Entradas antigas ficam sem os dois valores e a consulta precisa dizer isso. |
| Stack | Arquivo JSON e MongoDB já guardam a trilha. A consulta nova precisa de leitura, que hoje não existe. |

#### Abordagem B — Guardar só o estado novo e reconstruir o anterior

A consulta ordena as entradas da mesma entidade e usa o estado novo da entrada anterior como valor antes.

| | |
| --- | --- |
| Ganho | Menos dado gravado em cada entrada. |
| Perda | A primeira entrada, um buraco na trilha ou uma falha melhor-esforço quebram a reconstrução. A remoção e a recriação com o mesmo nome misturam ciclos. |
| Stack | A consulta fica mais cara e menos confiável que ler os dois valores já gravados. |

#### Abordagem C — Histórico próprio, separado da trilha

A trilha continua como está. Um segundo registro guarda o antes e o depois.

| | |
| --- | --- |
| Ganho | A trilha atual não muda de forma. |
| Perda | Duas escritas por alteração, dois lugares para consultar e risco de uma existir sem a outra. |
| Stack | Um armazenamento a mais, sem ganho para a consulta que a fase 1 pede. |

**Comparação.** A abordagem A entrega o histórico com uma escrita e uma leitura. A B economiza espaço e perde o valor antes quando a trilha falha ou começa no meio. A C duplica o registro. Em 2026-12-29, IsaacDSC chegou a escolher um log separado. Ainda nesse dia, decidiu manter uma fonte só: o antes e o depois entram no `audit_log` já existente, sempre em append. A consulta lê só essa collection ou esse arquivo. Entrada antiga continua com antes e depois nulos.

### 4.2 O que entra em antes e depois

#### Abordagem A — Instantâneo da configuração gravada

O antes e o depois levam o registro como estava persistido: estado, estratégia e, na flag, a version. A criação deixa o antes vazio. A remoção deixa o depois vazio.

| | |
| --- | --- |
| Ganho | A tela mostra a configuração que valia, sem depender do registro atual. |
| Perda | O instantâneo repete campos que não mudaram. |
| Stack | O serviço já lê o registro atual antes de atualizar ou apagar. |

#### Abordagem B — Só os campos que mudaram

| | |
| --- | --- |
| Ganho | Entrada menor e leitura direta do que mudou. |
| Perda | A tela precisa do restante para ser útil, e a remoção não tem um "depois" parcial claro. |
| Stack | O serviço passa a calcular diferença, além de gravar. |

#### Abordagem C — Só o estado ligado ou desligado e o valor do conteúdo

| | |
| --- | --- |
| Ganho | Histórico curto. |
| Perda | Mudança de percentual, de sessão ou de descrição some. O critério de quem mudou o quê fica incompleto. |
| Stack | Pouca mudança, com perda de informação que a edição já altera. |

**Comparação.** A abordagem A preserva a configuração inteira. A B e a C escondem parte da alteração. A escolhida é A, em 2026-12-29, por IsaacDSC.

### 4.3 Como consultar

#### Abordagem A — Consulta por project e flag, e consulta por chave de conteúdo

A rota devolve as entradas daquela entidade, da mais recente para a mais antiga.

| | |
| --- | --- |
| Ganho | Casa com a página da flag e com a permissão por project. |
| Perda | Uma visão global de todas as alterações fica para depois. |
| Stack | O painel já abre a flag por project e nome. |

#### Abordagem B — Uma rota global da trilha, com filtros

| | |
| --- | --- |
| Ganho | Um administrador vê tudo de uma vez. |
| Perda | O membro precisa de filtro e de corte por project. A tela da flag vira um caso particular. |
| Stack | A permissão por project entra na consulta, não só na rota. |

#### Abordagem C — As duas consultas nesta entrega

| | |
| --- | --- |
| Ganho | Página da flag e visão global. |
| Perda | Dois contratos, dois cortes de permissão e mais tela do que a fase 1 pede. |
| Stack | Cabe, e atrasa o recorte mínimo. |

**Comparação.** A abordagem A atende a fase 1 e a página da flag. A B serve um administrador e complica o membro. A C entrega as duas e aumenta o contrato. A escolhida para a flag é A, em 2026-12-29, por IsaacDSC: consulta por project e flag, da mais recente para a mais antiga, com limite padrão 50 e teto 200. No mesmo dia, IsaacDSC pediu paginação no endpoint. O cursor chegou a ser escolhido e, ainda em 2026-12-29, foi substituído por `page`, `limit` e `total_pages`. O Content Hub entra com consulta por chave; ordem, limite e paginação do conteúdo acompanham a decisão da flag.

### 4.4 O que o painel mostra nesta entrega

#### Abordagem A — Aba de histórico na página da flag

A página da flag ganha a aba Histórico, ao lado de Visão geral e Métricas. Cada entrada mostra quem, quando, a ação e o antes e o depois.

| | |
| --- | --- |
| Ganho | O piloto vê quem mudou a flag sem `curl`. A issue 15 deixa de ser a primeira tela desse histórico. |
| Perda | A issue 15 encolhe para o que esta aba não cobrir. |
| Stack | O painel já tem a página da flag com abas e já consome a API JSON. |

#### Abordagem B — Só a rota nesta fase, tela na issue 15

| | |
| --- | --- |
| Ganho | A fase 1 fica no contrato da issue 9, no texto atual. |
| Perda | O piloto continua sem ver o histórico no painel. O pedido desta entrega pede frontend e backend. |
| Stack | A rota nasce sem consumidor no painel. |

#### Abordagem C — Página global de auditoria, sem aba na flag

| | |
| --- | --- |
| Ganho | Um lugar só para o histórico. |
| Perda | Quem está editando a flag sai da página para descobrir a última alteração. |
| Stack | Tela nova, fora do fluxo que o painel já usa para editar. |

**Comparação.** A abordagem A coloca o histórico onde a flag é editada. A B adia a tela. A C cria uma página global antes da aba da flag. A escolhida é A, em 2026-12-29, por IsaacDSC. O histórico de conteúdo no painel depende de a tela de Content Hub existir; a issue 19 segue fora.

## 5. Solução escolhida

Em 2026-12-29, IsaacDSC decidiu que esta entrega inclui a aba Histórico na página da flag, além da rota de consulta. A aba fica ao lado de Visão geral e Métricas e mostra quem, quando, a ação e o valor antes e depois. A issue 15 deixa de ser a primeira tela desse histórico e fica com o que esta aba não cobrir.

No mesmo dia, IsaacDSC decidiu que o histórico com antes e depois cobre flags e Content Hub. A trilha já registra os dois domínios, e cada alteração passa a guardar os dois valores. A consulta de conteúdo entra no backend. A tela de Content Hub continua na issue 19.

Também em 2026-12-29, IsaacDSC decidiu que o antes e o depois guardam o instantâneo da configuração gravada. Na flag entram identidade, project, nome, estratégia, estado, data de criação e version. No conteúdo entram identidade, chave, valor, descrição, estado, data de criação e as estratégias. A criação deixa o antes vazio. A remoção deixa o depois vazio.

No mesmo dia, IsaacDSC decidiu que a consulta do histórico da flag segue a mesma permissão de leitura da configuração da flag. Entram o token de serviço e o login, depois da troca de senha. O membro consulta só o project liberado. O token do SDK não consulta o histórico.

Também em 2026-12-29, IsaacDSC decidiu que a consulta da flag é por project e flag, da mais recente para a mais antiga, com limite padrão 50 e teto 200, e com paginação no endpoint.

Ainda em 2026-12-29, IsaacDSC decidiu que a gravação do histórico continua melhor-esforço. A alteração da flag ou do conteúdo vale mesmo quando o histórico não grava. A falha fica no log.

No mesmo dia, IsaacDSC decidiu que o histórico de conteúdo fica só na rota. O painel mostra a aba Histórico da flag. A tela de Content Hub continua na issue 19.

Também em 2026-12-29, IsaacDSC decidiu que a consulta do histórico do conteúdo segue a mesma permissão de leitura da chave. Entram o token de serviço e o login, depois da troca de senha. O token do SDK não consulta o histórico. A escrita de conteúdo continua só para administrador.

No mesmo dia, IsaacDSC decidiu as rotas `GET /featureflag/{project}/{key}/history` e `GET /contenthub/{key}/history`. Cada histórico fica junto da entidade que a página e a API já leem. Também em 2026-12-29, na implementação, IsaacDSC confirmou trocar essas rotas para `GET /featureflag/{project}/history/{key}` e `GET /contenthub/history/{key}`. O sufixo `/{key}/history` conflitava no `ServeMux` com `/sdk/{key}`, porque os dois padrões aceitam `/sdk/history`. O segmento fixo `history` antes da chave evita esse conflito.

Também em 2026-12-29, IsaacDSC decidiu que o antes e o depois entram no `audit_log` já existente, sempre em append. Cada alteração acrescenta um evento novo. Nenhum evento antigo é reescrito. A consulta lê só essa fonte. Entrada antiga continua com `before` e `after` nulos. Não nasce `history_log`.

Também em 2026-12-29, IsaacDSC pediu ajustar a regra do `audit_log` para o que o histórico precisa. A trilha continua sendo a única fonte, nos dois armazenamentos. Cada evento novo guarda os campos atuais e mais `before` e `after`. A consulta filtra domínio, project e chave, ordena do mais recente para o mais antigo e pagina. Entrada antiga permanece legível, com `before` e `after` nulos. Arquivo JSON e MongoDB gravam e respondem o histórico. Não há `history_disabled`.

Também em 2026-12-29, IsaacDSC decidiu que, depois de apagar a flag, `GET /featureflag/{project}/history/{key}` continua devolvendo o histórico desse nome, inclusive se a flag for recriada. A remoção entra na linha do tempo. O instantâneo guarda a identidade, então os ciclos aparecem separados.

No mesmo dia, IsaacDSC decidiu que um nome de flag que nunca teve alteração devolve lista vazia.

A decisão anterior de desligar o histórico no arquivo JSON ficou sem efeito. Com o `audit_log` como fonte única, o modo `jsonfile` também grava `before` e `after` e responde as rotas de histórico.

No mesmo dia, IsaacDSC decidiu que a consulta de conteúdo segue as mesmas regras da flag. Conteúdo apagado continua consultável, inclusive se a chave for recriada. Chave que nunca existiu devolve lista vazia.

Também em 2026-12-29, IsaacDSC decidiu que limite fora de 1 a 200 responde `400`. A consulta não corta o limite.

No mesmo dia, IsaacDSC substituiu o cursor por `page`, `limit` e `total_pages`. A página começa em 1. Sem `page`, a consulta devolve a página 1. Sem `limit`, usa 50. A resposta devolve `entries`, `page`, `limit` e `total_pages`. O risco aceito é um item repetido ou pulado quando entra alteração nova durante a navegação.

Também em 2026-12-29, IsaacDSC decidiu que `page` menor que 1 responde `400`, e `page` acima de `total_pages` devolve `entries` vazias, com o mesmo `page`, `limit` e `total_pages`.

Também em 2026-12-29, IsaacDSC decidiu que histórico sem entradas devolve `total_pages` igual a 0. A página 1 fica acima desse total e devolve `entries` vazias.

Também em 2026-12-29, IsaacDSC decidiu que cada entrada devolve `email`, `action`, `created_at`, `before` e `after`. Entrada antiga traz `before` e `after` vazios.

## 6. Como

O desenho abaixo segue as decisões já confirmadas e vale com arquivo JSON e com MongoDB.

```mermaid
sequenceDiagram
    participant P as Painel
    participant A as API
    participant S as Serviço da flag
    participant R as Registro da flag
    participant H as audit_log
    P->>A: altera a flag
    A->>S: grava a alteração
    S->>R: lê o registro atual
    S->>R: grava o registro novo
    S->>H: acrescenta o evento, com antes e depois
    P->>A: consulta o histórico da flag
    A->>H: lê as entradas da flag
    A-->>P: entradas da mais recente para a mais antiga
```

A escrita de negócio continua sendo a que vale. Depois da gravação bem-sucedida, o `audit_log` recebe um evento novo, em append, com antes e depois. Se essa gravação falhar, a alteração permanece gravada e o log da aplicação registra a falha. A consulta não altera a flag nem o conteúdo.

A página da flag ganha a aba Histórico, ao lado de Visão geral e Métricas. O painel consulta o histórico da flag aberta e lista cada entrada com quem, quando, a ação e o valor antes e depois.

O Content Hub também grava antes e depois e ganha consulta por chave. A escrita de conteúdo continua exigindo administrador. O painel não ganha tela de histórico de conteúdo nesta entrega. A consulta de conteúdo fica disponível na rota.

Cada entrada guarda o instantâneo da configuração gravada. Na flag, o antes e o depois levam identidade, project, nome, estratégia, estado, data de criação e version. No conteúdo, levam identidade, chave, valor, descrição, estado, data de criação e as estratégias de sessão e de balanceamento. Na criação, o antes vem vazio. Na remoção, o depois vem vazio. A consulta devolve esses instantâneos como estavam no momento da alteração, sem recalcular a estratégia.

A consulta do histórico da flag exige token de serviço ou login, com a senha já trocada. O membro só consulta flag de project liberado. O token do SDK recebe recusa, como na consulta de métricas da flag.

A consulta do histórico do conteúdo exige token de serviço ou login, com a senha já trocada, como a leitura da chave. Qualquer login válido consulta, inclusive membro. O token do SDK recebe recusa. A escrita de conteúdo continua só para administrador.

A consulta da flag é `GET /featureflag/{project}/history/{key}`, por project e nome, da entrada mais recente para a mais antiga. A consulta do conteúdo é `GET /contenthub/history/{key}`, por chave, com a mesma ordem, o mesmo limite e a mesma paginação. A consulta aceita `page` e `limit`. Sem `page`, usa 1. Sem `limit`, usa 50. O teto de `limit` é 200. A resposta devolve `entries`, `page`, `limit` e `total_pages`. Cada entrada devolve `email`, `action`, `created_at`, `before` e `after`. Entrada antiga traz `before` e `after` vazios. Entradas empatadas no horário desempatam pela identidade da entrada. Limite fora de 1 a 200 responde `400`. `page` menor que 1 responde `400`. `page` acima de `total_pages` devolve `entries` vazias. Uma alteração nova no topo pode repetir ou pular item entre páginas.

O `audit_log` continua sendo a única fonte do histórico, no arquivo `audit_log` e na collection `audit_log`.

Cada evento novo guarda:
- identidade do evento
- `email`, `action`, `domain`, `project`, `entity_key` e `created_at`, como hoje
- `before` e `after`, com o instantâneo da configuração

A criação grava `before` nulo. A remoção grava `after` nulo. O evento é append: depois de gravado, não é reescrito. Leitura de SDK que só incrementa contador não gera evento. Falha ao gravar o evento não desfaz a alteração de negócio.

A consulta de flag filtra `domain` de flag, `project` e `entity_key`. A consulta de conteúdo filtra `domain` de conteúdo e `entity_key`, com `project` vazio. As duas ordenam por `created_at` decrescente e desempatam pela identidade do evento. A paginação usa `page` e `limit` sobre essa lista.

Entrada gravada antes desta entrega não tem `before` nem `after`. A consulta devolve esses campos nulos e mantém `email`, `action` e `created_at`.

No MongoDB, a collection ganha índice para domínio, project, chave e horário. No arquivo JSON, a consulta lê a lista e aplica o mesmo filtro, a mesma ordem e a mesma página.

Com `REPOSITORY_TYPE=jsonfile` e com `REPOSITORY_TYPE=mongodb`, as rotas de histórico respondem. A aba Histórico consulta a rota da flag.

Depois de apagar a flag, a consulta desse project e nome continua devolvendo o histórico, inclusive a remoção e uma recriação posterior. A página da flag some quando a flag é apagada; a rota continua consultável. Um nome que nunca teve alteração devolve lista vazia.

Com `REPOSITORY_TYPE=jsonfile`, `GET /featureflag/{project}/history/{key}` e `GET /contenthub/history/{key}` respondem o histórico gravado no arquivo `audit_log`.

A consulta de conteúdo segue as mesmas regras da flag. Conteúdo apagado continua consultável, inclusive depois de recriar a chave. Chave que nunca existiu devolve lista vazia.

Histórico sem entradas devolve `total_pages` igual a 0.

```json
{
  "entries": [
    {
      "email": "ana@example.com",
      "action": "created",
      "created_at": "2026-12-29T19:00:00Z",
      "before": null,
      "after": { "active": true, "version": 1 }
    }
  ],
  "page": 1,
  "limit": 50,
  "total_pages": 1
}
```

O exemplo mostra uma criação: `before` vem `null` e `after` leva o instantâneo. Na atualização, os dois vêm preenchidos. Na remoção, `after` vem `null`. Entrada antiga traz os dois nulos. O instantâneo completo inclui estratégia e, na flag, a version.

## 7. Débitos aceitos

- Entradas gravadas antes desta entrega continuam sem valor antes e depois. A consulta as devolve com esses campos vazios.
- A gravação do histórico permanece melhor-esforço. Uma falha deixa a alteração sem evento, e o log da aplicação registra a falha. O risco aceito é uma alteração válida sem histórico correspondente.
- Não há retenção automática. O histórico cresce com cada alteração.
- A paginação por página pode repetir ou pular item se entrar alteração nova enquanto a pessoa navega.
- O arquivo JSON relê a lista inteira do `audit_log` para filtrar e paginar. O risco aceito é a consulta ficar mais lenta quando a trilha crescer nesse modo.
