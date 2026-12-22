package heuristic_test

import (
	"testing"

	"github.com/google/uuid"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// next_spell_life_test.go — #6665: Marshland Bloodcaster's row, which
// lets the next spell be paid in life, and Kuldotha Forgemaster's tutor.

const bloodcasterLabel = "{1}{B}, {T}: Rather than pay the mana cost of the next spell you cast this turn, you may pay life equal to that spell's mana value."

// bloodcasterBoard is the bot's main phase with Marshland Bloodcaster,
// three lands and `hand`, at `life`.
func bloodcasterBoard(t *testing.T, life int, hand ...protocol.CardView) aiseat.Input {
	t.Helper()
	bc := creature(cardID(1), 0, "Marshland Bloodcaster", 3, 5, keywords("flying"))
	bc.ManaCost = "{4}{B}"
	bc.ActivatedAbilities = []protocol.ActivatedAbilityView{{Index: 0, Label: bloodcasterLabel, ManaCost: "{1}{B}", TapCost: true,
		Purpose: &protocol.PurposeView{Answers: &[]string{"value"}, NextSpellForLife: true}}}
	v := newView([]protocol.PlayerView{newSeat(0, withLife(life), withHand(hand...)), newSeat(1), newSeat(2), newSeat(3)},
		withBattlefield(append(forests(3, 40), bc)...), withTurn(6, 0, "postcombat_main"))
	v.Turn.PriorityHolder = 0
	return input(0, v, passMove(0), activateMove(t, 0, cardID(1), "Marshland Bloodcaster: "+bloodcasterLabel, nil))
}

func bigCreature() protocol.CardView {
	c := creature(cardID(5), 0, "Craterhoof Behemoth", 5, 5, keywords("haste"))
	c.ManaCost = "{5}{G}{G}{G}"
	return c
}

func TestMarshlandBloodcasterPaysLifeForWhatItCannotCast(t *testing.T) {
	in := bloodcasterBoard(t, 40, bigCreature())
	d := decide(t, heuristic.New(), in)
	t.Logf("8-drop in hand at 40 life: %.2f, chose %q (%s)", rankValue(t, heuristic.New(), in, in.Moves[1].Label), in.Moves[d.Index].Label, d.Reason)
	if d.Index != 1 {
		t.Errorf("chose %q (%s), want the Bloodcaster's row", in.Moves[d.Index].Label, d.Reason)
	}
	off := heuristic.DefaultConfig()
	off.PriceNextSpellLife = false
	if d := decide(t, heuristic.NewWithConfig(off), in); d.Index != 0 {
		t.Errorf("switch off: chose %q (%s), want a pass", in.Moves[d.Index].Label, d.Reason)
	}

	// A card the bot can pay for with the mana left needs no life.
	cheap := creature(cardID(5), 0, "Grizzly Bears", 2, 2)
	cheap.ManaCost = "{1}"
	if in := bloodcasterBoard(t, 40, cheap); decide(t, heuristic.New(), in).Index != 0 {
		t.Errorf("a one-drop in hand: activated, want a pass")
	}
	// Nothing in hand: nothing to pay life for.
	if in := bloodcasterBoard(t, 40); decide(t, heuristic.New(), in).Index != 0 {
		t.Errorf("empty hand: activated, want a pass")
	}
	// Eight life for the 8-drop at 10 is past the life floor.
	if in := bloodcasterBoard(t, 10, bigCreature()); decide(t, heuristic.New(), in).Index != 0 {
		t.Errorf("at 10 life: activated, want a pass")
	}
}

// Kuldotha Forgemaster declares its search onto the battlefield
// (`tutors: 1, tutors_onto_battlefield: 1`). Three spare Treasures buy
// it; three 4/4 artifact creatures do not.
func TestKuldothaForgemasterSacrificesSpareArtifacts(t *testing.T) {
	const label = "{T}, Sacrifice three artifacts: Search your library for an artifact card, put it onto the battlefield, then shuffle."
	board := func(bodies bool, tutors int) aiseat.Input {
		onto := tutors
		fm := creature(cardID(1), 0, "Kuldotha Forgemaster", 3, 5)
		fm.TypeLine = "Artifact Creature — Construct"
		fm.ManaCost = "{5}"
		fm.ActivatedAbilities = []protocol.ActivatedAbilityView{{Index: 0, Label: label, TapCost: true,
			Purpose: &protocol.PurposeView{Answers: &[]string{"value"}, Tutors: tutors, TutorsOntoBattlefield: onto}}}
		var arts []protocol.CardView
		for i := 2; i <= 4; i++ {
			if bodies {
				c := creature(cardID(i), 0, "Myr Enforcer", 4, 4)
				c.TypeLine = "Artifact Creature — Myr"
				c.ManaCost = "{7}"
				arts = append(arts, c)
			} else {
				arts = append(arts, treasure(cardID(i), 0))
			}
		}
		v := newView([]protocol.PlayerView{newSeat(0), newSeat(1), newSeat(2), newSeat(3)},
			withBattlefield(append(append(forests(5, 40), fm), arts...)...), withTurn(6, 0, "postcombat_main"))
		v.Turn.PriorityHolder = 0
		mv := legal.Move{Type: legal.TypeActivateAbility, Player: seatID(0), Kind: legal.KindActivate,
			Label: "Kuldotha Forgemaster: " + label, Source: uuid.MustParse(cardID(1)),
			Params: mustJSON(t, map[string]any{"source_card_id": cardID(1), "ability_index": 0,
				"sacrifice_ids": []string{cardID(2), cardID(3), cardID(4)}})}
		return input(0, v, passMove(0), mv)
	}
	if in := board(false, 1); decide(t, heuristic.New(), in).Index != 1 {
		t.Errorf("three Treasures: passed, want the search")
	}
	off := heuristic.DefaultConfig()
	off.PriceBattlefieldTutors = false
	if in := board(false, 1); decide(t, heuristic.NewWithConfig(off), in).Index != 0 {
		t.Errorf("switch off: searched, want a pass (a tutor to hand does not pay for a blocker and three Treasures)")
	}
	if in := board(false, 0); decide(t, heuristic.New(), in).Index != 0 {
		t.Errorf("undeclared: searched, want a pass (the row priced nothing before)")
	}
	if in := board(true, 1); decide(t, heuristic.New(), in).Index != 0 {
		t.Errorf("three 4/4 artifact creatures: searched, want a pass")
	}
}
