package ws

import (
	"encoding/json"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/websocket"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// #9317: with one seat open in several tabs or devices, only the one used
// last passes by itself.

// seatUseServer is presenceServer with the seat in seat 0's first main
// phase, on the real clock, and a short takeover.
func seatUseServer(t *testing.T, takeover time.Duration) (string, *game.Game, *Room, *Hub, uuid.UUID) {
	t.Helper()
	wsURL, g, room, hub, _ := presenceServer(t)
	hub.clock = nil
	hub.seatTakeover = takeover
	hub.seatUseTick = 10 * time.Millisecond
	for range 20 {
		if g.Turn.PriorityHolder >= 0 && g.Turn.Step == game.StepPrecombatMain {
			break
		}
		if _, err := g.AdvanceStep(); err != nil {
			t.Fatal(err)
		}
	}
	return wsURL, g, room, hub, g.Seats[g.Turn.PriorityHolder].ID
}

const (
	neverYields = time.Hour
	soon        = 150 * time.Millisecond
)

// openTab dials seat as the page named tab. idleMS under 0 is a page
// nobody has used.
func openTab(t *testing.T, wsURL string, seat uuid.UUID, tab string, idleMS int) *websocket.Conn {
	t.Helper()
	conn := dialAs(t, wsURL, seat)
	t.Cleanup(func() { conn.Close() })
	readSnapshotFrame(t, conn)
	saySeatUse(t, conn, tab, true, idleMS)
	pingPong(t, conn)
	return conn
}

func saySeatUse(t *testing.T, conn *websocket.Conn, tab string, visible bool, idleMS int) {
	t.Helper()
	idle := ""
	if idleMS >= 0 {
		idle = fmt.Sprintf(`, "idle_ms": %d`, idleMS)
	}
	sendVisibility(t, conn, fmt.Sprintf(`{"visible": %v, "tab": %q%s}`, visible, tab, idle))
}

// pingPong returns the kinds of the frames up to the answer to a ping: what
// the server had to say by then. A seat_use frame reads "here" or
// "elsewhere".
func pingPong(t *testing.T, conn *websocket.Conn) []string {
	t.Helper()
	id := uuid.NewString()
	sendFrame(t, conn, protocol.Frame{V: protocol.Version, Kind: protocol.KindPing, ID: id})
	var got []string
	for {
		f := readRawFrame(t, conn)
		if f.Kind == protocol.KindPong && f.ID == id {
			return got
		}
		got = append(got, describeFrame(t, f))
	}
}

func describeFrame(t *testing.T, f protocol.Frame) string {
	t.Helper()
	if f.Kind != protocol.KindSeatUse {
		return string(f.Kind)
	}
	var p protocol.SeatUsePayload
	if err := json.Unmarshal(f.Payload, &p); err != nil {
		t.Fatal(err)
	}
	if p.Here {
		return "here"
	}
	return "elsewhere"
}

// wantFrames checks what conn has been sent since it was last asked.
func wantFrames(t *testing.T, conn *websocket.Conn, who string, want ...string) {
	t.Helper()
	if got := pingPong(t, conn); fmt.Sprint(got) != fmt.Sprint(want) {
		t.Fatalf("%s was sent %v, want %v", who, got, want)
	}
}

// listener reads a connection on its own goroutine for the rest of the
// test, so it answers the hub's pings however the test is paced.
type listener struct {
	conn  *websocket.Conn
	pongs chan string
	mu    sync.Mutex
	got   []string // the kinds of the frames other than pongs; guarded by mu
}

// listen hands conn's reads to a listener. Read conn only through it from
// then on.
func listen(t *testing.T, conn *websocket.Conn) *listener {
	t.Helper()
	l := &listener{conn: conn, pongs: make(chan string, 16)}
	_ = conn.SetReadDeadline(time.Time{})
	go func() {
		for {
			_, raw, err := conn.ReadMessage()
			if err != nil {
				return // closed at the end of the test
			}
			var f protocol.Frame
			if json.Unmarshal(raw, &f) != nil {
				l.note("undecodable")
				continue
			}
			switch f.Kind {
			case protocol.KindPong:
				l.pongs <- f.ID
			case protocol.KindSeatUse:
				var p protocol.SeatUsePayload
				switch {
				case json.Unmarshal(f.Payload, &p) != nil:
					l.note("undecodable seat_use")
				case p.Here:
					l.note("here")
				default:
					l.note("elsewhere")
				}
			default:
				l.note(string(f.Kind))
			}
		}
	}()
	return l
}

func (l *listener) note(kind string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.got = append(l.got, kind)
}

// want is wantFrames for a listened-to connection: it checks what the
// connection has been sent, up to the answer to a ping, since it was last
// asked.
func (l *listener) want(t *testing.T, who string, want ...string) {
	t.Helper()
	id := uuid.NewString()
	sendFrame(t, l.conn, protocol.Frame{V: protocol.Version, Kind: protocol.KindPing, ID: id})
	deadline := time.After(frameWait)
	for done := false; !done; {
		select {
		case got := <-l.pongs:
			done = got == id
		case <-deadline:
			t.Fatalf("%s never answered a ping", who)
		}
	}
	l.mu.Lock()
	got := l.got
	l.got = nil
	l.mu.Unlock()
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Fatalf("%s was sent %v, want %v", who, got, want)
	}
}

// awaitFrame waits for the next frame on conn and checks it.
func awaitFrame(t *testing.T, conn *websocket.Conn, who, want string) {
	t.Helper()
	if got := describeFrame(t, readRawFrame(t, conn)); got != want {
		t.Fatalf("%s was sent %q, want %q", who, got, want)
	}
}

func tryAutoPass(t *testing.T, conn *websocket.Conn, room *Room) string {
	t.Helper()
	seq := room.Seq()
	id := sendActionFrame(t, conn, protocol.ActionPayload{Type: "pass_priority", IfSeq: &seq})
	for {
		f := readRawFrame(t, conn)
		if f.ID != id {
			continue
		}
		if f.Kind == protocol.KindAck {
			return "ack"
		}
		var p protocol.ErrorPayload
		if err := json.Unmarshal(f.Payload, &p); err != nil {
			t.Fatal(err)
		}
		return p.Code
	}
}

func TestASeatOpenOnceIsToldNothing(t *testing.T) {
	wsURL, _, room, _, seat := seatUseServer(t, soon)
	a := openTab(t, wsURL, seat, "a", 0)
	saySeatUse(t, a, "a", false, 5)
	time.Sleep(2 * soon)
	saySeatUse(t, a, "a", true, 500)
	wantFrames(t, a, "the only tab")
	if got := tryAutoPass(t, a, room); got != "ack" {
		t.Fatalf("the only tab's automatic pass got %q", got)
	}
}

func TestOnlyTheDeviceUsedLastPasses(t *testing.T) {
	wsURL, _, room, _, seat := seatUseServer(t, neverYields)
	a := openTab(t, wsURL, seat, "a", -1)
	b := dialAs(t, wsURL, seat)
	defer b.Close()
	readSnapshotFrame(t, b)
	// The page that was there stays the one, and the new page's pass is
	// refused even when it left before the page was told.
	saySeatUse(t, b, "b", true, -1)
	before := room.Seq()
	if got := tryAutoPass(t, b, room); got != protocol.CodeUsedElsewhere {
		t.Fatalf("the second tab's automatic pass got %q, want %q", got, protocol.CodeUsedElsewhere)
	}
	if room.Seq() != before {
		t.Fatal("a refused pass moved the table")
	}
	wantFrames(t, a, "the first tab")

	// A click on the second makes it the one at once.
	saySeatUse(t, b, "b", true, 0)
	wantFrames(t, b, "the second tab", "here")
	wantFrames(t, a, "the first tab", "elsewhere")
	if got := tryAutoPass(t, a, room); got != protocol.CodeUsedElsewhere {
		t.Fatalf("the first tab's automatic pass got %q, want %q", got, protocol.CodeUsedElsewhere)
	}

	// A click on Next is a person's, wherever it is made.
	id := sendActionFrame(t, a, protocol.ActionPayload{Type: "pass_priority"})
	ackAfterSnapshot(t, a, id, "a pressed pass")
}

func TestTheOneInUseCanPass(t *testing.T) {
	wsURL, _, room, _, seat := seatUseServer(t, neverYields)
	openTab(t, wsURL, seat, "a", 5000)
	b := openTab(t, wsURL, seat, "b", 10)
	if got := tryAutoPass(t, b, room); got != "ack" {
		t.Fatalf("the pass of the tab used last got %q", got)
	}
}

func TestAClosedDeviceIsTakenOverFrom(t *testing.T) {
	wsURL, _, _, _, seat := seatUseServer(t, soon)
	a := openTab(t, wsURL, seat, "a", 0)
	b := openTab(t, wsURL, seat, "b", -1)
	left := time.Now()
	a.Close()
	awaitFrame(t, b, "the tab left open", "here")
	if waited := time.Since(left); waited < soon {
		t.Errorf("taken over after %v, want %v for a reload to come back in", waited, soon)
	}
}

func TestADroppedSocketKeepsItsPlace(t *testing.T) {
	wsURL, _, _, _, seat := seatUseServer(t, neverYields)
	a := openTab(t, wsURL, seat, "a", 100)
	b := openTab(t, wsURL, seat, "b", 2000)
	a.Close()
	again := openTab(t, wsURL, seat, "a", 150)
	wantFrames(t, again, "the page that dialled again")
	wantFrames(t, b, "the other tab")

	// And with the old socket still open here, as after a lost network.
	third := openTab(t, wsURL, seat, "a", 200)
	saySeatUse(t, again, "a", true, 0) // a late word from the old socket
	again.Close()
	wantFrames(t, third, "the page's third socket")
	wantFrames(t, b, "the other tab")
}

func TestAReloadKeepsItsPlace(t *testing.T) {
	wsURL, g, _, hub, seat := seatUseServer(t, neverYields)
	a := openTab(t, wsURL, seat, "a", 0)
	b := openTab(t, wsURL, seat, "b", 5000)
	a.Close()
	awaitSeatConns(t, hub, g.ID, seat, 1)
	reloaded := openTab(t, wsURL, seat, "a2", -1)
	wantFrames(t, reloaded, "the reloaded page")
	wantFrames(t, b, "the other tab")
}

// One person closing a tab and opening the table elsewhere waits for
// nothing.
func TestAPageOpenedAfterTheOnlyOneClosedIsInUse(t *testing.T) {
	wsURL, g, room, hub, seat := seatUseServer(t, neverYields)
	a := openTab(t, wsURL, seat, "a", 0)
	a.Close()
	awaitSeatConns(t, hub, g.ID, seat, 0)
	next := openTab(t, wsURL, seat, "b", -1)
	if got := tryAutoPass(t, next, room); got != "ack" {
		t.Fatalf("its automatic pass got %q", got)
	}
}

func awaitSeatConns(t *testing.T, hub *Hub, gameID, seat uuid.UUID, want int) {
	t.Helper()
	for range 500 {
		n := 0
		for _, s := range hub.LiveSockets() {
			if s.GameID == gameID && s.PlayerID == seat {
				n++
			}
		}
		if n == want {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatalf("the seat never had %d connections", want)
}

func TestAHiddenDeviceYieldsToAVisibleOne(t *testing.T) {
	wsURL, _, _, _, seat := seatUseServer(t, soon)
	a := openTab(t, wsURL, seat, "a", 0)
	b := openTab(t, wsURL, seat, "b", -1)
	saySeatUse(t, a, "a", false, 10)
	// Both sockets answer pings only while they are read.
	awaitFrame(t, b, "the visible tab", "here")
	awaitFrame(t, a, "the hidden tab", "elsewhere")
	// Back in front, it is still the one used last.
	saySeatUse(t, a, "a", true, 400)
	awaitFrame(t, a, "the tab back in front", "here")
	awaitFrame(t, b, "the other tab", "elsewhere")
}

func TestWithEveryDeviceHiddenTheOneUsedLastStays(t *testing.T) {
	wsURL, _, _, hub, seat := seatUseServer(t, soon)
	a := openTab(t, wsURL, seat, "a", 0)
	b := openTab(t, wsURL, seat, "b", -1)
	saySeatUse(t, a, "a", false, 10)
	saySeatUse(t, b, "b", false, -1)
	pingPong(t, a)
	pingPong(t, b)
	// Silence is not what this test is about, so both tabs are read all
	// the time and answer every ping. Read one after the other, a slow
	// runner left the tab used last unread for a takeover while the other
	// answered, and the hub rightly took over from it (#10444).
	la, lb := listen(t, a), listen(t, b)
	time.Sleep(3 * soon)
	la.want(t, "the tab used last")
	lb.want(t, "the other tab")
	hub.mu.RLock()
	defer hub.mu.RUnlock()
	if len(hub.seatUses) != 1 {
		t.Errorf("%d seats tracked, want 1", len(hub.seatUses))
	}
}

// A phone that slept keeps its socket open here and answers nothing.
func TestASilentDeviceIsTakenOverFrom(t *testing.T) {
	wsURL, _, _, _, seat := seatUseServer(t, soon)
	openTab(t, wsURL, seat, "a", 0) // never read again, so it answers no ping
	b := openTab(t, wsURL, seat, "b", -1)
	awaitFrame(t, b, "the tab that answers", "here")
}

// An older client names no tab: it takes no part, and stops nobody.
func TestAClientThatNamesNoTabPassesAsBefore(t *testing.T) {
	wsURL, _, room, _, seat := seatUseServer(t, neverYields)
	a := openTab(t, wsURL, seat, "a", 0)
	old := dialAs(t, wsURL, seat)
	defer old.Close()
	readSnapshotFrame(t, old)
	sendVisibility(t, old, `{"visible": true}`)
	wantFrames(t, old, "the older client")
	wantFrames(t, a, "the tab in use")
	if got := tryAutoPass(t, old, room); got != "ack" {
		t.Fatalf("the older client's automatic pass got %q", got)
	}
}

func TestSeatUseStaysInTheSeat(t *testing.T) {
	wsURL, g, _, _, seat := seatUseServer(t, neverYields)
	other := g.Seats[0].ID
	if other == seat {
		other = g.Seats[1].ID
	}
	opponent := openTab(t, wsURL, other, "o", 0)
	watcher := dialAs(t, wsURL, uuid.Nil)
	defer watcher.Close()
	readSnapshotFrame(t, watcher)
	openTab(t, wsURL, seat, "a", 100)
	openTab(t, wsURL, seat, "b", 0)
	wantFrames(t, opponent, "another seat")
	wantFrames(t, watcher, "a watcher")
}

func TestSeatUseForgetsASeatNobodyIsAt(t *testing.T) {
	wsURL, _, _, hub, seat := seatUseServer(t, soon)
	openTab(t, wsURL, seat, "a", 0).Close()
	for range 500 {
		hub.mu.RLock()
		n := len(hub.seatUses)
		hub.mu.RUnlock()
		if n == 0 {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatal("the seat is still tracked")
}

func TestAnOverlongTabNameIsRefused(t *testing.T) {
	wsURL, _, _, _, seat := seatUseServer(t, soon)
	conn := dialAs(t, wsURL, seat)
	defer conn.Close()
	readSnapshotFrame(t, conn)
	saySeatUse(t, conn, fmt.Sprintf("%065d", 0), true, -1)
	wantFrames(t, conn, "it", "error")
}
