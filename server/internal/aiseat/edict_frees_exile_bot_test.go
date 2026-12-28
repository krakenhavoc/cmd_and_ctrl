package aiseat_test

import (
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// edict_frees_exile_bot_test.go is #9468's board: The Eldest Reborn takes
// two creatures of the bot's, which controls a Charismatic Conqueror under
// Darksteel Mutation, Tributary Instructor, its commander Pantlaza and
// Bronzebeak Foragers. The Foragers hold a Florian of `owner`'s in exile.

func foragersBoard(t *testing.T, florianIsMine bool) (g *game.Game, me uuid.UUID) {
	t.Helper()
	g = giveUpTable(t, 9468)
	bot, saga, victim := g.Seats[0], g.Seats[1], g.Seats[3]
	owner := victim
	if florianIsMine {
		owner = bot
	}
	conqueror := giveUpPut(g, bot, game.Card{Name: "Charismatic Conqueror", TypeLine: "Creature — Vampire Soldier", ManaCost: "{1}{W}",
		Power: 2, Toughness: 2, Counters: map[string]int{"+1/+1": 2}, OracleID: "3dcc35f3-74dc-46a8-8aa9-3411189f0547"})
	giveUpPut(g, bot, game.Card{Name: "Tributary Instructor", TypeLine: "Creature — Merfolk Shaman", ManaCost: "{3}{G}",
		Power: 4, Toughness: 4, OracleID: "1c70b9d8-b04e-48f8-a4e0-12ce077d22f2"})
	giveUpPut(g, bot, game.Card{Name: "Pantlaza, Sun-Favored", TypeLine: "Legendary Creature — Dinosaur", ManaCost: "{2}{R}{G}{W}",
		Power: 4, Toughness: 4, IsCommander: true, OracleID: "b828ba28-e98d-498b-9ab4-d4aa7143e407"})
	foragers := giveUpPut(g, bot, game.Card{Name: "Bronzebeak Foragers", TypeLine: "Creature — Dinosaur", ManaCost: "{3}{W}",
		Power: 3, Toughness: 4, OracleID: "0f5f6f3e-1b3c-43e2-b11d-bd454366845c"})
	florian := giveUpPut(g, owner, game.Card{Name: "Florian, Voldaren Scion", TypeLine: "Legendary Creature — Vampire Noble", ManaCost: "{1}{B}{R}",
		Power: 3, Toughness: 3, Keywords: []string{"first strike"}, OracleID: "d74a2cbf-4d13-401d-9b3f-bfbde4942afd"})
	mutation := giveUpPut(g, saga, game.Card{Name: "Darksteel Mutation", TypeLine: "Enchantment — Aura", ManaCost: "{1}{W}",
		OracleID: "05a4f8ff-49da-42af-add5-6248c4b0644b"})
	reborn := giveUpPut(g, saga, game.Card{Name: "The Eldest Reborn", TypeLine: "Enchantment — Saga", ManaCost: "{4}{B}",
		OracleID: "44ed4c0c-a012-4895-a547-b04150553bba"})
	g.WithWriteLock(func() {
		bot.Life = 13
		for i := range g.Battlefield.Cards {
			if c := &g.Battlefield.Cards[i]; c.InstanceID == mutation {
				c.AttachedTo = game.TargetRef{Kind: game.TargetCard, ID: conqueror}
			}
		}
	})
	g.BumpLayerVersionForTest()
	g.WithWriteLock(func() {
		var fc, rc *game.Card
		for i := range g.Battlefield.Cards {
			switch c := &g.Battlefield.Cards[i]; c.InstanceID {
			case foragers:
				fc = c
			case reborn:
				rc = c
			}
		}
		// The Foragers' own exile, as their trigger resolves it.
		if err := (effects.ExileUntil{Target: florian, ThisLeaves: true, Linked: true,
			Label: "Bronzebeak Foragers — returns when Bronzebeak Foragers leaves the battlefield",
		}).Apply(effects.NewContext(g, game.NewTriggeredItem(fc, "Bronzebeak Foragers"))); err != nil {
			t.Fatal(err)
		}
		for range 2 {
			if err := effects.EachOpponentSacrificesACreatureOrPlaneswalker(g, game.NewTriggeredItem(rc, "The Eldest Reborn — I")); err != nil {
				t.Fatal(err)
			}
		}
	})
	return g, bot.ID
}

// edictPicks is what pol sacrifices to the edicts it owes, sorted.
func edictPicks(t *testing.T, g *game.Game, pol *heuristic.Policy, me uuid.UUID) []string {
	t.Helper()
	var out []string
	for range 5 {
		if !owesChoice(g, me) {
			break
		}
		m := giveUpDecide(t, g, pol, me)
		out = append(out, giveUpNames(t, g, m)...)
		giveUpDispatch(t, g, m)
	}
	slices.Sort(out)
	return out
}

func noFreedExiles() *heuristic.Policy {
	return giveUpPolicy(func(c *heuristic.Config) { c.ChargeFreedExiles = false })
}

func namedOnBattlefield(g *game.Game, name string) bool {
	found := false
	g.ReadSnapshot(func() {
		for _, c := range g.Battlefield.Cards {
			found = found || c.Name == name
		}
	})
	return found
}

func TestHeuristicKeepsTheForagersThatHoldAnOpponentsFlorian(t *testing.T) {
	want := []string{"Charismatic Conqueror", "Tributary Instructor"}
	g, me := foragersBoard(t, false)
	if got := edictPicks(t, g, heuristic.New(), me); !slices.Equal(got, want) || namedOnBattlefield(g, "Florian, Voldaren Scion") {
		t.Errorf("the bot sacrificed %v, Florian back: %v; want %v and Florian still in exile", got, namedOnBattlefield(g, "Florian, Voldaren Scion"), want)
	}
	g, me = foragersBoard(t, false)
	if got := edictPicks(t, g, noFreedExiles(), me); !slices.Contains(got, "Bronzebeak Foragers") {
		t.Errorf("switch off: the bot sacrificed %v, want the Foragers among them; the test no longer shows #9468", got)
	}
}

// Guard: the bot's own card comes back to the bot, so the Foragers keep
// their plain price.
func TestHeuristicChargesNothingForItsOwnExiledCard(t *testing.T) {
	g, me := foragersBoard(t, true)
	on := edictPicks(t, g, heuristic.New(), me)
	g, me = foragersBoard(t, true)
	if off := edictPicks(t, g, noFreedExiles(), me); !slices.Equal(on, off) {
		t.Errorf("the bot sacrificed %v with the switch on and %v with it off, want the same", on, off)
	}
}
