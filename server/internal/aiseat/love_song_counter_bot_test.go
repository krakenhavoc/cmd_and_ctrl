package aiseat_test

import (
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	_ "github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// love_song_counter_bot_test.go — #7431, whole-engine: the real catalog
// Love Song of Night and Day, the real enumerator, view and heuristic.
//
// Chapter III puts a +1/+1 counter on each of up to two target
// creatures. Its clause declared neither Beneficial nor Harmful, and its
// summary ("a +1/+1 counter on each of up to two creatures") is not the
// wording #7098's reader knows, so the pick was priced as removal and a
// counter went on an opponent's Hydra Omnivore (judged41's window
// judged-7ad67a21-1842-s0, seed 7471301, round 18). The clause is now
// Beneficial, and Config.PriceBeneficialPicks puts both counters on the
// bot's own creatures.
//
// Not behind AISEAT_GAME_TESTS: one counter, milliseconds.

const botLoveSongOracle = "9b87b4cd-4fb9-4bb3-b4c0-de1fcc6f44a2"

func TestHeuristicPutsLoveSongsChapterThreeCountersOnItsOwnCreatures(t *testing.T) {
	for _, on := range []bool{true, false} {
		name := "price on"
		if !on {
			name = "price off"
		}
		t.Run(name, func(t *testing.T) {
			g := newSettledTable(t, 7431)
			advanceToStep(t, g, game.StepPrecombatMain)
			me := g.Seats[g.Turn.ActiveSeat]
			them := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
			everyone := seatIDs(g)
			saga := game.Card{InstanceID: uuid.New(), Name: "Love Song of Night and Day", OracleID: botLoveSongOracle,
				TypeLine: "Enchantment — Saga", ManaCost: "{2}{W}", Colors: []string{"W"},
				Owner: me.ID, Controller: me.ID, Counters: map[string]int{game.CounterLore: 2}}
			// The window's board: the bot's Gravewaker (5/5 flying) and
			// Twinblade Assassins at home, an opponent's Hydra Omnivore.
			mine1 := game.Card{InstanceID: uuid.New(), Name: "Test Gravewaker", TypeLine: "Creature — Bird Spirit",
				ManaCost: "{4}{B}{B}", Power: 5, Toughness: 5, Keywords: []string{"flying"}, Owner: me.ID, Controller: me.ID}
			mine2 := game.Card{InstanceID: uuid.New(), Name: "Test Assassins", TypeLine: "Creature — Elf Assassin",
				ManaCost: "{3}{B}{G}", Power: 5, Toughness: 4, Owner: me.ID, Controller: me.ID}
			hydra := game.Card{InstanceID: uuid.New(), Name: "Test Hydra", TypeLine: "Creature — Hydra",
				ManaCost: "{4}{G}{G}", Power: 8, Toughness: 8, Owner: them.ID, Controller: them.ID}
			g.WithWriteLock(func() {
				for _, s := range g.Seats {
					s.Hand.Cards = nil
					s.Command.Cards = nil
				}
				for _, c := range []*game.Card{&saga, &mine1, &mine2, &hydra} {
					c.AddKnowersAll(everyone)
					g.Battlefield.PushTop(*c)
				}
			})
			g.BumpLayerVersionForTest()

			// The precombat main's lore counter (CR 714.3b) is already
			// past, so put the third one on as the turn-based action would.
			if err := g.AddCounter(saga.InstanceID, game.CounterLore, 1); err != nil {
				t.Fatalf("add the third lore counter: %v", err)
			}
			view := protocol.ViewOfGameFor(g, me.ID.String())
			beneficial := false
			for _, c := range view.PendingChoices {
				if c.Kind == "pick_target" && c.PickTarget != nil {
					beneficial = beneficial || c.PickTarget.Beneficial
				}
			}
			if !beneficial {
				t.Fatalf("chapter III's pick does not reach the bot's view as beneficial: %s", openChoices(g, me.ID))
			}

			cfg := heuristic.DefaultConfig()
			cfg.PriceBeneficialPicks = on
			took := strings.Join(driveChoices(t, g, heuristic.NewWithConfig(cfg), me.ID, 10), "|")
			hydraPicked := strings.Contains(took, "Test Hydra")
			if on {
				if hydraPicked {
					t.Errorf("a chapter III counter went on the opponent's Hydra; took %s", took)
				}
				if !strings.Contains(took, "Test Gravewaker") || !strings.Contains(took, "Test Assassins") {
					t.Errorf("the bot did not put both counters on its own creatures; took %s", took)
				}
			}
			if !on && !hydraPicked {
				t.Errorf("with PriceBeneficialPicks off the bot still left the Hydra alone; the test no longer shows the difference (took %s)", took)
			}
		})
	}
}

// TestHeuristicPutsRishkarsCountersOnItsOwnCreatures is #7431's wording
// side (Config.CounterPickReadsEachOf): Rishkar, Peema Renegade's enters
// trigger, "put a +1/+1 counter on each of up to two target creatures",
// declares no Beneficial either, and #7098's reader knew only "on (up to
// one) target creature". With the switch the counters go on the bot's
// own creatures; without it one went on the opponent's Hydra.
func TestHeuristicPutsRishkarsCountersOnItsOwnCreatures(t *testing.T) {
	const rishkarOracle = "761021ce-4559-464e-aa03-85c2fe78e267"
	for _, on := range []bool{true, false} {
		name := "reads each-of"
		if !on {
			name = "each-of blind"
		}
		t.Run(name, func(t *testing.T) {
			g := newSettledTable(t, 7432)
			advanceToStep(t, g, game.StepPrecombatMain)
			me := g.Seats[g.Turn.ActiveSeat]
			them := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
			everyone := seatIDs(g)
			rishkar := game.Card{InstanceID: uuid.New(), Name: "Rishkar, Peema Renegade", OracleID: rishkarOracle,
				TypeLine: "Legendary Creature — Elf Druid", ManaCost: "{2}{G}", Colors: []string{"G"},
				Power: 2, Toughness: 2, Owner: me.ID, Controller: me.ID, KnownBy: map[uuid.UUID]bool{me.ID: true}}
			mine := game.Card{InstanceID: uuid.New(), Name: "Test Assassins", TypeLine: "Creature — Elf Assassin",
				ManaCost: "{3}{B}{G}", Power: 5, Toughness: 4, Owner: me.ID, Controller: me.ID}
			hydra := game.Card{InstanceID: uuid.New(), Name: "Test Hydra", TypeLine: "Creature — Hydra",
				ManaCost: "{4}{G}{G}", Power: 8, Toughness: 8, Owner: them.ID, Controller: them.ID}
			g.WithWriteLock(func() {
				for _, s := range g.Seats {
					s.Hand.Cards = nil
					s.Command.Cards = nil
				}
				me.Hand.Cards = []game.Card{rishkar}
				for _, c := range []*game.Card{&mine, &hydra} {
					c.AddKnowersAll(everyone)
					g.Battlefield.PushTop(*c)
				}
			})
			g.BumpLayerVersionForTest()
			if err := g.MoveCardByID(game.ZoneRef{Kind: game.ZoneHand, Owner: me.ID}, game.ZoneRef{Kind: game.ZoneBattlefield}, rishkar.InstanceID); err != nil {
				t.Fatalf("Rishkar enters: %v", err)
			}

			cfg := heuristic.DefaultConfig()
			cfg.CounterPickReadsEachOf = on
			took := strings.Join(driveChoices(t, g, heuristic.NewWithConfig(cfg), me.ID, 10), "|")
			hydraPicked := strings.Contains(took, "Test Hydra")
			if on && (hydraPicked || !strings.Contains(took, "Test Assassins")) {
				t.Errorf("Rishkar's counters did not go on the bot's own creatures; took %s", took)
			}
			if !on && !hydraPicked {
				t.Errorf("with CounterPickReadsEachOf off the bot still left the Hydra alone; the test no longer shows the difference (took %s)", took)
			}
		})
	}
}
