package protocol

import (
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// #8353: Little Girl costs half a mana, which C2 has none of. The card in
// hand says so, and says it as cant_cast too, because CastSpell refuses it.
func TestAnOutOfScopeCardSaysWhyInHand(t *testing.T) {
	g := buildActiveGame(t)
	me := g.Seats[0]
	girl, lotus, bear := uuid.New(), uuid.New(), uuid.New()
	g.WithWriteLock(func() {
		for _, c := range []game.Card{
			{InstanceID: girl, Name: "Little Girl", TypeLine: "Creature — Human Child", ManaCost: "{HW}", OracleID: "b0d1c34c-30f1-4c07-9527-38b49231eb9f"},
			{InstanceID: lotus, Name: "Mox Lotus", TypeLine: "Artifact", ManaCost: "{15}", OracleID: "6b3d54a0-278a-4785-a508-8ed928425356"},
			{InstanceID: bear, Name: "Bear", TypeLine: "Creature — Bear", ManaCost: "{1}{G}"},
		} {
			c.Owner, c.Controller, c.KnownBy = me.ID, me.ID, map[uuid.UUID]bool{me.ID: true}
			me.Hand.PushTop(c)
		}
	})
	view := ViewOfGameFor(g, me.ID.String())
	for _, c := range []struct {
		id        uuid.UUID
		note, why bool
	}{{girl, true, true}, {lotus, true, false}, {bear, false, false}} {
		v := handCardIn(t, view, me.ID.String(), c.id.String())
		if (v.OutOfScope != "") != c.note || (v.CantCast != "") != c.why {
			t.Errorf("%s: out_of_scope %q, cant_cast %q", v.Name, v.OutOfScope, v.CantCast)
		}
		if c.why && v.CantCast != v.OutOfScope {
			t.Errorf("%s gives two different reasons: %q and %q", v.Name, v.CantCast, v.OutOfScope)
		}
	}
	advanceTo(t, g, game.StepPrecombatMain)
	if err := g.CastSpell(me.ID, girl, game.CastSpellParams{}); !errors.Is(err, game.ErrUnparseableCost) {
		t.Errorf("casting Little Girl = %v, want ErrUnparseableCost", err)
	}
}

func TestAFaceDownOutOfScopeCardKeepsItsSecret(t *testing.T) {
	c := game.Card{InstanceID: uuid.New(), Name: "Little Girl", OracleID: "b0d1c34c-30f1-4c07-9527-38b49231eb9f", FaceDown: true}
	if v := viewOfCard(c); v.OutOfScope != "" {
		t.Errorf("out_of_scope = %q on a face-down card", v.OutOfScope)
	}
}
