package ws

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/websocket"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/contain"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/metrics"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/metrics/metricstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// panic_test.go — ADR 0244 (#7507): a panic is the business of the table
// it happened on and of no other.

// containing turns containment on for one test, as main.go does for the
// server.
func containing(t *testing.T) { t.Helper(); t.Cleanup(contain.Enable()) }

func quietManager(dir string) *RoomManager {
	return NewRoomManager(slog.New(slog.NewTextHandler(io.Discard, nil)), dir)
}

// halfDone changes seat 0's life under the game's lock and panics before
// it is finished, as an effect with a bug in it does.
func halfDone(g *game.Game) func() error {
	return func() error {
		g.WithWriteLock(func() {
			g.Seats[0].Life = -999
			panic("an effect with a bug")
		})
		return nil
	}
}

func panics(t *testing.T, where string) float64 {
	t.Helper()
	return metricstest.Value(t, "cmdctrl_panics_recovered_total", map[string]string{"where": where})
}

// Done when, 1: a panic inside one room's commit leaves a second room
// playing, on the same server, with players connected to both.
func TestPanicInOneRoomLeavesTheOtherPlaying(t *testing.T) {
	containing(t)
	mgr := quietManager(t.TempDir())
	hub := NewHub(slog.New(slog.NewTextHandler(io.Discard, nil)))
	hub.SetManager(mgr)
	mgr.SetPanicCloseHandler(func(id uuid.UUID, _ *Room) { hub.EvictAfterPanic(id) })
	mux := http.NewServeMux()
	mux.HandleFunc("GET /ws", hub.ServeWS)
	srv := httptest.NewServer(mux)
	defer srv.Close()
	wsURL := "ws" + strings.TrimPrefix(srv.URL, "http") + "/ws"

	a, b := mgr.Create(buildTestGame(t, "A")), mgr.Create(buildTestGame(t, "B"))
	seatA, seatB := a.Game.Seats[0].ID, b.Game.Seats[0].ID
	connA := dial(t, wsURL+"?game="+a.Game.ID.String()+"&player="+seatA.String())
	defer connA.Close()
	connB := dial(t, wsURL+"?game="+b.Game.ID.String()+"&player="+seatB.String())
	defer connB.Close()
	readSnapshotFrame(t, connA)
	readSnapshotFrame(t, connB)
	playB := func(wantHand int) {
		t.Helper()
		sendActionFrame(t, connB, protocol.ActionPayload{Type: "draw_card", Player: seatB.String()})
		if got := readSnapshotFrame(t, connB).Game.Seats[0].Hand.Count; got != wantHand {
			t.Fatalf("table B's hand is %d after a draw, want %d", got, wantHand)
		}
	}

	// A person's action panics: undone, and table A plays on too.
	before := panics(t, metrics.PanicCommit)
	if _, _, err := a.Apply(seatA, halfDone(a.Game)); !errors.Is(err, ErrTablePanicked) {
		t.Fatalf("Apply = %v, want ErrTablePanicked", err)
	}
	if got := panics(t, metrics.PanicCommit) - before; got != 1 {
		t.Errorf("counted %v panics, want 1", got)
	}
	playB(8)
	sendActionFrame(t, connA, protocol.ActionPayload{Type: "draw_card", Player: seatA.String()})
	if got := readSnapshotFrame(t, connA).Game.Seats[0]; got.Hand.Count != 8 || got.Life != 40 {
		t.Errorf("table A after the undone action: hand %d life %d, want 8 and 40", got.Hand.Count, got.Life)
	}

	// A bot's commit has nothing to go back to: table A closes, its
	// players are told why, and table B still plays.
	a.Game.WithWriteLock(func() { a.Game.Seats[1].IsBot = true })
	if _, _, err := a.Apply(a.Game.Seats[1].ID, halfDone(a.Game)); !errors.Is(err, ErrTableClosedByPanic) {
		t.Fatalf("Apply = %v, want ErrTableClosedByPanic", err)
	}
	_ = connA.SetReadDeadline(time.Now().Add(10 * time.Second))
	var err error
	for err == nil {
		_, _, err = connA.ReadMessage() // past the last action's ack
	}
	var closed *websocket.CloseError
	if !errors.As(err, &closed) || closed.Code != websocket.CloseNormalClosure || closed.Text != TablePanicReason {
		t.Errorf("table A's socket ended with %v, want 1000 %q", err, TablePanicReason)
	}
	if mgr.Get(a.Game.ID) != nil {
		t.Error("the closed table is still registered")
	}
	playB(9)
}

func TestPanickedCommitIsUndoneWhole(t *testing.T) {
	containing(t)
	dir := t.TempDir()
	g := newPersistGame(t)
	r := quietManager(dir).Create(g)
	seat := g.Seats[0].ID
	setLife(t, r, seat, 33)
	file := readFile(t, restorePointPath(dir, g.ID))
	seq := r.Seq()
	undos := len(r.undoStack)
	settings := g.TableSettingsSnapshot()

	for name, commit := range map[string]func() error{
		"action": func() error { _, _, err := r.Apply(seat, halfDone(g)); return err },
		"lobby step": func() error {
			_, _, err := r.ApplyExternalClearingUndo(func() error {
				g.Settings.AllowSpawn = !settings.AllowSpawn
				return halfDone(g)()
			})
			return err
		},
	} {
		if err := commit(); !errors.Is(err, ErrTablePanicked) {
			t.Fatalf("%s: err = %v, want ErrTablePanicked", name, err)
		}
		view, got, err := r.Snapshot()
		if err != nil {
			t.Fatal(err)
		}
		if got != seq || view.Seats[0].Life != 33 {
			t.Errorf("%s: seq %d life %d after the panic, want %d and 33", name, got, view.Seats[0].Life, seq)
		}
		if n := len(r.undoStack); n != undos {
			t.Errorf("%s: %d undo entries after the panic, want %d", name, n, undos)
		}
		if g.TableSettingsSnapshot() != settings {
			t.Errorf("%s: the settings kept the half-made change", name)
		}
		if !bytes.Equal(readFile(t, restorePointPath(dir, g.ID)), file) {
			t.Errorf("%s: the restore point was rewritten", name)
		}
	}
	if _, _, err := r.Undo(seat); err != nil {
		t.Errorf("the move before the panics can no longer be undone: %v", err)
	}
}

func readFile(t *testing.T, path string) []byte {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// testTaxPanic is a pay-unless whose decline has a bug.
var testTaxPanic = game.RegisterPayUnlessElse("test/7507-ws-tax-panic", func(*game.Game, game.PayUnlessAnswer) error {
	panic("a decline with a bug")
})

// The commit captured a frame, then its automatic answer panicked.
// Nobody was sent that frame, so it must not be what a restart brings
// back.
func TestPanicInAnAutomaticAnswerNeverReachesTheRestorePoint(t *testing.T) {
	containing(t)
	dir := t.TempDir()
	g := newPersistGame(t)
	r := quietManager(dir).Create(g)
	payer, other := g.Seats[0], g.Seats[1]
	if err := g.SetAutoAnswers(payer.ID, map[string]game.AutoAnswer{"tax": game.AutoAnswerNever}); err != nil {
		t.Fatal(err)
	}
	setLife(t, r, payer.ID, 33)

	_, _, err := r.Apply(other.ID, func() error {
		g.WithWriteLock(func() {
			g.Seats[0].Life = 1
			_ = g.QueuePayUnlessKeyedForEffect(payer.ID, uuid.Nil, "{1}", "Test — pay {1}?", testTaxPanic, nil)
			g.PendingChoices[len(g.PendingChoices)-1].AutoAnswerKey = "tax"
		})
		return nil
	})
	if !errors.Is(err, ErrTablePanicked) {
		t.Fatalf("err = %v, want ErrTablePanicked", err)
	}
	if len(g.PendingChoices) != 0 || g.Seats[0].Life != 33 {
		t.Errorf("after the panic: %d prompts, life %d; want none and 33", len(g.PendingChoices), g.Seats[0].Life)
	}
	next := restoreTestManager(t, dir)
	if out := next.RestoreRooms(); len(out) != 1 || !out[0].Restored() {
		t.Fatalf("restore = %+v", out)
	}
	if got := next.Get(g.ID).Game.Seats[0].Life; got != 33 {
		t.Errorf("a restart brings back life %d, want the 33 the players saw", got)
	}
}

// A closed table is out of the manager and refuses everything, and what
// is on disk is byte for byte what it was, even with a newer capture
// waiting to be written.
func TestClosedTableLeavesItsFilesAlone(t *testing.T) {
	containing(t)
	dir := t.TempDir()
	mgr := quietManager(dir)
	mgr.SetRestorePointInterval(20 * time.Millisecond)
	dropped := make(chan uuid.UUID, 1)
	mgr.SetPanicCloseHandler(func(id uuid.UUID, _ *Room) { dropped <- id })
	g := newPersistGame(t)
	r := mgr.Create(g)
	seat := g.Seats[0].ID
	setLife(t, r, seat, 33)
	r.SetRestorePointInterval(time.Hour)
	setLife(t, r, seat, 32) // pending
	file := readFile(t, restorePointPath(dir, g.ID))
	closes := metricstest.Value(t, "cmdctrl_tables_closed_by_panic_total", nil)

	r.CloseAfterPanic("test")

	select {
	case id := <-dropped:
		if id != g.ID {
			t.Errorf("dropped %s, want %s", id, g.ID)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("the close handler never ran")
	}
	if got := metricstest.Value(t, "cmdctrl_tables_closed_by_panic_total", nil) - closes; got != 1 {
		t.Errorf("counted %v closed tables, want 1", got)
	}
	if mgr.Get(g.ID) != nil {
		t.Error("the closed table is still registered")
	}
	ran := false
	fn := func() error { ran = true; return nil }
	_, _, e1 := r.Apply(seat, fn)
	_, _, e2 := r.ApplyExternal(fn)
	_, _, e3 := r.ApplyBundle(Bundle{Steps: []func() error{fn}})
	_, _, e4 := r.Undo(seat)
	_, _, e5 := r.Snapshot()
	_, _, _, _, e6 := r.LegalMoves(seat, legal.Options{})
	_, _, e7 := r.ReplayLoop()
	for i, err := range []error{e1, e2, e3, e4, e5, e6, e7} {
		if !errors.Is(err, ErrTableClosedByPanic) {
			t.Errorf("call %d on a closed table = %v, want ErrTableClosedByPanic", i+1, err)
		}
	}
	if ran {
		t.Error("a closed table ran a commit")
	}
	r.FlushRestorePoint()
	if !bytes.Equal(readFile(t, restorePointPath(dir, g.ID)), file) {
		t.Error("closing the table rewrote its restore point")
	}
	// It comes back from there, one generation on.
	next := mgr.RestoreRooms()
	if len(next) != 1 || !next[0].Restored() || next[0].Room.Generation() != 1 || next[0].Room.Game.Seats[0].Life != 33 {
		t.Errorf("a restore pass gave %+v, want the table at life 33, generation 1", next)
	}
}

func TestTableIsClosedOnItsLastPanic(t *testing.T) {
	containing(t)
	r := quietManager("").Create(newPersistGame(t))
	seat := r.Game.Seats[0].ID
	for i := 1; i <= MaxTablePanics; i++ {
		want := ErrTablePanicked
		if i == MaxTablePanics {
			want = ErrTableClosedByPanic
		}
		if _, _, err := r.Apply(seat, halfDone(r.Game)); !errors.Is(err, want) {
			t.Fatalf("panic %d: err = %v, want %v", i, err, want)
		}
	}
	if !r.ClosedByPanic() {
		t.Error("the table is still open")
	}
}

// Every other way into a room under its lock.
func TestPanicInAReadOrABundle(t *testing.T) {
	containing(t)
	prev := game.CatalogStaticAbilities
	t.Cleanup(func() { game.CatalogStaticAbilities = prev })
	r := quietManager("").Create(newPersistGame(t))
	seat := r.Game.Seats[0].ID

	if _, _, err := r.ApplyBundle(Bundle{Steps: []func() error{func() error { return nil }, halfDone(r.Game)}}); !errors.Is(err, ErrTablePanicked) {
		t.Fatalf("ApplyBundle = %v, want ErrTablePanicked", err)
	}
	if got := r.Game.Seats[0].Life; got == -999 {
		t.Error("the bundle was not rolled back")
	}
	// Staleness makes the next read refresh the layers, which panics.
	r.Game.WithWriteLock(func() {
		r.Game.Battlefield.Cards = append(r.Game.Battlefield.Cards, game.Card{InstanceID: uuid.New(), OracleID: "bomb", TypeLine: "Creature"})
		r.Game.BumpLayerVersionForTest()
	})
	game.CatalogStaticAbilities = func(string) []game.StaticAbility { panic("a static with a bug") }
	if _, _, err := r.Snapshot(); !errors.Is(err, ErrTablePanicked) {
		t.Fatalf("Snapshot = %v, want ErrTablePanicked", err)
	}
	if _, _, _, _, err := r.LegalMoves(seat, legal.Options{}); !errors.Is(err, ErrTableClosedByPanic) {
		t.Fatalf("LegalMoves = %v, want ErrTableClosedByPanic: the third panic", err)
	}
}

// An undo spends the clone it restores, so one that panics has nothing to
// go back to.
func TestPanicInAnUndoClosesTheTable(t *testing.T) {
	containing(t)
	prev := game.CatalogStaticAbilities
	t.Cleanup(func() { game.CatalogStaticAbilities = prev })
	r := quietManager("").Create(newPersistGame(t))
	seat := r.Game.Seats[0].ID
	r.Game.WithWriteLock(func() {
		r.Game.Battlefield.Cards = append(r.Game.Battlefield.Cards, game.Card{InstanceID: uuid.New(), OracleID: "bomb", TypeLine: "Creature"})
	})
	setLife(t, r, seat, 33)
	game.CatalogStaticAbilities = func(string) []game.StaticAbility { panic("a static with a bug") }
	if _, _, err := r.Undo(seat); !errors.Is(err, ErrTableClosedByPanic) {
		t.Fatalf("Undo = %v, want ErrTableClosedByPanic", err)
	}
}

// Off, which is what every test and the arena have, a panic is the
// caller's, and it still leaves nothing locked.
func TestPanicGoesOnWhenContainmentIsOff(t *testing.T) {
	if contain.Enabled() {
		t.Skip("another test has containment on")
	}
	r := quietManager("").Create(newPersistGame(t))
	func() {
		defer func() {
			if recover() == nil {
				t.Error("the panic was swallowed")
			}
		}()
		_, _, _ = r.Apply(r.Game.Seats[0].ID, halfDone(r.Game))
	}()
	if _, _, err := r.Snapshot(); err != nil {
		t.Errorf("Snapshot after the panic: %v", err)
	}
}

// Done when, 2: a restore file that panics is skipped and reported while
// the others load.
func TestRestoreFileThatPanicsIsSkippedAndReported(t *testing.T) {
	containing(t)
	dir := t.TempDir()
	mgr := quietManager(dir)
	prev := game.CatalogManaAbilities
	t.Cleanup(func() { game.CatalogManaAbilities = prev })
	// When it was saved, the card had one mana ability.
	game.CatalogManaAbilities = func(key string) []game.ManaAbilityShape {
		if key == "oracle-bomb" {
			return make([]game.ManaAbilityShape, 1)
		}
		return nil
	}
	good1, good2 := persisted(t, mgr), persisted(t, mgr)
	bad := newPersistGame(t)
	bomb := &bad.Seats[0].Library.Cards[0]
	bomb.OracleID, bomb.ManaAbilities = "oracle-bomb", make([]game.ManaAbilityShape, 1)
	badRoom := mgr.Create(bad)
	setLife(t, badRoom, bad.Seats[0].ID, 33)
	before := readFile(t, restorePointPath(dir, bad.ID))

	game.CatalogManaAbilities = func(key string) []game.ManaAbilityShape {
		if key == "oracle-bomb" {
			panic("a card whose catalog row has a bug")
		}
		return nil
	}

	var logged bytes.Buffer
	next := NewRoomManager(slog.New(slog.NewTextHandler(&logged, nil)), dir)
	counted := panics(t, metrics.PanicBoot)
	out := next.RestoreRooms()
	LogRestoreSummary(next.log, out)

	if next.Get(good1.ID) == nil || next.Get(good2.ID) == nil {
		t.Error("the other tables did not load")
	}
	if next.Get(bad.ID) != nil {
		t.Error("the table whose restore panicked is registered")
	}
	i := slices.IndexFunc(out, func(o RestoreOutcome) bool { return o.GameID == bad.ID })
	if len(out) != 3 || i < 0 || out[i].Reason != ReasonPanic || out[i].Err == nil || out[i].Restored() {
		t.Fatalf("outcomes = %+v, want three, the bad one failed with reason panic", out)
	}
	if got := panics(t, metrics.PanicBoot) - counted; got != 1 {
		t.Errorf("counted %v panics, want 1", got)
	}
	if got := metricstest.Value(t, "cmdctrl_boot_restore_games", map[string]string{"outcome": metrics.RestoreOutcomeAbandoned}); got != 1 {
		t.Errorf("abandoned gauge = %v, want 1", got)
	}
	for _, want := range []string{bad.ID.String(), "a card whose catalog row has a bug", "level=ERROR"} {
		if !strings.Contains(logged.String(), want) {
			t.Errorf("the log lacks %q", want)
		}
	}
	if !bytes.Equal(readFile(t, restorePointPath(dir, bad.ID)), before) {
		t.Error("the file that panicked was changed")
	}
}

// crashWhileBusy is a process dying in the middle of work on these
// tables: their markers stay.
func crashWhileBusy(t *testing.T, dir string, ids ...uuid.UUID) {
	t.Helper()
	for _, id := range ids {
		markBusy(dir, id)
		if _, err := os.Stat(filepath.Join(busyDir(dir), id.String())); err != nil {
			t.Fatalf("no busy marker: %v", err)
		}
	}
}

func bootOnce(dir string) (*RoomManager, []RestoreOutcome) {
	m := quietManager(dir)
	m.ArmBootMeasurement()
	return m, m.RestoreRooms()
}

func TestTableBusyInRecentCrashesIsLeftOnDisk(t *testing.T) {
	containing(t)
	dir := t.TempDir()
	mgr := quietManager(dir)
	culprit, bystander := persisted(t, mgr).ID, persisted(t, mgr).ID
	if left := mgr.busyLeft(); len(left) != 0 {
		t.Fatalf("markers left after ordinary commits: %v", left)
	}
	file := readFile(t, restorePointPath(dir, culprit))

	// One crash names both: both come back.
	crashWhileBusy(t, dir, culprit, bystander)
	m, _ := bootOnce(dir)
	if m.Get(culprit) == nil || m.Get(bystander) == nil {
		t.Fatal("one crash is not enough to set a table aside")
	}
	// The second names only the culprit.
	crashWhileBusy(t, dir, culprit)
	m, out := bootOnce(dir)
	LogRestoreSummary(m.log, out)
	if m.Get(culprit) != nil || m.Get(bystander) == nil {
		t.Fatal("want the culprit left on disk and the bystander restored")
	}
	if got := metricstest.Value(t, "cmdctrl_boot_restore_quarantined_games", nil); got != 1 {
		t.Errorf("quarantined gauge = %v, want 1", got)
	}
	if !bytes.Equal(readFile(t, restorePointPath(dir, culprit)), file) {
		t.Error("the quarantined table's file was changed")
	}
	// It stays set aside: a hot pass, and quiet boots after it.
	if m.RestoreRooms(); m.Get(culprit) != nil {
		t.Error("a hot pass brought the quarantined table back")
	}
	if m, _ = bootOnce(dir); m.Get(culprit) != nil {
		t.Error("the next boot brought the quarantined table back")
	}
	// Until it is released, which wipes its slate.
	if was, err := m.ReleaseQuarantine(culprit); !was || err != nil {
		t.Fatalf("ReleaseQuarantine = %v, %v", was, err)
	}
	if m.RestoreRooms(); m.Get(culprit) == nil {
		t.Error("the released table did not come back")
	}
	crashWhileBusy(t, dir, culprit)
	if m, _ = bootOnce(dir); m.Get(culprit) == nil {
		t.Error("a released table was set aside after one crash")
	}
}

// A table that kills the process while it is being restored is set aside
// on the third start, well inside systemd's ten.
func TestCrashLoopInTheRestoreEndsOnTheThirdStart(t *testing.T) {
	containing(t)
	dir := t.TempDir()
	id := persisted(t, quietManager(dir)).ID
	for start := 1; start <= 2; start++ {
		m := quietManager(dir)
		m.ArmBootMeasurement()
		if m.Quarantined(id) {
			t.Fatalf("set aside on start %d", start)
		}
		crashWhileBusy(t, dir, id) // the process dies in restoreFile
	}
	if m, _ := bootOnce(dir); !m.Quarantined(id) || m.Get(id) != nil {
		t.Error("the third start restored the table that killed the first two")
	}
}

// A move cut off by a deploy leaves a marker too, but that is no crash.
func TestGracefulShutdownIsNotACrash(t *testing.T) {
	containing(t)
	dir := t.TempDir()
	mgr := quietManager(dir)
	id := persisted(t, mgr).ID
	for range 3 {
		crashWhileBusy(t, dir, id)
		if err := mgr.WriteShutdownRecord(mgr.NewShutdownRecord(time.Now(), nil, nil)); err != nil {
			t.Fatal(err)
		}
		m, _ := bootOnce(dir)
		if m.Get(id) == nil {
			t.Fatal("a table was set aside with no crash")
		}
		if left := m.busyLeft(); len(left) != 0 {
			t.Fatalf("markers left after the boot: %v", left)
		}
		mgr = m
	}
	if _, err := os.Stat(crashRecordPath(dir)); !os.IsNotExist(err) {
		t.Errorf("a crash record was written (%v)", err)
	}
}

func TestCrashRecordForgets(t *testing.T) {
	a, b := uuid.New(), uuid.New()
	now := time.Now()
	var c crashRecord
	c.note(now.Add(-crashMaxAge-time.Hour), []uuid.UUID{a})
	if fresh := c.note(now, []uuid.UUID{a}); len(fresh) != 0 {
		t.Error("a crash past its age still counted")
	}
	for range crashesKept {
		c.note(now, []uuid.UUID{b})
	}
	if len(c.Crashes) != crashesKept {
		t.Errorf("%d crashes kept, want %d", len(c.Crashes), crashesKept)
	}
	if fresh := c.note(now, []uuid.UUID{a}); len(fresh) != 0 {
		t.Error("a crash pushed out of the record still counted")
	}
	raw, err := json.Marshal(c)
	if err != nil {
		t.Fatal(err)
	}
	var back crashRecord
	if err := json.Unmarshal(raw, &back); err != nil {
		t.Fatal(err)
	}
	if _, ok := back.Quarantined[b]; !ok {
		t.Error("the quarantine did not survive the file")
	}
}

// The marker is there while any goroutine works on the table.
func TestBusyIsCounted(t *testing.T) {
	containing(t)
	dir := t.TempDir()
	mgr := quietManager(dir)
	r := mgr.Create(newPersistGame(t))
	commit, bot := r.Busy(), r.Busy()
	commit()
	if len(mgr.busyLeft()) != 1 {
		t.Error("the marker went while the bot was still thinking")
	}
	bot()
	if len(mgr.busyLeft()) != 0 {
		t.Error("the marker stayed after the work was done")
	}
}

// A frame that panics outside the room costs its sender an error frame,
// not the process.
func TestPanicInAFrameIsAnsweredWithAnError(t *testing.T) {
	containing(t)
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	c := &Client{hub: NewHub(log), log: log, send: make(chan outFrame, 1), feed: buggyFeed{}}
	before := panics(t, metrics.PanicSocket)
	c.handleFrameContained([]byte(`{"v":0,"kind":"draft_pick"}`))
	if got := panics(t, metrics.PanicSocket) - before; got != 1 {
		t.Errorf("counted %v panics, want 1", got)
	}
	select {
	case f := <-c.send:
		raw := f.raw
		if !bytes.Contains(raw, []byte(protocol.CodeInternal)) {
			t.Errorf("sent %s, want an internal error", raw)
		}
	default:
		t.Error("the sender was told nothing")
	}
}

type buggyFeed struct{}

func (buggyFeed) Attach(FeedSink) (func(), error) { return func() {}, nil }
func (buggyFeed) Handle(protocol.Frame) *protocol.ErrorPayload {
	panic("a feed with a bug")
}

func BenchmarkBusyMarker(b *testing.B) {
	defer contain.Enable()()
	r := quietManager(b.TempDir()).Create(buildTestGame(b, "A"))
	for b.Loop() {
		r.Busy()()
	}
}
