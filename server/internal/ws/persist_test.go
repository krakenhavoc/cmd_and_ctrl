package ws

import (
	"encoding/json"
	"log/slog"
	"math/rand/v2"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// persist_test.go is the end-to-end proof of the thing the owner
// actually asked for: deploy new code without destroying live games.
//
// The simulation is deliberately blunt — build a room, play into it,
// throw the whole RoomManager away, build a new one over the same data
// directory, and check the table is still there. That is what a deploy
// does.

func restoreTestManager(t *testing.T, dir string) *RoomManager {
	t.Helper()
	return NewRoomManager(slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelError})), dir)
}

// newPersistGame builds a started 2-player game with a persistable
// random source, so the whole board is a valid restore point.
func newPersistGame(t *testing.T) *game.Game {
	t.Helper()
	g := game.NewGame()
	for i := 0; i < 2; i++ {
		deck := make([]game.Card, 0, 12)
		deck = append(deck, game.Card{
			InstanceID:  uuid.New(),
			Name:        "Test Commander",
			OracleID:    "oracle-commander",
			TypeLine:    "Legendary Creature — Test",
			IsCommander: true,
		})
		for j := 0; j < 11; j++ {
			deck = append(deck, game.Card{
				InstanceID: uuid.New(),
				Name:       "Forest",
				OracleID:   "oracle-forest",
				TypeLine:   "Basic Land — Forest",
			})
		}
		if _, err := g.AddPlayer("P", deck); err != nil {
			t.Fatalf("AddPlayer: %v", err)
		}
	}
	if err := g.StartWithSource(rand.NewPCG(3, 5)); err != nil {
		t.Fatalf("StartWithSource: %v", err)
	}
	for _, p := range g.Seats {
		if err := g.KeepHand(p.ID); err != nil {
			t.Fatalf("KeepHand: %v", err)
		}
	}
	return g
}

// TestRestartPreservesALiveGame is the headline. A game played into,
// then subjected to a full process-equivalent restart, comes back with
// its board, its life totals and its sequence number.
func TestRestartPreservesALiveGame(t *testing.T) {
	dir := t.TempDir()
	mgr := restoreTestManager(t, dir)

	g := newPersistGame(t)
	room := mgr.Create(g)
	seat0 := g.Seats[0].ID

	// Play. Each Apply is a chance for the restore point to be
	// written.
	for i := 0; i < 3; i++ {
		if _, _, err := room.Apply(seat0, func() error {
			return g.DrawCard(seat0)
		}); err != nil {
			t.Fatalf("Apply draw %d: %v", i, err)
		}
	}
	if _, _, err := room.Apply(seat0, func() error {
		g.WithWriteLock(func() { g.Seats[0].Life = 33 })
		return nil
	}); err != nil {
		t.Fatalf("Apply life change: %v", err)
	}

	wantSeq := room.Seq()
	wantHand := g.Seats[0].Hand.Size()
	wantLib := g.Seats[0].Library.Size()
	gameID := g.ID

	// --- the deploy: everything in memory goes away ---------------
	mgr = restoreTestManager(t, dir)
	outcomes := mgr.RestoreRooms()

	if len(outcomes) != 1 {
		t.Fatalf("restore produced %d outcomes, want 1", len(outcomes))
	}
	if !outcomes[0].Restored() {
		t.Fatalf("game was not restored: err=%v skipped=%q", outcomes[0].Err, outcomes[0].Skipped)
	}

	back := mgr.Get(gameID)
	if back == nil {
		t.Fatal("restored room is not registered with the manager")
	}
	if got := back.Seq(); got != wantSeq {
		t.Errorf("seq = %d, want %d — a restored room that restarts its counter hands reconnecting clients a seq they have already seen", got, wantSeq)
	}
	if got := back.Game.Seats[0].Life; got != 33 {
		t.Errorf("life = %d, want 33", got)
	}
	if got := back.Game.Seats[0].Hand.Size(); got != wantHand {
		t.Errorf("hand size = %d, want %d", got, wantHand)
	}
	if got := back.Game.Seats[0].Library.Size(); got != wantLib {
		t.Errorf("library size = %d, want %d", got, wantLib)
	}
	if got := back.Game.CurrentState(); got != game.StateActive {
		t.Errorf("state = %q, want active", got)
	}

	// The restored room is a working room: it accepts an action and
	// keeps advancing the same sequence.
	if _, seq, err := back.Apply(back.Game.Seats[0].ID, func() error {
		return back.Game.DrawCard(back.Game.Seats[0].ID)
	}); err != nil {
		t.Errorf("restored room rejected an action: %v", err)
	} else if seq != wantSeq+1 {
		t.Errorf("post-restore seq = %d, want %d", seq, wantSeq+1)
	}
}

// TestRestoreBumpsGeneration is #523's server-side contract (ADR 0044
// decision 5). A room that has never been restored is generation 0; a
// restore always leaves the room in a later generation than the file on
// disk recorded; and every restore-point write AFTER that carries the
// room's own current generation forward, not the file's original
// value and not zero.
func TestRestoreBumpsGeneration(t *testing.T) {
	dir := t.TempDir()
	mgr := restoreTestManager(t, dir)

	g := newPersistGame(t)
	room := mgr.Create(g)
	seat0 := g.Seats[0].ID

	if _, _, err := room.Apply(seat0, func() error { return g.DrawCard(seat0) }); err != nil {
		t.Fatalf("Apply: %v", err)
	}
	if got := room.Generation(); got != 0 {
		t.Fatalf("a never-restored room reports generation %d, want 0", got)
	}
	assertFileGeneration(t, dir, g.ID, 0)

	// --- first restart: the restored room is past what the file said.
	mgr = restoreTestManager(t, dir)
	outcomes := mgr.RestoreRooms()
	if len(outcomes) != 1 || !outcomes[0].Restored() {
		t.Fatalf("restore failed: %+v", outcomes)
	}
	back := mgr.Get(g.ID)
	first := back.Generation()
	if first == 0 {
		t.Fatal("generation after first restore = 0, want a later one")
	}

	// A write on the restored room carries ITS generation forward —
	// not the file's original 0.
	if _, _, err := back.Apply(back.Game.Seats[0].ID, func() error {
		return back.Game.DrawCard(back.Game.Seats[0].ID)
	}); err != nil {
		t.Fatalf("Apply on restored room: %v", err)
	}
	assertFileGeneration(t, dir, g.ID, first)

	// --- second restart: later still.
	mgr = restoreTestManager(t, dir)
	outcomes = mgr.RestoreRooms()
	if len(outcomes) != 1 || !outcomes[0].Restored() {
		t.Fatalf("second restore failed: %+v", outcomes)
	}
	if got := mgr.Get(g.ID).Generation(); got <= first {
		t.Errorf("generation after second restore = %d, want more than %d", got, first)
	}
}

// TestGenerationRisesAfterACrashBeforeTheFirstRestorePoint: a server that
// restores a table, sends its players newer frames and dies before it
// writes a restore point leaves the file as it was. The next restore is
// another line of play from the same seq, so it must not carry the dead
// process's generation: the client drops a lower seq of a generation it
// knows (client/src/lib/ws.ts, #9638). The disk refusing every write is
// the same case.
func TestGenerationRisesAfterACrashBeforeTheFirstRestorePoint(t *testing.T) {
	dir := t.TempDir()
	g := newPersistGame(t)
	seat := g.Seats[0].ID
	room := restoreTestManager(t, dir).Create(g)
	if _, _, err := room.Apply(seat, func() error { return g.DrawCard(seat) }); err != nil {
		t.Fatal(err)
	}
	saved := room.Seq()
	path := restorePointPath(dir, g.ID)
	old, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}

	last := uint64(0)
	for i := range 3 {
		mgr := restoreTestManager(t, dir)
		if out := mgr.RestoreRooms(); len(out) != 1 || !out[0].Restored() {
			t.Fatalf("restore %d: %+v", i, out)
		}
		back := mgr.Get(g.ID)
		if back.Seq() != saved {
			t.Fatalf("restore %d came back at seq %d, want the file's %d", i, back.Seq(), saved)
		}
		if got := back.Generation(); got <= last {
			t.Errorf("restore %d has generation %d, want more than %d", i, got, last)
		}
		last = back.Generation()
		// The players see a newer frame, and the process dies.
		if _, _, err := back.Apply(seat, func() error { return back.Game.DrawCard(seat) }); err != nil {
			t.Fatal(err)
		}
		// None of it reached the disk.
		if err := os.WriteFile(path, old, 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

// A clock set back never gives a generation at or below the file's.
func TestRestoredGenerationIsPastTheFile(t *testing.T) {
	now := time.Date(2026, 12, 28, 0, 0, 0, 0, time.UTC)
	file := restoredGeneration(0, now)
	if got := restoredGeneration(file, now.Add(-time.Hour)); got != file+1 {
		t.Errorf("generation %d after the clock went back, want %d", got, file+1)
	}
	if got := restoredGeneration(4, time.Unix(-5, 0)); got != 5 {
		t.Errorf("generation %d before 1970, want 5", got)
	}
	if far := time.Date(2200, 1, 1, 0, 0, 0, 0, time.UTC); restoredGeneration(0, far) >= 1<<53 {
		t.Error("a generation a JavaScript client cannot hold exactly")
	}
}

// assertFileGeneration reads the on-disk restore point and checks its
// Generation field, independent of whatever the in-memory room
// reports — the two are supposed to agree, and this is what catches
// them if they don't.
func assertFileGeneration(t *testing.T, dir string, gameID uuid.UUID, want uint64) {
	t.Helper()
	raw, err := os.ReadFile(restorePointPath(dir, gameID))
	if err != nil {
		t.Fatalf("read restore point: %v", err)
	}
	var file restorePointFile
	if err := json.Unmarshal(raw, &file); err != nil {
		t.Fatalf("decode restore point: %v", err)
	}
	if file.Generation != want {
		t.Errorf("restore point file generation = %d, want %d", file.Generation, want)
	}
}

// TestOldRestorePointWithNoGenerationRestoresAsALaterOne — a
// restore-point file written before this field existed decodes
// Generation as the JSON-missing-field zero value, 0, which is
// exactly right: that room has never been restored either. Restoring
// such a file must still give the room a later generation, the same as
// any other file recording generation 0 — an old file must not be
// treated as some special "no generation" state that behaves
// differently.
func TestOldRestorePointWithNoGenerationRestoresAsALaterOne(t *testing.T) {
	dir := t.TempDir()
	mgr := restoreTestManager(t, dir)

	g := newPersistGame(t)
	room := mgr.Create(g)
	if _, _, err := room.Apply(g.Seats[0].ID, func() error { return nil }); err != nil {
		t.Fatalf("Apply: %v", err)
	}

	// Rewrite the file exactly the way a pre-#523 server would have
	// left it: no "generation" key in the JSON at all.
	path := restorePointPath(dir, g.ID)
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read restore point: %v", err)
	}
	var asMap map[string]json.RawMessage
	if err := json.Unmarshal(raw, &asMap); err != nil {
		t.Fatalf("decode as map: %v", err)
	}
	delete(asMap, "generation")
	oldShaped, err := json.Marshal(asMap)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	if err := os.WriteFile(path, oldShaped, 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}

	mgr = restoreTestManager(t, dir)
	outcomes := mgr.RestoreRooms()
	if len(outcomes) != 1 || !outcomes[0].Restored() {
		t.Fatalf("restore failed: %+v", outcomes)
	}
	if got := mgr.Get(g.ID).Generation(); got == 0 {
		t.Error("generation restoring a pre-generation file = 0, want a later one")
	}
}

// TestRestorePointFileFieldsAreDeclared is the guard ADR 0044 decision
// 7 and #523 ask for: restorePointFile sits OUTSIDE
// snapshot_drift_test.go, which only classifies game.GameSnapshot's
// own fields, so nothing else in the tree notices when this envelope
// changes shape. A field added, removed, or renamed here fails this
// test until the golden list below is updated to match — which is the
// point where a human should stop and think about whether an
// already-written file on disk still decodes correctly under the new
// shape (a renamed or repurposed field decodes silently, with no
// error, into the wrong meaning; see ADR 0044 decision 7).
func TestRestorePointFileFieldsAreDeclared(t *testing.T) {
	want := []string{"Seq uint64", "Generation uint64", "Snapshot *game.GameSnapshot"}
	typ := reflect.TypeOf(restorePointFile{})
	got := make([]string, 0, typ.NumField())
	for i := 0; i < typ.NumField(); i++ {
		f := typ.Field(i)
		got = append(got, f.Name+" "+f.Type.String())
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("restorePointFile fields = %v, want %v", got, want)
	}
}

// TestRestorePointHoldsAtTheLastCleanBoundary is the declared
// simplification, proved rather than promised. A game that walks into
// a state holding a live continuation stops updating its restore
// point, so a restart rewinds to the last state that can be rebuilt
// exactly — it does not resurrect the game wrong.
func TestRestorePointHoldsAtTheLastCleanBoundary(t *testing.T) {
	dir := t.TempDir()
	mgr := restoreTestManager(t, dir)

	g := newPersistGame(t)
	room := mgr.Create(g)
	seat0 := g.Seats[0].ID

	if _, _, err := room.Apply(seat0, func() error {
		g.WithWriteLock(func() { g.Seats[0].Life = 30 })
		return nil
	}); err != nil {
		t.Fatalf("Apply: %v", err)
	}
	cleanSeq := room.Seq()

	// Now walk into a continuation: an ability on the stack whose
	// resolution behaviour is a Go closure.
	if _, _, err := room.Apply(seat0, func() error {
		g.WithWriteLock(func() {
			g.Seats[0].Life = 20
			id := uuid.New()
			g.StackMeta = map[uuid.UUID]*game.StackItem{id: {
				ID:         id,
				Kind:       game.StackItemActivated,
				Controller: seat0,
				Label:      "some ability",
				Effect:     func(*game.Game, *game.StackItem) error { return nil },
			}}
		})
		return nil
	}); err != nil {
		t.Fatalf("Apply: %v", err)
	}
	if room.Seq() == cleanSeq {
		t.Fatal("setup: the second apply did not advance seq")
	}

	// The restore point must still be the clean one.
	mgr = restoreTestManager(t, dir)
	outcomes := mgr.RestoreRooms()
	if len(outcomes) != 1 || !outcomes[0].Restored() {
		t.Fatalf("restore failed: %+v", outcomes)
	}
	back := mgr.Get(g.ID)
	if got := back.Seq(); got != cleanSeq {
		t.Errorf("restored seq = %d, want %d (the last continuation-free state)", got, cleanSeq)
	}
	if got := back.Game.Seats[0].Life; got != 30 {
		t.Errorf("life = %d, want 30 — the restore rewound past the clean boundary or did not rewind to it", got)
	}
	if n := len(back.Game.StackMeta); n != 0 {
		t.Errorf("restored game has %d stack items, want 0 — it should have rewound past the ability", n)
	}
}

// TestEndedTableComesBackEnded (#2919) — the players stay on an ended
// table until they leave it, so a deploy brings it back as it ended:
// the final state and seq, still ended.
func TestEndedTableComesBackEnded(t *testing.T) {
	dir := t.TempDir()
	mgr := restoreTestManager(t, dir)

	g := newPersistGame(t)
	room := mgr.Create(g)
	seat0 := g.Seats[0].ID

	if _, _, err := room.Apply(seat0, func() error {
		g.WithWriteLock(func() {
			g.Seats[0].Life = 0
			g.State = game.StateEnded
		})
		return nil
	}); err != nil {
		t.Fatalf("Apply end: %v", err)
	}
	endSeq := room.Seq()

	mgr = restoreTestManager(t, dir)
	outcomes := mgr.RestoreRooms()
	if len(outcomes) != 1 || !outcomes[0].Restored() {
		t.Fatalf("ended table did not come back: %+v", outcomes)
	}
	back := mgr.Get(g.ID)
	if back.Game.CurrentState() != game.StateEnded {
		t.Errorf("state = %q, want ended", back.Game.CurrentState())
	}
	if back.Seq() != endSeq {
		t.Errorf("seq = %d, want %d", back.Seq(), endSeq)
	}
	if back.Game.Seats[0].Life != 0 {
		t.Errorf("life = %d, want 0 (the final state)", back.Game.Seats[0].Life)
	}
}

// TestOldEndedTableIsNotResurrected — past EndedTableRetention a
// finished table is not rebuilt, and its file goes, so boots do not
// rebuild it forever.
func TestOldEndedTableIsNotResurrected(t *testing.T) {
	dir := t.TempDir()
	mgr := restoreTestManager(t, dir)

	g := newPersistGame(t)
	room := mgr.Create(g)
	if _, _, err := room.Apply(g.Seats[0].ID, func() error {
		g.WithWriteLock(func() { g.State = game.StateEnded })
		return nil
	}); err != nil {
		t.Fatalf("Apply end: %v", err)
	}

	path := restorePointPath(dir, g.ID)
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read restore point: %v", err)
	}
	var file restorePointFile
	if err := json.Unmarshal(raw, &file); err != nil {
		t.Fatalf("decode: %v", err)
	}
	file.Snapshot.TakenAt = time.Now().Add(-EndedTableRetention - time.Hour)
	aged, err := json.Marshal(file)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	if err := os.WriteFile(path, aged, 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}

	mgr = restoreTestManager(t, dir)
	outcomes := mgr.RestoreRooms()
	if len(outcomes) != 1 || outcomes[0].Restored() || outcomes[0].Skipped == "" {
		t.Fatalf("outcomes = %+v, want one skipped", outcomes)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Errorf("old ended restore point was not removed (err=%v)", err)
	}
}

// TestUnwritableEndDropsTheLiveRestorePoint — an ended state that cannot
// be written as a restore point must not leave the older, live one on
// disk: a boot would bring the finished table back as active.
func TestUnwritableEndDropsTheLiveRestorePoint(t *testing.T) {
	dir := t.TempDir()
	mgr := restoreTestManager(t, dir)

	g := newPersistGame(t)
	room := mgr.Create(g)
	seat0 := g.Seats[0].ID

	if _, _, err := room.Apply(seat0, func() error {
		g.WithWriteLock(func() { g.Seats[0].Life = 5 })
		return nil
	}); err != nil {
		t.Fatalf("Apply: %v", err)
	}
	if _, err := os.Stat(restorePointPath(dir, g.ID)); err != nil {
		t.Fatalf("setup: no restore point was written: %v", err)
	}

	// The game ends holding a continuation, so the end cannot be
	// written as a restore point.
	if _, _, err := room.Apply(seat0, func() error {
		g.WithWriteLock(func() {
			g.State = game.StateEnded
			id := uuid.New()
			g.StackMeta = map[uuid.UUID]*game.StackItem{id: {
				ID:         id,
				Kind:       game.StackItemActivated,
				Controller: seat0,
				Label:      "some ability",
				Effect:     func(*game.Game, *game.StackItem) error { return nil },
			}}
		})
		return nil
	}); err != nil {
		t.Fatalf("Apply end: %v", err)
	}

	if _, err := os.Stat(restorePointPath(dir, g.ID)); !os.IsNotExist(err) {
		t.Errorf("the live restore point survived an unwritable end (err=%v)", err)
	}
	mgr = restoreTestManager(t, dir)
	if n := len(mgr.RestoreRooms()); n != 0 {
		t.Errorf("restore pass returned %d outcomes for an ended game, want 0", n)
	}
}

// TestFutureSchemaIsAbandonedNotGuessed is the version-skew policy at
// the boot layer: a file from a newer server is refused, the boot
// still succeeds, and the file is KEPT so rolling the binary forward
// brings the game back.
func TestFutureSchemaIsAbandonedNotGuessed(t *testing.T) {
	dir := t.TempDir()
	mgr := restoreTestManager(t, dir)

	g := newPersistGame(t)
	room := mgr.Create(g)
	if _, _, err := room.Apply(g.Seats[0].ID, func() error { return nil }); err != nil {
		t.Fatalf("Apply: %v", err)
	}

	path := restorePointPath(dir, g.ID)
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read restore point: %v", err)
	}
	var file restorePointFile
	if err := json.Unmarshal(raw, &file); err != nil {
		t.Fatalf("decode: %v", err)
	}
	file.Snapshot.Schema = game.SnapshotSchemaVersion + 1
	bumped, err := json.Marshal(file)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	if err := os.WriteFile(path, bumped, 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}

	mgr = restoreTestManager(t, dir)
	outcomes := mgr.RestoreRooms()
	if len(outcomes) != 1 {
		t.Fatalf("got %d outcomes, want 1", len(outcomes))
	}
	if outcomes[0].Restored() {
		t.Error("a snapshot from a newer server was restored; it must be abandoned instead")
	}
	if outcomes[0].Err == nil {
		t.Error("abandonment was not reported as an error")
	}
	if mgr.Get(g.ID) != nil {
		t.Error("abandoned game was registered anyway")
	}
	// The file must survive so a roll-forward recovers the game.
	if _, err := os.Stat(path); err != nil {
		t.Errorf("restore point was deleted; a roll-forward can no longer recover the game: %v", err)
	}
}

// TestCorruptRestorePointDoesNotStopTheBoot — one bad file must cost
// one game, not the server.
func TestCorruptRestorePointDoesNotStopTheBoot(t *testing.T) {
	dir := t.TempDir()
	mgr := restoreTestManager(t, dir)

	good := newPersistGame(t)
	room := mgr.Create(good)
	if _, _, err := room.Apply(good.Seats[0].ID, func() error { return nil }); err != nil {
		t.Fatalf("Apply: %v", err)
	}

	// A second file that is not valid JSON.
	bad := uuid.New()
	if err := os.MkdirAll(filepath.Join(dir, "restore"), 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.WriteFile(restorePointPath(dir, bad), []byte("{not json"), 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}

	mgr = restoreTestManager(t, dir)
	outcomes := mgr.RestoreRooms()
	if len(outcomes) != 2 {
		t.Fatalf("got %d outcomes, want 2", len(outcomes))
	}
	if mgr.Get(good.ID) == nil {
		t.Error("the healthy game did not come back alongside the corrupt one")
	}
}

// TestDeleteRemovesTheRestorePoint — an operator who deletes a game
// must not see it return at the next deploy.
func TestDeleteRemovesTheRestorePoint(t *testing.T) {
	dir := t.TempDir()
	mgr := restoreTestManager(t, dir)

	g := newPersistGame(t)
	room := mgr.Create(g)
	if _, _, err := room.Apply(g.Seats[0].ID, func() error { return nil }); err != nil {
		t.Fatalf("Apply: %v", err)
	}
	if _, err := os.Stat(restorePointPath(dir, g.ID)); err != nil {
		t.Fatalf("setup: no restore point: %v", err)
	}

	mgr.Delete(g.ID)

	if _, err := os.Stat(restorePointPath(dir, g.ID)); !os.IsNotExist(err) {
		t.Errorf("restore point survived Delete (err=%v)", err)
	}
}

// TestPersistenceDisabledWritesNothing — CMDCTRL_DATA_DIR="" is an
// explicit "no disk", and it must stay that way.
func TestPersistenceDisabledWritesNothing(t *testing.T) {
	mgr := restoreTestManager(t, "")
	g := newPersistGame(t)
	room := mgr.Create(g)
	if _, _, err := room.Apply(g.Seats[0].ID, func() error { return nil }); err != nil {
		t.Fatalf("Apply: %v", err)
	}
	if n := len(mgr.RestoreRooms()); n != 0 {
		t.Errorf("RestoreRooms returned %d outcomes with persistence disabled", n)
	}
}
