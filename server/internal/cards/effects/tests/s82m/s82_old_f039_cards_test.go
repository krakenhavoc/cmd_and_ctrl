package testss82m

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_f039_cards_test.go — gap7 batch f039 (S82, #6479), Mystery Booster 2
// playtest cards. Each test plays the real catalog entry.

func f039Full(t *testing.T, oracle, name string) {
	t.Helper()
	spec, ok := effects.Lookup(oracle)
	if !ok {
		t.Fatalf("%s is not registered", name)
	}
	if spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Errorf("%s: name %q, completeness %v, caveats %v", name, spec.Name, spec.Completeness, spec.Caveats)
	}
}

func f039Active(g *game.Game) *game.Player { return g.Seats[g.Turn.ActiveSeat] }

const (
	f039SwarmOracle    = "51d733e3-bcbd-4c67-98bc-d51ffaf45523"
	f039FriendsOracle  = "c84119d0-d5a1-4f67-ab16-31d020614c15"
	f039GorillaOracle  = "f0616b31-6f05-4056-b96c-559ca4ca085a"
	f039IzzetOracle    = "c73df59d-60e5-4541-81d9-5481cf2343bd"
	f039HorizonsOracle = "aa471b7f-7431-48ec-b6e3-36458c472e29"
	f039CharmOracle    = "8899224a-b9da-45a9-945a-a066912caa6b"
	f039InsectOracle   = "78b676ce-4d6e-41eb-acb1-f1f8e9aad85b"
)

func TestF039GolgariDeathSwarmFliesAndHasVigilance(t *testing.T) {
	f039Full(t, f039SwarmOracle, "Golgari Death Swarm")
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	id := effectstest.PushCatalogPermanent(g, f039Active(g).ID, "Golgari Death Swarm", "Creature — Bat Fungus Horror", f039SwarmOracle, false)
	for _, kw := range []string{"flying", "vigilance"} {
		if !effectstest.HasKeywordOf(g, id, kw) {
			t.Errorf("no %s", kw)
		}
	}
}

func TestF039ImaginaryFriendsMakesThreeZeroZeroSpiritsThatDie(t *testing.T) {
	f039Full(t, f039FriendsOracle, "Imaginary Friends")
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := f039Active(g)
	effectstest.CastCatalogSpell(t, g, "Imaginary Friends", "Sorcery — Arcane", f039FriendsOracle, nil)
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.S46Tokens(g, me.ID, "Spirit"); len(got) != 0 {
		t.Errorf("%d Spirits survived as 0/0s", len(got))
	}
}

func TestF039ImaginaryFriendsMakeThreeFlyingSpiritsWithAnAnthem(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := f039Active(g)
	effectstest.PushCatalogPermanent(g, me.ID, "Glorious Anthem", "Enchantment", f039AnthemOracle(t), false)
	effectstest.CastCatalogSpell(t, g, "Imaginary Friends", "Sorcery — Arcane", f039FriendsOracle, nil)
	effectstest.PassPriorityAroundTable(t, g)
	spirits := effectstest.S46Tokens(g, me.ID, "Spirit")
	if len(spirits) != 3 {
		t.Fatalf("%d Spirits, want 3", len(spirits))
	}
	for _, s := range spirits {
		if p, tough := effectstest.PtOf(t, g, s.InstanceID); p != 1 || tough != 1 {
			t.Errorf("a Spirit is %d/%d, want 1/1 (0/0 plus the anthem)", p, tough)
		}
		if !effectstest.HasKeywordOf(g, s.InstanceID, "flying") || !s.HasColor("W") {
			t.Error("a Spirit is not a white flier")
		}
	}
}

func f039AnthemOracle(t *testing.T) string {
	t.Helper()
	for _, s := range effects.All() {
		if s.Name == "Glorious Anthem" {
			return s.OracleID
		}
	}
	t.Fatal("Glorious Anthem is not in the catalog")
	return ""
}

func TestF039GorillaTacticsMakesOneGorilla(t *testing.T) {
	f039Full(t, f039GorillaOracle, "Gorilla Tactics")
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := f039Active(g)
	effectstest.CastCatalogSpell(t, g, "Gorilla Tactics", "Instant", f039GorillaOracle, nil)
	effectstest.PassPriorityAroundTable(t, g)
	gor := effectstest.S46Tokens(g, me.ID, "Gorilla")
	if len(gor) != 1 {
		t.Fatalf("%d Gorillas, want 1", len(gor))
	}
	if p, tough := effectstest.PtOf(t, g, gor[0].InstanceID); p != 2 || tough != 2 || !gor[0].HasColor("G") {
		t.Errorf("the Gorilla is %d/%d", p, tough)
	}
}

func TestF039GorillaTacticsMakesTwoWhenAnOpponentMakesYouDiscardIt(t *testing.T) {
	d := effectstest.NewDBOTable(t)
	card := d.HandCard(d.Victim, "Gorilla Tactics", "Instant", "{1}{G}", f039GorillaOracle, 0, 0)
	filler := d.Filler(d.Victim)
	d.TheyDiscard(t, card, filler)
	if got := effectstest.S46Tokens(d.G, d.Victim.ID, "Gorilla"); len(got) != 2 {
		t.Errorf("the discarding player has %d Gorillas, want 2", len(got))
	}
	if got := effectstest.S46Tokens(d.G, d.Caster.ID, "Gorilla"); len(got) != 0 {
		t.Errorf("the caster has %d Gorillas, want 0", len(got))
	}
}

func TestF039GorillaTacticsDoesNothingWhenYouDiscardItYourself(t *testing.T) {
	d := effectstest.NewDBOTable(t)
	card := d.HandCard(d.Caster, "Gorilla Tactics", "Instant", "{1}{G}", f039GorillaOracle, 0, 0)
	filler := d.Filler(d.Caster)
	d.IDiscard(t, card, filler)
	if got := effectstest.S46Tokens(d.G, d.Caster.ID, "Gorilla"); len(got) != 0 {
		t.Errorf("%d Gorillas from your own discard, want 0", len(got))
	}
}

func TestF039HowToKeepAnIzzetMageBusyReturnsToHand(t *testing.T) {
	f039Full(t, f039IzzetOracle, "How to Keep an Izzet Mage Busy")
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := f039Active(g)
	id := effectstest.CastCatalogSpell(t, g, "How to Keep an Izzet Mage Busy", "Sorcery", f039IzzetOracle, nil)
	effectstest.PassPriorityAroundTable(t, g)
	if !me.Hand.Contains(id) {
		t.Error("the spell is not back in its owner's hand")
	}
	if me.Graveyard.Contains(id) {
		t.Error("the spell went to the graveyard")
	}
}

func TestF039GeneratedHorizonsMakesAForestEachUpkeep(t *testing.T) {
	f039Full(t, f039HorizonsOracle, "Generated Horizons")
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := f039Active(g)
	seat := g.Turn.ActiveSeat
	effectstest.PushCatalogPermanent(g, me.ID, "Generated Horizons", "Enchantment", f039HorizonsOracle, false)
	effectstest.AdvanceToUpkeepOf(t, g, (seat+1)%len(g.Seats))
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.S46Tokens(g, me.ID, "Forest"); len(got) != 0 {
		t.Fatalf("%d Forests on another player's upkeep", len(got))
	}
	effectstest.AdvanceToUpkeepOf(t, g, seat)
	effectstest.PassPriorityAroundTable(t, g)
	forests := effectstest.S46Tokens(g, me.ID, "Forest")
	if len(forests) != 1 {
		t.Fatalf("%d Forest tokens on your upkeep, want 1", len(forests))
	}
	if !forests[0].IsLand() || !forests[0].HasSubtype("Forest") {
		t.Errorf("the token is %q, want a Forest land", forests[0].TypeLine)
	}
	effectstest.TapForMana(t, g, me.ID, forests[0].InstanceID)
	if pool := effectstest.SortedPool(me); len(pool) != 1 || pool[0] != "G" {
		t.Errorf("pool %v after tapping the Forest, want [G]", pool)
	}
}

func f039CastCharm(t *testing.T, g *game.Game, mode int, targets []game.TargetRef) error {
	t.Helper()
	me := f039Active(g)
	id := effectstest.HandCardOf(g, me, "Growth Charm", "Instant", "", f039CharmOracle)
	return g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true, Modes: []int{mode}, Targets: targets})
}

func TestF039GrowthCharmRampantGrowthModeFetchesATappedBasic(t *testing.T) {
	f039Full(t, f039CharmOracle, "Growth Charm")
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := f039Active(g)
	effectstest.PushLibraryCardForTest(me, game.Card{Name: "Forest", TypeLine: "Basic Land — Forest", Owner: me.ID, Controller: me.ID})
	lands := effectstest.BattlefieldCountNamed(g, me.ID, "Forest")
	if err := f039CastCharm(t, g, 0, nil); err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerSearchNamed(t, g, me.ID, "Forest")
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.BattlefieldCountNamed(g, me.ID, "Forest"); got != lands+1 {
		t.Fatalf("%d Forests, want %d", got, lands+1)
	}
}

func TestF039GrowthCharmGiantGrowthModePumpsACreature(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := f039Active(g)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	if err := f039CastCharm(t, g, 1, []game.TargetRef{{Kind: game.TargetCard, ID: bear, Mode: 0}}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if p, tough := effectstest.PtOf(t, g, bear); p != 5 || tough != 5 {
		t.Errorf("the Bear is %d/%d, want 5/5", p, tough)
	}
}

func TestF039GrowthCharmRegrowthModeReturnsACardFromYourGraveyard(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := f039Active(g), g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	mine := effectstest.PushGraveyardCardWithTypeLineID(me, "Old Friend", "Sorcery")
	theirs := effectstest.PushGraveyardCardWithTypeLineID(opp, "Not Mine", "Sorcery")
	if err := f039CastCharm(t, g, 2, []game.TargetRef{{Kind: game.TargetCard, ID: theirs, Mode: 0}}); err == nil {
		t.Fatal("Regrowth mode targeted a card in an opponent's graveyard")
	}
	if err := f039CastCharm(t, g, 2, []game.TargetRef{{Kind: game.TargetCard, ID: mine, Mode: 0}}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !me.Hand.Contains(mine) {
		t.Error("the card is not back in hand")
	}
}

func TestF039InnocuousInsectDrawsWhenYouCastItEvenWithBuyback(t *testing.T) {
	f039Full(t, f039InsectOracle, "Innocuous Insect")
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := f039Active(g)
	for i := 0; i < 3; i++ {
		effectstest.PushLibraryCardForTest(me, game.Card{Name: "Filler", TypeLine: "Sorcery", Owner: me.ID, Controller: me.ID})
	}
	// Buyback paid: {1}{U}{U} plus {1}{U}.
	effectstest.FloatForTest(g, me, "CCUUU")
	id := effectstest.HandCardOf(g, me, "Innocuous Insect", "Creature — Eldrazi Insect", "{1}{U}{U}", f039InsectOracle)
	hand := me.Hand.Size()
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true, OptionalCosts: []int{0}}); err != nil {
		t.Fatalf("cast with buyback: %v", err)
	}
	// "When you cast this spell, draw a card" resolves above the spell.
	effectstest.PassPriorityAroundTable(t, g)
	if got := me.Hand.Size(); got != hand {
		// The Insect left the hand (-1), the cast trigger drew (+1).
		t.Errorf("hand %d -> %d after the cast trigger resolved, want unchanged", hand, got)
	}
	effectstest.PassPriorityAroundTable(t, g)
	// Buyback puts a spell into its owner's hand instead of the graveyard
	// (CR 702.27a); a creature spell resolves onto the battlefield, so there is
	// nothing for it to replace.
	if !effects.OnBattlefield(g, id) {
		t.Error("the Insect did not resolve onto the battlefield")
	}
}

func TestF039InnocuousInsectResolvesAsAFlashingFlier(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := f039Active(g)
	effectstest.FloatForTest(g, me, "CUU")
	id := effectstest.HandCardOf(g, me, "Innocuous Insect", "Creature — Eldrazi Insect", "{1}{U}{U}", f039InsectOracle)
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if !effects.OnBattlefield(g, id) {
		t.Fatal("the Insect did not resolve onto the battlefield")
	}
	for _, kw := range []string{"flash", "flying"} {
		if !effectstest.HasKeywordOf(g, id, kw) {
			t.Errorf("no %s", kw)
		}
	}
}
