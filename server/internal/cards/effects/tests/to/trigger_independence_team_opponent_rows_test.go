package teststo

import (
	"testing"

	"github.com/google/uuid"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_team_opponent_rows_test.go: the catalog's "an
// opponent" / "each opponent" rows read CR 102.3's opponent (#8602 box
// 2), so at a Two-Headed Giant table a teammate's discard, cast or crown
// is not an opponent's, and "each opponent" skips the teammate (ADR 0248
// §6). Before, each row compared the player with the controller, which
// is "another player".

const megrimOracle = "633ad9e2-9f55-4a1c-9248-661ad4b0e1dc"

// twoHeadedGiantSides is the active player, their teammate and one
// opponent at a Two-Headed Giant catalog table.
func twoHeadedGiantSides(t *testing.T) (g *game.Game, me, mate, opp *game.Player) {
	t.Helper()
	g = newTwoHeadedGiantCatalogGame(t)
	me = g.Seats[g.Turn.ActiveSeat]
	for _, p := range g.Seats {
		switch {
		case g.AreTeammates(me.ID, p.ID):
			mate = p
		case opp == nil && g.IsOpponent(me.ID, p.ID):
			opp = p
		}
	}
	if mate == nil || opp == nil {
		t.Fatalf("no teammate or opponent at the table")
	}
	return g, me, mate, opp
}

// TestOpponentRowsIgnoreATeammate plays each row once for the teammate
// and once for an opponent, and reads the life totals: the teammate's
// turn moves neither team, the opponent's moves theirs.
func TestOpponentRowsIgnoreATeammate(t *testing.T) {
	for _, c := range []struct {
		name string
		// setup, when set, puts the row's permanent onto me's side.
		setup func(g *game.Game, me *game.Player)
		// act makes `who` the subject of the row ("an opponent
		// discards"), or, for an "each opponent" effect, runs it once
		// for `who`'s opponents' sake.
		act func(t *testing.T, g *game.Game, me, who *game.Player)
		// teammate is true when act is run with the teammate as the
		// subject; false rows run act once only, with me, and check
		// that the teammate's team took nothing.
		teammate bool
		// theirLoss is what the opponent's team loses.
		theirLoss int
	}{
		{
			name: "Megrim: whenever an opponent discards a card",
			setup: func(g *game.Game, me *game.Player) {
				effectstest.PushCatalogPermanent(g, me.ID, "Megrim", "Enchantment", megrimOracle, false)
			},
			act: func(t *testing.T, g *game.Game, _, who *game.Player) {
				g.WithWriteLock(func() { _ = g.DiscardRandomForEffect(who.ID, 1) })
				effectstest.PassPriorityAroundTable(t, g)
			},
			teammate:  true,
			theirLoss: 2,
		},
		{
			name: "DamageToEachOpponent: N damage to each opponent",
			act: func(t *testing.T, g *game.Game, me, _ *game.Player) {
				src := effectstest.PushCatalogPermanent(g, me.ID, "Lightning-Rig Crew", "Creature — Goblin Pirate", "", false)
				item := &game.StackItem{ID: uuid.New(), SourceCardID: src, Controller: me.ID}
				g.WithWriteLock(func() { _ = effects.DamageToEachOpponent(g, item, 1) })
			},
			// One damage to each of the two opponents: their team is 2 lower.
			theirLoss: 2,
		},
	} {
		t.Run(c.name, func(t *testing.T) {
			g, me, mate, opp := twoHeadedGiantSides(t)
			if c.setup != nil {
				c.setup(g, me)
			}
			ours, theirs := me.Life, opp.Life
			if c.teammate {
				c.act(t, g, me, mate)
				if me.Life != ours || mate.Life != ours || opp.Life != theirs {
					t.Fatalf("the teammate's turn: our team %d → %d, theirs %d → %d, want both unchanged",
						ours, me.Life, theirs, opp.Life)
				}
			}
			c.act(t, g, me, opp)
			if me.Life != ours || mate.Life != ours {
				t.Errorf("our team's life %d → %d, want unchanged", ours, me.Life)
			}
			if opp.Life != theirs-c.theirLoss {
				t.Errorf("their team's life %d → %d, want -%d", theirs, opp.Life, c.theirLoss)
			}
		})
	}
}

// TestOpponentConditionsRefuseATeammate reads the trigger conditions and
// the target filter directly: each answers false for the teammate and
// true for an opponent.
func TestOpponentConditionsRefuseATeammate(t *testing.T) {
	for _, c := range []struct {
		name string
		test func(g *game.Game, source *game.Card, who uuid.UUID) bool
	}{
		{"B15OpponentCastSpell: whenever an opponent casts a spell", func(g *game.Game, source *game.Card, who uuid.UUID) bool {
			return effects.B15OpponentCastSpell(game.Event{Kind: game.EventCast, Actor: who}, source, g)
		}},
		{"B14OpponentsEndStepBegan: at the beginning of each opponent's end step", func(g *game.Game, source *game.Card, who uuid.UUID) bool {
			return effects.B14OpponentsEndStepBegan(game.Event{Kind: game.EventBeginEndStep, Actor: who}, source, g)
		}},
		{"AnOpponentBecameTheMonarch: whenever an opponent becomes the monarch", func(g *game.Game, source *game.Card, who uuid.UUID) bool {
			return effects.AnOpponentBecameTheMonarch(game.Event{Kind: game.EventMonarchChanged, Actor: who}, source, game.Characteristic{}, g)
		}},
		{"AnOpponentShufflesTheirLibrary: whenever an opponent shuffles their library", func(g *game.Game, source *game.Card, who uuid.UUID) bool {
			return effects.AnOpponentShufflesTheirLibrary(game.Event{Kind: game.EventLibraryShuffled, Actor: who}, source, game.Characteristic{}, g)
		}},
		{"Opponent(): target opponent", func(g *game.Game, source *game.Card, who uuid.UUID) bool {
			return effects.Opponent()(g, source.Controller, g.PlayerByIDForEffect(who))
		}},
	} {
		t.Run(c.name, func(t *testing.T) {
			g, me, mate, opp := twoHeadedGiantSides(t)
			source := &game.Card{InstanceID: uuid.New(), Owner: me.ID, Controller: me.ID}
			var forMate, forOpp bool
			g.WithWriteLock(func() {
				forMate = c.test(g, source, mate.ID)
				forOpp = c.test(g, source, opp.ID)
			})
			if forMate {
				t.Errorf("the teammate counts as an opponent")
			}
			if !forOpp {
				t.Errorf("an opponent doesn't count")
			}
		})
	}
}
