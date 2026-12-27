package game

import (
	"encoding/json"
	"slices"
	"testing"

	"github.com/google/uuid"
)

// oathbreaker_your_commander_test.go: Oathbreaker rule 906.14, "If another
// rule or effect refers to your commander, it instead refers to your
// Oathbreaker" (owner decision on #8522, 2026-12-26; ADR 0249). A card's
// "your commander" means the Oathbreaker alone. The signature spell keeps
// its own tax and command-zone rules.

// castOathbreakerThenSignatureTwice casts p's Oathbreaker and resolves it,
// then casts the signature spell twice, so the casts are 1 and 2.
func castOathbreakerThenSignatureTwice(t *testing.T, g *Game, p *Player) (ob, sig Card) {
	t.Helper()
	ob, sig = commandCards(t, p)
	addMana(p, 20)
	if err := g.CastSpell(p.ID, ob.InstanceID, CastSpellParams{FromZone: "command"}); err != nil {
		t.Fatal(err)
	}
	resolveTop(t, g)
	for range 2 {
		if err := g.CastSpell(p.ID, sig.InstanceID, CastSpellParams{FromZone: "command"}); err != nil {
			t.Fatal(err)
		}
		resolveTop(t, g)
	}
	if p.CommanderCasts[ob.InstanceID] != 1 || p.CommanderCasts[sig.InstanceID] != 2 {
		t.Fatalf("casts = %v, want the Oathbreaker 1 and the signature spell 2", p.CommanderCasts)
	}
	return ob, sig
}

func TestCommanderForEffectIsTheOathbreakerOnly(t *testing.T) {
	g := newOathbreakerTable(t)
	ob, sig := commandCards(t, g.Seats[0])
	if !ob.CommanderForEffect() {
		t.Error("the Oathbreaker is not 'your commander'")
	}
	if sig.CommanderForEffect() {
		t.Error("the signature spell is 'your commander'")
	}
	if !sig.IsCommander {
		t.Error("the signature spell lost IsCommander, which its tax and command-zone rules read")
	}
	// At a Commander table every commander still counts.
	c := newActiveGame(t)
	for _, card := range c.Seats[0].Command.Cards {
		if card.IsCommander && !card.CommanderForEffect() {
			t.Errorf("Commander table: %s is not 'your commander'", card.Name)
		}
	}
	var nilCard *Card
	if nilCard.CommanderForEffect() {
		t.Error("a nil card is a commander")
	}
}

// "For each time you've cast your commander from the command zone this
// game" (Commander's Insignia, Hatut Zeraze, Jeska and SocB3's readers)
// counts the Oathbreaker's casts, not the signature spell's, while the
// signature spell's own tax still grows with its own casts.
func TestCommanderCastsForEffectCountsTheOathbreakerOnly(t *testing.T) {
	g := newOathbreakerTable(t)
	me := g.Seats[0]
	_, sig := castOathbreakerThenSignatureTwice(t, g, me)
	g.WithWriteLock(func() {
		if n := g.CommanderCastsForEffect(me.ID); n != 1 {
			t.Errorf("casts of your commander = %d, want 1 (the Oathbreaker's)", n)
		}
		back := g.findCardByIDLocked(sig.InstanceID)
		if generic, _ := commanderTaxLocked(me, *back, "command"); generic != 4 {
			t.Errorf("signature spell tax = {%d}, want {4} after two casts", generic)
		}
		if n := g.CommanderCastsForEffect(uuid.New()); n != 0 {
			t.Errorf("an unseated player has %d casts", n)
		}
	})
	// A Commander table sums every commander, as before.
	c := newActiveGame(t)
	p := c.Seats[0]
	for _, card := range p.Command.Cards {
		if card.IsCommander {
			p.CommanderCasts[card.InstanceID] = 3
		}
	}
	c.WithWriteLock(func() {
		if n := c.CommanderCastsForEffect(p.ID); n != 3 {
			t.Errorf("Commander table: casts = %d, want 3", n)
		}
	})
}

// Every "your commander(s)" accessor the catalog reads leaves the
// signature spell out, wherever it is.
func TestYourCommanderAccessorsSkipTheSignatureSpell(t *testing.T) {
	g := newOathbreakerTable(t)
	me := g.Seats[0]
	ob, sig := commandCards(t, me)
	g.WithWriteLock(func() {
		// A signature spell costlier than its Oathbreaker, and of a colour
		// the Oathbreaker lacks (a sandbox deck; the deck check forbids
		// it), so a read that counted it would show.
		s := g.findCardByIDLocked(sig.InstanceID)
		s.ManaCost, s.ColorIdentity = "{3}{R}", []string{"R"}
		o := g.findCardByIDLocked(ob.InstanceID)
		o.ColorIdentity = []string{"G"}
		me.CommanderCasts[ob.InstanceID] = 1
		me.CommanderCasts[sig.InstanceID] = 3

		only := []uuid.UUID{ob.InstanceID}
		for name, got := range map[string][]uuid.UUID{
			"OwnedCommandersForEffect":            g.OwnedCommandersForEffect(me.ID),
			"CommandersOfForEffect":               g.CommandersOfForEffect(me.ID),
			"OwnCommandersInCommandZoneForEffect": g.OwnCommandersInCommandZoneForEffect(me.ID),
			"commandersInCommandZoneLocked":       g.commandersInCommandZoneLocked(me.ID),
		} {
			if !slices.Equal(got, only) {
				t.Errorf("%s = %v, want the Oathbreaker %v alone", name, got, only)
			}
		}
		if got := g.YourCommandersForEffect(me.ID); len(got) != 1 || got[0].InstanceID != ob.InstanceID {
			t.Errorf("YourCommandersForEffect = %v, want the Oathbreaker alone", got)
		}
		if mv := g.GreatestCommanderManaValueForEffect(me.ID); mv != 1 {
			t.Errorf("greatest commander mana value = %d, want 1 (the Oathbreaker's {1}, not the spell's {3}{R})", mv)
		}
		if colors, _ := g.CommanderIdentityColorsForEffect(me.ID); !slices.Equal(colors, []string{"G"}) {
			t.Errorf("commander identity = %v, want the Oathbreaker's [G]", colors)
		}
		// "The commander tax on each of your commanders is reduced back
		// to zero" (Shedding Snake) resets the Oathbreaker's alone.
		if n := g.ResetCommanderTaxForEffect(me.ID); n != 1 {
			t.Errorf("reset %d taxes, want 1", n)
		}
		if me.CommanderCasts[sig.InstanceID] != 3 {
			t.Errorf("the signature spell's casts = %d after a 'your commanders' reset, want 3", me.CommanderCasts[sig.InstanceID])
		}
	})
}

// A spell restriction that reads "your commander" (spend this mana only
// to cast your commander) and a granted cost for "commanders you own" do
// not reach the signature spell.
func TestYourCommanderSpellReadsSkipTheSignatureSpell(t *testing.T) {
	g := newOathbreakerTable(t)
	me := g.Seats[0]
	ob, sig := commandCards(t, me)
	g.WithWriteLock(func() {
		for _, tc := range []struct {
			card Card
			want bool
		}{{ob, true}, {sig, false}} {
			c := tc.card
			c.Controller = me.ID
			if got := ManaSpendForCast(c).YourCommander; got != tc.want {
				t.Errorf("%s: YourCommander = %v, want %v", c.Name, got, tc.want)
			}
			gr := GrantedAlternativeCost{CommandersYouOwn: true}
			if got := gr.covers(g, me.ID, c); got != tc.want {
				t.Errorf("%s: a 'commanders you own' grant covers it = %v, want %v", c.Name, got, tc.want)
			}
		}
	})
}

// No commander damage at an Oathbreaker table, from the Oathbreaker or
// anything else; and the one engine path that credits damage to "your
// commander" (DamageCountsAsYourCommanderDamage) would name the
// Oathbreaker alone, since it reads OwnedCommandersForEffect.
func TestOathbreakerCommanderDamageIsTheOathbreakersOnly(t *testing.T) {
	g := newOathbreakerTable(t)
	me, them := g.Seats[0], g.Seats[1]
	ob, sig := commandCards(t, me)
	g.WithWriteLock(func() {
		if g.commanderDamageCountsLocked() {
			t.Fatal("commander damage counts at an Oathbreaker table")
		}
		them.CommanderDamage[sig.InstanceID] = 21
		them.CommanderDamage[ob.InstanceID] = 21
		if cause, lost := g.sbaLossCauseLocked(them, false); lost {
			t.Errorf("lost to %v at an Oathbreaker table", cause)
		}
		if got := g.OwnedCommandersForEffect(me.ID); !slices.Equal(got, []uuid.UUID{ob.InstanceID}) {
			t.Errorf("commanders a 'your commander damage' credit picks from = %v, want the Oathbreaker", got)
		}
	})
}

// Snapshot round-trip and restore mid-game (#522, additive fields only):
// the signature spell's flag, both taxes, the "your commander" reads and
// the cast gate all come back as they were, and the restored game
// captures and restores again.
func TestOathbreakerRestoreMidGameKeepsEveryRule(t *testing.T) {
	g := newOathbreakerTable(t)
	me := g.Seats[0]
	ob, sig := castOathbreakerThenSignatureTwice(t, g, me)
	raw, err := json.Marshal(g.CaptureSnapshot())
	if err != nil {
		t.Fatal(err)
	}
	var snap GameSnapshot
	if err := json.Unmarshal(raw, &snap); err != nil {
		t.Fatal(err)
	}
	r, err := snap.RestoreStrict()
	if err != nil {
		t.Fatalf("restore: %v", err)
	}
	// The restored game captures and restores again.
	again, err := json.Marshal(r.CaptureSnapshot())
	if err != nil {
		t.Fatal(err)
	}
	var snap2 GameSnapshot
	if err := json.Unmarshal(again, &snap2); err != nil {
		t.Fatal(err)
	}
	if _, err := snap2.RestoreStrict(); err != nil {
		t.Fatalf("second restore: %v", err)
	}
	rme := r.playerByIDLocked(me.ID)
	if rme == nil {
		t.Fatal("seat 0 is gone after restore")
	}
	r.WithWriteLock(func() {
		rs := r.findCardByIDLocked(sig.InstanceID)
		if rs == nil || !rs.SignatureSpell() || rs.CommanderForEffect() {
			t.Fatalf("restored signature spell = %+v, want a signature spell that is not 'your commander'", rs)
		}
		if !rme.Command.Contains(sig.InstanceID) {
			t.Error("the signature spell is not in the command zone after restore")
		}
		if ro := r.findCardByIDLocked(ob.InstanceID); ro == nil || !ro.CommanderForEffect() || !r.Battlefield.Contains(ob.InstanceID) {
			t.Error("the Oathbreaker is not 'your commander' on the battlefield after restore")
		}
		if n := r.CommanderCastsForEffect(me.ID); n != 1 {
			t.Errorf("casts of your commander after restore = %d, want 1", n)
		}
		if generic, _ := commanderTaxLocked(rme, *rs, "command"); generic != 4 {
			t.Errorf("signature spell tax after restore = {%d}, want {4}", generic)
		}
		if refusal := r.signatureSpellRefusalLocked(me.ID, *rs); refusal != nil {
			t.Errorf("the signature spell is refused with its Oathbreaker out: %v", refusal)
		}
		// A raw move: ExileCardForEffect would stop to ask rule 906.10
		// first, and this test is about the cast gate.
		if _, err := MoveCard(r.Battlefield, r.Exile, ob.InstanceID); err != nil {
			t.Fatal(err)
		}
		if refusal := r.signatureSpellRefusalLocked(me.ID, *rs); refusal == nil {
			t.Error("after restore the signature spell can be cast with its Oathbreaker gone")
		}
	})
}
