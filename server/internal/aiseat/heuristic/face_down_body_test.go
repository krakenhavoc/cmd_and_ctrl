package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// face_down_body_test.go — #7916: a row that manifests under its
// controller declares the face-down 2/2 it puts down (Purpose.FaceDown).

const masteryLabel = "Mastery of the Unseen: {3}{W}: Manifest the top card of your library."

// masteryOfTheUnseen is the enchantment with its manifest row as the
// catalog declares it, faceDown 0 for the row as it was before #7916.
func masteryOfTheUnseen(id string, faceDown int) protocol.CardView {
	return enchantment(id, 0, "Mastery of the Unseen", "{1}{W}", func(c *protocol.CardView) {
		c.ActivatedAbilities = []protocol.ActivatedAbilityView{{Index: 0,
			Label: "{3}{W}: Manifest the top card of your library.", ManaCost: "{3}{W}",
			Purpose: &protocol.PurposeView{Answers: &[]string{"value"}, FaceDown: faceDown},
		}}
	})
}

func noFaceDownBodies() *heuristic.Policy {
	cfg := heuristic.DefaultConfig()
	cfg.PriceFaceDownBodies = false
	return heuristic.NewWithConfig(cfg)
}

// The logged window (data72, seed 7272102, seat 1, T7): the bot's own
// end step, four mana open, nothing else to spend it on. The manifest
// priced the flat +0.50 and the bot passed in all 59 of the game's
// offers; a 2/2 for spare mana is worth taking.
func TestMasteryOfTheUnseenManifestsWithSpareMana(t *testing.T) {
	board := append(plainsRow(4), masteryOfTheUnseen(cardID(1), 1))
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1, withLife(40)), newSeat(2, withLife(40))},
		withBattlefield(board...), withTurn(7, 0, "end"))
	moves := []legal.Move{passMove(0), activateMove(t, 0, cardID(1), masteryLabel, nil)}
	if got := chosen(t, heuristic.New(), v, moves...); got != masteryLabel {
		t.Errorf("chose %q, want the manifest", got)
	}
	if got := chosen(t, noFaceDownBodies(), v, moves...); got == masteryLabel {
		t.Errorf("with PriceFaceDownBodies off it chose the manifest: want the pass it made before #7916")
	}
	with, without := valueOf(t, heuristic.New(), v, 1, moves...), valueOf(t, noFaceDownBodies(), v, 1, moves...)
	if with <= without {
		t.Errorf("the manifest scored %.2f, %.2f with the switch off: want more", with, without)
	}
}

// With the switch off the declared row is priced exactly as the
// undeclared one was.
func TestFaceDownBodyOffKeepsTheFlatPrice(t *testing.T) {
	v := func(faceDown int) protocol.GameView {
		return newView([]protocol.PlayerView{newSeat(0), newSeat(1, withLife(40))},
			withBattlefield(append(plainsRow(4), masteryOfTheUnseen(cardID(1), faceDown))...), withTurn(7, 0, "end"))
	}
	moves := []legal.Move{passMove(0), activateMove(t, 0, cardID(1), masteryLabel, nil)}
	if off, before := valueOf(t, noFaceDownBodies(), v(1), 1, moves...), valueOf(t, heuristic.New(), v(0), 1, moves...); off != before {
		t.Errorf("declared with the switch off scored %.2f, undeclared %.2f: want the same", off, before)
	}
}

func noFaceDownEntries() *heuristic.Policy {
	cfg := heuristic.DefaultConfig()
	cfg.PriceFaceDownEntries = false
	return heuristic.NewWithConfig(cfg)
}

const scrollLabel = "Scroll of Fate: {T}: Manifest a card from your hand."

// scrollOfFate is the artifact with its row as the catalog declares it, or
// as it was before it declared the 2/2.
func scrollOfFate(id string, declared bool) protocol.CardView {
	p := &protocol.PurposeView{Answers: &[]string{"makes_blocker"}}
	if declared {
		p.FaceDown, p.FaceDownFromHand = 1, true
	}
	c := artifactCard(id, "Scroll of Fate", "{3}")
	c.ActivatedAbilities = []protocol.ActivatedAbilityView{{Index: 0, TapCost: true,
		Label: "{T}: Manifest a card from your hand.", Purpose: p}}
	return c
}

// Scroll of Fate is worth its 2/2 less the card it takes: taken for a land
// the bot has no use for, held when the hand is its best spell, and worth
// nothing with no card to take.
func TestScrollOfFatePaysForTheCardItTakes(t *testing.T) {
	dragon := creature(cardID(2), 0, "Dragon", 6, 6)
	dragon.ManaCost = "{4}{W}{W}"
	wrath := spell(cardID(3), 0, "Wrath", "{5}{W}{W}")
	spare := land(cardID(4), 0)
	price := func(pol *heuristic.Policy, declared bool, hand ...protocol.CardView) float64 {
		v := newView([]protocol.PlayerView{newSeat(0, withHand(hand...)), newSeat(1, withLife(40)), newSeat(2, withLife(40))},
			withBattlefield(append(plainsRow(9), scrollOfFate(cardID(1), declared))...), withTurn(9, 0, "end"))
		return valueOf(t, pol, v, 1, passMove(0), activateMove(t, 0, cardID(1), scrollLabel, nil))
	}
	on := heuristic.New()
	withLand, best, none := price(on, true, dragon, wrath, spare), price(on, true, wrath), price(on, true)
	t.Logf("spare land %.2f, best spell %.2f, empty hand %.2f", withLand, best, none)
	if withLand <= 1 {
		t.Errorf("with a spare land in hand the manifest scored %.2f, want it worth taking", withLand)
	}
	if best >= 0 {
		t.Errorf("with only the best spell in hand it scored %.2f, want below nothing", best)
	}
	if none != 0 {
		t.Errorf("with an empty hand it scored %.2f, want 0", none)
	}
	for _, hand := range [][]protocol.CardView{{dragon, wrath, spare}, {wrath}, nil} {
		if off, before := price(noFaceDownEntries(), true, hand...), price(on, false, hand...); off != before {
			t.Errorf("%d cards in hand: switch off scored %.2f, undeclared %.2f; want the same", len(hand), off, before)
		}
	}
}

// Veiled Ascension's upkeep cloak, Whisperwood Elemental's end-step
// manifest, a spell's manifest and an enters trigger's each add to the
// cast; with the switch off the cast is priced as if undeclared.
func TestDeclaredFaceDownBodiesPriceTheCast(t *testing.T) {
	const id = "00000000-0000-0000-0000-0000000000aa"
	rows := func(fires string) []protocol.AbilityRowView {
		return []protocol.AbilityRowView{firingRow(protocol.PurposeView{Fires: fires, FaceDown: 1})}
	}
	upkeep := engineCard(id, "Veiled Ascension", "{3}{W}")
	upkeep.AbilityRows = rows("your_upkeep")
	endStep := creature(id, 0, "Whisperwood Elemental", 4, 4)
	endStep.AbilityRows = rows("your_end_step")
	enters := creature(id, 0, "Temur War Shaman", 4, 5)
	enters.Purpose = &protocol.PurposeView{FaceDown: 1}
	two := &protocol.PurposeView{FaceDown: 2}
	for name, c := range map[string]protocol.CardView{
		"upkeep": upkeep, "end step": endStep, "enters": enters, "spell": sorcery(id, 0, "Hide in Plain Sight", "{3}{W}", two),
	} {
		t.Run(name, func(t *testing.T) {
			bare := c
			bare.Purpose, bare.AbilityRows = nil, nil
			for _, r := range c.AbilityRows {
				r.Purpose = nil
				bare.AbilityRows = append(bare.AbilityRows, r)
			}
			price := func(pol *heuristic.Policy, c protocol.CardView) float64 {
				v := newView([]protocol.PlayerView{newSeat(0, withHand(c)), newSeat(1, withLife(40))},
					withBattlefield(plainsRow(6)...), withTurn(6, 0, "precombat_main"))
				return valueOf(t, pol, v, 1, passMove(0), castMove(t, 0, id, "cast it"))
			}
			on, before := price(heuristic.New(), c), price(heuristic.New(), bare)
			t.Logf("declared %.2f, undeclared %.2f", on, before)
			if on < before+1 {
				t.Errorf("declared scored %.2f, undeclared %.2f; want the 2/2s counted", on, before)
			}
			if off := price(noFaceDownEntries(), c); off != before {
				t.Errorf("switch off scored %.2f, undeclared %.2f; want the same", off, before)
			}
		})
	}
}
