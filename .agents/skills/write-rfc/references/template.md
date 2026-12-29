# Modelo da RFC

A RFC vive em `docs/rfc/NNN-titulo-em-kebab.md`. Título em português, minúsculas, sem acento. O próximo número é o maior `NNN` de `docs/rfc/` mais 1, com três dígitos.

A RFC decide o desenho e o tradeoff. A spec traduz a RFC decidida em arquivos, rotas e cenários. A RFC não cita arquivo, função nem assinatura.

O visualizador renderiza Mermaid 10.2.3. Em diagrama de sequência, a mensagem não leva `;`.

## Cabeçalho

```markdown
# RFC NNN — Título

- **Status:** Rascunho | Decidida
- **Autor:** <nome>
- **Data:** AAAA-MM-DD
- **Issue:** <url ou número>
- **Specs relacionadas:** nenhuma
```

`Rascunho` enquanto houver pergunta que muda abordagem, contrato de alto nível, objetivo ou não-objetivo. `Decidida` só quando a solução escolhida estiver escrita e não restar pergunta aberta.

## Seções

```markdown
## 1. Contexto
## 2. Objetivo
## 3. Não-objetivo
## 4. Tradeoffs
## 5. Solução escolhida
## 6. Como
## 7. Débitos aceitos
## 8. Questões em aberto
```

### 1. Contexto

O comportamento atual e o problema da issue. Evidência concreta quando existir.

### 2. Objetivo

Objetivos verificáveis.

### 3. Não-objetivo

O que esta entrega não resolve, inclusive a leitura errada mais provável.

### 4. Tradeoffs

Pelo menos duas abordagens. Cada uma diz o que ganha, o que perde e o que exige da stack atual. Feche com uma comparação direta.

### 5. Solução escolhida

A abordagem escolhida, a data, quem decidiu e o motivo. Riscos aceitos ficam explícitos.

### 6. Como

O desenho em alto nível: peças, ordem das chamadas e contrato observável. Abra com diagrama. A prosa guarda só o que o diagrama não mostra, como rota, default e JSON. Decisão respondida pelo usuário entra nesta seção.

### 7. Débitos aceitos

O que esta versão não faz, o risco aceito e como isso será visto.

### 8. Questões em aberto

Lista numerada. Some quando a resposta entrar nas seções 5 e 6. A RFC só fica `Decidida` com esta seção vazia.

Quando a RFC fecha, remova qualquer seção de atividades ou de perguntas que já tenha sido absorvida pelo Como.
