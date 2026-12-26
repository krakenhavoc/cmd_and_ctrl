package heuristic_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// own_steal_row_test.go is Config.StealRowOwnDeclined (#8570,
// own_steal.go): an activated "gain control of target creature" row aimed
// at a creature the bot already controls takes nothing.

const captivatingRow = "Tap five untapped Vampires you control: Gain control of target creature. It becomes a Vampire in addition to its other types."

// captivatingTable is seed 11710402's round 9 (data117, heads-up
// Planechase): the bot's own upkeep with Captivating Vampire, Edgar
// Markov and four more Vampires, against an opponent whose only creature
// is target when target belongs to seat 1.
func captivatingTable(t *testing.T, target protocol.CardView) (protocol.GameView, []legal.Move) {
	t.Helper()
	vamp := func(id, name string, p, tough int) protocol.CardView {
		return creature(id, 0, name, p, tough, func(c *protocol.CardView) { c.TypeLine = "Creature — Vampire" })
	}
	cv := vamp(cardID(1), "Captivating Vampire", 2, 2)
	cv.ActivatedAbilities = []protocol.ActivatedAbilityView{{Index: 0, Ref: "own:0", Label: captivatingRow}}
	edgar := vamp(cardID(2), "Edgar Markov", 4, 4)
	edgar.TypeLine = "Legendary Creature — Vampire Knight"
	bf := []protocol.CardView{cv, edgar,
		vamp(cardID(3), "Qarsi Revenant", 3, 3), vamp(cardID(4), "Vampire", 2, 2),
		vamp(cardID(5), "Bloodghast", 2, 1), vamp(cardID(6), "Creeping Bloodsucker", 1, 2)}
	if target.Controller != seatID(0).String() {
		bf = append(bf, target)
	}
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1)},
		withBattlefield(append(bf, manaLands(5, 0, 100)...)...),
		withTurn(9, 0, "upkeep"))
	move := legal.Move{
		Type: legal.TypeActivateAbility, Player: seatID(0), Kind: legal.KindActivate,
		Label: "Captivating Vampire: " + captivatingRow + " targeting " + target.Name, Source: uuid.MustParse(cv.InstanceID),
		Params: mustJSON(t, map[string]any{
			"source_card_id": cv.InstanceID, "ability_index": 0, "ref": "own:0",
			"targets": []map[string]string{cardTarget(target.InstanceID)},
			"tap_ids": []string{cardID(3), cardID(4), cardID(5), cardID(6), cv.InstanceID},
		}),
	}
	return v, []legal.Move{passMove(0), move}
}

// The miss: Captivating Vampire at its own Edgar Markov scored above passing.
func TestCaptivatingVampireDoesNotStealItsOwnCommander(t *testing.T) {
	edgar := creature(cardID(2), 0, "Edgar Markov", 4, 4)
	v, moves := captivatingTable(t, edgar)
	off := withConfig(func(c *heuristic.Config) { c.StealRowOwnDeclined = false })
	if got := valueOf(t, off, v, 1, moves...); got <= 0 {
		t.Fatalf("with StealRowOwnDeclined off the steal at its own Edgar Markov scored %.2f; the miss was a positive price, so the test shows nothing", got)
	}
	if got := valueOf(t, heuristic.New(), v, 1, moves...); got >= 0 {
		t.Errorf("Captivating Vampire at the bot's own Edgar Markov scored %.2f, want below passing", got)
	}
	if heuristic.BaselineConfig().StealRowOwnDeclined {
		t.Error("BaselineConfig must price the row as before")
	}
}

// The guard: the same row at an opponent's creature is still worth taking.
func TestCaptivatingVampireStillStealsAnOpponentsCreature(t *testing.T) {
	morska := creature(cardID(20), 1, "Morska, Undersea Sleuth", 4, 4)
	v, moves := captivatingTable(t, morska)
	if got := valueOf(t, heuristic.New(), v, 1, moves...); got <= 0 {
		t.Errorf("Captivating Vampire at the opponent's Morska scored %.2f, want a steal worth making", got)
	}
}
