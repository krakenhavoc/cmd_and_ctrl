package heuristic_test

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// typed_enter_triggers_test.go pins Config.PriceTypedEnterTriggers (#7317,
// #3615 judged31): a creature cast is worth the bot's own enter triggers
// that need its type.

func typedEnterOff() heuristic.Config {
	off := heuristic.DefaultConfig()
	off.PriceTypedEnterTriggers = false
	return off
}

func typedHandCreature(id, name, types string, power, toughness int) protocol.CardView {
	c := creature(id, 0, name, power, toughness)
	c.TypeLine, c.ManaCost = "Creature — "+types, "{2}{R}"
	return c
}

// typedRecruiter is Coercive Recruiter as the catalog declares it now.
func typedRecruiter() protocol.CardView {
	r := recruiterCard(true)
	r.TypeLine = "Creature — Orc Pirate"
	r.AbilityRows[0].Purpose.CreatureEnterPayoff = &protocol.CreatureEnterPayoffView{CreatureSubtype: "Pirate"}
	return r
}

// typedGain is what the switch adds to casting c beside others.
func typedGain(t *testing.T, c protocol.CardView, others ...protocol.CardView) float64 {
	t.Helper()
	on, _ := castRank(t, heuristic.DefaultConfig(), c, others...)
	off, _ := castRank(t, typedEnterOff(), c, others...)
	return on - off
}

// judged-7edad8b7-1886-s0 in small: beside Coercive Recruiter, a Pirate
// takes the opponent's 17/4 for the turn, and a bigger Merfolk does not.
func TestAPirateCastStealsBesideTheRecruiter(t *testing.T) {
	goyf := creature(cardID(70), 1, "Necrogoyf", 17, 4)
	pirate := typedHandCreature(cardID(3), "Gemcutter Buccaneer", "Orc Pirate Artificer", 1, 3)
	merfolk := typedHandCreature(cardID(4), "Deeproot Historian", "Merfolk Druid", 3, 3)

	if g := typedGain(t, merfolk, typedRecruiter(), goyf); g != 0 {
		t.Errorf("a Merfolk gains %.2f from a Pirate's trigger", g)
	}
	if g := typedGain(t, pirate, typedRecruiter(), goyf); g <= 1 {
		t.Errorf("the steal adds %.2f to the Pirate, want it well above a body's difference", g)
	}
	cfg := heuristic.DefaultConfig()
	p, _ := castRank(t, cfg, pirate, typedRecruiter(), goyf)
	m, _ := castRank(t, cfg, merfolk, typedRecruiter(), goyf)
	if p <= m {
		t.Errorf("the Pirate is %.2f and the Merfolk %.2f, want the Pirate", p, m)
	}

	// Nothing to take: no opposing creature, or one that can't be a target.
	if g := typedGain(t, pirate, typedRecruiter()); g != 0 {
		t.Errorf("with nothing to steal the Pirate gains %.2f", g)
	}
	safe := creature(cardID(71), 1, "Slippery Goyf", 17, 4, keywords("hexproof"))
	if g := typedGain(t, pirate, typedRecruiter(), safe); g != 0 {
		t.Errorf("a hexproof creature is worth %.2f to steal", g)
	}

	// A face-down Pirate has no subtypes.
	down := pirate
	v := newView([]protocol.PlayerView{newSeat(0, withHand(down)), newSeat(1)},
		withBattlefield(typedRecruiter(), goyf), withTurn(5, 0, "precombat_main"))
	mv := castMove(t, 0, down.InstanceID, "Cast face down")
	mv.Params = mustJSON(t, map[string]any{"instance_id": down.InstanceID, "from_zone": "hand", "alternative_cost": "morph"})
	in := input(0, v, passMove(0), mv)
	var got [2]float64
	for i, cfg := range []heuristic.Config{heuristic.DefaultConfig(), typedEnterOff()} {
		for _, r := range heuristic.NewWithConfig(cfg).Rank(context.Background(), in) {
			if r.Index == 1 {
				got[i] = r.Value
			}
		}
	}
	if got[0] != got[1] {
		t.Errorf("a face-down cast fires the Pirate trigger: %.2f with the switch, %.2f without", got[0], got[1])
	}
}

// A board with a typed and an untyped payoff counts each exactly once with
// both switches on, and each switch prices its own row alone.
func TestATypedAndAnUntypedPayoffEachCountOnce(t *testing.T) {
	cfg := heuristic.DefaultConfig()
	if !cfg.PriceTypedEnterTriggers || !cfg.PriceCastEnterPayoffs {
		t.Fatal("both switches should be on by default")
	}
	if heuristic.BaselineConfig().PriceTypedEnterTriggers {
		t.Error("BaselineConfig prices typed enter triggers; want it off")
	}
	gem := withEnterPayoff(creature(cardID(2), 0, "Gemcutter Buccaneer", 1, 3),
		protocol.CreatureEnterPayoffView{Tokens: 1, CreatureSubtype: "Pirate"})
	purph := purphoros(cardID(5), 0)
	pirate := typedHandCreature(cardID(3), "Deckhand", "Human Pirate", 2, 2)
	treasure, damage := cfg.TokenWeight, 2*3*cfg.DamageToOpponent
	price := func(typed, untyped bool) float64 {
		c := cfg
		c.PriceTypedEnterTriggers, c.PriceCastEnterPayoffs = typed, untyped
		v, _ := castRank(t, c, pirate, gem, purph)
		return v
	}
	none := price(false, false)
	for _, c := range []struct {
		name           string
		typed, untyped bool
		want           float64
	}{
		{"both", true, true, treasure + damage},
		{"typed alone", true, false, treasure},
		{"untyped alone", false, true, damage},
	} {
		if g := price(c.typed, c.untyped) - none; !near(g, c.want) {
			t.Errorf("%s: the rows add %.3f, want %.3f", c.name, g, c.want)
		}
	}
}

// A typed payoff pays only its type, and no reader that cannot see the
// type counts it: the tokens of a sorcery fire nothing the bot can name.
func TestATypedEnterPayoffPaysOnlyItsType(t *testing.T) {
	cfg := heuristic.DefaultConfig()
	gem := withEnterPayoff(creature(cardID(2), 0, "Gemcutter Buccaneer", 1, 3),
		protocol.CreatureEnterPayoffView{Tokens: 1, CreatureSubtype: "Pirate"})
	if g := typedGain(t, typedHandCreature(cardID(3), "Deckhand", "Human Pirate", 2, 2), gem); !near(g, cfg.TokenWeight) {
		t.Errorf("a Pirate gains %.2f, want the Treasure's %.2f", g, cfg.TokenWeight)
	}
	if g := typedGain(t, typedHandCreature(cardID(3), "Bear", "Bear", 2, 2), gem); g != 0 {
		t.Errorf("a Bear gains %.2f from a Pirate's trigger", g)
	}
	h := hordelingOutburst(cardID(3))
	plain := creature(cardID(2), 0, "Gemcutter Buccaneer", 1, 3)
	with, _ := castRank(t, cfg, h, gem)
	without, _ := castRank(t, cfg, h, plain)
	if with != without {
		t.Errorf("Goblin tokens are priced by a Pirate payoff: %.2f with it, %.2f without", with, without)
	}
}
