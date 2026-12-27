package aiseat_test

import (
	"bytes"
	"context"
	"math"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	_ "github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// host_trigger_bot_test.go — #7669: Config.PriceHostTriggers on the real
// cards, the real view and the real enumerator: which of the bot's
// creatures the first equip goes on.

type hostTriggerEquipment struct{ name, oracle, typeLine string }

var (
	swordOfTheAnimist = hostTriggerEquipment{"Sword of the Animist", "d79cbc61-6c15-48ea-bbba-3cffb819ccba", "Legendary Artifact — Equipment"}
	mageSlayer        = hostTriggerEquipment{"Mage Slayer", "db444262-c40f-4c80-9d14-265c32f77cf1", "Artifact — Equipment"}
	swordOfFireAndIce = hostTriggerEquipment{"Sword of Fire and Ice", "2ccdc60a-49a9-44b9-a7af-0ebf18b26785", "Artifact — Equipment"}
	roguesGloves      = hostTriggerEquipment{"Rogue's Gloves", "308d7868-49f9-47a3-a7b1-4b0332d610f1", "Artifact — Equipment"}
	fiendlash         = hostTriggerEquipment{"Fiendlash", "2d21dc80-2900-4dc3-9657-f17b50716481", "Artifact — Equipment"}
)

// equipPrices is the policy's price of each equip of e, by host name, in the
// active seat's main phase. The bot's creatures are mine and each other
// seat has theirs.
func equipPrices(t *testing.T, cfg heuristic.Config, e hostTriggerEquipment, mine []game.Card, theirs ...game.Card) map[string]float64 {
	t.Helper()
	g := newSettledTable(t, 7669)
	advanceToStep(t, g, game.StepPrecombatMain)
	me := g.Seats[g.Turn.ActiveSeat]
	sword := uuid.New()
	names := map[string]string{}
	g.WithWriteLock(func() {
		put := func(c game.Card, owner *game.Player) {
			if c.InstanceID == uuid.Nil {
				c.InstanceID = uuid.New()
			}
			c.Owner, c.Controller = owner.ID, owner.ID
			c.AddKnowersAll(seatIDs(g))
			g.Battlefield.PushTop(c)
			names[c.InstanceID.String()] = c.Name
		}
		for _, p := range g.Seats {
			p.Hand.Cards = nil
			if p.ID != me.ID {
				for _, c := range theirs {
					put(c, p)
				}
			}
		}
		for _, c := range mine {
			put(c, me)
		}
		put(game.Card{InstanceID: sword, Name: e.name, OracleID: e.oracle, TypeLine: e.typeLine}, me)
		for range 5 {
			put(game.Card{Name: "Mountain", TypeLine: "Basic Land — Mountain"}, me)
		}
	})
	g.BumpLayerVersionForTest()
	moves := legal.EnumerateFor(g, me.ID)
	in := aiseat.Input{View: protocol.ViewOfGameFor(g, me.ID.String()), Seat: me.ID, Moves: moves}
	out := map[string]float64{}
	for _, c := range heuristic.NewWithConfig(cfg).Rank(context.Background(), in) {
		mv := moves[c.Index]
		if mv.Source != sword || mv.Type != legal.TypeActivateAbility {
			continue
		}
		for id, name := range names {
			if id != sword.String() && containsID(mv.Params, id) {
				out[name] = c.Value
			}
		}
	}
	if len(out) != len(mine) {
		t.Fatalf("priced equips %v, want one for each of %d hosts", out, len(mine))
	}
	return out
}

func containsID(params []byte, id string) bool { return bytes.Contains(params, []byte(id)) }

func hostCreature(name string, power, toughness int, sick bool, keywords ...string) game.Card {
	return game.Card{Name: name, TypeLine: "Creature — Bear", ManaCost: "{2}{G}", Colors: []string{"G"},
		Power: power, Toughness: toughness, SummonedThisTurn: sick, Keywords: keywords}
}

func hostTriggersOff() heuristic.Config {
	c := heuristic.DefaultConfig()
	c.PriceHostTriggers = false
	return c
}

func TestTheFirstEquipReadsTheHostsTrigger(t *testing.T) {
	ground := []game.Card{hostCreature("Wall of a Bear", 4, 6, false)}
	for name, tc := range map[string]struct {
		equipment    hostTriggerEquipment
		mine, theirs []game.Card
		better       string
		worse        string
		// tied: the static rows alone say nothing between the two.
		tied bool
	}{
		"Mage Slayer, which has no static row, goes on the creature that can attack": {
			equipment: mageSlayer, better: "Ready", worse: "Fresh", tied: true,
			mine: []game.Card{hostCreature("Fresh", 5, 5, true), hostCreature("Ready", 3, 3, false)},
		},
		"Sword of the Animist goes on the creature that can attack": {
			equipment: swordOfTheAnimist, better: "Ready", worse: "Fresh",
			mine: []game.Card{hostCreature("Fresh", 5, 5, true), hostCreature("Ready", 3, 3, false)},
		},
		"Rogue's Gloves go on the creature that connects": {
			equipment: roguesGloves, better: "Flier", worse: "Ground", tied: true, theirs: ground,
			mine: []game.Card{hostCreature("Ground", 3, 3, false), hostCreature("Flier", 1, 1, false, "flying")},
		},
		"Sword of Fire and Ice goes on the creature that connects": {
			equipment: swordOfFireAndIce, better: "Flier", worse: "Ground", theirs: ground,
			mine: []game.Card{hostCreature("Ground", 3, 3, false), hostCreature("Flier", 1, 1, false, "flying")},
		},
	} {
		t.Run(name, func(t *testing.T) {
			on := equipPrices(t, heuristic.DefaultConfig(), tc.equipment, tc.mine, tc.theirs...)
			off := equipPrices(t, hostTriggersOff(), tc.equipment, tc.mine, tc.theirs...)
			if on[tc.better] <= on[tc.worse] {
				t.Errorf("prices %v: want %s over %s", on, tc.better, tc.worse)
			}
			if on[tc.better]-on[tc.worse] <= off[tc.better]-off[tc.worse] {
				t.Errorf("the trigger does not widen the gap: on %v, off %v", on, off)
			}
			if tc.tied && off[tc.better] != off[tc.worse] {
				t.Errorf("with the switch off the prices are %v, want a tie", off)
			}
			// Whether to equip at all is unchanged.
			if math.Abs(on[tc.better]-off[tc.better]) > 1e-9 {
				t.Errorf("the best host is priced %.4f, %.4f without the switch", on[tc.better], off[tc.better])
			}
		})
	}
}

// Fiendlash's row watches damage dealt TO its creature: no trigger of the
// host's combat, so nothing moves.
func TestAnEquipmentWithNoHostTriggerIsPricedAsBefore(t *testing.T) {
	mine := []game.Card{hostCreature("Fresh", 5, 5, true), hostCreature("Ready", 3, 3, false), hostCreature("Flier", 1, 1, false, "flying")}
	theirs := hostCreature("Wall of a Bear", 4, 6, false)
	on := equipPrices(t, heuristic.DefaultConfig(), fiendlash, mine, theirs)
	off := equipPrices(t, hostTriggersOff(), fiendlash, mine, theirs)
	for name, v := range off {
		if on[name] != v {
			t.Errorf("%s is priced %.4f, %.4f without the switch", name, on[name], v)
		}
	}
}

// #8338: Delver's Torch's row ventures, so its first equip onto a creature
// that can attack this turn gains the venture over the flat trigger price,
// and more than on one that can't.
func TestDelversTorchsEquipReadsItsVenture(t *testing.T) {
	torch := hostTriggerEquipment{"Delver's Torch", "a1c8b833-8c74-4f95-8a47-1dd41ef99361", "Artifact — Equipment"}
	mine := []game.Card{hostCreature("Fresh", 3, 3, true), hostCreature("Ready", 3, 3, false)}
	off := heuristic.DefaultConfig()
	off.PriceVentureConditions = false
	with, without := equipPrices(t, heuristic.DefaultConfig(), torch, mine), equipPrices(t, off, torch, mine)
	ready, fresh := with["Ready"]-without["Ready"], with["Fresh"]-without["Fresh"]
	if ready <= fresh+0.01 {
		t.Errorf("the venture adds %.2f on the creature that can attack and %.2f on the one that can't; want more on the first", ready, fresh)
	}
}
