# Flaguinho

![Banner animado: a flag checkout_v2 liga e desliga, o código troca de checkout e os gophers levantam as placas OK! e NO!](site/assets/img/flaguinho.gif)

Serviço de feature flags em Go, com SDK. Ligue uma feature, libere para uma parte dos usuários e desligue sem redeploy.

| Serviço | Para que serve | Garantia ([CAP](https://pt.wikipedia.org/wiki/Teorema_CAP)) |
| --- | --- | --- |
| [Feature Flag](https://caramelotech.com.br/flaguinho/feature-flags.html) | Ligar e desligar features, por percentual ou por sessão | Disponibilidade (AP): o SDK responde da memória, mesmo sem rede |
| [Content Hub](https://caramelotech.com.br/flaguinho/content-hub.html) | Servir conteúdo dinâmico em JSON, por peso ou por sessão | Consistência (CP) na API; o SDK usa cache |

## Começar

**1. Suba o servidor**

```sh
git clone https://github.com/caramelotech/flaguinho.git
cd flaguinho
docker-compose up -d
```

O servidor sobe com MongoDB em `http://localhost:3000`. O painel fica em `/dashboard` (login local: `admin@example.com`, senha `admin`).

Para rodar sem clonar o projeto nem subir o MongoDB, use a [imagem do Docker Hub](https://hub.docker.com/r/caramelotech/flaguinho):

```sh
docker run -d --name flaguinho -p 3000:3000 \
  -e SECRET_KEY=secret \
  -e SERVICE_CLIENT_AT=service \
  -e SDK_CLIENT_AT=sdk \
  -v flaguinho_data:/app/data \
  caramelotech/flaguinho:latest
```

Os dados ficam no volume `flaguinho_data`. Para entrar no painel, defina também `ADMIN_USERS`. Em produção, fixe a tag do commit em vez de `latest`.

Sem Docker, use `make run`: os dados ficam em arquivos JSON na pasta `data/`.

**2. Crie uma flag** no project `checkout`

```sh
curl -X PATCH http://localhost:3000/featureflag/checkout \
  -H "Authorization: service" \
  -H "Content-Type: application/json" \
  -d '{"flag_name": "checkout_v2", "active": true}'
```

**3. Use na aplicação**

```sh
go get github.com/caramelotech/flaguinho/sdk
```

```go
ff := featureflag.NewFeatureFlagSDK("http://localhost:3000", "checkout").
	WithToken("sdk")

go ff.Listen(ctx) // busca as flags e as atualiza periodicamente

if ff.GetFeatureFlag("checkout_v2").Val() {
	// checkout novo
}
```

Exemplos completos em [`examples/`](examples/README.md).

## Configuração

O `docker-compose.yml` já define tudo para desenvolvimento. Para rodar fora dele, copie `.env_example` para `.env`. **Em produção, troque os tokens e as senhas de exemplo.**

| Variável | Obrigatória | Descrição |
| --- | --- | --- |
| `SECRET_KEY` | Sim | Assina a sessão de login |
| `SERVICE_CLIENT_AT` | Sim | Token que escreve e administra |
| `SDK_CLIENT_AT` | Sim | Token só de leitura, usado pelo SDK |
| `REPOSITORY_TYPE` | Não | `jsonfile` (padrão) ou `mongodb` |
| `MONGODB_URI`, `MONGODB_NAME` | Com `mongodb` | Conexão e nome do banco |
| `ADMIN_USERS` | Não | Primeiro admin do painel, no formato `email:hash-bcrypt` |
| `PORT` | Não | Porta do servidor (padrão `3000`) |

## Documentação

- [Site com o guia completo](https://caramelotech.com.br/flaguinho/)
- [Arquitetura, operação e quando usar](https://caramelotech.com.br/flaguinho/architecture.html)
- [Specs](docs/specs) com as decisões do projeto
- [Collection do Bruno](.bruno/README.md) para testar a API

## Desenvolvimento

`make help` lista os comandos.

Antes de escrever código, leia o [`AGENTS.md`](AGENTS.md): ele descreve a arquitetura e os padrões do projeto, e vale tanto para pessoas quanto para agentes de IA. Se for criar ou alterar uma rota, veja [como os handlers leem e respondem requisições](AGENTS.md#http-handler-conventions).

## Como contribuir

O [guia de contribuição](https://github.com/caramelotech/.github/blob/main/.github/CONTRIBUTING.md) da Caramelo Tech mostra o caminho do fork ao pull request. Antes de abrir o seu, rode `make ci`, que faz as mesmas validações do CI.

## Licença

[MIT](LICENSE). O gopher do banner é baseado no [Go gopher](https://go.dev/blog/gopher), de Renée French ([CC BY 4.0](https://creativecommons.org/licenses/by/4.0/)).

Um projeto [Caramelo Tech](https://caramelotech.com.br).
