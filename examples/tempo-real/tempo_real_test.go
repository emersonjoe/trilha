package main

import (
	"bytes"
	"context"
	"encoding/binary"
	"io"
	"log/slog"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"

	"github.com/emersonjoe/trilha"
)

const tokenMetricas = "0123456789abcdef0123456789abcdef"

func novoApp(t *testing.T) *trilha.App {
	t.Helper()
	t.Setenv("TRILHA_ENV", "prod")
	t.Setenv("TRILHA_SECRET", strings.Repeat("s", 40))
	t.Setenv("TRILHA_METRICS", "/metrics")
	t.Setenv("TRILHA_OBS_TOKEN", tokenMetricas)
	a := newApp()
	a.Config().Logger = slog.New(slog.NewTextHandler(io.Discard, nil))
	return a
}

// discar abre o WebSocket com o cookie que o cliente tem, e devolve o status
// do handshake quando ele é recusado.
func discar(t *testing.T, c *trilha.TestClient, rota string, opts ...trilha.TestOption) (*websocket.Conn, int) {
	t.Helper()
	url, header := c.WebSocket(rota, opts...)
	conn, res, err := websocket.Dial(prazo(t), url, &websocket.DialOptions{HTTPHeader: header})
	if err != nil {
		if res == nil {
			t.Fatal(err)
		}
		return nil, res.StatusCode
	}
	t.Cleanup(func() { conn.CloseNow() })
	return conn, res.StatusCode
}

func prazo(t *testing.T) context.Context {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	t.Cleanup(cancel)
	return ctx
}

func ler(t *testing.T, conn *websocket.Conn) []byte {
	t.Helper()
	_, msg, err := conn.Read(prazo(t))
	if err != nil {
		t.Fatal(err)
	}
	return msg
}

func TestEcoBinario(t *testing.T) {
	c := trilha.NewTestClient(t, novoApp(t))
	conn, _ := discar(t, c, "/eco", trilha.WithSigned("jogador", "ana"))
	quero := []byte{0, 1, 0xff, 0x80, 0}
	if err := conn.Write(prazo(t), websocket.MessageBinary, quero); err != nil {
		t.Fatal(err)
	}
	if got := ler(t, conn); !bytes.Equal(got, quero) {
		t.Fatalf("%v", got)
	}
	// Acima do limite a conexão fecha com 1009, e não guarda a mensagem.
	_ = conn.Write(prazo(t), websocket.MessageBinary, make([]byte, 2<<10))
	if _, _, err := conn.Read(prazo(t)); websocket.CloseStatus(err) != websocket.StatusMessageTooBig {
		t.Fatalf("queria 1009: %v", err)
	}
}

func TestQuemNaoAbre(t *testing.T) {
	c := trilha.NewTestClient(t, novoApp(t))
	ana := trilha.WithSigned("jogador", "ana")
	for nome, caso := range map[string]struct {
		opts []trilha.TestOption
		want int
	}{
		"sem sessão":   {nil, 401},
		"outra origem": {[]trilha.TestOption{ana, trilha.WithHeader("Origin", "https://evil.example")}, 403},
		"forjado":      {[]trilha.TestOption{trilha.WithCookie("jogador", "ana|9999999999|x")}, 401},
		"da casa":      {[]trilha.TestOption{ana}, 101},
	} {
		if _, got := discar(t, c, "/ws?sala=x", caso.opts...); got != caso.want {
			t.Errorf("%s: %d, queria %d", nome, got, caso.want)
		}
	}
	discar(t, c, "/eco", ana)
	discar(t, c, "/eco", ana)
	if _, got := discar(t, c, "/eco", ana); got != 429 {
		t.Errorf("a quarta conexão da mesma pessoa: %d", got)
	}
}

// quadro lê o que a arena manda.
func quadro(b []byte) (passo uint32, pontos map[string][2]uint16) {
	pontos = map[string][2]uint16{}
	i := 5
	for n := 0; n < int(b[4]); n++ {
		t := int(b[i])
		nome := string(b[i+1 : i+1+t])
		i += 1 + t
		pontos[nome] = [2]uint16{binary.LittleEndian.Uint16(b[i:]), binary.LittleEndian.Uint16(b[i+2:])}
		i += 4
	}
	return binary.LittleEndian.Uint32(b), pontos
}

// Dois jogadores na mesma sala: um anda, o outro vê, a trinta passos por
// segundo — e um terceiro que não lê nada não atrasa ninguém. No fim o app sai:
// todos recebem 1001, o contador volta a zero e o laço para.
func TestPartidaComDoisJogadores(t *testing.T) {
	a := novoApp(t)
	a.Config().Timeouts.Shutdown = 2 * time.Second
	a.StartServices()
	c := trilha.NewTestClient(t, a)
	ana, _ := discar(t, c, "/ws?sala=final", trilha.WithSigned("jogador", "ana"))
	bia, _ := discar(t, c, "/ws?sala=final", trilha.WithSigned("jogador", "bia"))
	discar(t, c, "/ws?sala=final", trilha.WithSigned("jogador", "parado")) // nunca lê

	for i := 0; i < 5; i++ {
		if err := ana.Write(prazo(t), websocket.MessageBinary, []byte("l")); err != nil {
			t.Fatal(err)
		}
	}
	var primeiro, ultimo uint32
	comeco := time.Now()
	for n := 0; ; n++ {
		passo, pontos := quadro(ler(t, bia))
		if n == 0 {
			primeiro, comeco = passo, time.Now()
		} else if passo <= ultimo {
			t.Fatalf("o passo voltou: %d depois de %d", passo, ultimo)
		}
		ultimo = passo
		if time.Since(comeco) > time.Second && pontos["ana"] == [2]uint16{540, 500} && len(pontos) == 3 {
			break
		}
		if time.Since(comeco) > 8*time.Second {
			t.Fatalf("a bia nunca viu a ana chegar: %v", pontos)
		}
	}
	ritmo := float64(ultimo-primeiro) / time.Since(comeco).Seconds()
	if ritmo < 24 || ritmo > 36 {
		t.Errorf("%.1f passos por segundo", ritmo)
	}

	metricas := func() string {
		return c.Get("/metrics", trilha.WithHeader("Authorization", "Bearer "+tokenMetricas)).WantStatus(200).Body.String()
	}
	for _, want := range []string{`trilha_sockets_open{route="/ws"} 3`, `trilha_rooms_open{hub="partidas"} 1`,
		`trilha_room_members{hub="partidas"} 3`, `trilha_room_step_seconds_count{hub="partidas"}`} {
		if got := metricas(); !strings.Contains(got, want) {
			t.Errorf("falta %s em\n%s", want, got)
		}
	}

	go func() { // quem lê responde ao fechamento
		for {
			if _, _, err := ana.Read(context.Background()); err != nil {
				return
			}
		}
	}()
	fim := make(chan error, 1)
	go func() { fim <- a.RunShutdown() }()
	for {
		if _, _, err := bia.Read(prazo(t)); err != nil {
			if websocket.CloseStatus(err) != websocket.StatusGoingAway {
				t.Errorf("a saída tem de ser 1001: %v", err)
			}
			break
		}
	}
	if err := <-fim; err != nil {
		t.Errorf("quem não responde é cortado, e não segura a saída: %v", err)
	}
	for _, want := range []string{`trilha_sockets_open{route="/ws"} 0`, `trilha_rooms_open{hub="partidas"} 0`} {
		if got := metricas(); !strings.Contains(got, want) {
			t.Errorf("depois da saída falta %s em\n%s", want, got)
		}
	}
}

func TestEntrarPelaPagina(t *testing.T) {
	c := trilha.NewTestClient(t, novoApp(t))
	page := c.Get("/").WantStatus(200)
	c.SubmitForm(page, "form", url.Values{"nome": {"ana"}}).WantStatus(303)
	c.Get("/").WantStatus(200).WantContains("Arena de ana", `/arena.js?v=`)
}
