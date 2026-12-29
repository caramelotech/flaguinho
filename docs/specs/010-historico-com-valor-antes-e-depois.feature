# language: pt
@spec-010
Funcionalidade: Histórico com valor antes e depois
  Para quem opera flags e conteúdo
  Quero ver quem mudou o quê, com o valor antes e o valor depois
  Para que a alteração fique consultável na API e na página da flag

  Contexto:
    Dado o servidor no ar com SERVICE_CLIENT_AT service e SDK_CLIENT_AT sdk
    E a conta admin@example.com com papel admin e senha Str0ng!pass já trocada
    E a conta member@example.com com papel member, senha Str0ng!pass já trocada e o project checkout liberado
    E a conta other@example.com com papel member, senha Str0ng!pass já trocada e sem o project checkout
    E o cliente usa Authorization service, salvo quando o cenário informa outra credencial ou uma sessão

  @010-01
  Cenário: Criar flag grava before nulo e o instantâneo depois
    Dado o project checkout sem a flag checkout_v2
    Quando o cliente envia PATCH /featureflag/checkout com Authorization service e o JSON flag_name checkout_v2 e active true
    E o cliente envia GET /featureflag/checkout/history/checkout_v2 com Authorization service
    Então a resposta é 200
    E a primeira entrada tem email service-account, action created, before null
    E after dessa entrada tem flag_name checkout_v2, project checkout, active true e version 1

  @010-02
  Cenário: Atualizar flag grava o instantâneo antes e o depois com a version nova
    Dado a flag checkout_v2 no project checkout com active true, percent 10 e version 1
    Quando o cliente envia PATCH /featureflag/checkout com o id e a version 1 e percent 50
    E o cliente envia GET /featureflag/checkout/history/checkout_v2
    Então a primeira entrada tem action updated
    E before dessa entrada tem percent 10 e version 1
    E after dessa entrada tem percent 50 e version 2

  @010-03
  Cenário: Apagar flag grava o instantâneo antes e after nulo
    Dado a flag checkout_v2 no project checkout com version 1
    Quando o cliente envia DELETE /featureflag/checkout/checkout_v2 com o id e a version 1
    E o cliente envia GET /featureflag/checkout/history/checkout_v2
    Então a primeira entrada tem action deleted e after null
    E before dessa entrada tem flag_name checkout_v2 e version 1

  @010-04
  Cenário: Criar conteúdo grava before nulo e o instantâneo depois
    Dado que não existe o conteúdo banner
    Quando o cliente envia PATCH /contenthub com Authorization service e key banner, value novo e a sessão default
    E o cliente envia GET /contenthub/history/banner com Authorization service
    Então a resposta é 200
    E a primeira entrada tem action created e before null
    E after dessa entrada tem key banner, value novo e session_strategy com session_id default

  @010-05
  Cenário: Atualizar conteúdo grava o instantâneo antes e o depois
    Dado o conteúdo banner com value antigo e description texto
    Quando o cliente envia PATCH /contenthub com key banner, value novo e description texto
    E o cliente envia GET /contenthub/history/banner
    Então a primeira entrada tem action updated
    E before dessa entrada tem value antigo
    E after dessa entrada tem value novo e o mesmo id de before

  @010-06
  Cenário: Apagar conteúdo grava o instantâneo antes e after nulo
    Dado o conteúdo banner com value novo
    Quando o cliente envia DELETE /contenthub/banner
    E o cliente envia GET /contenthub/history/banner
    Então a primeira entrada tem action deleted e after null
    E before dessa entrada tem key banner e value novo

  @010-07
  Cenário: Histórico da flag sai da entrada mais recente para a mais antiga
    Dado a flag checkout_v2 criada e depois atualizada para active false
    Quando o cliente envia GET /featureflag/checkout/history/checkout_v2
    Então a primeira entrada tem action updated
    E a segunda entrada tem action created

  @010-08
  Cenário: Histórico do conteúdo sai da entrada mais recente para a mais antiga
    Dado o conteúdo banner criado e depois atualizado para value novo
    Quando o cliente envia GET /contenthub/history/banner
    Então a primeira entrada tem action updated
    E a segunda entrada tem action created

  @010-09
  Cenário: Consulta sem page e sem limit usa a página 1 e o limite 50
    Dado a flag checkout_v2 com um evento de criação
    Quando o cliente envia GET /featureflag/checkout/history/checkout_v2 sem query
    Então a resposta é 200
    E o JSON tem page 1, limit 50 e total_pages 1

  @010-10
  Cenário: Página e limite pedidos recortam o histórico
    Dado a flag checkout_v2 com 3 eventos
    Quando o cliente envia GET /featureflag/checkout/history/checkout_v2?page=2&limit=2
    Então a resposta é 200
    E entries tem 1 entrada
    E o JSON tem page 2, limit 2 e total_pages 2

  @010-11
  Cenário: Limite 200 é aceito
    Dado a flag checkout_v2 com um evento
    Quando o cliente envia GET /featureflag/checkout/history/checkout_v2?limit=200
    Então a resposta é 200
    E o JSON tem limit 200

  @010-12
  Cenário: Histórico sem entradas devolve total_pages 0
    Dado que a flag nunca_criada não tem evento no project checkout
    Quando o cliente envia GET /featureflag/checkout/history/nunca_criada
    Então a resposta é 200
    E entries é uma lista vazia
    E o JSON tem page 1, limit 50 e total_pages 0

  @010-13
  Cenário: Página acima de total_pages devolve entries vazio
    Dado a flag checkout_v2 com um evento
    Quando o cliente envia GET /featureflag/checkout/history/checkout_v2?page=2&limit=50
    Então a resposta é 200
    E entries é uma lista vazia
    E o JSON tem page 2, limit 50 e total_pages 1

  @010-14
  Cenário: Flag apagada continua com histórico consultável
    Dado a flag checkout_v2 criada e depois apagada
    Quando o cliente envia GET /featureflag/checkout/history/checkout_v2
    Então a resposta é 200
    E a primeira entrada tem action deleted
    E GET /featureflag/checkout/checkout_v2 responde 404

  @010-15
  Cenário: Flag recriada com o mesmo nome mantém os dois ciclos
    Dado a flag checkout_v2 criada, apagada e criada de novo com outro id
    Quando o cliente envia GET /featureflag/checkout/history/checkout_v2
    Então entries tem a criação nova, a remoção e a criação antiga
    E o after da criação nova tem id diferente do before da remoção

  @010-16
  Cenário: Nome de flag que nunca teve evento devolve lista vazia
    Dado que nunca existiu a flag fantasma no project checkout
    Quando o cliente envia GET /featureflag/checkout/history/fantasma
    Então a resposta é 200
    E entries é uma lista vazia
    E total_pages é 0

  @010-17
  Cenário: Conteúdo apagado continua com histórico consultável
    Dado o conteúdo banner criado e depois apagado
    Quando o cliente envia GET /contenthub/history/banner
    Então a resposta é 200
    E a primeira entrada tem action deleted
    E GET /contenthub/banner responde 404

  @010-18
  Cenário: Conteúdo recriado com a mesma chave mantém os dois ciclos
    Dado o conteúdo banner criado, apagado e criado de novo com outro id
    Quando o cliente envia GET /contenthub/history/banner
    Então entries tem a criação nova, a remoção e a criação antiga
    E o after da criação nova tem id diferente do before da remoção

  @010-19
  Cenário: Chave de conteúdo que nunca teve evento devolve lista vazia
    Dado que nunca existiu o conteúdo fantasma
    Quando o cliente envia GET /contenthub/history/fantasma
    Então a resposta é 200
    E entries é uma lista vazia
    E total_pages é 0

  @010-20
  Cenário: Evento antigo devolve before e after nulos
    Dado um evento da flag checkout_v2 gravado sem before e sem after
    Quando o cliente envia GET /featureflag/checkout/history/checkout_v2
    Então a entrada desse evento tem email, action e created_at
    E before e after dessa entrada são null

  @010-21
  Cenário: Token de serviço consulta o histórico da flag
    Dado a flag checkout_v2 com um evento
    Quando o cliente envia GET /featureflag/checkout/history/checkout_v2 com Authorization service
    Então a resposta é 200

  @010-22
  Cenário: Login admin consulta o histórico da flag
    Dado a sessão de admin@example.com
    E a flag checkout_v2 com um evento
    Quando o cliente envia GET /featureflag/checkout/history/checkout_v2 com o cookie da sessão
    Então a resposta é 200

  @010-23
  Cenário: Member consulta o histórico da flag do project liberado
    Dado a sessão de member@example.com
    E a flag checkout_v2 com um evento
    Quando o cliente envia GET /featureflag/checkout/history/checkout_v2 com o cookie da sessão
    Então a resposta é 200

  @010-24
  Cenário: Member sem o project recebe 403 no histórico da flag
    Dado a sessão de other@example.com
    Quando o cliente envia GET /featureflag/checkout/history/checkout_v2 com o cookie da sessão
    Então a resposta é 403
    E o body é no access to this project

  @010-25
  Cenário: Token do SDK recebe 401 no histórico da flag
    Quando o cliente envia GET /featureflag/checkout/history/checkout_v2 com Authorization sdk
    Então a resposta é 401

  @010-26
  Cenário: Histórico da flag sem credencial recebe 401
    Quando o cliente envia GET /featureflag/checkout/history/checkout_v2 sem Authorization e sem cookie
    Então a resposta é 401

  @010-27
  Cenário: Login sem trocar a senha recebe 403 no histórico da flag
    Dado a conta nova@example.com com senha ainda não trocada e o project checkout liberado
    E a sessão de nova@example.com
    Quando o cliente envia GET /featureflag/checkout/history/checkout_v2 com o cookie da sessão
    Então a resposta é 403
    E o body é password change required

  @010-28
  Cenário: Member consulta o histórico do conteúdo
    Dado a sessão de member@example.com
    E o conteúdo banner com um evento
    Quando o cliente envia GET /contenthub/history/banner com o cookie da sessão
    Então a resposta é 200

  @010-29
  Cenário: Token do SDK recebe 401 no histórico do conteúdo
    Quando o cliente envia GET /contenthub/history/banner com Authorization sdk
    Então a resposta é 401

  @010-30
  Cenário: Project inválido recebe 400 no histórico da flag
    Quando o cliente envia GET /featureflag/Checkout/history/checkout_v2 com Authorization service
    Então a resposta é 400
    E o body é project is required and must match ^[a-z0-9][a-z0-9-]{0,63}$

  @010-31
  Esquema do Cenário: Limite fora de 1 a 200 recebe 400
    Quando o cliente envia GET /featureflag/checkout/history/checkout_v2?limit=<limit> com Authorization service
    Então a resposta é 400
    E o body é invalid history query

    Exemplos:
      | limit |
      | 0     |
      | 201   |

  @010-32
  Esquema do Cenário: Page menor que 1 recebe 400
    Quando o cliente envia GET /featureflag/checkout/history/checkout_v2?page=<page> com Authorization service
    Então a resposta é 400
    E o body é invalid history query

    Exemplos:
      | page |
      | 0    |
      | -1   |

  @010-33
  Esquema do Cenário: Page ou limit que não é inteiro recebe 400
    Quando o cliente envia GET /contenthub/history/banner?<query> com Authorization service
    Então a resposta é 400
    E o body é invalid history query

    Exemplos:
      | query      |
      | page=abc   |
      | limit=dez  |

  @010-34
  Cenário: jsonfile grava e responde as rotas de histórico
    Dado o servidor com REPOSITORY_TYPE jsonfile
    E a flag checkout_v2 criada nesse servidor
    E o conteúdo banner criado nesse servidor
    Quando o cliente envia GET /featureflag/checkout/history/checkout_v2
    E o cliente envia GET /contenthub/history/banner
    Então as duas respostas são 200
    E cada histórico tem a entrada created com before null

  @010-35
  Cenário: mongodb grava e responde as rotas de histórico
    Dado o servidor com REPOSITORY_TYPE mongodb
    E a flag checkout_v2 criada nesse servidor
    E o conteúdo banner criado nesse servidor
    Quando o cliente envia GET /featureflag/checkout/history/checkout_v2
    E o cliente envia GET /contenthub/history/banner
    Então as duas respostas são 200
    E cada histórico tem a entrada created com before null

  @010-36
  Cenário: Falha ao gravar a trilha não desfaz a alteração da flag
    Dado que a gravação do audit_log falha
    Quando o cliente envia PATCH /featureflag/checkout com flag_name checkout_v2 e active true
    Então a resposta é 200
    E GET /featureflag/checkout/all contém checkout_v2
    E GET /featureflag/checkout/history/checkout_v2 devolve entries vazio

  @010-37
  Cenário: Falha ao gravar a trilha não desfaz a alteração do conteúdo
    Dado que a gravação do audit_log falha
    Quando o cliente envia PATCH /contenthub com key banner, value novo e a sessão default
    Então a resposta é 201
    E GET /contenthub/banner devolve value novo
    E GET /contenthub/history/banner devolve entries vazio

  @010-38
  Cenário: Leitura de flag não acrescenta entrada no histórico
    Dado a flag checkout_v2 com só o evento de criação
    Quando o cliente envia GET /featureflag/checkout/checkout_v2 com Authorization service
    E o cliente envia GET /featureflag/checkout/all com Authorization sdk
    E o cliente envia GET /featureflag/checkout/history/checkout_v2
    Então entries continua com uma entrada
    E essa entrada tem action created

  @010-39
  Cenário: Leitura de conteúdo pelo SDK não acrescenta entrada no histórico
    Dado o conteúdo banner com só o evento de criação
    Quando o cliente envia GET /contenthub/sdk/banner com Authorization sdk
    E o cliente envia GET /contenthub/history/banner
    Então entries continua com uma entrada
    E essa entrada tem action created

  @010-40
  Cenário: PATCH de flag recusado com 409 não acrescenta entrada
    Dado a flag checkout_v2 com version 2 e só os eventos dessa flag até essa version
    Quando o cliente envia PATCH /featureflag/checkout com o id atual e version 1
    Então a resposta é 409
    E GET /featureflag/checkout/history/checkout_v2 continua sem entrada nova

  @010-41
  Cenário: A página da flag mostra a aba Histórico
    Dado a sessão de admin@example.com
    E a flag checkout_v2 no project checkout
    Quando a pessoa abre /dashboard/flags/checkout/checkout_v2
    Então a página mostra as abas Visão geral, Métricas e Histórico
    Quando a pessoa abre a aba Histórico
    Então o endereço é /dashboard/flags/checkout/checkout_v2/history

  @010-42
  Cenário: A aba mostra quem, quando, a ação e o antes e o depois
    Dado a sessão de admin@example.com
    E a flag checkout_v2 criada por admin@example.com e depois alterada para percent 50
    Quando a pessoa abre /dashboard/flags/checkout/checkout_v2/history
    Então a primeira entrada mostra admin@example.com, o horário e Alterada
    E o antes e o depois dessa entrada ficam fechados
    Quando a pessoa abre a primeira entrada
    Então essa entrada mostra o percent anterior e o percent 50

  @010-43
  Cenário: A aba de flag sem evento mostra o histórico vazio
    Dado a sessão de admin@example.com
    E a flag checkout_v2 sem evento no audit_log
    Quando a pessoa abre /dashboard/flags/checkout/checkout_v2/history
    Então a página mostra Esta flag ainda não tem alterações registradas.

  @010-44
  Cenário: A aba mostra entrada antiga sem o valor antes e depois
    Dado a sessão de admin@example.com
    E a flag checkout_v2 com um evento sem before e sem after
    Quando a pessoa abre /dashboard/flags/checkout/checkout_v2/history
    Então a entrada mostra o email e a ação
    E a página não mostra Esta entrada não tem o valor antes e o valor depois.
    Quando a pessoa abre a entrada
    Então a página mostra Esta entrada não tem o valor antes e o valor depois.

  @010-45
  Cenário: A aba avança e volta a página do histórico
    Dado a sessão de admin@example.com
    E a flag checkout_v2 com 51 eventos
    Quando a pessoa abre /dashboard/flags/checkout/checkout_v2/history
    Então a página mostra a página 1 de 2
    Quando a pessoa aciona Próxima
    Então a página mostra a página 2 de 2
    E a consulta usa page 2 e limit 50
    Quando a pessoa aciona Anterior
    Então a página mostra a página 1 de 2

  @010-46
  Cenário: Flag apagada não abre a aba Histórico
    Dado a sessão de admin@example.com
    E a flag checkout_v2 apagada depois de ter histórico
    Quando a pessoa abre /dashboard/flags/checkout/checkout_v2
    Então a página mostra Esta flag não existe neste project.
    E a página não mostra a aba Histórico

  @010-47
  Cenário: Member consulta o histórico do conteúdo e continua sem poder gravar
    Dado a sessão de member@example.com
    E o conteúdo banner com um evento
    Quando o cliente envia GET /contenthub/history/banner com o cookie da sessão
    Então a resposta é 200
    Quando o cliente envia PATCH /contenthub com o cookie da sessão e key banner
    Então a resposta é 403
    E o body é admin role required

  @010-48
  Cenário: Empate de horário desempata pelo id do evento
    Dado dois eventos da flag checkout_v2 com o mesmo created_at
    E o evento de id maior é o de action updated
    Quando o cliente envia GET /featureflag/checkout/history/checkout_v2
    Então a primeira entrada é a de action updated
    E a segunda entrada é a de action created

  @010-49
  Cenário: A entrada não devolve id, domain, project nem entity_key
    Dado a flag checkout_v2 com um evento
    Quando o cliente envia GET /featureflag/checkout/history/checkout_v2
    Então a entrada tem email, action, created_at, before e after
    E a entrada não tem id, domain, project nem entity_key

  @010-50
  Cenário: Limite 1 separa a entrada mais recente da anterior
    Dado a flag checkout_v2 criada e depois atualizada
    Quando o cliente envia GET /featureflag/checkout/history/checkout_v2?limit=1&page=1
    Então entries tem só a entrada updated
    E total_pages é 2
    Quando o cliente envia GET /featureflag/checkout/history/checkout_v2?limit=1&page=2
    Então entries tem só a entrada created

  @010-51
  Cenário: Histórico do conteúdo sem credencial recebe 401
    Quando o cliente envia GET /contenthub/history/banner sem Authorization e sem cookie
    Então a resposta é 401

  @010-52
  Cenário: Login sem trocar a senha recebe 403 no histórico do conteúdo
    Dado a conta nova@example.com com senha ainda não trocada
    E a sessão de nova@example.com
    Quando o cliente envia GET /contenthub/history/banner com o cookie da sessão
    Então a resposta é 403
    E o body é password change required

  @010-53
  Cenário: Token de serviço consulta o histórico do conteúdo
    Dado o conteúdo banner com um evento
    Quando o cliente envia GET /contenthub/history/banner com Authorization service
    Então a resposta é 200

  @010-54
  Cenário: Conflito de exclusão de flag não acrescenta entrada
    Dado a flag checkout_v2 com version 2
    Quando o cliente envia DELETE /featureflag/checkout/checkout_v2 com o id atual e version 1
    Então a resposta é 409
    E GET /featureflag/checkout/history/checkout_v2 continua sem entrada deleted nova
