package game

import (
	"testing"

	"github.com/google/uuid"
)

// autotap_hand_needs_signature_test.go — tap72 (#8677). A signature spell
// its caster can't cast (no Oathbreaker of theirs out) must change
// nothing about a payment: the generic recruit's colour hold
// (handNeedsFor) left it in after tap67's #8600 took it out of the held
// judge, and kept a source of its colour back.

// tappedNamesAfterCast casts the {cast} sorcery on sigBoard with `held`
// beside it in hand ("" for none) and `board` on the battlefield, with
// the locked {U} signature spell in the command zone when `withSig`, and
// returns the names tapped, in board order.
func tappedNamesAfterCast(t *testing.T, board []string, held, cast string, withSig bool) string {
	t.Helper()
	g, p, castID, _, _ := sigBoard(t, "{5}", false, nil)
	if !withSig {
		var keep []Card
		for _, c := range p.Command.Cards {
			if !c.SignatureSpell() {
				keep = append(keep, c)
			}
		}
		p.Command.Cards = keep
	}
	p.Hand.Cards[0].ManaCost, p.Hand.Cards[1].ManaCost = held, cast
	if held == "" {
		p.Hand.Cards = p.Hand.Cards[1:]
	}
	for _, n := range board {
		if n == "Mind Stone" {
			pushBattlefieldForTest(g, p.ID, n, "Artifact", testKeepMindStone)
		} else {
			pushBattlefieldForTest(g, p.ID, n, "Basic Land — "+n, "")
		}
	}
	if err := g.CastSpell(p.ID, castID, CastSpellParams{Strict: true, AutoTap: true}); err != nil {
		return "err: " + err.Error()
	}
	out := ""
	g.WithWriteLock(func() {
		for _, c := range g.Battlefield.Cards {
			if c.Tapped {
				out += c.Name + ";"
			}
		}
	})
	return out
}

// Each of these tapped differently on develop ad95f922e once the locked
// signature spell was in the command zone.
func TestAutoTapIgnoresASignatureSpellWithNoOathbreakerOut(t *testing.T) {
	for _, tc := range []struct {
		board      []string
		held, cast string
	}{
		{[]string{"Island", "Mountain"}, "", "{1}"},
		{[]string{"Island", "Mountain"}, "{B}", "{1}"},
		{[]string{"Island", "Island", "Mountain"}, "", "{2}"},
		{[]string{"Mountain", "Island", "Swamp"}, "{R}", "{1}"},
		{[]string{"Mountain", "Island", "Swamp"}, "", "{2}"},
		{[]string{"Mountain", "Island", "Swamp"}, "{1}{R}", "{1}"},
		{[]string{"Island", "Mind Stone", "Mountain"}, "", "{1}"},
		{[]string{"Island", "Mind Stone", "Mountain"}, "{B}", "{1}"},
	} {
		without := tappedNamesAfterCast(t, tc.board, tc.held, tc.cast, false)
		with := tappedNamesAfterCast(t, tc.board, tc.held, tc.cast, true)
		if without != with {
			t.Errorf("board %v, held %q, cast %s: taps [%s] without the signature spell, [%s] with it locked", tc.board, tc.held, tc.cast, without, with)
		}
	}
}

// A partner deck (#8561): with Will out and Rowan home, Bolt (Rowan's
// spell) is locked, so the {1} taps the same land with Bolt in the
// command zone as with it gone. On develop ad95f922e a locked Bolt kept
// the Mountain back.
func TestAutoTapIgnoresALockedPartnerSignatureSpell(t *testing.T) {
	for _, order := range [][]string{{"Mountain", "Island"}, {"Island", "Mountain"}} {
		tapped := func(withBolt bool) (mountain, island bool) {
			hand := []Card{heldTestCard("Probe Sorcery", "Sorcery", "{1}", uuid.Nil)}
			g, p, ids, lands := partnerSigBoard(t, "{1}", "{5}", true, hand, order)
			p.Hand.Cards[0].Owner, p.Hand.Cards[0].Controller = p.ID, p.ID
			if !withBolt {
				var keep []Card
				for _, c := range p.Command.Cards {
					if c.Name != "Lightning Bolt" {
						keep = append(keep, c)
					}
				}
				p.Command.Cards = keep
			}
			if err := g.CastSpell(p.ID, ids["Probe Sorcery"], CastSpellParams{Strict: true, AutoTap: true}); err != nil {
				t.Fatalf("%v: %v", order, err)
			}
			return tappedForTest(g, lands["Mountain"]), tappedForTest(g, lands["Island"])
		}
		m0, i0 := tapped(false)
		m1, i1 := tapped(true)
		if m0 != m1 || i0 != i1 {
			t.Errorf("board %v: Mountain/Island tapped %v/%v without Bolt, %v/%v with Bolt locked", order, m0, i0, m1, i1)
		}
		if !m0 {
			t.Errorf("board %v: want the Mountain to pay and the Island kept for Brainstorm, Will's spell", order)
		}
	}
}
