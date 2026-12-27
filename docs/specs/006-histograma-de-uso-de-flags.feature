# language: pt
@spec-006
Funcionalidade: Histograma de uso de flags
  Para o serviço ou o login com acesso ao project
  Quero consultar o volume de leituras de uma flag
  Para que o uso apareça por intervalo, sem identificar sessão

  Contexto:
    Dado METRICS_STORE=mongodb
    E o project checkout
    E a flag checkout_v2 nesse project

  @006-01
  Cenário: Histograma padrão cobre as últimas 24 horas em passo de 1h
    Dado leituras gravadas de checkout_v2 nas últimas 24 horas
    Quando o cliente com SERVICE_CLIENT_AT chama GET /featureflag/checkout/metrics/checkout_v2
    Então a resposta é 200
    E o JSON tem step 1h
    E cada bucket tem true, false e total

  @006-02
  Cenário: Bucket sem leitura sai com zero
    Dado nenhuma leitura de checkout_v2 no intervalo pedido
    Quando o cliente consulta o histograma de checkout_v2 com from e to de 2 horas
    Então a resposta é 200
    E cada bucket do intervalo tem true 0, false 0 e total 0

  @006-03
  Cenário: Passo 5m agrupa em 5 minutos
    Dado uma leitura de checkout_v2
    Quando o cliente consulta o histograma com step=5m
    Então a resposta é 200
    E o JSON tem step 5m

  @006-04
  Cenário: Janela acima de 48 horas responde 400
    Quando o cliente consulta o histograma com from e to separados por 49 horas
    Então a resposta é 400
    E o corpo é invalid histogram query

  @006-05
  Cenário: Step diferente de 5m e 1h responde 400
    Quando o cliente consulta o histograma com step=1m
    Então a resposta é 400
    E o corpo é invalid histogram query

  @006-06
  Cenário: Flag apagada responde 404 e não devolve métrica
    Dado métricas gravadas de checkout_v2
    E a flag checkout_v2 apagada
    Quando o cliente consulta GET /featureflag/checkout/metrics/checkout_v2
    Então a resposta é 404
    E o corpo é not found featureflag

  @006-07
  Cenário: Token do SDK responde 401
    Quando o cliente com SDK_CLIENT_AT chama GET /featureflag/checkout/metrics/checkout_v2
    Então a resposta é 401

  @006-08
  Cenário: Login sem acesso ao project responde 403
    Dado um login de membro sem acesso ao project checkout
    Quando esse login consulta o histograma de checkout_v2
    Então a resposta é 403
    E o corpo é no access to this project

  @006-09
  Cenário: Métricas desligadas respondem metrics_disabled
    Dado METRICS_STORE=off
    Quando o cliente com SERVICE_CLIENT_AT consulta o histograma de checkout_v2
    Então a resposta é 404
    E o corpo é metrics_disabled

  @006-10
  Cenário: Sem credencial responde 401
    Quando o cliente consulta o histograma de checkout_v2 sem Authorization
    Então a resposta é 401

  @006-11
  Cenário: Duas leituras com eventId diferentes contam duas vezes
    Dado dois eventos de checkout_v2 com eventId diferentes e value true no mesmo bucket
    Quando o cliente consulta o histograma desse intervalo
    Então o bucket correspondente tem true 2 e total 2

  @006-12
  Cenário: Reenvio do mesmo eventId não aumenta o total
    Dado um evento de checkout_v2 já gravado
    E o mesmo eventId reenviado
    Quando o cliente consulta o histograma desse intervalo
    Então o total desse eventId é 1
