package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
)

// issue7213_test.go pins #7213's near-tie half, which ships with
// Config.PriceCastMVDamage and Config.EnterDoomSkipsClock.
//
// Kaervek the Merciless's trigger declared no damage, so every creature
// was priced as removed by it. judged-7ddfb4db-1436-s1's Veyran, the only
// creature its 3 damage kills, then won on the flat 1.5 leader boost
// alone, and LeaderTieRatio lost it. With the damage read, Selvala (2/4),
// Kynaios and Tiro (3/7) and Sai (1/4) are worth nothing to it.
// judged-c43c79b5-1427-s0 then needs the doom check: at 2 life with
// Goblin Matron on the stack under Purphoros, Bello's commander floor is
// moot.

func runWith7213(t *testing.T, cfg heuristic.Config, id string) Result {
	t.Helper()
	ps := loadIDs(t, id)
	return Run(context.Background(), ps, heuristic.NewWithConfig(cfg), RunOptions{}).Results[0]
}

func TestKaervekDamageKeepsVeyranUnderTheTieHalf(t *testing.T) {
	cfg := heuristic.DefaultConfig()
	if cfg.LeaderTieRatio <= 1 || !cfg.PriceCastMVDamage {
		t.Fatalf("want the tie half and PriceCastMVDamage on in DefaultConfig")
	}
	if r := runWith7213(t, cfg, "judged-7ddfb4db-1436-s1"); r.Outcome != OutcomeAgree {
		t.Errorf("chose %q, want Veyran, the only creature Kaervek's 3 kills", r.Label)
	}
	cfg.PriceCastMVDamage = false
	if r := runWith7213(t, cfg, "judged-7ddfb4db-1436-s1"); r.Outcome == OutcomeAgree {
		t.Errorf("with PriceCastMVDamage off it still chose %q; the test no longer shows the difference", r.Label)
	}
}

func TestADoomedBotSkipsTheCommanderFloor(t *testing.T) {
	cfg := heuristic.DefaultConfig()
	if r := runWith7213(t, cfg, "judged-c43c79b5-1427-s0"); r.Outcome != OutcomeAgree {
		t.Errorf("chose %q, want the runaway leader's board or a player", r.Label)
	}
	cfg.EnterDoomSkipsClock = false
	// #10034 (seen_drain_lethal.go): the log's drains at the bot on 2 reach
	// the same pick another way.
	cfg.SeenDrainKills = false
	if r := runWith7213(t, cfg, "judged-c43c79b5-1427-s0"); r.Outcome == OutcomeAgree {
		t.Errorf("with EnterDoomSkipsClock off it still chose %q; the test no longer shows the difference", r.Label)
	}
}

func TestCastMVSwitches(t *testing.T) {
	b := heuristic.BaselineConfig()
	if b.PriceCastMVDamage || b.EnterDoomSkipsClock {
		t.Error("want PriceCastMVDamage and EnterDoomSkipsClock off in BaselineConfig")
	}
}
