package testsg

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// gap7_f239_commander_cards_test.go — the Unknown Event commander-rule playtest cards of batch f239 (S82 #6479,
// seam S7-22, owner answer Q7 (a)), each played from its real catalog entry.

const (
	f239Auntie     = "4a4d667e-13c8-4d00-b552-611e8cfdd400"
	f239Clear      = "48699c1c-e3df-40c2-87b2-ea4d51feefa2"
	f239Demon      = "6bb6ca7f-e16a-4258-b4c5-6d1c08e9e6f8"
	f239Educated   = "b91d4d0d-52f7-47f3-bfc9-b38263b9cf11"
	f239Gather     = "91766be5-e9ce-4b30-80e8-c9c6bdf08982"
	f239Growing    = "0b03c468-aaa6-4056-a16f-ade967a6884b"
	f239Illuminate = "b01aadb8-695a-47fb-b62f-efba70a17c08"
)

func TestGap7F239CardsAreRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		f239Auntie: "Auntie Flint", f239Clear: "Clear, the Mind", f239Demon: "Demon Detective",
		f239Educated: "Educated Detective", f239Gather: "Gather, the Townsfolk", f239Growing: "Growing Detective",
		f239Illuminate: "Illuminating Detective",
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok || spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: registered %v as %q (%v, caveats %v)", name, ok, spec.Name, spec.Completeness, spec.Caveats)
		}
	}
}

// putCommander puts a real catalog card into p's command zone as their commander, with the colour identity the
// importer would stamp, and returns its instance ID.
func f239Commander(g *game.Game, p *game.Player, oracle, name, typeLine, cost string, identity []string, power, toughness int) uuid.UUID {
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

// "Mono Eminence — If Auntie Flint is on the battlefield or in the command zone and your deck's color identity is
// mono-black, creatures you control get +1/+0."
func TestGap7F239AuntieFlintAnthemFromTheCommandZoneNeedsAMonoBlackDeck(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	mine := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	theirs := effectstest.B12Creature(g, opp.ID, "Their Bear", "Creature — Bear", 2, 2)
	power := func(id uuid.UUID) int { p, _ := effectstest.EffectivePTOf(t, g, id); return p }
	f239Commander(g, me, f239Auntie, "Auntie Flint", "Legendary Creature — Goblin", "{2}{B}", []string{"B"}, 2, 2)
	g.WithWriteLock(func() {})
	if got := power(mine); got != 3 {
		t.Errorf("in the command zone with a mono-black identity my Bear has power %d, want 3", got)
	}
	if got := power(theirs); got != 2 {
		t.Errorf("an opponent's Bear has power %d, want 2", got)
	}
	// A second commander of another colour makes the deck two colours: the anthem goes quiet.
	f239Commander(g, me, "test-partner-blue", "Blue Partner", "Legendary Creature — Wizard", "{U}", []string{"U"}, 1, 1)
	g.WithWriteLock(func() {})
	if got := power(mine); got != 2 {
		t.Errorf("with a blue partner my Bear has power %d, want 2", got)
	}
}

// On the battlefield too: Auntie as the table's only commander, still mono-black.
func TestGap7F239AuntieFlintAnthemOnTheBattlefield(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	mine := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), OracleID: f239Auntie, Name: "Auntie Flint", TypeLine: "Legendary Creature — Goblin",
		Power: 2, Toughness: 2, IsCommander: true, ColorIdentity: []string{"B"}, Owner: me.ID, Controller: me.ID,
	})
	if p, _ := effectstest.EffectivePTOf(t, g, mine); p != 3 {
		t.Errorf("my Bear has power %d with Auntie on the battlefield, want 3", p)
	}
	// Not a commander: no deck identity, no anthem.
	g2 := effectstest.NewCatalogGame(t)
	me2 := g2.Seats[0]
	bear := effectstest.B12Creature(g2, me2.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.PushBattlefieldCardWithTimestamp(g2, game.Card{
		InstanceID: uuid.New(), OracleID: f239Auntie, Name: "Auntie Flint", TypeLine: "Legendary Creature — Goblin",
		Power: 2, Toughness: 2, ColorIdentity: []string{"B"}, Owner: me2.ID, Controller: me2.ID,
	})
	if p, _ := effectstest.EffectivePTOf(t, g2, bear); p != 2 {
		t.Errorf("without a commander my Bear has power %d, want 2", p)
	}
}

// "Spell commander": cast from the command zone with the commander tax, and the commander return of CR 903.9a
// puts it back. Gather, the Townsfolk makes two Humans, five at fateful hour.
func TestGap7F239GatherTheTownsfolkAsASpellCommander(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	seat := g.Turn.ActiveSeat
	me := g.Seats[seat]
	id := f239Commander(g, me, f239Gather, "Gather, the Townsfolk", "Sorcery", "{1}{W}", []string{"W"}, 0, 0)
	effectstest.AdvanceToMainOf(t, g, seat)
	humans := func() int { return len(effectstest.SocB19Named(g, me.ID, "Human")) }
	g.WithWriteLock(func() { me.ManaPool.EmptyPool() })
	effectstest.B06AddMana(me, "W", "W")
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true, FromZone: "command"}); err != nil {
		t.Fatalf("cast from the command zone: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if got := humans(); got != 2 {
		t.Fatalf("%d Humans, want 2", got)
	}
	effectstest.AnswerCommanderReturn(t, g, me.ID, true)
	if z := g.FindCardZoneForEffect(id); z == nil || z.Kind != game.ZoneCommand {
		t.Fatalf("the spell commander did not go back to the command zone: %v", z)
	}
	// The second cast costs {2} more; fateful hour makes five.
	g.WithWriteLock(func() { me.ManaPool.EmptyPool(); me.Life = 5 })
	effectstest.B06AddMana(me, "W", "W")
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true, FromZone: "command"}); err == nil {
		t.Fatal("recast for {1}{W} without the commander tax")
	}
	effectstest.B06AddMana(me, "W", "W")
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true, FromZone: "command"}); err != nil {
		t.Fatalf("recast with the tax: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if got := humans(); got != 7 {
		t.Errorf("%d Humans after the fateful-hour cast, want 2 + 5", got)
	}
}

// "Target player shuffles their graveyard into their library. Draw a card."
func TestGap7F239ClearTheMindShufflesTheTargetsGraveyardAndDraws(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	seat := g.Turn.ActiveSeat
	me, opp := g.Seats[seat], g.Seats[(seat+1)%len(g.Seats)]
	effectstest.AdvanceToMainOf(t, g, seat)
	effectstest.PushGraveyardCardForTest(opp, "Dead A")
	effectstest.PushGraveyardCardForTest(opp, "Dead B")
	handBefore := effectstest.HandCount(g, me)
	libBefore := opp.Library.Size()
	card := game.Card{OracleID: f239Clear, Name: "Clear, the Mind", TypeLine: "Sorcery", ManaCost: "{2}{U}", Colors: []string{"U"}}
	if err := effectstest.SocB19CastWithPool(g, me, card, "U", 3, game.CastSpellParams{Targets: []game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}}}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Graveyard.Size() != 0 || opp.Library.Size() != libBefore+2 {
		t.Errorf("target's graveyard %d / library %d (was %d), want an empty graveyard and +2", opp.Graveyard.Size(), opp.Library.Size(), libBefore)
	}
	// The spell is on my graveyard now; my hand: +1 from the draw, -0 (the spell was cast from the hand it joined).
	if got := effectstest.HandCount(g, me); got != handBefore+1 {
		t.Errorf("hand %d → %d, want +1", handBefore, got)
	}
}

// "You can't cast Demon Detective unless all of your commanders have been revealed." They have, from the start of
// the game (CR 903.6), so it is castable.
func TestGap7F239DemonDetectiveIsCastable(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	seat := g.Turn.ActiveSeat
	me := g.Seats[seat]
	effectstest.AdvanceToMainOf(t, g, seat)
	card := game.Card{OracleID: f239Demon, Name: "Demon Detective", TypeLine: "Creature — Demon Detective", ManaCost: "{1}{B}", Colors: []string{"B"}, Power: 4, Toughness: 4}
	if err := effectstest.SocB19CastWithPool(g, me, card, "B", 2, game.CastSpellParams{}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if n := effectstest.CountOnBattlefieldByName(g, "Demon Detective", me.ID); n != 1 {
		t.Errorf("%d Demon Detectives on the battlefield, want 1", n)
	}
}

// "{1}{U}, {T}: Surveil 1. If all your commanders have been revealed, draw a card instead."
func TestGap7F239EducatedDetectiveDrawsInsteadOfSurveilling(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	id := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), OracleID: f239Educated, Name: "Educated Detective", TypeLine: "Creature — Weird Detective",
		Power: 2, Toughness: 4, Owner: me.ID, Controller: me.ID,
	})
	effectstest.SeedLibrary(me, "A", "B", "C")
	effectstest.AdvanceToMain(t, g)
	g.WithWriteLock(func() { me.ManaPool.EmptyPool() })
	effectstest.B06AddMana(me, "U", "U")
	before := effectstest.HandCount(g, me)
	effectstest.B16Activate(t, g, me.ID, id, 0, game.ActivateAbilityParams{Strict: true})
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.HandCount(g, me); got != before+1 {
		t.Errorf("hand %d → %d, want +1", before, got)
	}
}

// "At the beginning of your upkeep, if all your commanders have been revealed, put a +1/+1 counter on it."
func TestGap7F239GrowingDetectiveGrowsEachUpkeep(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	id := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), OracleID: f239Growing, Name: "Growing Detective", TypeLine: "Creature — Dryad Detective",
		Power: 3, Toughness: 3, Owner: me.ID, Controller: me.ID,
	})
	counters := func() int {
		c, _ := g.LookupCardForEffect(id)
		return c.Counters[game.CounterPlusOne]
	}
	effectstest.AdvanceToUpkeepOfSeat(t, g, 1)
	effectstest.PassPriorityAroundTable(t, g)
	if got := counters(); got != 0 {
		t.Fatalf("an opponent's upkeep put %d +1/+1 counters on it", got)
	}
	effectstest.AdvanceToUpkeepOfSeat(t, g, 0)
	effectstest.PassPriorityAroundTable(t, g)
	if got := counters(); got != 1 {
		t.Errorf("after my upkeep it has %d +1/+1 counters, want 1", got)
	}
}

// "... each of your opponents reveal all of their commanders. If their commanders were already revealed, put a
// flying counter on this creature."
func TestGap7F239IlluminatingDetectiveGetsAFlyingCounter(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	seat := g.Turn.ActiveSeat
	me := g.Seats[seat]
	effectstest.AdvanceToMainOf(t, g, seat)
	card := game.Card{OracleID: f239Illuminate, Name: "Illuminating Detective", TypeLine: "Creature — Insect Detective", ManaCost: "{1}{W}", Colors: []string{"W"}, Power: 2, Toughness: 2}
	if err := effectstest.SocB19CastWithPool(g, me, card, "W", 2, game.CastSpellParams{}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	var id uuid.UUID
	for _, c := range g.Battlefield.Cards {
		if c.Name == "Illuminating Detective" && c.Controller == me.ID {
			id = c.InstanceID
		}
	}
	if id == uuid.Nil {
		t.Fatal("Illuminating Detective is not on the battlefield")
	}
	if !effectstest.HasKeywordOnBattlefield(t, g, id, "flying") {
		t.Error("Illuminating Detective has no flying counter")
	}
}
