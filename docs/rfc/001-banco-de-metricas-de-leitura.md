# RFC 001 — Banco de métricas de leitura de flags

- **Status:** Decidida
- **Autor:** IsaacDSC
- **Data:** 2026-12-23
- **Specs relacionadas:** [004](../specs/004-persistencia-e-boot-das-metricas-de-leitura.md), [005](../specs/005-status-e-ingestao-de-metricas-de-leitura.md), [006](../specs/006-histograma-de-uso-de-flags.md), [007](../specs/007-coleta-e-envio-de-metricas-no-sdk.md)

## 1. Contexto

O SDK avalia a flag em memória (`GetFeatureFlag`). O servidor não vê essas leituras. O `GET /metrics` atual expõe só contadores HTTP via `expvar`.

A proposta é o SDK acumular leituras e enviar lotes ao backend, que grava no banco de métricas:

```json
{
  "flagName": "FlagX",
  "type": "session",
  "dataset": [{ "sessionId": "...", "eventAt": "...", "value": true }]
}
```

Cada item é um evento: horário, flag e resultado booleano. Nesta versão o `sessionId` não é necessário e não entra no registro, no log nem na collection. O JSON acima, com `flagName` no topo e `type: session`, é o formato de partida. O contrato desta versão está na seção 6.4. O campo de sessão fica para um momento seguinte.

A persistência atual do serviço é MongoDB ou arquivo JSON. A infra local sobe MongoDB, a aplicação e o mongo-express. Não há PostgreSQL nem banco de série temporal.

Esta RFC compara três bancos para guardar esses eventos: **QuestDB**, **MongoDB** e **PostgreSQL**. A seção 5 registra a escolha. A seção 6 descreve o como da implementação.

## 2. Objetivo

- Escolher um banco para persistir as métricas de leitura de flag.
- Guardar o evento com `flagName`, `type`, `eventAt` e `value`. `sessionId` fica fora desta versão.
- Permitir consulta por intervalo de tempo, flag e resultado (`true` / `false`), em formato de histograma. O histograma conta cada leitura bem-sucedida, como volume de uso.
- Definir retenção: métrica antiga sai sozinha ou por rotina explícita.
- Isolar a escrita de métricas da leitura de flags. Falha no banco de métricas não pode impedir a avaliação da flag no SDK.
- Ligar o armazenamento de métricas por variável de ambiente, independente do `REPOSITORY_TYPE` das flags, para trocar o banco de métricas depois sem mudar o contrato do SDK.

## 3. Não-objetivo

- Trocar o MongoDB (ou o arquivo JSON) como armazenamento das flags, usuários e auditoria.
- Métricas de Content Hub.
- Substituir o `GET /metrics` operacional do servidor.
- Dashboard ou Grafana nesta versão. A consulta sai por endpoint HTTP em formato de histograma.
- Alta disponibilidade, cluster ou réplica.
- Guardar `sessionId` nesta versão. O histograma conta volume de leitura, sem identificar a sessão.
- Implementar QuestDB ou PostgreSQL agora. O contrato de ambiente e de repositório deixa a troca possível.

## 4. Tradeoffs

O dado é append-only, filtrado por tempo e agregado por flag. `sessionId` é coluna de alta cardinalidade, não label de série.

### 4.1 QuestDB

Banco de série temporal, Apache 2.0, um container, SQL e console web.

| | |
| --- | --- |
| Encaixe no evento | Tabela com timestamp designado, partição por dia e `TTL`. `flagName` e `type` cabem em `SYMBOL`. `sessionId` fica em `VARCHAR`. |
| Consulta | SQL com `SAMPLE BY` e `LATEST ON`. Agregar leituras por minuto ou hora é direto. |
| Retenção | `TTL` na criação da tabela. O banco remove partições vencidas. |
| Operação | Serviço novo. A equipe passa a operar mais um banco, com backup e versão próprios. |
| Limite | Edição open source é nó único. Réplica e HA são Enterprise. Serve para métrica; flags, usuários e auditoria continuam no armazenamento atual. |
| Adoção | Cliente novo no backend (protocolo Postgres na porta 8812, ou Influx line protocol). |

QuestDB é o que menos trabalho exige para ingerir, consultar por tempo e expirar o evento. O custo é um componente a mais na infra.

### 4.2 MongoDB

Já está na stack quando `REPOSITORY_TYPE=mongodb`. O driver e o padrão de repositório já existem.

| | |
| --- | --- |
| Encaixe no evento | O lote vira documento com facilidade. Uma collection comum, com índice único da chave do evento, permite o merge idempotente. Time series collection agrupa por tempo e aceita `expireAfterSeconds`, e restringe update e índice único — por isso fica de fora do desenho com merge. |
| Consulta | Aggregation com `$dateTrunc` resolve o histograma por intervalo. |
| Retenção | Índice TTL em `eventAt`. A remoção é eventual: o monitor de TTL roda em intervalo, então o documento pode permanecer um pouco além do prazo. |
| Operação | Nenhum banco novo se as métricas ficarem no mesmo `mongod`. Escrita alta de métrica compete com leitura de flag, usuário e auditoria. Banco separado no mesmo processo reduz o acoplamento de dados e mantém a disputa de CPU, disco e memória. |
| Limite | Armazenamento orientado a documento. Compressão e varredura de muitos eventos ficam atrás de um banco colunar quando o volume cresce. Índice em `sessionId` cresce com o número de sessões. |
| Adoção | Menor mudança de infra e de código de persistência. |

MongoDB ganha em simplicidade operacional e em barreira de adoção. Perde quando o volume de leitura de flag passa a pesar no mesmo processo que serve a configuração das flags.

### 4.3 PostgreSQL

Banco relacional, licença PostgreSQL, SQL completo. Não está na infra atual.

| | |
| --- | --- |
| Encaixe no evento | Tabela particionada por intervalo de `eventAt`. `sessionId` é coluna comum. Índice BRIN em `eventAt` ajuda varredura temporal se as linhas entram em ordem de tempo. |
| Consulta | SQL padrão: `WHERE event_at`, `GROUP BY`, `date_trunc`. Qualquer ferramenta SQL lê o dado. |
| Retenção | Partição vencida é removida com `DROP TABLE` da partição. PostgreSQL não cria nem apaga partição sozinho: precisa de rotina (`pg_partman`, cron ou job da aplicação). |
| Operação | Serviço novo, conhecido e fácil de hospedar. Vacuum, partição futura e retenção entram na operação. |
| Limite | PostgreSQL puro guarda linha a linha. Em volume alto de append, disco e índice B-tree em `sessionId` crescem mais que num armazenamento colunar. TimescaleDB resolveria parte disso e fica fora desta comparação. |
| Adoção | Driver SQL no backend e um container novo. O modelo relacional facilita cruzar métrica com project e flag depois. |

PostgreSQL ganha em consulta, ecossistema e familiaridade. O trabalho extra está em particionar, manter partições e expirar dado antigo.

### 4.4 Comparação direta

| Critério | QuestDB | MongoDB | PostgreSQL |
| --- | --- | --- | --- |
| Já existe na infra | Não | Sim | Não |
| Modelo do evento com `sessionId` | Coluna | Campo do documento | Coluna |
| Consulta temporal agregada | SQL de série temporal | Aggregation pipeline | SQL |
| Retenção automática | `TTL` por partição | Índice TTL | Rotina de drop de partição |
| Isolamento da carga das flags | Processo separado | Mesmo processo, salvo instância nova | Processo separado |
| Custo de adoção | Banco e cliente novos | Baixo | Banco e cliente novos |
| Operação no dia a dia | Baixa para métrica | Baixa se o volume for pequeno | Média: partição e vacuum |
| Teto quando o volume cresce | Alto para este evento | Médio | Médio no PostgreSQL puro |
| Uso além de métrica | Não | Sim, já é o banco do serviço | Sim |

Leitura prática:

- **QuestDB** se a prioridade for guardar o evento, consultar por tempo e expirar sem rotina própria.
- **MongoDB** se a prioridade for não subir banco novo e o volume de leitura ainda for pequeno.
- **PostgreSQL** se a prioridade for SQL conhecido, retenção operada pelo time e possibilidade de cruzar métrica com outros dados relacionais.

## 5. Solução escolhida

- **Decisão:** MongoDB
- **Data:** 2026-12-23
- **Quem decidiu:** IsaacDSC
- **Motivo:** facilidade de adoção. MongoDB já faz parte da ferramenta quando `REPOSITORY_TYPE=mongodb`. Quem sobe o Flaguinho não precisa de um segundo banco só para métricas. Tecnicamente, MongoDB não é a melhor escolha para alta escala de eventos; atende muitos casos de uso com operação simples e menor barreira para quem adota a ferramenta.
- **Retenção escolhida:** 30 dias, por índice TTL em `eventAt`. Prazo configurável depois; o valor inicial fica fixo na criação do índice.
- **Volume esperado (leituras/s e sessões distintas/dia):** ainda não medido. A escolha assume volume compatível com o mesmo `mongod` das flags. Se a escrita de métrica degradar a leitura de flag, o próximo passo é banco de métricas separado, atrás da mesma interface.

As métricas ficam numa collection própria, `flag_read_metrics`, no mesmo MongoDB das flags, pela `MONGODB_URI` que já existe. Flags, usuários e auditoria permanecem nas collections atuais.

## 6. Como

### 6.1 Visão

```mermaid
flowchart LR
    App[App] -->|GetFeatureFlag| SDK[SDK]
    SDK -->|lê memória| Cache[(cache de flags)]
    SDK -->|registra métrica| Mem[(métricas em memória)]
    Env[FLAGUINHO_METRICS_INTERVAL] --> Task[Task]
    Mem --> Task
    Task -->|envia lotes de até 2000 eventos| API[Backend]
    API -->|merge| DB[(MongoDB flag_read_metrics)]
    Painel[Painel ou serviço] -->|GET histograma| API
    API -->|agrega| DB
```

`GetFeatureFlag` responde da memória. Só a leitura bem-sucedida vira métrica. A Task começa em `Listen`, depois de `WithToken`, e, no intervalo da env da aplicação, envia o buffer em lotes de até 2.000 eventos, cada um abaixo de 1 MiB. No encerramento, a aplicação chama `Close(ctx)`, que envia o que restou, no mesmo corte. Sem `Close`, o buffer ainda não enviado se perde.

**`eventAt` vem do SDK.** A API confia no horário enviado pelo SDK. O servidor não substitui esse valor por `receivedAt`. O histograma e o TTL usam esse `eventAt`. A aceitação máxima é uma janela de 24 horas em relação ao horário do servidor: fora dela, o evento é rejeitado.

### 6.2 Ambiente

`REPOSITORY_TYPE` escolhe só o banco das flags. Métricas usam chave própria.

```mermaid
flowchart TD
    Boot[Boot] --> Store{METRICS_STORE}
    Store -->|off ou vazio| Off[Métricas desligadas, boot segue]
    Store -->|outro valor| FatalStore[Encerra o boot]
    Store -->|mongodb| URI{MONGODB_URI preenchida?}
    URI -->|não| FatalURI[Encerra o boot e diz que falta MONGODB_URI]
    URI -->|sim| Name{nome efetivo preenchido?}
    Name -->|não| FatalName[Encerra o boot e diz que falta o nome]
    Name -->|sim| Mongo[Grava em flag_read_metrics]
```

No servidor:

| Variável | Padrão | Papel |
| --- | --- | --- |
| `METRICS_STORE` | `off` | `off` ou `mongodb`. Valor futuro (`questdb`, `postgres`) entra aqui. |
| `METRICS_MONGODB_NAME` | vazio | Se vazia, usa `MONGODB_NAME`. A conexão usa a `MONGODB_URI` já existente. |
| `MONGODB_URI` | vazio | Com `METRICS_STORE=mongodb`, precisa estar preenchida. |
| `MONGODB_NAME` | vazio | Nome de fallback quando `METRICS_MONGODB_NAME` está vazia. |

Na aplicação que usa o SDK:

| Variável | Padrão | Papel |
| --- | --- | --- |
| `FLAGUINHO_METRICS_INTERVAL` | `60s` | Intervalo da Task que envia as métricas em memória para a API. |
| `FLAGUINHO_METRICS_BUFFER_LIMIT` | `10000` | Máximo de métricas em memória. No limite, a métrica nova é perdida. |

`METRICS_STORE=off` ou vazio desliga as métricas, o boot segue, e as rotas respondem `metrics_disabled`.

Com `METRICS_STORE=mongodb`, a URI efetiva é `MONGODB_URI`. O nome efetivo é `METRICS_MONGODB_NAME` ou, se vazio, `MONGODB_NAME`. Se a URI efetiva ou o nome efetivo estiver vazio, o boot encerra com mensagem dizendo qual valor faltou. `mongodb.Connect` com URI vazia falha porque o scheme precisa ser `mongodb` ou `mongodb+srv`.

Com `REPOSITORY_TYPE=jsonfile`, as métricas só sobem se a URI e o nome efetivos estiverem preenchidos. Sem isso, `METRICS_STORE=mongodb` falha o boot. Métrica não vai para arquivo JSON.

### 6.3 Leitura e Task de envio

```mermaid
sequenceDiagram
    participant App
    participant SDK
    participant Mem as Memória
    participant Task
    participant API as Backend

    App->>SDK: cria a instância e chama WithToken
    App->>SDK: Listen
    loop até confirmação, metrics_disabled, 401 ou 403
        SDK->>API: GET /featureflag/{project}/metrics/status
        alt falha temporária
            API-->>SDK: rede, 408, 429 ou 5xx
        else metrics_disabled
            API-->>SDK: metrics_disabled
            Note over SDK: não coleta métrica em memória
        else 401 ou 403
            API-->>SDK: não autorizado
            Note over SDK: não coleta e registra log
        else métricas ativas
            API-->>SDK: ativas
            SDK->>Task: inicia a Task
        end
    end

    App->>SDK: GetFeatureFlag(flag, sessionId)
    SDK->>SDK: avalia na memória
    alt métricas inativas, ainda sem confirmação, leitura com erro, flag ausente ou default
        SDK-->>App: valor da flag, sem métrica
    else leitura bem-sucedida e memória abaixo do limite
        SDK->>Mem: registra eventId, flagName, type, eventAt, value
        SDK-->>App: true ou false
    else leitura bem-sucedida e limite atingido
        SDK->>SDK: conta a perda, sem log
        SDK-->>App: true ou false
    end

    loop FLAGUINHO_METRICS_INTERVAL
        loop enquanto houver métrica no buffer e a coleta seguir ativa
            Task->>Mem: retira até 2000 eventos, JSON abaixo de 1 MiB
            Task->>API: POST /featureflag/{project}/metrics
            alt 202
                API-->>Task: aceitos e duplicatas
            else 413
                API-->>Task: lote grande demais
                Task->>Task: conta o lote descartado
                Note over Mem: o lote 413 não volta
            else falha temporária
                API-->>Task: rede, 408, 429 ou 5xx
                Task->>Mem: devolve o lote ou conta a métrica que falhou e mantém a nova
            else metrics_disabled
                API-->>Task: metrics_disabled
                Task->>Mem: esvazia o buffer
                Note over SDK: para a coleta e registra log
            else 401 ou 403
                API-->>Task: não autorizado
                Task->>Mem: esvazia o buffer
                Note over SDK: para a coleta e registra log
            end
        end
        alt houve perda desde o envio anterior
            Task->>Task: ERROR agregado com quantidade e até 5 amostras
        end
    end

    App->>SDK: Close(ctx)
    SDK->>Task: para a Task
    Task->>Mem: retira o que restou
    Task->>API: POST com o contexto de Close, lotes de até 2000 eventos
    alt envio termina dentro do prazo
        API-->>Task: 202
        SDK-->>App: Close retorna
    else ctx expira antes do envio
        Task->>Task: ERROR agregado das métricas sem envio
        SDK-->>App: erro de prazo
    end
```

No início de `Listen`, depois de `WithToken`, o SDK consulta se as métricas estão ativas em `GET /featureflag/{project}/metrics/status`. A Task só inicia se estiverem.

Essa rota aceita `SDK_CLIENT_AT`, `SERVICE_CLIENT_AT` ou login. Com métricas ativas, responde `200` e `{ "enabled": true }`. Com `METRICS_STORE=off` ou vazio, responde `404` com o erro explícito `metrics_disabled`. A rota é registrada de forma mais específica que `GET /featureflag/{project}/{key}`, para `metrics` não ser tratado como nome de flag. O token do SDK continua sem acesso ao histograma `GET /featureflag/{project}/metrics/{flag}`. A consulta repete em falha de rede, 408, 429 e 5xx, no mesmo critério de `poll.Retry`. Só `metrics_disabled` explícito desliga a coleta. 401 e 403 encerram a coleta daquela execução e geram log. Consulta sem confirmação não vale como métrica inativa. Leituras feitas antes da confirmação não entram no buffer. Depois da confirmação, as leituras seguintes passam a ser coletadas. A aplicação não sobe a Task à parte. O intervalo vem de `FLAGUINHO_METRICS_INTERVAL`. Sem a variável, a Task usa `60s`. O teto da memória vem de `FLAGUINHO_METRICS_BUFFER_LIMIT`. Sem a variável, o teto é `10000`.

A cada intervalo, e também em `Close(ctx)`, a Task esvazia o buffer em vários POSTs. Cada POST leva no máximo 2.000 eventos, e o JSON fica abaixo de 1 MiB. Se 2.000 eventos ainda passarem de 1 MiB, o SDK reduz o lote até o JSON caber. O teto de 10.000 continua valendo para a memória. O corte vale só para o tamanho de cada envio.

`Close(ctx)` para a Task, retira o buffer e faz o POST com o contexto de `Close`, independente do contexto de `Listen`. Cancelar o contexto de `Listen` não envia o buffer: o POST seria cancelado junto, e `Listen` costuma rodar numa goroutine. `Close` espera o envio terminar ou o prazo de `ctx` acabar. Se `ctx` expirar antes do envio, `Close` devolve erro e registra o log agregado das métricas que ficaram sem envio. A aplicação que não chamar `Close` perde o buffer ainda não enviado. O exemplo chama `Close` com prazo no desligamento:

```go
ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
defer cancel()
if err := flags.Close(ctx); err != nil {
    log.Printf("métricas sem envio no encerramento: %v", err)
}
```

O lote segue o contrato da seção 6.4. Um POST pode misturar flags. `sessionId` não entra no item. `type` desta versão é `read`.

**O SDK gera `eventAt` na leitura e reenvia o mesmo valor no retry. A API confia nesse horário, dentro da janela de 24 horas.**

No limite, a métrica que não cabe é perdida. `GetFeatureFlag` não escreve log e segue respondendo o valor da flag. O SDK só incrementa o contador de perdas e guarda até 5 registros de amostra, com `eventId`, `flagName`, `type`, `eventAt` e `value`.

O lote volta para a memória só em falha temporária: erro de rede, 408, 429 ou 5xx, no mesmo critério de `mayRecoverByWaiting` em `sdk/internal/poll`. Se esse lote voltar com a memória já ocupada por leituras novas, o SDK descarta a métrica que falhou e mantém a métrica nova. Esse descarte entra no mesmo contador e nas mesmas amostras. O lote que recebe `413` também entra nesse contador.

Resposta permanente não devolve o lote. Com `metrics_disabled` no POST, inclusive depois que a instância já estava coletando, o SDK para a coleta, esvazia o buffer e registra um log. Leituras seguintes não entram na memória. Com 401 ou 403, o SDK para a coleta daquela execução, esvazia o buffer e registra um log. Outra resposta permanente descarta o lote recusado e não o reenvia. A Task segue com o que restou. As métricas esvaziadas entram no contador de perdas e no `ERROR` agregado.

A cada intervalo, e também em `Close`, a Task escreve no máximo um log `ERROR` se houve perda desde o envio anterior. O log traz a quantidade perdida e até 5 registros de amostra.

### 6.4 Ingestão e merge

Chave do evento: `project + eventId`. O SDK gera o `eventId` UUID na leitura e reenvia o mesmo valor no retry. `eventAt` segue no evento para o histograma, o TTL e a janela de 24 horas. Duas leituras no mesmo milissegundo não se juntam.

O POST leva este JSON. `eventId` e `flagName` ficam em cada item, e um mesmo lote pode misturar flags. A API grava cada item com o `flagName` do próprio evento. `sessionId` não entra no item, no log nem na collection.

```json
{
  "events": [
    {
      "eventId": "550e8400-e29b-41d4-a716-446655440000",
      "flagName": "checkout_v2",
      "type": "read",
      "eventAt": "2026-12-22T00:00:00.000Z",
      "value": true
    }
  ]
}
```

```mermaid
sequenceDiagram
    participant SDK
    participant API as Backend
    participant DB as MongoDB

    SDK->>API: POST lote
    API->>API: grava evento válido e descarta inválido com WARN
    API->>API: junta chave repetida no lote
    API->>DB: upsert só se a chave ainda não existe
    alt chave nova
        DB-->>API: inserido
    else chave já gravada
        DB-->>API: duplicata, value antigo permanece
    end
    API-->>SDK: 202 aceitos e duplicatas
```

```mermaid
flowchart TD
    Ev[Evento recebido] --> Key{Chave já existe?}
    Key -->|não| Ins[Insere]
    Key -->|sim, mesmo eventId| Dup[Ignora]
    Key -->|eventId novo| Ins
```

Retry, timeout depois da gravação e dois flushes sobrepostos não aumentam o histograma. Leitura nova, com outro `eventId`, conta de novo. O histograma conta cada leitura, não sessão única.

A escrita confia no SDK e evita validação pesada. Evento grotesco é rejeitado: `eventId`, `flagName`, `type` ou `eventAt` vazio, ou `eventAt` fora da janela de 24 horas. O restante do lote segue, e o descarte gera log `WARN`.

Auth da ingestão: `SDK_CLIENT_AT`, `SERVICE_CLIENT_AT` ou login. O `project` vem da URL.

Índices desta versão: consulta por `(project, flag_name, event_at)`, TTL em `eventAt` para a retenção de 30 dias, e índice único em `(project, event_id)`.

### 6.5 Histograma

```mermaid
sequenceDiagram
    participant Client as Serviço ou login
    participant API as Backend
    participant DB as MongoDB

    Client->>API: GET /featureflag/{project}/metrics/{flag}?from&to&step
    API->>API: confere acesso ao project
    alt flag apagada
        API-->>Client: métrica não retornada
    else flag existe
        API->>DB: filtra pelo índice project, flag_name, event_at e agrupa por passo
        DB-->>API: true, false e total por bucket
        API-->>Client: histograma com buckets vazios em zero
    end
```

| Parâmetro | Padrão | Limite |
| --- | --- | --- |
| `from` / `to` | últimas 24 horas, RFC 3339 | intervalo máximo de 48 horas |
| `step` | `1h` | `5m` ou `1h` |

Com `5m` e 48 horas, a resposta tem no máximo 576 buckets. A retenção continua em 30 dias; a consulta cobre no máximo 48 horas. A leitura do histograma usa o índice `(project, flag_name, event_at)` para filtrar a janela antes de agrupar.

```json
{
  "flagName": "FlagX",
  "project": "checkout",
  "from": "2026-12-22T00:00:00Z",
  "to": "2026-12-23T00:00:00Z",
  "step": "1h",
  "buckets": [
    { "at": "2026-12-22T00:00:00Z", "true": 10, "false": 3, "total": 13 }
  ]
}
```

O token do SDK não lê histograma. A consulta de ativação usa `GET /featureflag/{project}/metrics/status`. Flag apagada permanece na collection até o TTL, e o endpoint de leitura não devolve essa métrica.

### 6.6 Falha

```mermaid
sequenceDiagram
    participant App
    participant SDK
    participant Mem as Memória
    participant Task
    participant API as Backend
    participant DB as MongoDB

    App->>SDK: GetFeatureFlag
    SDK->>Mem: registra só leitura bem-sucedida, se houver espaço
    SDK-->>App: resposta da memória
    Task->>API: POST lote de até 2000 eventos
    API->>DB: merge
    DB-->>API: indisponível
    API-->>Task: 503
    Task->>Mem: devolve o lote, falha temporária
    alt memória com espaço
        Mem-->>Task: lote devolvido
    else memória ocupada por métrica nova
        Task->>Task: conta a métrica descartada
        Note over Mem: a métrica nova permanece
    end
    Note over App: a flag já foi respondida
```

```mermaid
sequenceDiagram
    participant Task
    participant Mem as Memória
    participant API as Backend

    Task->>Mem: retira até 2000 eventos, JSON abaixo de 1 MiB
    Task->>API: POST lote
    API-->>Task: 413
    Task->>Task: conta o lote descartado
    Note over Mem: o lote 413 não volta
    Task->>Mem: retira o próximo lote
    Task->>API: POST lote menor
```

```mermaid
sequenceDiagram
    participant SDK
    participant Mem as Memória
    participant Task
    participant API as Backend

    Task->>API: POST lote
    API-->>Task: metrics_disabled
    Task->>Mem: esvazia o buffer
    Note over SDK: para a coleta, leituras novas não entram
    SDK->>SDK: registra log
```

Lote acima do limite de corpo responde `413`. O SDK corta cada POST em até 2.000 eventos e abaixo de 1 MiB, então o `413` deixa de ser o caminho normal de um buffer cheio. Se mesmo assim um lote receber `413`, ele não volta para a memória. O descarte entra no contador de perdas, e a Task registra no `ERROR` agregado do intervalo a quantidade, o tamanho do lote e as amostras. O SDK segue enviando o que restou em lotes menores. A API também registra o `413`, o tamanho do lote e a quantidade de eventos. A implementação cobre o buffer cheio, o corte em vários POSTs e o `413` sem reenvio do mesmo lote.

Só falha temporária devolve o lote: rede, 408, 429 e 5xx. `metrics_disabled`, 401, 403 e 413 não voltam para a memória. Outra resposta permanente também descarta o lote recusado, sem reenvio.

Com `METRICS_STORE=off`, `GET /featureflag/{project}/metrics/status` e `POST /featureflag/{project}/metrics` respondem `404` com o erro explícito `metrics_disabled`. O SDK não acumula métrica nesse caso. Se o POST receber `metrics_disabled` depois que a instância já estava coletando, o SDK para a coleta, esvazia o buffer e registra um log. 401 e 403 param a coleta daquela execução, esvaziam o buffer e registram log. A implementação cobre o reenvio só de falha temporária, o `metrics_disabled` com a coleta já em andamento e o 401 ou 403 sem devolver o lote.

Com `METRICS_STORE=mongodb`, as métricas usam a `MONGODB_URI` já existente. `/ready` faz ping nesse MongoDB. Se o MongoDB não responder, `/ready` devolve 503 e a instância sai de rotação. Nesta versão flags e métricas compartilham o mesmo MongoDB. Um MongoDB separado só para métricas fica como opção futura.

### 6.7 Débitos técnicos desta versão

- O token do SDK segue global. Quem tiver `SDK_CLIENT_AT` consegue gravar métrica em qualquer project. A separação dos tokens por project fica para um segundo momento.
- No `POST` de ingestão, a configuração correta e os testes garantem que um login não grave métrica em project alheio. A separação por project acompanha o item anterior.
- A API não limita a taxa de ingestão. O teto atual é 1 MiB por request. O limite de taxa fica para depois, no gateway ou proxy reverso.
- As métricas ficam no mesmo `mongod` das flags e usam a `MONGODB_URI` já existente. `/ready` faz ping nesse MongoDB. Se ele cair, `/ready` devolve 503 e a instância sai de rotação. MongoDB dedicado só para métricas fica como escolha futura para aplicações grandes.

### 6.8 Depois

QuestDB, PostgreSQL, tela no dashboard e métrica de Content Hub ficam para outra entrega. A troca de banco passa por `METRICS_STORE` e pelo repositório de métricas: merge do lote e leitura do histograma.

## 7. Custo estimado

Conta de planejamento com o registro desta RFC. Não é benchmark de produção. A medição usou o driver MongoDB do projeto e um processo Go `arm64`.

Premissas do registro:

| Campo | Valor usado na conta |
| --- | --- |
| `project` | `checkout` |
| `flagName` | `checkout_v2` |
| `type` | `read` |
| `eventAt` | data com milissegundo |
| `value` | booleano |

Esta versão não grava `sessionId`. A medição de 168 B inclui um UUID de sessão e `type: session`, e permanece como teto. Sem esse campo, e com `type: read`, o documento fica menor que 168 B.

### 7.1 Memória do SDK

Cada métrica ocupa 80 B de struct. No heap, com a fatia do buffer e as strings, a medição ficou em **128 B por métrica**.

| Métricas em memória | Custo |
| --- | --- |
| 1 | 128 B |
| 1.000 | 125 KiB |
| 10.000 (`FLAGUINHO_METRICS_BUFFER_LIMIT`) | 1,2 MiB |
| 100.000 | 12,2 MiB |

O teto de 10.000 segura o SDK perto de 1,2 MiB por processo, mesmo com a API fora do ar. Cada réplica da aplicação paga esse teto por conta própria.

### 7.2 MongoDB

| Parte | Tamanho medido |
| --- | --- |
| Documento BSON | 168 B |
| Chave do índice único medida antes (`project`, `flag_name`, `session_id`, `event_at`) | 125 B |

A chave desta versão é `(project, event_id)`. A medição acima usa a chave anterior e permanece como teto de planejamento.
| Chave do índice TTL (`event_at`) | 23 B |
| Soma do documento e das duas chaves | 316 B |

No disco, o WiredTiger soma metadado de índice e pode comprimir. Para planejar capacidade, a conta abaixo usa **400 B por evento**, acima dos 316 B medidos.

Retenção de 30 dias = 2.592.000 segundos.

| Leituras por segundo | Eventos em 30 dias | Documentos (168 B) | Planejamento (400 B) |
| --- | --- | --- | --- |
| 1 | 2,6 milhões | 0,4 GB | 1,0 GB |
| 10 | 25,9 milhões | 4,4 GB | 10,4 GB |
| 100 | 259 milhões | 43,5 GB | 103,7 GB |
| 1.000 | 2,59 bilhões | 435 GB | 1,0 TB |

Um flush com o buffer cheio (10.000 eventos) grava cerca de 1,7 MB de documentos, antes dos índices. O SDK envia esse buffer em POSTs de até 2.000 eventos, cada JSON abaixo de 1 MiB.

Esse volume divide CPU, disco e memória com flags, usuários e auditoria no mesmo `mongod`. O ritmo real ainda não foi medido. Acima de dezenas de GB, ou se a leitura de flag degradar, o caminho previsto na seção 5 é separar o database de métricas.
