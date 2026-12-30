# language: pt
@spec-012
Funcionalidade: Testes de navegador do painel
  Para quem opera flags
  Quero o login, a edição e o desligamento conferidos no navegador
  Para que o painel funcione contra o servidor real

  @012-01
  Cenário: Login, edição e desligamento de uma flag
    Dado o servidor no ar com o painel gerado e a conta admin@example.com ainda com a senha temporária
    Quando a pessoa entra, troca a senha, cria o project e2e com a flag banner_e2e ligada, edita o percentual para 40 e desliga a flag
    Então o painel mostra 40% e a flag desligada
