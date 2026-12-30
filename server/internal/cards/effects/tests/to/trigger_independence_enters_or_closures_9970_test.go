package teststo

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_enters_or_closures_9970_test.go — #9970's
// precon rows: "When(ever) this enters or …" written as a closure, or
// through ThisEntersOrYourUpkeep, so #9969's pointer check couldn't read
// them. Once the permanent was in play, a token entering beside it asked
// (data151's seed 15110701, turn 6: Hazel's Brewmaster beside Yuma's
// Plant Warrior and Dunes of the Dead's Zombie).

var d151EntersOrRows = [][3]string{
	{"Hazel's Brewmaster", "Creature — Squirrel Warlock", "e8180024-1979-4677-9a0d-e08d4b7c825a"},
	{"Stitcher's Supplier", "Creature — Zombie", "7fd61a18-6e4f-40c5-aa00-3d101ec1ec82"},
	{"Unshakable Tail", "Creature — Zombie Detective", "3d28e89d-d5e2-46b1-8dd2-d808b78f08fe"},
	{"Rendmaw, Creaking Nest", "Legendary Artifact Creature — Scarecrow", "2207fb3f-45a1-401b-99e9-f75723495c3f"},
}

// Each is already on the battlefield, so Beskir Shieldmate's Warrior
// can't trigger it, and the Warrior beside Blood Artist's drain gives the
// same game in every order. Unshakable Tail still asks here, for its
// other half: its "a creature card is put into your graveyard from your
// library" row reads the token's zone move (#9874), which OwnEntry
// doesn't cover. Rendmaw's land-play watch declares LandPlaysOnly, read
// with its own entry (#8680), so it no longer does.
func TestATokenEnteringBesideAnEntersOrClosureRowDoesNotAsk(t *testing.T) {
	for _, row := range [][3]string{d151EntersOrRows[0], d151EntersOrRows[1], d151EntersOrRows[3]} {
		g := t75ShieldmateDies(t, row)
		me, opp := g.Seats[0], g.Seats[1]
		life, oppLife := me.Life, opp.Life
		if ch := t61Settle(t, g); ch != nil {
			t.Errorf("Beskir Shieldmate's Warrior and Blood Artist's drain beside %s asked: %q", row[0], ch.TriggerOrderWhy)
			continue
		}
		if me.Life != life+1 || opp.Life != oppLife-1 {
			t.Errorf("%s: life %d → %d and %d → %d, want +1 and -1", row[0], life, me.Life, oppLife, opp.Life)
		}
	}
}

func TestEntersOrClosureRowsDeclareTheirOwnEntry(t *testing.T) {
	for _, row := range d151EntersOrRows {
		d := effects.Defs[row[2]]
		if d == nil {
			t.Fatalf("%s: no catalog definition", row[0])
		}
		for i, r := range d.Triggered {
			if len(r.Watches) < 2 || r.Watches[0] != game.EventETB {
				continue
			}
			if !r.OwnEntry {
				t.Errorf("%s row %d watches %v without OwnEntry", row[0], i, r.Watches)
			}
			if r.Enters {
				t.Errorf("%s row %d sets Enters: the bot would read it as used up on the battlefield", row[0], i)
			}
		}
	}
}

func TestIsWhenThisEntersOrRowReadsTheSharedConditions(t *testing.T) {
	for _, c := range []struct {
		name string
		row  game.TriggeredAbility
	}{
		{"ThisEntersOrYourUpkeep", game.TriggeredAbility{Watches: []game.EventKind{game.EventETB, game.EventBeginUpkeep}, AppliesTo: effects.ThisEntersOrYourUpkeep}},
		{"ThisEntersOrYourFirstMain", game.TriggeredAbility{Watches: []game.EventKind{game.EventETB, game.EventBeginPrecombatMain}, AppliesTo: effects.ThisEntersOrYourFirstMain}},
	} {
		if !effects.IsWhenThisEntersOrRow(c.row) {
			t.Errorf("%s: IsWhenThisEntersOrRow = false, want true", c.name)
		}
	}
}
