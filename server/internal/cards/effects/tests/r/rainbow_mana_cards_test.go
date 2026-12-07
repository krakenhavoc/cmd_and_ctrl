package testsr

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// S82 gap8 g034 (seam S8-19, #6479): the rainbow mana cards.

const (
	experimentFiveOracle   = "b917712a-7a4e-444a-b156-724bdb4e4490"
	gigiWellplayedOracle   = "f572db2d-f429-4a62-b8fb-ba9ca07ffd8d"
	alienSpellslayerOracle = "ffb82497-3958-4594-a152-acf0635d31a7"
	sayerOfDontOracle      = "8580fa33-5bbc-4dff-9c54-226d547afd3f"
	stylishSpellslayerOra  = "e8d70392-c848-4867-9ee5-01e568e3fa8d"
)

func TestRainbowManaCardsAreFull(t *testing.T) {
	for oracle, name := range map[string]string{
		experimentFiveOracle: "Experiment Five", gigiWellplayedOracle: "Gigi Wellplayed",
		alienSpellslayerOracle: "The Alien Spellslayer", sayerOfDontOracle: "The Sayer of Don't",
		stylishSpellslayerOra: "The Stylish Spellslayer",
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok || spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: %+v", name, spec)
		}
	}
}

// floatKinds drops one token per rune into a seat's pool, from a source of
// the given kinds.
func floatKinds(g *game.Game, p *game.Player, spec string, kinds game.ManaSourceKinds) {
	g.WithWriteLock(func() {
		for _, r := range spec {
			p.ManaPool.AddMana(game.ManaToken{Color: string(r), Source: uuid.New(), SourceKinds: kinds})
		}
	})
}

func rainbowTable(t *testing.T) (*game.Game, *game.Player, *game.Player) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	return g, g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
}

func TestExperimentFiveNeedsRainbowMana(t *testing.T) {
	g, me, _ := rainbowTable(t)
	five := effectstest.PushCatalogPermanent(g, me.ID, "Experiment Five", "Creature — Bear Snake Mutant", experimentFiveOracle, false)
	g.WithWriteLock(func() {
		c := effectstest.FindBattlefieldCardForTest(g, five)
		c.Power, c.Toughness = 1, 1
	})
	floatKinds(g, me, "GG", game.ManaSourceLand)
	if err := g.ActivateCatalogAbility(me.ID, five, 0, game.ActivateAbilityParams{Strict: true}); err == nil {
		t.Fatal("{1}{Z} paid with two mana from single-colour sources")
	}
	floatKinds(g, me, "R", game.ManaSourceLand|game.ManaSourceRainbow)
	if err := g.ActivateCatalogAbility(me.ID, five, 0, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("activate with one rainbow mana: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	c := effectstest.LayeredCard(t, g, five)
	if c.CurrentPower() != 2 || c.CurrentToughness() != 3 {
		t.Errorf("Experiment Five is %d/%d, want 2/3", c.CurrentPower(), c.CurrentToughness())
	}
}

func TestExperimentFiveAutoTapsATreasureForZ(t *testing.T) {
	g, me, _ := rainbowTable(t)
	five := effectstest.PushCatalogPermanent(g, me.ID, "Experiment Five", "Creature — Bear Snake Mutant", experimentFiveOracle, false)
	effectstest.PushToken(g, me.ID, effects.TreasureToken())
	effectstest.B12Permanent(g, me.ID, "Forest", "Basic Land — Forest")
	if err := g.ActivateCatalogAbility(me.ID, five, 0, game.ActivateAbilityParams{Strict: true, AutoTap: true}); err != nil {
		t.Fatalf("activate with a Treasure and a Forest: %v", err)
	}
}

func TestTheSayerOfDontCountsRainbowCastsAndCounters(t *testing.T) {
	g, me, _ := rainbowTable(t)
	sayer := effectstest.PushCatalogPermanent(g, me.ID, "The Sayer of Don't", "Legendary Creature — Human Performer", sayerOfDontOracle, false)
	counters := func() int { return effectstest.FindBattlefieldCardForTest(g, sayer).Counters["don't"] }

	floatKinds(g, me, "U", game.ManaSourceLand)
	effectstest.CastFromHandForTest(t, g, me, "Plain Spell", "Sorcery", "{U}", "", game.CastSpellParams{})
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if counters() != 0 {
		t.Fatalf("a spell paid with ordinary mana gave %d don't counters", counters())
	}
	for i := 0; i < 2; i++ {
		floatKinds(g, me, "U", game.ManaSourceArtifact|game.ManaSourceRainbow)
		effectstest.CastFromHandForTest(t, g, me, "Rainbow Spell", "Sorcery", "{U}", "", game.CastSpellParams{})
		effectstest.PassPriorityAroundTable(t, g)
		effectstest.PassPriorityAroundTable(t, g)
	}
	if counters() != 2 {
		t.Fatalf("don't counters = %d, want 2", counters())
	}
	// Remove two counters: counter target spell.
	floatKinds(g, me, "U", game.ManaSourceLand)
	victim := effectstest.CastFromHandForTest(t, g, me, "Victim", "Sorcery", "{U}", "", game.CastSpellParams{})
	if err := g.ActivateCatalogAbility(me.ID, sayer, 0, game.ActivateAbilityParams{
		Strict:           true,
		Targets:          []game.TargetRef{{Kind: game.TargetCard, ID: victim}},
		CounterSourceIDs: []uuid.UUID{sayer},
		CounterCounts:    []int{2},
		CounterKinds:     []string{"don't"},
	}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if counters() != 0 {
		t.Errorf("don't counters left %d, want 0", counters())
	}
	if !me.Graveyard.Contains(victim) {
		t.Error("the spell was not countered")
	}
}

func TestTheStylishSpellslayerPumpsPerCounterKindAndColor(t *testing.T) {
	g, me, opp := rainbowTable(t)
	slayer := effectstest.PushCatalogPermanent(g, me.ID, "The Stylish Spellslayer", "Legendary Creature — Demon Assassin Performer", stylishSpellslayerOra, false)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	theirs := effectstest.B12Creature(g, opp.ID, "Theirs", "Creature — Bear", 2, 2)
	g.WithWriteLock(func() {
		c := effectstest.FindBattlefieldCardForTest(g, bear)
		c.Colors = []string{"G", "W"}
		c.Counters = map[string]int{"style": 1, "charge": 2}
	})
	g.BumpLayerVersionForTest()
	// Two kinds of counter, two colours: +4/+4 (counters themselves: the
	// charge and style counters do nothing to power).
	if c := effectstest.LayeredCard(t, g, bear).Effective(); c.Power != 6 || c.Toughness != 6 {
		t.Errorf("Bear is %d/%d, want 6/6", c.Power, c.Toughness)
	}
	if c := effectstest.LayeredCard(t, g, theirs).Effective(); c.Power != 2 {
		t.Errorf("an opponent's creature is %d/%d, want 2/2", c.Power, c.Toughness)
	}
	base := effectstest.FindBattlefieldCardForTest(g, slayer).Power
	if c := effectstest.LayeredCard(t, g, slayer).Effective(); c.Power != base {
		t.Errorf("the Spellslayer pumps itself: %d, want %d", c.Power, base)
	}
	// {1}{Z}: a style counter.
	floatKinds(g, me, "C", game.ManaSourceArtifact)
	floatKinds(g, me, "G", game.ManaSourceArtifact|game.ManaSourceRainbow)
	if err := g.ActivateCatalogAbility(me.ID, slayer, 0, game.ActivateAbilityParams{Strict: true, Targets: []game.TargetRef{{Kind: game.TargetCard, ID: theirs}}}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if n := effectstest.FindBattlefieldCardForTest(g, theirs).Counters["style"]; n != 1 {
		t.Errorf("style counters = %d, want 1", n)
	}
}

func TestTheAlienSpellslayerMakesAnAllColorsAlienThatCantBeBlocked(t *testing.T) {
	g, me, opp := rainbowTable(t)
	bear := effectstest.B12Creature(g, opp.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.EnterFromHand(t, g, me.ID, "The Alien Spellslayer", "Legendary Creature — Alien Perfomer", alienSpellslayerOracle)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.CloudDeckPickTargets(t, g, me.ID, bear)
	effectstest.PassPriorityAroundTable(t, g)
	c := effectstest.LayeredCard(t, g, bear)
	if effectstest.FindBattlefieldCardForTest(g, bear).Counters["transformation"] != 1 {
		t.Error("no transformation counter")
	}
	if !c.HasSubtype("Alien") || c.HasSubtype("Bear") {
		t.Errorf("the Bear's subtypes %v, want Alien only", c.Effective().Subtypes)
	}
	if len(c.Effective().Colors) != 5 {
		t.Errorf("colours %v, want all five", c.Effective().Colors)
	}
	// It stays an Alien next turn too.
	if got := effectstest.FindBattlefieldCardForTest(g, bear); got == nil {
		t.Fatal("the bear left")
	}
}

func TestTheAlienSpellslayerAliensCantBeBlocked(t *testing.T) {
	g, me, opp := rainbowTable(t)
	effectstest.PushCatalogPermanent(g, me.ID, "The Alien Spellslayer", "Legendary Creature — Alien Perfomer", alienSpellslayerOracle, false)
	alien := effectstest.B12Creature(g, me.ID, "Visitor", "Creature — Alien", 2, 2)
	human := effectstest.B12Creature(g, me.ID, "Local", "Creature — Human", 2, 2)
	effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
	for _, id := range []uuid.UUID{alien, human} {
		if err := g.DeclareAttacker(id, opp.ID); err != nil {
			t.Fatalf("attack: %v", err)
		}
	}
	effectstest.LockInAttacks(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.RestrictionsOf(t, g, alien)&game.CantBeBlocked == 0 {
		t.Error("the attacking Alien can be blocked")
	}
	if effectstest.RestrictionsOf(t, g, human)&game.CantBeBlocked != 0 {
		t.Error("the attacking Human can't be blocked")
	}
}

func TestGigiWellplayedMakesATreasurePerWonFlip(t *testing.T) {
	g, me, opp := rainbowTable(t)
	effectstest.PushCatalogPermanent(g, me.ID, "Gigi Wellplayed", "Legendary Creature — Human Performer", gigiWellplayedOracle, false)
	treasures := func() int {
		n := 0
		for _, c := range g.Battlefield.Cards {
			if c.Controller == me.ID && c.HasSubtype("Treasure") {
				n++
			}
		}
		return n
	}
	effectstest.EmitCoinFlip(g, me.ID, true)
	effectstest.PassPriorityAroundTable(t, g)
	if treasures() != 1 {
		t.Fatalf("treasures = %d after my won flip, want 1", treasures())
	}
	effectstest.EmitCoinFlip(g, me.ID, false)
	effectstest.PassPriorityAroundTable(t, g)
	if treasures() != 1 {
		t.Fatalf("treasures = %d after a lost flip, want 1", treasures())
	}
	// Any player's won flip.
	effectstest.EmitCoinFlip(g, opp.ID, true)
	effectstest.PassPriorityAroundTable(t, g)
	if treasures() != 2 {
		t.Fatalf("treasures = %d after an opponent's won flip, want 2", treasures())
	}
}

func TestGigiWellplayedFlipsAtTheBeginningOfCombat(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.PushCatalogPermanent(g, me.ID, "Gigi Wellplayed", "Legendary Creature — Human Performer", gigiWellplayedOracle, false)
	effectstest.AdvanceTo(t, g, game.StepBeginCombat)
	effectstest.PassPriorityAroundTable(t, g)
	call := effectstest.LatestChoiceOfKind(g, game.PendingChoiceCoinCall)
	if call == nil || call.Chooser != me.ID {
		t.Fatal("no coin call for the controller at the beginning of combat")
	}
}
