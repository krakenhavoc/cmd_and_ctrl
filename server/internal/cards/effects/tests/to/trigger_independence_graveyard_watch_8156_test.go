package teststo

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_graveyard_watch_8156_test.go — #8156: Disa the
// Restless's "whenever a Lhurgoyf permanent card is put into your
// graveyard from anywhere other than the battlefield" watches zone moves,
// so the reactor rule read it as reacting to every token a batch made
// (seeds 5151300 and 5151307: Young Pyromancer's Elemental beside Veyran's
// pumps).

const disaOracle8156 = "283bfc53-afd3-4d21-b7d5-5baba4232422"

// millOnNoncreature8156 is a probe: "whenever you cast a noncreature
// spell, mill a card", a step that puts a card into a graveyard from the
// library.
const millOnNoncreature8156 = "test-8156-mill-on-noncreature"

// Every catalog row that declares a graveyard filter matches no move the
// filter excludes: a permanent entering, a death, an exile. The probe card
// is a Lhurgoyf permanent card the row's controller owns, so the rest of
// a row's test would pass; a library-to-graveyard move of it must match
// for at least one row, or the probe proves nothing.
func TestGraveyardWatchRowsMatchOnlyTheirFilter(t *testing.T) {
	if len(effectstest.ProductionDefKeys) == 0 {
		t.Fatal("TestMain did not capture the production catalog keys")
	}
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	goyf := uuid.New()
	me.Graveyard.PushTop(game.Card{InstanceID: goyf, Name: "Probe Lhurgoyf", TypeLine: "Creature — Lhurgoyf",
		Owner: me.ID, Controller: me.ID})
	seen, matchedOwn := 0, 0
	for _, key := range effectstest.ProductionDefKeys {
		d := effects.Defs[key]
		if d == nil {
			continue
		}
		for i, r := range d.Triggered {
			if r.GraveyardWatch == (game.GraveyardWatch{}) {
				continue
			}
			seen++
			if r.AppliesTo == nil {
				t.Errorf("%s row %d: a graveyard watch with no AppliesTo matches everything", key, i)
				continue
			}
			src := &game.Card{InstanceID: uuid.New(), Name: key, Owner: me.ID, Controller: me.ID}
			applies := func(kind game.EventKind, from, to game.ZoneKind) (out bool) {
				g.WithWriteLock(func() {
					out = r.AppliesTo(game.Event{Kind: kind, CardID: goyf, Actor: me.ID, OldZone: from, NewZone: to}, src, game.Characteristic{}, g)
				})
				return out
			}
			for _, k := range r.Watches {
				for _, m := range []struct {
					name     string
					from, to game.ZoneKind
				}{
					{"a death", game.ZoneBattlefield, game.ZoneGraveyard},
					{"an entry from the hand", game.ZoneHand, game.ZoneBattlefield},
					{"a token's entry", "", game.ZoneBattlefield},
					{"an exile from the library", game.ZoneLibrary, game.ZoneExile},
					{"an exile from the battlefield", game.ZoneBattlefield, game.ZoneExile},
				} {
					if applies(k, m.from, m.to) {
						t.Errorf("%s row %d declares a not-from-the-battlefield graveyard watch but matches %s (%s)", key, i, m.name, k)
					}
				}
			}
			if applies(game.EventZoneMove, game.ZoneLibrary, game.ZoneGraveyard) {
				matchedOwn++
			}
		}
	}
	if seen == 0 {
		t.Fatal("no graveyard watch in the catalog: the probe reads the wrong registry")
	}
	if matchedOwn == 0 {
		t.Fatal("no graveyard-watch row matched a Lhurgoyf milled into its controller's graveyard: the probe's events are wrong")
	}
}

func disaAndPyromancer(t *testing.T) (*game.Game, *game.Player) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	for _, p := range g.Seats {
		p.TriggerOrder = game.TriggerOrderWhenItMatters
	}
	effectstest.PushCatalogPermanent(g, me.ID, "Disa the Restless", "Legendary Creature — Human Scout", disaOracle8156, false)
	effectstest.PushCatalogPermanent(g, me.ID, "Young Pyromancer", "Creature — Human Shaman", effectstest.B07YoungPyromancerOracle, false)
	effectstest.PushProwessCreature(g, me.ID, "Prowess Monk", 1, 1, "prowess")
	for i := 0; i < 3; i++ {
		effectstest.B02TopOfLibrary(me, "Library Card", "Instant")
	}
	return g, me
}

// An instant: Young Pyromancer's Elemental and the Monk's prowess. The
// Elemental's entry is a zone move Disa never matches.
func TestDisaBesideYoungPyromancerDoesNotAsk(t *testing.T) {
	g, me := disaAndPyromancer(t)
	effectstest.CastNoncreature(t, g)
	if ch := effectstest.SettleUntilOrderPrompt(t, g); ch != nil {
		t.Fatalf("asked for an order: %q", ch.TriggerOrderWhy)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.CountOnBattlefield(g, "Elemental", me.ID); got != 1 {
		t.Errorf("%d Elementals, want 1", got)
	}
}

// A mill of the caster's library beside them can put a Lhurgoyf card into
// the graveyard, which Disa sees: the prompt stays.
func TestDisaStillAsksBesideAMill(t *testing.T) {
	effectstest.RegisterForTest(t, effects.Spec{
		OracleID: millOnNoncreature8156, Name: "Noncreature Mill Probe",
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventCast, effects.B10NoncreatureSpellCastByYou, "Noncreature Mill Probe — mill a card",
				effects.Do(effects.MillCards{N: 1})),
		},
	})
	g, me := disaAndPyromancer(t)
	effectstest.PushCatalogPermanent(g, me.ID, "Noncreature Mill Probe", "Enchantment", millOnNoncreature8156, false)
	before := promptsByReason(t, game.TriggerOrderReasonReactor)
	effectstest.CastNoncreature(t, g)
	if ch := effectstest.SettleUntilOrderPrompt(t, g); ch == nil {
		t.Fatal("no prompt, want one")
	}
	if got := promptsByReason(t, game.TriggerOrderReasonReactor) - before; got != 1 {
		t.Errorf("counted %v under reactor, want 1", got)
	}
}
