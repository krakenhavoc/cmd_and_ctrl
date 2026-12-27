package testsa

import (
	"encoding/json"
	"errors"
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

const alexiosOracleID = "81c6c4f0-81ad-463c-a42b-60a73e6d70f3"

// alexiosIn seats Alexios for p, past summoning sickness.
func alexiosIn(g *game.Game, p *game.Player) uuid.UUID {
	id := effectstest.PushCatalogPermanent(g, p.ID, "Alexios, Deimos of Kosmos", "Legendary Creature — Human Berserker", alexiosOracleID, false)
	g.WithWriteLock(func() { g.RecomputeLayersIfStaleLocked() })
	return id
}

// offeredSacrifices lists every permanent the enumerator names in a
// sacrifice payment for `source`'s abilities.
func offeredSacrifices(t *testing.T, g *game.Game, seat, source uuid.UUID) map[uuid.UUID]bool {
	t.Helper()
	out := map[uuid.UUID]bool{}
	for _, m := range legal.EnumerateFor(g, seat) {
		if m.Type != "activate_ability" || m.Source != source {
			continue
		}
		var p struct {
			SacrificeIDs []string `json:"sacrifice_ids"`
		}
		if err := json.Unmarshal(m.Params, &p); err != nil {
			t.Fatalf("move params: %v", err)
		}
		for _, s := range p.SacrificeIDs {
			if id, err := uuid.Parse(s); err == nil {
				out[id] = true
			}
		}
	}
	return out
}

// "Can't be sacrificed" (#3275) as a cost: Goblin Bombardment can't eat
// Alexios. The engine refuses the payment, and the enumerator offers the
// other creature only.
func TestAlexiosCantPayASacrificeCost(t *testing.T) {
	g, me, opp := effectstest.FlipMain(t)
	alexios := alexiosIn(g, me)
	bear := effectstest.PushVanillaCreature(g, me.ID, "Bear", 2, 2)
	bombardment := effectstest.PushCatalogPermanent(g, me.ID, "Goblin Bombardment", "Enchantment", effectstest.GoblinBombardmentOracle, false)

	offered := offeredSacrifices(t, g, me.ID, bombardment)
	if offered[alexios] || !offered[bear] {
		t.Fatalf("enumerator offers %v, want the bear and not Alexios", offered)
	}

	err := g.ActivateCatalogAbility(me.ID, bombardment, 0, game.ActivateAbilityParams{
		SacrificeIDs: []uuid.UUID{alexios},
		Targets:      []game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}},
	})
	if !errors.Is(err, game.ErrCantBeSacrificed) {
		t.Fatalf("Bombardment paid with Alexios: %v, want ErrCantBeSacrificed", err)
	}
	if effectstest.FindBattlefieldCardForTest(g, alexios) == nil {
		t.Fatal("the refused payment sacrificed Alexios")
	}
}

// As an effect: an edict passes over Alexios, so a player whose only
// creature he is sacrifices nothing, and another player still sacrifices.
func TestAlexiosIsNotAnEdictChoice(t *testing.T) {
	g, me, opp := effectstest.FlipMain(t)
	alexios := alexiosIn(g, me)
	bear := effectstest.PushVanillaCreature(g, opp.ID, "Bear", 2, 2)
	g.WithWriteLock(func() {
		if cands := g.EffectSacrificeCandidatesForEffect(me.ID, nil); slices.Contains(cands, alexios) {
			t.Errorf("edict candidates %v include Alexios", cands)
		}
		g.EachPlayerSacrificesForEffect(uuid.Nil, uuid.Nil, nil, "sacrifice a permanent")
	})
	effectstest.TfSettle(t, g)
	if effectstest.FindBattlefieldCardForTest(g, alexios) == nil {
		t.Error("the edict took Alexios")
	}
	if effectstest.FindBattlefieldCardForTest(g, bear) != nil {
		t.Error("the opponent's lone bear survived the edict")
	}
}

// "At the beginning of each player's upkeep, that player gains control
// of Alexios, untaps it, and puts a +1/+1 counter on it. It gains haste
// until end of turn."
func TestAlexiosGoesToEachUpkeepsPlayer(t *testing.T) {
	g, me, opp := effectstest.FlipMain(t)
	alexios := alexiosIn(g, me)
	g.WithWriteLock(func() {
		for i := range g.Battlefield.Cards {
			if g.Battlefield.Cards[i].InstanceID == alexios {
				g.Battlefield.Cards[i].Tapped = true
			}
		}
	})
	next := (g.Turn.ActiveSeat + 1) % len(g.Seats)
	effectstest.AdvanceToUpkeepOfSeat(t, g, next)
	effectstest.TfSettle(t, g)

	c := effectstest.FlipState(t, g, alexios)
	if c.Controller != opp.ID {
		t.Fatalf("controller = %v, want the upkeep's player %v", c.Controller, opp.ID)
	}
	if c.Tapped {
		t.Error("Alexios should be untapped")
	}
	if c.Counters[game.CounterPlusOne] != 1 {
		t.Errorf("+1/+1 counters = %d, want 1", c.Counters[game.CounterPlusOne])
	}
	if !game.HasKeyword(&c, "haste") || !game.HasKeyword(&c, "trample") {
		t.Errorf("keywords = %v, want haste and trample", c.Keywords)
	}
	var cant bool
	g.WithWriteLock(func() { cant = g.CantBeSacrificedForEffect(alexios) })
	if !cant {
		t.Error("Alexios can be sacrificed under his new controller")
	}
}

// The player whose upkeep it is leaves with the trigger on the stack: Alexios
// doesn't change to their control (CR 800.4b), and nobody is left to untap it
// or put the counter on it.
func TestAlexiosStaysWhenTheUpkeepPlayerLeaves(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceTo(t, g, game.StepPostcombatMain)
	alexios := alexiosIn(g, me)
	effectstest.AdvanceToUpkeepOfSeat(t, g, 1)
	if len(g.StackMeta) != 1 {
		t.Fatalf("%d items on the stack in the opponent's upkeep, want Alexios's trigger", len(g.StackMeta))
	}
	if err := g.Concede(opp.ID); err != nil {
		t.Fatal(err)
	}
	// The table is already in the next player's upkeep, whose own trigger is
	// on top. Resolve that one, then the departed player's.
	third := g.Seats[2]
	effectstest.PassPriorityAroundTable(t, g)
	c := effectstest.FindBattlefieldCardForTest(g, alexios)
	if c == nil {
		t.Fatal("Alexios left the battlefield with a player who never had it")
	}
	if c.Controller != third.ID {
		t.Errorf("controller %v, want the player whose upkeep it is now", c.Controller)
	}
	if n := c.Counters[game.CounterPlusOne]; n != 1 {
		t.Errorf("%d +1/+1 counters, want 1: the departed player puts none", n)
	}
}
