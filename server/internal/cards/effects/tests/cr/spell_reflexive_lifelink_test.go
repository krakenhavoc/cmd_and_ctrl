package testscr

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// spell_reflexive_lifelink_test.go — #9754, CR 702.15c, 702.15d: the damage of
// a spell's own "when you do" is dealt by the spell as it last was on the
// stack, with the lifelink Soulfire Grand Master gave it.

const (
	spellSoulfireOracle = "e65769f4-50ae-482b-933b-ac5cf3843f2a"
	spellForayOracle    = "60bfcaef-9014-4707-b681-cc3920bf223e"
)

// forayWaiting has seat 0 cast Foray of Orcs, with or without Soulfire Grand
// Master, and stops with its trigger on the stack aimed at victim.
func forayWaiting(t *testing.T, soulfire bool) (g *game.Game, master, foray uuid.UUID) {
	t.Helper()
	g = effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	if soulfire {
		master = effectstest.PushCatalogPermanent(g, me.ID, "Soulfire Grand Master", "Creature — Human Monk", spellSoulfireOracle, false)
	}
	victim := effectstest.PushVanillaCreature(g, g.Seats[1].ID, "Wall", 0, 9)
	foray = effectstest.CastCatalogSpell(t, g, "Foray of Orcs", "Sorcery", spellForayOracle, nil)
	effectstest.B04WaitForPick(t, g, me.ID)
	if err := g.ResolvePickTarget(effectstest.LatestPickTarget(g, me.ID).ID, me.ID, game.TargetRef{Kind: game.TargetCard, ID: victim}); err != nil {
		t.Fatal(err)
	}
	return g, master, foray
}

func TestASpellsOwnReflexiveDamageKeepsItsLifelink(t *testing.T) {
	for _, tc := range []struct {
		name     string
		soulfire bool
		then     func(t *testing.T, g *game.Game, master, foray uuid.UUID) *game.Game
		gained   int
	}{
		{"Soulfire Grand Master", true, nil, 2},
		{"without it", false, nil, 0},
		{"after a restore", true, func(t *testing.T, g *game.Game, _, _ uuid.UUID) *game.Game {
			return effectstest.RestoreThroughJSON(t, g)
		}, 2},
		{"the Grand Master gone", true, func(t *testing.T, g *game.Game, master, _ uuid.UUID) *game.Game {
			effectstest.KillCreature(t, g, g.Seats[0].ID, master)
			return g
		}, 2},
		{"the card exiled from the graveyard", true, func(t *testing.T, g *game.Game, _, foray uuid.UUID) *game.Game {
			if err := g.MoveCardByID(game.ZoneRef{Kind: game.ZoneGraveyard, Owner: g.Seats[0].ID}, game.ZoneRef{Kind: game.ZoneExile}, foray); err != nil {
				t.Fatal(err)
			}
			return g
		}, 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g, master, foray := forayWaiting(t, tc.soulfire)
			if tc.then != nil {
				g = tc.then(t, g, master, foray)
			}
			life := g.Seats[0].Life
			effectstest.PassPriorityAroundTable(t, g)
			if got := g.Seats[0].Life - life; got != tc.gained {
				t.Errorf("gained %d, want %d", got, tc.gained)
			}
		})
	}
}
