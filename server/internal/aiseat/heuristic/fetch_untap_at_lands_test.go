package heuristic_test

import (
	"testing"

	"github.com/google/uuid"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// fetch_untap_at_lands_test.go — #8482: Fabled Passage's land untaps once
// it is the fourth, so with three other lands it is mana this turn.

const passageLabel = "{T}, Sacrifice this land: Search your library for a basic land card, put it onto the battlefield tapped, then shuffle. Then if you control four or more lands, untap that land."

// fabledPassage is the catalog row's view: Lands 1, its land untapped at
// four lands.
func fabledPassage(id string) protocol.CardView {
	c := land(id, 0)
	c.Name, c.TypeLine, c.ManaAbilities = "Fabled Passage", "Land", nil
	pv := &protocol.PurposeView{Lands: 1, LandsUntappedAtLands: 4, Answers: &[]string{"value"}}
	c.ActivatedAbilities = []protocol.ActivatedAbilityView{{
		Index: 0, Ref: "own:0", Label: passageLabel, SacrificeSelf: true, TapCost: true, Purpose: pv,
	}}
	c.AbilityRows = []protocol.AbilityRowView{{Kind: "activated", Label: passageLabel, Purpose: pv}}
	return c
}

func passageMove(t *testing.T, src string) legal.Move {
	return legal.Move{
		Type: legal.TypeActivateAbility, Player: seatID(0), Kind: legal.KindActivate,
		Label: "Fabled Passage: " + passageLabel, Source: uuid.MustParse(src),
		Params: mustJSON(t, map[string]any{"source_card_id": src, "ability_index": 0}),
	}
}

// passageBoard is bot180's seed 1800005, round 7, seat 3: `others` tapped
// lands, an untapped Treasure and Fabled Passage, and Night's Whisper
// ({1}{B}) in hand, one mana short. The land drop is used.
func passageBoard(t *testing.T, others int) aiseat.Input {
	t.Helper()
	passage := fabledPassage(cardID(1))
	treasure := land(cardID(2), 0)
	treasure.Name, treasure.TypeLine = "Treasure", "Token Artifact — Treasure"
	treasure.ManaAbilities[0].Produced = "{W|U|B|R|G}"
	bf := []protocol.CardView{passage, treasure}
	for _, l := range manaLands(others, 0, 100) {
		l.Tapped = true
		bf = append(bf, l)
	}
	whisper := spell(cardID(20), 0, "Night's Whisper", "{1}{B}")
	whisper.TypeLine = "Sorcery"
	whisper.AbilityRows = []protocol.AbilityRowView{{Kind: "spell", Label: "You draw two cards and you lose 2 life.",
		Purpose: &protocol.PurposeView{Draws: 2}}}
	v := newView(
		[]protocol.PlayerView{
			newSeat(0, withHand(whisper), landPlayed(1)),
			newSeat(1, withHandCount(4)), newSeat(2, withHandCount(4)), newSeat(3, withHandCount(4)),
		},
		withBattlefield(bf...),
		withTurn(25, 0, "precombat_main"),
	)
	return input(0, v, passMove(0), passageMove(t, passage.InstanceID))
}

func TestPassageIsCrackedWhenItsUntappedLandPaysACard8482(t *testing.T) {
	in := passageBoard(t, 8)
	off := withConfig(func(c *heuristic.Config) { c.FetchUntapAtLands = false })
	if d := decide(t, off, in); in.Moves[d.Index].Kind != legal.KindPass {
		t.Fatalf("back-out chose %q (%s); want it to reproduce the hold for a later window", chose(t, in, d), d.Reason)
	}
	d := decide(t, heuristic.New(), in)
	if in.Moves[d.Index].Kind != legal.KindActivate {
		t.Errorf("chose %q (%s); want Fabled Passage cracked, its Swamp untaps and pays Night's Whisper", chose(t, in, d), d.Reason)
	}
}

// Three other lands are enough: the found land is the fourth.
func TestPassageCountsTheLandItFinds8482(t *testing.T) {
	in := passageBoard(t, 3)
	if d := decide(t, heuristic.New(), in); in.Moves[d.Index].Kind != legal.KindActivate {
		t.Errorf("chose %q (%s); want the Passage cracked with three other lands", chose(t, in, d), d.Reason)
	}
}

// With two other lands the found land is only the third and stays tapped,
// so the Passage still waits for the end step before the bot's turn.
func TestPassageWaitsBelowFourLands8482(t *testing.T) {
	in := passageBoard(t, 2)
	if d := decide(t, heuristic.New(), in); in.Moves[d.Index].Kind != legal.KindPass {
		t.Errorf("chose %q (%s); want the Passage held, its land would enter tapped", chose(t, in, d), d.Reason)
	}
}

// #6903's fetch before the casts: five untapped Mountains and the Passage,
// a 3/3 on offer and a six-drop in hand. Cracked first, the Passage's land
// is the sixth mana.
func TestPassageIsCrackedBeforeTheCasts8482(t *testing.T) {
	passage := fabledPassage(cardID(1))
	giant := creature(cardID(20), 0, "Hill Giant", 3, 3)
	giant.TypeLine, giant.ManaCost = "Creature — Giant", "{2}{R}"
	v := newView(
		[]protocol.PlayerView{
			newSeat(0, withHand(giant, sixDrop()), landPlayed(1)),
			newSeat(1, withHandCount(4)), newSeat(2, withHandCount(4)), newSeat(3, withHandCount(4)),
		},
		withBattlefield(append([]protocol.CardView{passage}, manaLands(5, 0, 100)...)...),
		withTurn(9, 0, "precombat_main"),
	)
	in := input(0, v, passMove(0), castMove(t, 0, giant.InstanceID, "Cast Hill Giant"), passageMove(t, passage.InstanceID))
	off := withConfig(func(c *heuristic.Config) { c.FetchUntapAtLands = false })
	if got := chose(t, in, decide(t, off, in)); got != "Cast Hill Giant" {
		t.Fatalf("back-out chose %q; want it to reproduce the cast before the Passage", got)
	}
	if d := decide(t, heuristic.New(), in); in.Moves[d.Index].Kind != legal.KindActivate {
		t.Errorf("chose %q (%s); want the Passage cracked before the cast", chose(t, in, d), d.Reason)
	}
}
