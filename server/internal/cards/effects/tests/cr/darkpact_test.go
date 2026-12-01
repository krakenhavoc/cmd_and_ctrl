package testscr

import (
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

const darkpactOracle = "74f10b9a-a286-49b2-bfa1-a427ff041bd4"

// darkpactInHand puts Darkpact in the active player's hand in their main
// phase with {B}{B}{B} floating, and a card in every public zone a
// "target card" clause could otherwise reach.
func darkpactInHand(t *testing.T) (*game.Game, *game.Player, uuid.UUID, []uuid.UUID) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceTo(t, g, game.StepPrecombatMain)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	id := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: id, Name: "Darkpact", TypeLine: "Sorcery", ManaCost: "{B}{B}{B}", OracleID: darkpactOracle, Owner: me.ID, Controller: me.ID})
	effectstest.FillPoolColored(me, "B", 3)
	others := []uuid.UUID{uuid.New(), uuid.New(), uuid.New()}
	opp.Graveyard.PushTop(game.Card{InstanceID: others[0], Name: "Grave Bear", TypeLine: "Creature — Bear", Owner: opp.ID, Controller: opp.ID})
	g.Exile.PushTop(game.Card{InstanceID: others[1], Name: "Exiled Bear", TypeLine: "Creature — Bear", Owner: opp.ID, Controller: opp.ID})
	me.Library.PushTop(game.Card{InstanceID: others[2], Name: "Top Card", TypeLine: "Sorcery", Owner: me.ID, Controller: me.ID})
	return g, me, id, others
}

// Darkpact is registered Full, and its one target clause is the ante's.
func TestDarkpactIsRegisteredWithTheAnteClause(t *testing.T) {
	spec, ok := effects.Lookup(darkpactOracle)
	if !ok {
		t.Fatal("Darkpact is not registered")
	}
	if spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Errorf("Darkpact completeness %v caveats %v, want Full with none", spec.Completeness, spec.Caveats)
	}
	if spec.Targets == nil || len(spec.Targets.Zones) != 1 || spec.Targets.Zones[0] != game.ZoneAnte || spec.Targets.Min != 1 {
		t.Errorf("Darkpact's clause is %+v, want one required target in the ante", spec.Targets)
	}
}

// CR 601.2c, 601.2e: nothing is ever in the ante here (#5724), so
// "target card in the ante" has no legal target and the cast is refused,
// whatever card the caster names and with the mana to pay. Nothing moves
// and no mana is spent.
func TestDarkpactCannotBeCast(t *testing.T) {
	g, me, id, others := darkpactInHand(t)
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true}); err == nil {
		t.Fatal("Darkpact was cast with no target")
	}
	for _, o := range others {
		err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true, Targets: effectstest.CardRefs(o)})
		if !errors.Is(err, game.ErrIllegalTarget) {
			t.Fatalf("Darkpact targeting %v, a card that is not in the ante: %v, want ErrIllegalTarget", o, err)
		}
	}
	if !me.Hand.Contains(id) {
		t.Error("a refused cast moved Darkpact out of the hand")
	}
	if g.Stack.Size() != 0 {
		t.Errorf("the stack holds %d items after refused casts, want 0", g.Stack.Size())
	}
}

// The legal-move enumerator (the bot's move list) offers no cast of
// Darkpact, and the legal-target set the client would see is empty.
func TestDarkpactIsNeverOffered(t *testing.T) {
	g, me, id, _ := darkpactInHand(t)
	for _, m := range legal.EnumerateFor(g, me.ID) {
		if m.Type == legal.TypeCastSpell && m.Source == id {
			t.Fatalf("the enumerator offers a cast of Darkpact: %+v", m)
		}
	}
	lt := g.LegalTargetsFor(game.SourceChooser(me.ID), darkpactOracle)
	if lt == nil {
		t.Fatal("Darkpact has no structured clause")
	}
	if len(lt.Cards) != 0 || len(lt.Players) != 0 {
		t.Errorf("Darkpact's legal targets are %+v, want none", lt)
	}
}
