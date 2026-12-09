package testsso

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

const spellmorphRaiseDeadOracle = "d8f5c632-48d2-416a-9bdd-59f9b8bcd212"

func TestSpellmorphRaiseDeadIsFullWithNoCaveats(t *testing.T) {
	spec, ok := effects.Lookup(spellmorphRaiseDeadOracle)
	if !ok {
		t.Fatal("Spellmorph Raise Dead is not registered")
	}
	if spec.Name != "Spellmorph Raise Dead" || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Errorf("name %q, completeness %s, caveats %v", spec.Name, spec.Completeness, spec.Caveats)
	}
}

// spellmorphFaceDown puts Spellmorph Raise Dead into `me`'s hand, casts it
// face down for {3} and resolves it: a face-down 2/2 on the battlefield.
func spellmorphFaceDown(t *testing.T, g *game.Game, me *game.Player) uuid.UUID {
	t.Helper()
	id := uuid.New()
	g.WithWriteLock(func() {
		me.Hand.PushTop(game.Card{InstanceID: id, Name: "Spellmorph Raise Dead", TypeLine: "Instant", ManaCost: "{B}",
			OracleID: spellmorphRaiseDeadOracle, Owner: me.ID, Controller: me.ID})
	})
	effectstest.ApaMana(me, "C", "C", "C")
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true, AlternativeCost: "morph"}); err != nil {
		t.Fatalf("cast face down: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	c := effectstest.FindBattlefieldCardForTest(g, id)
	if c == nil || !c.FaceDown {
		t.Fatal("the face-down 2/2 is not on the battlefield")
	}
	return id
}

// Cast face down for {3}, then cast from the battlefield for {B} as the
// instant: the permanent leaves the battlefield, the spell returns the
// target creature card, and the card goes to the graveyard.
func TestSpellmorphRaiseDeadCastsFromTheBattlefieldForItsSpellmorphCost(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	id := spellmorphFaceDown(t, g, me)
	if offers := game.TurnFaceUpOffers(*effectstest.FindBattlefieldCardForTest(g, id)); len(offers) != 0 {
		t.Errorf("an instant offers a way face up: %+v", offers)
	}
	bear := effectstest.GraveyardCardOf(g, me, "Grizzly Bears", "Creature — Bear", "{1}{G}", "")
	effectstest.ApaMana(me, "B")
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true, FromZone: string(game.ZoneBattlefield),
		AlternativeCost: "spellmorph", Targets: effectstest.CardRefs(bear)}); err != nil {
		t.Fatalf("cast from the battlefield: %v", err)
	}
	if effects.OnBattlefield(g, id) {
		t.Fatal("the permanent did not leave the battlefield")
	}
	if !g.Stack.Contains(id) {
		t.Fatal("the card is not on the stack")
	}
	for _, c := range g.Stack.Cards {
		if c.InstanceID == id && (c.FaceDown || c.Name != "Spellmorph Raise Dead") {
			t.Errorf("the spell is face down or nameless: %+v", c.Name)
		}
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !effectstest.InHand(me, bear) {
		t.Error("the creature card was not returned to the hand")
	}
	if _, ok := effectstest.GraveyardCard(me, id); !ok {
		t.Error("the resolved instant is not in its owner's graveyard")
	}
}

// The battlefield cast needs the spellmorph cost: no mana, no cast, and a
// face-up permanent or one another player controls is no cast source.
func TestSpellmorphRaiseDeadBattlefieldCastRefusals(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	id := spellmorphFaceDown(t, g, me)
	bear := effectstest.GraveyardCardOf(g, me, "Grizzly Bears", "Creature — Bear", "{1}{G}", "")
	params := game.CastSpellParams{Strict: true, FromZone: string(game.ZoneBattlefield), AlternativeCost: "spellmorph", Targets: effectstest.CardRefs(bear)}
	if err := g.CastSpell(me.ID, id, params); err == nil {
		t.Error("cast with an empty pool")
	}
	effectstest.ApaMana(opp, "B")
	if err := g.CastSpell(opp.ID, id, params); err == nil {
		t.Error("another player cast my face-down permanent")
	}
	other := effectstest.B12Creature(g, me.ID, "Grizzly Bears", "Creature — Bear", 2, 2)
	effectstest.ApaMana(me, "B")
	if err := g.CastSpell(me.ID, other, params); err == nil {
		t.Error("a face-up creature was cast from the battlefield")
	}
	if !effects.OnBattlefield(g, id) {
		t.Error("a refused cast moved the permanent")
	}
}

// The enumerator offers the battlefield cast to the controller, with the
// target, and the bot's move dispatches.
func TestSpellmorphRaiseDeadBattlefieldCastIsEnumerated(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	id := spellmorphFaceDown(t, g, me)
	effectstest.GraveyardCardOf(g, me, "Grizzly Bears", "Creature — Bear", "{1}{G}", "")
	effectstest.ApaMana(me, "B")
	found := false
	for _, m := range legal.EnumerateFor(g, me.ID) {
		if m.Type == legal.TypeCastSpell && m.Source == id {
			found = true
		}
	}
	if !found {
		t.Error("the enumerator offers no cast of the face-down card")
	}
}

// Cast from the hand, it is an ordinary instant for {B}.
func TestSpellmorphRaiseDeadCastFromHand(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	bear := effectstest.GraveyardCardOf(g, me, "Grizzly Bears", "Creature — Bear", "{1}{G}", "")
	id := uuid.New()
	g.WithWriteLock(func() {
		me.Hand.PushTop(game.Card{InstanceID: id, Name: "Spellmorph Raise Dead", TypeLine: "Instant", ManaCost: "{B}",
			OracleID: spellmorphRaiseDeadOracle, Owner: me.ID, Controller: me.ID})
	})
	effectstest.ApaMana(me, "B")
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true, Targets: effectstest.CardRefs(bear)}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !effectstest.InHand(me, bear) {
		t.Error("the creature card was not returned")
	}
}

// The controller's frame offers the cast on the face-down permanent, with
// the spellmorph price and the target clause; nobody else's frame does.
func TestSpellmorphRaiseDeadBattlefieldCastReachesOnlyTheControllersView(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	id := spellmorphFaceDown(t, g, me)
	bear := effectstest.GraveyardCardOf(g, me, "Grizzly Bears", "Creature — Bear", "{1}{G}", "")
	effectstest.ApaMana(me, "B")
	cardFor := func(viewer uuid.UUID) protocol.CardView {
		for _, c := range protocol.ViewOfGameFor(g, viewer.String()).Battlefield.Cards {
			if c.InstanceID == id.String() {
				return c
			}
		}
		t.Fatal("the permanent is not in the frame")
		return protocol.CardView{}
	}
	mine := cardFor(me.ID)
	if !mine.CastableHere {
		t.Error("the controller's frame does not offer the cast")
	}
	priced := false
	for _, a := range mine.AlternativeCosts {
		if a.Key == "spellmorph" {
			priced = true
		}
	}
	if !priced {
		t.Errorf("no spellmorph price: %+v", mine.AlternativeCosts)
	}
	if mine.LegalTargets == nil || len(mine.LegalTargets.Cards) != 1 || mine.LegalTargets.Cards[0] != bear.String() {
		t.Errorf("legal targets %+v, want the Grizzly Bears card", mine.LegalTargets)
	}
	theirs := cardFor(opp.ID)
	if theirs.CastableHere || len(theirs.AlternativeCosts) != 0 || theirs.LegalTargets != nil || theirs.Name != "" {
		t.Errorf("an opponent's frame shows the cast: %+v", theirs)
	}
}

// On an opponent's turn, it is still cast as an instant.
func TestSpellmorphRaiseDeadBattlefieldCastAtInstantSpeed(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	id := spellmorphFaceDown(t, g, me)
	bear := effectstest.GraveyardCardOf(g, me, "Grizzly Bears", "Creature — Bear", "{1}{G}", "")
	effectstest.AdvanceToUpkeepOf(t, g, 1)
	if g.Seats[g.Turn.ActiveSeat].ID != opp.ID {
		t.Fatal("not the opponent's turn")
	}
	effectstest.ApaMana(me, "B")
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true, FromZone: string(game.ZoneBattlefield),
		AlternativeCost: "spellmorph", Targets: effectstest.CardRefs(bear)}); err != nil {
		t.Fatalf("cast on the opponent's turn: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !effectstest.InHand(me, bear) {
		t.Error("the creature card was not returned")
	}
}
