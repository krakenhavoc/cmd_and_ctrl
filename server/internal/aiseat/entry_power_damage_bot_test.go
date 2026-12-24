package aiseat_test

import (
	"context"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// entry_power_damage_bot_test.go plays #7381's judged42 window
// (judged-64736e7c-1923-s1) through the real catalog and engine: Satya,
// Aetherflux Genius attacks, its trigger copies Pyrogoyf, and the copy's
// entry deals its power to the opponent on 3 life.

const (
	satyaOracle    = "ce8af7dd-49df-4419-9776-4157efc60b0f"
	pyrogoyfOracle = "7fd7457a-388d-4cca-a7cf-86b4ea922037"
)

// satyaTable is a four-seat table in the bot's declare attackers step: a
// ready Satya, a tapped Pyrogoyf (6/7 off six card types in graveyards)
// and a tapped 7/7 with no trigger, a bigger body to copy. The first
// opponent is on life, the others on 40, each behind three 10/10s.
func satyaTable(t *testing.T, life int) (g *game.Game, me, prey uuid.UUID) {
	t.Helper()
	g = newSettledFourSeatTable(t, 7381)
	advanceToStep(t, g, game.StepBeginCombat)
	active := g.Turn.ActiveSeat
	bot := g.Seats[active]
	opp := g.Seats[(active+1)%4]
	g.WithWriteLock(func() {
		for _, s := range g.Seats {
			s.Hand.Cards = nil
			s.Command.Cards = nil
		}
		put := func(owner uuid.UUID, name, oracle, line string, p, tough int, tapped bool) {
			known := map[uuid.UUID]bool{}
			for _, s := range g.Seats {
				known[s.ID] = true
			}
			g.Battlefield.PushTop(game.Card{InstanceID: uuid.New(), Name: name, OracleID: oracle, TypeLine: line,
				ManaCost: "{4}", Power: p, Toughness: tough, Tapped: tapped, Owner: owner, Controller: owner, KnownBy: known})
		}
		put(bot.ID, "Satya, Aetherflux Genius", satyaOracle, "Legendary Creature — Human Artificer", 3, 5, false)
		put(bot.ID, "Pyrogoyf", pyrogoyfOracle, "Creature — Lhurgoyf", 0, 1, true)
		put(bot.ID, "Big Beast", "", "Creature — Beast", 7, 7, true)
		for _, s := range g.Seats {
			for i := 0; i < 3 && s.ID != bot.ID; i++ {
				put(s.ID, "Guard Wurm", "", "Creature — Wurm", 10, 10, false)
			}
		}
		for i, line := range []string{"Artifact", "Creature — Elf", "Enchantment", "Instant", "Land", "Sorcery"} {
			bot.Graveyard.PushTop(game.Card{InstanceID: uuid.New(), Name: "Spent " + string(rune('A'+i)), TypeLine: line,
				Owner: bot.ID, Controller: bot.ID})
		}
		opp.Life = life
	})
	g.BumpLayerVersionForTest()
	advanceToStep(t, g, game.StepDeclareAttackers)
	return g, bot.ID, opp.ID
}

// playAttack answers every window the bot has until its trigger and what
// it fires have resolved, and returns what it did.
func playAttack(t *testing.T, g *game.Game, pol aiseat.Policy, me uuid.UUID) []string {
	t.Helper()
	var did []string
	for step := 0; step < 60 && g.Turn.Step == game.StepDeclareAttackers; step++ {
		for _, s := range g.Seats {
			moves := legal.EnumerateFor(g, s.ID)
			if len(moves) == 0 {
				continue
			}
			in := aiseat.Input{View: protocol.ViewOfGameFor(g, s.ID.String()), Seat: s.ID, Moves: moves}
			d, err := pol.Decide(context.Background(), in)
			if err != nil || d.Index < 0 {
				t.Fatalf("step %d: %v %+v", step, err, d)
			}
			if s.ID == me && moves[d.Index].Kind != legal.KindPass {
				did = append(did, moves[d.Index].Label+" | "+d.Reason)
			}
			dispatchMove(t, g, moves[d.Index])
			break
		}
	}
	return did
}

// The whole line, not only the attack: the bot attacks the low seat, copies
// Pyrogoyf rather than the bigger Beast and aims the damage at the player.
// Without AttackCopyKill Satya stays home; without PriceEntryPowerDamage
// both 6s go at a 10/10 and the seat on 6 lives. #6719's PickByOutcome
// prices the same damage from the row's target entry, so it goes off too.
func TestSatyaCopiesPyrogoyfForTheKill(t *testing.T) {
	for _, tc := range []struct {
		name string
		life int
		off  func(*heuristic.Config)
		dies bool
	}{
		{"3 life", 3, func(*heuristic.Config) {}, true},
		{"6 life", 6, func(*heuristic.Config) {}, true},
		{"3 life without the attack", 3, func(c *heuristic.Config) { c.AttackCopyKill = false }, false},
		{"6 life without the damage's price", 6, func(c *heuristic.Config) { c.PriceEntryPowerDamage, c.PickByOutcome = false, false }, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g, me, prey := satyaTable(t, tc.life)
			cfg := heuristic.DefaultConfig()
			tc.off(&cfg)
			did := playAttack(t, g, heuristic.NewWithConfig(cfg), me)
			for _, s := range g.Seats {
				if s.ID == prey && s.Eliminated != tc.dies {
					t.Errorf("the seat died: %v, want %v; the bot did:\n%s", s.Eliminated, tc.dies, strings.Join(did, "\n"))
				}
			}
		})
	}
}
