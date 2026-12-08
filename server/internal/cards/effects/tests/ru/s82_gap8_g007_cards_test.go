package testsru

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap8_g007_cards_test.go — S82 GAP8 seam S8-02 (#6479): the cards whose
// perpetual grants are an alternative or optional cost of the card itself.

const (
	g007SoothsayerOracle = "2d9a20d6-6e41-49ed-a9ef-e0d91710d7f0"
	g007MineOracle       = "000492bf-7eaa-4939-a51c-4eef74e4c1d1"
	g007RiveteersOracle  = "6c9f860e-8647-4f19-8747-3373f995a3c2"
	g007CottontailOracle = "cc13770c-72bc-4a77-97ef-a021dbaeb9f9"
	g007SpelldrainOracle = "99f2b8e8-bbb5-48a4-a1a8-2bc001811096"
	g007VekoOracle       = "b3e1f70a-b760-4b26-8f49-5777008a8e12"
	g007FlamesOracle     = "a07b3aa8-9240-4ec6-918e-7e1ae719904c"
	g007SarkhanOracle    = "973bd9c2-c2b1-429f-b426-2d722a6a2d63"
	g007AquaticOracle    = "1d6c031e-3693-482c-b9e3-f15cbc35897b"
)

func TestG007EveryCardIsRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		g007SoothsayerOracle: "Sanguine Soothsayer", g007MineOracle: "Mine Security",
		g007RiveteersOracle: "Riveteers Provocateur", g007CottontailOracle: "Cottontail Caretaker",
		g007SpelldrainOracle: "Spelldrain Assassin", g007VekoOracle: "Veko, Death's Doorkeeper",
		g007FlamesOracle: "Flames of Moradin", g007SarkhanOracle: "Sarkhan, Wanderer to Shiv",
		g007AquaticOracle: "Aquatic Subtlety",
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok {
			t.Errorf("%s is not registered", name)
			continue
		}
		if spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: name %q, completeness %s, caveats %v", name, spec.Name, spec.Completeness, spec.Caveats)
		}
	}
}

// g007Offers are the alternative-cost keys a cast of the card from `zone`
// is offered.
func g007Offers(g *game.Game, p *game.Player, id uuid.UUID, zone game.ZoneKind) map[string]bool {
	out := map[string]bool{}
	c := f129Find(g, id)
	g.WithWriteLock(func() {
		for _, o := range g.CastOffersForLocked(p.ID, c, zone, nil) {
			if o != nil {
				out[o.Key] = true
			}
		}
	})
	return out
}

func g007InLibraryNamed(p *game.Player, name string) (uuid.UUID, int) {
	for i := len(p.Library.Cards) - 1; i >= 0; i-- {
		if p.Library.Cards[i].Name == name {
			return p.Library.Cards[i].InstanceID, len(p.Library.Cards) - 1 - i
		}
	}
	return uuid.Nil, -1
}

func g007ToHand(t *testing.T, g *game.Game, p *game.Player, id uuid.UUID) {
	t.Helper()
	if err := g.MoveCardByID(game.ZoneRef{Kind: game.ZoneLibrary, Owner: p.ID}, game.ZoneRef{Kind: game.ZoneHand, Owner: p.ID}, id); err != nil {
		t.Fatal(err)
	}
}

func TestG007SoothsayerConjuresAFreeSanguineBondThatDraws(t *testing.T) {
	g, me, opp := effectstest.EoTable(t)
	g006FillLibrary(me, 20)
	bat := effectstest.PushCatalogPermanent(g, me.ID, "Sanguine Soothsayer", "Creature — Bat Cleric", g007SoothsayerOracle, false)
	effectstest.DeclareAttack(t, g, opp.ID, bat)
	effectstest.PassPriorityAroundTable(t, g)
	bond, depth := g007InLibraryNamed(me, "Sanguine Bond")
	if bond == uuid.Nil || depth > 14 {
		t.Fatalf("Sanguine Bond at depth %d, want within the top fifteen", depth)
	}
	if g006Grants(g, bond) != 1 {
		t.Fatal("the conjured card did not gain the bundle")
	}
	g007ToHand(t, g, me, bond)
	effectstest.AdvanceToMainOf(t, g, indexOfSeat(g, me.ID))
	if !g007Offers(g, me, bond, game.ZoneHand)["perpetual-sanguine-soothsayer-free"] {
		t.Fatal("the {0} cost is not offered")
	}
	hand := me.Hand.Size()
	if err := g.CastSpell(me.ID, bond, game.CastSpellParams{AlternativeCost: "perpetual-sanguine-soothsayer-free"}); err != nil {
		t.Fatalf("cast for {0}: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Battlefield.Contains(bond) {
		t.Fatal("Sanguine Bond did not resolve")
	}
	if me.Hand.Size() != hand {
		t.Errorf("hand %d, want %d (cast one, drew one)", me.Hand.Size(), hand)
	}
}

func TestG007MineSecurityConjuresAFreeFlametongueKavu(t *testing.T) {
	g, me, _ := effectstest.EoTable(t)
	g006FillLibrary(me, 10)
	effectstest.CastAndResolveCreature(t, g, "Mine Security", "Creature — Kavu Soldier", g007MineOracle)
	effectstest.PassPriorityAroundTable(t, g)
	kavu, depth := g007InLibraryNamed(me, "Flametongue Kavu")
	if kavu == uuid.Nil || depth > 7 {
		t.Fatalf("Flametongue Kavu at depth %d, want within the top eight", depth)
	}
	g007ToHand(t, g, me, kavu)
	if !g007Offers(g, me, kavu, game.ZoneHand)["perpetual-mine-security-free"] {
		t.Fatal("the {0} cost is not offered")
	}
	if got := priceWithAlt(t, g, me, kavu, "perpetual-mine-security-free"); got != 0 {
		t.Errorf("the {0} cost has mana value %d", got)
	}
}

func priceWithAlt(t *testing.T, g *game.Game, p *game.Player, id uuid.UUID, alt string) int {
	t.Helper()
	price, err := g.PriceCast(p.ID, f129Find(g, id), game.CastSpellParams{AlternativeCost: alt})
	if err != nil {
		t.Fatalf("PriceCast: %v", err)
	}
	return price.Total.ManaValue()
}

func TestG007RiveteersGivesBlitzAtTheCardsManaCost(t *testing.T) {
	g, me, _ := effectstest.EoTable(t)
	g006FillLibrary(me, 3)
	ogre := g006Hand(me, "Ogre", "Creature — Ogre", "{2}{R}")
	effectstest.CastAndResolveCreature(t, g, "Riveteers Provocateur", "Creature — Lizard Warrior", g007RiveteersOracle)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerChooseCards(t, g, me.ID, ogre)
	effectstest.PassPriorityAroundTable(t, g)
	if !g007Offers(g, me, ogre, game.ZoneHand)[effects.GrantedAltCostBlitz] {
		t.Fatal("blitz is not offered")
	}
	effectstest.AdvanceToMainOf(t, g, indexOfSeat(g, me.ID))
	effectstest.B06AddMana(me, "R", "C", "C")
	if err := g.CastSpell(me.ID, ogre, game.CastSpellParams{AlternativeCost: effects.GrantedAltCostBlitz}); err != nil {
		t.Fatalf("cast for blitz: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !effectstest.HasKeywordOnBattlefield(t, g, ogre, "haste") {
		t.Error("the blitzed creature has no haste")
	}
	effectstest.AdvanceTo(t, g, game.StepEnd)
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(ogre) {
		t.Error("the blitzed creature was not sacrificed at the end step")
	}
}

func TestG007CottontailOffspringMakesATokenCopy(t *testing.T) {
	g, me, _ := effectstest.EoTable(t)
	knight := g006Hand(me, "Knight", "Creature — Knight", "{W}")
	g.WithWriteLock(func() {
		for i := range me.Hand.Cards {
			if me.Hand.Cards[i].InstanceID == knight {
				me.Hand.Cards[i].Colors = []string{"W"}
			}
		}
	})
	effectstest.CastAndResolveCreature(t, g, "Cottontail Caretaker", "Creature — Rabbit Citizen", g007CottontailOracle)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerChooseCards(t, g, me.ID, knight)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AdvanceToMainOf(t, g, indexOfSeat(g, me.ID))
	effectstest.B06AddMana(me, "W", "C")
	if err := g.CastSpell(me.ID, knight, game.CastSpellParams{OptionalCosts: []int{0}}); err != nil {
		t.Fatalf("cast with offspring: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if n := effectstest.CountBattlefieldNamed(g, me.ID, "Knight"); n != 2 {
		t.Errorf("%d Knights, want 2 (the card and its offspring)", n)
	}
}

func TestG007SpelldrainGivesAnInstantCasualtyThatCopiesIt(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, bolt := effectstest.SqBoltInHand(t, g)
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	effectstest.CastAndResolveCreature(t, g, "Spelldrain Assassin", "Creature — Vampire Assassin", g007SpelldrainOracle)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerChooseCards(t, g, me.ID, bolt)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AdvanceToMainOf(t, g, indexOfSeat(g, me.ID))
	bear := effectstest.PushVanillaCreature(g, me.ID, "Bear", 2, 2)
	effectstest.B06AddMana(me, "R")
	before := opp.Life
	if err := g.CastSpell(me.ID, bolt, game.CastSpellParams{
		Targets:       []game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}},
		OptionalCosts: []int{0},
		SacrificeIDs:  []uuid.UUID{bear},
	}); err != nil {
		t.Fatalf("cast with casualty: %v", err)
	}
	if g.Battlefield.Contains(bear) {
		t.Fatal("the creature was not sacrificed")
	}
	effectstest.SqResolveAll(t, g, me)
	if opp.Life != before-6 {
		t.Errorf("opponent lost %d, want 6 (the Bolt and its copy)", before-opp.Life)
	}
}

func TestG007VekoReturnsASpiritWithAHybridCost(t *testing.T) {
	g, me, _ := effectstest.EoTable(t)
	veko := effectstest.PushCatalogPermanent(g, me.ID, "Veko, Death's Doorkeeper", "Legendary Creature — Spirit Cleric", g007VekoOracle, false)
	fodder := effectstest.PushVanillaCreature(g, me.ID, "Bear", 2, 2)
	dead := game.Card{InstanceID: uuid.New(), Name: "Dead Giant", TypeLine: "Creature — Giant", ManaCost: "{5}{G}", Power: 6, Toughness: 6, Owner: me.ID, Controller: me.ID}
	me.Graveyard.PushTop(dead)
	if err := g.ActivateCatalogAbility(me.ID, veko, 0, game.ActivateAbilityParams{
		Targets:      []game.TargetRef{{Kind: game.TargetCard, ID: dead.InstanceID}},
		SacrificeIDs: []uuid.UUID{fodder},
	}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !me.Hand.Contains(dead.InstanceID) {
		t.Fatal("the card did not return")
	}
	c := f129Find(g, dead.InstanceID)
	ch := c.Effective()
	if ch.Power != 1 || ch.Toughness != 1 || !c.HasSubtype("Spirit") || c.HasSubtype("Giant") {
		t.Errorf("returned card %d/%d, Spirit %v, Giant %v; want a 1/1 Spirit only", ch.Power, ch.Toughness, c.HasSubtype("Spirit"), c.HasSubtype("Giant"))
	}
	effectstest.AdvanceToMainOf(t, g, indexOfSeat(g, me.ID))
	if got := priceWithAlt(t, g, me, dead.InstanceID, "perpetual-veko-hybrid"); got != 1 {
		t.Errorf("the {W/B} cost has mana value %d, want 1", got)
	}
}

func TestG007FlamesDuplicatesDestroyedArtifactsWithARedCost(t *testing.T) {
	g, me, opp := effectstest.EoTable(t)
	rock := effectstest.PushTestPermanent(g, opp.ID, game.Card{Name: "Rock", TypeLine: "Artifact", ManaCost: "{4}"})
	tok := effectstest.PushTestPermanent(g, opp.ID, game.Card{Name: "Clue", TypeLine: "Token Artifact — Clue"})
	effectstest.CastCatalogSpell(t, g, "Flames of Moradin", "Sorcery", g007FlamesOracle,
		[]game.TargetRef{{Kind: game.TargetCard, ID: rock}, {Kind: game.TargetCard, ID: tok}})
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(rock) || g.Battlefield.Contains(tok) {
		t.Fatal("the artifacts were not destroyed")
	}
	var dup uuid.UUID
	for _, c := range me.Hand.Cards {
		if c.Name == "Rock" {
			dup = c.InstanceID
		}
		if c.Name == "Clue" {
			t.Error("a token was duplicated")
		}
	}
	if dup == uuid.Nil {
		t.Fatal("no duplicate in hand")
	}
	effectstest.AdvanceToMainOf(t, g, indexOfSeat(g, me.ID))
	if got := priceWithAlt(t, g, me, dup, "perpetual-flames-of-moradin-red"); got != 1 {
		t.Errorf("the {R} cost has mana value %d, want 1", got)
	}
	effectstest.B06AddMana(me, "R")
	if err := g.CastSpell(me.ID, dup, game.CastSpellParams{AlternativeCost: "perpetual-flames-of-moradin-red"}); err != nil {
		t.Fatalf("cast for {R}: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Battlefield.Contains(dup) {
		t.Fatal("the duplicate did not resolve")
	}
	effectstest.AdvanceTo(t, g, game.StepEnd)
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(dup) {
		t.Error("the duplicate was not sacrificed at the end step")
	}
}

func TestG007SarkhanMakesDragonCardsCheaperAndPayableWithGeneric(t *testing.T) {
	g, me, _ := effectstest.EoTable(t)
	sark := effectstest.PushCatalogPermanent(g, me.ID, "Sarkhan, Wanderer to Shiv", "Legendary Planeswalker — Sarkhan", g007SarkhanOracle, false)
	g.WithWriteLock(func() {
		for i := range g.Battlefield.Cards {
			if g.Battlefield.Cards[i].InstanceID == sark {
				g.Battlefield.Cards[i].Counters = map[string]int{game.CounterLoyalty: 4}
			}
		}
	})
	dragon := g006Hand(me, "Hand Dragon", "Creature — Dragon", "{4}{R}{R}")
	bear := g006Hand(me, "Hand Bear", "Creature — Bear", "{4}{R}{R}")
	if err := g.ActivateCatalogAbility(me.ID, sark, 0, game.ActivateAbilityParams{}); err != nil {
		t.Fatalf("+1: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if g006Grants(g, dragon) != 1 || g006Grants(g, bear) != 0 {
		t.Fatalf("grants: dragon %d, bear %d", g006Grants(g, dragon), g006Grants(g, bear))
	}
	effectstest.AdvanceToMainOf(t, g, indexOfSeat(g, me.ID))
	if got := g005Price(t, g, me, dragon); got != 5 {
		t.Errorf("the Dragon costs %d, want 5", got)
	}
	price, err := g.PriceCast(me.ID, f129Find(g, dragon), game.CastSpellParams{AlternativeCost: "perpetual-sarkhan-wanderer-to-shiv-x"})
	if err != nil {
		t.Fatal(err)
	}
	if price.Total.ManaValue() != 5 || price.Total.String() != "{5}" {
		t.Errorf("the {X} cost is %s, want {5} (mana value 6, one less, all generic)", price.Total.String())
	}
}

func TestG007AquaticSubtletyGivesBlueCreaturesAPitchEvoke(t *testing.T) {
	g, me, _ := effectstest.EoTable(t)
	g006FillLibrary(me, 4)
	fish := g006Hand(me, "Fish", "Creature — Fish", "{4}{U}{U}")
	pitch := g006Hand(me, "Pitch", "Instant", "{U}")
	keep := g006Hand(me, "Keep", "Instant", "{U}")
	keep2 := g006Hand(me, "Keep2", "Instant", "{U}")
	g.WithWriteLock(func() {
		for i := range me.Hand.Cards {
			me.Hand.Cards[i].Colors = []string{"U"}
		}
	})
	effectstest.CastCatalogSpell(t, g, "Aquatic Subtlety", "Sorcery", g007AquaticOracle, nil)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerChooseCards(t, g, me.ID, keep)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerChooseCards(t, g, me.ID, keep2)
	effectstest.PassPriorityAroundTable(t, g)
	if me.Hand.Size() != 4 {
		t.Fatalf("hand %d, want 4", me.Hand.Size())
	}
	if g006Grants(g, fish) != 1 || g006Grants(g, pitch) != 0 {
		t.Fatalf("grants: fish %d, instant %d", g006Grants(g, fish), g006Grants(g, pitch))
	}
	effectstest.AdvanceToMainOf(t, g, indexOfSeat(g, me.ID))
	if err := g.CastSpell(me.ID, fish, game.CastSpellParams{AlternativeCost: effects.GrantedAltCostEvoke, AltCostIDs: []uuid.UUID{pitch}}); err != nil {
		t.Fatalf("evoke: %v", err)
	}
	if !g.Exile.Contains(pitch) {
		t.Error("the blue card was not exiled")
	}
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(fish) {
		t.Error("the evoked creature was not sacrificed")
	}
}
