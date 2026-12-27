package aiseat_test

import (
	"testing"

	"github.com/google/uuid"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// agadeem_empty_cast_bot_test.go is #8685: Agadeem's Awakening // Agadeem,
// the Undercrypt with nothing in the graveyard to return. Before, the bot
// played the Swamp in hand and then cast Agadeem's Awakening for X=0 with
// no target (+0.60), spending the modal double-faced card that was its next
// land drop. The card now declares EmptyWhen "without_targets" (#8414).

const oracleAgadeemsAwakening = "562d71b9-1646-474e-9293-55da6947a758"

// agadeemMainPhase plays one precombat main of the bot's with two Swamps
// on the battlefield and a Swamp and Agadeem's Awakening in hand, and
// returns the moves it made and the MDFC's id.
func agadeemMainPhase(t *testing.T, pol aiseat.Policy) ([]heliodMove, uuid.UUID, uuid.UUID) {
	t.Helper()
	g := newSettledTable(t, 4317)
	advanceToStep(t, g, game.StepPrecombatMain)
	me := g.Seats[g.Turn.ActiveSeat]
	swamp, mdfc := uuid.New(), uuid.New()
	g.WithWriteLock(func() {
		g.Battlefield.Cards = nil
		for _, s := range g.Seats {
			s.Hand.Cards = nil
			s.Command.Cards = nil
			s.Graveyard.Cards = nil
		}
		for range 2 {
			g.Battlefield.PushTop(game.Card{InstanceID: uuid.New(), Name: "Swamp", TypeLine: "Basic Land — Swamp", Owner: me.ID, Controller: me.ID, KnownBy: map[uuid.UUID]bool{me.ID: true}})
		}
		me.Hand.PushTop(game.Card{InstanceID: swamp, Name: "Swamp", TypeLine: "Basic Land — Swamp", Owner: me.ID, Controller: me.ID, KnownBy: map[uuid.UUID]bool{me.ID: true}})
		c := game.Card{InstanceID: mdfc, OracleID: oracleAgadeemsAwakening, Layout: game.LayoutModalDFC, Owner: me.ID, Controller: me.ID, KnownBy: map[uuid.UUID]bool{me.ID: true},
			Faces: []game.Face{
				{Name: "Agadeem's Awakening", TypeLine: "Sorcery", ManaCost: "{X}{B}{B}{B}", Colors: []string{"B"}},
				{Name: "Agadeem, the Undercrypt", TypeLine: "Land"},
			}}
		c.SetFace(0)
		me.Hand.PushTop(c)
	})
	g.BumpLayerVersionForTest()
	return playHeliodMainPhase(t, g, me, pol), swamp, mdfc
}

func TestBotKeepsAgadeemsAwakeningWithNothingToReturn(t *testing.T) {
	cast := func(made []heliodMove, id uuid.UUID) bool {
		for _, m := range made {
			if m.move.Kind == legal.KindCast && m.move.Source == id {
				return true
			}
		}
		return false
	}
	off := heuristic.DefaultConfig()
	off.RefuseUntargetedEmptyCast = false
	made, _, mdfc := agadeemMainPhase(t, heuristic.NewWithConfig(off))
	if !cast(made, mdfc) {
		t.Fatalf("off: Agadeem's Awakening was not cast: the test shows nothing")
	}
	made, swamp, mdfc := agadeemMainPhase(t, heuristic.New())
	played := false
	for _, m := range made {
		if m.move.Kind == legal.KindLand && m.move.Source == swamp {
			played = true
		}
	}
	if !played {
		t.Errorf("the Swamp in hand was not played: %v", made)
	}
	if cast(made, mdfc) {
		t.Errorf("Agadeem's Awakening was cast with nothing to return, spending the card that is a land drop")
	}
}
