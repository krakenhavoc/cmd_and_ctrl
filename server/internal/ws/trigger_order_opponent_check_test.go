package ws

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/oracletext"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_order_opponent_check_test.go — #7707: Keeper of the Accord's
// "if that player controls more creatures than you, create a 1/1 white
// Soldier" is checked again as it resolves (CR 603.4). At an opponent's
// end step beside Thalisse, Reverent Medium's Spirits, the suggested
// order (which a "never" seat is given, #6721) resolves the Keeper first.

const (
	keeperOfTheAccordOracle = "49b9a3ac-d245-431a-bf40-64d1b8dc2b91"
	thalisseOracle          = "77cf4fb1-593f-4240-96d9-6ae9084baeac"
)

// useKeeperPrintedText answers oracletext with the two cards' printed text, as
// the Scryfall index does in production: the pre-sort reads the
// Keeper's "if" from it.
func useKeeperPrintedText(t *testing.T) {
	t.Helper()
	texts := map[string]oracletext.Card{
		keeperOfTheAccordOracle: {Name: "Keeper of the Accord", Faces: []oracletext.Face{{Name: "Keeper of the Accord",
			Text: "At the beginning of each opponent's end step, if that player controls more creatures than you, create a 1/1 white Soldier creature token.\n" +
				"At the beginning of each opponent's end step, if that player controls more lands than you, you may search your library for a basic Plains card, put it onto the battlefield tapped, then shuffle."}}},
		thalisseOracle: {Name: "Thalisse, Reverent Medium", Faces: []oracletext.Face{{Name: "Thalisse, Reverent Medium",
			Text: "At the beginning of each end step, create X 1/1 white Spirit creature tokens with flying, where X is the number of tokens you created this turn."}}},
	}
	oracletext.SetSource(func(id uuid.UUID) (oracletext.Card, bool) {
		c, ok := texts[id.String()]
		return c, ok
	})
	t.Cleanup(func() { oracletext.SetSource(nil) })
}

func TestNeverSeatGetsKeeperOfTheAccordBeforeItsOwnSpirits(t *testing.T) {
	useKeeperPrintedText(t)
	room, g := newAutoAnswerRoom(t)
	opp := g.Seats[g.Turn.ActiveSeat]
	var me *game.Player
	for _, p := range g.Seats {
		if p.ID != opp.ID {
			me = p
		}
	}
	if err := g.SetTriggerOrderPreference(me.ID, game.TriggerOrderNever); err != nil {
		t.Fatal(err)
	}
	spawn := func(owner uuid.UUID, c game.Card, n int) []uuid.UUID {
		t.Helper()
		ids, err := g.SpawnCards(owner, owner, game.ZoneBattlefield, c, n)
		if err != nil {
			t.Fatalf("spawn %s: %v", c.Name, err)
		}
		return ids
	}
	keeper := spawn(me.ID, game.Card{Name: "Keeper of the Accord", TypeLine: "Creature — Human Soldier", OracleID: keeperOfTheAccordOracle, Power: 3, Toughness: 4}, 1)[0]
	thalisse := spawn(me.ID, game.Card{Name: "Thalisse, Reverent Medium", TypeLine: "Legendary Creature — Human Cleric", OracleID: thalisseOracle, Power: 4, Toughness: 4}, 1)[0]
	spawn(opp.ID, game.Card{Name: "Bear", TypeLine: "Creature — Bear", Power: 2, Toughness: 2}, 4)
	// One token of mine this turn: Thalisse will make one Spirit. Then
	// I have three creatures to the opponent's four.
	g.WithWriteLock(func() {
		if err := g.CreateTokenForEffect(me.ID, game.Card{Name: "Spirit", TypeLine: "Token Creature — Spirit", Power: 1, Toughness: 1}, 1); err != nil {
			t.Fatal(err)
		}
	})
	creatures := func(p *game.Player) int {
		n := 0
		for _, c := range g.Battlefield.Cards {
			if c.Controller == p.ID && c.IsCreature() {
				n++
			}
		}
		return n
	}
	if mine, theirs := creatures(me), creatures(opp); mine != 3 || theirs != 4 {
		t.Fatalf("board: %d creatures to %d, want 3 to 4", mine, theirs)
	}

	if _, _, err := room.Apply(opp.ID, func() error {
		for i := 0; i < 40 && !(g.Turn.Step == game.StepEnd && g.Turn.ActiveSeat == opp.Seat); i++ {
			if _, err := g.AdvanceStep(); err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if g.Turn.Step != game.StepEnd {
		t.Fatalf("stopped at %s, want the opponent's end step", g.Turn.Step)
	}
	if c := triggerOrderPromptOf(g, me.ID); c != nil {
		t.Fatalf("a never seat is left with a trigger-order prompt: %+v", c)
	}
	soldier, spirits := effectstest.TriggerOnStack(g, keeper), effectstest.TriggerOnStack(g, thalisse)
	if soldier == nil || spirits == nil {
		t.Fatalf("want both triggers on the stack: Keeper %v, Thalisse %v", soldier, spirits)
	}
	if soldier.Seq <= spirits.Seq {
		t.Errorf("Keeper's Soldier (seq %d) is under Thalisse's Spirits (seq %d); want it to resolve first", soldier.Seq, spirits.Seq)
	}
	effectstest.PassPriorityAroundTable(t, g)
	// The Soldier is made while the opponent still has more creatures,
	// and Thalisse then counts it: two Spirits.
	if got := creatures(me); got != 6 {
		t.Errorf("I control %d creatures after the end step, want 6 (Keeper, Thalisse, a Spirit, the Soldier, two Spirits)", got)
	}
}
