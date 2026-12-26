package testsr

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// restricted_purpose_autopay_test.go — mana restricted to the very payment
// a special action or a cumulative upkeep makes is planned by auto-pay
// (ADR 0040's amendment of 2026-12-26). Before it, plansRestricted admitted
// restricted mana for a cast or an activation only, so each of these
// boards read as unpayable: the move list offered no special action and
// auto-pay refused, though tapping the source by hand paid.
//
//	Overgrown Zealot    "{T}: Add two mana of any one color. Spend this
//	                     mana only to turn permanents face up."
//	Karfell Harbinger   "{T}: Add {U}. Spend this mana only to foretell a
//	                     card from your hand or cast an instant or sorcery
//	                     spell."
//	Creeping Peeper     "{T}: Add {C}. Spend this mana only to cast an
//	                     enchantment spell, unlock a door, or turn a
//	                     permanent face up."
//	Adarkar Unicorn     "{T}: Add {U} or {C}{U}. Spend this mana only to
//	                     pay cumulative upkeep costs."

const (
	rpaZealotOracle    = "5146b291-1170-481f-a4b9-709dd5c4b09c"
	rpaHarbingerOracle = "0507a9d2-cbad-4a7b-b888-fbd5ac1ed02f"
	rpaPeeperOracle    = "acf22340-7ff9-443f-a846-c44bb5a3f4e7"
	rpaUnicornOracle   = "287cd5e8-51e2-42a4-a139-c112ff89706d"
	rpaSmokyLounge     = "4f70b0ee-c24c-45fa-b878-9ba69266344f"
)

// rpaSpecialActions is the special-action moves the enumerator offers
// `seat` on `card`.
func rpaSpecialActions(g *game.Game, seat, card uuid.UUID) []legal.Move {
	var out []legal.Move
	for _, m := range legal.EnumerateFor(g, seat) {
		if m.Kind == legal.KindSpecialAction && m.Source == card {
			out = append(out, m)
		}
	}
	return out
}

// rpaUpkeepSpec registers a test permanent with one cumulative upkeep and
// puts it onto the battlefield under seat 1.
func rpaUpkeepSpec(t *testing.T, g *game.Game, oracle, label string, ab game.TriggeredAbility) uuid.UUID {
	t.Helper()
	effectstest.RegisterForTest(t, effects.Spec{OracleID: oracle, Name: label, Triggered: []game.TriggeredAbility{ab}})
	me := g.Seats[1]
	return effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: label, OracleID: oracle, TypeLine: "Creature — Test",
		Power: 2, Toughness: 2, Owner: me.ID, Controller: me.ID,
	})
}

func rpaUntapped(t *testing.T, g *game.Game, id uuid.UUID) bool {
	t.Helper()
	c, ok := effectstest.BattlefieldCard(g, id)
	if !ok {
		t.Fatalf("%v is not on the battlefield", id)
	}
	return !c.Tapped
}

// A face-down Willbender (morph {1}{U}) beside Overgrown Zealot alone:
// the Zealot's two mana of one colour are the whole payment.
func TestRestrictedAutopayZealotTurnsAMorphFaceUp(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	morph := effectstest.CastWithAltCost(t, g, "Willbender", "Creature — Human Wizard", effectstest.WillbenderOracle, "morph")
	effectstest.PassPriorityAroundTable(t, g)
	zealot := effectstest.PushCatalogPermanent(g, me.ID, "Overgrown Zealot", "Creature — Elf Druid", rpaZealotOracle, false)

	if got := rpaSpecialActions(g, me.ID, morph); len(got) != 1 {
		t.Fatalf("turn-face-up moves = %d, want 1: the Zealot's mana pays the morph cost", len(got))
	}
	if err := g.PerformSpecialAction(me.ID, morph, game.SpecialActionTurnFaceUp, game.SpecialActionParams{AutoTap: true}); err != nil {
		t.Fatalf("auto-pay the morph cost: %v", err)
	}
	if effectstest.FindCardAnywhere(t, g, morph).FaceDown {
		t.Error("the Willbender is still face down")
	}
	if rpaUntapped(t, g, zealot) {
		t.Error("the Zealot is untapped: something else paid")
	}
	if me.ManaPool.Total() != 0 {
		t.Errorf("pool = %+v, want the Zealot's two mana spent", me.ManaPool)
	}
}

// The Zealot's restricted row is still not planned for a cast: with the
// Zealot alone a {1}{G} creature is not offered (its unrestricted row
// makes one mana).
func TestRestrictedAutopayZealotsFaceUpManaCastsNothing(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AdvanceToMain(t, g)
	effectstest.PushCatalogPermanent(g, me.ID, "Overgrown Zealot", "Creature — Elf Druid", rpaZealotOracle, false)
	bear := effectstest.HandCardOf(g, me, "Bear", "Creature — Bear", "{1}{G}", "")
	if err := g.CastSpell(me.ID, bear, game.CastSpellParams{AutoTap: true}); err == nil {
		t.Fatal("the Zealot's face-up mana paid for a creature spell")
	}
}

// Karfell Harbinger and one Island pay foretell's {2}.
func TestRestrictedAutopayHarbingerPaysForetell(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	harbinger := effectstest.B12Push(g, me.ID, "Karfell Harbinger", "Creature — Zombie Wizard", rpaHarbingerOracle, 1, 3)
	island := effectstest.PushCatalogPermanent(g, me.ID, "Island", "Basic Land — Island", "", false)
	effectstest.AdvanceToMain(t, g)
	card := effectstest.HandCardOf(g, me, "Saw It Coming", "Instant", "{1}{U}{U}", effectstest.SawItComingOracle)

	if got := rpaSpecialActions(g, me.ID, card); len(got) != 1 {
		t.Fatalf("foretell moves = %d, want 1: the Harbinger and the Island pay {2}", len(got))
	}
	if err := g.PerformSpecialAction(me.ID, card, game.SpecialActionForetell, game.SpecialActionParams{AutoTap: true}); err != nil {
		t.Fatalf("auto-pay foretell: %v", err)
	}
	if !g.Exile.Contains(card) {
		t.Error("the card was not foretold")
	}
	if rpaUntapped(t, g, harbinger) || rpaUntapped(t, g, island) {
		t.Error("the Harbinger and the Island should both have paid")
	}
}

// Creeping Peeper and three Islands unlock Misty Salon's {3}{U}.
func TestRestrictedAutopayPeeperPaysAnUnlock(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AdvanceToMain(t, g)
	room := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), OracleID: rpaSmokyLounge, Owner: me.ID, Controller: me.ID,
		Name: "Smoky Lounge", TypeLine: "Enchantment — Room", Layout: game.LayoutSplit, Unlocked: game.DoorLeftUnlocked,
		Faces: []game.Face{
			{Name: "Smoky Lounge", TypeLine: "Enchantment — Room", ManaCost: "{2}{R}"},
			{Name: "Misty Salon", TypeLine: "Enchantment — Room", ManaCost: "{3}{U}"},
		},
	})
	peeper := effectstest.PushCatalogPermanent(g, me.ID, "Creeping Peeper", "Creature — Eye", rpaPeeperOracle, false)
	for i := 0; i < 3; i++ {
		effectstest.PushCatalogPermanent(g, me.ID, "Island", "Basic Land — Island", "", false)
	}

	if got := rpaSpecialActions(g, me.ID, room); len(got) != 1 {
		t.Fatalf("unlock moves = %d, want 1: the Peeper and three Islands pay {3}{U}", len(got))
	}
	if err := g.PerformSpecialAction(me.ID, room, game.SpecialActionUnlock, game.SpecialActionParams{Door: game.DoorRight, AutoTap: true}); err != nil {
		t.Fatalf("auto-pay the unlock: %v", err)
	}
	if c, _ := effectstest.BattlefieldCard(g, room); !c.Unlocked.Full() {
		t.Error("Misty Salon is still locked")
	}
	if rpaUntapped(t, g, peeper) {
		t.Error("the Peeper is untapped: the Islands cannot have paid {3}{U} alone")
	}
}

// Adarkar Unicorn alone pays a cumulative upkeep {U}.
func TestRestrictedAutopayUnicornPaysCumulativeUpkeep(t *testing.T) {
	const oid = "test-rpa-upkeep"
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[1]
	wall := rpaUpkeepSpec(t, g, oid, "Test Upkeep Wall",
		effects.CumulativeUpkeep("Test Upkeep Wall — cumulative upkeep {U}", "{U}"))
	unicorn := effectstest.PushCatalogPermanent(g, me.ID, "Adarkar Unicorn", "Creature — Unicorn", rpaUnicornOracle, false)
	effectstest.AdvanceToUpkeepOf(t, g, 1)
	effectstest.PassPriorityAroundTable(t, g)
	prompt := effectstest.RemoraUpkeepPrompt(t, g, me.ID)
	if err := g.ResolvePayUnless(prompt.ID, me.ID, true); err != nil {
		t.Fatalf("pay the upkeep: %v", err)
	}
	if _, ok := effectstest.BattlefieldCard(g, wall); !ok {
		t.Fatal("the Unicorn's mana did not pay the cumulative upkeep")
	}
	if rpaUntapped(t, g, unicorn) {
		t.Error("the Unicorn is untapped")
	}
	if me.ManaPool.Total() != 0 {
		t.Errorf("pool = %+v, want the {U} row tapped, nothing floating", me.ManaPool)
	}
}
