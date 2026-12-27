package game

import (
	"testing"

	"github.com/google/uuid"
)

// autotap_held_signature_test.go — tap67 (#8600). The held-card judge
// leaves out a signature spell its caster can't cast: no Oathbreaker of
// theirs on the battlefield, and the payment isn't for the Oathbreaker.

// sigBoard is an Oathbreaker table at seat 0's main phase: the Oathbreaker
// at `obCost` (on the battlefield when `obOut`), a {U} signature spell in
// the command zone, a {R} instant and a {1} sorcery in hand, and `order`
// on the battlefield. It returns the sorcery's id, the Oathbreaker's and
// each land's by name.
func sigBoard(t *testing.T, obCost string, obOut bool, order []string) (*Game, *Player, uuid.UUID, uuid.UUID, map[string]uuid.UUID) {
	t.Helper()
	g := newOathbreakerTable(t)
	p := g.Seats[0]
	ob, sig := commandCards(t, p)
	for i := range p.Command.Cards {
		switch p.Command.Cards[i].InstanceID {
		case sig.InstanceID:
			p.Command.Cards[i].ManaCost = "{U}"
		case ob.InstanceID:
			p.Command.Cards[i].ManaCost = obCost
		}
	}
	if obOut {
		for i := range p.Command.Cards {
			if p.Command.Cards[i].InstanceID == ob.InstanceID {
				c := p.Command.Cards[i]
				p.Command.Cards = append(p.Command.Cards[:i], p.Command.Cards[i+1:]...)
				c.Controller = p.ID
				g.Battlefield.PushTop(c)
				break
			}
		}
	}
	held := NewCard("Held Instant", p.ID)
	held.TypeLine, held.ManaCost = "Instant", "{R}"
	cast := NewCard("Probe Sorcery", p.ID)
	cast.TypeLine, cast.ManaCost = "Sorcery", "{1}"
	p.Hand.Cards = []Card{held, cast}
	lands := map[string]uuid.UUID{}
	for _, n := range order {
		lands[n] = pushBattlefieldForTest(g, p.ID, n, "Basic Land — "+n, "")
	}
	return g, p, cast.InstanceID, ob.InstanceID, lands
}

// The repro: with the Oathbreaker in the command zone (its {5} out of
// reach), the {1} is paid with the Island in both orders, and the
// Mountain stays for the {R} instant.
func TestAutoTapKeepsNothingForASignatureSpellWithNoOathbreakerOut(t *testing.T) {
	for _, order := range [][]string{{"Mountain", "Island"}, {"Island", "Mountain"}} {
		g, p, cast, _, lands := sigBoard(t, "{5}", false, order)
		if err := g.CastSpell(p.ID, cast, CastSpellParams{Strict: true, AutoTap: true}); err != nil {
			t.Fatalf("%v: %v", order, err)
		}
		if !tappedForTest(g, lands["Island"]) || tappedForTest(g, lands["Mountain"]) {
			t.Errorf("board %v: want the Island tapped and the Mountain left for the {R} instant", order)
		}
	}
}

// Casting the Oathbreaker itself ({1}): the signature spell can be cast
// once it resolves, so its {U} is kept, in both orders. Only the
// signature spell is held here.
func TestAutoTapKeepsTheSignatureSpellWhenCastingTheOathbreaker(t *testing.T) {
	for _, order := range [][]string{{"Island", "Mountain"}, {"Mountain", "Island"}} {
		g, p, _, ob, lands := sigBoard(t, "{1}", false, order)
		p.Hand.Cards = nil
		if err := g.CastSpell(p.ID, ob, CastSpellParams{Strict: true, AutoTap: true, FromZone: string(ZoneCommand)}); err != nil {
			t.Fatalf("%v: %v", order, err)
		}
		if tappedForTest(g, lands["Island"]) || !tappedForTest(g, lands["Mountain"]) {
			t.Errorf("board %v: want the Mountain tapped and the Island kept for the signature spell", order)
		}
	}
}

// With the Oathbreaker out, the signature spell is a held card like any
// other.
func TestHeldJudgeWeighsTheSignatureSpellWithTheOathbreakerOut(t *testing.T) {
	for _, obOut := range []bool{false, true} {
		g, p, cast, _, _ := sigBoard(t, "{5}", obOut, []string{"Island", "Mountain"})
		sig := false
		g.WithWriteLock(func() {
			for _, h := range heldCardsFor(g, p.ID, cast) {
				for _, c := range p.Command.Cards {
					if c.InstanceID == h.card && c.SignatureSpell() {
						sig = true
					}
				}
			}
		})
		if sig != obOut {
			t.Errorf("Oathbreaker on the battlefield %v: signature spell held %v, want %v", obOut, sig, obOut)
		}
	}
}
