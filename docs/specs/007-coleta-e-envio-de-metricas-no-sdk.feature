# language: pt
@spec-007
Funcionalidade: Coleta e envio de métricas no SDK
  Para a aplicação que lê flags
  Quero registrar cada leitura bem-sucedida e enviar o lote à API
  Para que o uso da flag seja medido sem bloquear a avaliação

  Contexto:
    Dado um SDK do project checkout com WithToken
    E a flag checkout_v2 ativa no cache

  @007-01
  Cenário: Leitura bem-sucedida depois da confirmação gera métrica
    Dado que Listen confirmou métricas ativas
    Quando a aplicação chama GetFeatureFlag de checkout_v2
    Então o SDK devolve o valor da flag
    E o buffer contém um evento com flagName checkout_v2 e type read

  @007-02
  Cenário: Leitura com flag ausente não gera métrica
    Dado que Listen confirmou métricas ativas
    Quando a aplicação chama GetFeatureFlag de flag_inexistente
    Então o SDK devolve o default com erro de flag ausente
    E o buffer permanece vazio

  @007-03
  Cenário: Leitura antes da confirmação não entra no buffer
    Dado que o status ainda não confirmou métricas ativas
    Quando a aplicação chama GetFeatureFlag de checkout_v2
    Então o SDK devolve o valor da flag
    E o buffer permanece vazio

  @007-04
  Cenário: metrics_disabled no status não coleta
    Dado que GET /featureflag/checkout/metrics/status responde 404 metrics_disabled
    Quando Listen inicia e a aplicação chama GetFeatureFlag de checkout_v2
    Então o buffer permanece vazio
    E o SDK não envia POST de métricas

  @007-05
  Cenário: 401 no status não coleta
    Dado que GET /featureflag/checkout/metrics/status responde 401
    Quando Listen inicia e a aplicação chama GetFeatureFlag de checkout_v2
    Então o buffer permanece vazio
    E o SDK registra log da recusa

  @007-06
  Cenário: Buffer no limite perde a métrica nova e GetFeatureFlag segue respondendo
    Dado FLAGUINHO_METRICS_BUFFER_LIMIT=1
    E o buffer já contém 1 métrica
    Quando a aplicação chama GetFeatureFlag de checkout_v2
    Então o SDK devolve o valor da flag
    E a métrica nova não entra no buffer

  @007-07
  Cenário: Task envia no máximo 2000 eventos por POST
    Dado 2001 métricas no buffer
    Quando a Task envia o intervalo
    Então o primeiro POST leva 2000 eventos
    E o JSON desse POST fica abaixo de 1 MiB

  @007-08
  Cenário: Falha temporária devolve o lote e reenvia o mesmo eventId
    Dado um evento no buffer com eventId conhecido
    E o POST responde 503
    Quando a Task envia e depois reenvia
    Então o segundo POST leva o mesmo eventId
    E o segundo POST leva o mesmo eventAt

  @007-09
  Cenário: 413 descarta o lote e não o reenvia
    Dado um lote no buffer
    E o POST responde 413
    Quando a Task envia
    Então esse lote não volta ao buffer
    E a perda entra no contador

  @007-10
  Cenário: metrics_disabled no POST para a coleta e esvazia o buffer
    Dado a coleta ativa e métricas no buffer
    E o POST responde 404 metrics_disabled
    Quando a Task envia
    Então o buffer fica vazio
    E a leitura seguinte de checkout_v2 não entra no buffer

  @007-11
  Cenário: 401 no POST para a coleta e esvazia o buffer
    Dado a coleta ativa e métricas no buffer
    E o POST responde 401
    Quando a Task envia
    Então o buffer fica vazio
    E a leitura seguinte de checkout_v2 não entra no buffer

  @007-12
  Cenário: Close envia o buffer restante
    Dado a coleta ativa e métricas no buffer
    Quando a aplicação chama Close com prazo de 5 segundos
    Então o SDK envia POST com o que restou
    E Close devolve sucesso

  @007-13
  Cenário: Close com prazo esgotado devolve erro
    Dado a coleta ativa e métricas no buffer
    E o POST não responde dentro do prazo
    Quando a aplicação chama Close com prazo já esgotado
    Então Close devolve erro
    E o SDK registra ERROR agregado das métricas sem envio

  @007-14
  Cenário: GetFeatureFlag não escreve log quando a métrica se perde
    Dado o buffer no limite
    Quando a aplicação chama GetFeatureFlag de checkout_v2
    Então GetFeatureFlag não escreve log

  @007-15
  Cenário: Perdas do intervalo geram um ERROR agregado com até 5 amostras
    Dado 6 métricas perdidas desde o envio anterior
    Quando a Task termina o intervalo
    Então o SDK escreve um único ERROR
    E o log traz a quantidade 6
    E o log traz no máximo 5 amostras

  @007-16
  Cenário: Falha temporária no status repete a consulta
    Dado que a primeira consulta de status falha com 503
    E a consulta seguinte responde 200 enabled true
    Quando Listen inicia
    Então o SDK consulta o status de novo
    E a coleta passa a aceitar leitura de checkout_v2
