package teststo

import (
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_dies_rewards_8743_test.go — #8743: the dies and
// leaves-the-battlefield triggers that pay out a number fixed before the
// batch exists (Boss's Chauffeur, Bloodtracker, Grothama), a chosen bullet
// (Atsushi), or the exile of the dead card (Mari). The boards are
// trigger_independence_dies_moves_8743_test.go's.

func init() {
	d8743Cards["Patron of the Vein"] = d8743Card{"Creature — Vampire Shaman", effectstest.OracleByName("Patron of the Vein"), 4, 4, nil}
}

// d8743Fight deals Grothama 3 damage from my Bear and 2 from an opponent's.
func d8743Fight(t *testing.T, g *game.Game, _ *game.Player) {
	t.Helper()
	ids := map[string]uuid.UUID{}
	for _, c := range g.Battlefield.Cards {
		ids[c.Name] = c.InstanceID
	}
	g.WithWriteLock(func() {
		for from, n := range map[string]int{"Bear A": 3, "Bear B": 2} {
			if err := g.DealDamageToCreatureForEffect(ids[from], ids["Grothama, All-Devouring"], n); err != nil {
				t.Fatal(err)
			}
		}
	})
}

// d8743Herd gives an opponent two more creatures.
func d8743Herd(_ *testing.T, g *game.Game, me *game.Player) {
	for _, p := range g.Seats {
		if p.ID != me.ID {
			effectstest.PushVanillaCreature(g, p.ID, "Bear C", 2, 2)
			effectstest.PushVanillaCreature(g, p.ID, "Bear D", 2, 2)
			return
		}
	}
}

func d8743Crusade(_ *testing.T, g *game.Game, me *game.Player) {
	effectstest.PushCatalogPermanent(g, me.ID, "Cathars' Crusade", "Enchantment", effectstest.OracleByName("Cathars' Crusade"), false)
}

func TestDiesRewardsAskForNoOrder(t *testing.T) {
	d8743Quiet(t, map[string]d8743Board{
		"Boss's Chauffeur":  {cards: []string{"Boss's Chauffeur", "Blood Artist"}},
		"Bloodtracker":      {cards: []string{"Bloodtracker", "Blood Artist"}},
		"Grothama":          {cards: []string{"Grothama, All-Devouring", "Blood Artist"}, setup: d8743Fight},
		"Atsushi's exile":   {cards: []string{"Atsushi, the Blazing Sky", "Blood Artist"}},
		"Atsushi's tokens":  {cards: []string{"Atsushi, the Blazing Sky", "Bloodtracker"}, mode: 1},
		"Mari, three times": {cards: []string{"Mari, the Killing Quill", "Blood Artist"}, setup: d8743Herd},
		"all of them": {cards: []string{"Boss's Chauffeur", "Bloodtracker", "Grothama, All-Devouring", "Atsushi, the Blazing Sky", "Mari, the Killing Quill", "Murderous Rider"},
			mode: 1, setup: d8743Fight},
	})
}

// Cathars' Crusade counts each creature as it enters; Atsushi's first bullet
// exiles the cards Bloodtracker and Grothama would draw; Patron of the Vein
// exiles the dead creature Mari would exile with a hit counter; and Grothama
// put back first is a new object that was dealt no damage (CR 400.7).
func TestDiesRewardsAskBesideAReader(t *testing.T) {
	d8743Asks(t, map[string]d8743Board{
		"Boss's Chauffeur":     {cards: []string{"Boss's Chauffeur", "Ashcloud Phoenix"}, setup: d8743Crusade},
		"Bloodtracker":         {cards: []string{"Bloodtracker", "Atsushi, the Blazing Sky"}},
		"Grothama":             {cards: []string{"Grothama, All-Devouring", "Atsushi, the Blazing Sky"}, setup: d8743Fight},
		"Mari":                 {cards: []string{"Mari, the Killing Quill", "Patron of the Vein"}},
		"Grothama coming back": {cards: []string{"Grothama, All-Devouring", "Luminous Broodmoth"}, setup: d8743Fight},
	})
}

// The payouts themselves.
func TestDiesRewardsPayOut(t *testing.T) {
	for name, c := range map[string]struct {
		board d8743Board
		want  []string
	}{
		"Bloodtracker draws two":     {d8743Board{cards: []string{"Bloodtracker"}}, []string{"seat 0 hand [Library 0-10 Library 0-11 basic-filler"}},
		"Grothama, each their share": {d8743Board{cards: []string{"Grothama, All-Devouring"}, setup: d8743Fight}, []string{"seat 0 hand [Library 0-10 Library 0-11 Library 0-9 basic-filler", "seat 1 hand [Library 1-10 Library 1-11 basic-filler"}},
		"Mari's hit counter":         {d8743Board{cards: []string{"Mari, the Killing Quill"}}, []string{"exiled Bear B counters map[hit:1]"}},
	} {
		t.Run(name, func(t *testing.T) {
			_, final := d8743Play(t, c.board, "")
			for _, w := range c.want {
				if !strings.Contains(final, w) {
					t.Errorf("no %q in:\n%s", w, final)
				}
			}
		})
	}
}

// An item of Boss's Chauffeur saved on a stack before its row froze the
// count carries none, and reads the counters it had as it last existed.
func TestBossChauffeurReadsLastCountersOnAnItemWithoutACount(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	id := d8743Push(t, g, me.ID, "Boss's Chauffeur")
	effectstest.ToMain(t, g)
	g.WithWriteLock(func() {
		if err := g.DestroyPermanentForEffect(id); err != nil {
			t.Fatal(err)
		}
	})
	zeroed := 0
	for _, it := range g.PendingTriggers {
		if it != nil && it.SourceCardID == id {
			it.Params.Amount = 0
			zeroed++
		}
	}
	for _, it := range g.StackMeta {
		if it != nil && it.SourceCardID == id {
			it.Params.Amount = 0
			zeroed++
		}
	}
	if zeroed == 0 {
		t.Fatal("no item of Boss's Chauffeur to read")
	}
	effectstest.SettleWithoutPrompts(t, g)
	if n, _ := effectstest.CountTokensNamed(g, me.ID, "Citizen"); n != 3 {
		t.Errorf("%d Citizen tokens, want 3", n)
	}
}
