# language: pt
@spec-004
Funcionalidade: Persistência e boot das métricas de leitura
  Para o operador do Flaguinho
  Quero ligar o armazenamento de métricas por ambiente
  Para que o boot só suba com MongoDB quando as métricas estiverem ativas

  @004-01
  Cenário: METRICS_STORE vazio sobe com métricas desligadas
    Dado o servidor com METRICS_STORE vazio
    E REPOSITORY_TYPE=jsonfile
    Quando o processo inicia
    Então o boot conclui
    E GET /ready responde 200

  @004-02
  Cenário: METRICS_STORE=off sobe com métricas desligadas
    Dado o servidor com METRICS_STORE=off
    Quando o processo inicia
    Então o boot conclui

  @004-03
  Cenário: METRICS_STORE inválido encerra o boot
    Dado o servidor com METRICS_STORE=questdb
    Quando o processo inicia
    Então o processo encerra
    E a saída diz que METRICS_STORE é inválido

  @004-04
  Cenário: mongodb sem MONGODB_URI encerra o boot
    Dado o servidor com METRICS_STORE=mongodb
    E MONGODB_URI vazia
    E MONGODB_NAME=featureflag
    Quando o processo inicia
    Então o processo encerra
    E a saída diz que falta MONGODB_URI

  @004-05
  Cenário: mongodb sem nome efetivo encerra o boot
    Dado o servidor com METRICS_STORE=mongodb
    E MONGODB_URI preenchida
    E METRICS_MONGODB_NAME vazia
    E MONGODB_NAME vazia
    Quando o processo inicia
    Então o processo encerra
    E a saída diz que falta METRICS_MONGODB_NAME ou MONGODB_NAME

  @004-06
  Cenário: mongodb com URI e nome cria a collection e os índices
    Dado um MongoDB de teste
    E METRICS_STORE=mongodb
    E MONGODB_URI desse MongoDB
    E MONGODB_NAME=featureflag
    Quando o processo inicia
    Então a collection flag_read_metrics existe
    E existe índice único em project e event_id
    E existe índice em project, flag_name e event_at
    E existe índice TTL de 30 dias em event_at

  @004-07
  Cenário: jsonfile com métricas ligadas e URI sobe
    Dado REPOSITORY_TYPE=jsonfile
    E METRICS_STORE=mongodb
    E MONGODB_URI de um MongoDB de teste
    E MONGODB_NAME=featureflag
    Quando o processo inicia
    Então o boot conclui
    E a collection flag_read_metrics existe nesse MongoDB

  @004-08
  Cenário: /ready responde 503 quando o MongoDB das métricas não responde
    Dado o servidor com METRICS_STORE=mongodb
    E o MongoDB das métricas indisponível
    Quando o cliente chama GET /ready
    Então a resposta é 503
    E o corpo é not ready

  @004-09
  Cenário: /ready com métricas desligadas e jsonfile continua 200
    Dado REPOSITORY_TYPE=jsonfile
    E METRICS_STORE=off
    Quando o cliente chama GET /ready
    Então a resposta é 200
    E o corpo é ready

  @004-10
  Cenário: merge da mesma chave não altera o valor gravado
    Dado METRICS_STORE=mongodb
    E um evento project=checkout eventId=550e8400-e29b-41d4-a716-446655440000 value=true já gravado
    Quando o store recebe de novo o mesmo project e eventId com value=false
    Então o documento permanece com value=true
    E o merge conta 1 duplicata
