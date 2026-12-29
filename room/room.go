// Package room keeps the people connected to the same thing — a match, a
// document, an auction — and tells all of them what happens in it.
//
//	var Matches = room.New(room.Options[string, []byte]{
//		Run: func(ctx context.Context, r *room.Room[string, []byte]) error {
//			var g game
//			return r.Loop(ctx, time.Second/30, func(tick uint64) error {
//				for _, said := range r.Inbox() {
//					g.command(said.From.Who(), said.Msg)
//				}
//				g.step()
//				r.Broadcast(g.snapshot())
//				return nil
//			})
//		},
//	})
//
//	func Setup(a *trilha.App) error { Matches.Attach(a, "matches"); return nil }
//
// It knows nothing of the transport: a Member is a bounded queue, and what
// drains it writes to a WebSocket or to an event stream alike.
//
// # Order
//
// Every member of a room receives its messages in the order Broadcast was
// called, and that order is the same for all of them. A slow member may miss
// messages (see Slow), never see two of them swapped. Between two rooms there
// is no order.
//
// # One process
//
// The rooms live in the memory of one process. With two replicas, the people
// of one room have to land on the same one: route by the room's key in the
// balancer (consistent hashing over the path), or put a broker between the
// replicas and Broadcast what comes from it. A deploy ends every room.
package room

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"runtime/debug"
	"slices"
	"sync"
	"sync/atomic"
	"time"

	"github.com/emersonjoe/trilha"
)

// Slow is what happens to a member whose queue is full: its connection drains
// more slowly than the room speaks.
type Slow int

const (
	// DropOldest throws away the oldest message waiting and keeps the member.
	// Right when each message replaces the one before — a snapshot, a cursor.
	DropOldest Slow = iota
	// Disconnect ends the member with ErrSlow. Right when a message lost is a
	// state gone wrong — an edit, a delta: it comes back and starts over.
	Disconnect
)

var (
	// ErrSlow ended a member whose queue filled up, under Disconnect.
	ErrSlow = errors.New("room: the member did not keep up")
	// ErrReplaced ended a member whose who joined again, under OnePerWho.
	ErrReplaced = errors.New("room: the same person joined again")
	// ErrClosed ended a member because its room did: Run returned, or the hub
	// is closing. Join answers it too, after Close.
	ErrClosed = errors.New("room: closed")
	// ErrFull is Join on a room that has Options.MaxMembers already.
	ErrFull = errors.New("room: full")
)

// Options configures a Hub. K names a room and M is what travels in it.
type Options[K comparable, M any] struct {
	// Run is the life of one room. It starts with the first member, in a
	// goroutine of its own, and its ctx is cancelled when the last one left
	// (after Linger) or the hub closes. When it returns the room is over and
	// whoever is in it is ended with ErrClosed; an error or a panic is that
	// plus a line in the log, and no other room notices. Nil is a room that
	// only relays.
	Run func(ctx context.Context, r *Room[K, M]) error
	// Linger keeps an empty room alive this long, so that a page reload or a
	// network blink does not end a match.
	Linger time.Duration
	// Buffer is how many messages wait for one member, and how many of one
	// member's wait for the room (default 32).
	Buffer int
	// Slow is what a full buffer does.
	Slow Slow
	// OnePerWho keeps one member per who: joining again ends the older one
	// with ErrReplaced and takes its place, even in a full room. It is what a
	// game wants — two tabs would command one hero, and the ghost of a dropped
	// connection would hold the seat of whoever is coming back. who then has
	// to come from the session: with a name the client picks, anybody throws
	// anybody out.
	OnePerWho bool
	// MaxMembers is how many members a room takes (0 = no limit).
	MaxMembers int
	// Logger reports the rooms that failed; Attach fills it in.
	Logger *slog.Logger
}

// Hub is a set of rooms of the same kind, one per key. Rooms appear with
// their first member and go away with the last.
type Hub[K comparable, M any] struct {
	o Options[K, M]

	mu     sync.Mutex
	rooms  map[K]*Room[K, M]
	closed bool
	wg     sync.WaitGroup // the Runs
	m      *metrics
}

// New builds a hub. It starts nothing, so it belongs at package level.
func New[K comparable, M any](o Options[K, M]) *Hub[K, M] {
	if o.Buffer <= 0 {
		o.Buffer = 32
	}
	if o.Logger == nil {
		o.Logger = slog.Default()
	}
	return &Hub[K, M]{o: o, rooms: map[K]*Room[K, M]{}}
}

// Attach ties the hub to the app, in Setup: the shutdown closes the rooms and
// waits for their Runs, as the service name, and the metrics carry hub=name.
// A hub that a previous app closed opens again, because a hub at package level
// outlives the app of one test.
func (h *Hub[K, M]) Attach(a *trilha.App, name string) {
	h.mu.Lock()
	h.o.Logger = a.Logger()
	h.m = newMetrics(a.Metrics(), name)
	h.closed = false
	h.mu.Unlock()
	a.Service(name, func(ctx context.Context) error {
		<-ctx.Done()
		h.Close()
		return nil
	})
}

// Join puts who in the room of key, creating the room if it is the first. who
// is what Presence lists; the same who may join twice, as two tabs do, unless
// Options.OnePerWho. Leave has to be called, so defer it.
func (h *Hub[K, M]) Join(key K, who string) (*Member[K, M], error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.closed {
		return nil, ErrClosed
	}
	r := h.rooms[key]
	if r == nil {
		r = &Room[K, M]{hub: h, key: key, m: h.m, arrived: make(chan struct{}, 1)}
		r.ctx, r.cancel = context.WithCancel(context.Background())
		h.rooms[key] = r
		r.m.rooms(1)
		if h.o.Run != nil {
			h.wg.Add(1)
			go h.run(r)
		}
	}
	m := &Member[K, M]{room: r, who: who, c: make(chan M, h.o.Buffer), done: make(chan struct{})}
	r.mu.Lock()
	defer r.mu.Unlock()
	if h.o.OnePerWho {
		for _, old := range r.members {
			if old.who == who {
				r.remove(old, ErrReplaced)
				break
			}
		}
	}
	if h.o.MaxMembers > 0 && len(r.members) >= h.o.MaxMembers {
		return nil, ErrFull
	}
	r.members = append(r.members, m)
	r.m.members(1)
	if r.idle != nil { // somebody came back in time
		r.idle.Stop()
		r.idle = nil
	}
	return m, nil
}

// Broadcast sends msg to everybody in the room of key, and answers how many
// that was; 0 when there is no such room.
func (h *Hub[K, M]) Broadcast(key K, msg M) int {
	if r := h.Room(key); r != nil {
		return r.Broadcast(msg)
	}
	return 0
}

// Presence lists who is in the room of key, once each, in order of arrival.
func (h *Hub[K, M]) Presence(key K) []string {
	if r := h.Room(key); r != nil {
		return r.Presence()
	}
	return nil
}

// Room returns the open room of key, or nil.
func (h *Hub[K, M]) Room(key K) *Room[K, M] {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.rooms[key]
}

// Keys lists the open rooms, in no order.
func (h *Hub[K, M]) Keys() []K {
	h.mu.Lock()
	defer h.mu.Unlock()
	out := make([]K, 0, len(h.rooms))
	for k := range h.rooms {
		out = append(out, k)
	}
	return out
}

// Close ends every room, refuses new ones and waits for the Runs. Attach
// calls it on shutdown.
func (h *Hub[K, M]) Close() {
	h.mu.Lock()
	h.closed = true
	open := make([]*Room[K, M], 0, len(h.rooms))
	for _, r := range h.rooms {
		open = append(open, r)
	}
	h.mu.Unlock()
	for _, r := range open {
		h.end(r)
	}
	h.wg.Wait()
}

func (h *Hub[K, M]) run(r *Room[K, M]) {
	defer h.wg.Done()
	err := func() (err error) {
		defer func() {
			if v := recover(); v != nil {
				err = fmt.Errorf("panic: %v\n%s", v, debug.Stack())
			}
		}()
		return h.o.Run(r.ctx, r)
	}()
	if err != nil && !(r.ctx.Err() != nil && errors.Is(err, context.Canceled)) {
		h.o.Logger.Error("room: ended with an error", "room", r.key, "err", err)
	}
	h.end(r)
}

// end takes r out of the hub — the next Join of the key opens another room —
// and ends whoever is still in it.
func (h *Hub[K, M]) end(r *Room[K, M]) {
	h.mu.Lock()
	h.drop(r)
	h.mu.Unlock()
	r.mu.Lock()
	for len(r.members) > 0 {
		r.remove(r.members[0], ErrClosed)
	}
	r.mu.Unlock()
}

// drop forgets r and cancels its Run; h.mu is held. The same key may already
// name another room, which stays.
func (h *Hub[K, M]) drop(r *Room[K, M]) {
	if h.rooms[r.key] == r {
		delete(h.rooms, r.key)
		r.m.rooms(-1)
	}
	r.cancel()
}

// left is what follows a member leaving: an empty room ends, now or after
// Linger.
func (h *Hub[K, M]) left(r *Room[K, M]) {
	h.mu.Lock()
	defer h.mu.Unlock()
	r.mu.Lock()
	defer r.mu.Unlock()
	if len(r.members) > 0 || h.rooms[r.key] != r {
		return
	}
	if h.o.Linger <= 0 || h.closed {
		h.drop(r)
		return
	}
	if r.idle != nil {
		r.idle.Stop()
	}
	var t *time.Timer
	t = time.AfterFunc(h.o.Linger, func() {
		h.mu.Lock()
		defer h.mu.Unlock()
		r.mu.Lock()
		defer r.mu.Unlock()
		if r.idle == t { // nobody joined since
			h.drop(r)
		}
	})
	r.idle = t
}

// Room is one open room, as its Run sees it.
type Room[K comparable, M any] struct {
	hub    *Hub[K, M]
	key    K
	ctx    context.Context
	cancel context.CancelFunc
	m      *metrics

	mu      sync.Mutex // taken after hub.mu, never before
	members []*Member[K, M]
	idle    *time.Timer
	inbox   []Said[K, M]
	arrived chan struct{} // holds one signal: the inbox is not empty
}

// Said is what one member said to the room.
type Said[K comparable, M any] struct {
	From *Member[K, M]
	Msg  M
}

// Inbox takes what the members said since the last call, in the order it
// arrived. A loop of fixed steps asks once per step. The order between two
// members is the network's and the scheduler's, so to replay a room record what
// Inbox gave each step, and not what the connections received.
func (r *Room[K, M]) Inbox() []Said[K, M] {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := r.inbox
	r.inbox = nil
	for _, s := range out {
		s.From.said = 0
	}
	return out
}

// Arrived has a signal when the inbox has something, for a Run that waits for
// its members instead of for the clock:
//
//	for {
//		select {
//		case <-ctx.Done():
//			return nil
//		case <-r.Arrived():
//			for _, said := range r.Inbox() { … }
//		}
//	}
func (r *Room[K, M]) Arrived() <-chan struct{} { return r.arrived }

// Key is the key the room was opened with.
func (r *Room[K, M]) Key() K { return r.key }

// Broadcast sends msg to everybody in the room, and answers how many that
// was. It never waits for a member.
func (r *Room[K, M]) Broadcast(msg M) int {
	r.mu.Lock()
	n := 0
	var slow bool
	for i := 0; i < len(r.members); {
		m := r.members[i]
		if r.push(m, msg) {
			n++
			i++
			continue
		}
		r.remove(m, ErrSlow) // the next one is now at i
		slow = true
	}
	r.mu.Unlock()
	if slow {
		r.hub.left(r)
	}
	return n
}

// Presence lists who is in the room, once each, in order of arrival.
func (r *Room[K, M]) Presence() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]string, 0, len(r.members))
	seen := make(map[string]bool, len(r.members))
	for _, m := range r.members {
		if !seen[m.who] {
			seen[m.who] = true
			out = append(out, m.who)
		}
	}
	return out
}

// push queues msg for m; r.mu is held, which is what makes the order the same
// for everybody. False means m is to be disconnected.
func (r *Room[K, M]) push(m *Member[K, M], msg M) bool {
	for {
		select {
		case m.c <- msg:
			return true
		default:
		}
		r.m.dropped()
		m.dropped.Add(1)
		if r.hub.o.Slow == Disconnect {
			return false
		}
		select {
		case <-m.c:
		default: // the member read one meanwhile: there is room now
		}
	}
}

// has says whether m is still in; r.mu is held.
func (r *Room[K, M]) has(m *Member[K, M]) bool { return slices.Contains(r.members, m) }

// remove ends m; r.mu is held.
func (r *Room[K, M]) remove(m *Member[K, M], why error) bool {
	for i, o := range r.members {
		if o == m {
			r.members = append(r.members[:i:i], r.members[i+1:]...)
			m.err = why
			close(m.done)
			close(m.c) // pushes happen under r.mu, to members of the list only
			r.m.members(-1)
			return true
		}
	}
	return false
}

// Member is one connection in a room.
type Member[K comparable, M any] struct {
	room    *Room[K, M]
	who     string
	c       chan M
	done    chan struct{}
	err     error // written before done closes
	dropped atomic.Uint64
	said    int // messages of this member in the inbox; room.mu
}

// Who is the name the member joined with.
func (m *Member[K, M]) Who() string { return m.who }

// Say hands msg to the room's Run, which reads it with Room.Inbox. False when
// the member is out, or already has Options.Buffer messages waiting there: it
// sends faster than the room reads, and cannot make the room hold more.
func (m *Member[K, M]) Say(msg M) bool {
	r := m.room
	r.mu.Lock()
	defer r.mu.Unlock()
	if m.said >= r.hub.o.Buffer || !r.has(m) {
		return false
	}
	m.said++
	r.inbox = append(r.inbox, Said[K, M]{From: m, Msg: msg})
	select {
	case r.arrived <- struct{}{}:
	default:
	}
	return true
}

// C is the queue. It is closed when the member is out of the room, after what
// was already waiting, so the writer is a range over it:
//
//	for msg := range m.C() {
//		if err := conn.Write(ctx, websocket.MessageBinary, msg); err != nil {
//			return err
//		}
//	}
//	return m.Err()
func (m *Member[K, M]) C() <-chan M { return m.c }

// Done is closed when the member is out of the room, by Leave or by the room.
func (m *Member[K, M]) Done() <-chan struct{} { return m.done }

// Dropped counts the messages this member lost to a full queue since it joined.
// With DropOldest it is how the writer of a room that sends differences knows
// the state on the other side is no longer whole, and asks for all of it:
//
//	var lost uint64
//	for msg := range m.C() {
//		if n := m.Dropped(); n != lost {
//			lost = n
//			m.Say(resync) // Run answers with said.From.Send(everything)
//		}
//		…
//	}
func (m *Member[K, M]) Dropped() uint64 { return m.dropped.Load() }

// Err says why the member is out: ErrSlow, ErrReplaced, ErrClosed, or nil after Leave and
// while it is still in.
func (m *Member[K, M]) Err() error {
	select {
	case <-m.done:
		return m.err
	default:
		return nil
	}
}

// Room is the room the member joined.
func (m *Member[K, M]) Room() *Room[K, M] { return m.room }

// Send queues msg for this member alone — the state it needs on arrival — in
// order with the broadcasts. False when it is out of the room.
func (m *Member[K, M]) Send(msg M) bool {
	r := m.room
	r.mu.Lock()
	if !r.has(m) {
		r.mu.Unlock()
		return false
	}
	ok := r.push(m, msg)
	if !ok {
		r.remove(m, ErrSlow)
	}
	r.mu.Unlock()
	if !ok {
		r.hub.left(r)
	}
	return ok
}

// Leave takes the member out. Calling it again does nothing.
func (m *Member[K, M]) Leave() {
	m.room.mu.Lock()
	out := m.room.remove(m, nil)
	m.room.mu.Unlock()
	if out {
		m.room.hub.left(m.room)
	}
}
