package testss82m

import (
	"strconv"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_d001_test.go — S82 gap batch d001 (Torment, #5612): each card played
// through the engine.

const (
	oldD001Laquatus  = "2df8f253-1d3c-4b1f-8549-93fb90623474"
	oldD001Scavenger = "8d4d70c4-0490-4239-ac8f-dd1d1a008f08"
	oldD001Trooper   = "258073aa-6500-46a2-a5e5-22378b14260b"
	oldD001Balthor   = "23669721-fe9e-49d7-9504-ae6164de723a"
	oldD001Slasher   = "1098ff82-8cad-4283-8493-5492f12ea200"
	oldD001Surgeon   = "5528d0f1-4774-419f-ba1e-b2abdbce8735"
	oldD001Torturer  = "fbd295ee-545a-4eab-b000-c0b228dd412d"
	oldD001Veteran   = "bd4c9726-c7bb-4da4-99e5-e98d174d6a52"
	oldD001Aristo    = "7a0514d0-db8f-402d-abf1-cddda87405cf"
	oldD001Snitch    = "15093579-8258-41d2-9738-aaa7e3824c40"
)

func TestOldD001EveryCardIsRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		oldD001Laquatus: "Ambassador Laquatus", oldD001Scavenger: "Anurid Scavenger", oldD001Trooper: "Aven Trooper",
		oldD001Balthor: "Balthor the Stout", oldD001Slasher: "Boneshard Slasher", oldD001Surgeon: "Cabal Surgeon",
		oldD001Torturer: "Cabal Torturer", oldD001Veteran: "Centaur Veteran", oldD001Aristo: "Cephalid Aristocrat",
		oldD001Snitch: "Cephalid Snitch",
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok || spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: registered=%v name=%q completeness=%s caveats=%v", name, ok, spec.Name, spec.Completeness, spec.Caveats)
		}
	}
}

// oldD001Fill puts n cards in p's graveyard and nudges the layers, as the
// engine does when a card dies.
func oldD001Fill(g *game.Game, p *game.Player, n int) {
	effectstest.BlbMPFillGraveyard(g, p, n)
}

func oldD001Ready(g *game.Game, id uuid.UUID) { effectstest.UntapForTest(g, id) }

func oldD001Activate(t *testing.T, g *game.Game, src uuid.UUID, row int, mana string, p game.ActivateAbilityParams) error {
	t.Helper()
	me := g.Seats[0]
	if mana != "" {
		effectstest.FloatMana(t, g, me, oldD001Mana(mana))
	}
	p.Strict = true
	return g.ActivateCatalogAbility(me.ID, src, row, p)
}

// oldD001Mana spells generic mana as colourless, which the pool can hold.
func oldD001Mana(cost string) string {
	out := ""
	for _, tok := range strings.SplitAfter(cost, "}") {
		if n, err := strconv.Atoi(strings.Trim(tok, "{}")); err == nil {
			tok = strings.Repeat("{C}", n)
		}
		out += tok
	}
	return out
}

func oldD001Target(id uuid.UUID) []game.TargetRef {
	return []game.TargetRef{{Kind: game.TargetCard, ID: id}}
}

func TestOldD001AmbassadorLaquatusMillsThreeForThreeMana(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[0], g.Seats[1]
	amb := effectstest.B12Push(g, me.ID, "Ambassador Laquatus", "Legendary Creature — Merfolk Wizard", oldD001Laquatus, 1, 3)
	lib := opp.Library.Size()
	if err := oldD001Activate(t, g, amb, 0, "{3}", game.ActivateAbilityParams{Targets: []game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}}}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if got := lib - opp.Library.Size(); got != 3 {
		t.Errorf("milled %d, want 3", got)
	}
	if opp.Graveyard.Size() != 3 {
		t.Errorf("graveyard %d, want 3", opp.Graveyard.Size())
	}
	// Not an {T} ability: it can be activated again at once.
	if err := oldD001Activate(t, g, amb, 0, "{3}", game.ActivateAbilityParams{Targets: []game.TargetRef{{Kind: game.TargetPlayer, ID: me.ID}}}); err != nil {
		t.Errorf("second activation: %v", err)
	}
	if err := oldD001Activate(t, g, amb, 0, "{2}", game.ActivateAbilityParams{Targets: []game.TargetRef{{Kind: game.TargetPlayer, ID: me.ID}}}); err == nil {
		t.Error("activated for {2}")
	}
}

func TestOldD001AnuridScavengerIsTaxedInCardsFromItsOwnGraveyard(t *testing.T) {
	t.Run("pays with a card from its graveyard to the bottom of the library", func(t *testing.T) {
		g := effectstest.NewCatalogGame(t)
		me, opp := g.Seats[0], g.Seats[1]
		a := effectstest.B12Push(g, me.ID, "Anurid Scavenger", "Creature — Frog Beast", oldD001Scavenger, 3, 3)
		if !effectstest.HasEffectiveKeyword(t, g, a, game.ProtectionFromColor("B")) {
			t.Error("no protection from black")
		}
		fuel := effectstest.PushGraveyardCardTyped(me, "Fuel", "Sorcery")
		theirs := effectstest.PushGraveyardCardTyped(opp, "Theirs", "Sorcery")
		effectstest.WalkToUpkeepOfSeat0(t, g)
		effectstest.PassPriorityAroundTable(t, g)
		prompt := effectstest.UpkeepPromptFor(t, g, me.ID)
		if err := g.ResolvePayUnlessWithCards(prompt.ID, me.ID, true, []uuid.UUID{theirs}); err == nil {
			t.Fatal("paid with a card from an opponent's graveyard")
		}
		if err := g.ResolvePayUnlessWithCards(prompt.ID, me.ID, true, []uuid.UUID{fuel}); err != nil {
			t.Fatalf("pay: %v", err)
		}
		if !g.Battlefield.Contains(a) {
			t.Error("the Scavenger was sacrificed after paying")
		}
		if me.Library.Size() == 0 || me.Library.Cards[0].InstanceID != fuel {
			t.Error("the card is not on the bottom of the library")
		}
		if opp.Graveyard.Size() != 1 {
			t.Error("the opponent's graveyard was touched")
		}
	})
	t.Run("declined", func(t *testing.T) {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[0]
		a := effectstest.B12Push(g, me.ID, "Anurid Scavenger", "Creature — Frog Beast", oldD001Scavenger, 3, 3)
		effectstest.PushGraveyardCardTyped(me, "Fuel", "Sorcery")
		effectstest.WalkToUpkeepOfSeat0(t, g)
		effectstest.PassPriorityAroundTable(t, g)
		effectstest.AnswerPayUnless(t, g, me.ID, false)
		if g.Battlefield.Contains(a) {
			t.Error("the Scavenger stayed")
		}
	})
	t.Run("an empty graveyard (an opponent's card is no use) sacrifices it", func(t *testing.T) {
		g := effectstest.NewCatalogGame(t)
		me, opp := g.Seats[0], g.Seats[1]
		a := effectstest.B12Push(g, me.ID, "Anurid Scavenger", "Creature — Frog Beast", oldD001Scavenger, 3, 3)
		effectstest.PushGraveyardCardTyped(opp, "Theirs", "Sorcery")
		effectstest.WalkToUpkeepOfSeat0(t, g)
		effectstest.PassPriorityAroundTable(t, g)
		if c := effectstest.UpkeepPromptFor(t, g, me.ID); c != nil {
			_ = g.ResolvePayUnless(c.ID, me.ID, false)
		}
		effectstest.PassPriorityAroundTable(t, g)
		if g.Battlefield.Contains(a) {
			t.Error("the Scavenger paid with nothing")
		}
	})
}

func TestOldD001AvenTrooperDiscardsForPlusOneTwo(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[0]
	av := effectstest.B12Push(g, me.ID, "Aven Trooper", "Creature — Bird Soldier", oldD001Trooper, 1, 1)
	effectstest.AssertKeywords(t, g, av, "flying")
	card := effectstest.HandSpell(me, "Spare", "Sorcery", "")
	if err := oldD001Activate(t, g, av, 0, "", game.ActivateAbilityParams{DiscardIDs: []uuid.UUID{card}}); err == nil {
		t.Fatal("activated without paying the mana")
	}
	if err := oldD001Activate(t, g, av, 0, "{2}{W}", game.ActivateAbilityParams{}); err == nil {
		t.Fatal("activated without a card to discard")
	}
	if err := oldD001Activate(t, g, av, 0, "", game.ActivateAbilityParams{DiscardIDs: []uuid.UUID{card}}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if p, tough := effectstest.PtOf(t, g, av); p != 2 || tough != 3 {
		t.Errorf("Trooper is %d/%d, want 2/3", p, tough)
	}
}

func TestOldD001BalthorPumpsOtherBarbariansAndTargetsAnotherBarbarian(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[0], g.Seats[1]
	b := effectstest.B12Push(g, me.ID, "Balthor the Stout", "Legendary Creature — Dwarf Barbarian", oldD001Balthor, 2, 2)
	mine := effectstest.B12Creature(g, me.ID, "Barb", "Creature — Human Barbarian", 2, 2)
	theirs := effectstest.B12Creature(g, opp.ID, "Barb", "Creature — Human Barbarian", 2, 2)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	for id, want := range map[uuid.UUID]int{b: 2, mine: 3, theirs: 3, bear: 2} {
		if p, tough := effectstest.PtOf(t, g, id); p != want || tough != want {
			t.Errorf("%s is %d/%d, want %d/%d", id, p, tough, want, want)
		}
	}
	if err := oldD001Activate(t, g, b, 0, "{R}", game.ActivateAbilityParams{Targets: oldD001Target(b)}); err == nil {
		t.Error("targeted Balthor himself")
	}
	if err := oldD001Activate(t, g, b, 0, "{R}", game.ActivateAbilityParams{Targets: oldD001Target(bear)}); err == nil {
		t.Error("targeted a non-Barbarian")
	}
	if err := oldD001Activate(t, g, b, 0, "", game.ActivateAbilityParams{Targets: oldD001Target(theirs)}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if p, tough := effectstest.PtOf(t, g, theirs); p != 4 || tough != 3 {
		t.Errorf("pumped Barbarian is %d/%d, want 4/3", p, tough)
	}
}

func TestOldD001BoneshardSlasherGrowsAtThresholdAndThenDiesWhenTargeted(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[0], g.Seats[1]
	s := effectstest.B12Push(g, me.ID, "Boneshard Slasher", "Creature — Horror", oldD001Slasher, 1, 1)
	effectstest.AssertKeywords(t, g, s, "flying")
	tort := effectstest.B12Push(g, opp.ID, "Cephalid Snitch", "Creature — Octopus Wizard", oldD001Snitch, 1, 1)
	oldD001Fill(g, me, 6)
	if p, tough := effectstest.PtOf(t, g, s); p != 1 || tough != 1 {
		t.Fatalf("six cards: %d/%d", p, tough)
	}
	// Below threshold, being targeted costs nothing.
	g.WithWriteLock(func() { g.Turn.ActiveSeat = 1 })
	if err := g.ActivateCatalogAbility(opp.ID, tort, 0, game.ActivateAbilityParams{Strict: true, Targets: oldD001Target(s)}); err != nil {
		t.Fatalf("target below threshold: %v", err)
	}
	g.WithWriteLock(func() { g.Turn.ActiveSeat = 0 })
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Battlefield.Contains(s) {
		t.Fatal("sacrificed below threshold")
	}
	oldD001Fill(g, me, 1)
	if p, tough := effectstest.PtOf(t, g, s); p != 3 || tough != 3 {
		t.Fatalf("seven cards: %d/%d, want 3/3", p, tough)
	}
	tort = effectstest.B12Push(g, opp.ID, "Cephalid Snitch", "Creature — Octopus Wizard", oldD001Snitch, 1, 1)
	g.WithWriteLock(func() { g.Turn.ActiveSeat = 1 })
	if err := g.ActivateCatalogAbility(opp.ID, tort, 0, game.ActivateAbilityParams{Strict: true, Targets: oldD001Target(s)}); err != nil {
		t.Fatalf("target at threshold: %v", err)
	}
	g.WithWriteLock(func() { g.Turn.ActiveSeat = 0 })
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(s) {
		t.Error("the Slasher survived being targeted at threshold")
	}
}

func TestOldD001CabalSurgeonExilesTwoToReturnACreatureCard(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[0]
	s := effectstest.B12Push(g, me.ID, "Cabal Surgeon", "Creature — Human Minion", oldD001Surgeon, 2, 1)
	x := effectstest.PushGraveyardCardTyped(me, "Spent", "Sorcery")
	y := effectstest.PushGraveyardCardTyped(me, "Spent", "Sorcery")
	body := effectstest.PushGraveyardCardTyped(me, "Dead Bear", "Creature — Bear")
	if err := oldD001Activate(t, g, s, 0, "{2}{B}{B}", game.ActivateAbilityParams{ExileIDs: []uuid.UUID{x}, Targets: oldD001Target(body)}); err == nil {
		t.Fatal("one card paid for two")
	}
	oldD001Ready(g, s)
	if err := oldD001Activate(t, g, s, 0, "{2}{B}{B}", game.ActivateAbilityParams{ExileIDs: []uuid.UUID{x, y}, Targets: oldD001Target(x)}); err == nil {
		t.Fatal("targeted a noncreature card")
	}
	oldD001Ready(g, s)
	if err := oldD001Activate(t, g, s, 0, "{2}{B}{B}", game.ActivateAbilityParams{ExileIDs: []uuid.UUID{x, y}, Targets: oldD001Target(body)}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	for _, id := range []uuid.UUID{x, y} {
		if !effectstest.InExile(g, id) {
			t.Errorf("%s not exiled", id)
		}
	}
	if z := g.FindCardZoneForEffect(body); z == nil || z.Kind != game.ZoneHand {
		t.Errorf("the creature card is in %v, want hand", z)
	}
}

func TestOldD001CabalTorturerShrinksAndHasAThresholdSecondAbility(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[0], g.Seats[1]
	tort := effectstest.B12Push(g, me.ID, "Cabal Torturer", "Creature — Human Minion", oldD001Torturer, 1, 1)
	ogre := effectstest.B12Creature(g, opp.ID, "Ogre", "Creature — Ogre", 4, 4)
	if err := oldD001Activate(t, g, tort, 0, "{B}", game.ActivateAbilityParams{Targets: oldD001Target(ogre)}); err != nil {
		t.Fatalf("first ability: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if p, tough := effectstest.PtOf(t, g, ogre); p != 3 || tough != 3 {
		t.Errorf("Ogre is %d/%d, want 3/3", p, tough)
	}
	oldD001Ready(g, tort)
	oldD001Fill(g, me, 6)
	if err := oldD001Activate(t, g, tort, 1, "{3}{B}{B}", game.ActivateAbilityParams{Targets: oldD001Target(ogre)}); err == nil {
		t.Fatal("threshold ability activated with six cards")
	}
	oldD001Fill(g, me, 1)
	if err := oldD001Activate(t, g, tort, 1, "{3}{B}{B}", game.ActivateAbilityParams{Targets: oldD001Target(ogre)}); err != nil {
		t.Fatalf("threshold ability: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if p, tough := effectstest.PtOf(t, g, ogre); p != 1 || tough != 1 {
		t.Errorf("Ogre is %d/%d, want 1/1", p, tough)
	}
}

func TestOldD001CentaurVeteranTramplesAndRegeneratesByDiscarding(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[0]
	c := effectstest.B12Push(g, me.ID, "Centaur Veteran", "Creature — Centaur", oldD001Veteran, 3, 3)
	effectstest.AssertKeywords(t, g, c, "trample")
	card := effectstest.HandSpell(me, "Spare", "Sorcery", "")
	if err := oldD001Activate(t, g, c, 0, "{G}", game.ActivateAbilityParams{}); err == nil {
		t.Fatal("regenerated without discarding")
	}
	if err := oldD001Activate(t, g, c, 0, "{G}", game.ActivateAbilityParams{DiscardIDs: []uuid.UUID{card}}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if g.RegenerationShieldsOn(c) == 0 {
		t.Error("no regeneration shield")
	}
}

func TestOldD001CephalidAristocratMillsTwoWhenTargeted(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[0], g.Seats[1]
	a := effectstest.B12Push(g, me.ID, "Cephalid Aristocrat", "Creature — Octopus Noble", oldD001Aristo, 3, 3)
	tort := effectstest.B12Push(g, opp.ID, "Cephalid Snitch", "Creature — Octopus Wizard", oldD001Snitch, 1, 1)
	lib := me.Library.Size()
	g.WithWriteLock(func() { g.Turn.ActiveSeat = 1 })
	if err := g.ActivateCatalogAbility(opp.ID, tort, 0, game.ActivateAbilityParams{Strict: true, Targets: oldD001Target(a)}); err != nil {
		t.Fatalf("target: %v", err)
	}
	g.WithWriteLock(func() { g.Turn.ActiveSeat = 0 })
	effectstest.PassPriorityAroundTable(t, g)
	if got := lib - me.Library.Size(); got != 2 {
		t.Errorf("its controller milled %d, want 2", got)
	}
}

func TestOldD001CephalidSnitchStripsProtectionFromBlackUntilEndOfTurn(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[0], g.Seats[1]
	snitch := effectstest.B12Push(g, me.ID, "Cephalid Snitch", "Creature — Octopus Wizard", oldD001Snitch, 1, 1)
	pro := effectstest.ApaPush(g, opp.ID, opp.ID, game.Card{Name: "Protected", TypeLine: "Creature — Frog", Power: 3, Toughness: 3, Keywords: []string{game.ProtectionFromColor("B")}})
	if !effectstest.HasEffectiveKeyword(t, g, pro, game.ProtectionFromColor("B")) {
		t.Fatal("the fixture has no protection from black")
	}
	if err := oldD001Activate(t, g, snitch, 0, "", game.ActivateAbilityParams{Targets: oldD001Target(pro)}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(snitch) {
		t.Error("the Snitch was not sacrificed")
	}
	if effectstest.HasEffectiveKeyword(t, g, pro, game.ProtectionFromColor("B")) {
		t.Error("the creature kept protection from black")
	}
}
