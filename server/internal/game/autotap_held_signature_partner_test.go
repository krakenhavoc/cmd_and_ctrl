package game

import (
	"testing"

	"github.com/google/uuid"
)

// autotap_held_signature_partner_test.go — tap72. The held-card judge at
// an Oathbreaker table with partner Oathbreakers (#8561): each signature
// spell is weighed only while its own Oathbreaker is on the battlefield,
// or while the payment is for that Oathbreaker; and each command-zone
// card is priced at its own tax.

// partnerSigBoard is newPartnerOathbreakerTable at seat 0's main phase:
// Will ({U} walker, Brainstorm's) and Rowan ({R} walker, Bolt's) at
// `willCost` and `rowanCost`, Will on the battlefield when `willOut`,
// Brainstorm at {U} and Bolt at {R}, `hand` in hand, and `order` on the
// battlefield. It returns the cards by name and each land's id by name.
func partnerSigBoard(t *testing.T, willCost, rowanCost string, willOut bool, hand []Card, order []string) (*Game, *Player, map[string]uuid.UUID, map[string]uuid.UUID) {
	t.Helper()
	g := newPartnerOathbreakerTable(t)
	p := g.Seats[0]
	ids := map[string]uuid.UUID{}
	for i := range p.Command.Cards {
		c := &p.Command.Cards[i]
		ids[c.Name] = c.InstanceID
		switch c.Name {
		case "Will Kenrith":
			c.ManaCost = willCost
		case "Rowan Kenrith":
			c.ManaCost = rowanCost
		case "Brainstorm":
			c.ManaCost = "{U}"
		case "Lightning Bolt":
			c.ManaCost = "{R}"
		}
	}
	if willOut {
		for i := range p.Command.Cards {
			if p.Command.Cards[i].Name == "Will Kenrith" {
				c := p.Command.Cards[i]
				p.Command.Cards = append(p.Command.Cards[:i], p.Command.Cards[i+1:]...)
				c.Controller = p.ID
				g.Battlefield.PushTop(c)
				break
			}
		}
	}
	for _, c := range hand {
		ids[c.Name] = c.InstanceID
	}
	p.Hand.Cards = hand
	lands := map[string]uuid.UUID{}
	for _, n := range order {
		lands[n] = pushBattlefieldForTest(g, p.ID, n, "Basic Land — "+n, "")
	}
	return g, p, ids, lands
}

func heldTestCard(name, typeLine, cost string, owner uuid.UUID) Card {
	c := NewCard(name, owner)
	c.TypeLine, c.ManaCost = typeLine, cost
	return c
}

// Will is out and Rowan is in the command zone at an unpayable {5}, so
// Bolt (Rowan's spell) can't be cast: paying a {1} keeps the Forest for
// the {G} instant, not the Mountain for Bolt, in both board orders.
func TestAutoTapKeepsNothingForAPartnersSignatureSpellWhoseOathbreakerIsHome(t *testing.T) {
	for _, order := range [][]string{{"Forest", "Mountain"}, {"Mountain", "Forest"}} {
		hand := []Card{
			heldTestCard("Held Growth", "Instant", "{G}", uuid.Nil),
			heldTestCard("Probe Sorcery", "Sorcery", "{1}", uuid.Nil),
		}
		g, p, ids, lands := partnerSigBoard(t, "{1}", "{5}", true, hand, order)
		for i := range p.Hand.Cards {
			p.Hand.Cards[i].Owner, p.Hand.Cards[i].Controller = p.ID, p.ID
		}
		if err := g.CastSpell(p.ID, ids["Probe Sorcery"], CastSpellParams{Strict: true, AutoTap: true}); err != nil {
			t.Fatalf("%v: %v", order, err)
		}
		if !tappedForTest(g, lands["Mountain"]) || tappedForTest(g, lands["Forest"]) {
			t.Errorf("board %v: want the Mountain tapped and the Forest left for the {G} instant", order)
		}
	}
}

// Casting Will ({1}) from the command zone with Rowan home: Brainstorm
// can be cast once Will resolves, Bolt can't, so the Mountain pays and
// the Island stays, in both orders.
func TestAutoTapKeepsOnlyTheCastOathbreakersOwnSignatureSpell(t *testing.T) {
	for _, order := range [][]string{{"Island", "Mountain"}, {"Mountain", "Island"}} {
		g, p, ids, lands := partnerSigBoard(t, "{1}", "{5}", false, nil, order)
		if err := g.CastSpell(p.ID, ids["Will Kenrith"], CastSpellParams{Strict: true, AutoTap: true, FromZone: string(ZoneCommand)}); err != nil {
			t.Fatalf("%v: %v", order, err)
		}
		if tappedForTest(g, lands["Island"]) || !tappedForTest(g, lands["Mountain"]) {
			t.Errorf("board %v: want the Mountain tapped and the Island kept for Brainstorm", order)
		}
	}
}

// The judge weighs Brainstorm, never Bolt, while only Will is out.
func TestHeldJudgeWeighsOnlyTheSignatureSpellWhoseOathbreakerIsOut(t *testing.T) {
	hand := []Card{heldTestCard("Probe Sorcery", "Sorcery", "{1}", uuid.Nil)}
	g, p, ids, _ := partnerSigBoard(t, "{1}", "{5}", true, hand, []string{"Island", "Mountain"})
	got := map[uuid.UUID]bool{}
	g.WithWriteLock(func() {
		for _, h := range heldCardsFor(g, p.ID, ids["Probe Sorcery"]) {
			got[h.card] = true
		}
	})
	if !got[ids["Brainstorm"]] || got[ids["Lightning Bolt"]] {
		t.Errorf("held Brainstorm %v (want true), Bolt %v (want false)", got[ids["Brainstorm"]], got[ids["Lightning Bolt"]])
	}
}

// Each command-zone card pays its own tax (CR 903.8 by analogy, ADR
// 0249). With the Oathbreaker cast twice before (a {4} tax) and the
// signature spell never, the held judge prices the signature spell at its
// printed {U}: paying a {1} keeps the Island for it, in both orders.
func TestHeldJudgePricesTheSignatureSpellAtItsOwnTax(t *testing.T) {
	for _, order := range [][]string{{"Island", "Mountain"}, {"Mountain", "Island"}} {
		g, p, cast, ob, lands := sigBoard(t, "{5}", true, order)
		sig := signatureInCommand(t, p)
		p.Hand.Cards = p.Hand.Cards[1:] // the {1} sorcery only
		p.CommanderCasts = map[uuid.UUID]int{ob: 2}
		if err := g.CastSpell(p.ID, cast, CastSpellParams{Strict: true, AutoTap: true}); err != nil {
			t.Fatalf("%v: %v", order, err)
		}
		if tappedForTest(g, lands["Island"]) || !tappedForTest(g, lands["Mountain"]) {
			t.Errorf("board %v: want the Mountain tapped and the Island kept for %s's {U}", order, sig.Name)
		}
	}
}

// The signature spell's own tax is what the auto-tapper pays for it:
// cast once before, it costs {2}{U}, whatever the Oathbreaker's tally.
func TestAutoTapPaysTheSignatureSpellsOwnTax(t *testing.T) {
	for _, tc := range []struct {
		sigCasts, obCasts, lands int
		ok                       bool
	}{
		{0, 3, 1, true},
		{1, 0, 3, true},
		{1, 0, 2, false},
		{1, 3, 3, true},
	} {
		g, p, _, ob, _ := sigBoard(t, "{5}", true, nil)
		sig := signatureInCommand(t, p)
		p.Hand.Cards = nil
		p.CommanderCasts = map[uuid.UUID]int{ob: tc.obCasts, sig.InstanceID: tc.sigCasts}
		ids := []uuid.UUID{pushBattlefieldForTest(g, p.ID, "Island", "Basic Land — Island", "")}
		for i := 1; i < tc.lands; i++ {
			ids = append(ids, pushBattlefieldForTest(g, p.ID, "Mountain", "Basic Land — Mountain", ""))
		}
		err := g.CastSpell(p.ID, sig.InstanceID, CastSpellParams{Strict: true, AutoTap: true, FromZone: string(ZoneCommand)})
		if (err == nil) != tc.ok {
			t.Errorf("%+v: err %v, want ok %v", tc, err, tc.ok)
			continue
		}
		if tc.ok {
			for _, id := range ids {
				if !tappedForTest(g, id) {
					t.Errorf("%+v: a land is untapped, want all %d tapped", tc, tc.lands)
				}
			}
		}
	}
}

// signatureInCommand is p's signature spell in the command zone.
func signatureInCommand(t *testing.T, p *Player) Card {
	t.Helper()
	for _, c := range p.Command.Cards {
		if c.SignatureSpell() {
			return c
		}
	}
	t.Fatal("no signature spell in the command zone")
	return Card{}
}
