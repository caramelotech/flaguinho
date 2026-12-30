# language: pt
@spec-011
Funcionalidade: Content Hub no painel
  Para quem administra o Flaguinho
  Quero operar o Content Hub pela tela
  Para que eu publique JSON sem curl

  Contexto:
    Dado o painel aberto com a conta admin já autenticada
    E o conteúdo homepage_banner ligado

  @011-01
  Cenário: A lista mostra os conteúdos
    Quando a pessoa abre Conteúdos
    Então a tela lista homepage_banner

  @011-02
  Cenário: Admin cria um conteúdo
    Quando a pessoa cria o conteúdo promo_card com pesos que somam 100
    Então a tela abre promo_card

  @011-03
  Cenário: Peso inválido não é enviado
    Dado o formulário de homepage_banner aberto
    Quando a pessoa informa pesos que não somam 100
    Então a tela mostra que os pesos precisam somar 100
    E a API não recebe o PATCH

  @011-04
  Cenário: Member só lê
    Dado o painel aberto com a conta member já autenticada
    Quando a pessoa abre homepage_banner
    Então a tela mostra o valor
    E não mostra Editar, Apagar nem o interruptor

  @011-05
  Cenário: JSON inválido não é enviado
    Dado o formulário de homepage_banner aberto
    Quando a pessoa informa um JSON inválido
    Então a tela mostra que o JSON não é válido
    E o formulário permanece aberto
