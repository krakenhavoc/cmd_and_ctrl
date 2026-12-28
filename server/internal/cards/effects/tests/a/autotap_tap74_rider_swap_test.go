package testsa

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// autotap_tap74_rider_swap_test.go — tap74. Forger's Foundry's {U}
// carries a spend rider that fires only for an instant or sorcery with
// mana value 3 or less, so for any other spell the planner holds it back
// behind ordinary sources (RiderRank +1, #3853). The held-cards swap
// (#6995) refused every plan that spent more riders than the first, so a
// creature's {U} came from Training Center or Temple of Epiphany, and the
// {R} a held {3}{R}{R} needed went with it, while the Foundry's {U} sat
// untapped. A swap that leaves more held cards payable may now give up a
// rider, as #6954 lets the climb do: the board from the Quick Draw precon
// (probe trial 504), #8730.

const (
	trainingCenterOracle   = "e3570ac7-c593-40e3-bbd6-ec3da6d8158d"
	templeOfEpiphanyOracle = "79f94050-d850-41ca-b1db-5ae0cf743f0a"
	forgersFoundryOracle   = "118da256-d1ea-44e8-9026-317e49694d29"
	dunesOfTheDeadOracle   = "c761f71c-785c-4533-a2b7-2da3667688b8"
	thoughtVesselOracle    = "9965d9c5-2ebf-4a6c-930e-55c5890979be"
	solRingTap74Oracle     = "6ad8011d-3471-4369-9d68-b264cc027487"
)

type tap74Source struct{ name, typeLine, oracle string }

var (
	tap74TrainingCenter = tap74Source{"Training Center", "Land", trainingCenterOracle}
	tap74Temple         = tap74Source{"Temple of Epiphany", "Land", templeOfEpiphanyOracle}
	tap74Foundry        = tap74Source{"Forger's Foundry", "Artifact", forgersFoundryOracle}
	tap74Dunes          = tap74Source{"Dunes of the Dead", "Land — Desert", dunesOfTheDeadOracle}
	tap74Mountain       = tap74Source{"Mountain", "Basic Land — Mountain", ""}
	tap74SolRing        = tap74Source{"Sol Ring", "Artifact", solRingTap74Oracle}
	tap74Vessel         = tap74Source{"Thought Vessel", "Artifact", thoughtVesselOracle}
)

func tap74Board(t *testing.T, sources ...tap74Source) (*game.Game, *game.Player, map[string]uuid.UUID) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	g.WithWriteLock(func() { me.Hand.Cards = nil })
	ids := map[string]uuid.UUID{}
	for _, s := range sources {
		ids[s.name] = effectstest.PushCatalogPermanent(g, me.ID, s.name, s.typeLine, s.oracle, false)
	}
	return g, me, ids
}

func tap74Tapped(g *game.Game, id uuid.UUID) bool {
	c := effectstest.FindBattlefieldCardByID(g, id)
	return c != nil && c.Tapped
}

// The Quick Draw board: Stella Lee's {1}{U}{R} with Mass Mutiny's
// {3}{R}{R} held. Training Center and Temple of Epiphany are the only
// {R} besides the Mountain, so the {U} is the Foundry's.
func TestAutoTapGivesUpAHeldBackRiderForAHeldCard(t *testing.T) {
	g, me, ids := tap74Board(t, tap74TrainingCenter, tap74Temple, tap74Foundry, tap74Dunes, tap74Mountain, tap74SolRing, tap74Vessel)
	stella := effectstest.HandCardOf(g, me, "Stella Lee, Wild Card", "Legendary Creature — Human Rogue", "{1}{U}{R}", "")
	mutiny := effectstest.HandCardOf(g, me, "Mass Mutiny", "Sorcery", "{3}{R}{R}", "")
	if err := g.CastSpell(me.ID, stella, game.CastSpellParams{Strict: true, AutoTap: true}); err != nil {
		t.Fatalf("Stella Lee: %v", err)
	}
	if !tap74Tapped(g, ids["Forger's Foundry"]) {
		t.Error("Forger's Foundry stayed untapped: its {U} pays the creature, and Training Center and Temple of Epiphany keep their {R}")
	}
	if tap74Tapped(g, ids["Training Center"]) && tap74Tapped(g, ids["Temple of Epiphany"]) {
		t.Error("both Training Center and Temple of Epiphany were tapped: Mass Mutiny's {R}{R} is stranded")
	}
	effectstest.ResolveTopOfStack(t, g)
	if !tap74Offered(g, me, mutiny) {
		t.Fatal("Mass Mutiny is not offered after Stella Lee resolves")
	}
	if err := g.CastSpell(me.ID, mutiny, game.CastSpellParams{Strict: true, AutoTap: true}); err != nil {
		t.Fatalf("Mass Mutiny: %v", err)
	}
}

// A smaller board: {1}{U} beside Training Center, the Foundry, a Mountain
// and Dunes of the Dead, with {R}{R} held.
func TestAutoTapSpendsForgersFoundryWhenItsRiderOnlyStrandsAHeldCard(t *testing.T) {
	g, me, ids := tap74Board(t, tap74TrainingCenter, tap74Foundry, tap74Mountain, tap74Dunes)
	bear := effectstest.HandCardOf(g, me, "Test Bear", "Creature — Bear", "{1}{U}", "")
	held := effectstest.HandCardOf(g, me, "Test Fireball", "Sorcery", "{R}{R}", "")
	if err := g.CastSpell(me.ID, bear, game.CastSpellParams{Strict: true, AutoTap: true}); err != nil {
		t.Fatalf("bear: %v", err)
	}
	if tap74Tapped(g, ids["Training Center"]) || !tap74Tapped(g, ids["Forger's Foundry"]) {
		t.Errorf("Training Center tapped %v, Foundry tapped %v: want the Foundry's {U} and Training Center kept for {R}{R}",
			tap74Tapped(g, ids["Training Center"]), tap74Tapped(g, ids["Forger's Foundry"]))
	}
	effectstest.ResolveTopOfStack(t, g)
	if !tap74Offered(g, me, held) {
		t.Error("the held {R}{R} is not offered")
	}
}

// Guard (#6954's last clause): with nothing held at stake the Foundry is
// still held back for its rider, and the land pays.
func TestAutoTapStillHoldsForgersFoundryBackWithNothingAtStake(t *testing.T) {
	g, me, ids := tap74Board(t, tap74TrainingCenter, tap74Foundry, tap74Mountain, tap74Dunes)
	bear := effectstest.HandCardOf(g, me, "Test Bear", "Creature — Bear", "{1}{U}", "")
	effectstest.HandCardOf(g, me, "Test Shock", "Instant", "{R}", "")
	if err := g.CastSpell(me.ID, bear, game.CastSpellParams{Strict: true, AutoTap: true}); err != nil {
		t.Fatalf("bear: %v", err)
	}
	if tap74Tapped(g, ids["Forger's Foundry"]) {
		t.Error("Forger's Foundry was tapped for a creature while a held {R} is payable either way: it stays back for its rider")
	}
}

// tap74Offered is whether the move list offers a cast of `card`.
func tap74Offered(g *game.Game, me *game.Player, card uuid.UUID) bool {
	for _, m := range legal.EnumerateFor(g, me.ID) {
		if m.Type == "cast_spell" && m.Source == card {
			return true
		}
	}
	return false
}
