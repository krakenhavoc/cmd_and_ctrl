package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// cmdr_damage_amps_test.go is Config.CommanderDamageAmps: a damage
// amplifier's doubled hit goes on the commander-damage track (CR 903.10a).

func noCmdrAmps() *heuristic.Policy {
	cfg := heuristic.DefaultConfig()
	cfg.CommanderDamageAmps = false
	return heuristic.NewWithConfig(cfg)
}

// doubles is Angrath's Marauders' "double that damage" as the catalog
// declares it (damage_bonus.go).
func doubles() cardOpt {
	return func(c *protocol.CardView) {
		c.Purpose = &protocol.PurposeView{DamageBonus: &protocol.DamageBonusView{Times: 2}}
	}
}

// marauderCrack is seed 26410000's board seen from the defender: Olivia,
// Opulent Outlaw (9/7, flying, a commander) has dealt the bot `dealt`,
// and her controller has Angrath's Marauders. The bot is on 40 and
// Valgavoth is its only flying blocker. Moves 1 and 2 send Valgavoth.
func marauderCrack(t *testing.T, dealt int, amp bool) aiseat.Input {
	olivia := creature(cardID(60), 1, "Olivia, Opulent Outlaw", 9, 7, keywords("flying"), commander())
	me := newSeat(0, withLife(40), func(p *protocol.PlayerView) {
		p.CommanderDamage = map[string]int{olivia.InstanceID: dealt}
	})
	cards := []protocol.CardView{
		creature(cardID(10), 0, "Valgavoth, Harrower of Souls", 9, 9, keywords("flying")),
		creature(cardID(11), 0, "Bear", 2, 2),
		olivia,
		creature(cardID(70), 2, "Wall", 0, 8, keywords("defender")),
	}
	if amp {
		cards = append(cards, creature(cardID(61), 1, "Angrath's Marauders", 5, 5, doubles()))
	}
	v := newView([]protocol.PlayerView{me, newSeat(1, withLife(30)), newSeat(2, withLife(30))},
		withBattlefield(cards...), withTurn(26, 0, "declare_attackers"))
	return input(0, v, passMove(0),
		attackMove(t, 0, cardID(10), 1), attackMove(t, 0, cardID(10), 2),
		attackMove(t, 0, cardID(11), 1), attackMove(t, 0, cardID(11), 2),
	)
}

// At 5 commander damage Olivia's 9 is 14, but doubled it is 23: lethal.
// Valgavoth stays home with the switch on, and is sent with it off.
func TestDoubledCommanderHitKeepsFlyingBlockerHome(t *testing.T) {
	in := marauderCrack(t, 5, true)
	d := decide(t, heuristic.New(), in)
	if d.Index == 1 || d.Index == 2 {
		t.Fatalf("sent Valgavoth at 5 commander damage from Olivia under Angrath's Marauders: %s", d.Reason)
	}
	t.Logf("on: %q %s", in.Moves[d.Index].Label, d.Reason)
	in = marauderCrack(t, 5, true)
	if d := decide(t, noCmdrAmps(), in); d.Index != 1 && d.Index != 2 {
		t.Errorf("with CommanderDamageAmps off the bot should send Valgavoth as before: %q %s", in.Moves[d.Index].Label, d.Reason)
	}
}

// With no amplifier on the table the switch changes nothing: 14 of 21.
func TestCommanderDamageAmpsInertWithoutAmplifier(t *testing.T) {
	on := decide(t, heuristic.New(), marauderCrack(t, 5, false))
	off := decide(t, noCmdrAmps(), marauderCrack(t, 5, false))
	if on.Index != off.Index {
		t.Errorf("no amplifier, yet the switch changed the attack: on %d (%s), off %d (%s)", on.Index, on.Reason, off.Index, off.Reason)
	}
}

// marauderKill is the same board from the attacker's side: the bot's
// Olivia (9/7, flying) and its own Angrath's Marauders. heuristic1 is on
// 30 with 5 of Olivia's damage and nothing that flies; heuristic2 is on
// 30 with none of it, and the bigger board. Move 1 sends Olivia at
// heuristic1, move 2 at heuristic2.
func marauderKill(t *testing.T) aiseat.Input {
	olivia := creature(cardID(10), 0, "Olivia, Opulent Outlaw", 9, 7, keywords("flying"), commander())
	v := newView([]protocol.PlayerView{
		newSeat(0, withLife(30)),
		newSeat(1, withLife(30), func(p *protocol.PlayerView) { p.CommanderDamage = map[string]int{olivia.InstanceID: 5} }),
		newSeat(2, withLife(30)),
	}, withBattlefield(
		olivia,
		creature(cardID(11), 0, "Angrath's Marauders", 5, 5, doubles(), func(c *protocol.CardView) { c.SummoningSick = true }),
		creature(cardID(60), 1, "Bear", 2, 2),
		creature(cardID(70), 2, "Craterhoof Behemoth", 5, 5),
		creature(cardID(71), 2, "Thragtusk", 5, 3),
	), withTurn(26, 0, "declare_attackers"))
	return input(0, v, passMove(0), attackMove(t, 0, cardID(10), 1), attackMove(t, 0, cardID(10), 2))
}

// Doubled, Olivia's 9 is 18, and 5 + 18 is 23: heuristic1 dies to her
// this turn. With the switch on that is the kill it swings for.
func TestOwnDoubledCommanderHitIsAKillNow(t *testing.T) {
	in := marauderKill(t)
	d := decide(t, heuristic.New(), in)
	if d.Index != 1 || !strings.Contains(d.Reason, "kill") {
		t.Fatalf("Olivia under Angrath's Marauders kills heuristic1 now (5 + 18): got %q %s", in.Moves[d.Index].Label, d.Reason)
	}
	t.Logf("on: %q %s", in.Moves[d.Index].Label, d.Reason)
	in = marauderKill(t)
	off := decide(t, noCmdrAmps(), in)
	t.Logf("off: %q %s", in.Moves[off.Index].Label, off.Reason)
	if off.Index == 1 && off.Reason == d.Reason {
		t.Errorf("with the switch off the reason should not read the doubled kill: %s", off.Reason)
	}
}
