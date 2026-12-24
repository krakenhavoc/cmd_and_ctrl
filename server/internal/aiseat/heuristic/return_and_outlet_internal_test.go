package heuristic

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// #6699: Meren takes one creature a turn, so a small one taken to hand costs
// her line little while a better one stays behind, and two cost more than
// one but less than twice it.
func TestRecursionReturnsOneCreatureATurn(t *testing.T) {
	p := NewWithConfig(DefaultConfig())
	meren := deathBody("meren", seatA, protocol.PurposeView{Targets: &[]protocol.TargetPurposeView{{ReturnsWithinExperience: true}}})
	card := func(id, cost string, size int) protocol.CardView {
		c := deathBody(id, seatA)
		c.ManaCost, c.Power, c.Toughness = cost, size, size
		return c
	}
	small, twin, big := card("small", "{B}", 1), card("twin", "{B}", 1), card("big", "{4}{B}", 6)
	leaves := func(experience int, picks []string, yard ...protocol.CardView) float64 {
		st := deathBoard(t, p, [3]int{40, 40, 40}, nil, meren)
		st.seat.Graveyard.Cards = yard
		st.seat.Counters = map[string]int{"experience": experience}
		return p.recursionLeavesValue(st, picks)
	}
	one := []string{"small"}
	alone := leaves(5, one, small)
	if alone <= 0 {
		t.Fatalf("the only creature costs %v, want something", alone)
	}
	if got := leaves(5, one, small, big); got <= 0 || got >= alone {
		t.Errorf("beside a better creature it costs %v, want between 0 and %v", got, alone)
	}
	if got := leaves(1, one, small, big); got != alone {
		t.Errorf("beside one out of her reach it costs %v, want %v", got, alone)
	}
	if got := leaves(5, []string{"small", "twin"}, small, twin); got <= alone || got >= 2*alone {
		t.Errorf("both cost %v, want between %v and twice it", got, alone)
	}
}

// #6699: an outlet that makes mana is already paid for the tokens it feeds
// (outletCastValue), so outletFeedsValue adds only the rest.
func TestManaOutletIsNotPaidTwice(t *testing.T) {
	cfg := DefaultConfig()
	p := NewWithConfig(cfg)
	altar := protocol.CardView{InstanceID: "altar", Name: "altar", Owner: seatA.String(), Controller: seatA.String(),
		TypeLine: "Artifact", ManaCost: "{3}", KnownByYou: true,
		ManaAbilities: []protocol.ManaAbilityView{{SacrificesOther: true}},
		AbilityRows:   []protocol.AbilityRowView{{Kind: "activated", SacrificeOutlet: true}}}
	bf := []protocol.CardView{deathBody("artist", seatA, protocol.PurposeView{DeathPayoff: true, LoseLifeEachOpponent: 4})}
	for _, id := range []string{"t1", "t2", "t3"} {
		c := deathBody(id, seatA)
		c.IsToken, c.Power, c.Toughness = true, 1, 1
		bf = append(bf, c)
	}
	st := deathBoard(t, p, [3]int{40, 40, 40}, nil, bf...)
	if !hasSacrificeOutlet(&altar) || !sacrificeOnlyMana(&altar) {
		t.Fatal("the altar is no mana-only outlet")
	}
	plain := altar
	plain.ManaAbilities = nil
	paid := cfg.DeathPayoff * 3
	want := max(p.outletFeedsValue(st, &plain)-paid, 0)
	if got := p.outletFeedsValue(st, &altar); got != want {
		t.Errorf("the altar's feeding adds %v, want %v: the cast already pays %v of it", got, want, paid)
	}
}

// #6699: a removal spell taken back to hand has no use against creatures it
// cannot target.
func TestReturnedRemovalNeedsATarget(t *testing.T) {
	p := NewWithConfig(DefaultConfig())
	murder := protocol.CardView{InstanceID: "murder", TypeLine: "Instant", ManaCost: "{1}{B}{B}", TargetMode: "creature",
		Purpose: &protocol.PurposeView{Answers: &[]string{"remove"}}}
	for _, kw := range []string{"", "hexproof", "shroud"} {
		mob := deathBody("mob", seatB)
		mob.Power, mob.Toughness = 7, 7
		if kw != "" {
			mob.Abilities = []string{kw}
		}
		v := p.removalInHandValue(deathBoard(t, p, [3]int{40, 40, 40}, nil, mob), &murder)
		if (v > 0) != (kw == "") {
			t.Errorf("against a 7/7 with keyword %q it is worth %v", kw, v)
		}
	}
}
