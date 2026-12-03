package testsru

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap7_f205_f206_test.go — GAP7 batches f205 and f206 (#6479) on seam
// S7-17, a random card from the C2 catalog. Each test plays the real catalog
// entry through the real cast and trigger paths, with a small catalog pool
// installed as the server installs the real one.

const (
	f205Salvaged   = "7beb4697-23a0-4197-9f65-8b085e68251d"
	f205Geist      = "c8fac933-b378-47e0-8f99-8b09b55b6403"
	f205BetterOff  = "5e2c6c36-4bff-4479-b322-f13434b81ea3"
	f205Chronicler = "c30c5fa9-6d90-4a51-aef3-003c357401ac"
	f205Beetle     = "62b5090e-7899-492a-af63-5a5bd1e3068c"
	f205Fragment   = "b48f0a55-1110-49c9-bac2-678ca5ef61fb"
	f206Anina      = "522453f5-15d0-43b3-9247-c846aee0eaa6"
	f206Expansive  = "48aca702-b74d-45a6-b92d-2f0f5cf9fa6f"
	f206Variable   = "aa0ddcaa-3cf3-4c9f-bba9-20ad69caccda"
	f205ThinkTwice = "fa85c5a2-8e83-4624-a35a-a0bbf17ecbb4"
)

func TestF205F206CardsAreRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		f205Salvaged: "Salvaged Imitations", f205Geist: "Geist of Regret", f205BetterOff: "Better Offer",
		f205Chronicler: "Chronicler of Worship", f205Beetle: "Foundry Beetle", f205Fragment: "Fragment Reality",
		f206Anina: "Anina, Natural Parallelist", f206Expansive: "Expansive Reapplication", f206Variable: "Variable Solutions",
	} {
		effectstest.StdRegisteredFull(t, oracle, name)
	}
}

// --- the pool -------------------------------------------------------------

type f205Pool struct{ cards []game.Card }

func (p f205Pool) CatalogCardFacts() []game.CatalogCardFacts {
	out := make([]game.CatalogCardFacts, 0, len(p.cards))
	for _, c := range p.cards {
		out = append(out, game.FactsOfCatalogCard(c))
	}
	return out
}

func (p f205Pool) CatalogCardTemplate(oracleID string) (game.Card, bool) {
	for _, c := range p.cards {
		if c.OracleID == oracleID {
			return c, true
		}
	}
	return game.Card{}, false
}

func f205PoolCard(name, typeLine, cost string) game.Card {
	return game.Card{Name: name, TypeLine: typeLine, ManaCost: cost, OracleID: "pool-" + name, Power: 2, Toughness: 2}
}

// f205WithPool installs the pool: one creature and one artifact at each mana
// value 1–4.
func f205WithPool(t *testing.T) {
	t.Helper()
	prev := game.CatalogCardPool
	game.CatalogCardPool = f205Pool{cards: []game.Card{
		f205PoolCard("Creature One", "Creature — Test", "{G}"),
		f205PoolCard("Creature Two", "Creature — Test", "{1}{G}"),
		f205PoolCard("Creature Three", "Creature — Test", "{2}{G}"),
		f205PoolCard("Creature Four", "Creature — Test", "{3}{G}"),
		f205PoolCard("Artifact One", "Artifact", "{1}"),
		f205PoolCard("Artifact Two", "Artifact", "{2}"),
		f205PoolCard("Artifact Three", "Artifact", "{3}"),
		f205PoolCard("Artifact Four", "Artifact", "{4}"),
	}}
	t.Cleanup(func() { game.CatalogCardPool = prev })
}

// f205ConjuredOnBattlefield lists the names of the conjured permanents p
// controls.
func f205ConjuredOnBattlefield(g *game.Game, p uuid.UUID) map[string]bool {
	out := map[string]bool{}
	for _, c := range g.Battlefield.Cards {
		if c.Conjured && c.Controller == p {
			out[c.Name] = true
		}
	}
	return out
}

func f205Cast(t *testing.T, g *game.Game, p *game.Player, name, typeLine, cost, oracle string, params game.CastSpellParams) uuid.UUID {
	t.Helper()
	return effectstest.CastFromHandForTest(t, g, p, name, typeLine, cost, oracle, params)
}

// --- Salvaged Imitations ----------------------------------------------------

func TestF205SalvagedImitationsConjuresAnArtifactForEachManaValueUpToX(t *testing.T) {
	f205WithPool(t)
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	effectstest.ApaMana(me, "R", "G", "C", "C", "C")
	f205Cast(t, g, me, "Salvaged Imitations", "Sorcery", "{X}{R}{G}", f205Salvaged, game.CastSpellParams{XValue: 3, Strict: true})
	effectstest.PassPriorityAroundTable(t, g)
	got := f205ConjuredOnBattlefield(g, me.ID)
	want := map[string]bool{"Artifact One": true, "Artifact Two": true, "Artifact Three": true}
	if len(got) != len(want) {
		t.Fatalf("conjured %v, want %v", got, want)
	}
	for n := range want {
		if !got[n] {
			t.Errorf("conjured %v, missing %s", got, n)
		}
	}
}

func TestF205SalvagedImitationsRefusesXOfZero(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	effectstest.ApaMana(me, "R", "G")
	if _, err := effectstest.CastFromHandErr(g, me, "Salvaged Imitations", "Sorcery", "{X}{R}{G}", f205Salvaged, game.CastSpellParams{XValue: 0, Strict: true}); err == nil {
		t.Fatal("X of 0 was accepted")
	}
}

// With no pool installed nothing is conjured and the spell still resolves.
func TestF205SalvagedImitationsWithNoPoolConjuresNothing(t *testing.T) {
	prev := game.CatalogCardPool
	game.CatalogCardPool = nil
	t.Cleanup(func() { game.CatalogCardPool = prev })
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	effectstest.ApaMana(me, "R", "G", "C")
	f205Cast(t, g, me, "Salvaged Imitations", "Sorcery", "{X}{R}{G}", f205Salvaged, game.CastSpellParams{XValue: 1, Strict: true})
	effectstest.PassPriorityAroundTable(t, g)
	if got := f205ConjuredOnBattlefield(g, me.ID); len(got) != 0 {
		t.Fatalf("conjured %v with no pool", got)
	}
}

// --- Expansive Reapplication -----------------------------------------------

func TestF206ExpansiveReapplicationCountersAndConjuresACreatureOfManaValueX(t *testing.T) {
	f205WithPool(t)
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	effectstest.ApaMana(me, "C", "C")
	spell := f205Cast(t, g, me, "Test Bears", "Creature — Bear", "{1}{G}", "", game.CastSpellParams{HoldPriority: true})
	effectstest.ApaMana(me, "G", "U", "C", "C")
	f205Cast(t, g, me, "Expansive Reapplication", "Instant", "{X}{G}{U}", f206Expansive, game.CastSpellParams{
		XValue: 2, Strict: true, Targets: []game.TargetRef{{Kind: game.TargetCard, ID: spell}},
	})
	effectstest.PassPriorityAroundTable(t, g)
	if g.Stack.Contains(spell) || g.Battlefield.Contains(spell) || !me.Graveyard.Contains(spell) {
		t.Fatal("the target spell was not countered into its owner's graveyard")
	}
	if got := f205ConjuredOnBattlefield(g, me.ID); len(got) != 1 || !got["Creature Two"] {
		t.Fatalf("conjured %v, want only the mana value 2 creature", got)
	}
}

// --- Anina, Natural Parallelist ----------------------------------------------

func TestF206AninaConjuresACreatureWithTheCastSpellsX(t *testing.T) {
	f205WithPool(t)
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	effectstest.ApaPush(g, me.ID, me.ID, game.Card{Name: "Anina, Natural Parallelist", OracleID: f206Anina, TypeLine: "Legendary Creature — Human Wizard", Power: 1, Toughness: 3})
	effectstest.ApaMana(me, "R", "C", "C", "C")
	f205Cast(t, g, me, "Test Blaze", "Sorcery", "{X}{R}", "", game.CastSpellParams{XValue: 3, Strict: true})
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if got := f205ConjuredOnBattlefield(g, me.ID); len(got) != 1 || !got["Creature Three"] {
		t.Fatalf("conjured %v, want the mana value 3 creature", got)
	}
	// A spell without {X} in its mana cost triggers nothing.
	effectstest.ApaMana(me, "R", "C")
	f205Cast(t, g, me, "Test Shock", "Sorcery", "{1}{R}", "", game.CastSpellParams{Strict: true})
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if got := f205ConjuredOnBattlefield(g, me.ID); len(got) != 1 {
		t.Fatalf("conjured %v after a spell without {X}", got)
	}
}

// --- Variable Solutions --------------------------------------------------------

func f206VariableGame(t *testing.T) (*game.Game, *game.Player, *game.Player, uuid.UUID, uuid.UUID) {
	t.Helper()
	f205WithPool(t)
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	ids := effectstest.GsSetLibrary(me,
		game.Card{Name: "Wastes Nonbasic", TypeLine: "Land"},
		game.Card{Name: "Forest", TypeLine: "Basic Land — Forest"},
		game.Card{Name: "Opt", TypeLine: "Instant", ManaCost: "{U}"},
	)
	relic := effectstest.ApaPush(g, opp.ID, opp.ID, game.Card{Name: "Test Relic", TypeLine: "Artifact"})
	return g, me, opp, ids[1], relic
}

func TestF206VariableSolutionsXOneSeeksABasicLandTapped(t *testing.T) {
	g, me, _, forest, relic := f206VariableGame(t)
	effectstest.ApaMana(me, "G", "C")
	f205Cast(t, g, me, "Variable Solutions", "Sorcery", "{X}{G}", f206Variable, game.CastSpellParams{XValue: 1, Strict: true})
	effectstest.PassPriorityAroundTable(t, g)
	land := effectstest.FindBattlefieldCardForTest(g, forest)
	if land == nil || !land.Tapped || land.Controller != me.ID {
		t.Fatalf("the basic land is %+v, want it on my battlefield tapped", land)
	}
	if !g.Battlefield.Contains(relic) || len(f205ConjuredOnBattlefield(g, me.ID)) != 0 {
		t.Fatal("X of 1 did more than the seek")
	}
}

func TestF206VariableSolutionsXTwoMakesEachOpponentSacrificeAnArtifact(t *testing.T) {
	g, me, _, forest, relic := f206VariableGame(t)
	effectstest.ApaMana(me, "G", "C", "C")
	f205Cast(t, g, me, "Variable Solutions", "Sorcery", "{X}{G}", f206Variable, game.CastSpellParams{XValue: 2, Strict: true})
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(relic) {
		t.Fatal("the opponent's only artifact was not sacrificed")
	}
	if g.Battlefield.Contains(forest) || len(f205ConjuredOnBattlefield(g, me.ID)) != 0 {
		t.Fatal("X of 2 did more than the edict")
	}
}

func TestF206VariableSolutionsXThreeConjuresAManaValueThreeCreature(t *testing.T) {
	g, me, _, forest, relic := f206VariableGame(t)
	effectstest.ApaMana(me, "G", "C", "C", "C")
	f205Cast(t, g, me, "Variable Solutions", "Sorcery", "{X}{G}", f206Variable, game.CastSpellParams{XValue: 3, Strict: true})
	effectstest.PassPriorityAroundTable(t, g)
	if got := f205ConjuredOnBattlefield(g, me.ID); len(got) != 1 || !got["Creature Three"] {
		t.Fatalf("conjured %v, want the mana value 3 creature", got)
	}
	if g.Battlefield.Contains(forest) || !g.Battlefield.Contains(relic) {
		t.Fatal("X of 3 did more than the conjure")
	}
}

func TestF206VariableSolutionsXFourDoesEverythingWithManaValueX(t *testing.T) {
	g, me, _, forest, relic := f206VariableGame(t)
	life := me.Life
	effectstest.ApaMana(me, "G", "C", "C", "C", "C")
	f205Cast(t, g, me, "Variable Solutions", "Sorcery", "{X}{G}", f206Variable, game.CastSpellParams{XValue: 4, Strict: true})
	effectstest.PassPriorityAroundTable(t, g)
	if me.Life != life+2 {
		t.Errorf("life %d, want %d", me.Life, life+2)
	}
	if land := effectstest.FindBattlefieldCardForTest(g, forest); land == nil || !land.Tapped {
		t.Error("the basic land was not sought onto the battlefield tapped")
	}
	if g.Battlefield.Contains(relic) {
		t.Error("the opponent kept their artifact")
	}
	if got := f205ConjuredOnBattlefield(g, me.ID); len(got) != 1 || !got["Creature Four"] {
		t.Errorf("conjured %v, want the mana value 4 creature", got)
	}
}

// --- Fragment Reality ------------------------------------------------------------

func TestF205FragmentRealityExilesAndItsControllerPutsALesserCreatureTapped(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	ids := effectstest.GsSetLibrary(opp,
		game.Card{Name: "Big", TypeLine: "Creature — Test", ManaCost: "{3}{G}"},
		game.Card{Name: "Equal", TypeLine: "Creature — Test", ManaCost: "{2}{G}"},
		game.Card{Name: "Small", TypeLine: "Creature — Test", ManaCost: "{1}{G}"},
		game.Card{Name: "Land", TypeLine: "Land"},
	)
	victim := effectstest.ApaPush(g, opp.ID, opp.ID, game.Card{Name: "Victim", TypeLine: "Creature — Test", ManaCost: "{2}{G}", Power: 3, Toughness: 3})
	effectstest.ApaMana(me, "W")
	f205Cast(t, g, me, "Fragment Reality", "Instant", "{W}", f205Fragment, game.CastSpellParams{Strict: true, Targets: effectstest.CardTarget(victim)})
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Exile.Contains(victim) {
		t.Fatal("the target was not exiled")
	}
	small := effectstest.FindBattlefieldCardForTest(g, ids[2])
	if small == nil || !small.Tapped || small.Controller != opp.ID {
		t.Fatalf("the lesser creature is %+v, want it tapped under its owner's control", small)
	}
	if g.Battlefield.Contains(ids[0]) || g.Battlefield.Contains(ids[1]) {
		t.Error("a creature whose mana value is not lesser entered")
	}
}

func TestF205FragmentRealityRefusesYourOwnPermanentAndATokenOne(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	mine := effectstest.ApaPush(g, me.ID, me.ID, game.Card{Name: "Mine", TypeLine: "Creature — Test", ManaCost: "{2}", Power: 2, Toughness: 2})
	token := effectstest.ApaPush(g, opp.ID, opp.ID, game.Card{Name: "Token", TypeLine: "Token Creature — Test", Power: 1, Toughness: 1, TokenKey: "test"})
	for _, target := range []uuid.UUID{mine, token} {
		effectstest.ApaMana(me, "W")
		if _, err := effectstest.CastFromHandErr(g, me, "Fragment Reality", "Instant", "{W}", f205Fragment, game.CastSpellParams{Strict: true, Targets: effectstest.CardTarget(target)}); err == nil {
			t.Errorf("Fragment Reality accepted %s as its target", target)
		}
	}
}

// --- Better Offer ------------------------------------------------------------------

func TestF205BetterOfferStealsALibraryCreaturePerpetuallyXByXWithWard(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	ids := effectstest.GsSetLibrary(opp,
		game.Card{Name: "Too Big", TypeLine: "Creature — Test", ManaCost: "{3}{G}", Power: 5, Toughness: 5},
		game.Card{Name: "Fits", TypeLine: "Creature — Test", ManaCost: "{1}{G}", Power: 1, Toughness: 1},
		game.Card{Name: "Spell", TypeLine: "Sorcery", ManaCost: "{1}"},
	)
	effectstest.ApaMana(me, "U", "C", "C")
	f205Cast(t, g, me, "Better Offer", "Sorcery", "{X}{U}", f205BetterOff, game.CastSpellParams{XValue: 2, Strict: true, Targets: []game.TargetRef{effectstest.PlayerTarget(opp.ID)}})
	effectstest.PassPriorityAroundTable(t, g)
	got := effectstest.ApaLive(g, ids[1])
	if got == nil || got.Controller != me.ID || got.Owner != opp.ID {
		t.Fatalf("the creature is %+v, want it on the battlefield under my control, owned by the opponent", got)
	}
	if got.CurrentPower() != 2 || got.CurrentToughness() != 2 {
		t.Errorf("P/T %d/%d, want the perpetual base 2/2", got.CurrentPower(), got.CurrentToughness())
	}
	if len(got.Perpetual) != 3 {
		t.Errorf("perpetual record %+v, want base power, base toughness and the ward grant", got.Perpetual)
	}
	if g.Battlefield.Contains(ids[0]) {
		t.Error("a creature with mana value above X entered")
	}
}

// --- Chronicler of Worship --------------------------------------------------------------

func TestF205ChroniclerOfWorshipTakesAShrineFromTheTopSevenAtACheaperCost(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	cards := []game.Card{{Name: "Honden", TypeLine: "Legendary Enchantment — Shrine", ManaCost: "{4}{G}"}}
	for range 6 {
		cards = append(cards, game.Card{Name: "Filler", TypeLine: "Sorcery", ManaCost: "{1}"})
	}
	cards = append(cards, game.Card{Name: "Deep Shrine", TypeLine: "Legendary Enchantment — Shrine", ManaCost: "{4}{W}"})
	ids := effectstest.GsSetLibrary(me, cards...)
	effectstest.EnterFromHand(t, g, me.ID, "Chronicler of Worship", "Creature — Human Monk", f205Chronicler)
	effectstest.PassPriorityAroundTable(t, g)
	if !me.Hand.Contains(ids[0]) {
		t.Fatal("the Shrine among the top seven was not put into the hand")
	}
	if me.Hand.Contains(ids[7]) {
		t.Fatal("a Shrine below the top seven was taken")
	}
	var shrine game.Card
	for _, c := range me.Hand.Cards {
		if c.InstanceID == ids[0] {
			shrine = c
		}
	}
	if len(shrine.Perpetual) != 1 || shrine.Perpetual[0].Mod.Kind != game.ModPerpetualCostLess || shrine.Perpetual[0].Mod.Amount != 1 {
		t.Errorf("the Shrine's perpetual record is %+v, want costs {1} less", shrine.Perpetual)
	}
}

// --- Geist of Regret ------------------------------------------------------------------------

func TestF205GeistOfRegretMillsARandomInstantThenSorcery(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	ids := effectstest.GsSetLibrary(me,
		game.Card{Name: "Land", TypeLine: "Land"},
		game.Card{Name: "Opt", TypeLine: "Instant", ManaCost: "{U}"},
		game.Card{Name: "Preordain", TypeLine: "Sorcery", ManaCost: "{U}"},
		game.Card{Name: "Bear", TypeLine: "Creature — Bear", ManaCost: "{1}{G}"},
	)
	effectstest.EnterFromHand(t, g, me.ID, "Geist of Regret", "Creature — Spirit", f205Geist)
	effectstest.PassPriorityAroundTable(t, g)
	if !me.Graveyard.Contains(ids[1]) || !me.Graveyard.Contains(ids[2]) {
		t.Fatal("the instant and the sorcery were not put into the graveyard")
	}
	if me.Graveyard.Contains(ids[0]) || me.Graveyard.Contains(ids[3]) {
		t.Fatal("a card that is neither an instant nor a sorcery was milled")
	}
}

func TestF205GeistOfRegretCopiesASpellCastFromYourGraveyardOnly(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	effectstest.ApaPush(g, me.ID, me.ID, game.Card{Name: "Geist of Regret", OracleID: f205Geist, TypeLine: "Creature — Spirit", Power: 5, Toughness: 5})
	id := effectstest.SeedGraveyardCard(t, g, "Think Twice", "Instant", f205ThinkTwice)
	hand := len(me.Hand.Cards)
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{FromZone: "graveyard", AlternativeCost: "flashback"}); err != nil {
		t.Fatalf("flashback cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if got := len(me.Hand.Cards) - hand; got != 2 {
		t.Fatalf("drew %d cards, want 2 (the spell and its copy)", got)
	}
	// From the hand: no copy.
	hand = len(me.Hand.Cards)
	f205Cast(t, g, me, "Think Twice", "Instant", "{1}{U}", f205ThinkTwice, game.CastSpellParams{})
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if got := len(me.Hand.Cards) - hand; got != 1 {
		t.Fatalf("drew %d cards from a spell cast from the hand, want 1", got)
	}
}

// --- Foundry Beetle --------------------------------------------------------------------------

func TestF205FoundryBeetleMakesARandomArtifactInHandCheaperAtUpkeep(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.ApaPush(g, me.ID, me.ID, game.Card{Name: "Foundry Beetle", OracleID: f205Beetle, TypeLine: "Artifact Creature — Equipment Insect", Power: 2, Toughness: 2})
	art := uuid.New()
	sorc := uuid.New()
	g.WithWriteLock(func() {
		me.Hand.PushTop(game.Card{InstanceID: art, Name: "Hand Relic", TypeLine: "Artifact", ManaCost: "{3}", Owner: me.ID, Controller: me.ID})
		me.Hand.PushTop(game.Card{InstanceID: sorc, Name: "Hand Sorcery", TypeLine: "Sorcery", ManaCost: "{3}", Owner: me.ID, Controller: me.ID})
	})
	// To my next upkeep.
	left := false
	for i := 0; i < 400 && !(left && g.Turn.Step == game.StepUpkeep && g.Seats[g.Turn.ActiveSeat].ID == me.ID); i++ {
		if _, err := g.AdvanceStep(); err != nil {
			t.Fatalf("AdvanceStep: %v", err)
		}
		if g.Seats[g.Turn.ActiveSeat].ID != me.ID {
			left = true
		}
	}
	effectstest.PassPriorityAroundTable(t, g)
	for _, c := range me.Hand.Cards {
		switch c.InstanceID {
		case art:
			if len(c.Perpetual) != 1 || c.Perpetual[0].Mod.Kind != game.ModPerpetualCostLess {
				t.Errorf("the artifact card's perpetual record is %+v, want costs {1} less", c.Perpetual)
			}
		case sorc:
			if len(c.Perpetual) != 0 {
				t.Errorf("the sorcery gained %+v", c.Perpetual)
			}
		}
	}
}
