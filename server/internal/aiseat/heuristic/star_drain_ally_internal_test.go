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
// The branch first written for it (data196) is reused here with the
// milder rule of star_drain_ally.go.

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
	return starDrainPricesAt(t, cfg, v, ids, noble, 2)
}

// starDrainPricesAt is starDrainPrices against the enemy on seat e.
func starDrainPricesAt(t *testing.T, cfg Config, v protocol.GameView, ids []string, noble protocol.CardView, e int) (ally, enemy float64) {
	t.Helper()
	ch := &protocol.PendingChoiceView{Kind: "pick_target", Chooser: ids[0], Source: noble.InstanceID}
	st := NewWithConfig(cfg).newState(aiseat.Input{View: v, Seat: uuid.MustParse(ids[0])})
	ally, ok := st.drainTargetValue(cfg, ch, []targetRef{{Kind: "player", ID: ids[1]}})
	if !ok {
		t.Fatal("the drain pick wasn't priced as a drain")
	}
	enemy, _ = st.drainTargetValue(cfg, ch, []targetRef{{Kind: "player", ID: ids[e]}})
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

// A drain that takes the ally out keeps its closest-to-dead price: the
// departure removes a player who can attack the bot (data196's replays).
func TestAStarDrainThatKillsAnAllyKeepsItsPrice(t *testing.T) {
	v, ids, noble := starDrainView(true)
	v.Seats[1].Life = 1
	on, off := DefaultConfig(), DefaultConfig()
	off.StarAllyRemoval = false
	a, e := starDrainPrices(t, on, v, ids, noble)
	b, _ := starDrainPrices(t, off, v, ids, noble)
	if a != b || a <= e {
		t.Errorf("the ally on 1 scored %.2f (%.2f with the switch off) against the enemy on 37's %.2f; a drain that kills it keeps its price", a, b, e)
	}
}

// Unless that departure wins the game for somebody else: with seat 2
// out, seat 4 (enemies 1 and 2) needs only seat 1 gone, so the drain
// goes at the bot's last enemy on seat 3 instead.
func TestAStarDrainDoesNotKillAKingmakerAlly(t *testing.T) {
	v, ids, noble := starDrainView(true)
	v.Seats[1].Life = 1
	v.Seats[2].Eliminated = true
	v.Seats[2].Life = 0
	if a, e := starDrainPricesAt(t, DefaultConfig(), v, ids, noble, 3); a >= e || a <= -50 {
		t.Errorf("the kingmaker ally on 1 scored %.2f against the enemy on 48's %.2f; want it below the enemy and above a wasted drain", a, e)
	}
}

// An enemy on more than 100 life is still above the ally.
func TestAStarDrainAllyIsBelowAnEnemyOnAHugeLifeTotal(t *testing.T) {
	v, ids, noble := starDrainView(true)
	v.Seats[2].Life = 140
	v.Seats[3].Life = 160
	if a, e := starDrainPrices(t, DefaultConfig(), v, ids, noble); a >= e || a <= -50 {
		t.Errorf("the ally on 18 scored %.2f against the enemy on 140's %.2f", a, e)
	}
}

// A four-seat free-for-all is unchanged.
func TestADrainAtAFourSeatTableIsUnchanged(t *testing.T) {
	v, ids, noble := starDrainView(false)
	v.Seats = v.Seats[:4]
	on, off := DefaultConfig(), DefaultConfig()
	off.StarAllyRemoval = false
	a, e := starDrainPrices(t, on, v, ids, noble)
	b, f := starDrainPrices(t, off, v, ids, noble)
	if a != b || e != f || a <= e {
		t.Errorf("four seats: the seat on 18 scored %.2f/%.2f and the seat on 37 %.2f/%.2f with the switch on/off", a, b, e, f)
	}
}
