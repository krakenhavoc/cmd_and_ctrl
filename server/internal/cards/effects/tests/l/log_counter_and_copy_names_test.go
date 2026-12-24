package testsl

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// log_counter_and_copy_names_test.go — #7596. The public log names the
// source of an ability that counters a spell, and a copy of a spell after
// the copy has ceased to exist, for every viewer and after a restore; and
// it still says "a card" for whatever a viewer may not identify.

const (
	logNamesJinOracle     = "f5daadc1-98ff-480a-82bb-fe7bfaa7b60e"
	logNamesCounterOracle = "cc187110-1148-4090-bbb8-e205694a39f5"
	logNamesStifleOracle  = "b3b00911-ece7-4484-bc36-f211ce72b6cc"
	logNamesJinCountered  = "Jin-Gitaxias, Progress Tyrant countered Mind Stone"
)

// logLinesByViewer is each seat's and the spectator's log text.
func logLinesByViewer(g *game.Game) map[string][]string {
	viewers := []string{protocol.SpectatorViewerID}
	for _, p := range g.Seats {
		viewers = append(viewers, p.ID.String())
	}
	out := map[string][]string{}
	for _, viewer := range viewers {
		for _, e := range protocol.FilterViewFor(protocol.ViewOfGame(g), viewer).Log {
			out[viewer] = append(out[viewer], e.Text)
		}
	}
	return out
}

// wantLines asserts that every viewer reads each line, live and in a game
// restored from a snapshot, and that a restore changes no line at all.
func wantLines(t *testing.T, g *game.Game, want ...string) {
	t.Helper()
	live := logLinesByViewer(g)
	for viewer, lines := range live {
		for _, w := range want {
			if !slices.Contains(lines, w) {
				t.Errorf("viewer %s: no line %q in:\n%s", viewer, w, strings.Join(lines, "\n"))
			}
		}
	}
	for viewer, lines := range logLinesByViewer(effectstest.RestoreRoundTrip(t, g, false)) {
		if !slices.Equal(lines, live[viewer]) {
			t.Errorf("viewer %s: the log changed across a restore:\n%s\nwas:\n%s",
				viewer, strings.Join(lines, "\n"), strings.Join(live[viewer], "\n"))
		}
	}
}

// everyoneKnows makes the card public, as a real entry would.
func everyoneKnows(g *game.Game, id uuid.UUID) {
	g.WithWriteLock(func() {
		c, _ := g.LookupCardPtrForEffect(id)
		for _, s := range g.Seats {
			c.AddKnower(s.ID)
		}
	})
}

// castMindStoneIntoJin puts Jin-Gitaxias under seat 1 and has seat 0 cast
// Mind Stone; the counter trigger is on the stack above it.
func castMindStoneIntoJin(t *testing.T, typeLine string) (g *game.Game, jin uuid.UUID) {
	t.Helper()
	g = effectstest.NewCatalogGame(t)
	jin = effectstest.B12Push(g, g.Seats[1].ID, "Jin-Gitaxias, Progress Tyrant", typeLine, logNamesJinOracle, 5, 5)
	everyoneKnows(g, jin)
	effectstest.CastCatalogSpell(t, g, "Mind Stone", "Artifact", "", nil)
	return g, jin
}

func TestLogNamesTheSourceOfACounteringAbility(t *testing.T) {
	g, _ := castMindStoneIntoJin(t, "Legendary Creature — Phyrexian Praetor")
	effectstest.PassPriorityAroundTable(t, g)
	wantLines(t, g, logNamesJinCountered)
}

// A token source that dies in response is in no zone when its ability
// counters: its name comes from what the log already said about it.
func TestLogNamesACounteringTokenThatHasCeasedToExist(t *testing.T) {
	g, jin := castMindStoneIntoJin(t, "Token Legendary Creature — Phyrexian Praetor")
	g.WithWriteLock(func() {
		if err := g.SacrificePermanentForEffect(jin); err != nil {
			t.Fatalf("SacrificePermanentForEffect: %v", err)
		}
	})
	g.RunStateChecksForTest()
	if _, ok := g.LookupCardForEffect(jin); ok {
		t.Fatal("the token still exists; the setup is wrong")
	}
	effectstest.PassPriorityAroundTable(t, g)
	wantLines(t, g, logNamesJinCountered)
}

// Ward's counter lands when its payment prompt is declined.
func TestLogNamesAWardThatCounteredAfterAPrompt(t *testing.T) {
	g, _, opp, warded := effectstest.WardTable(t, "Graveyard Trespasser", "Creature — Human Werewolf", "0bbd6cad-9b6f-45a6-9f2e-d7b4853586ae")
	everyoneKnows(g, warded)
	effectstest.FillHand(opp, "Filler A")
	effectstest.BoltWardedCreature(t, g, opp, warded)
	prompt := effectstest.PassUntilConfirmFor(t, g, opp.ID)
	if prompt == nil {
		t.Fatal("no ward prompt")
	}
	g = effectstest.RestoreRoundTrip(t, g, false)
	if err := g.ResolveConfirm(prompt.ID, opp.ID, false); err != nil {
		t.Fatalf("ResolveConfirm: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	wantLines(t, g, "Graveyard Trespasser countered Lightning Bolt")
}

// A source that a viewer may not identify by the time the line is read is
// "a card" to that viewer, and in a hidden zone its ID goes too.
func TestLogHidesACounteringSourceTheViewerMayNotIdentify(t *testing.T) {
	for name, hide := range map[string]func(*game.Game, uuid.UUID){
		"turned face down": func(g *game.Game, jin uuid.UUID) {
			c, _ := g.LookupCardPtrForEffect(jin)
			c.FaceDown, c.FaceDownKind = true, game.FaceDownMorphed
			c.ClearKnown()
			c.AddKnower(g.Seats[1].ID)
		},
		"in a hand": func(g *game.Game, jin uuid.UUID) {
			c, err := g.Battlefield.Remove(jin)
			if err != nil {
				t.Fatalf("Remove: %v", err)
			}
			c.ClearKnown()
			c.AddKnower(g.Seats[1].ID)
			g.Seats[1].Hand.PushTop(c)
		},
	} {
		t.Run(name, func(t *testing.T) {
			g, jin := castMindStoneIntoJin(t, "Legendary Creature — Phyrexian Praetor")
			effectstest.PassPriorityAroundTable(t, g)
			g.WithWriteLock(func() { hide(g, jin) })
			for _, viewer := range []string{g.Seats[0].ID.String(), protocol.SpectatorViewerID} {
				found := false
				for _, e := range protocol.FilterViewFor(protocol.ViewOfGame(g), viewer).Log {
					if e.Kind != protocol.LogCounter {
						continue
					}
					found = true
					if e.Text != "a card countered Mind Stone" || e.CardID != "" {
						t.Errorf("viewer %s: text %q card_id %q, want an unnamed source", viewer, e.Text, e.CardID)
					}
				}
				if !found {
					t.Errorf("viewer %s: no counter line", viewer)
				}
			}
		})
	}
}

// A spell that counters an ability is named, and hiding that spell later
// does not take the countered ability's label off the line.
func TestLogNamesASpellThatCounteredAnAbility(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	src := effectstest.CtrlPushCreature(g, g.Seats[1].ID, "Ticking Bear")
	everyoneKnows(g, src)
	const label = "Ticking Bear — draw a card"
	if err := g.AnnounceTrigger(g.Seats[1].ID, src, game.AbilityParams{Label: label}); err != nil {
		t.Fatalf("AnnounceTrigger: %v", err)
	}
	var ability uuid.UUID
	for id := range g.StackMeta {
		ability = id
	}
	stifle := effectstest.CastCatalogSpell(t, g, "Stifle", "Instant", logNamesStifleOracle,
		[]game.TargetRef{{Kind: game.TargetCard, ID: ability}})
	effectstest.PassPriorityAroundTable(t, g)
	wantLines(t, g, "Stifle countered "+label)

	me := g.Seats[g.Turn.ActiveSeat]
	g.WithWriteLock(func() {
		c, err := me.Graveyard.Remove(stifle)
		if err != nil {
			t.Fatalf("Remove: %v", err)
		}
		c.ClearKnown()
		me.Library.PushTop(c)
	})
	for viewer, lines := range logLinesByViewer(g) {
		if !slices.Contains(lines, "a card countered "+label) {
			t.Errorf("viewer %s: want the ability still named and the spell not:\n%s", viewer, strings.Join(lines, "\n"))
		}
	}
}

// copySpell copies the spell for the active player and returns the copy.
func copySpell(t *testing.T, g *game.Game, spell uuid.UUID) uuid.UUID {
	t.Helper()
	var cp uuid.UUID
	g.WithWriteLock(func() {
		if err := g.CopySpellForEffect(spell, g.Seats[g.Turn.ActiveSeat].ID, false, nil); err != nil {
			t.Fatalf("CopySpellForEffect: %v", err)
		}
		for id, item := range g.StackMeta {
			if item != nil && item.IsCopy {
				cp = id
			}
		}
	})
	if cp == uuid.Nil {
		t.Fatal("no copy on the stack")
	}
	return cp
}

// linesAbout is what every viewer reads on the entries whose card is id.
func linesAbout(g *game.Game, id uuid.UUID) []string {
	var out []string
	for _, e := range protocol.FilterViewFor(protocol.ViewOfGame(g), g.Seats[1].ID.String()).Log {
		if e.CardID == id.String() {
			out = append(out, e.Text)
		}
	}
	return out
}

// The copy's lines are its own: the original would give the same text, so
// they are read off the copy's ID.
func TestLogNamesACopyOfASpellOnceItIsGone(t *testing.T) {
	for _, typeLine := range []string{"Sorcery", "Artifact"} {
		t.Run(typeLine, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			spell := effectstest.CastCatalogSpell(t, g, "Wan Shi Tong, Librarian", typeLine, "", nil)
			cp := copySpell(t, g, spell)
			effectstest.PassPriorityAroundTable(t, g)
			want := []string{"Wan Shi Tong, Librarian resolved", "Wan Shi Tong, Librarian ceased to exist"}
			if got := linesAbout(g, cp); !slices.Equal(got, want) {
				t.Errorf("the copy's lines = %q, want %q", got, want)
			}
			wantLines(t, g, want...)
		})
	}
}

// The vote's ballots, the resolved line and the ceasing of a copy whose
// resolution waited on its prompts, with a restore in the middle of them.
func TestLogNamesACopiedVoteAcrossARestore(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	order := effectstest.VoteOrder(g)
	effectstest.CtrlPushCreature(g, order[1].ID, "Voted Bear")
	effectstest.CtrlPushCreature(g, order[2].ID, "Other Bear")
	spell := effectstest.CastCatalogSpell(t, g, "Council's Judgment", "Sorcery", effectstest.CouncilsJudgmentOracle, nil)
	cp := copySpell(t, g, spell)
	effectstest.PassPriorityAroundTable(t, g)
	for i, p := range order {
		if i == 2 {
			g = effectstest.RestoreRoundTrip(t, g, false)
		}
		effectstest.VoteFor(t, g, p.ID, "Voted Bear")
	}
	if g.Stack.Contains(cp) {
		t.Fatal("the copy is still on the stack")
	}
	var want []string
	for _, p := range order {
		want = append(want, fmt.Sprintf("%s voted for Voted Bear (Council's Judgment)", p.Name))
	}
	want = append(want, "Council's Judgment resolved", "Council's Judgment ceased to exist")
	if got := linesAbout(g, cp); !slices.Equal(got, want) {
		t.Errorf("the copy's lines = %q, want %q", got, want)
	}
	wantLines(t, g, want...)
}

// Both ends of a counter can be copies: a copied Counterspell counters a
// copy, and neither is anywhere afterwards.
func TestLogNamesACopyThatCounteredACopy(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	bolt := effectstest.CastCatalogSpell(t, g, "Plain Sorcery", "Sorcery", "", nil)
	cp := copySpell(t, g, bolt)
	counter := effectstest.CastCatalogSpell(t, g, "Counterspell", "Instant", logNamesCounterOracle,
		[]game.TargetRef{{Kind: game.TargetCard, ID: cp}})
	g.WithWriteLock(func() {
		if err := g.CopySpellForEffect(counter, g.Seats[g.Turn.ActiveSeat].ID, false, nil); err != nil {
			t.Fatalf("CopySpellForEffect: %v", err)
		}
	})
	effectstest.PassPriorityAroundTable(t, g)
	for _, e := range protocol.ViewOfGame(g).Log {
		if e.Kind == protocol.LogCounter && e.CardID == counter.String() {
			t.Fatal("the original countered; the setup is wrong")
		}
	}
	wantLines(t, g, "Counterspell countered Plain Sorcery")
}

// A copy of a face-down spell copies its face-down values, which have no
// name (CR 707.2, CR 708.2), and what the original is was never public.
func TestLogDoesNotNameACopyOfAFaceDownSpell(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	spell := effectstest.CastCatalogSpell(t, g, "Secret Sphinx", "Creature — Sphinx", "", nil)
	g.WithWriteLock(func() {
		c, _ := g.LookupCardPtrForEffect(spell)
		c.FaceDown, c.FaceDownKind = true, game.FaceDownMorphed
	})
	cp := copySpell(t, g, spell)
	g.WithWriteLock(func() {
		if err := g.CounterTargetForEffect(cp); err != nil {
			t.Fatalf("CounterTargetForEffect: %v", err)
		}
	})
	for _, ev := range g.Events {
		if ev.CardID == cp && len(ev.PublicNames) != 0 {
			t.Errorf("%s names a face-down copy: %v", ev.Kind, ev.PublicNames)
		}
	}
	counters := 0
	for _, p := range g.Seats {
		for _, e := range protocol.FilterViewFor(protocol.ViewOfGame(g), p.ID.String()).Log {
			if e.Kind != protocol.LogCounter {
				continue
			}
			counters++
			if e.Text != "a card countered a card" {
				t.Errorf("seat %s reads %q, want nothing named", p.Name, e.Text)
			}
		}
	}
	if counters != len(g.Seats) {
		t.Errorf("%d counter lines, want one per seat", counters)
	}
}
