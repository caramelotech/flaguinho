# 007 — Coleta e envio de métricas no SDK

- **Status:** Pronta para implementar
- **Autor:** IsaacDSC
- **Data:** 2026-12-27
- **RFC relacionada:** [RFC 001](../rfc/001-banco-de-metricas-de-leitura.md)
- **Specs relacionadas:** [005](005-status-e-ingestao-de-metricas-de-leitura.md), [004](004-persistencia-e-boot-das-metricas-de-leitura.md), [006](006-histograma-de-uso-de-flags.md)
- **BDD:** [007-coleta-e-envio-de-metricas-no-sdk.feature](007-coleta-e-envio-de-metricas-no-sdk.feature)

## 1. Contexto e problema

`GetFeatureFlag` em `sdk/featureflag/sdk.go` avalia a flag na memória e não registra leitura. `Listen` carrega as flags e faz poll. Não existe `Close`. O exemplo `examples/featureflag/main.go` chama `Listen` com `context.Background()`. O retry de falha temporária está em `sdk/internal/poll`: rede, 408, 429 e 5xx.

A spec 005 define `GET /featureflag/{project}/metrics/status` e `POST /featureflag/{project}/metrics`. Esta spec faz o SDK coletar e enviar. Ela pode andar em paralelo com o servidor, contra um HTTP de teste que cumpra o contrato da spec 005.

## 2. Objetivos e não-objetivos

**Objetivos**
- Leitura bem-sucedida gera métrica em memória, depois da confirmação de que as métricas estão ativas.
- `Listen` consulta o status depois de `WithToken` e inicia a Task.
- A Task envia lotes de até 2000 eventos e abaixo de 1 MiB, no intervalo `FLAGUINHO_METRICS_INTERVAL`.
- `Close(ctx)` envia o que restou.
- Falha de métrica não muda o valor devolvido por `GetFeatureFlag`.
- Perda gera no máximo um `ERROR` agregado por intervalo e no `Close`.

**Não-objetivos**
- Histograma no SDK.
- `sessionId` na métrica.
- Métrica de Content Hub.
- A aplicação iniciar a Task à parte.

## 3. Solução

O SDK lê `FLAGUINHO_METRICS_INTERVAL` (padrão `60s`) e `FLAGUINHO_METRICS_BUFFER_LIMIT` (padrão `10000`) na criação. `Listen` confirma o status. `GetFeatureFlag` só grava leitura bem-sucedida com coleta ativa e buffer abaixo do limite. A Task e o `Close` enviam o contrato da spec 005.

## 4. Fluxo

```mermaid
sequenceDiagram
    participant App
    participant SDK
    participant Mem as Memória
    participant Task
    participant API as Backend

    App->>SDK: cria a instância e chama WithToken
    App->>SDK: Listen
    SDK->>API: GET /featureflag/checkout/metrics/status
    API-->>SDK: 200 enabled true
    SDK->>Task: inicia a Task
    App->>SDK: GetFeatureFlag checkout_v2
    SDK->>Mem: registra eventId, flagName, type, eventAt, value
    SDK-->>App: true ou false
    Task->>API: POST /featureflag/checkout/metrics
    API-->>Task: 202
    App->>SDK: Close(ctx)
    Task->>API: POST do que restou
    SDK-->>App: Close retorna
```

## 5. Contratos

Env da aplicação:

| Variável | Padrão | Papel |
| --- | --- | --- |
| `FLAGUINHO_METRICS_INTERVAL` | `60s` | Intervalo da Task. Valor inválido ou `<= 0` usa o padrão. |
| `FLAGUINHO_METRICS_BUFFER_LIMIT` | `10000` | Teto da memória. Valor inválido ou `<= 0` usa o padrão. |

SDK:

```go
func (ff *FeatureFlagSDK) Close(ctx context.Context) error
```

`GetFeatureFlag` mantém a assinatura atual. `sessionID` continua só na avaliação da strategy e não entra na métrica.

Status:
- `200` e `{ "enabled": true }`: inicia a Task e passa a coletar.
- `404` com corpo `metrics_disabled`: não coleta.
- `401` ou `403`: não coleta e registra log.
- rede, 408, 429 ou 5xx: repete no critério de `poll.Retry`.
- outra resposta: repete como falha temporária até `metrics_disabled`, `401`, `403` ou confirmação. Consulta sem confirmação não desliga a coleta.

POST:
- `202`: lote aceito.
- rede, 408, 429 ou 5xx: devolve o lote à memória.
- `413`: descarta o lote e segue com o restante em lote menor.
- `metrics_disabled`: para a coleta, esvazia o buffer e registra log.
- `401` ou `403`: para a coleta daquela execução, esvazia o buffer e registra log.
- outra resposta permanente: descarta o lote recusado e segue.

Item enviado:

```json
{
  "eventId": "550e8400-e29b-41d4-a716-446655440000",
  "flagName": "checkout_v2",
  "type": "read",
  "eventAt": "2026-12-22T00:00:00.000Z",
  "value": true
}
```

`eventId` é UUID gerado na leitura. Retry reenvia o mesmo `eventId` e o mesmo `eventAt`. `eventAt` sai em RFC 3339 com milissegundo, UTC.

`Close` sem coleta ativa devolve `nil` e não chama a API. `Close` com prazo esgotado devolve o erro do contexto.

## 6. Detalhes de implementação

Arquivos: `sdk/featureflag/sdk.go`, `sdk/featureflag/metrics.go` (novo), testes em `sdk/featureflag`, `examples/featureflag/main.go`, `examples/README.md`, `site/feature-flags.html`, `AGENTS.md`.

O SDK continua sem importar `internal/`. UUID: `crypto/rand` no próprio SDK, para não adicionar dependência. O módulo `sdk/go.mod` permanece sem require externo.

### 6.1 Estado

Campos novos em `FeatureFlagSDK`: buffer, mutex, limite, intervalo, estado da coleta (`unknown`, `on`, `off`), contador de perdas, até 5 amostras, canal de parada da Task.

Leitura das env em `NewFeatureFlagSDK`.

### 6.2 Listen

Depois de `WithToken` e do carregamento atual das flags, `Listen` consulta o status com o token já configurado. A Task só começa com métricas ativas. `Listen` continua bloqueando até o contexto cancelar. Cancelar `Listen` não envia o buffer.

### 6.3 GetFeatureFlag

Depois de obter o valor:
- coleta inativa, ainda sem confirmação, erro, flag ausente ou default: não grava.
- coleta ativa e buffer abaixo do limite: grava `eventId`, `flagName`, `type=read`, `eventAt`, `value`.
- limite atingido: incrementa perdas, guarda amostra se houver menos de 5, não escreve log.

`GetFeatureFlag` não escreve log de métrica.

### 6.4 Task

A cada intervalo, enquanto houver métrica e a coleta seguir ativa:
1. Retira até 2000 eventos.
2. Serializa. Se o JSON passar de 1 MiB, reduz o lote até caber.
3. `POST` com `Authorization` igual ao token do SDK.
4. Trata a resposta conforme a seção 5.

Falha temporária: devolve o lote. Se a memória já estiver no limite com leituras novas, descarta a métrica que falhou e mantém a nova.

No fim do intervalo, se houve perda desde o envio anterior, um `ERROR` com a quantidade e até 5 amostras (`eventId`, `flagName`, `type`, `eventAt`, `value`). Sem `sessionId`.

### 6.5 Close

`Close(ctx)` para a Task, retira o buffer e envia com o contexto de `Close`, no mesmo corte de 2000 e 1 MiB. Espera o envio ou o prazo. Prazo esgotado: `ERROR` agregado do que ficou sem envio e devolve o erro. Sem `Close`, o buffer não enviado se perde.

### 6.6 Exemplo

`examples/featureflag/main.go` passa a encerrar com:

```go
ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
defer cancel()
if err := flags.Close(ctx); err != nil {
    log.Printf("métricas sem envio no encerramento: %v", err)
}
```

O exemplo precisa de um sinal de saída para chegar nesse `Close`. Usar `signal.NotifyContext` com `Interrupt` e `SIGTERM`, e sair do `ListenAndServe` quando o contexto cancelar.

## 7. Impactos

- Aplicação que não chamar `Close` perde o buffer ainda não enviado.
- `GetFeatureFlag` continua respondendo da memória se a API de métricas cair.
- SDK antigo não envia métrica. Servidor com spec 005 aceita os dois.
- Assinatura de `NewFeatureFlagSDK` não muda. `Close` é método novo.

## 8. BDD

O comportamento está em [007-coleta-e-envio-de-metricas-no-sdk.feature](007-coleta-e-envio-de-metricas-no-sdk.feature).

| ID | Cenário |
| --- | --- |
| 007-01 | Leitura bem-sucedida depois da confirmação gera métrica |
| 007-02 | Leitura com flag ausente não gera métrica |
| 007-03 | Leitura antes da confirmação não entra no buffer |
| 007-04 | metrics_disabled no status não coleta |
| 007-05 | 401 no status não coleta |
| 007-06 | Buffer no limite perde a métrica nova e GetFeatureFlag segue respondendo |
| 007-07 | Task envia no máximo 2000 eventos por POST |
| 007-08 | Falha temporária devolve o lote e reenvia o mesmo eventId |
| 007-09 | 413 descarta o lote e não o reenvia |
| 007-10 | metrics_disabled no POST para a coleta e esvazia o buffer |
| 007-11 | 401 no POST para a coleta e esvazia o buffer |
| 007-12 | Close envia o buffer restante |
| 007-13 | Close com prazo esgotado devolve erro |
| 007-14 | GetFeatureFlag não escreve log quando a métrica se perde |
| 007-15 | Perdas do intervalo geram um ERROR agregado com até 5 amostras |
| 007-16 | Falha temporária no status repete a consulta |

## 9. Rollout

Pode implementar em paralelo com as specs 004, 005 e 006. Em produção, o servidor com status e ingestão sobe antes das aplicações atualizarem o SDK. Aplicação com SDK novo e servidor sem as rotas recebe falha na consulta de status e não coleta até haver confirmação ou `metrics_disabled`.

Sem migração. Rollback: voltar o SDK. Métricas já gravadas permanecem.

## 10. Questões em aberto

Nenhuma.

## 11. Débitos aceitos

- Sem `Close`, o buffer se perde no desligamento. O exemplo chama `Close`. Acompanhar o log de métricas sem envio.
- Buffer padrão de 10000, cerca de 1,2 MiB por processo, conforme a RFC. Perda no limite entra no `ERROR` agregado.
