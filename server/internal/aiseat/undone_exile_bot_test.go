package aiseat_test

import (
	"context"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// undone_exile_bot_test.go is #9449's board, seed 13690302 round 4, on the
// real engine: an opponent's enters trigger is about to exile a permanent of
// the bot's, and the bot holds one instant.

// untilExile is a permanent whose enters trigger exiles a target.
type untilExile struct {
	name, typeLine, oracleID string
	power, toughness         int
	each                     bool
}

var (
	bronzebeak = untilExile{"Bronzebeak Foragers", "Creature — Dinosaur", "0f5f6f3e-1b3c-43e2-b11d-bd454366845c", 3, 4, true}
	banisher   = untilExile{"Banisher Priest", "Creature — Human Cleric", "9f560b83-32d4-4bb4-a956-8f5db18599db", 2, 2, false}
	// Oblivion Ring's text on a creature, so that the same spells can take it.
	ringBody = untilExile{"Oblivion Ring", "Enchantment Creature — Test", "bd9b9772-f5f9-4c6b-913e-7193bea5d0a7", 3, 4, false}
)

var (
	omo = game.Card{Name: "Omo, Queen of Vesuva", TypeLine: "Legendary Creature — Shapeshifter Noble", ManaCost: "{2}{G/U}",
		Power: 1, Toughness: 5, IsCommander: true}
	bigBody = game.Card{Name: "Colossal Dreadmaw", TypeLine: "Creature — Dinosaur", ManaCost: "{4}{G}{G}", Power: 6, Toughness: 6}
	ape     = game.Card{Name: "Pongify", TypeLine: "Instant", ManaCost: "{U}", OracleID: "05849bd6-8f38-4031-be2b-e2aa03beb8cc"}
)

// pendingExile casts source for the active seat, its trigger on the stack at
// mine, a permanent of the bot's (and a creature of each other opponent's for
// a card that picks one each), and is the bot's window with inHand in hand.
func pendingExile(t *testing.T, source untilExile, mine, inHand game.Card) (g *game.Game, bot, sourceID, mineID uuid.UUID) {
	t.Helper()
	g = effectstest.NewCatalogGame(t)
	active := g.Turn.ActiveSeat
	seat := func(i int) *game.Player { return g.Seats[(active+i)%len(g.Seats)] }
	me := seat(1)
	mineID = giveUpPut(g, me, mine)
	giveUpPut(g, me, game.Card{Name: "Island", TypeLine: "Basic Land — Island"})
	giveUpPut(g, seat(0), game.Card{Name: "Pantlaza, Sun-Favored", TypeLine: "Legendary Creature — Dinosaur", ManaCost: "{2}{R}{G}{W}",
		Power: 4, Toughness: 4, IsCommander: true}) // no oracle ID: its discover is not the point
	picks := []uuid.UUID{mineID}
	for i := 2; i < len(g.Seats); i++ {
		id := giveUpPut(g, seat(i), game.Card{Name: "Grizzly Bears", TypeLine: "Creature — Bear", ManaCost: "{1}{G}", Power: 2, Toughness: 2})
		if source.each {
			picks = append(picks, id)
		}
	}
	inHand.InstanceID, inHand.Owner, inHand.Controller = uuid.New(), me.ID, me.ID
	inHand.AddKnower(me.ID)
	g.WithWriteLock(func() { me.Hand.Cards = []game.Card{inHand} })
	sourceID = effectstest.CastHoldCreature(t, g, source.name, source.typeLine, source.oracleID, source.power, source.toughness)
	for _, id := range picks {
		effectstest.AnswerPickTarget(t, g, id)
	}
	if err := g.PassPriority(); err != nil {
		t.Fatal(err)
	}
	if len(g.StackMeta) != 1 || g.Seats[g.Turn.PriorityHolder].ID != me.ID {
		t.Fatalf("%d items on the stack, want the trigger alone and the bot's priority", len(g.StackMeta))
	}
	return g, me.ID, sourceID, mineID
}

// undoneExilePick is the label of the move pol takes in the bot's window.
func undoneExilePick(t *testing.T, g *game.Game, bot uuid.UUID, off bool) string {
	t.Helper()
	pol := giveUpPolicy(func(c *heuristic.Config) { c.CreditUndoneExiles = !off })
	in := giveUpWindow(g, pol, bot)
	d, tr, err := pol.DecideTraced(context.Background(), in)
	if err != nil || d.Index < 0 {
		t.Fatalf("decision %+v, error %v", d, err)
	}
	for _, c := range tr.Candidates {
		t.Logf("off %v: %+.2f %s (%s)", off, c.Value, in.Moves[c.Index].Label, c.Reason)
	}
	return in.Moves[d.Index].Label
}

func TestRemovalGoesAtTheSourceOfAPendingExile(t *testing.T) {
	for _, tc := range []struct {
		name         string
		source       untilExile
		mine, inHand game.Card
		on, off      string
	}{
		{"the issue's board", bronzebeak, omo, ape, "targeting Bronzebeak Foragers", "targeting Omo, Queen of Vesuva"},
		{"a creature worth more than the Ape", bronzebeak, bigBody, ape, "targeting Bronzebeak Foragers", "targeting Colossal Dreadmaw"},
		{"Banisher Priest", banisher, bigBody, ape, "targeting Banisher Priest", "Pass"},
		{"the older wording exiles anyway", ringBody, omo, ape, "targeting Omo, Queen of Vesuva", "targeting Omo, Queen of Vesuva"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g, bot, _, _ := pendingExile(t, tc.source, tc.mine, tc.inHand)
			if got := undoneExilePick(t, g, bot, false); !strings.Contains(got, tc.on) {
				t.Errorf("chose %q, want %q", got, tc.on)
			}
			if got := undoneExilePick(t, g, bot, true); !strings.Contains(got, tc.off) {
				t.Errorf("switch off: chose %q, want %q", got, tc.off)
			}
		})
	}
}
