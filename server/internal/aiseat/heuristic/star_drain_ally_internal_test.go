package heuristic

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// star_drain_ally_internal_test.go is #10399, Star seed 61963301 seq
// 1533: heuristic2's Falkenrath Noble drained its ally on 18 while its
// enemies sat at 48 and 37, and the batch later drained that ally out.

// starDrainView is a five-seat Star table with the bot on seat 0: its
// enemies are seats 2 and 3, its allies 1 and 4 (each seat's enemies are
// the two not beside it). Seat 1, the ally, is on 18.
func starDrainView(star bool) (protocol.GameView, []string, protocol.CardView) {
	ids := make([]string, 5)
	for i := range ids {
		ids[i] = uuid.NewString()
	}
	lives := []int{11, 18, 37, 48, 35}
	seats := make([]protocol.PlayerView, 5)
	for i := range seats {
		seats[i] = protocol.PlayerView{ID: ids[i], Seat: i, Life: lives[i]}
		if star {
			seats[i].StarEnemies = []string{ids[(i+2)%5], ids[(i+3)%5]}
		}
	}
	noble := protocol.CardView{InstanceID: uuid.NewString(), Name: "Falkenrath Noble", TypeLine: "Creature — Vampire",
		Controller: ids[0], Owner: ids[0],
		AbilityRows: []protocol.AbilityRowView{{Kind: "triggered", Purpose: &protocol.PurposeView{
			DeathPayoff: true, LifeGain: 1, Targets: &[]protocol.TargetPurposeView{{Slot: 0, LifeLoss: 1}}}}}}
	v := protocol.GameView{State: "active", Turn: protocol.TurnView{Number: 30, Step: "precombat_main"},
		Seats:       seats,
		Battlefield: protocol.ZoneView{Kind: "battlefield", Count: 1, Cards: []protocol.CardView{noble}}}
	return v, ids, noble
}

func starDrainPrices(t *testing.T, cfg Config, v protocol.GameView, ids []string, noble protocol.CardView) (ally, enemy float64) {
	t.Helper()
	ch := &protocol.PendingChoiceView{Kind: "pick_target", Chooser: ids[0], Source: noble.InstanceID}
	st := NewWithConfig(cfg).newState(aiseat.Input{View: v, Seat: uuid.MustParse(ids[0])})
	ally, ok := st.drainTargetValue(cfg, ch, []targetRef{{Kind: "player", ID: ids[1]}})
	if !ok {
		t.Fatal("the drain pick wasn't priced as a drain")
	}
	enemy, _ = st.drainTargetValue(cfg, ch, []targetRef{{Kind: "player", ID: ids[2]}})
	return ally, enemy
}

// The enemy on 37 is drained before the ally on 18; with the switch off
// the ally, being closer to dead, is picked as before.
func TestAStarDrainGoesAtAnEnemyBeforeANearerAlly(t *testing.T) {
	v, ids, noble := starDrainView(true)
	if a, e := starDrainPrices(t, DefaultConfig(), v, ids, noble); a >= e {
		t.Errorf("the ally on 18 scored %.2f against the enemy on 37's %.2f; the enemy comes first", a, e)
	}
	off := DefaultConfig()
	off.StarAllyRemoval = false
	if a, e := starDrainPrices(t, off, v, ids, noble); a <= e {
		t.Errorf("StarAllyRemoval off: the ally scored %.2f against %.2f; the test no longer shows #10399", a, e)
	}
}

// An ally one of whose enemies is out is one departure from ending the
// bot's game, and keeps its closest-to-dead price.
func TestAStarDrainStillTakesARacingAlly(t *testing.T) {
	v, ids, noble := starDrainView(true)
	v.Seats[3].Eliminated = true // seat 1's enemies are seats 3 and 4
	if a, e := starDrainPrices(t, DefaultConfig(), v, ids, noble); a <= e {
		t.Errorf("the racing ally on 18 scored %.2f against the enemy on 37's %.2f; it is the nearer kill", a, e)
	}
}

// Away from a Star table nothing changes: the seat on 18 is the pick.
func TestADrainAwayFromStarIsUnchanged(t *testing.T) {
	v, ids, noble := starDrainView(false)
	if a, e := starDrainPrices(t, DefaultConfig(), v, ids, noble); a <= e {
		t.Errorf("five-seat free-for-all: the seat on 18 scored %.2f against the seat on 37's %.2f", a, e)
	}
}
