# Modelo de ameaças

> 🇧🇷 Português · [🇺🇸 English](../../SECURITY-MODEL.md)

O [`SECURITY.md`](SECURITY.md) diz como relatar uma vulnerabilidade e o que o framework
garante. Este documento diz **contra o quê** ele se defende, para que uma auditoria consiga
separar escolha deliberada de esquecimento — e para que as lacunas fiquem escritas em vez de
presumidas.

Ele descreve o framework, não o seu app. Tudo abaixo foi conferido contra o código deste
repositório; controle citado aqui existe e é alcançável pelo `Config` ou por uma chamada
documentada. O que não tem controle está marcado como **aberto**.

## Ativos

| Ativo | Por que vale a pena atacar |
|---|---|
| A sessão de quem visita | É a identidade: tomá-la é tomar a conta. |
| Os dados da aplicação | O que os handlers leem e escrevem, inclusive dados de outras pessoas. |
| O segredo de assinatura (`TRILHA_SECRET`) | Com ele o atacante fabrica qualquer cookie de sessão. |
| A disponibilidade do processo | Uma máquina, um binário: esgotá-lo derruba o site. |
| A cadeia de build | `trilha_gen.go`, o grafo de módulos, a CLI: código que roda com privilégio total. |
| Arquivos estáticos e uploads | Arquivo servido pela origem do app roda na origem do app. |

## Fronteiras de confiança

```text
   navegador ──(1)──► proxy / TLS ──(2)──► processo trilha ──(3)──► banco, APIs
   (hostil)                                   │      │
                                              │      └──(4)──► disco: public/, uploads
                                              │
   quem desenvolve ──(5)──► CLI trilha ───────┘  (código gerado, dependências)
```

1. **Navegador → app.** Tudo é escolhido por quem chama: método, alvo, cabeçalhos, cookies,
   corpo, `Host`, `Origin`. Nada que atravessa aqui é confiável.
2. **Proxy → app.** `X-Forwarded-For` e `X-Forwarded-Proto` só querem dizer alguma coisa se o
   par realmente for o seu proxy. O framework acredita neles **só** vindo de um CIDR de
   `Config.TrustedProxies`; de qualquer outro, vale o endereço do par.
3. **App → serviços de fora.** Fora do alcance do framework: ele não abre nem gerencia essas
   conexões. É do seu app — com uma exceção, o `Config.Upstreams`, onde quem faz a chamada é
   o framework. Ali o alvo é fixo na configuração e nenhuma parte da requisição o move; a
   credencial injetada pelo `Upstream.Headers` é a da sessão, nunca o `Authorization` que o
   navegador mandou; e a resposta volta com os cabeçalhos do próprio upstream. O que esse
   upstream devolve é dado de fora desta fronteira de confiança: é repassado ao cliente, não
   interpretado pelo app.
4. **App → disco.** `Config.Public` e `Config.Mounts` são um `fs.FS`, que não endereça nada
   acima da própria raiz; upload entra pelo `Upload.Save`, que recusa nome capaz de sair do
   diretório.
5. **Quem desenvolve → build.** A CLI gera código que o app compila. O arquivo gerado é
   commitado e o `trilha audit` avisa quando ele está velho, então geração silenciosa aparece
   na revisão.

## Agentes

- **Visitante anônimo** — quem chama, por padrão, toda rota sem middleware de autenticação.
- **Pessoa autenticada** — tem sessão; pode atacar o dado de outra pessoa pelas mesmas rotas.
- **Quem opera** — faz o deploy, guarda os segredos, lê os logs.
- **O proxy à frente** — confiável só onde o `TrustedProxies` disser.
- **Atacante na rede** — vê e forja requisições; presume-se que controle qualquer cabeçalho.

## Ameaças e controles (STRIDE)

Cada linha nomeia o controle e onde ele é configurado. A explicação de cada um mora na
[referência de segurança](https://emersonjoe.github.io/trilha/pt/referencia/seguranca); não é
recopiada aqui.

### Falsificação de identidade

| Ameaça | Controle |
|---|---|
| Cookie de sessão forjado | HMAC-SHA256 com chave de pelo menos 32 bytes, validade dentro do token, conferida em tempo constante (`SetSigned`/`Signed`). |
| Fixação de sessão | Identificador novo a cada login (`auth`). |
| Cookie roubado em HTTP | `HttpOnly`, `SameSite=Lax` e `Secure` sempre que a requisição é HTTPS, mais HSTS. |
| Trocar a chave sem deslogar todo mundo | `Config.PreviousSecret` continua verificando enquanto a nova assina. |
| Identidade forjada vinda do IdP | OIDC com `state`, `nonce`, PKCE `S256` e assinatura conferida contra o JWKS do provedor (`auth`). |
| IP de cliente forjado | `X-Forwarded-For` só é honrado vindo de `TrustedProxies`. |
| **`Host` forjado** (cache envenenado, link de redefinição apontando para o atacante) | `Config.AllowedHosts`: `Host` fora da lista leva 400 antes do roteador. **Desligado por padrão** — lista vazia mantém o comportamento de hoje. A sonda de saúde (`/_trilha/health`, `/live`, `/ready`) responde antes dessa conferência: ela nunca reflete o `Host` de volta, e um orquestrador a endereça pelo IP. |

### Adulteração

| Ameaça | Controle |
|---|---|
| Requisição de outra origem | Token CSRF de duplo envio em todo formulário; o pedido a um `route.go` com os cookies do navegador e sem `Authorization` também é conferido (0.156.0), e o `Config.CSRFForAPI` estende a todo pedido de API. |
| Outro site abrindo um WebSocket com a sessão do visitante (CSWSH) | O navegador manda o cookie num handshake de qualquer origem, sem preflight e sem token CSRF. O `Ctx.Socket` recusa uma `Origin` que não seja o host do app nem esteja em `SocketOpts.Origins`, com 403 e um evento `origin`, antes do upgrade. **O `Ctx.Hijack` sozinho não confere nada.** Prova: `socket_test.go` `TestSocketChecksTheOrigin`. |
| Outro site chamando o servidor MCP pelo navegador do visitante | O `ai/mcp` recusa com 403, em toda revisão do protocolo, uma `Origin` que não seja o host da app, nem nomeada pelo `Config.CORS`, nem da lista `Server.AllowedOrigins`. O DNS rebinding passa por essa comparação, porque o `Host` também é o nome do atacante: o controle é o `Config.AllowedHosts`, desligado até ser configurado. |
| Segredo lido pelo tamanho de uma página comprimida (BREACH) | As respostas saem em gzip (0.157.0), por isso o token CSRF escrito na página é mascarado com um pad novo a cada resposta; o segredo do cookie nunca aparece no HTML. Stream de eventos e resposta já codificada nunca são comprimidos. |
| Cookie editado pelo cliente | A assinatura cobre valor e validade; qualquer mudança falha na verificação. |
| HTML/JS injetado | O `h` escapa texto e atributo; o `tmpl` escapa por contexto; o `h.Raw` é a única saída explícita. |
| Script inline injetado na página | CSP com nonce por requisição; `base-uri`, `form-action` e `frame-ancestors` fechados. |
| Upload que não é o que diz ser | O tipo é detectado no conteúdo, nunca no nome nem no que o cliente anunciou (`FileRules.Accept`). |
| Travessia de caminho, na entrada e na saída | `fs.FS` para os estáticos; o `Upload.Save` recusa nome que saia do diretório e grava com modo 0600. |
| Download que o navegador roda em vez de guardar | O `Attachment` e o `Inline` põem o tipo a partir do conteúdo, mandam sempre `X-Content-Type-Options: nosniff`, e o `Inline` recusa HTML, SVG e XML de saída — documento com script servido da própria origem do app é XSS armazenado com passos a mais. |
| Planilha exportada que roda o que um visitante digitou | Célula de texto que começa com `=`, `+`, `-`, `@`, tab ou CR sai atrás de um apóstrofo, para o Excel e o LibreOffice lerem texto e não fórmula (`=HYPERLINK` levando a linha para fora); o `BindCSV` tira o apóstrofo na volta. |
| Redirecionamento que sai do site | `Redirect` só aceita caminho: sem esquema, sem `//` nem `/\`, e sem caractere de controle em lugar nenhum — o navegador apaga tab, CR e LF antes de ler, então `/<tab>/evil.example` viraria `//evil.example`. |
| Requisição do servidor apontada para dentro | O webhook confere todo endereço que o nome resolve, no cadastro e na entrega, e de novo no IP que de fato é discado, então um nome que resolve outra coisa na segunda vez (DNS rebinding) é recusado. O `ValidateExternalURL` lê como privado um IPv4 em qualquer grafia que o resolvedor do sistema aceita (`127.1`, `0x7f.0.0.1`, `0177.0.0.1`), IPv6 com IPv4 mapeado e CGNAT (`100.64.0.0/10`). |
| Nome de arquivo que escreve um cabeçalho por conta | O nome de um download passa pelo mesmo saneador do nome de um upload e sai como `filename*` percent-encoded mais um `filename` ASCII entre aspas: aspa, separador ou quebra de linha no nome não conseguem acrescentar parâmetro nem linha. |
| Segredo guardado em claro | O `trilha.Seal` cifra com AES-256-GCM sob uma chave derivada do segredo da app (HKDF-SHA256, chave diferente da que assina), com nonce aleatório e a versão do formato como dado adicional. O `trilha.Secret` é isso mais todas as saídas acidentais fechadas: JSON, `String` e `slog` respondem uma máscara, o `Reveal()` é o único jeito de ler, e o `driver.Valuer` faz o que chega à coluna ser o selo e nunca a string por baixo. **A chave é o segredo da app**: isto protege um dump do banco e um backup, não o operador nem quem tem o ambiente. |
| Documento enquadrado por uma página de outra origem | Toda resposta leva `X-Frame-Options: DENY` e `frame-ancestors 'none'`. O `Inline` — e só ele — afrouxa o par para a mesma origem naquela resposta, porque um documento que ninguém pode enquadrar não aparece no lugar, que é para o que o `Inline` existe. A folga nunca vale para uma página, para um download, nem para um app que escreveu o próprio `Security.CSP`. |
| Uma CDN que passa a rodar código na página | O `Config.AssetBases` acrescenta a origem dela só em `img-src`, `media-src`, `font-src` e `connect-src`. Script, estilo e WebAssembly ficam com o endereço da app mesmo sob o prefixo, então quem grava no bucket muda dado, e não código. |
| Política aberta para uma página e esquecida no site inteiro | `AllowWasm`, `AllowBlobWorkers`, `AllowBlobImages` e `CrossOriginIsolate` mudam uma resposta; o `Config.Workers` nomeia os arquivos de worker que ganham mais que o padrão. É por rota porque o `CSPExtra` abriria toda página, a de login inclusive. `'wasm-unsafe-eval'` não é `'unsafe-eval'`: texto continua sem virar código. A navegação no cliente mantém o documento, e com ele a política, então uma página relaxada é sempre carregada, e deixada, de verdade. Prova: `isolate_test.go` `TestRelaxacaoDaCSPValeSoNaRota`, `uitest` `TestUIRelaxedPolicyStaysOnThePage`. |

### Repúdio

| Ameaça | Controle |
|---|---|
| Requisição bloqueada não deixa rastro | Todo bloqueio (CSRF, 401/403, 413, 429, `host`, pânico) emite um `SecurityEvent`: `slog.Warn`, métrica `trilha_security_events_total` e `Config.OnSecurityEvent`. |
| Log que não dá para correlacionar | Um id por requisição, no log e no corpo do erro; o `traceparent` é honrado quando vem bem formado. |
| **Ação de negócio não é auditada** | **Aberto.** O framework registra o que bloqueia, não o que o seu app decide. A trilha de auditoria do domínio é sua. |

### Vazamento de informação

| Ameaça | Controle |
|---|---|
| Stack trace ou detalhe interno num erro | Em produção o `problem+json` leva status, título e id da requisição; o detalhe de um 5xx só aparece em `Dev`. |
| Métrica ou sonda lida por qualquer um | `Observability.Token` ou `Observability.Trusted`; o `trilha audit` reprova `/metrics` exposto sem nenhum dos dois. |
| Outra origem lendo as respostas | CORS desligado até ser configurado; `Cross-Origin-Opener-Policy: same-origin` e `Referrer-Policy: strict-origin-when-cross-origin` por padrão. |
| Listagem de diretório | O servidor de estáticos recusa diretório. |
| **Cookie assinado é legível** | **De propósito.** O `SetSigned` assina, não cifra: o valor é visível para quem tem o cookie. Ponha nele um identificador, não um segredo. |
| **O segredo no ambiente** | **Aberto.** O `TRILHA_SECRET` vive no ambiente do processo; o framework não se integra a gerenciador de segredos. O `trilha audit` confere que existe e que é longo o bastante — nada além disso. |

### Negação de serviço

| Ameaça | Controle |
|---|---|
| Cliente lento segurando conexão | `Timeouts` (cabeçalho 10s, leitura 30s, escrita 60s, ociosa 120s). |
| Corpo enorme | `Config.MaxBodyBytes` (1 MiB por padrão) responde 413; `MaxHeaderBytes` 64 KiB. |
| Enxurrada de requisições | Balde de fichas por IP (`Config.RateLimit`, que cobre também os `Config.Upstreams`) e `trilha.Limit` para uma subárvore; 429 com `Retry-After`. O IP do cliente atrás de proxy confiável é a entrada não confiável mais à direita somando todas as linhas de `X-Forwarded-For`. |
| Conexões longas se acumulando, ou uma inundando o servidor | O `SocketOpts.MaxPerKey` limita por pessoa (429), o `Socket.Allow` limita as mensagens, as filas de uma sala têm teto nos dois sentidos e um membro lento nunca segura os outros. O tamanho da mensagem é da biblioteca (`SetReadLimit`). Sem `Key` não há teto por pessoa. |
| Uploads enchendo o disco | Arquivo multipart acima de `MaxFormMemory` vai para um arquivo temporário, e o runtime o apaga quando a requisição termina (o net/http só apaga os da requisição que ele entregou). |
| Handler que entra em pânico derruba o processo | Recuperado na borda, contado em `trilha_panics_total`, respondido como 500. |
| **Ataque volumétrico, ou o que custa mais ao app do que ao atacante** | **Aberto, e fora de escopo.** Um processo só não absorve isso: é da rede à frente (CDN, WAF, limites do provedor). |

### Elevação de privilégio

| Ameaça | Controle |
|---|---|
| Chegar a uma rota sem sessão | Middleware do `auth` sobre a subárvore; `HasRole` para papel. |
| Conexão que sobrevive à sessão | O `SocketOpts.Check` é perguntado com a conexão aberta e um erro a encerra com 1008. **Desligado por padrão**: sem ele, um socket aberto com sessão válida fica até alguém fechar. |
| Logout que não desloga | `Store` (por exemplo `MemoryStore`) revoga na hora; sem ele o cookie é sem estado e vale até vencer. |
| Dependência com vulnerabilidade conhecida | Zero dependências externas no runtime e na CLI, garantido por teste; `govulncheck` em todo CI. |
| Defeito no parsing de entrada de terceiro | `go test -race` e seis alvos de fuzzing no CI (casamento de rota, `Bind`, cookie assinado, `traceparent`, escape). |
| **Autorização dentro do domínio** | **Aberto, de propósito.** "Esta pessoa pode ver esta fatura?" depende do seu modelo de dados. O framework entrega a identidade e os papéis; a decisão é sua. |

## Sessão sem provedor

O `auth.Sessions` põe a credencial dentro do app em vez de num provedor de identidade, e
isso move três coisas neste modelo:

- **O hash da senha passa a ser um ativo deste app.** `auth.CheckPBKDF2` lê e
  `auth.HashPBKDF2` grava `pbkdf2_sha256$iteracoes$sal$hash`; a comparação é em tempo
  constante, e um hash que a função não consegue ler é um false, nunca um panic. O número de
  iterações viaja dentro de cada hash, então aumentar o padrão não tranca ninguém do lado de
  fora.
- **O login vira um oráculo de adivinhação se ninguém o limitar.** Com OIDC o provedor
  absorve isso; aqui é o `Config.RateLimit`, e o `trilha audit` diz quando um `Login` está
  sem ele. Responda a mesma mensagem para e-mail errado e senha errada, e demore o mesmo
  tanto.
- **O `User.Extra` viaja com a sessão** — no cookie assinado ou na `Store`. Ele é para um
  token que um upstream precisa, um tenant, um plano: nunca para uma senha, e nunca para
  mais do que um cookie deveria carregar.

A revogação é trabalho da `Store`, como no OIDC: sem uma, a sessão vive no cookie até
expirar e o `Logout` só faz aquele navegador parar de mandá-la.

## OWASP Top 10:2025, controle por controle

A lista é a edição final de 2025 ([owasp.org/Top10/2025](https://owasp.org/Top10/2025/)).
"Prova" é um arquivo ou teste que exercita o controle; a linha sem controle diz isso. É um
mapa do framework, não a afirmação de que um app feito com ele está livre da classe: a última
coluna de cada linha é o que continua com você.

| Item | Controle no framework | Prova | Não coberto pelo framework |
|---|---|---|---|
| A01 Quebra de controle de acesso | Middleware `auth` por subárvore, `HasRole`/`RequireRole`, `auth.Policy` (nega o que não conhece), CSRF em formulários e em requisições de `route.go` com credencial de navegador, `ValidateExternalURL` para requisições do servidor; a cadeia de middleware é presa à rota e nenhum cabeçalho a pula | `auth/auth_test.go` `TestRequireRole`, `auth/policy_test.go` `TestPolicyDeniesWhatItDoesNotKnow`, `island_web_test.go` `TestRouteWithCookiesNeedsCSRF`, `connections_test.go` `TestValidateExternalURL`, `serve_test.go` `TestNoRequestHeaderSkipsTheMiddleware` | Quem pode ver qual registro (autorização de domínio). |
| A02 Configuração incorreta de segurança | Padrões seguros: CSP com nonce, HSTS em HTTPS, `X-Frame-Options`, `nosniff`, `Referrer-Policy`, COOP, `Permissions-Policy`; `Config.AllowedHosts`; `trilha dev` escuta no loopback; `trilha audit` aponta segredo ausente, `/metrics` exposto e login sem limite de taxa | `security_test.go` `TestDefaultSecurityHeaders`, `host_test.go` `TestAllowedHostsDoAmbiente`, `cmd/trilha/dev_test.go`, `cmd/trilha/audit_test.go` | `AllowedHosts` vem desligado; proxy, certificado TLS e endurecimento do host são seus. |
| A03 Falhas na cadeia de suprimento de software | Zero dependências externas no runtime e na CLI; `govulncheck` e `go test -race` no `make security`; Actions fixadas por SHA; `go mod verify` e um SBOM CycloneDX por módulo em cada release; o `trilha new` escreve um workflow de CI fixado e o Dependabot | `deps_test.go` `TestNoExternalDeps`, `internal/scaffold/scaffold_test.go` `TestWriteShipsSupplyChainCIAndDependabot`, `release_script_test.go` (SBOM), [spec 191](../../specs/191-cadeia-de-suprimento/) | A tag da release é anotada, não assinada, até o dono configurar uma chave; as dependências do app que você escreve e os módulos `otel`, `sqltest`, `uitest` e `bench` têm `go.mod` próprio. |
| A04 Falhas criptográficas | Cookies assinados com HMAC-SHA256 e rotação de chave, `trilha.Seal` AES-256-GCM com chave derivada por HKDF, PBKDF2-SHA256 para senhas, PKCE `S256` e `nonce` no OIDC, só algoritmos assimétricos no ID token | `seal_test.go` `TestSealRecusaOQueFoiMexido`, `auth/local_test.go` `TestHashPBKDF2VaiEVolta`, `auth/auth_test.go` `TestSymmetricAndNoneAreRefused` | Criptografia em repouso, guarda e rotação do `TRILHA_SECRET` (veja "O que o framework não faz por você"). |
| A05 Injeção | `h` escapa texto e atributos, `tmpl` escapa por contexto, `h.Raw` é a saída explícita; célula de planilha que começa com `=`, `+`, `-`, `@` é neutralizada; `Redirect` recusa endereço que sai do site | `h/node_test.go` `TestEscapesTextAndAttributes`, `csv_test.go`, `hint_test.go` `TestRedirectRecusaSairDoSite` | SQL, shell e chamadas a outros serviços feitas pelos seus handlers depois do `Bind`; entrada em `h.Raw`. |
| A06 Design inseguro | Processo, não controle de runtime: toda mudança nomeia jornada, risco e fronteiras de confiança na spec, segue NIST SSDF e ASVS nível 2, e a opção segura é o padrão (constituição VII, [`SECURITY-BASELINE.md`](../../SECURITY-BASELINE.md)); este documento é o modelo de ameaças | `.specify/memory/constitution.md`, `specs/*/spec.md` | O design do seu app: nenhum framework conhece seus casos de abuso. |
| A07 Falhas de autenticação | OIDC com `state`, `nonce`, PKCE e verificação do JWKS; `auth.Sessions` com identificador novo no login e comparação de hash em tempo constante; `Store` revoga na hora; limite de taxa, e o `trilha audit` avisa de login sem ele | `auth/auth_test.go` `TestCallbackRefusals`, `auth/local_test.go`, `cmd/trilha/audit.go` | Política de senha, MFA e recuperação de conta (do provedor de identidade, ou suas). |
| A08 Falhas de integridade de software ou dados | Cookies assinados e valores selados falham a qualquer mudança; verificação HMAC de webhook; `trilha_gen.go` é commitado e `gen --check` falha se estiver velho; nenhum arquivo distribuído importa `encoding/gob`, `plugin` ou `unsafe`, e o `Bind` preenche uma struct que o handler declarou, nunca um tipo que o payload nomeia | `webhook/hmac_test.go` `TestVerifyHMAC`, `internal/gen/gen_test.go`, `deps_test.go` `TestNoPayloadDrivenDeserializationPackages` | Integridade dos artefatos que você publica (assinatura de imagem, proveniência). |
| A09 Falhas de registro e alerta | Todo bloqueio (CSRF, 401/403, 413, 429, host, panic) é um `SecurityEvent`: `slog.Warn`, métrica e `Config.OnSecurityEvent`; id da requisição no log e no corpo do erro; trilha de auditoria das chaves de API, com `Via` | `security_test.go` `TestSecurityEventsForCSRFAndAuth`, `metrics_test.go` `TestSecurityEventAndPanicAreCounted` | Alerta e retenção (seu monitoramento) e trilha de decisões de negócio. |
| A10 Tratamento incorreto de condições excepcionais | O panic é recuperado na borda, contado e vira 500; o 5xx não traz detalhe fora do `Dev`; a recusa do callback OIDC é um 401 genérico e a causa chega ao app por `HTTPError.Err`; o limite de corpo responde 413 em vez de falhar aberto | `metrics_test.go` `TestSecurityEventAndPanicAreCounted`, `auth/auth_test.go` `TestCallbackRefusalCauseReachesTheApp` | O que o seu handler faz quando o banco ou um upstream falha. |

## OWASP Top 10 for Agentic Applications 2026

A lista é ASI01 a ASI10 do OWASP GenAI Security Project. Só o que toca `ai`, `ai/mcp` e
`trilha mcp` está mapeado, e a maior parte desta classe não se resolve num framework.

| Item | Controle | Prova | Não coberto |
|---|---|---|---|
| ASI01 Sequestro de objetivo | Nenhum em runtime. `approval` é a fila onde uma pessoa decide, se o seu app a puser diante de uma ação. | `approval/approval_test.go` | Injeção de prompt não é detectada nem filtrada. |
| ASI02 Uso indevido de ferramentas | `mcp.FromRoutes` lista só as rotas que a chave de quem chama pode usar e roda a cadeia inteira da rota (chave, política, limite de taxa); `Include` é lista de permissão; `trilha mcp` é só leitura sem `--write`, com argumentos em lista de permissão | `ai/mcp/fromroutes_test.go` `TestFromRoutesFiltersByTheCallersKey`, `TestIncludeMatchesPrefixesAndExactPaths`, `cmd/trilha/mcp_test.go` `TestMCPWritingToolIsNotOfferedByDefault`, `TestMCPGenerateRefusesWhatItShouldNeverRun` | O que uma ferramenta que você escreveu faz. |
| ASI03 Abuso de identidade e privilégio | A chamada leva a chave de quem chamou, nunca uma identidade de serviço, e a auditoria registra `Via` "mcp" com o sujeito da chave | `ai/mcp/fromroutes_test.go` `TestFromRoutesAuditsTheKeyViaMCP` | Delegação entre agentes. |
| ASI04 Cadeia de suprimento de agentes | O próprio framework: zero dependências, SBOM (A03 acima) | `deps_test.go` | Os servidores MCP a que um cliente `ai/mcp` se conecta são os que você configurar; não são verificados. |
| ASI05 Execução inesperada de código | `trilha mcp` não usa shell: programa mais fatia de argumentos, um comando por vez, com prazo e limite de saída | `cmd/trilha/mcp_test.go` | O código que as suas ferramentas executam. |
| ASI06 Envenenamento de memória e contexto | Nenhum | nenhuma | O histórico entregue a um modelo não é higienizado. |
| ASI07 Comunicação insegura entre agentes | Nenhum: o `handoff` do `ai` é chamada em processo | `ai/agent_test.go` `TestHandoff` | Autenticação entre agentes pela rede. |
| ASI08 Falhas em cascata | `Agent.MaxTurns` encerra o laço (`ErrMaxTurns`); o corpo do servidor MCP é limitado a 4 MiB, e o `trilha mcp` limita tempo e saída por chamada | `ai/agent_test.go` `TestRunMaxTurns`, `ai/mcp/server.go` | Orçamento em tokens ou dinheiro. |
| ASI09 Exploração da confiança humano-agente | Nenhum | nenhuma | Como a interface apresenta a afirmação de um modelo. |
| ASI10 Agentes fora de controle | Nada além da auditoria do ASI03 e do `MaxTurns` | idem | Monitoramento de comportamento, botão de parada. |

## O que o framework não faz por você

- Decidir quem pode ver o quê (autorização de domínio).
- Guardar segredo, girá-lo ou mantê-lo fora dos seus logs.
- Proteger o que o seu handler faz com o dado depois do `Bind` — SQL, shell, API de terceiro.
- Absorver ataque volumétrico, nem substituir um WAF.
- Redirecionar para o host canônico (`www` → apex): declare os hosts que você atende e resolva
  o resto no proxy.
- Cifrar qualquer coisa em repouso.

## Como este documento se mantém honesto

Cada linha acima aponta para código deste repositório. Quando um controle muda, este arquivo
muda no mesmo commit — a mesma regra da documentação pública. Conferido contra a
[spec 004](../../specs/004-seguranca/) (cabeçalhos, CSRF, cookies assinados, rate limit), a
[spec 014](../../specs/014-observabilidade/) (eventos, sondas, métricas) e a
[spec 034](../../specs/034-modelo-de-ameacas/) (este documento e o `AllowedHosts`).
