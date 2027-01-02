# language: pt
@spec-013
Funcionalidade: Granularidade de permissões de usuários
  Para quem opera o Flaguinho
  Quero papel por project e segredo de máquina por project
  Para que cada pessoa e cada SDK só faça o que lhe cabe

  Contexto:
    Dado que o servidor sobe com PROJECT_SDK_SECRETS {"checkout":"sdk-checkout","billing":"sdk-billing"}
    E existe o owner ana@example.com com a senha já trocada
    E existe o project checkout com a flag checkout_v2 ativa, versão 1, sem estratégia

  @013-01
  Cenário: GET /me devolve owner e grants
    Dado que bia@example.com tem grant writer em checkout e a senha já trocada
    Quando bia@example.com consulta GET /me
    Então a resposta é 200
    E o JSON traz owner falso e grants com project checkout e role writer
    E o JSON não traz role nem projects

  @013-02
  Cenário: Owner cria viewer e writer
    Quando ana@example.com cria caio@example.com com grant viewer em checkout
    E cria dora@example.com com grant writer em checkout
    Então as duas respostas são 201
    E GET /users lista caio@example.com como viewer de checkout
    E lista dora@example.com como writer de checkout

  @013-03
  Cenário: Admin cria conta só com grant do project dele
    Dado que eva@example.com é admin de checkout e a senha já trocada
    Quando eva@example.com cria fabio@example.com com grant writer em checkout
    Então a resposta é 201
    E fabio@example.com fica writer de checkout

  @013-04
  Cenário: Admin não concede admin
    Dado que eva@example.com é admin de checkout e a senha já trocada
    Quando eva@example.com cria gabi@example.com com grant admin em checkout
    Então a resposta é 403
    E o corpo é no permission for this action
    E gabi@example.com não é criada

  @013-05
  Cenário: Writer não lista usuários
    Dado que bia@example.com tem grant writer em checkout e a senha já trocada
    Quando bia@example.com consulta GET /users
    Então a resposta é 403
    E o corpo é no permission for this action

  @013-06
  Cenário: Admin lista só quem tem grant nos projects dele
    Dado que eva@example.com é admin de checkout e a senha já trocada
    E bia@example.com é writer de checkout
    E hugo@example.com é writer de billing
    Quando eva@example.com consulta GET /users
    Então a resposta é 200
    E a lista traz bia@example.com
    E a lista não traz hugo@example.com
    E a lista não traz ana@example.com

  @013-07
  Cenário: Admin tira o grant e a conta permanece
    Dado que eva@example.com é admin de checkout e a senha já trocada
    E bia@example.com é writer de checkout e viewer de billing
    Quando eva@example.com remove o grant de bia@example.com em checkout
    Então a resposta é 204
    E bia@example.com continua existindo
    E bia@example.com permanece viewer de billing
    E bia@example.com deixa de ter grant em checkout

  @013-08
  Cenário: Owner apaga conta
    Dado que bia@example.com é writer de checkout
    Quando ana@example.com apaga bia@example.com
    Então a resposta é 204
    E GET /users não lista bia@example.com

  @013-09
  Cenário: Último owner não é apagado
    Quando ana@example.com tenta apagar a própria conta
    Então a resposta é 409
    E o corpo é cannot remove the last remaining owner
    E ana@example.com continua owner

  @013-10
  Cenário: Viewer lê flag do project dele
    Dado que iris@example.com é viewer de checkout e a senha já trocada
    Quando iris@example.com consulta GET /featureflag/checkout/all
    Então a resposta é 200
    E o JSON traz checkout_v2

  @013-11
  Cenário: Viewer não cria flag
    Dado que iris@example.com é viewer de checkout e a senha já trocada
    Quando iris@example.com cria a flag checkout_novo em checkout
    Então a resposta é 403
    E o corpo é no permission for this action
    E checkout_novo não existe

  @013-12
  Cenário: Viewer não lê project sem grant
    Dado que iris@example.com é viewer de checkout e a senha já trocada
    E existe o project billing com a flag billing_v1
    Quando iris@example.com consulta GET /featureflag/billing/all
    Então a resposta é 403
    E o corpo é no access to this project

  @013-13
  Cenário: Writer cria flag com estratégia
    Dado que bia@example.com é writer de checkout e a senha já trocada
    Quando bia@example.com cria checkout_novo ativa com percentual 20
    Então a resposta é 200
    E checkout_novo fica gravada com percentual 20 e versão 1

  @013-14
  Cenário: Writer ativa flag sem mudar estratégia
    Dado que bia@example.com é writer de checkout e a senha já trocada
    E checkout_v2 está inativa, versão 2, com percentual 40
    Quando bia@example.com ativa checkout_v2 enviando id e versão 2, sem strategy
    Então a resposta é 200
    E checkout_v2 fica ativa, versão 3, com percentual 40

  @013-15
  Cenário: Writer não altera estratégia de flag existente
    Dado que bia@example.com é writer de checkout e a senha já trocada
    E checkout_v2 está ativa, versão 1, com percentual 40
    Quando bia@example.com altera checkout_v2 com percentual 80, id e versão 1
    Então a resposta é 403
    E o corpo é no permission for this action
    E checkout_v2 permanece ativa, versão 1, com percentual 40

  @013-16
  Cenário: Writer não apaga flag
    Dado que bia@example.com é writer de checkout e a senha já trocada
    Quando bia@example.com apaga checkout_v2 com id e versão 1
    Então a resposta é 403
    E o corpo é no permission for this action
    E checkout_v2 continua existindo

  @013-17
  Cenário: Admin do project edita estratégia e apaga flag
    Dado que eva@example.com é admin de checkout e a senha já trocada
    Quando eva@example.com altera checkout_v2 para percentual 60, com id e versão 1
    Então a resposta é 200
    E checkout_v2 fica com percentual 60 e versão 2
    Quando eva@example.com apaga checkout_v2 com id e versão 2
    Então a resposta é 204
    E checkout_v2 deixa de existir

  @013-18
  Cenário: Owner escreve flag em qualquer project
    Dado que existe o project billing com a flag billing_v1 ativa, versão 1
    Quando ana@example.com altera billing_v1 para inativa, com id e versão 1
    Então a resposta é 200
    E billing_v1 fica inativa e versão 2

  @013-19
  Cenário: Writer de outro project abre project novo e vira admin
    Dado que bia@example.com é writer de checkout e a senha já trocada
    E o project loyalty ainda não tem flag
    Quando bia@example.com cria a flag loyalty_v1 em loyalty
    Então a resposta é 200
    E loyalty_v1 existe
    E bia@example.com passa a ter grant admin em loyalty

  @013-20
  Cenário: Viewer não abre project novo
    Dado que iris@example.com é viewer de checkout e a senha já trocada
    E o project loyalty ainda não tem flag
    Quando iris@example.com cria a flag loyalty_v1 em loyalty
    Então a resposta é 403
    E o corpo é no permission for this action
    E loyalty_v1 não existe

  @013-21
  Cenário: Segredo de leitura do project lê as flags dele
    Quando o cliente consulta GET /featureflag/checkout/all com Authorization sdk-checkout
    Então a resposta é 200
    E o JSON traz checkout_v2

  @013-22
  Cenário: Segredo de leitura de um project não lê outro
    Dado que existe o project billing com a flag billing_v1
    Quando o cliente consulta GET /featureflag/billing/all com Authorization sdk-checkout
    Então a resposta é 401
    E o corpo não traz billing_v1

  @013-23
  Cenário: Token global antigo não lê feature flag
    Quando o cliente consulta GET /featureflag/checkout/all com Authorization sdk
    Então a resposta é 401

  @013-24
  Cenário: Segredo do SDK não altera flag do project
    Quando o cliente altera checkout_v2 para inativa com Authorization sdk-checkout, id e versão 1
    Então a resposta é 401
    E checkout_v2 permanece ativa e versão 1

  @013-25
  Cenário: Segredo do SDK não altera flag de outro project
    Dado que existe o project billing com a flag billing_v1 ativa, versão 1
    Quando o cliente altera billing_v1 para inativa com Authorization sdk-checkout, id e versão 1
    Então a resposta é 401
    E billing_v1 permanece ativa e versão 1

  @013-26
  Cenário: Qualquer segredo de leitura lê o Content Hub
    Dado que existe o conteúdo banner
    Quando o cliente consulta GET /contenthubs com Authorization sdk-checkout
    Então a resposta é 200
    E o JSON traz banner

  @013-27
  Cenário: Segredo de máquina não escreve Content Hub
    Quando o cliente grava o conteúdo banner com Authorization sdk-checkout
    Então a resposta é 401
    E banner não é gravado

  @013-28
  Cenário: Owner escreve Content Hub pelo login
    Quando ana@example.com grava o conteúdo banner
    Então a resposta é 201
    E banner fica gravado

  @013-29
  Cenário: Admin não escreve Content Hub
    Dado que eva@example.com é admin de checkout e a senha já trocada
    Quando eva@example.com grava o conteúdo banner
    Então a resposta é 403
    E o corpo é no permission for this action
    E banner não é gravado

  @013-30
  Cenário: Servidor sobe com PROJECT_SDK_SECRETS vazio
    Dado que PROJECT_SDK_SECRETS é {}
    Quando o servidor sobe
    Então a porta passa a atender
    E GET /ping responde 200

  @013-31
  Cenário: Servidor não sobe sem PROJECT_SDK_SECRETS
    Dado que PROJECT_SDK_SECRETS não está definida
    Quando o servidor tenta subir
    Então o processo encerra
    E a porta não passa a atender

  @013-32
  Cenário: Servidor não sobe com JSON inválido
    Dado que PROJECT_SDK_SECRETS é checkout:sdk-checkout
    Quando o servidor tenta subir
    Então o processo encerra
    E a porta não passa a atender

  @013-33
  Cenário: Primeira subida transforma admin em owner e member em writer
    Dado que o banco ainda tem admin@example.com com role admin
    E member@example.com com role member e projects checkout
    Quando o servidor sobe
    Então admin@example.com fica owner com grants vazio
    E member@example.com fica owner falso com grant writer em checkout
    E as duas contas deixam de ter role e projects

  @013-34
  Cenário: Seed repetido não altera conta já migrada
    Dado que bia@example.com já está gravada como writer de checkout
    Quando make seed roda de novo
    Então bia@example.com permanece writer de checkout

  @013-35
  Cenário: Subida com conta antiga regrava antes de atender pedido
    Dado que o banco ainda tem admin@example.com com role admin
    Quando o servidor sobe
    Então a porta só atende depois da regravação
    E GET /me de admin@example.com devolve owner verdadeiro

  @013-36
  Cenário: SDK lê flag com o segredo do project
    Dado um SDK do project checkout com o token sdk-checkout
    Quando o SDK atualiza o cache
    Então o cache contém checkout_v2

  @013-37
  Cenário: SDK do Content Hub lê com um segredo de project
    Dado que existe o conteúdo banner
    E um SDK do Content Hub com o token sdk-checkout
    Quando o SDK atualiza o cache
    Então o cache contém banner

  @013-38
  Cenário: Painel de viewer não mostra escrita de flag
    Dado que iris@example.com é viewer de checkout e a senha já trocada
    Quando iris@example.com abre /dashboard/flags/checkout
    Então a lista mostra checkout_v2
    E a tela não mostra criar flag
    Quando iris@example.com abre a página de checkout_v2
    Então a tela não mostra editar estratégia, ativar nem apagar

  @013-39
  Cenário: Painel de writer mostra criar e ativar, sem estratégia e sem apagar
    Dado que bia@example.com é writer de checkout e a senha já trocada
    Quando bia@example.com abre /dashboard/flags/checkout
    Então a tela mostra criar flag
    Quando bia@example.com abre a página de checkout_v2
    Então a tela mostra o interruptor de ativa
    E a tela não mostra editar estratégia nem apagar

  @013-40
  Cenário: Painel de admin do project mostra usuários daquele project
    Dado que eva@example.com é admin de checkout e a senha já trocada
    E bia@example.com é writer de checkout
    E hugo@example.com é writer de billing
    Quando eva@example.com abre /dashboard/users
    Então a lista mostra bia@example.com
    E a lista não mostra hugo@example.com

  @013-41
  Cenário: Grant com papel inválido responde 400
    Quando ana@example.com cria joao@example.com com grant reader em checkout
    Então a resposta é 400
    E joao@example.com não é criada

  @013-42
  Cenário: Viewer lê métrica do project dele
    Dado que iris@example.com é viewer de checkout e a senha já trocada
    E as métricas de leitura estão ligadas
    Quando iris@example.com consulta GET /featureflag/checkout/metrics/checkout_v2
    Então a resposta é 200

  @013-43
  Cenário: Segredo do SDK consulta e envia métrica do project
    Dado que as métricas de leitura estão ligadas
    Quando o cliente consulta GET /featureflag/checkout/metrics/status com Authorization sdk-checkout
    Então a resposta é 200
    Quando o cliente envia POST /featureflag/checkout/metrics com Authorization sdk-checkout
    Então a resposta é 202
    Quando o cliente consulta GET /featureflag/checkout/metrics/checkout_v2 com Authorization sdk-checkout
    Então a resposta é 401
