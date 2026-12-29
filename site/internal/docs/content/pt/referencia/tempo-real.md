---
title: Tempo real
description: Ctx.Socket, o pacote room e o App.Service — um WebSocket aberto com segurança, pessoas na mesma sala, um laço de ritmo fixo, e tudo isso terminando com o app.
---

Uma conexão que fica aberta traz quatro perguntas que um pedido nunca faz: quem pode abrir, quantas, quem fica sabendo do quê, e como termina. O `examples/tempo-real` responde com um jogo pequeno: dois jogadores num quadrado, trinta passos por segundo, o servidor no comando.

## Você precisa disto?

| Você precisa | Use |
|---|---|
| o servidor avisa, o navegador escuta | [SSE](/pt/referencia/vivo): HTTP comum, reconecta sozinho, sem biblioteca |
| os dois falam, muitas vezes por segundo, ou em binário | um WebSocket e o `Ctx.Socket` |
| as pessoas se veem | o pacote `room`, sobre qualquer um dos dois |

## Ctx.Socket

O Trilha guarda a conexão e uma biblioteca fala o protocolo. `go get github.com/coder/websocket` no **seu** `go.mod`; qualquer outra que receba um `http.ResponseWriter` serve igual. O menor completo:

```go
func GET(c *trilha.Ctx) error {
	quem, ok := c.Signed("jogador")
	if !ok {
		return &trilha.HTTPError{Code: 401, Message: "entre primeiro"}
	}
	s, err := c.Socket(trilha.SocketOpts{Key: quem, MaxPerKey: 3})
	if err != nil {
		return err // 403 para outra origem, 429 acima do limite, 503 no encerramento
	}
	defer s.Done()
	conn, err := websocket.Accept(c.Writer(), c.Request(), nil)
	if err != nil {
		return nil // o Accept já respondeu
	}
	defer conn.CloseNow()
	conn.SetReadLimit(1 << 10)
	s.OnEnd(func(code int, reason string) { conn.Close(websocket.StatusCode(code), reason) })
	for {
		tipo, msg, err := conn.Read(s.Context())
		if err != nil {
			return nil
		}
		if err := conn.Write(s.Context(), tipo, msg); err != nil {
			return nil
		}
	}
}
```

O middleware da pasta já rodou, então o `auth` protege esta rota como qualquer outra: sem sessão é 401, antes de abrir qualquer coisa.

| `SocketOpts` | O que faz |
|---|---|
| `Origins []string` | outras origens permitidas, inteiras: `https://app.example.com`. O próprio host do app sempre é |
| `Key string`, `MaxPerKey int` | quem está conectando e quantas conexões pode ter; acima, 429 |
| `Messages RateLimit` | uma ficha por chamada de `s.Allow()`; false é um cliente mandando mais do que pode |
| `Check func(ctx) error`, `CheckEvery` | perguntado a cada minuto se a conexão pode ficar; um erro a encerra com 1008. A sessão que valia no handshake expira com o socket aberto |

O tamanho da mensagem é da biblioteca: o `conn.SetReadLimit` fecha com 1009.

A **Origin** é conferida porque nada mais é. O navegador manda o cookie da sessão num handshake iniciado por qualquer site, sem preflight de CORS antes, e um `GET` não leva token CSRF. Outra origem recebe 403 e um evento de segurança `origin`. Um pedido sem o cabeçalho não é um navegador; quem o barra é a sessão.

O `s.Context()` vai em toda leitura e escrita: ele é cancelado quando a conexão tem de terminar. O `s.OnEnd` é como a biblioteca a fecha com um código, e o `s.End(codigo, motivo)` é você decidindo isso, com `trilha.SocketGoingAway` (1001), `trilha.SocketPolicy` (1008) ou qualquer código do protocolo. Depois dele, o `context.Cause(s.Context())` é `trilha.ErrSocketClosed`. O `defer s.Done()` devolve o lugar.

A página não precisa de nada na política: o `connect-src 'self'` cobre `ws:` e `wss:` do mesmo host nos navegadores que o kit suporta. O Safari antigo (há relatos até o 15.3) não cobria; para ele, acrescente o endereço `wss://` com `Security.CSPExtra`.

### Num teste

Um handshake precisa de uma conexão de verdade, então o cliente serve o app numa porta local e entrega o que o `Dial` recebe — o endereço e os cabeçalhos, com os cookies dele e a `Origin` do próprio app:

```go
c := trilha.NewTestClient(t, newApp())
url, header := c.WebSocket("/eco", trilha.WithSigned("jogador", "ana"))
conn, _, err := websocket.Dial(ctx, url, &websocket.DialOptions{HTTPHeader: header})
```

O `trilha.WithHeader("Origin", "https://evil.example")` é como um teste prova a recusa. O `trilha dev` repassa o upgrade sem nada a configurar.

## Salas

`import "github.com/emersonjoe/trilha/room"` — quem está ligado à mesma coisa, e a goroutine que a faz andar. Uma sala aparece com o primeiro membro e some com o último:

```go
var Matches = room.New(room.Options[string, []byte]{
	Run:    run,
	Linger: 10 * time.Second,
	Slow:   room.DropOldest,
})

func run(ctx context.Context, r *room.Room[string, []byte]) error {
	var g game
	return r.Loop(ctx, time.Second/30, func(tick uint64) error {
		for _, said := range r.Inbox() {
			g.command(said.From.Who(), said.Msg)
		}
		g.step()
		r.Broadcast(g.snapshot())
		return nil
	})
}

func Setup(a *trilha.App) error {
	Matches.Attach(a, "matches")
	return nil
}
```

A rota entra, leva a fila para a conexão e entrega o que lê:

```go
m, err := Matches.Join(matchID, user.ID)
if err != nil {
	return err
}
defer m.Leave()
// numa goroutine: da sala para a conexão
for msg := range m.C() { … }
// no laço de leitura: da conexão para a sala
m.Say(msg)
```

| `Options` | Padrão | O que faz |
|---|---|---|
| `Run` | — | a vida de uma sala; quando retorna, a sala acabou e os membros terminam com `ErrClosed`. Um panic encerra só aquela sala |
| `Linger` | 0 | quanto uma sala vazia espera alguém voltar: recarregar a página não é o fim da partida |
| `Buffer` | 32 | mensagens esperando por um membro, e vindas de um membro |
| `Slow` | `DropOldest` | o que uma fila cheia faz |
| `MaxMembers` | — | acima, o `Join` responde `ErrFull` |
| `OnePerWho` | false | entrar de novo encerra a conexão mais velha com `ErrReplaced` e fica com o lugar dela, mesmo na sala cheia: para um jogo, em que duas abas comandariam um herói. Tire o nome da sessão, ou qualquer um derruba qualquer um |

O `r.Presence()` lista quem está na sala, uma vez cada, por ordem de chegada. `h.Broadcast(chave, msg)`, `h.Presence(chave)`, `h.Room(chave)` e `h.Keys()` são para uma rota que não está nela — o aviso do administrador, a lista de partidas abertas. O `Member.Send` enfileira só para um membro. Um `Run` que espera pelos membros, e não pelo relógio, faz `select` em `r.Arrived()`.

### Ordem, e quem não acompanha

Todo membro recebe as mensagens na ordem em que o `Broadcast` foi chamado, a mesma para todos. O `Broadcast` nunca espera: um membro com a fila cheia perde a mensagem **mais antiga** com `DropOldest`, certo quando cada mensagem é o estado inteiro; com `Disconnect` ele sai com `ErrSlow`, certo quando uma mensagem perdida o deixa errado. Troca de ordem, em nenhum dos dois.

Uma sala que manda diferenças com `DropOldest` precisa mandar o estado inteiro a quem perdeu uma. Quem escreve vê isso no `m.Dropped()`, que conta o que este membro perdeu, e pede com `m.Say`; o `Run` responde com `said.From.Send`.

Entre dois membros, a ordem do `Inbox` é a da rede. Para repetir uma sala, grave o que o `Inbox` deu em cada passo, e não o que cada conexão recebeu.

### O laço

O `r.Loop` roda o passo num ritmo fixo que não deriva: um atraso é pago com passos seguidos, até cinco, e o que se deve além disso é perdoado e contado. Um passo é sempre o mesmo tanto de tempo simulado. O `r.LoopWith(ctx, room.Loop{…}, passo)` recebe os outros ajustes — `MaxSteps`, `Took` e `Skipped`, que avisa a sala dos passos perdoados — e mantém as métricas. O `room.Loop{…}.Run` é a mesma coisa fora de uma sala, com um `Clock` para trocar num teste.

## App.Service

Trabalho que vive enquanto o processo vive — um consumidor, quem escuta o banco, as salas acima. Começa depois do `Setup`, quando o app começa a servir:

```go
a.Service("prices", func(ctx context.Context) error {
	for {
		if err := follow(ctx); ctx.Err() != nil {
			return nil
		} else if err != nil {
			a.Logger().Warn("prices", "err", err)
			time.Sleep(time.Second)
		}
	}
})
```

Devolver um erro, ou dar panic, é ter **morrido**: o log diz por quê e a sonda de prontidão falha com `service:<nome>`, o que tira a instância do balanceador. Ele não é iniciado de novo; o laço acima é essa decisão escrita. Devolver `nil` é ter terminado.

Um app montado pelo `Handler`, e um teste, chamam `a.StartServices()` por conta própria. Para trabalho com fim, veja [task](/pt/referencia/task).

## A saída

No SIGTERM: nenhuma conexão nova (503), todo socket fechado com 1001, depois os serviços cancelados e esperados, depois os ganchos do `OnShutdown` — então o pool que um gancho fecha ainda está aberto para eles. Os sockets e os serviços têm um `Timeouts.Shutdown` cada; um cliente que não responde ao fechamento é cortado na metade dele. No navegador, reconecte com um atraso que tenha sorteio, ou um deploy traz todo mundo de volta no mesmo segundo.

## Mais de uma instância

As salas vivem na memória de um processo, e um deploy as encerra. Com duas réplicas, as pessoas de uma sala têm de cair na mesma: faça o balanceador escolher pelo caminho (`/ws/<sala>`), ou ponha um intermediário — NATS, Redis, `LISTEN/NOTIFY` — entre elas e dê `Broadcast` no que chega dele. O segundo serve à sala que só repassa; uma sala com `Run` tem um dono só, e apenas o primeiro garante isso.

## Métricas

| Série | Tipo | Rótulos |
|---|---|---|
| `trilha_sockets_open` | medidor | `route` |
| `trilha_rooms_open` | medidor | `hub` |
| `trilha_room_members` | medidor | `hub` |
| `trilha_room_dropped_total` | contador | `hub` |
| `trilha_room_step_seconds` | histograma | `hub` |
| `trilha_room_steps_skipped_total` | contador | `hub` |

Nenhum rótulo leva a chave da sala: seria uma série nova por partida, para sempre. O `trilha_room_steps_skipped_total` acima de zero é uma máquina que não sustenta o ritmo.
