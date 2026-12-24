package heuristic_test

import (
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// face_up_tapper_test.go pins #7644's Config.PriceFaceUpTapper: a creature
// that turns a face-down attacker up for {T} stays home for it, and does it
// once blocks are declared.

const (
	kaustLabel   = "{T}: Turn target face-down attacking creature you control face up."
	skirkLabel   = "{T}: Turn target face-down creature you control face up. At the beginning of the next end step, sacrifice it."
	ixidorLabel  = "{2}{U}: Turn target face-down creature face up."
	kaustAttacks = "with Kaust"
)

func faceUpTapperOff(c *heuristic.Config) { c.PriceFaceUpTapper = false }

func faceUpTapper(label string, opts ...cardOpt) protocol.CardView {
	k := creature(cardID(1), 0, "Kaust", 2, 2, opts...)
	k.ActivatedAbilities = []protocol.ActivatedAbilityView{{
		Label: label, TapCost: strings.HasPrefix(label, "{T}"), TargetMode: "creature",
		LegalTargets: &protocol.LegalTargetsView{Min: 1, Max: 1, Cards: []string{cardID(2)}},
	}}
	return k
}

// morph is a face-down 2/2 of the bot's with a {3}{G} creature underneath.
func morph(opts ...cardOpt) protocol.CardView {
	m := creature(cardID(2), 0, "Morph", 2, 2, opts...)
	m.TypeLine, m.ManaCost = "Creature", "{3}{G}"
	m.FaceDown, m.FaceVisible = true, true
	m.SpecialActions = []protocol.SpecialActionView{{Kind: "turn_face_up", Label: "Turn face up {3}{G}{G}", Cost: "{3}{G}{G}", Available: true, Route: "morph"}}
	return m
}

func faceUpBoard(step string, seat1 []seatOpt, cards ...protocol.CardView) protocol.GameView {
	return newView([]protocol.PlayerView{newSeat(0), newSeat(1, seat1...), newSeat(2)},
		withBattlefield(cards...), withTurn(4, 0, step))
}

func tapTurnUpMove(t *testing.T) legal.Move {
	t.Helper()
	return legal.Move{
		Type: legal.TypeActivateAbility, Player: seatID(0), Kind: legal.KindActivate,
		Label: "Turn it up", Source: uuid.MustParse(cardID(1)),
		Params: mustJSON(t, map[string]any{"source_card_id": cardID(1), "ability_index": 0, "targets": []any{cardTarget(cardID(2))}}),
	}
}

func namedAttack(t *testing.T, id, name string, seat int) legal.Move {
	t.Helper()
	m := attackMove(t, 0, id, seat)
	m.Label = "Attack with " + name
	return m
}

func wantFaceUp(t *testing.T, in aiseat.Input, on, off string) {
	t.Helper()
	d := decideWith(t, in, nil)
	if got := chose(t, in, d); !strings.Contains(got, on) {
		t.Errorf("switch on: decided %q (%s); want %q", got, d.Reason, on)
	}
	d = decideWith(t, in, faceUpTapperOff)
	if got := chose(t, in, d); !strings.Contains(got, off) {
		t.Errorf("switch off: decided %q (%s); want %q", got, d.Reason, off)
	}
}

func TestTheFaceDownCreatureAttacksAndItsTapperStaysHome(t *testing.T) {
	v := faceUpBoard("declare_attackers", nil, faceUpTapper(kaustLabel), morph())
	wantFaceUp(t, input(0, v, passMove(0), namedAttack(t, cardID(1), "Kaust", 1), namedAttack(t, cardID(2), "Morph", 1)),
		"with Morph", kaustAttacks)
}

// Once the morph attacks, Kaust neither follows it nor turns it up before
// blocks; after them he does, whether or not it is blocked.
func TestTheTapperWaitsForBlocksThenTurnsTheAttackerUp(t *testing.T) {
	v := faceUpBoard("declare_attackers", nil, faceUpTapper(kaustLabel), morph(tapped(), attacking(1)))
	wantFaceUp(t, input(0, v, passMove(0), namedAttack(t, cardID(1), "Kaust", 1), tapTurnUpMove(t)), "Pass", kaustAttacks)

	v = faceUpBoard("declare_blockers", nil, faceUpTapper(kaustLabel), morph(tapped(), attacking(1)))
	wantFaceUp(t, input(0, v, passMove(0), tapTurnUpMove(t)), "Turn it up", "Pass")

	v = faceUpBoard("declare_blockers", nil, faceUpTapper(kaustLabel), morph(tapped(), attacking(1)),
		creature(cardID(900), 1, "Bear", 2, 2, blocking(cardID(2))))
	wantFaceUp(t, input(0, v, passMove(0), tapTurnUpMove(t)), "Turn it up", "Pass")
}

// A land under the morph (Zoetic Cavern) would leave combat, and a
// manifested instant can't be turned up.
func TestTheTapperIsNotSpentOnAFaceThatIsNoCreature(t *testing.T) {
	land := morph(tapped(), attacking(1))
	land.ManaCost = ""
	instant := morph(tapped(), attacking(1))
	instant.SpecialActions = nil
	for name, c := range map[string]protocol.CardView{"land": land, "instant": instant} {
		t.Run(name, func(t *testing.T) {
			v := faceUpBoard("declare_blockers", nil, faceUpTapper(kaustLabel), c)
			wantFaceUp(t, input(0, v, passMove(0), tapTurnUpMove(t)), "Pass", "Pass")
		})
	}
}

// With nothing for the row to turn up, Kaust attacks as before.
func TestTheTapperAttacksWithNoFaceDownAttackerToTurnUp(t *testing.T) {
	bear := creature(cardID(2), 0, "Bear", 2, 2, tapped())
	wall := creature(cardID(900), 1, "Wall", 4, 4)
	for _, tc := range []struct {
		name  string
		other protocol.CardView
		moves []legal.Move
		extra []protocol.CardView
	}{
		{"none", bear, nil, nil},
		{"summoning sick", morph(sick()), nil, nil},
		{"tapped", morph(tapped()), nil, nil},
		// Seat 1's 4/4 eats the morph; Kaust attacks the open seat 2.
		{"blocked at a loss", morph(), []legal.Move{namedAttack(t, cardID(2), "Morph", 1)}, []protocol.CardView{wall}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			v := faceUpBoard("declare_attackers", nil, append([]protocol.CardView{faceUpTapper(kaustLabel), tc.other}, tc.extra...)...)
			moves := append([]legal.Move{passMove(0), namedAttack(t, cardID(1), "Kaust", 2)}, tc.moves...)
			wantFaceUp(t, input(0, v, moves...), kaustAttacks, kaustAttacks)
		})
	}
}

// A tapped or summoning-sick Kaust can't pay {T}: the morph's attack is
// worth what it was.
func TestATapperThatCannotTapAddsNothingToTheAttack(t *testing.T) {
	for name, opt := range map[string]cardOpt{"tapped": tapped(), "summoning sick": sick()} {
		t.Run(name, func(t *testing.T) {
			v := faceUpBoard("declare_attackers", nil, faceUpTapper(kaustLabel, opt), morph())
			in := input(0, v, passMove(0), namedAttack(t, cardID(2), "Morph", 1))
			on, off := decideWith(t, in, nil), decideWith(t, in, faceUpTapperOff)
			if on.Index != off.Index || on.Reason != off.Reason {
				t.Errorf("on: %q, off: %q; want the same attack at the same price", on.Reason, off.Reason)
			}
		})
	}
}

// Their 4 power is seat 1's last 4 life: Kaust goes too, first or second.
func TestALethalSwingStillTakesTheTapper(t *testing.T) {
	life := []seatOpt{withLife(4)}
	v := faceUpBoard("declare_attackers", life, faceUpTapper(kaustLabel), morph(tapped(), attacking(1)))
	wantFaceUp(t, input(0, v, passMove(0), namedAttack(t, cardID(1), "Kaust", 1), tapTurnUpMove(t)), kaustAttacks, kaustAttacks)

	v = faceUpBoard("declare_attackers", life, faceUpTapper(kaustLabel, tapped(), attacking(1)), morph())
	wantFaceUp(t, input(0, v, passMove(0), namedAttack(t, cardID(2), "Morph", 1)), "with Morph", "with Morph")
}

// Skirk Alarmist's row sacrifices the creature, and Ixidor's costs mana:
// neither is this trade, so both decide as before, in either window.
func TestOtherTurnUpRowsKeepTheirPrice(t *testing.T) {
	for _, label := range []string{skirkLabel, ixidorLabel} {
		for _, step := range []string{"declare_attackers", "declare_blockers"} {
			v := faceUpBoard(step, nil, faceUpTapper(label), morph(tapped(), attacking(1)))
			moves := []legal.Move{passMove(0), tapTurnUpMove(t)}
			if step == "declare_attackers" {
				moves = append(moves, namedAttack(t, cardID(1), "Kaust", 1))
			}
			in := input(0, v, moves...)
			on, off := decideWith(t, in, nil), decideWith(t, in, faceUpTapperOff)
			if on.Index != off.Index || on.Reason != off.Reason {
				t.Errorf("%s at %s: on %q, off %q; want no change", label, step, on.Reason, off.Reason)
			}
		}
	}
}

func TestPriceFaceUpTapperIsOnOnlyInDefaultConfig(t *testing.T) {
	if !heuristic.DefaultConfig().PriceFaceUpTapper {
		t.Error("DefaultConfig: PriceFaceUpTapper off")
	}
	if heuristic.BaselineConfig().PriceFaceUpTapper {
		t.Error("BaselineConfig: PriceFaceUpTapper on")
	}
}
