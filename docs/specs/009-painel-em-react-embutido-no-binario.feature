# language: pt
@spec-009
Funcionalidade: Painel em React embutido no binário
  Para quem administra flags e usuários
  Quero um painel servido pelo próprio Flaguinho
  Para que eu opere tudo pela tela, sem curl e sem outro servidor

  Contexto:
    Dado o servidor no ar com SERVICE_CLIENT_AT service e SDK_CLIENT_AT sdk
    E a conta admin@example.com com papel admin e senha Str0ng!pass já trocada
    E a conta member@example.com com papel member, senha Str0ng!pass já trocada e o project checkout liberado

  # Servidor

  @009-01
  Cenário: A tela abre sem sessão
    Dado o servidor com a tela gerada
    E o cliente sem cookie de sessão
    Quando o cliente envia GET /dashboard/
    Então a resposta é 200 com Content-Type text/html
    E o body é o index.html da tela
    E o Cache-Control é no-cache

  @009-02
  Cenário: Recarregar uma rota da tela devolve a tela
    Dado o servidor com a tela gerada
    Quando o cliente envia GET /dashboard/flags/checkout
    Então a resposta é 200 com Content-Type text/html
    E o body é o index.html da tela

  @009-03
  Cenário: Arquivo com hash tem cache longo
    Dado o servidor com a tela gerada e o arquivo assets/index-abc123.js
    Quando o cliente envia GET /dashboard/assets/index-abc123.js
    Então a resposta é 200 com o conteúdo do arquivo
    E o Cache-Control é public, max-age=31536000, immutable

  @009-04
  Esquema do Cenário: Arquivo que não existe responde 404
    Dado o servidor com a tela gerada
    Quando o cliente envia GET <caminho>
    Então a resposta é 404
    E o body não é o index.html da tela

    Exemplos:
      | caminho                         |
      | /dashboard/assets/index-old.js  |
      | /dashboard/assets/              |
      | /dashboard/app.js               |

  @009-05
  Cenário: Servidor sem a tela gerada avisa como gerar e mantém a API
    Dado o servidor compilado só com dist/.gitkeep
    Quando o cliente envia GET /dashboard/login
    Então a resposta é 503 com Content-Type text/plain
    E o body cita o comando make web
    E GET /ping responde 200

  @009-06
  Esquema do Cenário: Endereço antigo de login leva ao login novo
    Quando o cliente envia GET <caminho>
    Então a resposta é 302
    E o Location é /dashboard/login

    Exemplos:
      | caminho      |
      | /auth/login  |
      | /auth/login/ |

  @009-07
  Cenário: A imagem Docker abre a tela e aceita o login
    Dado a imagem gerada pelo Dockerfile no ar com ADMIN_USERS de admin@example.com e senha admin
    Quando o cliente envia GET /dashboard/login
    Então a resposta é 200 com Content-Type text/html
    E o arquivo JavaScript citado no HTML responde 200
    E POST /auth/login com admin@example.com e senha admin responde 204 com o cookie ff_session

  # Tela: login e sessão

  @009-08
  Cenário: Quem não tem sessão vê o login
    Dado o navegador sem sessão
    Quando a pessoa abre /dashboard/
    Então a tela mostra os campos Email e Senha e o botão Entrar
    E o endereço é /dashboard/login

  @009-09
  Cenário: Login correto abre os projects
    Dado o navegador sem sessão em /dashboard/login
    Quando a pessoa entra com admin@example.com e Str0ng!pass
    Então o endereço é /dashboard/projects
    E a barra lateral mostra admin@example.com

  @009-10
  Cenário: Senha incorreta mostra o erro e mantém o email
    Dado o navegador sem sessão em /dashboard/login
    Quando a pessoa entra com admin@example.com e a senha errada
    Então a tela mostra "Email ou senha incorretos."
    E o campo Email continua com admin@example.com

  @009-11
  Cenário: Excesso de tentativas pede para aguardar
    Dado que a API responde 429 ao login de admin@example.com
    Quando a pessoa entra com admin@example.com e Str0ng!pass
    Então a tela mostra "Muitas tentativas. Aguarde um minuto e tente de novo."

  @009-12
  Esquema do Cenário: Falha do servidor no login tem mensagem própria
    Dado que o login termina em <falha>
    Quando a pessoa entra com admin@example.com e Str0ng!pass
    Então a tela mostra "Não foi possível entrar. Tente de novo."
    E a tela não diz que a senha está incorreta

    Exemplos:
      | falha          |
      | resposta 500   |
      | falha de rede  |

  @009-13
  Cenário: O login devolve a pessoa à página pedida
    Dado o navegador sem sessão
    E a pessoa abriu /dashboard/flags/checkout e foi levada ao login
    Quando a pessoa entra com admin@example.com e Str0ng!pass
    Então o endereço é /dashboard/flags/checkout

  @009-14
  Cenário: Sessão terminada durante o uso volta ao login com aviso
    Dado admin@example.com na página da flag checkout_v2
    E a API passa a responder 401
    Quando a pessoa desliga a flag checkout_v2
    Então o endereço é /dashboard/login
    E a tela mostra "Sua sessão terminou. Entre de novo."

  @009-15
  Cenário: Usuário removido volta ao login
    Dado o navegador com a sessão de uma conta que foi removida
    Quando a pessoa abre /dashboard/
    Então a sessão é encerrada com POST /auth/logout
    E o endereço é /dashboard/login
    E a tela mostra "Sua conta não tem mais acesso."

  @009-16
  Cenário: Sair encerra a sessão
    Dado admin@example.com em /dashboard/projects
    Quando a pessoa usa o botão Sair
    Então POST /auth/logout é enviado
    E o endereço é /dashboard/login
    E abrir /dashboard/projects mostra o login

  # Tela: troca de senha

  @009-17
  Cenário: Primeiro acesso exige a troca de senha
    Dado a conta novo@example.com com must_change_password true
    Quando a pessoa entra com novo@example.com e abre /dashboard/projects
    Então o endereço é /dashboard/password
    E a tela mostra as regras da senha nova

  @009-18
  Cenário: Troca de senha aceita libera o painel
    Dado novo@example.com em /dashboard/password com a senha atual temporary
    Quando a pessoa envia a senha atual temporary, a senha nova Str0ng!pass e a mesma confirmação
    Então o PATCH /me/password responde 204
    E o endereço é /dashboard/projects

  @009-19
  Esquema do Cenário: Senha fora das regras não é enviada
    Dado novo@example.com em /dashboard/password
    Quando a pessoa envia a senha nova <senha> com a mesma confirmação
    Então nenhum PATCH /me/password é enviado
    E a tela aponta a regra "<regra>"

    Exemplos:
      | senha       | regra                 |
      | Ab1!        | 8 caracteres ou mais  |
      | str0ng!pass | uma letra maiúscula   |
      | STR0NG!PASS | uma letra minúscula   |
      | Strong!pass | um número             |
      | Str0ngpass  | um caractere especial |

  @009-20
  Cenário: Confirmação diferente não é enviada
    Dado novo@example.com em /dashboard/password
    Quando a pessoa envia a senha nova Str0ng!pass e a confirmação Str0ng!pasz
    Então nenhum PATCH /me/password é enviado
    E a tela mostra "A confirmação não confere com a senha nova."

  @009-21
  Cenário: Senha atual incorreta mostra o erro
    Dado novo@example.com em /dashboard/password com a senha atual temporary
    Quando a pessoa envia a senha atual errada e a senha nova Str0ng!pass
    Então o PATCH /me/password responde 400
    E a tela mostra "A senha atual está incorreta."
    E o endereço continua /dashboard/password

  @009-22
  Cenário: Senha nova igual à atual mostra o erro
    Dado uma conta em /dashboard/password com a senha atual Str0ng!pass
    Quando a pessoa envia a senha atual Str0ng!pass e a senha nova Str0ng!pass
    Então o PATCH /me/password responde 400
    E a tela mostra "A senha nova precisa ser diferente da atual."

  @009-23
  Cenário: Troca exigida durante o uso leva à troca de senha
    Dado member@example.com na página da flag checkout_v2
    E um admin exigiu a troca de senha de member@example.com
    Quando a pessoa desliga a flag checkout_v2
    Então a API responde 403 com password change required
    E o endereço é /dashboard/password

  @009-24
  Cenário: Falha ao carregar o painel permite tentar de novo
    Dado o navegador com a sessão de admin@example.com
    E GET /me responde 500 uma vez
    Quando a pessoa abre /dashboard/projects e usa Tentar de novo
    Então a primeira tentativa mostra "Não foi possível carregar o painel."
    E a segunda tentativa mostra os projects

  # Tela: projects e flags

  @009-25
  Cenário: Escolher um project lista as flags dele
    Dado a flag checkout_v2 no project checkout com active true e percent 10
    E a flag invoice no project billing com active false
    E admin@example.com em /dashboard/projects
    Quando a pessoa abre o project checkout
    Então o endereço é /dashboard/flags/checkout
    E a lista mostra checkout_v2 ligada com 10%
    E a lista não mostra invoice

  @009-26
  Cenário: O painel abre na tela de projects
    Dado que o project checkout tem 3 flags ligadas e 1 desligada
    Quando admin@example.com abre /dashboard/
    Então o endereço é /dashboard/projects
    E o cartão de checkout mostra "3 de 4 flags ligadas"

  @009-27
  Cenário: A busca filtra as flags pelo nome
    Dado as flags checkout_v2 e banner_home no project checkout
    E admin@example.com na página do project checkout
    Quando a pessoa busca por CHECK
    Então a lista mostra checkout_v2
    E a lista não mostra banner_home
    E nenhuma requisição nova é enviada

  @009-28
  Cenário: Project novo passa a existir na primeira flag
    Dado que o project payments não tem flags
    E admin@example.com em /dashboard/projects/new
    Quando a pessoa informa o project payments, a flag pix ligada e cria o project
    Então o PATCH /featureflag/payments sai sem id e sem version
    E o endereço é /dashboard/flags/payments
    E a barra lateral mostra payments
    E a lista de flags mostra pix ligada

  @009-29
  Cenário: Nome de project inválido é recusado
    Dado admin@example.com em /dashboard/projects/new
    Quando a pessoa informa o project "Meu Project" e cria o project
    Então a tela mostra "Use letras minúsculas, números e hífen, até 64 caracteres."
    E nenhuma requisição é enviada

  @009-30
  Cenário: Member vê o project liberado que ainda não tem flag
    Dado que o project checkout não tem flags
    Quando member@example.com abre /dashboard/projects
    Então a tela mostra o cartão de checkout com "Sem flags ainda"

  @009-31
  Cenário: Project sem acesso mostra o aviso
    Dado member@example.com sem o project billing liberado
    Quando a pessoa abre /dashboard/flags/billing
    Então a API responde 403 com no access to this project
    E a tela mostra "Você não tem acesso a este project."

  @009-32
  Cenário: Criar flag com percentual e sessões
    Dado admin@example.com na página do project checkout
    Quando a pessoa cria checkout_v3 ligada, com percentual 25 e sessões "ana, bia, , ana"
    Então o PATCH /featureflag/checkout sai com active true, percent 25 e session_id ana e bia
    E a lista mostra checkout_v3 ligada com 25% e 2 sessões

  @009-33
  Esquema do Cenário: Percentual fora do intervalo não é enviado
    Dado admin@example.com criando a flag checkout_v3 no project checkout
    Quando a pessoa salva com percentual <percentual>
    Então nenhum PATCH é enviado
    E a tela mostra "Informe um percentual entre 0 e 100."

    Exemplos:
      | percentual |
      | -1         |
      | 101        |

  @009-34
  Cenário: Editar flag envia o id e a version lidos
    Dado a flag checkout_v2 no project checkout com active true, percent 10, sessão ana e version 1
    E admin@example.com com a edição de checkout_v2 aberta
    Quando a pessoa muda o percentual para 50 e salva
    Então o formulário tinha percentual 10 e sessão ana ao abrir
    E o PATCH /featureflag/checkout sai com o id lido, version 1, percent 50 e session_id ana
    E a página da flag mostra o percentual 50%

  @009-35
  Cenário: Desligar na página da flag mantém a estratégia
    Dado a flag checkout_v2 no project checkout com active true, percent 10, sessão ana e version 1
    E admin@example.com na página da flag checkout_v2
    Quando a pessoa desliga checkout_v2 pelo interruptor
    Então o PATCH /featureflag/checkout sai com o id lido, version 1, active false, percent 10 e session_id ana
    E a página da flag mostra desligada

  @009-36
  Cenário: Conflito na edição mantém o que foi digitado e mostra o valor atual
    Dado admin@example.com com a edição de checkout_v2 aberta na version 1
    E outra pessoa gravou checkout_v2 com active false, percent 20 e version 2
    Quando a pessoa salva com active true e as sessões ana, bia e caio
    Então o PATCH responde 409
    E a página da flag mostra desligada
    E o formulário continua com active true e as sessões ana, bia e caio
    E a mensagem mostra desligada, 20% e versão 2
    E salvar de novo envia version 2

  @009-37
  Cenário: Conflito ao desligar mostra o valor atual
    Dado admin@example.com na página da flag checkout_v2, ligada na version 1
    E outra pessoa gravou checkout_v2 com percent 20 e version 2
    Quando a pessoa desliga checkout_v2 pelo interruptor
    Então o PATCH responde 409
    E a tela mostra "Outra pessoa alterou esta flag. A tela mostra o valor atual."
    E a página da flag mostra ligada, com percentual 20%

  @009-38
  Cenário: Editar flag apagada por outra pessoa mostra o aviso
    Dado admin@example.com com a edição de checkout_v2 aberta na version 1
    E outra pessoa apagou checkout_v2
    Quando a pessoa salva
    Então o PATCH responde 404
    E a tela mostra "Outra pessoa apagou esta flag."
    E a página mostra "Esta flag não existe neste project."
    E o formulário continua com o que foi digitado

  @009-39
  Cenário: Criar flag com nome repetido não altera a existente
    Dado a flag checkout_v2 no project checkout com active true e version 1
    E admin@example.com na página do project checkout
    Quando a pessoa cria uma flag checkout_v2 desligada
    Então o PATCH responde 409
    E a tela mostra "Já existe uma flag com esse nome neste project."
    E checkout_v2 continua ligada na version 1

  @009-40
  Cenário: Nome de flag inválido não é enviado
    Dado admin@example.com na página do project checkout
    Quando a pessoa cria a flag "novo checkout"
    Então nenhum PATCH é enviado
    E a tela mostra "Use letras, números, hífen e sublinhado."

  @009-41
  Cenário: Apagar flag depois da confirmação
    Dado a flag checkout_v2 no project checkout com version 1
    E admin@example.com na página da flag checkout_v2
    Quando a pessoa apaga checkout_v2 e confirma
    Então o DELETE /featureflag/checkout/checkout_v2 sai com o id lido e version 1
    E o endereço é /dashboard/flags/checkout
    E a lista não mostra checkout_v2

  @009-42
  Cenário: Cancelar a confirmação não apaga
    Dado a flag checkout_v2 no project checkout
    E admin@example.com na página da flag checkout_v2
    Quando a pessoa pede para apagar checkout_v2 e cancela
    Então nenhum DELETE é enviado
    E a página da flag continua aberta

  @009-43
  Cenário: Conflito ao apagar mantém a flag
    Dado admin@example.com na página da flag checkout_v2, ligada na version 1
    E outra pessoa gravou checkout_v2 com active false e version 2
    Quando a pessoa apaga checkout_v2 e confirma
    Então o DELETE responde 409
    E a tela mostra "Outra pessoa alterou esta flag. A tela mostra o valor atual."
    E a página da flag mostra desligada

  # Tela: usuários

  @009-44
  Cenário: Admin lista os usuários
    Dado admin@example.com no painel
    Quando a pessoa abre Usuários
    Então o endereço é /dashboard/users
    E a lista mostra admin@example.com como admin de todos os projects
    E a lista mostra member@example.com como member do project checkout

  @009-45
  Cenário: Admin cria um member com project liberado
    Dado admin@example.com em /dashboard/users
    Quando a pessoa cria bia@example.com com a senha temporária temporary, papel member e o project checkout
    Então o POST /users sai com role member e projects checkout
    E a lista mostra bia@example.com com a troca de senha pendente

  @009-46
  Cenário: Email repetido mostra o erro
    Dado admin@example.com em /dashboard/users
    Quando a pessoa cria um usuário com o email member@example.com
    Então o POST /users responde 409
    E a tela mostra "Já existe um usuário com este email."

  @009-47
  Cenário: Editar o acesso preserva project sem flag
    Dado member@example.com com os projects checkout e payments liberados
    E que o project payments não tem flags
    E admin@example.com com a edição de member@example.com aberta
    Quando a pessoa libera também o project billing e salva
    Então o PATCH /users/member@example.com sai com billing, checkout e payments

  @009-48
  Cenário: Admin exige a troca de senha de um usuário
    Dado admin@example.com em /dashboard/users
    Quando a pessoa exige a troca de senha de member@example.com
    Então o POST /users/member@example.com/require-password-change responde 204
    E a lista mostra member@example.com com a troca de senha pendente

  @009-49
  Cenário: Admin remove um usuário
    Dado admin@example.com em /dashboard/users
    Quando a pessoa remove member@example.com e confirma
    Então o DELETE /users/member@example.com responde 204
    E a lista não mostra member@example.com

  @009-50
  Esquema do Cenário: O último administrador não pode ser removido
    Dado que admin@example.com é o único admin
    E admin@example.com em /dashboard/users
    Quando a pessoa <ação> admin@example.com
    Então a API responde 409
    E a tela mostra "O último administrador não pode ser removido nem virar member."

    Exemplos:
      | ação                      |
      | remove                    |
      | muda para member a conta  |

  @009-51
  Cenário: Member não acessa os usuários
    Dado member@example.com no painel
    Quando a pessoa abre /dashboard/users
    Então o menu não mostra Usuários
    E a tela mostra "Só administradores acessam esta página."

  # Tela: aparência e endereços

  @009-52
  Cenário: O tema escolhido continua depois de recarregar
    Dado o sistema da pessoa no tema claro
    E admin@example.com no painel
    Quando a pessoa troca o tema e recarrega a página
    Então a tela abre no tema escuro

  @009-53
  Cenário: A tela aberta sob /v1 vai para o endereço certo
    Quando a pessoa abre /v1/dashboard/
    Então o navegador vai para /dashboard/

  @009-54
  Cenário: Alterar usuário já removido atualiza a lista
    Dado admin@example.com com a edição de member@example.com aberta
    E outro admin removeu member@example.com
    Quando a pessoa salva
    Então o PATCH /users/member@example.com responde 404
    E a tela mostra "Este usuário não existe mais. A lista foi atualizada."
    E a lista não mostra member@example.com

  @009-55
  Cenário: Endereço desconhecido mostra página não encontrada
    Dado admin@example.com no painel
    Quando a pessoa abre /dashboard/nada-aqui
    Então a tela mostra "Página não encontrada"
    E a tela tem um link para /dashboard/projects

  @009-56
  Cenário: Falha ao salvar mantém o formulário
    Dado admin@example.com com a edição de checkout_v2 aberta
    E o PATCH /featureflag/checkout responde 500
    Quando a pessoa muda o percentual para 50 e salva
    Então a tela mostra "Não foi possível concluir. Tente de novo."
    E o formulário continua aberto com percentual 50

  # Tela: página da flag e métricas

  @009-57
  Cenário: Clicar na linha da lista abre a página da flag
    Dado a flag checkout_v2 no project checkout com active true e percent 10
    E admin@example.com na página do project checkout
    Quando a pessoa clica na linha de checkout_v2
    Então o endereço é /dashboard/flags/checkout/checkout_v2
    E a página mostra o interruptor, Editar, Apagar e as abas Visão geral e Métricas
    E a lista não tem interruptor nem botão de edição

  @009-58
  Esquema do Cenário: A visão geral diz quem recebe a feature
    Dado a flag checkout_v2 com active <active>, percent <percent> e sessões <sessões>
    Quando a pessoa abre /dashboard/flags/checkout/checkout_v2
    Então a página mostra "<texto>"

    Exemplos:
      | active | percent | sessões | texto                                               |
      | false  | 10      | nenhuma | Ninguém. A flag está desligada.                     |
      | true   | 0       | nenhuma | Todos.                                              |
      | true   | 10      | nenhuma | Cerca de 10% dos usuários, sempre os mesmos.        |
      | true   | 10      | ana     | Só as sessões da lista. O percentual não é usado.   |

  @009-59
  Cenário: Endereço de flag que não existe mostra o aviso
    Dado que o project checkout não tem a flag nada
    Quando admin@example.com abre /dashboard/flags/checkout/nada
    Então a página mostra "Esta flag não existe neste project."
    E a página tem um link para /dashboard/flags/checkout

  @009-60
  Cenário: A aba Métricas mostra as leituras das últimas 24 horas
    Dado que a flag checkout_v2 teve 30 leituras ligadas e 70 desligadas nas últimas 24 horas
    Quando a pessoa abre a aba Métricas de checkout_v2
    Então o endereço é /dashboard/flags/checkout/checkout_v2/metrics
    E a página mostra exposição de 30%, 100 leituras, 30 ligada e 70 desligada
    E a tabela mostra só os intervalos com leitura, do mais novo para o mais antigo

  @009-61
  Esquema do Cenário: Trocar o período consulta a janela certa
    Dado admin@example.com na aba Métricas de checkout_v2
    Quando a pessoa escolhe <período>
    Então o GET /featureflag/checkout/metrics/checkout_v2 sai com step <step>
    E a janela pedida tem <intervalos> intervalos e no máximo 48 horas

    Exemplos:
      | período          | step | intervalos |
      | Última hora      | 5m   | 12         |
      | Últimas 48 horas | 1h   | 48         |

  @009-62
  Cenário: Flag sem leitura mostra o período vazio
    Dado que a flag checkout_v2 não teve leitura nas últimas 24 horas
    Quando a pessoa abre a aba Métricas de checkout_v2
    Então a página mostra "Nenhuma leitura neste período."

  @009-63
  Cenário: Métricas desligadas no servidor mostram como ligar
    Dado que a API responde 404 com metrics_disabled
    Quando a pessoa abre a aba Métricas de checkout_v2
    Então a página diz que as métricas estão desligadas e cita METRICS_STORE=mongodb
    E o interruptor e o botão Editar continuam disponíveis

  @009-64
  Cenário: Banco de métricas fora do ar permite tentar de novo
    Dado que a API responde 503 uma vez às métricas de checkout_v2
    Quando a pessoa abre a aba Métricas e usa Atualizar
    Então a primeira tentativa mostra "O banco de métricas não respondeu. Tente de novo."
    E a segunda tentativa mostra as leituras

  # Tela: projects

  @009-66
  Cenário: Project que já existe não é criado de novo
    Dado o project checkout com flags
    E admin@example.com em /dashboard/projects/new
    Quando a pessoa informa o project checkout e a flag pix e cria o project
    Então nenhuma requisição é enviada
    E a tela mostra "Já existe um project com esse nome."

  @009-67
  Cenário: Member não cria project
    Dado member@example.com com o project checkout liberado
    Quando a pessoa abre /dashboard/projects/new
    Então a tela mostra "Só administradores acessam esta página."
    E /dashboard/projects não mostra Novo project

  @009-68
  Cenário: Falha nas flags de um project não derruba os demais
    Dado os projects checkout e billing com flags
    E que GET /featureflag/billing/all responde 500
    Quando admin@example.com abre /dashboard/projects
    Então o cartão de billing mostra "Não foi possível carregar as flags."
    E o cartão de checkout mostra quantas flags estão ligadas

  @009-69
  Cenário: Painel sem projects orienta o primeiro passo
    Dado que nenhum project existe
    Quando admin@example.com abre /dashboard/projects
    Então a tela mostra "Crie o primeiro project" e o link Novo project

  @009-70
  Cenário: O filtro separa as flags ligadas e desligadas
    Dado as flags checkout_v2 ligada e banner_home desligada no project checkout
    E admin@example.com na página do project checkout
    Quando a pessoa escolhe Desligadas
    Então a lista mostra banner_home
    E a lista não mostra checkout_v2
    E nenhuma requisição nova é enviada

  # Servidor: rota da flag

  @009-65
  Cenário: Recarregar a página de uma flag com ponto no nome devolve a tela
    Dado o servidor com a tela gerada
    Quando o cliente envia GET /dashboard/flags/checkout/checkout.v2
    Então a resposta é 200
    E o body é o index.html da tela
