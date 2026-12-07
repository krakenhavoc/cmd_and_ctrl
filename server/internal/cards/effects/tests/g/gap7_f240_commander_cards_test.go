package testsg

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// gap7_f240_commander_cards_test.go — the Unknown Event commander-rule playtest cards of batch f240 (S82 #6479,
// seam S7-22, owner answer Q7 (a)), each played from its real catalog entry.

const (
	f240Lava     = "b4672664-fb2e-4e43-b666-d5d6d8bc10bd"
	f240Wiggles  = "551121ed-38bd-428d-b813-b395a67e111c"
	f240Mzed     = "762a51ac-4391-41f9-a88d-d8cb7af85d87"
	f240Rampant  = "d07dbd41-b2c1-4ed0-a781-74dde481518b"
	f240Ransack  = "440ab324-205f-4f53-a8cc-994f30aefd74"
	f240Shedding = "10debff6-facb-4bbb-b183-a6e7208d7141"
	f240Lorthos  = "eb2e1d45-31de-4b4a-995e-2663b5e4a85b"
)

func TestGap7F240CardsAreRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		f240Lava: "Lava, Axe", f240Wiggles: "Mr. Wiggles, Helpful Butterfly", f240Mzed: "Mzed, Mercenary Leader",
		f240Rampant: "Rampant, Growth", f240Lorthos: "Lorthos, Tentacled Terror", f240Ransack: "Ransack, the Lab", f240Shedding: "Shedding Snake",
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok || spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: registered %v as %q (%v, caveats %v)", name, ok, spec.Name, spec.Completeness, spec.Caveats)
		}
	}
}

// putCommander puts a real catalog card into p's command zone as their commander, with the colour identity the
// importer would stamp, and returns its instance ID.
func f240Commander(g *game.Game, p *game.Player, oracle, name, typeLine, cost string, identity []string, power, toughness int) uuid.UUID {
	id := uuid.New()
	g.WithWriteLock(func() {
		p.Command.PushTop(game.Card{
			InstanceID: id, OracleID: oracle, Name: name, TypeLine: typeLine, ManaCost: cost,
			ColorIdentity: identity, Power: power, Toughness: toughness,
			Owner: p.ID, Controller: p.ID,
		})
		g.MakeCommanderForEffect(p.ID, id)
	})
	return id
}

// "Lava, Axe deals 5 damage to target player or planeswalker."
func TestGap7F240LavaAxeDealsFiveToAPlayer(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	seat := g.Turn.ActiveSeat
	me, opp := g.Seats[seat], g.Seats[(seat+1)%len(g.Seats)]
	effectstest.AdvanceToMainOf(t, g, seat)
	life := opp.Life
	card := game.Card{OracleID: f240Lava, Name: "Lava, Axe", TypeLine: "Sorcery", ManaCost: "{4}{R}", Colors: []string{"R"}}
	if err := effectstest.SocB19CastWithPool(g, me, card, "R", 5, game.CastSpellParams{Targets: []game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}}}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Life != life-5 {
		t.Errorf("life %d → %d, want -5", life, opp.Life)
	}
}

// A spell commander is cast from the command zone and goes back there: Lava, Axe's second cast costs {2} more.
func TestGap7F240LavaAxeAsASpellCommanderPaysTheTax(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	seat := g.Turn.ActiveSeat
	me, opp := g.Seats[seat], g.Seats[(seat+1)%len(g.Seats)]
	id := f240Commander(g, me, f240Lava, "Lava, Axe", "Sorcery", "{4}{R}", []string{"R"}, 0, 0)
	effectstest.AdvanceToMainOf(t, g, seat)
	target := []game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}}
	g.WithWriteLock(func() { me.ManaPool.EmptyPool() })
	effectstest.B06AddMana(me, "R", "R", "R", "R", "R")
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true, FromZone: "command", Targets: target}); err != nil {
		t.Fatalf("cast from the command zone: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerCommanderReturn(t, g, me.ID, true)
	g.WithWriteLock(func() { me.ManaPool.EmptyPool() })
	effectstest.B06AddMana(me, "R", "R", "R", "R", "R")
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true, FromZone: "command", Targets: target}); err == nil {
		t.Fatal("recast for {4}{R} without the commander tax")
	}
	effectstest.B06AddMana(me, "R", "R")
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true, FromZone: "command", Targets: target}); err != nil {
		t.Fatalf("recast with the tax: %v", err)
	}
}

// "Search your library for a basic land card, put that card onto the battlefield tapped, then shuffle."
func TestGap7F240RampantGrowthFetchesATappedBasicLand(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	seat := g.Turn.ActiveSeat
	me := g.Seats[seat]
	effectstest.AdvanceToMainOf(t, g, seat)
	var land uuid.UUID
	g.WithWriteLock(func() {
		land = uuid.New()
		me.Library.PushTop(game.Card{InstanceID: land, Name: "Forest", TypeLine: "Basic Land — Forest", Owner: me.ID, Controller: me.ID})
	})
	card := game.Card{OracleID: f240Rampant, Name: "Rampant, Growth", TypeLine: "Sorcery", ManaCost: "{1}{G}", Colors: []string{"G"}}
	if err := effectstest.SocB19CastWithPool(g, me, card, "G", 2, game.CastSpellParams{}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerSearchByID(t, g, me.ID, land)
	effectstest.PassPriorityAroundTable(t, g)
	c, ok := g.LookupCardForEffect(land)
	if !ok || !g.Battlefield.Contains(land) || !c.Tapped {
		t.Errorf("the Forest is on the battlefield %v tapped %v, want both", g.Battlefield.Contains(land), c.Tapped)
	}
}

// "Look at the top three cards of your library. Put one of them into your hand and the rest into your graveyard."
func TestGap7F240RansackTheLabTakesOneOfThree(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	seat := g.Turn.ActiveSeat
	me := g.Seats[seat]
	effectstest.AdvanceToMainOf(t, g, seat)
	ids := effectstest.SeedLibrary(me, "Low", "Mid", "High")
	handBefore, yardBefore := effectstest.HandCount(g, me), me.Graveyard.Size()
	card := game.Card{OracleID: f240Ransack, Name: "Ransack, the Lab", TypeLine: "Sorcery", ManaCost: "{1}{B}", Colors: []string{"B"}}
	if err := effectstest.SocB19CastWithPool(g, me, card, "B", 2, game.CastSpellParams{}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	pick := effectstest.ChooseCardsChoiceFor(g, me.ID)
	if pick == nil {
		t.Fatal("no card was asked for")
	}
	if err := g.ResolveChooseCards(pick.ID, me.ID, []uuid.UUID{ids[len(ids)-1]}); err != nil {
		t.Fatalf("take a card: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.HandCount(g, me); got != handBefore+1 {
		t.Errorf("hand %d → %d, want +1", handBefore, got)
	}
	// Two cards from the library and the spell itself.
	if got := me.Graveyard.Size(); got != yardBefore+3 {
		t.Errorf("graveyard %d → %d, want +3 (two cards and the spell)", yardBefore, got)
	}
}

// "Mono Eminence — If Mzed is on the battlefield or in your command zone and your deck's color identity is
// mono-red, creatures you control have haste."
func TestGap7F240MzedGivesHasteFromTheCommandZone(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	mine := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	theirs := effectstest.B12Creature(g, opp.ID, "Their Bear", "Creature — Bear", 2, 2)
	f240Commander(g, me, f240Mzed, "Mzed, Mercenary Leader", "Legendary Creature — Human Mercenary", "{3}{R}", []string{"R"}, 4, 2)
	g.WithWriteLock(func() {})
	if !effectstest.HasKeywordOnBattlefield(t, g, mine, "haste") {
		t.Error("my creature lacks haste with a mono-red Mzed in the command zone")
	}
	if effectstest.HasKeywordOnBattlefield(t, g, theirs, "haste") {
		t.Error("an opponent's creature has haste")
	}
	f240Commander(g, me, "test-partner-green", "Green Partner", "Legendary Creature — Elf", "{G}", []string{"G"}, 1, 1)
	g.WithWriteLock(func() {})
	if effectstest.HasKeywordOnBattlefield(t, g, mine, "haste") {
		t.Error("my creature has haste with a green partner making the deck two colours")
	}
}

// "At the beginning of your combat step, create a 1/1 red Mercenary creature token with 'This creature can't
// block.'"
func TestGap7F240MzedMakesACantBlockMercenaryAtCombat(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	seat := g.Turn.ActiveSeat
	me := g.Seats[seat]
	effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), OracleID: f240Mzed, Name: "Mzed, Mercenary Leader", TypeLine: "Legendary Creature — Human Mercenary",
		Power: 4, Toughness: 2, Owner: me.ID, Controller: me.ID,
	})
	effectstest.AdvanceToStepInTurn(t, g, game.StepBeginCombat)
	effectstest.PassPriorityAroundTable(t, g)
	toks := effectstest.SocB19Named(g, me.ID, "Mercenary")
	if len(toks) != 1 {
		t.Fatalf("%d Mercenary tokens, want 1", len(toks))
	}
	if p, tough := effectstest.EffectivePTOf(t, g, toks[0].InstanceID); p != 1 || tough != 1 {
		t.Errorf("the token is %d/%d, want 1/1", p, tough)
	}
	if len(toks[0].Colors) != 1 || toks[0].Colors[0] != "R" {
		t.Errorf("the token's colours are %v, want red", toks[0].Colors)
	}
}

// "When Shedding Snake enters the battlefield, you may pay 2 life. If you do, the commander tax on each of your
// commanders is reduced back to zero."
func TestGap7F240SheddingSnakeResetsTheCommanderTax(t *testing.T) {
	for _, yes := range []bool{true, false} {
		g := effectstest.NewCatalogGame(t)
		seat := g.Turn.ActiveSeat
		me := g.Seats[seat]
		cmdr := f240Commander(g, me, "test-cmdr", "Test Commander", "Legendary Creature — Elf", "{G}", []string{"G"}, 1, 1)
		g.WithWriteLock(func() { me.CommanderCasts[cmdr] = 3 })
		effectstest.AdvanceToMainOf(t, g, seat)
		life := me.Life
		card := game.Card{OracleID: f240Shedding, Name: "Shedding Snake", TypeLine: "Creature — Snake", ManaCost: "{4}{B}", Colors: []string{"B"}, Power: 6, Toughness: 5}
		if err := effectstest.SocB19CastWithPool(g, me, card, "B", 5, game.CastSpellParams{}); err != nil {
			t.Fatalf("cast: %v", err)
		}
		effectstest.PassPriorityAroundTable(t, g)
		effectstest.PassPriorityAroundTable(t, g)
		effectstest.AnswerMayChoice(t, g, me.ID, yes)
		effectstest.PassPriorityAroundTable(t, g)
		tax := 0
		g.ReadSnapshot(func() { tax = me.CommanderCasts[cmdr] })
		if yes && (tax != 0 || me.Life != life-2) {
			t.Errorf("yes: tax %d life %d→%d, want 0 and -2", tax, life, me.Life)
		}
		if !yes && (tax != 3 || me.Life != life) {
			t.Errorf("no: tax %d life %d→%d, want 3 and no change", tax, life, me.Life)
		}
	}
}

// "As the game begins, if Mr. Wiggles is your commander and your deck's color identity is monogreen, at the
// beginning of your first upkeep, search your library for a Forest card ..."
func TestGap7F240MrWigglesFetchesAForestAtTheFirstUpkeep(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[1]
	f240Commander(g, me, f240Wiggles, "Mr. Wiggles, Helpful Butterfly", "Legendary Creature — Insect", "{2}{G}", []string{"G"}, 1, 1)
	var forest uuid.UUID
	g.WithWriteLock(func() {
		forest = uuid.New()
		me.Library.PushTop(game.Card{InstanceID: forest, Name: "Forest", TypeLine: "Basic Land — Forest", Owner: me.ID, Controller: me.ID})
	})
	if g.Battlefield.Contains(forest) {
		t.Fatal("the Forest came in before my first upkeep")
	}
	effectstest.AdvanceToUpkeepOfSeat(t, g, 1)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerSearchByID(t, g, me.ID, forest)
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Battlefield.Contains(forest) {
		t.Error("the Forest is not on the battlefield after my first upkeep")
	}
}

// "As the game begins, if Lorthos is your commander and your deck's color identity is mono-blue, your starting hand
// size becomes 8. (You draw 8 cards and your maximum hand size is 8.)"
func TestGap7F240LorthosSetsTheStartingAndMaximumHandSize(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	handSize := func(p *game.Player) (start, maxHand int) {
		g.ReadSnapshot(func() {
			start = g.StartingHandSizeForEffect(p)
			maxHand = g.EffectiveMaxHandSizeLocked(p)
		})
		return
	}
	if start, maxHand := handSize(me); start != 7 || maxHand != 7 {
		t.Fatalf("before Lorthos the hand sizes are %d/%d, want 7/7", start, maxHand)
	}
	f240Commander(g, me, f240Lorthos, "Lorthos, Tentacled Terror", "Legendary Creature — Octopus", "{6}{U}{U}", []string{"U"}, 8, 8)
	g.ApplyCommanderPregameForTest(me.ID)
	if start, maxHand := handSize(me); start != 8 || maxHand != 8 {
		t.Errorf("a mono-blue Lorthos gives starting %d, maximum %d; want 8 and 8", start, maxHand)
	}
	if start, maxHand := handSize(opp); start != 7 || maxHand != 7 {
		t.Errorf("an opponent's hand sizes are %d/%d, want 7/7", start, maxHand)
	}
	// A partner of another colour makes the deck two colours: the starting size is seven again.
	f240Commander(g, me, "test-partner-red", "Red Partner", "Legendary Creature — Goblin", "{R}", []string{"R"}, 1, 1)
	if start, _ := handSize(me); start != 7 {
		t.Errorf("with a red partner the starting hand size is %d, want 7", start)
	}
}

// "Whenever Lorthos attacks, tap all permanents your opponent controls": the player Lorthos attacks.
func TestGap7F240LorthosTapsTheDefendersPermanents(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp, other := g.Seats[0], g.Seats[1], g.Seats[2]
	lorthos := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), OracleID: f240Lorthos, Name: "Lorthos, Tentacled Terror", TypeLine: "Legendary Creature — Octopus",
		Power: 8, Toughness: 8, Owner: me.ID, Controller: me.ID,
	})
	theirs := effectstest.B12Creature(g, opp.ID, "Their Bear", "Creature — Bear", 2, 2)
	land := effectstest.SeedLand(g, opp.ID, "Forest", "Basic Land — Forest", "")
	bystander := effectstest.B12Creature(g, other.ID, "Other Bear", "Creature — Bear", 2, 2)
	effectstest.DeclareAttack(t, g, opp.ID, lorthos)
	effectstest.PassPriorityAroundTable(t, g)
	for _, id := range []uuid.UUID{theirs, land} {
		if c, _ := g.LookupCardForEffect(id); !c.Tapped {
			t.Errorf("%s is untapped after Lorthos attacked its controller", c.Name)
		}
	}
	if c, _ := g.LookupCardForEffect(bystander); c.Tapped {
		t.Error("a player Lorthos did not attack had a permanent tapped")
	}
}
