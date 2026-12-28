package teststo

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_order_cast_closures_trig109_test.go — #8813, from the trig109
// audit of spell-cast triggers. Fifteen "whenever you cast" rows were
// closures: a self-pump, an untap of the source, a ping of each opponent
// or a counter on the source, and Papalymo Totolymo's shared "1 damage to
// each opponent and you gain 1 life" helper. Beside any other cast trigger a player on
// "when it matters" was asked to order them, though every such prompt
// left the same board both ways. Each now resolves through the declared
// step prowess, Thermo-Alchemist or Primal Amulet already use, so the
// check can read it.

const (
	t109YoungPyromancer = "5fac139a-07d3-4e6c-98e3-d98b199f7a6f"
	t109BeastWhisperer  = "5da7eea8-bb9e-47ce-a554-8a1ee058bd7a"
	t109Divination      = "273b339c-964b-4a18-8eb5-ceb8abcdfd9e"
	t109GrizzlyBears    = "14c8f55d-d177-4c25-a931-ebeb9e6062a0"
	t109Ornithopter     = "a3a98bc9-caa0-49b7-951c-fe4e4f54e4ba"
)

// What the row does to its own permanent, or to the table.
type t109Want int

const (
	t109Pump t109Want = iota
	t109Untap
	t109PumpAndUntap
	t109PingEachOpponent
	t109PingAndGain
	t109ChargeCounter
)

// Which other cast trigger it sits beside, and the spell that triggers both.
type t109Beside int

const (
	// Young Pyromancer, and Divination (a blue sorcery).
	t109PyromancerDivination t109Beside = iota
	// Beast Whisperer, and Ornithopter (a colorless artifact creature).
	t109WhispererOrnithopter
	// Beast Whisperer, and Grizzly Bears (a green creature).
	t109WhispererBears
)

var t109Rows = []struct {
	name, typeLine, oracle string
	p, t                   int
	beside                 t109Beside
	want                   t109Want
	power, toughness       int
}{
	{"Kozilek's Sentinel", "Creature — Eldrazi Drone", "86ae05d6-f1ba-456d-bbc0-f35cd0d0537d", 1, 4, t109WhispererOrnithopter, t109Pump, 1, 0},
	{"Sky Scourer", "Creature — Eldrazi Drone", "d816df03-c79b-4c63-913f-41b38afc173c", 1, 2, t109WhispererOrnithopter, t109Pump, 1, 0},
	{"Fire Urchin", "Creature — Elemental", "4000e119-3372-431c-bc3a-0db0639311ce", 1, 3, t109PyromancerDivination, t109Pump, 1, 0},
	{"Sky Theater Strix", "Creature — Bird", "99e96711-90ea-4f6b-a92d-d8ddd06e8750", 1, 2, t109PyromancerDivination, t109Pump, 1, 0},
	{"Umara Mystic", "Creature — Merfolk Wizard", "e1c33cfe-1d48-463d-83bb-111374505194", 1, 3, t109PyromancerDivination, t109Pump, 2, 0},
	{"Kiln Fiend", "Creature — Elemental Beast", "eac8c196-8477-4b79-9875-21afa1e61708", 1, 2, t109PyromancerDivination, t109Pump, 3, 0},
	{"Charmbreaker Devils", "Creature — Devil", "1b9df437-6988-4ddc-80c4-893e11076067", 4, 4, t109PyromancerDivination, t109Pump, 4, 0},
	{"Black Bolt, Inhuman King", "Legendary Creature — Inhuman Noble Hero", "a30f30e3-dbbf-4cb2-b3d0-76f57dffb2dd", 3, 3, t109PyromancerDivination, t109Pump, 2, 2},
	{"Dwarven Patrol", "Creature — Dwarf", "4369adc8-d8e0-4d51-b2a9-7e4a8dfd9f8f", 4, 2, t109PyromancerDivination, t109Untap, 0, 0},
	{"Nettle Drone", "Creature — Eldrazi Drone", "cc4e8b8e-f615-4842-84c5-d6154986b666", 3, 1, t109WhispererOrnithopter, t109Untap, 0, 0},
	{"Traxos, Scourge Eternal", "Legendary Artifact Creature — Dragon Construct", "acf4abde-4034-4fcf-b531-78c935aecd8c", 5, 4, t109WhispererBears, t109Untap, 0, 0},
	{"Unruly Catapult", "Artifact Creature — Construct", "b2b0a5d0-0084-43a4-b6dc-e893ef42cdb7", 0, 4, t109PyromancerDivination, t109Untap, 0, 0},
	{"Blistercoil Weird", "Creature — Weird", "bf9b24e1-60d4-4739-808a-535336e191c2", 1, 1, t109PyromancerDivination, t109PumpAndUntap, 1, 1},
	{"Exalted Flamer of Tzeentch", "Creature — Demon", "6591a589-deb4-462f-a4f1-f6261f3433c3", 2, 4, t109PyromancerDivination, t109PingEachOpponent, 0, 0},
	{"Papalymo Totolymo", "Legendary Creature — Dwarf Wizard", "334e83cd-b513-4bd4-89a2-86875667e6c4", 1, 2, t109PyromancerDivination, t109PingAndGain, 0, 0},
	{"Firemind's Research", "Enchantment", "edac6c23-cff5-4ee2-9227-756b1dc6ab0c", 0, 0, t109PyromancerDivination, t109ChargeCounter, 0, 0},
}

func t109Card(g *game.Game, id uuid.UUID) game.Card {
	var out game.Card
	g.ReadSnapshot(func() {
		for _, c := range g.Battlefield.Cards {
			if c.InstanceID == id {
				out = c
			}
		}
	})
	return out
}

// Each row beside another cast trigger: no order prompt, and both
// resolve.
func TestCastTriggerClosuresDeclareTheirStepsTrig109(t *testing.T) {
	for _, r := range t109Rows {
		t.Run(r.name, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			me := g.Seats[g.Turn.ActiveSeat]
			for _, p := range g.Seats {
				p.TriggerOrder = game.TriggerOrderWhenItMatters
				effectstest.AuraSeedLibrary(p, 10)
			}
			for g.Turn.Step != game.StepPrecombatMain {
				if _, err := g.AdvanceStep(); err != nil {
					t.Fatalf("AdvanceStep: %v", err)
				}
			}
			var id uuid.UUID
			if r.typeLine == "Enchantment" {
				id = effectstest.PushCatalogPermanent(g, me.ID, r.name, r.typeLine, r.oracle, false)
			} else {
				id = t109Creature(g, me.ID, r.name, r.typeLine, r.oracle, r.p, r.t)
			}
			spell := game.Card{InstanceID: uuid.New(), Owner: me.ID, Controller: me.ID}
			switch r.beside {
			case t109PyromancerDivination:
				t109Creature(g, me.ID, "Young Pyromancer", "Creature — Human Shaman", t109YoungPyromancer, 2, 1)
				spell.Name, spell.TypeLine, spell.OracleID, spell.Colors = "Divination", "Sorcery", t109Divination, []string{"U"}
			case t109WhispererOrnithopter:
				t109Creature(g, me.ID, "Beast Whisperer", "Creature — Elf Druid", t109BeastWhisperer, 2, 3)
				spell.Name, spell.TypeLine, spell.OracleID = "Ornithopter", "Artifact Creature — Thopter", t109Ornithopter
			case t109WhispererBears:
				t109Creature(g, me.ID, "Beast Whisperer", "Creature — Elf Druid", t109BeastWhisperer, 2, 3)
				spell.Name, spell.TypeLine, spell.OracleID, spell.Colors = "Grizzly Bears", "Creature — Bear", t109GrizzlyBears, []string{"G"}
			}
			if r.want == t109Untap || r.want == t109PumpAndUntap {
				g.WithWriteLock(func() {
					for i := range g.Battlefield.Cards {
						if g.Battlefield.Cards[i].InstanceID == id {
							g.Battlefield.Cards[i].Tapped = true
						}
					}
				})
			}
			before := t109Card(g, id)
			p0, t0 := before.CurrentPower(), before.CurrentToughness()
			lives := map[uuid.UUID]int{}
			for _, p := range g.Seats {
				lives[p.ID] = p.Life
			}
			hand := len(me.Hand.Cards)
			me.Hand.PushTop(spell)
			if err := g.CastSpell(me.ID, spell.InstanceID, game.CastSpellParams{}); err != nil {
				t.Fatalf("CastSpell %s: %v", spell.Name, err)
			}
			if ch := t8616Settle(t, g); ch != nil {
				t.Fatalf("asked to order the batch: %q", ch.TriggerOrderWhy)
			}
			// The other trigger resolved: Young Pyromancer's Elemental, or
			// Beast Whisperer's card (the spell left the hand, the draw
			// came back).
			if r.beside == t109PyromancerDivination {
				if !effectstest.OnBattlefieldByName(g, "Elemental") {
					t.Error("Young Pyromancer made no Elemental")
				}
			} else if got := len(me.Hand.Cards); got != hand+1 {
				t.Errorf("hand %d after Beast Whisperer's draw, want %d", got, hand+1)
			}
			after := t109Card(g, id)
			switch r.want {
			case t109Pump, t109PumpAndUntap:
				if dp, dt := after.CurrentPower()-p0, after.CurrentToughness()-t0; dp != r.power || dt != r.toughness {
					t.Errorf("%s got +%d/+%d, want +%d/+%d", r.name, dp, dt, r.power, r.toughness)
				}
			}
			switch r.want {
			case t109Untap, t109PumpAndUntap:
				if after.Tapped {
					t.Errorf("%s is still tapped", r.name)
				}
			case t109PingEachOpponent, t109PingAndGain:
				for _, p := range g.Seats {
					want := lives[p.ID] - 1
					if p.ID == me.ID {
						want = lives[p.ID]
						if r.want == t109PingAndGain {
							want++
						}
					}
					if p.Life != want {
						t.Errorf("seat %s at %d life, want %d", p.Name, p.Life, want)
					}
				}
			case t109ChargeCounter:
				if n := after.Counters[game.CounterCharge]; n != 1 {
					t.Errorf("%d charge counters, want 1", n)
				}
			}
		})
	}
}

func t109Creature(g *game.Game, owner uuid.UUID, name, typeLine, oracle string, p, tough int) uuid.UUID {
	id := effectstest.PushCatalogPermanent(g, owner, name, typeLine, oracle, false)
	g.WithWriteLock(func() {
		for i := range g.Battlefield.Cards {
			if g.Battlefield.Cards[i].InstanceID == id {
				g.Battlefield.Cards[i].Power, g.Battlefield.Cards[i].Toughness = p, tough
			}
		}
	})
	return id
}
