package main

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"math/rand/v2"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/db"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/replayfile"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/ws"
)

type fixture struct {
	t   *testing.T
	dir string
	db  *db.DB
}

func newFixture(t *testing.T) *fixture {
	t.Helper()
	dir := t.TempDir()
	d, err := db.Open(context.Background(), dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = d.Close() })
	return &fixture{t: t, dir: dir, db: d}
}

func (f *fixture) exec(q string, args ...any) {
	f.t.Helper()
	if _, err := f.db.Exec(q, args...); err != nil {
		f.t.Fatalf("%s: %v", q, err)
	}
}

func (f *fixture) files(id uuid.UUID) []string {
	return []string{
		filepath.Join(f.dir, "replays", id.String()+".jsonl"),
		filepath.Join(f.dir, "games", id.String()+".json"),
		filepath.Join(f.dir, "restore", id.String()+".json"),
	}
}

// game plays a short game between person and other and leaves its files two
// hours old. With deleted, person's account is deleted and the files are as
// the scrub before #7969 left them: the seat renamed, the words not.
func (f *fixture) game(person, other string, deleted bool) uuid.UUID {
	f.t.Helper()
	g := game.NewGame()
	var ids []uuid.UUID
	for i, name := range []string{person, other} {
		deck := []game.Card{game.NewCommander(fmt.Sprintf("Chief %d", i), uuid.Nil)}
		for j := range 20 {
			card := game.NewCard(fmt.Sprintf("Persephone's Garden %d", j), uuid.Nil)
			card.TypeLine = "Land"
			deck = append(deck, card)
		}
		p, err := g.AddPlayer(name, deck)
		if err != nil {
			f.t.Fatal(err)
		}
		ids = append(ids, p.ID)
	}
	if err := g.Start(rand.New(rand.NewPCG(1, 1))); err != nil {
		f.t.Fatal(err)
	}
	room := ws.NewRoomManager(slog.New(slog.NewTextHandler(io.Discard, nil)), f.dir).Create(g)
	for range 3 {
		if _, _, err := room.ApplyExternal(func() error {
			g.EmitEvent(game.Event{Kind: game.EventChangeLife, Actor: ids[0], Target: ids[0], Amount: -1})
			g.EmitEvent(game.Event{Kind: game.EventPlayerChosen, Actor: ids[1], Target: ids[0], Label: person})
			g.EmitEvent(game.Event{Kind: game.EventLoopRecording, Actor: ids[1], Label: "proposed a loop. " + person + ": library -3"})
			return nil
		}); err != nil {
			f.t.Fatal(err)
		}
	}
	if err := g.Concede(ids[0]); err != nil {
		f.t.Fatal(err)
	}
	if _, _, err := room.ApplyExternal(func() error { return nil }); err != nil {
		f.t.Fatal(err)
	}
	room.FlushRestorePoint()

	user := uuid.NewString()
	f.exec(`INSERT INTO users (id, display_name, created_at, last_seen_at) VALUES (?, ?, 1, 1)`, user, person)
	f.exec(`INSERT INTO games (id, name, state, created_at) VALUES (?, 'g', 'ended', 1)`, g.ID.String())
	for i, name := range []string{person, other} {
		var uid any
		if i == 0 {
			uid = user
		}
		f.exec(`INSERT INTO seats (game_id, seat, player_id, user_id, guest_name) VALUES (?, ?, ?, ?, ?)`, g.ID.String(), i, ids[i].String(), uid, name)
	}
	if deleted {
		f.exec(`UPDATE users SET deleted_at = 1, display_name = 'Deleted player' WHERE id = ?`, user)
		f.exec(`UPDATE seats SET guest_name = 'Deleted player' WHERE user_id = ?`, user)
	}
	old := time.Now().Add(-2 * time.Hour)
	for _, path := range f.files(g.ID) {
		raw, err := os.ReadFile(path)
		if err != nil {
			f.t.Fatal(err)
		}
		if deleted {
			raw = bytes.ReplaceAll(raw, []byte(`"name":"`+person+`"`), []byte(`"name":"Deleted player"`))
		}
		if !bytes.Contains(raw, []byte(person)) {
			f.t.Fatalf("setup: %s does not name the person", filepath.Base(filepath.Dir(path)))
		}
		if err := os.WriteFile(path, raw, 0o600); err != nil {
			f.t.Fatal(err)
		}
		if err := os.Chtimes(path, old, old); err != nil {
			f.t.Fatal(err)
		}
	}
	return g.ID
}

func (f *fixture) run(apply bool) (summary, string) {
	f.t.Helper()
	var out bytes.Buffer
	sum, err := run(context.Background(), f.dir, apply, time.Now(), &out)
	if err != nil {
		f.t.Fatal(err)
	}
	return sum, out.String()
}

// tree is every file under the data dir but the database, with its time.
func (f *fixture) tree() map[string]string {
	f.t.Helper()
	out := map[string]string{}
	err := filepath.WalkDir(f.dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || filepath.Base(filepath.Dir(p)) == "db" {
			return err
		}
		raw, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		info, err := d.Info()
		out[p] = info.ModTime().String() + string(raw)
		return err
	})
	if err != nil {
		f.t.Fatal(err)
	}
	return out
}

func same(a, b map[string]string) bool {
	if len(a) != len(b) {
		return false
	}
	for k := range a {
		if a[k] != b[k] {
			return false
		}
	}
	return true
}

func (f *fixture) text(path string) string {
	f.t.Helper()
	r, err := replayfile.Open(path)
	if err != nil {
		f.t.Fatal(err)
	}
	defer func() { _ = r.Close() }()
	raw, err := io.ReadAll(r)
	if err != nil {
		f.t.Fatal(err)
	}
	return string(raw)
}

func TestScrubsWhatAnEarlierDeletionLeft(t *testing.T) {
	f := newFixture(t)
	// A card and the other player have the person's name inside theirs.
	id := f.game("Persephone", "Persephone Bell", true)
	kept := f.game("Demeter", "Hades", false)
	if err := compress(f.files(id)[0]); err != nil {
		t.Fatal(err)
	}
	f.exec(`UPDATE games SET name = 'persephone, Persephone Bell' WHERE id = ?`, id.String())
	before := f.tree()

	sum, out := f.run(false)
	if !same(before, f.tree()) || f.table(id) != "persephone, Persephone Bell" {
		t.Error("a dry run changed something")
	}
	if sum.TableNames != 1 {
		t.Errorf("dry run: %+v", sum)
	}
	if sum.Games != 1 || sum.Scrubbed != 1 || sum.Files != 3 || sum.Busy+sum.Failed+sum.NameUnknown+sum.NotShown != 0 {
		t.Errorf("dry run: %+v\n%s", sum, out)
	}
	applied, out2 := f.run(true)
	if applied != sum {
		t.Errorf("the dry run counted %+v and the real one %+v", sum, applied)
	}
	for _, name := range []string{"Persephone", "Demeter", "Hades"} {
		if strings.Contains(out+out2, name) {
			t.Errorf("the output names %q:\n%s%s", name, out, out2)
		}
	}
	if got := f.table(id); got != "Deleted player, Persephone Bell" {
		t.Errorf("the table is called %q", got)
	}
	after := f.tree()
	for _, p := range f.files(kept) {
		if after[p] != before[p] {
			t.Errorf("a game with no deleted player changed: %s", p)
		}
	}
	if _, err := os.Stat(replayfile.Compressed(f.files(id)[0])); err != nil {
		t.Errorf("the replay is no longer compressed: %v", err)
	}
	for i, p := range f.files(id) {
		text := f.text(p)
		// Whatever is left of the name belongs to someone or something else.
		left := strings.NewReplacer("Persephone Bell", "", "Persephone's Garden", "").Replace(text)
		if at := strings.Index(left, "Persephone"); at >= 0 {
			t.Errorf("%s still names the person: …%s…", p, left[max(0, at-60):min(len(left), at+60)])
		}
		if !strings.Contains(text, "Persephone Bell") || !strings.Contains(text, "Persephone's Garden 1") {
			t.Errorf("%s lost the other player or a card", p)
		}
		if i < 2 && (!strings.Contains(text, "Persephone Bell chose Deleted player for") || !strings.Contains(text, "Deleted player: library -3")) {
			t.Errorf("%s lost a line", p)
		}
	}

	again, _ := f.run(true)
	if again.Files != 0 || again.TableNames != 0 || again.Games != 1 || !same(after, f.tree()) {
		t.Errorf("a second run found more: %+v", again)
	}
}

func compress(path string) error {
	_, _, err := replayfile.Compress(path, func(swap func() error) error { return swap() })
	return err
}

// Files restored from a backup older than the deletion still have the
// person's seat as it was.
func TestScrubsFilesNoDeletionHasReached(t *testing.T) {
	f := newFixture(t)
	id := f.game("Persephone", "Hades", false)
	f.exec(`UPDATE users SET deleted_at = 1`)
	if sum, out := f.run(true); sum.Files != 3 || sum.NotShown != 0 {
		t.Errorf("%+v\n%s", sum, out)
	}
	for _, p := range f.files(id) {
		if strings.Contains(strings.ReplaceAll(f.text(p), "Persephone's Garden", ""), "Persephone") {
			t.Errorf("%s still names the person", p)
		}
	}
}

// A server may be writing to a game that was used lately, so it waits.
func TestLeavesAGameInUseAlone(t *testing.T) {
	f := newFixture(t)
	id := f.game("Persephone", "Hades", true)
	now := time.Now()
	if err := os.Chtimes(f.files(id)[2], now, now); err != nil {
		t.Fatal(err)
	}
	before := f.tree()
	sum, out := f.run(true)
	if sum.Busy != 1 || sum.Files != 0 || sum.TableNames != 0 || !same(before, f.tree()) {
		t.Errorf("%+v\n%s", sum, out)
	}
}

// With no line that says what the person was called, the lines about them
// go, and the run says so.
func TestNeutralLinesWhenTheNameIsNotFound(t *testing.T) {
	f := newFixture(t)
	id := f.game("Persephone", "Hades", true)
	for _, p := range f.files(id)[1:] {
		if err := os.Remove(p); err != nil {
			t.Fatal(err)
		}
	}
	path := f.files(id)[0]
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	// An older server's words for the lines the name is read from.
	raw := strings.NewReplacer("Persephone lost 1 life", "Persephone: 1 less life", "Persephone drew", "Persephone took", "— Persephone ·", "· Persephone ·").Replace(f.text(path))
	raw = strings.ReplaceAll(raw, `"label":"proposed a loop. Persephone: library -3",`, "")
	if err := os.WriteFile(path, []byte(raw), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(path, info.ModTime(), info.ModTime()); err != nil {
		t.Fatal(err)
	}
	sum, out := f.run(true)
	if sum.NameUnknown != 1 || sum.NotShown == 0 || !strings.Contains(out, id.String()) {
		t.Errorf("%+v\n%s", sum, out)
	}
	text := f.text(path)
	if strings.Contains(text, "Persephone: 1 less") || strings.Contains(text, "Hades chose Persephone") {
		t.Error("a line about the person was kept")
	}
	if again, _ := f.run(true); again.Files != 0 {
		t.Errorf("a second run found more: %+v", again)
	}
}

// A generated name says its creator's, with or without a seat or files, and
// a rematch may be named after someone who stays.
func TestTableNamesOfADeletedCreator(t *testing.T) {
	f := newFixture(t)
	f.exec(`INSERT INTO users (id, display_name, created_at, last_seen_at, deleted_at) VALUES ('gone', 'Deleted player', 1, 1, 1), ('stays', 'Hades', 1, 1, NULL)`)
	tables := []struct{ name, by, want string }{
		{"Persephone's Grumpy Goblin (rematch)", "gone", "Deleted player's Grumpy Goblin (rematch)"},
		{"Everyone Versus Hades", "gone", "Everyone Versus Hades"},
		{"Everyone Versus Persephone", "stays", "Everyone Versus Persephone"},
		{"The Grumpy Goblin Heist", "gone", "The Grumpy Goblin Heist"},
	}
	ids := make([]uuid.UUID, len(tables))
	for i, c := range tables {
		ids[i] = uuid.New()
		f.exec(`INSERT INTO games (id, name, created_by, state, created_at) VALUES (?, ?, ?, 'ended', 1)`, ids[i].String(), c.name, c.by)
		f.exec(`INSERT INTO seats (game_id, seat, player_id, user_id, guest_name) VALUES (?, 0, ?, 'stays', 'Hades')`, ids[i].String(), uuid.NewString())
	}
	sum, out := f.run(true)
	if sum.TableNames != 1 || sum.Games != 3 || sum.Failed != 0 {
		t.Errorf("%+v\n%s", sum, out)
	}
	for i, c := range tables {
		if got := f.table(ids[i]); got != c.want {
			t.Errorf("%q became %q, want %q", c.name, got, c.want)
		}
	}
}

func (f *fixture) table(id uuid.UUID) string {
	f.t.Helper()
	var name string
	if err := f.db.QueryRow(`SELECT name FROM games WHERE id = ?`, id.String()).Scan(&name); err != nil {
		f.t.Fatal(err)
	}
	return name
}

func TestNeedsAnExistingDatabase(t *testing.T) {
	dir := t.TempDir()
	if _, err := run(context.Background(), dir, true, time.Now(), io.Discard); err == nil {
		t.Error("ran with no database")
	}
	if left, _ := os.ReadDir(dir); len(left) != 0 {
		t.Errorf("it created %v", left)
	}
}
