---
title: Saindo do Next.js depois do React2Shell
description: O que foram a CVE-2025-55182 e a CVE-2025-29927, e em quais partes do desenho da Trilha elas não têm equivalente — cada afirmação com o teste ou o arquivo que a mostra.
---

Duas vulnerabilidades do ecossistema Next.js mudaram o jeito de ler uma migração. Esta página
diz o que cada uma foi, com os textos dos próprios fornecedores, e depois o que o código da
Trilha mostra sobre a mesma *classe* de falha. Não é um veredito de que a Trilha não tem
vulnerabilidades: o relato vai para o
[`SECURITY.md`](https://github.com/emersonjoe/trilha/blob/main/docs/pt-BR/SECURITY.md) e o
[modelo de ameaças](https://github.com/emersonjoe/trilha/blob/main/docs/pt-BR/SECURITY-MODEL.md)
lista o que está em aberto. Nenhuma medição ou contagem é comparada com outro projeto.

## React2Shell, CVE-2025-55182

O time do React descreve uma execução remota de código sem autenticação nos React Server
Components: uma requisição HTTP montada para um endpoint de Server Function é desserializada
pelo React e o atacante executa código no servidor. O React diz que apps ficavam expostos mesmo
sem definir Server Functions, desde que suportassem Server Components; atingiu o
`react-server-dom-webpack`, `-parcel` e `-turbopack` 19.0 a 19.2.0 e os frameworks que os
embutiam, entre eles o Next.js. Fonte: o
[comunicado](https://react.dev/blog/2025/12/03/critical-security-vulnerability-in-react-server-components)
do time do React, 3 de dezembro de 2025.

A classe é: *o servidor reconstrói objetos estruturados e chama código a partir de um formato
de payload do próprio framework, enviado pelo cliente*. O que o código da Trilha mostra:

- Uma página da Trilha é uma função Go que devolve `h.Node`. Não existe formato de payload de
  Server Component nem endpoint que receba um; a "Server Action" é um `POST` comum ao lado da
  página (veja [Do Next.js para a Trilha](/pt/receitas/do-next)).
- O que o cliente envia é lido pelo `c.Bind` **numa struct que o handler declarou**, campo a
  campo, por nome (`bind.go`). O payload não nomeia tipo nem função para construir ou chamar.
- Nenhum arquivo distribuído do módulo principal importa `encoding/gob`, `plugin` ou `unsafe`;
  o teste `TestNoPayloadDrivenDeserializationPackages` (`deps_test.go`) falha se um importar.
- O runtime não tem dependências fora da biblioteca padrão do Go (`TestNoExternalDeps`), então
  não há pacote RSC embutido para ficar uma versão atrasado.

Uma ilha React (`c.Island`) roda no navegador. O servidor entrega as props como dados; o
processo Go não renderiza React.

## O desvio do middleware do Next.js, CVE-2025-29927

O Next.js usava um cabeçalho interno e não documentado, `x-middleware-subrequest`, para detectar
recursão e pular o Middleware, então uma requisição com ele podia evitar as verificações do
Middleware, inclusive as de autorização que alguns apps colocavam ali. Foi corrigido na 14.2.25
e na 15.2.3, com backports para 13.5.9 e 12.3.5; o relato foi comunicado em 27 de fevereiro de
2025 e tornou-se público em 21 de março. Fonte: o
[postmortem](https://vercel.com/blog/postmortem-on-next-js-middleware-bypass) da Vercel (o
endereço antigo `nextjs.org/blog/cve-2025-29927` redireciona para ele).

A classe é: *um sinal de controle interno que o cliente também pode enviar*. O que o código da
Trilha mostra:

- A cadeia de middleware de uma rota é presa à rota quando o `trilha_gen.go` a registra
  (`Middlewares` no `Route`) e o `App.run` a executa em toda requisição a ela (`serve.go`). Ela
  não é escolhida por cabeçalho.
- O único modo de "pular o handler", o `App.Probe`, é uma marca no `context` da requisição,
  posta em processo; um cliente HTTP não consegue pôr valor ali (`probe.go`).
- O `TestNoRequestHeaderSkipsTheMiddleware` (`serve_test.go`) envia o cabeçalho do Next.js nas
  duas grafias, o `Trilha-Fragment` e cabeçalhos de encaminhamento forjados a uma rota
  protegida: a guarda responde sempre e o handler nunca roda.

O `Trilha-Fragment` é um cabeçalho de requisição real: pede parte da página em vez dela
inteira. Ele não toca a cadeia de middleware; uma guarda que redireciona responde ao pedido de
fragmento com `204` e `Trilha-Location`, como o teste mostra.

## O que isto não muda

- A autorização do seu domínio continua sendo sua: uma guarda que deixa todos entrarem deixa todos entrarem.
- Os seus handlers ainda podem desserializar ou executar algo de forma insegura, ou chamar uma biblioteca vulnerável.
- Confira o `go.sum` e rode o `govulncheck`; o projeto escrito pelo `trilha new` tem os dois no CI.
