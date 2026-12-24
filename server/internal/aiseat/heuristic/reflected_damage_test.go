package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// #6610: after the blocks the seat is on 4 and its 6/6 blocker died, so
// the damage it dealt a Dinosaur goes at the player and not at the
// Dragon. At 20 life nothing finishes the seat, and the pick is the
// ordinary one.
func TestReflectedDamageFinishesTheSeat(t *testing.T) {
	raptors := creature(cardID(1), 0, "Wrathful Raptors", 5, 5, attacking(1), tapped())
	raptors.TypeLine = "Creature — Dinosaur"
	raptors.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "deals that much damage to any target that isn't a Dinosaur",
		Purpose: &protocol.PurposeView{ReflectsDamageOf: "dinosaur"}}}
	dragon := creature(cardID(20), 1, "Dragon", 7, 7)
	ch := protocol.PendingChoiceView{ID: "c1", Kind: "pick_target", Source: cardID(1), PickTarget: &protocol.LegalTargetsView{}}
	pick := func(kind, id string) legal.Move {
		return choiceMove(t, 0, "c1", "target", map[string]any{"target": map[string]string{"kind": kind, "id": id}})
	}
	moves := []legal.Move{pick("card", dragon.InstanceID), pick("player", seatID(1).String()), pick("player", seatID(0).String())}
	view := func(life int) protocol.GameView {
		s := newSeat(1, withLife(life))
		dead := creature(cardID(30), 1, "Wurm", 6, 6)
		s.Graveyard = protocol.ZoneView{Kind: "graveyard", Count: 1, Cards: []protocol.CardView{dead}}
		return newView([]protocol.PlayerView{newSeat(0), s}, withBattlefield(raptors, dragon), withTurn(9, 0, "combat_damage"), withChoice(ch))
	}
	cfg := heuristic.DefaultConfig()
	cfg.ReflectedDamageKills = false
	if i, why := decideOn(t, heuristic.New(), view(4), moves...); i != 1 {
		t.Errorf("at 4 life picked %d (%s), want the player", i, why)
	}
	if i, why := decideOn(t, heuristic.NewWithConfig(cfg), view(4), moves...); i == 1 {
		t.Errorf("switch off: picked the player (%s); the switch is not what aims it", why)
	}
	want, _ := decideOn(t, heuristic.NewWithConfig(cfg), view(20), moves...)
	if i, why := decideOn(t, heuristic.New(), view(20), moves...); i != want {
		t.Errorf("at 20 life picked %d (%s), want the ordinary pick %d", i, why, want)
	}
}
