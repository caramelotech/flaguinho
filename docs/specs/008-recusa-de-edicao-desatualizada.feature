# language: pt
@spec-008
Funcionalidade: Recusa de edição desatualizada
  Para quem edita flag
  Quero que a API recuse escrita partida de leitura velha
  Para que uma edição não apague a outra em silêncio

  Contexto:
    Dado o servidor no ar com REPOSITORY_TYPE=jsonfile
    E o token de serviço válido

  @008-01
  Cenário: Criação de flag sem version no body grava version 1
    Dado que o project checkout não tem a flag checkout_v2
    Quando o cliente envia PATCH /featureflag/checkout com flag_name checkout_v2 e active true
    Então a resposta é 200
    E o body traz flag_name checkout_v2 e version 1
    E GET /featureflag/checkout/checkout_v2 devolve version 1

  @008-02
  Cenário: Atualização de flag com version atual incrementa version e devolve o registro salvo
    Dado a flag checkout_v2 no project checkout com active true e version 1
    Quando o cliente envia PATCH /featureflag/checkout com flag_name checkout_v2, active false e version 1
    Então a resposta é 200
    E o body traz active false e version 2
    E GET /featureflag/checkout/all devolve checkout_v2 com active false e version 2

  @008-03
  Cenário: Atualização de flag com version velha responde 409 com o registro atual
    Dado a flag checkout_v2 no project checkout com active true e version 1
    E Ana leu essa flag com version 1
    E Bruno leu a mesma flag com version 1
    E Ana atualizou checkout_v2 para active false com version 1
    Quando Bruno envia PATCH /featureflag/checkout com flag_name checkout_v2, active true e version 1
    Então a resposta é 409
    E o body traz o registro atual de checkout_v2 com active false e version 2
    E GET /featureflag/checkout/all continua com active false e version 2

  @008-04
  Cenário: PATCH de flag com force=true grava mesmo com version velha
    Dado a flag checkout_v2 no project checkout com active true e version 2
    Quando o cliente envia PATCH /featureflag/checkout?force=true com flag_name checkout_v2 e active false
    Então a resposta é 200
    E o body traz active false e version 3
    E GET /featureflag/checkout/all devolve checkout_v2 com active false e version 3

  @008-05
  Cenário: GET da listagem de flags devolve version
    Dado a flag checkout_v2 no project checkout com version 1
    Quando o cliente envia GET /featureflag/checkout/all
    Então a resposta é 200
    E o item checkout_v2 traz version 1

  @008-06
  Cenário: GET da flag por chave devolve version
    Dado a flag checkout_v2 no project checkout com version 1
    Quando o cliente envia GET /featureflag/checkout/checkout_v2
    Então a resposta é 200
    E o JSON traz flag_name checkout_v2 e version 1

  @008-07
  Cenário: Documento antigo de flag sem version aceita atualização com version 1
    Dado uma flag checkout_v2 gravada no project checkout sem o campo version
    Quando o cliente envia PATCH /featureflag/checkout com flag_name checkout_v2, active false e version 1
    Então a resposta é 200
    E o body traz version 2
    E GET /featureflag/checkout/checkout_v2 devolve version 2

  @008-17
  Cenário: PATCH de flag sem auth responde 401
    Dado a flag checkout_v2 no project checkout
    Quando o cliente envia PATCH /featureflag/checkout sem Authorization e sem cookie, com flag_name checkout_v2 e active false
    Então a resposta é 401
    E GET /featureflag/checkout/all continua com o active anterior

  @008-19
  Cenário: Documento antigo de flag sem version é lido com version 1
    Dado uma flag checkout_v2 gravada no project checkout sem o campo version
    Quando o cliente envia GET /featureflag/checkout/checkout_v2
    Então a resposta é 200
    E o JSON traz flag_name checkout_v2 e version 1

  @008-20
  Cenário: Atualização de flag sem version no body responde 409 com o registro atual
    Dado a flag checkout_v2 no project checkout com active true e version 1
    Quando o cliente envia PATCH /featureflag/checkout sem version, com flag_name checkout_v2 e active false
    Então a resposta é 409
    E o body traz o registro atual de checkout_v2 com active true e version 1
    E GET /featureflag/checkout/all continua com active true e version 1

  @008-22
  Cenário: GET /featureflag/{project}/sdk/{key} devolve status e version
    Dado a flag checkout_v2 no project checkout com active true e version 1
    Quando o cliente envia GET /featureflag/checkout/sdk/checkout_v2 com o token de SDK
    Então a resposta é 200
    E o JSON traz status true e version 1

  @008-23
  Cenário: Dashboard edita flag enviando version lida no JSON
    Dado login no /dashboard
    E a flag checkout_v2 no project checkout com active true e version 1
    Quando o dashboard salva checkout_v2 com active false
    Então o PATCH /featureflag/checkout sai com version 1 no JSON
    E a resposta é 200
    E GET /featureflag/checkout/all devolve checkout_v2 com active false e version 2

  @008-24
  Cenário: Dashboard em 409 recarrega a lista da flag
    Dado login no /dashboard
    E a flag checkout_v2 no project checkout com active true e version 1
    E o dashboard leu checkout_v2 com version 1
    E outra escrita já gravou checkout_v2 com active false e version 2
    Quando o dashboard salva checkout_v2 com active true
    Então o PATCH /featureflag/checkout responde 409
    E o dashboard recarrega GET /featureflag/checkout/all
    E a lista mostra checkout_v2 com active false e version 2

  @008-26
  Cenário: DELETE de flag com version atual responde 204
    Dado a flag checkout_v2 no project checkout com version 1
    Quando o cliente envia DELETE /featureflag/checkout/checkout_v2 com version 1
    Então a resposta é 204
    E GET /featureflag/checkout/checkout_v2 responde 404

  @008-27
  Cenário: DELETE de flag com version velha responde 409 com o registro atual
    Dado a flag checkout_v2 no project checkout com active true e version 1
    E Ana leu essa flag com version 1
    E Bruno leu a mesma flag com version 1
    E Ana atualizou checkout_v2 para active false com version 1
    Quando Bruno envia DELETE /featureflag/checkout/checkout_v2 com version 1
    Então a resposta é 409
    E o body traz o registro atual de checkout_v2 com active false e version 2
    E GET /featureflag/checkout/all continua com active false e version 2

  @008-28
  Cenário: DELETE de flag sem version no body responde 409 com o registro atual
    Dado a flag checkout_v2 no project checkout com active true e version 1
    Quando o cliente envia DELETE /featureflag/checkout/checkout_v2 sem version
    Então a resposta é 409
    E o body traz o registro atual de checkout_v2 com active true e version 1
    E GET /featureflag/checkout/all continua com active true e version 1

  @008-29
  Cenário: DELETE de flag com force=true apaga mesmo com version velha
    Dado a flag checkout_v2 no project checkout com active true e version 2
    Quando o cliente envia DELETE /featureflag/checkout/checkout_v2?force=true sem version
    Então a resposta é 204
    E GET /featureflag/checkout/checkout_v2 responde 404

  @008-30
  Cenário: Documento antigo de flag sem version aceita DELETE com version 1
    Dado uma flag checkout_v2 gravada no project checkout sem o campo version
    Quando o cliente envia DELETE /featureflag/checkout/checkout_v2 com version 1
    Então a resposta é 204
    E GET /featureflag/checkout/checkout_v2 responde 404

  @008-31
  Cenário: Dashboard apaga flag enviando version lida no JSON
    Dado login no /dashboard
    E a flag checkout_v2 no project checkout com active true e version 1
    Quando o dashboard apaga checkout_v2
    Então o DELETE /featureflag/checkout/checkout_v2 sai com version 1 no JSON
    E a resposta é 204
    E GET /featureflag/checkout/checkout_v2 responde 404

  @008-32
  Cenário: Dashboard em 409 no delete recarrega a lista da flag
    Dado login no /dashboard
    E a flag checkout_v2 no project checkout com active true e version 1
    E o dashboard leu checkout_v2 com version 1
    E outra escrita já gravou checkout_v2 com active false e version 2
    Quando o dashboard apaga checkout_v2
    Então o DELETE /featureflag/checkout/checkout_v2 responde 409
    E o dashboard recarrega GET /featureflag/checkout/all
    E a lista mostra checkout_v2 com active false e version 2
