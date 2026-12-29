package heuristic_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// goad_mode_test.go pins #9698 (bot273, seed 13581003 turn 5 at a
// Two-Headed Giant table): Ransom Note's goad bullet at the other team's
// Spawnbed Protector was priced +10.66, as the row's declared answer and
// draw, though the goad draws nothing and its attack can only come at the
// bot's team. Config.PriceChosenGoadMode.

const ransomNoteRow = "{2}, Sacrifice this artifact: Choose one — cloak the top card of your library; goad target creature; or draw a card."

func ransomNote(id string) protocol.CardView {
	return protocol.CardView{InstanceID: id, Name: "Ransom Note", TypeLine: "Artifact — Clue", ManaCost: "{1}",
		Owner: seatID(0).String(), Controller: seatID(0).String(),
		ActivatedAbilities: []protocol.ActivatedAbilityView{{
			Index: 0, Ref: "own:0", Label: ransomNoteRow, ManaCost: "{2}",
			Purpose: &protocol.PurposeView{Answers: &[]string{"value"}, Draws: 1},
			Modes: &protocol.ModeSpecView{Prompt: "Choose one —", Min: 1, Max: 1, Options: []protocol.ModeOptionView{
				{Label: "Cloak the top card of your library."},
				{Label: "Goad target creature.", TargetMode: "card"},
				{Label: "Draw a card."},
			}},
		}}}
}

// ransomNoteGoadAt is seat 0's first main with Ransom Note and two lands,
// a pass and the goad bullet at target.
func ransomNoteGoadAt(t *testing.T, seats []protocol.PlayerView, active int, target protocol.CardView) aiseat.Input {
	t.Helper()
	note := ransomNote(cardID(1))
	v := newView(seats, withBattlefield(note, target, land(cardID(700), 0), land(cardID(701), 0)), withTurn(5, active, "precombat_main"))
	v.Turn.PriorityHolder = 0
	goad := legal.Move{Type: legal.TypeActivateAbility, Player: seatID(0), Kind: legal.KindActivate,
		Label: "goad it", Source: uuid.MustParse(note.InstanceID), Cost: &legal.MoveCost{Mana: "{2}"},
		Params: mustJSON(t, map[string]any{
			"source_card_id": note.InstanceID, "ability_index": 0, "ref": "own:0", "modes": []int{1},
			"sacrifice_ids": []string{note.InstanceID},
			"targets":       []map[string]any{{"kind": "card", "id": target.InstanceID, "mode": 0}},
		})}
	return input(0, v, passMove(0), goad)
}

func noChosenGoadMode(c *heuristic.Config) { c.PriceChosenGoadMode = false }

// 2HG: the other team's 1/4 can only attack the bot's team, and nobody
// there holds it; the goad stops nothing for the bot.
func TestRansomNotesGoadAtTheOtherTeamIsPassedAt2HG(t *testing.T) {
	spawnbed := creature(cardID(3), 2, "Spawnbed Protector", 6, 8)
	in := ransomNoteGoadAt(t, teamSeats(30, 30), 0, spawnbed)
	on := rankValue(t, heuristic.New(), in, "goad it")
	off := rankValue(t, withConfig(noChosenGoadMode), in, "goad it")
	if on >= 0 || off <= 0 {
		t.Errorf("2HG, Ransom Note's goad at the other team's 6/8: %.2f with the switch, %.2f without; want below passing, and above it off", on, off)
	}
}

// Free-for-all: the goad bullet is priced as Laurine's goad row is, by
// goadPickValue, not as an answer plus a card.
func TestRansomNotesGoadIsPricedAsAGoadAtAFreeForAll(t *testing.T) {
	ogre := creature(cardID(3), 1, "Ogre", 7, 7)
	seats := []protocol.PlayerView{newSeat(0), newSeat(1), newSeat(2), newSeat(3)}
	note := rankValue(t, heuristic.New(), ransomNoteGoadAt(t, seats, 0, ogre), "goad it")
	laurine := rankValue(t, heuristic.New(), laurineGoadAt(t, seats, 0, "precombat_main", ogre), "goad it")
	off := rankValue(t, withConfig(noChosenGoadMode), ransomNoteGoadAt(t, seats, 0, ogre), "goad it")
	if note <= 0 || note >= off {
		t.Errorf("free-for-all, Ransom Note's goad at a 7/7: %.2f with the switch, %.2f without (Laurine's goad row %.2f); want above passing and below the answer-and-draw price", note, off, laurine)
	}
	t.Logf("Ransom Note goad %.2f (off %.2f), Laurine %.2f", note, off, laurine)
}
