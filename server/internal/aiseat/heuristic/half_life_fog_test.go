package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// half_life_fog_test.go is #6770's Config.FogSavesHalfLife
// (half_life_fog.go): one reading of "half its life" when a fog is cast
// and when its mana is held.

func fogsOnlyLethal() *heuristic.Policy {
	return withConfig(func(c *heuristic.Config) { c.FogSavesHalfLife = false })
}

const castBait = "Cast Take the Bait"

func TestFogIsCastAgainstHalfTheBotsLife(t *testing.T) {
	survives := &protocol.PurposeView{Answers: &[]string{"prevent", "survive"}, ShieldsController: true}
	for _, tc := range []struct {
		name        string
		life, power int // Atraxa adds 12
		purpose     *protocol.PurposeView
		blocked     bool
		on, off     string
	}{
		{"20 damage at 40 life", 40, 8, nil, false, castBait, pass},
		{"19 damage at 40 life", 40, 7, nil, false, pass, pass},
		{"the life it has, not the life it started with", 38, 7, nil, false, castBait, pass},
		{"a blocked attacker's damage does not count", 40, 8, nil, true, pass, pass},
		{"a lethal attack, as before", 20, 8, nil, false, castBait, castBait},
		{"a shield that also survives a wipe is kept for one", 40, 8, survives, false, pass, pass},
	} {
		t.Run(tc.name, func(t *testing.T) {
			in := baitTable(t, tc.life, tc.power, "declare_blockers", tc.purpose)
			if tc.blocked {
				ant := &in.View.Battlefield.Cards[2]
				blocking(cardID(1))(ant)
			}
			d := decide(t, heuristic.New(), in)
			if got := chose(t, in, d); got != tc.on {
				t.Errorf("chose %q (%s), want %q", got, d.Reason, tc.on)
			}
			if got := chose(t, in, decide(t, fogsOnlyLethal(), in)); got != tc.off {
				t.Errorf("switch off: chose %q, want %q", got, tc.off)
			}
		})
	}
}

// heldBaitTable is the bot's main phase on six lands with Take the Bait in
// hand, which only an opponent's combat lets it cast, a {3} mana sink, and
// one opponent with a flier of the given power.
func heldBaitTable(t *testing.T, life, power int) aiseat.Input {
	t.Helper()
	bait := takeTheBait(cardID(20))
	bait.ManaCost = "{2}{R}{R}" // the lands are Mountains
	bait.CantCast = "Cast this spell only during combat on an opponent's turn."
	src := enchantment(cardID(5), 0, "Source", "{2}")
	src.ActivatedAbilities = []protocol.ActivatedAbilityView{{Label: "{3}: Manifest the top card of your library.", ManaCost: "{3}"}}
	bf := append([]protocol.CardView{src, creature(cardID(1), 1, "Thrummingbird", power, 11, keywords("flying"))}, manaLands(6, 0, 100)...)
	v := newView([]protocol.PlayerView{newSeat(0, withLife(life), withHand(bait)), newSeat(1, withLife(36))},
		withBattlefield(bf...), withTurn(12, 0, "precombat_main"))
	v.Turn.PriorityHolder = 0
	return input(0, v, passMove(0), activateMove(t, 0, cardID(5), laterMove, nil))
}

func TestFogsManaIsHeldForHalfTheBotsLife(t *testing.T) {
	for _, tc := range []struct {
		name        string
		life, power int
		want        string
	}{
		{"20 power at 40 life", 40, 20, pass},
		{"19 power at 40 life", 40, 19, laterMove},
		{"19 power at 38 life", 38, 19, pass},
		{"a lethal board", 20, 20, pass},
	} {
		t.Run(tc.name, func(t *testing.T) {
			in := heldBaitTable(t, tc.life, tc.power)
			d := decide(t, heuristic.New(), in)
			if got := chose(t, in, d); got != tc.want {
				t.Errorf("chose %q (%s), want %q", got, d.Reason, tc.want)
			}
			if got := chose(t, in, decide(t, fogsOnlyLethal(), in)); got != laterMove {
				t.Errorf("switch off: chose %q; the test no longer shows the difference", got)
			}
		})
	}
}
