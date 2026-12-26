package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// sweep_opposing_tokens_test.go is #8305 (Config.PriceSweepOpposingDeathTokens):
// a sweep's price gives Overseer of the Damned's seat a Zombie for each
// nontoken creature of its opponents the sweep kills.

const (
	overseerDeluge = "Cast Toxic Deluge for X"
	overseerGrasp  = "Cast Infernal Grasp targeting Mirko"
)

// overseerBoard is data96's seed 9696403, round 12: the bot on 9 life with
// Aminatou and Mesa Enchantress; heuristic2 with Overseer of the Damned
// (5/5), Mirko (4/6) and four small creatures; heuristic3 with Hazel of
// the Rootbloom, The Odd Acorn Gang and three Wolf tokens. In hand, Toxic
// Deluge and Infernal Grasp.
func overseerBoard(t *testing.T, life int, overseerRow bool) aiseat.Input {
	t.Helper()
	deluge := toxicDeluge(cardID(1))
	grasp := removalSpell(cardID(2), "Infernal Grasp", "{1}{B}", "creature", nil)
	overseer := creature(cardID(20), 2, "Overseer of the Damned", 5, 5, keywords("flying"), withCost("{5}{B}{B}"))
	if overseerRow {
		overseer.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "create a tapped 2/2 black Zombie",
			Purpose: &protocol.PurposeView{Fires: "opponent_nontoken_creature_dies", Tokens: 1, CreatureTokens: 1,
				CreatureTokenPower: 2, CreatureTokenToughness: 2}}}
	}
	bf := append(lands(6),
		creature(cardID(10), 0, "Aminatou, Veil Piercer", 2, 4, withCost("{1}{W}{U}{B}")),
		creature(cardID(11), 0, "Mesa Enchantress", 0, 2, withCost("{1}{W}{W}")),
		overseer,
		creature(cardID(21), 2, "Mirko, Obsessive Theorist", 4, 6, keywords("flying"), withCost("{1}{U}{B}")),
		creature(cardID(30), 3, "Hazel of the Rootbloom", 3, 4, withCost("{3}{G}")),
		creature(cardID(31), 3, "The Odd Acorn Gang", 3, 3, withCost("{3}{G}")),
	)
	for i := range 4 {
		bf = append(bf, creature(cardID(22+i), 2, "Rogue", 1, 1, withCost("{1}")))
	}
	for i := range 3 {
		w := creature(cardID(32+i), 3, "Wolf", 2, 2)
		w.IsToken = true
		w.TypeLine = "Token Creature — Wolf"
		bf = append(bf, w)
	}
	v := newView([]protocol.PlayerView{newSeat(0, withLife(life), withHand(deluge, grasp)), newSeat(1, withEliminated()),
		newSeat(2, withLife(28)), newSeat(3, withLife(31))},
		withTurn(12, 0, "precombat_main"), withBattlefield(bf...))
	return input(0, v, passMove(0), delugeCast(t, cardID(1), 6), removalCast(t, cardID(2), overseerGrasp, cardID(21), ""))
}

func noOpposingDeathTokens(c *heuristic.Config) { c.PriceSweepOpposingDeathTokens = false }

// At 30 life the Deluge loses four Zombies' worth to heuristic2: with the
// row declared its price falls, and it falls only with the switch on.
func TestASweepGivesOverseerItsZombies(t *testing.T) {
	in := overseerBoard(t, 30, true)
	on := castPrice(t, in, overseerDeluge, nil)
	off := castPrice(t, in, overseerDeluge, noOpposingDeathTokens)
	if on >= off-1 || on < -100 {
		t.Errorf("the Deluge is priced %.2f with the switch on, %.2f off; want the Zombies charged, and no refusal at 30 life", on, off)
	}
	// An undeclared row changes nothing.
	bare := overseerBoard(t, 30, false)
	if a, b := castPrice(t, bare, overseerDeluge, nil), castPrice(t, bare, overseerDeluge, noOpposingDeathTokens); a != b {
		t.Errorf("without the row the Deluge is priced %.2f on, %.2f off", a, b)
	}
	// The Grasp kills no creature of Overseer's opponents: unchanged.
	if a, b := castPrice(t, in, overseerGrasp, nil), castPrice(t, in, overseerGrasp, noOpposingDeathTokens); a != b {
		t.Errorf("the Grasp is priced %.2f on, %.2f off", a, b)
	}
}

// At 9 life the Deluge for 6 leaves 3, no blocker, and four Zombies that
// deal 8: it is refused, and the bot doesn't cast it. Off, it is cast.
func TestASweepIntoOverseerAtNineLifeIsRefused(t *testing.T) {
	in := overseerBoard(t, 9, true)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got == overseerDeluge {
		t.Errorf("the heuristic cast the Deluge for 6 at 9 life into Overseer of the Damned")
	}
	cfg := heuristic.DefaultConfig()
	noOpposingDeathTokens(&cfg)
	if got := chose(t, in, decide(t, heuristic.NewWithConfig(cfg), in)); got != overseerDeluge {
		t.Errorf("with the switch off the heuristic chose %q; the test no longer shows the difference", got)
	}
	// Without the row nothing is known to come back: the Deluge is cast.
	bare := overseerBoard(t, 9, false)
	if got := chose(t, bare, decide(t, heuristic.New(), bare)); got != overseerDeluge {
		t.Errorf("without Overseer's row the heuristic chose %q", got)
	}
}
