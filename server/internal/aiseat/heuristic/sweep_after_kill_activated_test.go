package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// sweep_after_kill_activated_test.go pins Config.SweepAfterKillActivated
// (#9042): SweepAfterKill's wait for the second main phase covers a sweep
// an activated row declares. judged111 seed 11110405 round 10 in small:
// two 5/5 flying Dragons and a hasty flier into a seat at 9 with no
// creature, and Nevinyrral's Disk, which the scorer takes for a big board
// at another seat.

const diskRow = "{1}, {T}: Destroy all artifacts, creatures, and enchantments."

func diskWindow(t *testing.T) (protocol.GameView, []legal.Move) {
	t.Helper()
	disk := protocol.CardView{
		InstanceID: cardID(30), Name: "Nevinyrral's Disk",
		Owner: seatID(0).String(), Controller: seatID(0).String(),
		TypeLine: "Artifact", ManaCost: "{4}", KnownByYou: true,
		ActivatedAbilities: []protocol.ActivatedAbilityView{
			{Index: 0, Ref: "own:0", Label: diskRow,
				Purpose: &protocol.PurposeView{Sweep: &protocol.SweepView{Matches: "creatures", How: "destroy"}}},
		},
	}
	board := append(mountains(4, 40), disk,
		creature(cardID(20), 0, "Dragon Elemental", 5, 5, keywords("flying")),
		creature(cardID(21), 0, "Dragon Elemental", 5, 5, keywords("flying")),
		creature(cardID(22), 0, "Kaza, Roil Chaser", 1, 2, keywords("flying", "haste")),
		creature(cardID(60), 2, "Wurmcoil Engine", 6, 6, keywords("deathtouch", "lifelink")),
		creature(cardID(61), 2, "Craterhoof Behemoth", 5, 5),
		creature(cardID(62), 2, "Avenger of Zendikar", 5, 5),
		creature(cardID(63), 2, "Terastodon", 9, 9))
	for i := range board[:4] {
		board[i].Colors = nil
	}
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1, withLife(9)), newSeat(2, withLife(30))},
		withBattlefield(board...), withTurn(9, 0, "precombat_main"))
	moves := []legal.Move{passMove(0), activate(t, 0, disk.InstanceID, "Nevinyrral's Disk: "+diskRow, nil)}
	return v, moves
}

func diskPolicy(on bool) *heuristic.Policy {
	cfg := heuristic.DefaultConfig()
	cfg.SweepAfterKillActivated = on
	return heuristic.NewWithConfig(cfg)
}

func TestSwingBeforeTheDisk(t *testing.T) {
	v, moves := diskWindow(t)
	if i, why := decideOn(t, diskPolicy(false), v, moves...); i != 1 {
		t.Skipf("the scorer does not pick the Disk here (%s); nothing to keep for later", why)
	}
	i, why := decideOn(t, diskPolicy(true), v, moves...)
	if i != 0 || !strings.Contains(why, "second main phase") {
		t.Fatalf("chose %q (%s), want the swing first", moves[i].Label, why)
	}

	// In the beginning of combat, where an instant-speed Disk can still be
	// used before attackers, it waits too.
	combat := v
	combat.Turn.Step = "begin_combat"
	if i, why := decideOn(t, diskPolicy(true), combat, moves...); i != 0 || !strings.Contains(why, "second main phase") {
		t.Errorf("begin combat: chose %q (%s), want the swing first", moves[i].Label, why)
	}

	// A flier with reach at the seat holds the swing below 9: the Disk is used.
	v.Battlefield.Cards = append(v.Battlefield.Cards, creature(cardID(64), 1, "Giant Spider", 2, 4, keywords("reach")),
		creature(cardID(65), 1, "Giant Spider", 2, 4, keywords("reach")))
	v.Battlefield.Count = len(v.Battlefield.Cards)
	if _, why := decideOn(t, diskPolicy(true), v, moves...); strings.Contains(why, "second main phase") {
		t.Errorf("the Spiders hold the swing below 9; nothing to wait for: %s", why)
	}
}

// Inside the bot's own combat, once its attackers are declared, the
// Disk waits for combat damage; with no attacker of its own swinging it
// doesn't.
func TestDiskWaitsForTheAttackersDamage(t *testing.T) {
	v, moves := diskWindow(t)
	v.Turn.Step = "declare_attackers"
	for i := range v.Battlefield.Cards {
		if c := &v.Battlefield.Cards[i]; c.Controller == seatID(0).String() && c.Power > 0 {
			c.Tapped, c.AttackingTarget = true, seatID(1).String()
		}
	}
	if i, why := decideOn(t, diskPolicy(true), v, moves...); i != 0 || !strings.Contains(why, "damage first") {
		t.Errorf("attackers declared: chose %q (%s), want the damage first", moves[i].Label, why)
	}
	if i, why := decideOn(t, diskPolicy(false), v, moves...); strings.Contains(why, "damage first") {
		t.Errorf("switch off: chose %q (%s)", moves[i].Label, why)
	}
}

// An opponent's Disk-like row is never the bot's to hold, and a sweep
// that spares the attackers leaves the kill standing: used now.
func TestOneSidedActivatedSweepGoesFirst(t *testing.T) {
	v, moves := diskWindow(t)
	v.Battlefield.Cards[4].ActivatedAbilities[0].Purpose.Sweep.OpponentsOnly = true
	if _, why := decideOn(t, diskPolicy(true), v, moves...); strings.Contains(why, "second main phase") {
		t.Errorf("a one-sided sweep kept for later: %s", why)
	}
}
