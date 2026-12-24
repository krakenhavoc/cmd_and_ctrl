package ws

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_order_player_condition_test.go — #7660: "Ask only when the
// order matters" asks when another trigger can change the life total or
// the hand an intervening "if" checks again as it resolves (CR 603.4).
// Each batch is raised by the real cards at a real upkeep.

type orderCard struct{ name, typeLine, oracle string }

var (
	orderFountain      = orderCard{"Fountain of Renewal", "Artifact", "df024c55-c008-48ec-a1a5-02ce336e3de6"}
	orderCelestial     = orderCard{"Celestial Force", "Creature — Elemental", "8add6996-6c5c-4aa2-93d4-a39efcfd22b2"}
	orderCare          = orderCard{"Convalescent Care", "Enchantment", "162407d9-3e3c-440f-a7a9-22936d99fc8a"}
	orderConvalescence = orderCard{"Convalescence", "Enchantment", "9ad86d0e-3363-4d98-b0bb-dc491be1ddd5"}
	orderStaffOfNin    = orderCard{"Staff of Nin", "Artifact", "48d9f488-4ebb-4fdb-a568-6930fc2f5416"}
	orderBarghest      = orderCard{"Hollowborn Barghest", "Creature — Demon Dog", "6b08f344-1ff5-4d04-a435-d3a1c5e4211b"}
	orderWojek         = orderCard{"Wojek Investigator", "Creature — Angel Detective", "ab41243d-b178-4ebe-a7ac-bea37427be99"}
	orderIvoryCrane    = orderCard{"Ivory Crane Netsuke", "Artifact", "ab151429-0890-4231-a3a7-34e8455dac70"}
)

// upkeepBatch puts two cards onto the next player's battlefield, sets
// that player's life and hand, and walks to their upkeep.
func upkeepBatch(t *testing.T, a, b orderCard, life, hand int) (*game.Game, *game.Player) {
	t.Helper()
	_, g := newAutoAnswerRoom(t)
	for _, p := range g.Seats {
		if err := g.SetTriggerOrderPreference(p.ID, game.TriggerOrderWhenItMatters); err != nil {
			t.Fatal(err)
		}
	}
	me := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	for _, c := range []orderCard{a, b} {
		if _, err := g.SpawnCards(me.ID, me.ID, game.ZoneBattlefield, game.Card{Name: c.name, TypeLine: c.typeLine, OracleID: c.oracle, Power: 4, Toughness: 4}, 1); err != nil {
			t.Fatal(err)
		}
	}
	g.WithWriteLock(func() {
		me.Life = life
		me.Hand.Cards = me.Hand.Cards[:hand]
	})
	effectstest.ToNextUpkeep(t, g)
	return g, me
}

// resolveBatch passes priority until the stack is empty.
func resolveBatch(t *testing.T, g *game.Game) {
	t.Helper()
	for i := 0; i < 4 && len(g.StackMeta) > 0; i++ {
		effectstest.PassPriorityAroundTable(t, g)
	}
	if n := len(g.StackMeta); n != 0 {
		t.Fatalf("%d items still on the stack", n)
	}
}

func TestALifeOrHandConditionAsksForAnOrder(t *testing.T) {
	type outcome struct{ life, hand, oppLife, mine int }
	for _, c := range []struct {
		name string
		// checks has the condition, and changes is the trigger that can
		// make it false.
		checks, changes orderCard
		life, hand      int
		// The outcome with the condition's trigger resolving first, and
		// second.
		first, second outcome
	}{
		{"Convalescent Care at 5 life beside a gain", orderCare, orderFountain, 5, 7,
			outcome{life: 9, hand: 8, oppLife: 40, mine: 2}, outcome{life: 6, hand: 7, oppLife: 40, mine: 2}},
		{"Convalescence at 10 life beside a gain", orderConvalescence, orderFountain, 10, 7,
			outcome{life: 12, hand: 7, oppLife: 40, mine: 2}, outcome{life: 11, hand: 7, oppLife: 40, mine: 2}},
		{"Hollowborn Barghest with no hand beside a draw", orderBarghest, orderStaffOfNin, 40, 0,
			outcome{life: 40, hand: 1, oppLife: 38, mine: 2}, outcome{life: 40, hand: 1, oppLife: 40, mine: 2}},
		{"Wojek Investigator's count of hands beside a draw", orderWojek, orderStaffOfNin, 40, 6,
			outcome{life: 40, hand: 7, oppLife: 40, mine: 3}, outcome{life: 40, hand: 7, oppLife: 40, mine: 2}},
	} {
		for _, harvest := range []string{"checks collected first", "checks collected second"} {
			a, b := c.checks, c.changes
			if harvest == "checks collected second" {
				a, b = b, a
			}
			t.Run(c.name+", "+harvest, func(t *testing.T) {
				for _, want := range []struct {
					firstName string
					outcome
				}{{c.checks.name, c.first}, {c.changes.name, c.second}} {
					g, me := upkeepBatch(t, a, b, c.life, c.hand)
					prompt := triggerOrderPromptOf(g, me.ID)
					opp := g.Seats[0]
					if opp == me {
						opp = g.Seats[1]
					}
					mine := func() (n int) {
						for i := range g.Battlefield.Cards {
							if g.Battlefield.Cards[i].Controller == me.ID {
								n++
							}
						}
						return n
					}
					if prompt == nil {
						resolveBatch(t, g)
						t.Fatalf("no trigger-order prompt; the game went on to %+v", outcome{me.Life, me.Hand.Size(), opp.Life, mine()})
					}
					order := append([]uuid.UUID(nil), prompt.TriggerOrderIDs...)
					for _, it := range g.PendingTriggers {
						card, _ := g.LookupCardForEffect(it.SourceCardID)
						if it.ID == order[1] && card.Name == want.firstName {
							order[0], order[1] = order[1], order[0]
						}
					}
					if err := g.ResolveTriggerOrder(prompt.ID, me.ID, order); err != nil {
						t.Fatal(err)
					}
					resolveBatch(t, g)
					if got := (outcome{me.Life, me.Hand.Size(), opp.Life, mine()}); got != want.outcome {
						t.Errorf("%s resolving first: %+v, want %+v", want.firstName, got, want.outcome)
					}
				}
			})
		}
	}
}

func TestAConditionNothingCanBreakDoesNotAsk(t *testing.T) {
	for _, c := range []struct {
		name       string
		a, b       orderCard
		life, hand int
		wantLife   int
		wantHand   int
	}{
		{"two plain life gains", orderFountain, orderCelestial, 5, 7, 9, 7},
		// A draw only adds to a hand of seven or more.
		{"Ivory Crane Netsuke at seven cards beside a draw", orderIvoryCrane, orderStaffOfNin, 40, 7, 44, 8},
		// A draw is no life gain.
		{"Convalescence beside a draw", orderConvalescence, orderStaffOfNin, 10, 7, 11, 8},
		// And a gain is no draw.
		{"Hollowborn Barghest beside a gain", orderBarghest, orderFountain, 40, 0, 41, 0},
	} {
		t.Run(c.name, func(t *testing.T) {
			for _, pair := range [][2]orderCard{{c.a, c.b}, {c.b, c.a}} {
				g, me := upkeepBatch(t, pair[0], pair[1], c.life, c.hand)
				if p := triggerOrderPromptOf(g, me.ID); p != nil {
					t.Fatalf("asked for an order: %q", p.Reason)
				}
				if n := len(g.StackMeta); n != 2 {
					t.Fatalf("%d triggers on the stack, want both", n)
				}
				resolveBatch(t, g)
				if me.Life != c.wantLife || me.Hand.Size() != c.wantHand {
					t.Errorf("life %d hand %d, want %d and %d", me.Life, me.Hand.Size(), c.wantLife, c.wantHand)
				}
			}
		})
	}
}
