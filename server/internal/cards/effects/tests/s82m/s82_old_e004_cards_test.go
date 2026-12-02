package testss82m

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const (
	s82OldE004WindseekerCentaurOracle = "b3d40cf7-a529-4bd0-8df7-231630a49bb8"
	s82OldE004GarrukSlayerOracle      = "640c1743-3ad6-46ae-87d1-4d7fbe6a8ff4"
	s82OldE004ConsumingRageOracle     = "be836ed0-fe0e-40a0-a7f2-cad50d36cee8"
	s82OldE004SpaghettiJunctionOracle = "5219c41d-c25e-41be-ba16-9933b4bc29aa"
	s82OldE004AquariumOracle          = "dc1c7a16-be3c-43eb-afea-dbcafbbd56e1"
)

// Windseeker Centaur is a 2/2 with vigilance through the layered view.
func TestS82OldE004WindseekerCentaur(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	id := effectstest.B12Push(g, g.Seats[0].ID, "Windseeker Centaur", "Creature — Centaur", s82OldE004WindseekerCentaurOracle, 2, 2)
	if !effectstest.HasAbility(effectstest.EffectiveAbilities(t, g, id), "vigilance") {
		t.Fatalf("Windseeker Centaur has no vigilance")
	}
}

func e004Slayer(t *testing.T, loyalty int) (*game.Game, *game.Player, game.Card, func(ability int, targets ...game.TargetRef)) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	walker := effectstest.PushWalkerForTest(g, me.ID, "Garruk the Slayer", s82OldE004GarrukSlayerOracle, loyalty)
	act := func(ability int, targets ...game.TargetRef) {
		effectstest.ApaActivate(t, g, me, walker, ability, game.ActivateAbilityParams{Targets: targets})
	}
	return g, me, *effectstest.ApaLive(g, walker), act
}

// 0 puts a 2/2 green Wolf onto the battlefield.
func TestS82OldE004GarrukSlayerMakesAWolf(t *testing.T) {
	g, _, _, act := e004Slayer(t, 20)
	act(0)
	wolves := effectstest.BattlefieldIDsNamed(g, "Wolf")
	if len(wolves) != 1 {
		t.Fatalf("%d Wolves, want 1", len(wolves))
	}
	w := effectstest.ApaLive(g, wolves[0])
	if w.CurrentPower() != 2 || w.CurrentToughness() != 2 {
		t.Fatalf("Wolf is %d/%d, want 2/2", w.CurrentPower(), w.CurrentToughness())
	}
}

// +4 gives a Wolf +1/+0 and deathtouch, and refuses a non-Wolf.
func TestS82OldE004GarrukSlayerPumpsAWolf(t *testing.T) {
	g, me, walker, act := e004Slayer(t, 20)
	wolf := effectstest.ApaPush(g, me.ID, me.ID, effectstest.StCard("Wolf", "", "Creature — Wolf", 2, 2))
	bear := effectstest.ApaPush(g, me.ID, me.ID, effectstest.StCard("Bear", "", "Creature — Bear", 2, 2))
	if err := g.ActivateCatalogAbility(me.ID, walker.InstanceID, 1, game.ActivateAbilityParams{Strict: true, Targets: []game.TargetRef{{Kind: game.TargetCard, ID: bear}}}); err == nil {
		t.Fatal("+4 accepted a Bear as its target")
	}
	act(1, game.TargetRef{Kind: game.TargetCard, ID: wolf})
	w := effectstest.ApaLive(g, wolf)
	if w.CurrentPower() != 3 || w.CurrentToughness() != 2 || !game.HasKeyword(w, "deathtouch") {
		t.Fatalf("Wolf is %d/%d deathtouch=%v, want 3/2 with deathtouch", w.CurrentPower(), w.CurrentToughness(), game.HasKeyword(w, "deathtouch"))
	}
	if c := effectstest.ApaLive(g, walker.InstanceID); c.Counters[game.CounterLoyalty] != 24 {
		t.Fatalf("loyalty = %d, want 24", c.Counters[game.CounterLoyalty])
	}
}

// −10 destroys the creature and Garruk gains loyalty equal to its toughness.
func TestS82OldE004GarrukSlayerDestroysAndGainsLoyalty(t *testing.T) {
	g, me, walker, act := e004Slayer(t, 20)
	bob := g.Seats[1]
	ox := effectstest.ApaPush(g, bob.ID, bob.ID, effectstest.StCard("Ox", "", "Creature — Ox", 0, 4))
	act(2, game.TargetRef{Kind: game.TargetCard, ID: ox})
	if effects.OnBattlefield(g, ox) {
		t.Fatal("the Ox survived")
	}
	if c := effectstest.ApaLive(g, walker.InstanceID); c == nil || c.Counters[game.CounterLoyalty] != 14 {
		t.Fatalf("loyalty after −10 and +4 toughness should be 14, got %+v (seat %v)", c, me.ID)
	}
}

// −25 destroys every creature Garruk's controller doesn't control and no other.
func TestS82OldE004GarrukSlayerSweeps(t *testing.T) {
	g, me, _, act := e004Slayer(t, 25)
	bob := g.Seats[1]
	mine := effectstest.ApaPush(g, me.ID, me.ID, effectstest.StCard("Mine", "", "Creature — Bear", 2, 2))
	theirs := effectstest.ApaPush(g, bob.ID, bob.ID, effectstest.StCard("Theirs", "", "Creature — Bear", 2, 2))
	act(3)
	if effects.OnBattlefield(g, theirs) {
		t.Fatal("an opponent's creature survived the −25")
	}
	if !effects.OnBattlefield(g, mine) {
		t.Fatal("the −25 destroyed Garruk's controller's own creature")
	}
}

// Consuming Rage: an attacking Minotaur (any controller's) gets +2/+0 and is
// destroyed at end of combat; an attacking Bear is left alone.
func TestS82OldE004ConsumingRage(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	minotaur := effectstest.B12Creature(g, me.ID, "Minotaur Test", "Creature — Minotaur Warrior", 2, 3)
	bear := effectstest.B12Creature(g, me.ID, "Bear Test", "Creature — Bear", 2, 2)
	effectstest.P1g2Cast(t, g, "Consuming Rage", "Sorcery", s82OldE004ConsumingRageOracle, "", game.CastSpellParams{})
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
	effectstest.DeclareAttack(t, g, g.Seats[1].ID, minotaur, bear)
	effectstest.PassPriorityAroundTable(t, g)
	if p, _ := effectstest.EffectivePTOf(t, g, minotaur); p != 4 {
		t.Errorf("the attacking Minotaur has power %d, want 4", p)
	}
	if p, _ := effectstest.EffectivePTOf(t, g, bear); p != 2 {
		t.Errorf("the attacking Bear has power %d, want 2", p)
	}
	effectstest.AdvanceTo(t, g, game.StepEndCombat)
	effectstest.PassPriorityAroundTable(t, g)
	if effects.OnBattlefield(g, minotaur) {
		t.Error("the Minotaur survived end of combat")
	}
	if !effects.OnBattlefield(g, bear) {
		t.Error("the Bear was destroyed")
	}
}

// Spaghetti Junction's {4},{T} makes a 3/2 Vehicle with crew 1.
func TestS82OldE004SpaghettiJunctionMakesAVehicle(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	junction := effectstest.PushCatalogPermanent(g, me.ID, "Spaghetti Junction", "Land", s82OldE004SpaghettiJunctionOracle, false)
	for i := 0; i < 4; i++ {
		effectstest.B06AddMana(me, "C")
	}
	effectstest.ApaActivate(t, g, me, junction, 0, game.ActivateAbilityParams{})
	ids := effectstest.BattlefieldIDsNamed(g, "Vehicle")
	if len(ids) != 1 {
		t.Fatalf("%d Vehicle tokens, want 1", len(ids))
	}
	v := effectstest.ApaLive(g, ids[0])
	if v.Power != 3 || v.Toughness != 2 || !v.HasSubtype("Vehicle") {
		t.Fatalf("token is %d/%d %q, want a 3/2 Vehicle", v.Power, v.Toughness, v.TypeLine)
	}
}

// Each attacking Vehicle puts a traffic counter on the land; a non-Vehicle does not.
func TestS82OldE004SpaghettiJunctionCountsAttackingVehicles(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	junction := effectstest.PushCatalogPermanent(g, me.ID, "Spaghetti Junction", "Land", s82OldE004SpaghettiJunctionOracle, false)
	car := effectstest.B12Creature(g, me.ID, "Car", "Artifact Creature — Vehicle", 3, 2)
	bus := effectstest.B12Creature(g, me.ID, "Bus", "Artifact Creature — Vehicle", 4, 4)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
	effectstest.DeclareAttack(t, g, g.Seats[1].ID, car, bus, bear)
	effectstest.PassPriorityAroundTable(t, g)
	if n := effectstest.ApaLive(g, junction).Counters["traffic"]; n != 2 {
		t.Fatalf("%d traffic counters, want 2 (two Vehicles attacked)", n)
	}
}

// At eight traffic counters the land is sacrificed and Atlantakul arrives.
func TestS82OldE004SpaghettiJunctionMakesAtlantakul(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	junction := effectstest.PushCatalogPermanent(g, me.ID, "Spaghetti Junction", "Land", s82OldE004SpaghettiJunctionOracle, false)
	effectstest.AddCountersForTest(g, junction, "traffic", 7)
	g.RunStateChecksForTest()
	effectstest.PassPriorityAroundTable(t, g)
	if !effects.OnBattlefield(g, junction) {
		t.Fatal("the land was sacrificed at seven counters")
	}
	effectstest.AddCountersForTest(g, junction, "traffic", 1)
	g.RunStateChecksForTest()
	effectstest.PassPriorityAroundTable(t, g)
	if effects.OnBattlefield(g, junction) {
		t.Fatal("the land survived eight counters")
	}
	ids := effectstest.BattlefieldIDsNamed(g, "Atlantakul")
	if len(ids) != 1 {
		t.Fatalf("%d Atlantakul tokens, want 1", len(ids))
	}
	a := effectstest.ApaLive(g, ids[0])
	if a.Power != 20 || a.Toughness != 20 || !a.IsLegendary() || !game.HasKeyword(a, "annihilator 2") {
		t.Fatalf("Atlantakul is %d/%d legendary=%v annihilator=%v", a.Power, a.Toughness, a.IsLegendary(), game.HasKeyword(a, "annihilator 2"))
	}
}

func e004Aquarium(t *testing.T, types ...string) (*game.Game, *game.Player) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AdvanceToMain(t, g)
	effectstest.PushCatalogPermanent(g, me.ID, "Auspicious Aquarium", "Artifact", s82OldE004AquariumOracle, false)
	for _, ty := range types {
		effectstest.B12Creature(g, me.ID, "Test "+ty, "Creature — "+ty, 1, 1)
	}
	return g, me
}

var e004Twelve = []string{"Crab", "Fish", "Kraken", "Merfolk", "Octopus", "Otter", "Seal", "Shark", "Squid", "Turtle", "Walrus", "Whale"}

// The anthem reaches your listed creatures only.
func TestS82OldE004AquariumAnthem(t *testing.T) {
	g, me := e004Aquarium(t)
	crab := effectstest.B12Creature(g, me.ID, "Crab", "Creature — Crab", 1, 1)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	theirs := effectstest.B12Creature(g, g.Seats[1].ID, "Their Crab", "Creature — Crab", 1, 1)
	if p, tough := effectstest.EffectivePTOf(t, g, crab); p != 3 || tough != 3 {
		t.Errorf("Crab is %d/%d, want 3/3", p, tough)
	}
	if p, _ := effectstest.EffectivePTOf(t, g, bear); p != 2 {
		t.Errorf("Bear has power %d, want 2", p)
	}
	if p, _ := effectstest.EffectivePTOf(t, g, theirs); p != 1 {
		t.Errorf("an opponent's Crab has power %d, want 1", p)
	}
}

func e004UpkeepOf(t *testing.T, g *game.Game, me *game.Player) {
	t.Helper()
	effectstest.AdvanceToUpkeepOf(t, g, g.Turn.ActiveSeat)
	effectstest.PassPriorityAroundTable(t, g)
	_ = me
}

// Twelve different listed types and no Brushwagg: you win at your upkeep.
func TestS82OldE004AquariumWinsWithTwelveTypes(t *testing.T) {
	g, me := e004Aquarium(t, e004Twelve...)
	effectstest.AdvanceTo(t, g, game.StepPrecombatMain)
	e004UpkeepOf(t, g, me)
	if g.State != game.StateEnded || g.Outcome == nil || g.Outcome.Winner != me.ID {
		t.Fatalf("state %v outcome %+v, want a win for the Aquarium's controller", g.State, g.Outcome)
	}
}

// Eleven types, twelve creatures of repeated types, or a Brushwagg: no win.
func TestS82OldE004AquariumDoesNotWinShortOrWithABrushwagg(t *testing.T) {
	for name, types := range map[string][]string{
		"eleven types":   e004Twelve[:11],
		"repeated types": append(append([]string{}, e004Twelve[:11]...), "Crab", "Crab"),
		"a Brushwagg":    append(append([]string{}, e004Twelve...), "Brushwagg"),
	} {
		g, me := e004Aquarium(t, types...)
		effectstest.AdvanceTo(t, g, game.StepPrecombatMain)
		e004UpkeepOf(t, g, me)
		if g.State == game.StateEnded {
			t.Errorf("%s: the game ended", name)
		}
	}
}
