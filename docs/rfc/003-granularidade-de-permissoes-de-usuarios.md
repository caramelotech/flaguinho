# RFC 003 — Granularidade de permissões de usuários

- **Status:** Decidida
- **Autor:** IsaacDSC
- **Data:** 2026-12-31
- **Issue:** https://github.com/caramelotech/flaguinho/issues/20
- **Specs relacionadas:** nenhuma

O número 003 evita colidir com a RFC 002, que já existe na branch da issue 9 e ainda não está em `main`.

## 1. Contexto

A issue 20 pede a tela de usuários e permissões no backoffice e deixa pendente o papel só de leitura. A tela de usuários já existe no painel: um admin cria conta, escolhe um papel para a conta inteira e libera projects. O que falta é a granularidade.

Hoje há dois papéis humanos:

- `admin` vê todos os projects, escreve flag em qualquer project, escreve no Content Hub e gerencia usuários.
- `member` entra só nos projects liberados. Nesses projects ele lê e também escreve: cria, altera estratégia, liga, desliga e apaga flag. Ele não gerencia usuários e não escreve no Content Hub. Qualquer login válido lê o Content Hub.

A lista de projects fica na conta. O admin ignora essa lista. Conta antiga sem papel é tratada como admin. O sistema recusa remover ou rebaixar o último admin. O primeiro boot cria o admin a partir da variável de usuários iniciais, e essa conta troca a senha no primeiro acesso.

Um project passa a existir quando ganha a primeira flag. O Content Hub não tem project. Os tokens de máquina são globais: o token de serviço escreve qualquer project e o Content Hub, e o token do SDK lê qualquer project e o Content Hub. O SDK já é só leitura. Exemplos, Bruno e o teste de carga usam esses dois tokens globais.

O pedido desta entrega troca o par `admin`/`member` por quatro papéis: viewer, writer, admin e owner.

## 2. Objetivo

- Dar a cada pessoa um papel por project, para a mesma conta poder ver um project e escrever em outro.
- Impedir que viewer crie, altere, ligue, desligue ou apague flag.
- Limitar o writer a criar flag, ativar e desativar. Na criação, o writer pode mandar a estratégia. Depois disso, não edita estratégia e não apaga.
- Deixar o admin, no project em que é admin, editar estratégia, apagar flag, criar, ativar, desativar e gerenciar viewer e writer.
- Deixar o owner alcançar todos os projects, editar estratégia, apagar flag, escrever no Content Hub, cadastrar admin e outro owner, e apagar conta.
- Separar backoffice e SDK. O SDK continua só leitura.
- Autenticar o SDK pelo segredo do project, guardado no ambiente.
- Autenticar o backoffice pelo login, com papel e vínculo lidos no banco de usuários.
- Trocar os tokens globais de feature flag por um segredo de leitura e um de escrita em cada project, os dois em variável de ambiente.
- Deixar a leitura de máquina do Content Hub aceitar qualquer segredo de leitura de project, e a escrita do Content Hub só no login do owner.
- Migrar `admin` para owner e `member` para writer nos projects que a conta já tinha. A subida desta versão regrava essas contas antes de atender pedido, e o comando de seed continua disponível para repetir.
- Mostrar no painel só as ações que o papel da sessão permite naquele project.

## 3. Não-objetivo

- Cadastro próprio de project, com criar, descrever e apagar. O project continua nascendo na primeira flag.
- Content Hub com project.
- Encerrar a sessão no servidor ao remover um usuário.
- Aprovação de mudança em produção.
- Rotação de segredo sem downtime. Trocar o segredo em variável de ambiente exige redeploy.
- Guardar o token de project no banco. O segredo do SDK fica no ambiente.
- Escrita de Content Hub por token de máquina.
- Misturar a auth do SDK com a auth do backoffice. São dois caminhos: o SDK lê o ambiente, e o painel lê o usuário no banco.

## 4. Tradeoffs

- Papel na conta, com uma lista de projects. Ganha simplicidade e reaproveita o cadastro atual. Perde o caso de ver um project e escrever em outro.
- Papel por project. Escolhido. Ganha essa combinação. Exige gravar o papel junto de cada project da conta, e o painel deixa de ter um único papel por usuário.

- Token de máquina global. Mantém SDK, Bruno e exemplos. Um token vazado lê ou escreve todos os projects. Sai nesta entrega para feature flag.
- Segredo por project no ambiente, um de leitura e um de escrita. Escolhido. O SDK de um project não lê outro, e a automação de um project não escreve outro. Criar project ou trocar segredo exige redeploy. SDK, Bruno, exemplos e teste de carga precisam do segredo do project no mesmo corte, porque o token global de feature flag deixa de valer.
- Segredo por project no banco, com hash. O painel emitiria sem redeploy. Foi recusado: o segredo fica no ambiente.

- Manter o token global junto do segredo por project. Evita quebrar cliente no mesmo dia. Foi recusado: nesta entrega só o segredo do project autentica a máquina de feature flag.

- Deixar a escrita de Content Hub no token de serviço. Mantém a automação atual. Foi recusado: no Content Hub só o login do owner escreve.

- Leitura de máquina do Content Hub com o token global do SDK. Mantém o cliente atual. Foi recusado: o token global de feature flag sai.
- Segredo próprio do Content Hub no ambiente. Separava o Content Hub dos projects. Foi recusado: Content Hub e feature flag usam a mesma regra de segredo.
- Qualquer segredo de leitura de project lê o Content Hub. Escolhido. Não cria variável nova. O risco aceito é um segredo de project vazado também ler o Content Hub.

## 5. Solução escolhida

Em 2026-12-31, IsaacDSC escolheu papel por project, escrita de flag separada por papel, e segredo de máquina por project no ambiente.

- O papel é por project. A mesma pessoa pode ser viewer num project e writer em outro.
- O writer cria flag, ativa e desativa. Na criação, pode mandar a estratégia. Não edita estratégia depois e não apaga.
- O admin, no project em que é admin, faz a escrita completa da flag: cria, edita estratégia, ativa, desativa e apaga. Também gerencia viewer e writer desse project.
- O owner faz essa escrita em qualquer project.
- Só o owner escreve no Content Hub, e só por login. Token de máquina não escreve Content Hub.
- O SDK autentica com segredo do ambiente, por project. O backoffice autentica com login, e o papel vem do banco de usuários. O desenho mostra MongoDB; o arquivo JSON continua sendo o outro armazenamento já existente de usuários.
- A leitura de máquina do Content Hub aceita qualquer segredo de leitura de project. A escrita de máquina do Content Hub continua fechada.
- Na subida, se ainda houver conta `admin`, `member` ou sem papel, o servidor regrava essas contas antes de atender pedido. O comando de seed continua disponível e pode rodar de novo sem alterar conta já migrada.
- Viewer, writer, admin e owner leem a métrica dos projects em que podem ler flag.
- O admin de um project concede só viewer e writer nesse project. Admin e owner ficam com o owner.
- O admin de um project também cria a conta, ao conceder viewer ou writer nesse project. O owner cria qualquer conta.
- O owner vê todas as contas. O admin vê só quem tem vínculo com os projects em que é admin.
- Só o owner força a troca de senha de outra conta e só o owner apaga a conta.
- O owner pode cadastrar outro owner.
- O admin não remove a conta. Só tira o vínculo daquela pessoa com o project dele.
- Quem já é writer ou admin em algum project, e o owner, pode criar a primeira flag de um project novo. Quem cria vira admin desse project. Viewer e conta sem vínculo não abrem project.
- O sistema recusa remover ou rebaixar o último owner.
- O primeiro boot continua criando o owner pela variável de usuários iniciais. Essa conta troca a senha no primeiro acesso.
- Cada project tem um segredo de leitura do SDK e um segredo de escrita da automação, os dois em variável de ambiente.
- O segredo de escrita lê e escreve as flags daquele project. O segredo de leitura só lê.
- Os tokens globais de feature flag deixam de valer nesta entrega.
- O SDK continua só leitura, separado do backoffice.
- Conta `admin` vira owner. Conta `member` vira writer em cada project que já tinha. Ninguém vira viewer na migração. Conta antiga sem papel segue o mesmo destino do admin e vira owner.
- Aprovação de mudança em produção fica fora.

Riscos aceitos: uma escrita válida entra sem segunda aprovação, o segredo de um project novo só vale depois do redeploy, e cliente que ainda mandar o token global de feature flag deixa de autenticar.

## 6. Como

```mermaid
flowchart LR
    sdk[SDK] --> authSdk[Auth do SDK]
    authSdk --> env[Ambiente por project]
    authSdk --> ffSdk[Feature flag]
    authSdk --> hubSdk[Content Hub]
    painel[Frontend backoffice] --> authPainel[Auth do backoffice]
    authPainel --> banco[Banco de usuários]
    authPainel --> ffPainel[Feature flag]
    authPainel --> hubPainel[Content Hub]
```

```mermaid
flowchart TD
    login[Login humano] --> papel{Papel neste project}
    papel -->|viewer| ler[Lê flag, métrica e histórico]
    papel -->|writer| writer[Lê e cria flag, ativa e desativa]
    papel -->|admin| admin[Escrita completa da flag e gere viewer e writer]
    papel -->|owner| owner[Tudo do admin, em todos os projects]
    owner --> hub[Escreve Content Hub]
    owner --> contas[Cria e apaga conta, concede admin e owner]
```

```mermaid
sequenceDiagram
    participant SDK
    participant API
    participant Auto as Automacao
    SDK->>API: lê flags do project com o segredo de leitura
    API-->>SDK: flags daquele project
    SDK->>API: lê flags de outro project com o mesmo segredo
    API-->>SDK: recusa
    Auto->>API: altera flag com o segredo de escrita do project
    API-->>Auto: grava
    Auto->>API: altera Content Hub com segredo de máquina
    API-->>Auto: recusa
```

```mermaid
flowchart LR
    env[Ambiente] --> leitura[Segredo de leitura do project]
    env --> escrita[Segredo de escrita do project]
    leitura --> flags[Leitura de feature flag e métrica]
    leitura --> hub[Leitura de máquina do Content Hub]
    escrita --> escritaFlag[Leitura e escrita de feature flag]
    banco[Banco de usuários] --> painel[Login do backoffice]
```

Contrato que o diagrama não mostra:

- Viewer lê flag, métrica e histórico do project em que é viewer. Não escreve.
- Writer lê o mesmo e, nesse project, cria flag, ativa e desativa. A criação pode trazer estratégia. Pedido posterior que altere estratégia, ou que apague flag, é recusado.
- Admin de um project faz a escrita completa da flag, cria conta ao conceder viewer ou writer desse project, e remove só o vínculo com esse project. Não concede admin, não força troca de senha e não apaga conta.
- Owner faz isso em todos os projects, vê todas as contas, escreve no Content Hub, concede admin, cadastra outro owner, força troca de senha e apaga conta. Não apaga nem rebaixa o último owner.
- A sessão passa a informar o papel de cada project. Owner não depende dessa lista.
- Leitura humana do Content Hub continua aberta a qualquer login válido. A escrita fica só com o login do owner.
- Quem lê o project lê a métrica desse project.
- A primeira flag de um project novo pode ser criada por quem já é writer ou admin em algum project, e pelo owner. Essa pessoa passa a ser admin do project novo.
- Na migração, cada project da lista do `member` vira um vínculo de writer. O `admin` e a conta antiga sem papel viram owner. A subida faz essa troca antes de atender pedido, quando ainda existe conta no formato antigo. O comando de seed faz a mesma troca.
- O boot inicial cria o owner e exige a troca de senha no primeiro acesso.
- O ambiente guarda, para cada project, um segredo de leitura e um de escrita. O nome e o formato exatos ficam para a spec.
- O SDK autentica no middleware próprio, com o segredo do project lido do ambiente. Esse caminho não consulta o banco de usuários.
- O backoffice autentica no middleware próprio, com a sessão de login. Papel e projects vêm do banco de usuários.
- A máquina de um feature flag autentica com o segredo daquele project. O segredo de leitura só lê flag e métrica. O segredo de escrita lê e escreve aquele project. O token global não autentica feature flag.
- A máquina lê o Content Hub com qualquer segredo de leitura de project. A máquina não escreve Content Hub.
- Gestão de usuário continua só por login. Segredo de máquina não cria conta nem troca papel.
- O painel esconde criar, editar estratégia, apagar e gerenciar usuário quando o papel daquele project não permite. A API recusa do mesmo jeito se a tela for contornada.

## 7. Débitos aceitos

- Aprovação de mudança em produção fica para depois. O risco aceito é uma escrita válida entrar sem segunda pessoa. Isso continua visível na issue 20.
- Segredo por project em variável de ambiente. Criar project novo, ou trocar o segredo, exige redeploy. Até o redeploy, a máquina daquele project não autentica. O painel não emite esse segredo. O acompanhamento é o redeploy fazer parte do nascimento do project, e o teste de máquina falhar enquanto o segredo não estiver no ambiente.
- O corte dos tokens globais de feature flag quebra SDK, Bruno, exemplos e teste de carga que ainda mandarem o token antigo. A entrega atualiza esses clientes junto. O teste de autenticação cobre a recusa do token global na leitura e na escrita de feature flag.
- O SDK do Content Hub deixa o token global e passa a usar um segredo de leitura de project. Cliente que ainda mandar o token antigo deixa de ler o Content Hub. A entrega atualiza esse cliente junto.
- Um segredo de leitura de project também lê o Content Hub inteiro. O acompanhamento é o mesmo teste de auth do SDK: o segredo de um project não lê flag de outro, e a escrita de máquina do Content Hub continua recusada.
- Se a regravação da subida falhar, o servidor não sobe. O risco aceito é a conta antiga ficar no formato novo e o rollback exigir devolver `role` e `projects`. O acompanhamento é o teste da subida com conta antiga e o teste do comando de seed.

## 8. Questões em aberto

