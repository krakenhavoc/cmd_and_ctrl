package teststo

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_graveyard_moves_8403_test.go — #8403: a token
// being created emits a zone move, and Syr Konrad's and Turntimber
// Sower's rows watch zone moves, so every token batch beside them asked
// "Syr Konrad watches cards changing zones". They see only cards put into
// a graveyard or leaving one (GraveyardWatch.GraveyardMovesOnly).

const (
	t65SyrKonradOracle  = "14c3ff84-1e82-4606-a433-869fc52cc382"
	t65TurntimberOracle = "23d7d8ba-5237-4ffc-bd5f-b07ff9ec73af"
)

// Every row that declares GraveyardMovesOnly matches no zone move that
// neither puts a card into a graveyard nor takes one out: a token's
// entry, a cast creature's entry, an exile from the library or the
// battlefield, a bounce. A probe creature card and a probe land card the
// row's controller owns are moved, so the rest of a row's test would
// pass; one of them milled must match for every row, or the probe proves
// nothing.
func TestGraveyardMovesOnlyRowsMatchOnlyTheirFilter(t *testing.T) {
	if len(effectstest.ProductionDefKeys) == 0 {
		t.Fatal("TestMain did not capture the production catalog keys")
	}
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	creature, land := uuid.New(), uuid.New()
	me.Graveyard.PushTop(game.Card{InstanceID: creature, Name: "Probe Bear", TypeLine: "Creature — Bear", Owner: me.ID, Controller: me.ID})
	me.Graveyard.PushTop(game.Card{InstanceID: land, Name: "Probe Forest", TypeLine: "Basic Land — Forest", Owner: me.ID, Controller: me.ID})
	seen := 0
	for _, key := range effectstest.ProductionDefKeys {
		d := effects.Defs[key]
		if d == nil {
			continue
		}
		for i, r := range d.Triggered {
			if !r.GraveyardWatch.GraveyardMovesOnly {
				continue
			}
			seen++
			if r.AppliesTo == nil {
				t.Errorf("%s row %d: GraveyardMovesOnly with no AppliesTo matches everything", key, i)
				continue
			}
			src := &game.Card{InstanceID: uuid.New(), Name: key, Owner: me.ID, Controller: me.ID}
			applies := func(id uuid.UUID, from, to game.ZoneKind) (out bool) {
				g.WithWriteLock(func() {
					out = r.AppliesTo(game.Event{Kind: game.EventZoneMove, CardID: id, Actor: me.ID, OldZone: from, NewZone: to}, src, game.Characteristic{}, g)
				})
				return out
			}
			matched := false
			for _, id := range []uuid.UUID{creature, land} {
				for _, m := range []struct {
					name     string
					from, to game.ZoneKind
				}{
					{"a token's entry", "", game.ZoneBattlefield},
					{"an entry from the hand", game.ZoneHand, game.ZoneBattlefield},
					{"an entry from the stack", game.ZoneStack, game.ZoneBattlefield},
					{"an exile from the library", game.ZoneLibrary, game.ZoneExile},
					{"an exile from the battlefield", game.ZoneBattlefield, game.ZoneExile},
					{"a bounce", game.ZoneBattlefield, game.ZoneHand},
					{"a tutor to the hand", game.ZoneLibrary, game.ZoneHand},
				} {
					if applies(id, m.from, m.to) {
						t.Errorf("%s row %d declares GraveyardMovesOnly but matches %s", key, i, m.name)
					}
				}
				matched = matched || applies(id, game.ZoneLibrary, game.ZoneGraveyard)
			}
			if !matched {
				t.Errorf("%s row %d declares GraveyardMovesOnly but matched neither probe card milled: the probe proves nothing for it", key, i)
			}
		}
	}
	if seen < 2 {
		t.Fatalf("%d GraveyardMovesOnly rows in the catalog, want at least Syr Konrad and Turntimber Sower", seen)
	}
}

// An instant under Young Pyromancer and Guttersnipe makes an Elemental
// and deals 2 to each opponent: beside Syr Konrad or Turntimber Sower,
// neither of which sees a token come into the game, no prompt.
func TestGraveyardMoveWatchersDoNotAskBesideATokenBatch(t *testing.T) {
	for _, w := range []struct{ name, typeLine, oracle string }{
		{"Syr Konrad, the Grim", "Legendary Creature — Human Knight", t65SyrKonradOracle},
		{"Turntimber Sower", "Creature — Elf Druid", t65TurntimberOracle},
	} {
		t.Run(w.name, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			me, opp := g.Seats[0], g.Seats[1]
			effectstest.AdvanceToMain(t, g)
			effectstest.PushCatalogPermanent(g, me.ID, w.name, w.typeLine, w.oracle, false)
			effectstest.PushCatalogPermanent(g, me.ID, "Young Pyromancer", "Creature — Human Shaman", youngPyromancerOracle8, false)
			effectstest.PushCatalogPermanent(g, me.ID, "Guttersnipe", "Creature — Goblin Shaman", effectstest.B03GuttersnipeOracle, false)
			oppLife := opp.Life
			effectstest.CastCatalogSpell(t, g, "Sandbox Instant", "Instant", "", nil)
			if ch := effectstest.SettleUntilOrderPrompt(t, g); ch != nil {
				t.Fatalf("Young Pyromancer and Guttersnipe beside %s asked: %q", w.name, ch.TriggerOrderWhy)
			}
			effectstest.SettleWithoutPrompts(t, g)
			if n := len(effectstest.BattlefieldIDsNamed(g, "Elemental")); n != 1 {
				t.Errorf("%d Elementals, want 1", n)
			}
			if opp.Life != oppLife-2 {
				t.Errorf("opponent's life %d → %d, want -2", oppLife, opp.Life)
			}
		})
	}
}

// A mill beside the token can put a card into the graveyard, which Syr
// Konrad sees: the prompt stays.
func TestSyrKonradStillAsksBesideAMill(t *testing.T) {
	effectstest.RegisterForTest(t, effects.Spec{
		OracleID: millOnNoncreature8156, Name: "Noncreature Mill Probe",
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventCast, effects.B10NoncreatureSpellCastByYou, "Noncreature Mill Probe — mill a card",
				effects.Do(effects.MillCards{N: 1})),
		},
	})
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	for i := 0; i < 3; i++ {
		effectstest.B02TopOfLibrary(me, "Library Card", "Creature — Bear")
	}
	effectstest.PushCatalogPermanent(g, me.ID, "Syr Konrad, the Grim", "Legendary Creature — Human Knight", t65SyrKonradOracle, false)
	effectstest.PushCatalogPermanent(g, me.ID, "Young Pyromancer", "Creature — Human Shaman", youngPyromancerOracle8, false)
	effectstest.PushCatalogPermanent(g, me.ID, "Noncreature Mill Probe", "Enchantment", millOnNoncreature8156, false)
	effectstest.CastCatalogSpell(t, g, "Sandbox Instant", "Instant", "", nil)
	if ch := effectstest.SettleUntilOrderPrompt(t, g); ch == nil {
		t.Fatal("a mill beside Young Pyromancer under Syr Konrad did not ask")
	}
}
