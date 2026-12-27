# language: pt
@spec-005
Funcionalidade: Status e ingestão de métricas de leitura
  Para o SDK e o operador
  Quero saber se as métricas estão ativas e gravar o lote de leituras
  Para que o histograma receba cada leitura uma vez

  Contexto:
    Dado o project checkout
    E a flag checkout_v2 nesse project

  @005-01
  Cenário: Status com métricas ativas responde enabled true
    Dado METRICS_STORE=mongodb
    Quando o cliente com SERVICE_CLIENT_AT chama GET /featureflag/checkout/metrics/status
    Então a resposta é 200
    E o JSON tem enabled true

  @005-02
  Cenário: Status com métricas desligadas responde metrics_disabled
    Dado METRICS_STORE=off
    Quando o cliente com SDK_CLIENT_AT chama GET /featureflag/checkout/metrics/status
    Então a resposta é 404
    E o corpo é metrics_disabled

  @005-03
  Cenário: Status sem credencial responde 401
    Dado METRICS_STORE=mongodb
    Quando o cliente chama GET /featureflag/checkout/metrics/status sem Authorization
    Então a resposta é 401

  @005-04
  Cenário: Status com token do SDK responde 200
    Dado METRICS_STORE=mongodb
    Quando o cliente com SDK_CLIENT_AT chama GET /featureflag/checkout/metrics/status
    Então a resposta é 200
    E o JSON tem enabled true

  @005-05
  Cenário: Ingestão grava leitura e responde 202
    Dado METRICS_STORE=mongodb
    Quando o cliente com SDK_CLIENT_AT envia POST /featureflag/checkout/metrics com eventId=550e8400-e29b-41d4-a716-446655440000 flagName=checkout_v2 type=read value=true
    Então a resposta é 202
    E a collection flag_read_metrics contém esse eventId com flag_name checkout_v2 e value true

  @005-06
  Cenário: Reenvio do mesmo eventId responde 202 e não altera o valor
    Dado METRICS_STORE=mongodb
    E o eventId 550e8400-e29b-41d4-a716-446655440000 já gravado com value true
    Quando o cliente reenvia o mesmo eventId com value false
    Então a resposta é 202
    E o documento permanece com value true

  @005-07
  Cenário: Lote com flags diferentes grava cada flagName
    Dado METRICS_STORE=mongodb
    Quando o cliente envia um POST com um evento de checkout_v2 e outro de checkout_banner
    Então a resposta é 202
    E a collection contém os dois flag_name

  @005-08
  Cenário: Evento sem eventId é descartado e o restante grava
    Dado METRICS_STORE=mongodb
    Quando o cliente envia um POST com um evento sem eventId e outro evento válido
    Então a resposta é 202
    E só o evento válido está na collection
    E o servidor registra WARN do descarte

  @005-09
  Cenário: eventAt fora da janela de 24 horas é descartado
    Dado METRICS_STORE=mongodb
    Quando o cliente envia um evento com eventAt de 48 horas atrás
    Então a resposta é 202
    E esse eventId não está na collection

  @005-10
  Cenário: POST com métricas desligadas responde metrics_disabled
    Dado METRICS_STORE=off
    Quando o cliente com SDK_CLIENT_AT envia POST /featureflag/checkout/metrics com um evento válido
    Então a resposta é 404
    E o corpo é metrics_disabled

  @005-11
  Cenário: POST sem credencial responde 401
    Dado METRICS_STORE=mongodb
    Quando o cliente envia POST /featureflag/checkout/metrics sem Authorization
    Então a resposta é 401

  @005-12
  Cenário: Login sem acesso ao project responde 403
    Dado METRICS_STORE=mongodb
    E um login de membro sem acesso ao project checkout
    Quando esse login envia POST /featureflag/checkout/metrics com um evento válido
    Então a resposta é 403
    E o corpo é no access to this project

  @005-13
  Cenário: Corpo acima de 1 MiB responde 413
    Dado METRICS_STORE=mongodb
    Quando o cliente envia POST /featureflag/checkout/metrics com corpo maior que 1 MiB
    Então a resposta é 413

  @005-14
  Cenário: Falha do MongoDB na ingestão responde 503
    Dado METRICS_STORE=mongodb
    E o store de métricas devolve erro de escrita
    Quando o cliente envia POST /featureflag/checkout/metrics com um evento válido
    Então a resposta é 503
    E o corpo é metrics store unavailable

  @005-15
  Cenário: JSON inválido responde 400
    Dado METRICS_STORE=mongodb
    Quando o cliente envia POST /featureflag/checkout/metrics com corpo que não é JSON
    Então a resposta é 400
    E o corpo é invalid JSON body

  @005-16
  Cenário: project inválido responde 400
    Dado METRICS_STORE=mongodb
    Quando o cliente chama GET /featureflag/Checkout/metrics/status
    Então a resposta é 400
