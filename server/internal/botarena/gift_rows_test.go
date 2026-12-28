package botarena_test

import (
	"bytes"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// #9522 on a real engine: an ability that helps "target creature" is
// never aimed at an opponent's creature, from any zone. Each of these was
// priced as removal of the Hydra it would have grown.
func TestAGiftAbilityIsNotAimedAtAnOpponentsCreature(t *testing.T) {
	for _, tc := range []struct {
		name, types string
		zone        game.ZoneKind
		step        game.Step
	}{
		{"Agent of Kotis", "Creature — Human Rogue", game.ZoneGraveyard, game.StepPrecombatMain},      // renew
		{"Alchemist's Assistant", "Creature — Monkey", game.ZoneGraveyard, game.StepPrecombatMain},    // renew, a keyword counter
		{"Deadbridge Goliath", "Creature — Insect", game.ZoneGraveyard, game.StepPrecombatMain},       // scavenge
		{"Burrenton Bombardier", "Creature — Kithkin Soldier", game.ZoneHand, game.StepPrecombatMain}, // reinforce
		{"Explorer's Cache", "Artifact", game.ZoneBattlefield, game.StepPrecombatMain},                // moves a counter
		{"Explorer's Cache", "Artifact", game.ZoneBattlefield, game.StepPostcombatMain},               // with leftover mana
		{"Tawnos's Weaponry", "Artifact", game.ZoneBattlefield, game.StepPrecombatMain},               // while it stays tapped
	} {
		t.Run(tc.name, func(t *testing.T) {
			tb := newRootcastTable(t, 2)
			tb.me.Hand.Cards = nil
			c := game.Card{Name: tc.name, TypeLine: tc.types, OracleID: oracleOf(t, tc.name), Power: 2, Toughness: 2,
				Counters: map[string]int{game.CounterPlusOne: 2}}
			put := func(z *game.Zone, c game.Card) uuid.UUID {
				c.InstanceID, c.Owner, c.Controller = uuid.New(), tb.me.ID, tb.me.ID
				c.KnownBy = map[uuid.UUID]bool{}
				for _, s := range tb.g.Seats {
					c.KnownBy[s.ID] = true
				}
				z.PushTop(c)
				return c.InstanceID
			}
			for _, land := range []string{"Island", "Swamp", "Plains", "Forest"} {
				put(tb.g.Battlefield, game.Card{Name: land, TypeLine: "Basic Land — " + land})
				put(tb.g.Battlefield, game.Card{Name: land, TypeLine: "Basic Land — " + land})
			}
			// A small creature is the cheapest gift: with the turn's mana
			// about to be lost, leftover mana bought it.
			for i := range tb.g.Battlefield.Cards {
				if c := &tb.g.Battlefield.Cards[i]; c.Controller != tb.me.ID && c.Power > 8 {
					c.Power, c.Toughness = 1, 1
				}
			}
			for tb.g.Turn.Step != tc.step {
				if _, err := tb.g.AdvanceStep(); err != nil {
					t.Fatal(err)
				}
			}
			zone := map[game.ZoneKind]*game.Zone{game.ZoneGraveyard: tb.me.Graveyard, game.ZoneHand: tb.me.Hand, game.ZoneBattlefield: tb.g.Battlefield}[tc.zone]
			src := put(zone, c)

			pol := heuristic.New()
			in := aiseat.Input{View: protocol.FilterViewFor(protocol.ViewOfGame(tb.g), tb.me.ID.String()), Seat: tb.me.ID}
			all := legal.EnumerateForWithOptions(tb.g, tb.me.ID, legal.Options{OrderTargets: pol.TargetOrder(in)})
			own, theirs := 0, 0
			// Only a gift to the opponent, or a pass.
			for _, m := range all {
				switch {
				case m.Kind == legal.KindPass:
					in.Moves = append(in.Moves, m)
				case m.Source == src && m.Kind == legal.KindActivate:
					if aimsAtTheirs(tb, m) {
						theirs++
						in.Moves = append(in.Moves, m)
					} else {
						own++
					}
				}
			}
			if own == 0 || theirs == 0 {
				t.Fatalf("%d offers at the bot's creatures and %d at the opponent's, want both", own, theirs)
			}
			d, err := pol.Decide(t.Context(), in)
			if err != nil {
				t.Fatal(err)
			}
			if m := in.Moves[d.Index]; m.Kind != legal.KindPass {
				t.Errorf("the bot chose %q (%s), want a pass", m.Label, d.Reason)
			}
		})
	}
}

// aimsAtTheirs reports whether m targets an opponent's permanent.
func aimsAtTheirs(tb rootcastTable, m legal.Move) bool {
	for _, c := range tb.g.Battlefield.Cards {
		if c.Controller != tb.me.ID && bytes.Contains(m.Params, []byte(c.InstanceID.String())) {
			return true
		}
	}
	return false
}

func oracleOf(t *testing.T, name string) string {
	t.Helper()
	for s := range effects.Each() {
		if s.Name == name {
			return s.OracleID
		}
	}
	t.Fatalf("%s is not in the catalog", name)
	return ""
}
