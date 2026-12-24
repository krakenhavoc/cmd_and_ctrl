package testscm

import (
	"fmt"
	"math/rand"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Each declared life or hand read says whose it is and which way it has
// to move to break the condition, and the trigger-order check skips a
// prompt on the strength of it (#7660). So move every player's life and
// hand about, one at a time, and hold each condition to its declaration:
// what it does not declare changes nothing, and what it declares broken
// by a rise is never broken by a fall, nor the other way round.
func TestPlayerConditionsBreakOnlyTheWayTheyDeclare(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	src := effectstest.PushBattlefieldCreature(g, me.ID)
	source, ok := g.LookupCardForEffect(src)
	if !ok {
		t.Fatal("no source")
	}
	hands := map[uuid.UUID][]game.Card{}
	for _, p := range g.Seats {
		for range 12 {
			hands[p.ID] = append(hands[p.ID], game.Card{InstanceID: uuid.New(), Name: "Filler", TypeLine: "Sorcery", Owner: p.ID, Controller: p.ID})
		}
	}
	lives := []int{1, 2, 3, 5, 6, 7, 8, 10, 11, 13, 20, 39, 40, 41, 49, 50, 54, 55, 60}

	var conds func(steps []effects.Applier) []effects.CondPlayers
	conds = func(steps []effects.Applier) (out []effects.CondPlayers) {
		for _, s := range steps {
			if f, ok := s.(effects.If); ok {
				if c, ok := f.Cond.(effects.CondPlayers); ok {
					out = append(out, c)
				}
				out = append(out, conds(f.Then)...)
			}
		}
		return out
	}
	checked := 0
	for _, spec := range effects.All() {
		for _, row := range game.CatalogTriggers(spec.OracleID) {
			steps, _ := effects.DoStepsOf(row.Effect)
			for _, c := range conds(steps) {
				checked++
				t.Run(fmt.Sprintf("%s: %s", spec.Name, c.Name), func(t *testing.T) {
					checkPlayerCondition(t, g, c, &source, []uuid.UUID{me.ID, opp.ID}, hands, lives)
				})
			}
		}
	}
	if checked < 25 {
		t.Fatalf("checked %d conditions, want the catalog's: the walk is broken", checked)
	}
}

func checkPlayerCondition(t *testing.T, g *game.Game, c effects.CondPlayers, source *game.Card, actors []uuid.UUID, hands map[uuid.UUID][]game.Card, lives []int) {
	t.Helper()
	rng := rand.New(rand.NewSource(7660))
	item := game.NewTriggeredItem(source, "direction probe")
	held := 0
	g.WithWriteLock(func() {
		for range 4000 {
			actor := actors[rng.Intn(len(actors))]
			item.Trigger = &game.TriggerContext{Event: game.Event{Actor: actor}}
			// Lives and hands close together, so a comparison between
			// players is often one step from turning.
			base := rng.Intn(len(lives) - 2)
			size := rng.Intn(9)
			for _, p := range g.Seats {
				p.Life = lives[base+rng.Intn(3)]
				p.Hand.Cards = hands[p.ID][:size+rng.Intn(3)]
			}
			before := c.Holds(effects.NewContext(g, item))
			if before {
				held++
			}
			p := g.Seats[rng.Intn(len(g.Seats))]
			fact, by := game.FootprintLifeTotal, game.FootprintBrokenByRise
			if rng.Intn(2) == 0 {
				by = game.FootprintBrokenByFall
			}
			step := 1 + rng.Intn(5)
			if by == game.FootprintBrokenByFall {
				step = -step
			}
			if rng.Intn(2) == 0 {
				p.Life += step
			} else {
				fact = game.FootprintHandSize
				p.Hand.Cards = hands[p.ID][:min(max(len(p.Hand.Cards)+step, 0), 12)]
			}
			after := c.Holds(effects.NewContext(g, item))

			declared, canBreak := false, false
			for _, r := range c.Reads {
				covers := r.Of == game.FootprintEachPlayer ||
					r.Of == game.FootprintYou && p.ID == item.Controller ||
					r.Of == game.FootprintOpponents && p.ID != item.Controller ||
					r.Of == game.FootprintThatPlayer && p.ID == actor
				if r.Fact == fact && covers {
					declared = true
					canBreak = canBreak || r.BrokenBy == game.FootprintBrokenByEither || r.BrokenBy == by
				}
			}
			if before != after && !declared {
				t.Fatalf("a %s of an undeclared %s turned it from %v to %v", by, fact, before, after)
			}
			if before && !after && !canBreak {
				t.Fatalf("a %s of the %s broke it, which it declares cannot happen", by, fact)
			}
		}
	})
	// One that also reads the board is held to its reads only as far as
	// this empty one lets it hold.
	if held == 0 && !c.Board {
		t.Fatal("never held on any board tried, so nothing was checked")
	}
}
