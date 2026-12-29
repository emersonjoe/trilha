# Catálogo de jornadas — testes de ponta a ponta no navegador

Cada cenário `TestUI*` deste módulo é um caso de teste documentado aqui, com título, jornada,
risco, pré-condições, dados, passos e resultado esperado. `TestCatalogoDeJornadas` reprova
quando um cenário não tem caso, quando um caso não tem cenário ou quando falta um campo:
mudar um cenário é mudar este arquivo no mesmo commit.

Os cenários rodam no app que um usuário do framework recebe (`trilha new` + `trilha add login
connections webhooks billing notify admin`, mais `testdata/fixture/`), compilado para produção
(`TRILHA_ENV=prod`), em Chromium, Firefox e WebKit (`UITEST_BROWSERS`). Os dados são sintéticos
(`example.com`, senhas literais do teste); cada execução sobe um servidor novo com stores em
memória e um contexto de navegador novo, então nada sobra entre cenários.

## Onde cada coisa é testada (pirâmide)

| Nível | Onde | O que prova |
|---|---|---|
| Unidade | `go test ./...` na raiz, um `_test.go` por arquivo | regras, bordas e exceções: scanner, gerador, DSL, validação, erros |
| Integração | `examples/blog` com `httptest`; `sqltest/` (SQLite e PostgreSQL); `cmd/trilha/*e2e_test.go` | cada convenção servida de verdade; stores num banco de verdade; a CLI gerando e compilando projetos |
| HTML servido | `trilha.CapturePage`/`PageSnapshot` (camada A, spec 164) | token CSRF, nonce, cookies, goldens — sem navegador |
| Navegador | este módulo (camada B) | só o que o navegador vê: foco, troca de fragmento, ilha, upload, teclado, CSP aplicada |

Caso extremo e exceção vão para a unidade ou a integração. Aqui fica a jornada que, quebrada,
tira de alguém o que ele veio fazer.

## Jornadas críticas

| Jornada | Pior impacto se quebrar | Casos |
|---|---|---|
| Entrar e sair | ninguém entra, ou entra quem não devia | `TestUILoginFlow`, `TestUIAdminDefaultDeny` |
| Preencher e salvar um formulário | dado perdido, gravado duas vezes, ou erro sem saber onde | `TestUIAsyncForm422Focus`, `TestUIBillingScreens`, `TestUINotifyPreferences`, `TestUISwapPostOnce`, `TestUISwapFollowsRedirect`, `TestUISwapRedirectReload`, `TestUISwapFollowFallsBack`, `TestUIRegionFormsNavigate`, `TestUIRegionForm422`, `TestUIComboboxLoadsOnDemand` |
| Navegar e listar | a tela mostra outra coisa que a barra de endereço; a página chega morta ou muda | `TestUIFragmentSwap`, `TestUIPaginationKeyboard`, `TestUIClientNavFocus`, `TestUIClientNavRunsRegionScripts`, `TestUIBeforeSwapEvent`, `TestUIClientNavAnnounces`, `TestUIClientNavFocusRegion`, `TestUISwapNewestClickWins`, `TestUIRegionLinkRedirect`, `TestUIServerDeclaresURL`, `TestUIPrefetchOnIntent`, `TestUIPrefetchNeedsIntent`, `TestUIPrefetchExpires`, `TestUIPrefetchSaveData`, `TestUIPrefetchRedirectNotKept`, `TestUIAppLinkColourBeatsTheKitBase` |
| Enviar arquivo | arquivo perdido sem aviso | `TestUIUploadProgress`, `TestUIUploadFollowsRedirect` |
| Interação rica | componente morto na tela; painel que perde o lugar na lista | `TestUIIslandHydrates`, `TestUIPollKeepsUnchangedFragment`, `TestUIIslandImportIsVersioned`, `TestUIIslandPostRedirects`, `TestUITooltipKeyboard`, `TestUISheetOpensOnDemand`, `TestUISheetSurvivesNavigation`, `TestUISheetEscapeRestoresFocus`, `TestUISheetOnPhone`, `TestUIDialogLoadsOnDemand`, `TestUIChatStreamsWithoutLayoutPerToken`, `TestUIIslandsShareOneObserver`, `TestUIHiddenBeatsTheKitDisplay`, `TestUIHeaderKeepsTheBackgroundHue`, `TestUIIsolatedPageRunsWorkerAndWasm`, `TestUIWebSocketUnderTheDefaultPolicy`, `TestUIBundledIslandLoadsItsPieces`, `TestUILazyIslandWaitsForTheScroll`, `TestUIGoIslandAgreesWithTheServer` |
| Segurança percebida | script injetado roda; segredo vaza | `TestUISecurityEveryScreen`, `TestUISecretNeverInHTML`, `TestUIRelaxedPolicyStaysOnThePage` |

## Casos

### TestUILoginFlow — Entrar com a senha certa depois de errar

- **Jornada**: entrar e sair. **Risco**: ninguém entra no app.
- **Pré-condições**: administrador semeado por `ADMIN_EMAIL`/`ADMIN_PASSWORD`; navegador sem sessão.
- **Dados**: `admin@example.com`; uma senha errada e a senha certa do fixture.
- **Passos**: abrir `/entrar`; enviar a senha errada; enviar a senha certa; abrir `/admin`.
- **Resultado esperado**: a senha errada fica em `/entrar` com "Wrong e-mail or password"; a certa leva a `/`; `/admin` mostra "Admin".

### TestUIAdminDefaultDeny — Convidado entra, mas não é administrador

- **Jornada**: entrar e sair. **Risco**: quem não devia entra no backoffice.
- **Pré-condições**: administrador semeado; navegador sem sessão.
- **Dados**: convidado `leitor@example.com`, nome "Leitor", senha definida pelo link do convite.
- **Passos**: abrir `/admin` sem sessão; entrar como administrador; convidar o leitor; sair (limpar cookies); abrir o link do convite e definir a senha; entrar como leitor; abrir `/admin` e `/admin/usuarios`.
- **Resultado esperado**: o anônimo vai para `/entrar?next=%2Fadmin`; o convite mostra um link `/convite/…`; o leitor entra e recebe "No access" dentro do layout do app nas duas telas.

### TestUIAsyncForm422Focus — Formulário recusado volta no lugar com o foco no campo

- **Jornada**: preencher e salvar. **Risco**: a pessoa não sabe o que corrigir, ou perde o que digitou.
- **Pré-condições**: página `/padroes/formulario` (padrão da spec 163) com `ui.Swap`.
- **Dados**: e-mail `ana@example.com`, nome vazio; depois nome "Ana Lima".
- **Passos**: enviar sem nome; corrigir o nome e enviar de novo.
- **Resultado esperado**: o 422 troca o formulário sem recarregar, `#name` fica `aria-invalid="true"` e com o foco; corrigido, o envio navega de verdade para `/padroes/formulario`.

### TestUIBillingScreens — Cadastrar um plano recusado e depois aceito

- **Jornada**: preencher e salvar. **Risco**: plano cobrado errado ou formulário que não diz o erro.
- **Pré-condições**: receita `billing` instalada; administrador com sessão.
- **Dados**: plano "Pro", 4900 centavos, moeda `xx` (inválida) e depois `brl`, intervalo mensal.
- **Passos**: abrir `/billing`; em `/billing/planos` enviar com moeda `xx`; corrigir para `brl` e enviar; abrir `/billing/faturas`.
- **Resultado esperado**: a recusa marca `#moeda` inválido, mantém "Pro" no nome e põe o foco em `#moeda`; aceito, o plano aparece na tabela; as faturas oferecem o CSV.

### TestUINotifyPreferences — Escolher preferências de notificação e vê-las de volta

- **Jornada**: preencher e salvar. **Risco**: a escolha da pessoa não é guardada.
- **Pré-condições**: receita `notify` instalada; administrador com sessão.
- **Dados**: canal `mail`, resumo diário marcado, silêncio das 22 às 7.
- **Passos**: abrir `/notificacoes`; escolher o canal, marcar o resumo, preencher o silêncio; salvar.
- **Resultado esperado**: o redirect volta a `/notificacoes` com silêncio 22 e 7 e o resumo marcado.

### TestUIFragmentSwap — Ordenar a lista sem recarregar

- **Jornada**: navegar e listar. **Risco**: a barra de endereço e a tabela dizem coisas diferentes.
- **Pré-condições**: página `/padroes/lista` (spec 163) com `ui.Swap` no cabeçalho.
- **Dados**: os pedidos sintéticos do fixture.
- **Passos**: abrir a lista; clicar no cabeçalho de ordenação.
- **Resultado esperado**: a URL ganha `sort=`, a tabela mostra "Customer" e o documento não recarrega.

### TestUIPaginationKeyboard — Paginar pelo teclado

- **Jornada**: navegar e listar. **Risco**: quem usa teclado perde o lugar a cada página.
- **Pré-condições**: página `/padroes/lista` com paginador `ui.Swap`.
- **Dados**: os pedidos sintéticos do fixture.
- **Passos**: focar "Next"; apertar Enter.
- **Resultado esperado**: a URL tem `page=2`, a página atual marcada é "2", o foco continua em "Next" e o documento não recarrega.

### TestUIClientNavFocus — Navegar no cliente leva o foco ao conteúdo novo

- **Jornada**: navegar e listar. **Risco**: o leitor de tela fica no lugar antigo, ou a página recarrega inteira.
- **Pré-condições**: `/fluxos/nav` com `ui.Navigate` na região `#regiao`.
- **Dados**: nenhum.
- **Passos**: abrir `/fluxos/nav`; clicar no link `#ir`.
- **Resultado esperado**: a URL é `/fluxos/nav/b`, a região mostra "Page B", o foco está no `h1` da região e o documento não recarrega.

### TestUIPollKeepsUnchangedFragment — O poll que traz o mesmo fragmento não o troca (#306)

- **Jornada**: interação rica. **Risco**: a cada tique, ilha remontada (contagem perdida), rolagem e seleção jogadas fora e a página re-diagramada sem que nada tenha mudado.
- **Pré-condições**: `/fluxos/vigia` com dois fragmentos em `ui.Poll("250ms")`: `#parado`, que volta sempre igual e tem uma ilha e um formulário com token CSRF, e `#mudando`, que mostra um contador que sobe a cada resposta e tem outra ilha.
- **Dados**: a ilha começa em "count 7"; o contador "Tick N".
- **Passos**: abrir `/fluxos/vigia`; esperar dois tiques; clicar `#contador`; tirar o foco; marcar os dois elementos; esperar mais três tiques.
- **Resultado esperado**: a ilha segue em "count 8" e `#parado` é o mesmo elemento (a marca continua); `#mudando` foi trocado (a marca sumiu) e a ilha dele está montada de novo ("count 100").

### TestUIClientNavRunsRegionScripts — A página navegada no cliente chega viva (#290)

- **Jornada**: navegar e listar. **Risco**: ilha, `ui.Defer` e scripts da página mortos até um F5; ou script inline vindo da resposta executando (XSS).
- **Pré-condições**: `/fluxos/nav` sem ilha; `/fluxos/nav/vivo` com ilha, `ui.LiveScript` + `ui.Defer`, o arquivo `/conta-execucoes.js` e um script inline, tudo dentro da região; `/fluxos/nav/vivo2` com o mesmo arquivo.
- **Dados**: contagem 41 da ilha; o fragmento adiado "Deferred part arrived".
- **Passos**: abrir `/fluxos/nav`; clicar `#ir-vivo`; clicar `#ir-vivo2`.
- **Resultado esperado**: a ilha monta com "count 41", o adiado chega, o arquivo roda uma vez (e não de novo na segunda página), o inline não roda, e o documento não recarrega.

### TestUIBeforeSwapEvent — O script da página sabe que vai ser trocado (#290)

- **Jornada**: navegar e listar. **Risco**: timer e listener de página ficam rodando sobre o que saiu.
- **Pré-condições**: `/fluxos/nav` (`ui.Navigate`) e `/padroes/lista` (`ui.Swap`).
- **Dados**: nenhum.
- **Passos**: ouvir `trilha:before-swap`; navegar no cliente para B; na lista, clicar na ordenação.
- **Resultado esperado**: um evento por troca, com o id do alvo e o elemento antigo ainda na página, nos dois caminhos.

### TestUIClientNavAnnounces — A troca de página é anunciada ao leitor de tela (#297)

- **Jornada**: navegar e listar. **Risco**: quem usa leitor de tela não sabe que a página mudou (eMAG, LBI).
- **Pré-condições**: `/fluxos/nav` (título "First page") e `/fluxos/nav/b` (título "Second page", `h1` "Page B").
- **Dados**: nenhum.
- **Passos**: clicar `#ir`; voltar com o histórico.
- **Resultado esperado**: o foco vai ao `h1` "Page B" e `#trilha-route-announcer` (`aria-live="assertive"`, visualmente oculto) diz "Second page"; no Voltar diz "First page", sem recarregar.

### TestUIClientNavFocusRegion — A região pode pedir o foco nela mesma (#297)

- **Jornada**: navegar e listar. **Risco**: app que dependia do foco na região muda de comportamento sem escolha.
- **Pré-condições**: `/fluxos/nav/foco` com `ui.NavigateFocus("region")`.
- **Dados**: nenhum.
- **Passos**: abrir `/fluxos/nav`; clicar `#ir-foco`.
- **Resultado esperado**: o foco fica em `#regiao`.

### TestUISwapNewestClickWins — O clique mais recente vence (#294)

- **Jornada**: navegar e listar. **Risco**: "cliquei na 3 e está mostrando a 2" — barra e conteúdo divergem.
- **Pré-condições**: `/fluxos/lenta` com links `ui.Swap("lista")`; a página 2 demora 900 ms e a 3, 400 ms.
- **Dados**: nenhum.
- **Passos**: clicar "2"; com a marca de espera já posta, clicar "3".
- **Resultado esperado**: conteúdo "page 3", URL `?p=3`, uma entrada nova no histórico, e a marca `data-trilha-pending` só sai uma vez, no fim.

### TestUISwapPostOnce — Dois cliques em salvar gravam uma vez (#294)

- **Jornada**: preencher e salvar. **Risco**: registro duplicado.
- **Pré-condições**: `/fluxos/lenta` com um formulário POST `ui.Swap("lista")` que demora 500 ms e conta as gravações no servidor.
- **Dados**: nenhum.
- **Passos**: clicar duas vezes seguidas em "Save"; recarregar a página.
- **Resultado esperado**: "saves: 1" na troca e depois da recarga, e a URL continua `/fluxos/lenta`.

### TestUIUploadProgress — Enviar arquivo com barra de progresso

- **Jornada**: enviar arquivo. **Risco**: arquivo perdido sem aviso, ou recusa sem explicação.
- **Pré-condições**: página `/padroes/envio` (spec 163) aceitando PDF.
- **Dados**: `notes.txt` (recusado) e `doc.pdf` de 512 KiB gerados no teste.
- **Passos**: enviar o `.txt`; enviar o `.pdf`.
- **Resultado esperado**: o `.txt` volta no mesmo painel com `#files` inválido e com o foco, sem recarregar; o `.pdf` navega para `/padroes/envio` e a barra informou todos os bytes.

### TestUIIslandHydrates — A ilha monta e responde

- **Jornada**: interação rica. **Risco**: componente interativo morto na tela.
- **Pré-condições**: `/fluxos/ilha` com `c.Island("/contador.js", …)`.
- **Dados**: contagem inicial 41 nas props.
- **Passos**: abrir a página; clicar no contador.
- **Resultado esperado**: a ilha fica `data-trilha-mounted`, mostra "count 41", depois "count 42", e o console não tem erro.

### TestUIIslandImportIsVersioned — O import relativo da ilha vai para a URL versionada

- **Jornada**: interação rica. **Risco**: depois de um deploy, a ilha nova roda com o módulo antigo que ficou no cache, e quebra (#298).
- **Pré-condições**: `/fluxos/ilha/salto` com `c.Island("/salto/ilha.js", …)`; `ilha.js` faz `import { label } from "./motor.js"`.
- **Dados**: `public/salto/motor.js` exporta `label = "finish"`.
- **Passos**: abrir a página.
- **Resultado esperado**: o botão mostra "finish"; o navegador buscou `/salto/motor.js?v=…` (o import map da página); o console não tem erro (o mapa tem nonce).

### TestUIIslandPostRedirects — O post da ilha que redireciona vira navegação

- **Jornada**: interação rica + segurança. **Risco**: `island.post` recebe o HTML do destino em silêncio e a tela não muda (#302); ou o post da ilha é recusado pela regra nova de CSRF (#300).
- **Pré-condições**: a ilha de `/fluxos/ilha/salto`; `app/fluxos/ilha/concluir/route.go` com POST que faz `c.Flash` e `c.Redirect("/fluxos/ilha/feito")`; o projeto tem cookies de sessão.
- **Dados**: nenhum.
- **Passos**: abrir a página; clicar em "finish".
- **Resultado esperado**: a URL vira `/fluxos/ilha/feito`, o título "Finished" aparece e a mensagem "Finished." do flash está na página.

### TestUITooltipKeyboard — Dica abre pelo teclado e fecha com Escape

- **Jornada**: interação rica. **Risco**: informação só acessível com mouse.
- **Pré-condições**: `/fluxos/dica` com `ui.Tooltip` no botão `#copiar`.
- **Dados**: nenhum.
- **Passos**: focar `#copiar`; apertar Escape.
- **Resultado esperado**: a dica aparece com `role="tooltip"`, ligada por `aria-describedby`, com "Copies the address"; Escape a fecha.

### TestUISecurityEveryScreen — Nenhuma tela tem script sem nonce nem formulário sem token

- **Jornada**: segurança percebida. **Risco**: script injetado roda; POST forjado é aceito.
- **Pré-condições**: página de controle `/fluxos/semnonce`; administrador com sessão; a lista `screens` de telas.
- **Dados**: nenhum.
- **Passos**: abrir a página de controle; entrar; abrir cada tela da lista.
- **Resultado esperado**: a página de controle registra a recusa de `script-src`; nenhuma outra tela tem violação de CSP, e todo formulário POST tem `_csrf`.

### TestUISecretNeverInHTML — O segredo de uma conexão nunca volta no HTML

- **Jornada**: segurança percebida. **Risco**: credencial de terceiro exposta na página.
- **Pré-condições**: receita `connections` instalada; administrador com sessão.
- **Dados**: conexão "provedor", `https://api.example.com`, bearer `sk_uitest_…_never_shown` (sintético).
- **Passos**: cadastrar a conexão; abrir a lista e o formulário de edição.
- **Resultado esperado**: a conexão aparece na lista, e o segredo não está no HTML de nenhuma das duas páginas.

### TestUISwapFollowsRedirect — Salvar com `ui.Swap` segue o redirect sem recarregar (#291)

- **Jornada**: preencher e salvar. **Risco**: o PRG recarrega a página inteira, ou o aviso aparece duas vezes, ou Voltar reenvia o POST.
- **Pré-condições**: `/fluxos/itens/novo` com região `ui.Navigate` e o formulário `#form-segue` (`ui.Swap`), cuja rota faz `c.Flash` + `c.Redirect("/fluxos/itens")`.
- **Dados**: item "gamma".
- **Passos**: preencher e salvar; voltar; recarregar `/fluxos/itens`.
- **Resultado esperado**: a barra vai para `/fluxos/itens`, a lista tem "gamma", o toast aparece uma vez, o documento não recarrega; Voltar mostra o formulário vazio sem reenviar; a recarga não repete o aviso.

### TestUISwapRedirectReload — `RedirectReload` carrega a página inteira (#291)

- **Jornada**: preencher e salvar. **Risco**: a moldura (menu, usuário) fica velha depois de mudar de contexto.
- **Pré-condições**: `#form-recarrega`, cuja rota responde `c.RedirectReload("/fluxos/itens")`.
- **Dados**: item "delta".
- **Passos**: preencher e salvar.
- **Resultado esperado**: navegação completa para `/fluxos/itens`, com "Item added: delta" no toaster.

### TestUISwapFollowFallsBack — Destino sem a região carrega inteiro, com o aviso uma vez (#291)

- **Jornada**: preencher e salvar. **Risco**: o aviso se perde no recuo, ou aparece de novo depois.
- **Pré-condições**: `#form-fora`, cuja rota redireciona para `/fluxos/semregiao`, página sem `#regiao`.
- **Dados**: item "epsilon".
- **Passos**: preencher e salvar; recarregar o destino.
- **Resultado esperado**: navegação completa para `/fluxos/semregiao` com o aviso uma vez; a recarga não o mostra.

### TestUIUploadFollowsRedirect — Envio de arquivo segue o redirect (#291)

- **Jornada**: enviar arquivo. **Risco**: o envio recarrega a página inteira e perde o contexto.
- **Pré-condições**: `/fluxos/itens/anexo` com região `ui.Navigate` e formulário `ui.UploadTo`, cuja rota faz `c.Flash` + `c.Redirect`.
- **Dados**: `zeta.txt` gerado no teste.
- **Passos**: escolher o arquivo e enviar.
- **Resultado esperado**: a barra vai para `/fluxos/itens`, a lista tem "zeta.txt", o toast "Attached: zeta.txt" aparece e o documento não recarrega.

### TestUIRegionFormsNavigate — Formulário comum dentro da região navega no lugar (#292)

- **Jornada**: preencher e salvar; navegar e listar. **Risco**: o botão "Filtrar" e o "Salvar" recarregam enquanto os links não.
- **Pré-condições**: `/fluxos/itens` com filtro GET comum e `/fluxos/itens/novo` com `#form-simples` (POST sem `ui.Swap`), ambos dentro da região.
- **Dados**: filtro "alp"; item "eta".
- **Passos**: filtrar; voltar; ir a "New item"; salvar; voltar; avançar.
- **Resultado esperado**: o filtro vira `?q=alp` e Voltar desfaz; salvar leva a `/fluxos/itens` com "eta" e o toast uma vez, sem recarregar; Voltar não reenvia; Avançar refaz o GET do destino.

### TestUIRegionForm422 — Recusa de formulário comum na região volta com o foco no campo (#292)

- **Jornada**: preencher e salvar. **Risco**: a pessoa não vê o que errou.
- **Pré-condições**: `#form-simples`, cuja rota responde 422 com a página inteira e o campo marcado.
- **Dados**: nome vazio.
- **Passos**: salvar sem nome.
- **Resultado esperado**: o campo fica `aria-invalid="true"` e com o foco, a URL continua `/fluxos/itens/novo`, sem recarregar.

### TestUIRegionLinkRedirect — Link para endereço que mudou é um GET só, com o aviso (#292)

- **Jornada**: navegar e listar. **Risco**: pedido em dobro e aviso perdido.
- **Pré-condições**: `/fluxos/itens/antigo` faz `c.Flash` + `c.Redirect("/fluxos/itens")`; `/fluxos/itens` conta as visitas.
- **Dados**: nenhum.
- **Passos**: clicar `#ir-antigo`.
- **Resultado esperado**: a barra vai para `/fluxos/itens`, "This address moved" aparece, o contador sobe um e o documento não recarrega.

### TestUIServerDeclaresURL — O servidor diz qual endereço reconstrói a tela (#293)

- **Jornada**: navegar e listar. **Risco**: F5 e link compartilhado mostram outra coisa que a tela.
- **Pré-condições**: `/fluxos/itens/painel` com link `ui.Swap` cuja rota chama `c.ReplaceURL`, buscas GET com e sem `ui.PushHistory()`, e um POST que chama `c.PushURL("/fluxos/itens/painel?doc=7")`.
- **Dados**: documentos 1–5 e 7 (só números na query).
- **Passos**: clicar o link; buscar duas vezes em cada formulário; criar; voltar.
- **Resultado esperado**: o link deixa uma entrada nova com a URL canônica; a busca comum não cria entrada e a com `PushHistory` cria duas; o POST põe `?doc=7` na barra e Voltar reconstrói "no document".

### TestUIPrefetchOnIntent — Apontar para o link antecipa a página (#295)

- **Jornada**: navegar e listar. **Risco**: a espera de cada clique continua à vista; ou o clique pede a página duas vezes.
- **Pré-condições**: `/fluxos/pre` com `ui.Prefetch()` na região; `/fluxos/pre/alvo` conta GETs e prefetches.
- **Dados**: nenhum.
- **Passos**: parar o ponteiro em `#alvo`; clicar.
- **Resultado esperado**: um prefetch e nenhum GET no servidor; o clique troca a região sem pedido novo, o `trilha:swap` diz `prefetched: true` e o documento não recarrega.

### TestUIPrefetchNeedsIntent — Passar por cima não é intenção (#295)

- **Jornada**: navegar e listar. **Risco**: tráfego e carga no servidor por movimento de mouse.
- **Pré-condições**: `/fluxos/pre`; `#fora` com `ui.NoPrefetch()`.
- **Dados**: nenhum.
- **Passos**: passar o ponteiro por `#alvo` sem parar; parar em `#fora`; esperar 400 ms.
- **Resultado esperado**: nenhum pedido para `/fluxos/pre/alvo` nem para `/fluxos/pre/fora`.

### TestUIPrefetchExpires — Resposta velha é pedida de novo (#295)

- **Jornada**: navegar e listar. **Risco**: mostrar conteúdo desatualizado.
- **Pré-condições**: `#curto` com `ui.PrefetchTTL(300)`.
- **Dados**: nenhum.
- **Passos**: parar em `#curto`; sair; esperar 600 ms; clicar.
- **Resultado esperado**: um prefetch e um GET (o clique pediu de novo).

### TestUIPrefetchSaveData — Economia de dados desliga o prefetch (#295)

- **Jornada**: navegar e listar. **Risco**: gastar o plano de dados de quem pediu economia.
- **Pré-condições**: `navigator.connection.saveData` ligado.
- **Dados**: nenhum.
- **Passos**: parar em `#alvo`; esperar 400 ms.
- **Resultado esperado**: nenhum pedido.

### TestUIPrefetchRedirectNotKept — Prefetch redirecionado não é guardado (#295)

- **Jornada**: navegar e listar. **Risco**: a sessão expirada antecipada mostra a página errada no clique.
- **Pré-condições**: `#sai`, cuja rota redireciona para `/fluxos/semregiao`.
- **Dados**: nenhum.
- **Passos**: parar em `#sai`; clicar.
- **Resultado esperado**: um prefetch e um GET; a navegação segue o caminho normal até `/fluxos/semregiao`.

### TestUISheetOpensOnDemand — O painel abre e carrega só o corpo (#296)

- **Jornada**: interação rica. **Risco**: abrir o documento recarrega a lista e perde o lugar; ou o painel pede a página inteira.
- **Pré-condições**: `/fluxos/docs` com links `ui.SheetOpen("leitor")` na região e o `ui.Sheet` fora dela; `/fluxos/docs/{id}` responde o fragmento `leitor-body` com um `ui.Preview`.
- **Dados**: documentos 7 e 8 (texto sintético).
- **Passos**: clicar "Document 7"; clicar "Document 8"; pedir `/fluxos/docs/7` sem script.
- **Resultado esperado**: o painel abre com o foco no título, `aria-expanded="true"` no link, o corpo com o documento 7 e o quadro; o servidor vê um GET do fragmento e nenhum da página; a URL não muda; o 8 troca só o corpo; sem script o endereço responde a página inteira (200).

### TestUISheetSurvivesNavigation — O painel fica aberto enquanto a região navega (#296)

- **Jornada**: interação rica. **Risco**: o leitor de PDF recarrega a cada clique na lista.
- **Pré-condições**: painel aberto com o documento 7.
- **Dados**: nenhum.
- **Passos**: marcar o quadro; navegar no cliente para "Other list".
- **Resultado esperado**: o painel continua aberto, com o mesmo quadro, e o servidor não vê outro GET do arquivo.

### TestUISheetEscapeRestoresFocus — Esc fecha e devolve o foco (#296)

- **Jornada**: interação rica. **Risco**: quem usa teclado fica perdido depois de fechar.
- **Pré-condições**: painel aberto.
- **Dados**: nenhum.
- **Passos**: apertar Escape.
- **Resultado esperado**: o painel fecha e esvazia o corpo (o quadro sai), o foco volta ao link e o `aria-expanded` vira `false`.

### TestUISheetOnPhone — No telefone o painel ocupa a tela e fecha a gaveta (#296)

- **Jornada**: interação rica. **Risco**: painel e gaveta do `ui.Shell` disputando a mesma borda.
- **Pré-condições**: viewport 375 × 812; gaveta aberta.
- **Dados**: nenhum.
- **Passos**: abrir o documento 7.
- **Resultado esperado**: o painel tem a largura da tela e a gaveta fecha.

### TestUIDialogLoadsOnDemand — O diálogo carrega o corpo quando abre (#296)

- **Jornada**: interação rica. **Risco**: diálogo que abre vazio.
- **Pré-condições**: `ui.DialogTrigger("ver", ui.Swap("ver-body"), h.Href(...))` e `ui.Dialog("ver", …)`.
- **Dados**: documento 7.
- **Passos**: clicar "See 7".
- **Resultado esperado**: o diálogo abre com "Document 7 in a dialog", a URL não muda e o documento não recarrega.

### TestUIChatStreamsWithoutLayoutPerToken — Resposta longa do chat não força um layout por palavra (spec 178)

- **Jornada**: interação rica. **Risco**: numa resposta longa a página trava e o celular esquenta, porque cada palavra reconstrói o texto inteiro da bolha e força o navegador a recalcular o layout.
- **Pré-condições**: `/fluxos/conversa` com `ui.Chat` apontando para `/fluxos/conversa/fala`, que transmite 1500 eventos `text` e um `done`.
- **Dados**: a pergunta "tell me a long story"; a resposta é "w " repetido 1500 vezes.
- **Passos**: abrir a página; contar as leituras de `scrollHeight` do registro; enviar a pergunta; esperar a resposta inteira.
- **Resultado esperado**: a bolha tem as 1500 palavras; o registro leu `scrollHeight` menos de 150 vezes (uma por quadro, não uma por palavra).

### TestUIIslandsShareOneObserver — Muitas ilhas, um observador (spec 178)

- **Jornada**: interação rica. **Risco**: numa tela com muitas ilhas, cada mudança no documento roda um callback por ilha e a página fica lenta ao digitar ou rolar.
- **Pré-condições**: `/fluxos/ilhas` com vinte `c.Island("/ilha-contador.js", …)` e um script com nonce que conta os `observe()` no documento inteiro.
- **Dados**: contagens iniciais de 0 a 19 nas props.
- **Passos**: abrir a página; esperar as vinte ilhas montarem.
- **Resultado esperado**: as vinte ilhas mostram o botão; há exatamente um `MutationObserver` observando o documento inteiro.

### TestUIComboboxLoadsOnDemand — O combobox carrega o próprio script só onde existe (spec 178)

- **Jornada**: preencher e salvar um formulário. **Risco**: o campo de busca com sugestões morre — digita-se e nada aparece, ou a escolha pelo teclado não chega ao valor enviado — ou toda página paga o download de um componente que não tem.
- **Pré-condições**: `/fluxos/dica` sem combobox; `/fluxos/combo` com `ui.Combobox` de lista curta (Porto Alegre, Palmas, Recife).
- **Dados**: a letra "p".
- **Passos**: abrir `/fluxos/dica`; abrir `/fluxos/combo`; digitar "p" no campo; seta para baixo; Enter.
- **Resultado esperado**: `/fluxos/dica` não baixou `ui.combo.js`; `/fluxos/combo` baixou `ui.combo.js?v=…`; a lista abre, o valor escondido fica `poa` e o campo mostra "Porto Alegre".

### TestUIAppLinkColourBeatsTheKitBase — A cor que o app dá a um link vale (#327)

- **Jornada**: usar a navegação do app (abas, chips de idioma). **Risco**: o kit descarta em silêncio a cor declarada pelo app e o link fica ilegível (texto na cor do fundo do chip ativo).
- **Pré-condições**: `/fluxos/chip` com `<a class="chip is-active">` sob a base do kit, sem CSS próprio do app.
- **Dados**: uma folha do app, carregada depois do kit, com `.chip.is-active { color: rgb(1, 2, 3) }`.
- **Passos**: abrir a página; adotar a folha do app; ler a cor computada do link.
- **Resultado esperado**: a cor do link é `rgb(1, 2, 3)`; a regra base do kit tem especificidade zero.

### TestUIHiddenBeatsTheKitDisplay — `hidden` esconde qualquer classe do kit (#336)

- **Jornada**: interação rica. **Risco**: o conteúdo de reserva aparece junto com a ilha, ou um botão que ainda não vale fica clicável.
- **Pré-condições**: `/fluxos/oculto` com `ui-stack` e `ui-btn` marcados `hidden`, e um `ui-stack` com `hidden="until-found"`.
- **Dados**: textos fixos da página.
- **Passos**: abrir a página; ler o `display` calculado; tirar o `hidden` da pilha por script.
- **Resultado esperado**: os dois primeiros têm `display: none`; o `until-found` continua `flex`; sem o atributo a pilha volta a `flex`.

### TestUIHeaderKeepsTheBackgroundHue — A barra de cima tem a cor do fundo do tema (#335)

- **Jornada**: interação rica. **Risco**: o app com tema próprio aparece com a barra rosada em toda tela.
- **Pré-condições**: `/fluxos/oculto` com um `.ui-header` sob `--background: #faf5ef`.
- **Dados**: a cor `#faf5ef`.
- **Passos**: abrir a página; pintar um pixel branco com a cor calculada da barra por cima; ler o pixel.
- **Resultado esperado**: vermelho > verde > azul, como no fundo do tema.

### TestUIRelaxedPolicyStaysOnThePage — A política relaxada não atravessa a navegação no cliente (#341)

- **Jornada**: segurança percebida. **Risco**: a permissão de uma página segue quem navega para as outras, ou a página que pediu não a recebe.
- **Pré-condições**: `/fluxos/nav` e `/fluxos/nav/wasm` com a mesma região `ui.Navigate`; só a segunda chama `c.AllowWasm()`.
- **Dados**: o menor módulo WebAssembly válido (8 bytes).
- **Passos**: compilar em `/fluxos/nav`; clicar no link para a página com wasm; compilar; voltar pelo link; compilar.
- **Resultado esperado**: recusado, aceito, recusado.

### TestUIIsolatedPageRunsWorkerAndWasm — A tela cheia roda worker e WebAssembly isolada (#341)

- **Jornada**: interação rica. **Risco**: o jogo não abre: o navegador não inicia o worker de uma página isolada quando o arquivo dele não traz o próprio cabeçalho.
- **Pré-condições**: `examples/blog` em produção, com `/tela-sim.js` em `Config.Workers`.
- **Dados**: `tela.wasm`, uma soma.
- **Passos**: abrir `/tela`; esperar o worker responder.
- **Resultado esperado**: `crossOriginIsolated` verdadeiro na página e no worker; o canvas no lugar da reserva; nenhuma recusa da CSP.

### TestUIWebSocketUnderTheDefaultPolicy — A partida em tempo real abre com a política padrão (#339, #340)

- **Jornada**: interação rica. **Risco**: a pessoa entra e a arena fica parada, porque o navegador recusou a conexão ou o laço não anda.
- **Pré-condições**: `examples/tempo-real` em produção, sem `CSPExtra`.
- **Dados**: jogador "ana", sala `central`.
- **Passos**: escrever o nome; entrar; esperar os quadros.
- **Resultado esperado**: "1 na arena"; o passo da simulação passa de 30; nenhuma recusa da CSP.

### TestUIBundledIslandLoadsItsPieces — A ilha com pacote do npm abre inteira e na versão certa (#338)

- **Jornada**: interação rica. **Risco**: um pedaço chega sem versão e, depois de um deploy, a página nova roda metade do código velho; ou a cena fica morta sem dizer por quê.
- **Pré-condições**: `examples/ilha-empacotada` em produção, com o `public/islands/` commitado e sem node.
- **Dados**: um cubo do three.js.
- **Passos**: abrir a página; conferir que a luz não foi baixada; apertar "Pôr luz". No motor sem WebGL, ler o aviso.
- **Resultado esperado**: "Com luz.", com o pedaço baixado só no clique; todo arquivo de `/islands/` e de `/modelos/` com `?v=` e baixado uma vez só, inclusive a geometria e a textura que o `.gltf` cita (#343, #345); nenhuma recusa da CSP. Sem WebGL, o aviso no lugar da cena.

### TestUILazyIslandWaitsForTheScroll — A ilha abaixo da dobra só baixa quando chega perto (#345)

- **Jornada**: interação rica. **Risco**: quem só lê o começo da página paga o download do que não viu; ou a ilha nunca monta.
- **Pré-condições**: `/fluxos/tardia`, com a ilha marcada com `trilha.IslandLazy` depois de 300 linhas.
- **Dados**: contador começando em 5.
- **Passos**: abrir; conferir que o módulo não foi pedido; rolar até a ilha.
- **Resultado esperado**: nenhum pedido do módulo antes da rolagem; depois dela, a ilha montada.

### TestUIGoIslandAgreesWithTheServer — A previsão da ilha é a resposta do servidor (#342)

- **Jornada**: interação rica. **Risco**: a tela mostra um estado e o servidor grava outro, e a pessoa vê o jogo pular.
- **Pré-condições**: `examples/ilha-go` em produção, com o `trilha wasm build` feito.
- **Dados**: um corpo em (0,5; 0,5) com velocidade.
- **Passos**: abrir; apertar "Dar 30 passos" duas vezes.
- **Resultado esperado**: "O servidor confirmou.", bit a bit; o `.wasm` com `?v=`; nenhuma recusa da CSP.
