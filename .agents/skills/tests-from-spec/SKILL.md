---
name: tests-from-spec
description: Gera testes do Flaguinho a partir do BDD .feature da spec em docs/specs, em Go para servidor e SDK e em Vitest para o painel, um caso por cenário, no padrão de teste que o repositório já usa. Use quando o usuário pedir para gerar testes da spec, testes a partir do BDD, ou rodar /spec-tests ou /tests-from-spec.
argument-hint: número ou caminho da spec
when-to-use: gerar testes da spec, testes do BDD, testes a partir da spec, /spec-tests
---

# Gerar testes a partir do BDD

Siga `.agents/skills/tdd/SKILL.md`.

No fluxo atual, os testes nascem antes do código e devem falhar. `/spec-tests` é o mesmo passo de `/tdd`.

Pedido: `$ARGUMENTS`
