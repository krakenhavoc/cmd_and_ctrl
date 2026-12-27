package testsso

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// source_left_power_test.go — an ability whose source left the battlefield
// while it waited. "Its power" is the power the source last had there, not the
// one printed on the card, nor that of a new object the card has become
// (CR 608.2h, 113.7a, 400.7).

func sourceLeftGrow(t *testing.T, g *game.Game, id uuid.UUID, kind string, n int) {
	t.Helper()
	if err := g.AddCounterForEffect(id, kind, n); err != nil {
		t.Fatalf("AddCounterForEffect: %v", err)
	}
}

func sourceLeftVincent(t *testing.T, printed int, counter string, n int) (other *game.Player, lost func() int) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	other = g.Seats[2]
	vincent := effectstest.B12Push(g, me.ID, "Vincent, Vengeful Atoner", "Legendary Creature — Assassin", effectstest.B40VincentOracle, printed, printed)
	sourceLeftGrow(t, g, vincent, counter, n)
	life := other.Life
	effectstest.AttackWith(t, g, opp.ID, vincent)
	effectstest.AnswerAnyTriggerOrderPrompt(t, g, me.ID)
	if g.Stack.Size() == 0 && len(g.StackMeta) == 0 {
		t.Fatal("setup: no trigger is waiting")
	}
	effectstest.B27Kill(g, vincent)
	effectstest.PassPriorityAroundTable(t, g)
	return other, func() int { return life - other.Life }
}

func TestVincentDeadBeforeChaosResolvesUsesHisLastPower(t *testing.T) {
	if _, lost := sourceLeftVincent(t, 4, game.CounterPlusOne, 4); lost() != 8 {
		t.Errorf("the other opponent lost %d, want 8: Vincent's power was 8 when he died", lost())
	}
	if _, lost := sourceLeftVincent(t, 7, game.CounterMinusOne, 1); lost() != 0 {
		t.Errorf("the other opponent lost %d, want 0: Vincent's power was 6 when he died", lost())
	}
}

func TestUnhingedBeastHuntHostDeadComparesItsLastSize(t *testing.T) {
	s := effectstest.NewStkScene(t, "Unhinged Beast Hunt", "tap each creature")
	host, _ := effectstest.BattlefieldCard(s.G, s.Host)
	p, tough := host.CurrentPower(), host.CurrentToughness()
	sourceLeftGrow(t, s.G, s.Host, game.CounterPlusOne, 3)
	last := effectstest.P2Push(s.G, s.Opp.ID, "Last", "Creature — Bear", "", p+3, 20)
	printed := effectstest.P2Push(s.G, s.Opp.ID, "Printed", "Creature — Bear", "", p, tough)
	effectstest.DeclareAttack(t, s.G, s.Opp.ID, s.Host)
	effectstest.B27Kill(s.G, s.Host)
	effectstest.PassPriorityAroundTable(t, s.G)
	if !effectstest.B16Tapped(t, s.G, last) {
		t.Error("a creature with the attacker's last power was not tapped")
	}
	if effectstest.B16Tapped(t, s.G, printed) {
		t.Error("a creature with only the attacker's printed size was tapped")
	}
}

func TestHardyOutlanderCommanderDeadPumpsByItsLastPower(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.B21Push(g, me.ID, "Hardy Outlander", "Legendary Enchantment — Background", "d0a33e9b-dc1e-4643-b179-851f3c71a99d", 0, 0)
	commander := effectstest.B21Commander(g, me.ID, "My Commander", "Legendary Creature — Human", 3, 3)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	sourceLeftGrow(t, g, commander, game.CounterPlusOne, 2)
	effectstest.DeclareAttack(t, g, opp.ID, commander)
	effectstest.HobAnswerTargets(t, g, me.ID, commander, bear)
	effectstest.B27Kill(g, commander)
	effectstest.PassPriorityAroundTable(t, g)
	if p, tough := effectstest.EffectivePTOf(t, g, bear); p != 7 || tough != 7 {
		t.Errorf("the Bear is %d/%d, want 7/7: the commander's power was 5 when it died", p, tough)
	}
}

func TestIndoraptorDeadDealsItsLastPower(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	id := effectstest.B12Push(g, me.ID, "Indoraptor, the Perfect Hybrid", "Legendary Creature — Dinosaur Mutant", "0dd4bc7b-2ddf-4ca4-912c-59685c41c3b5", 3, 1)
	sourceLeftGrow(t, g, id, game.CounterPlusOne, 3)
	src := effectstest.B12Creature(g, me.ID, "Pinger", "Creature — Bear", 1, 1)
	for _, p := range g.Seats {
		if p.ID != me.ID {
			effectstest.B12Creature(g, p.ID, "Bear", "Creature — Bear", 2, 2) // so the player is asked
		}
	}
	before, asked := 0, false
	for _, p := range g.Seats {
		before += p.Life
	}
	g.WithWriteLock(func() { _ = g.DealDamageToCreatureForEffect(src, id, 1) })
	effectstest.AdvanceToMain(t, g)
	effectstest.B27Kill(g, id)
	effectstest.PassPriorityAroundTable(t, g)
	for _, p := range g.Seats {
		if ch := effectstest.LatestOptionPickFor(g, p.ID); ch != nil {
			for i, o := range ch.PickOptions {
				if o.Label == effects.GapB82IndoraptorTakeLabel {
					if err := g.ResolveOptionPick(ch.ID, p.ID, i); err != nil {
						t.Fatal(err)
					}
					asked = true
				}
			}
		}
	}
	if !asked {
		t.Fatal("setup: no opponent was asked")
	}
	effectstest.PassPriorityAroundTable(t, g)
	after := 0
	for _, p := range g.Seats {
		after += p.Life
	}
	if before-after != 6 {
		t.Errorf("the chosen opponent lost %d, want 6: Indoraptor's power was 6 when it died", before-after)
	}
}

func TestCloudDeadMakesTreasuresByHisLastPower(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	cloud := effectstest.B12Push(g, me.ID, "Cloud, Ex-SOLDIER", "Legendary Creature — Human Soldier Mercenary", "653f0452-5802-4639-86c2-1500c3964fcb", 4, 4)
	sourceLeftGrow(t, g, cloud, game.CounterPlusOne, 3)
	effectstest.DeclareAttack(t, g, opp.ID, cloud)
	effectstest.B27Kill(g, cloud)
	effectstest.PassPriorityAroundTable(t, g)
	n := 0
	for _, c := range g.Battlefield.Cards {
		if c.Name == "Treasure" && c.Controller == me.ID {
			n++
		}
	}
	if n != 2 {
		t.Errorf("%d Treasures, want 2: Cloud's power was 7 when he died", n)
	}
}

func TestMaelstromMuseDeadReducesByItsLastPower(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	muse := effectstest.B12Push(g, me.ID, "Maelstrom Muse", "Creature — Djinn Bard", "30b03dda-409f-4615-b392-477d66eb49f4", 2, 4)
	statics := len(me.Statics)
	effectstest.DeclareAttack(t, g, opp.ID, muse)
	effectstest.B27Kill(g, muse)
	effectstest.PassPriorityAroundTable(t, g)
	if len(me.Statics) != statics+1 {
		t.Error("no cost reduction was promised: the Muse's power was 2 when it died")
	}
}

func TestJorKadeenDeadDrawsByHisLastPower(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.SeedLibrary(me, "A", "B")
	jor := effectstest.B12Push(g, me.ID, "Jor Kadeen, First Goldwarden", "Legendary Creature — Human Rebel", "967897db-a34b-493c-bd48-04e2650902d2", 2, 2)
	sourceLeftGrow(t, g, jor, game.CounterPlusOne, 2)
	effectstest.DeclareAttack(t, g, opp.ID, jor)
	hand := me.Hand.Size()
	effectstest.B27Kill(g, jor)
	effectstest.PassPriorityAroundTable(t, g)
	if me.Hand.Size() != hand+1 {
		t.Errorf("drew %d, want 1: Jor Kadeen's power was 4 when he died", me.Hand.Size()-hand)
	}
}

func TestHalanaBackAsANewObjectUsesHerLastPower(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	halana := effectstest.B12Push(g, me.ID, "Halana, Covering Fire", "Legendary Creature — Human Archer", "efd394cc-d6bd-42f1-90db-56edd3a4c838", 1, 2)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	sourceLeftGrow(t, g, halana, game.CounterPlusOne, 3)
	effectstest.AdvanceTo(t, g, game.StepBeginCombat)
	effectstest.HobAnswerTargets(t, g, me.ID, bear)
	sourceLeftDieAndReturn(t, g, halana)
	effectstest.PassPriorityAroundTable(t, g)
	if n := effectstest.CounterOn(g, bear, game.CounterPlusOne); n != 4 {
		t.Errorf("%d counters, want 4: Halana's power was 4 when she died", n)
	}
}

func TestAuriokBladewardenBackAsANewObjectUsesItsLastPower(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	warden := effectstest.PushCatalogPermanent(g, me.ID, "Auriok Bladewarden", "Creature — Human Soldier", "2884e332-707c-4a97-adc1-e1317a513ff4", false)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	sourceLeftGrow(t, g, warden, game.CounterPlusOne, 3)
	c, _ := effectstest.BattlefieldCard(g, warden)
	power := c.CurrentPower()
	effectstest.AdvanceToMain(t, g)
	if err := g.ActivateCatalogAbility(me.ID, warden, 0, game.ActivateAbilityParams{Targets: effectstest.CardRefs(bear)}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	sourceLeftDieAndReturn(t, g, warden)
	effectstest.PassPriorityAroundTable(t, g)
	if p, _ := effectstest.EffectivePTOf(t, g, bear); p != 2+power {
		t.Errorf("the Bear has %d power, want %d: the Bladewarden's power was %d when it died", p, 2+power, power)
	}
}

// sourceLeftDieAndReturn kills a permanent and puts the same card back, with
// the same instance ID, as a new object.
func sourceLeftDieAndReturn(t *testing.T, g *game.Game, id uuid.UUID) {
	t.Helper()
	c, ok := effectstest.BattlefieldCard(g, id)
	if !ok {
		t.Fatal("setup: the source is not on the battlefield")
	}
	owner := g.PlayerByIDForEffect(c.Owner)
	effectstest.B27Kill(g, id)
	if !owner.Graveyard.Contains(id) {
		t.Fatal("setup: the source did not die")
	}
	g.WithWriteLock(func() {
		if _, err := game.MoveCard(owner.Graveyard, g.Battlefield, id); err != nil {
			t.Fatalf("return: %v", err)
		}
		g.BumpLayerVersionForTest()
		g.RecomputeLayersIfStaleLocked()
	})
	if back, _ := effectstest.BattlefieldCard(g, id); back.ObjectEpoch == c.ObjectEpoch {
		t.Fatal("setup: the returned card should be a new object")
	}
}
