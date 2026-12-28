package testst

import (
	"errors"
	"maps"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// this_permanent_came_back_test.go: "the number of quest counters on this
// enchantment", "damage equal to its power". An ability whose source left the
// battlefield reads it as it last existed there (CR 608.2h). A source whose
// card is back is no exception: what is back is a new object (CR 400.7).

// selfReader is a card whose ability reads its own counters or power.
type selfReader struct {
	name, typeLine, oracle string
	counters               map[string]int
	// stack puts the ability on the stack.
	stack func(t *testing.T, g *game.Game, me, opp *game.Player, id uuid.UUID)
	// result resolves it and says what came of the number.
	result func(t *testing.T, g *game.Game, me, opp *game.Player) int
	want   int
}

func selfReaders() []selfReader {
	lost := func(who func(me, opp *game.Player) *game.Player) func(*testing.T, *game.Game, *game.Player, *game.Player) int {
		return func(t *testing.T, g *game.Game, me, opp *game.Player) int {
			p := who(me, opp)
			was := p.Life
			effectstest.PassPriorityAroundTable(t, g)
			return was - p.Life
		}
	}
	mine := func(me, _ *game.Player) *game.Player { return me }
	theirs := func(_, opp *game.Player) *game.Player { return opp }
	onBear := func(name string) func(*testing.T, *game.Game, *game.Player, *game.Player) int {
		return func(t *testing.T, g *game.Game, _, _ *game.Player) int {
			effectstest.PassPriorityAroundTable(t, g)
			_, tough := effectstest.EffectivePTOf(t, g, effectstest.TmtB1Named(g, name)[0])
			return tough
		}
	}
	won := func(t *testing.T, g *game.Game, _, _ *game.Player) int {
		effectstest.PassPriorityAroundTable(t, g)
		if g.State == game.StateEnded {
			return 1
		}
		return 0
	}
	attack := func(t *testing.T, g *game.Game, _, opp *game.Player, id uuid.UUID) {
		effectstest.DeclareAttack(t, g, opp.ID, id)
	}
	return []selfReader{
		{
			name: "Conquest Mission", typeLine: "Enchantment", oracle: "35906166-71d1-4089-bbe4-4055edb81fb0", counters: map[string]int{"quest": 6},
			stack: func(t *testing.T, g *game.Game, _, _ *game.Player, _ uuid.UUID) {
				effectstest.B24CastNoncreature(t, g, "Sol Ring", "Artifact", "{1}")
				resolveTheSpell(t, g)
			},
			result: func(t *testing.T, g *game.Game, _, _ *game.Player) int {
				effectstest.PassPriorityAroundTable(t, g)
				return len(effectstest.TmtB1Named(g, "Borg"))
			},
			want: 2,
		},
		{
			name: "Anthropological Mission", typeLine: "Enchantment", oracle: "535c0280-fdb5-4ff8-8608-c2f98b8a7ffc", counters: map[string]int{"quest": 3},
			stack: func(t *testing.T, g *game.Game, _, _ *game.Player, _ uuid.UUID) {
				effectstest.B24CastNoncreature(t, g, "Sol Ring", "Artifact", "{1}")
			},
			result: func(t *testing.T, g *game.Game, me, _ *game.Player) int {
				if err := g.PassPriority(); err != nil {
					t.Fatal(err)
				}
				for i := 0; i < 3 && len(g.PendingChoices) == 0; i++ {
					if err := g.PassPriority(); err != nil {
						t.Fatal(err)
					}
				}
				return len(g.PendingChoices)
			},
			want: 0,
		},
		{
			name: "Support Mission", typeLine: "Enchantment", oracle: "59a4c4cf-07b4-4009-bbea-7da7b31f09a1", counters: map[string]int{"quest": 5},
			stack: func(t *testing.T, g *game.Game, me, _ *game.Player, _ uuid.UUID) {
				effectstest.Cmdr2B23Cast(t, g, "Arrival", "Creature — Bear", "", 1, 1)
				resolveTheSpell(t, g)
			},
			result: func(t *testing.T, g *game.Game, _, _ *game.Player) int {
				effectstest.PassPriorityAroundTable(t, g)
				return effectstest.CountersOn(g, effectstest.TmtB1Named(g, "Arrival")[0], game.CounterPlusOne)
			},
			want: 2,
		},
		{
			name: "Netherborn Altar", typeLine: "Artifact", oracle: "a127d62a-8709-46bb-9301-96f09e7924a1", counters: map[string]int{"soul": 2},
			stack: func(t *testing.T, g *game.Game, me, _ *game.Player, id uuid.UUID) {
				activate(t, g, me.ID, id, 0, game.ActivateAbilityParams{})
			},
			result: lost(mine), want: 9,
		},
		{
			name: "Bloodletter Quill", typeLine: "Artifact", oracle: "79cf9c52-56e0-4237-a595-ec07824e5eed", counters: map[string]int{"blood": 2},
			stack: func(t *testing.T, g *game.Game, me, _ *game.Player, id uuid.UUID) {
				effectstest.AddPool(t, g, me.ID, "{C}{C}")
				activate(t, g, me.ID, id, 0, game.ActivateAbilityParams{})
			},
			result: lost(mine), want: 3,
		},
		{
			name: "Fell Beast of Mordor", typeLine: "Creature — Drake Beast", oracle: "3b64e0a8-7d11-41c5-b439-edec19928b7d", counters: map[string]int{game.CounterPlusOne: 2},
			stack: func(t *testing.T, g *game.Game, me, opp *game.Player, id uuid.UUID) {
				attack(t, g, me, opp, id)
				effectstest.PickTriggerTargetPlayer(t, g, me.ID, opp.ID)
			},
			result: func(t *testing.T, g *game.Game, me, opp *game.Player) int {
				if len(g.PendingChoices) > 0 { // one that came back has a trigger of its own
					effectstest.PickTriggerTargetPlayer(t, g, me.ID, opp.ID)
				}
				return lost(theirs)(t, g, me, opp)
			},
			want: 2,
		},
		{
			name: "Giggling Skitterspike", typeLine: "Artifact Creature — Toy", oracle: "ca02cb31-9850-48bf-bc8d-ed86a4d4d4f7", counters: map[string]int{game.CounterPlusOne: 2},
			stack: attack, result: lost(theirs), want: 3,
		},
		{
			name: "Haldir, Lórien Lieutenant", typeLine: "Legendary Creature — Elf Soldier", oracle: "653217b1-1e92-49a7-81d9-fc4d70d4f27f", counters: map[string]int{game.CounterPlusOne: 2},
			stack: func(t *testing.T, g *game.Game, me, _ *game.Player, id uuid.UUID) {
				effectstest.B12Creature(g, me.ID, "Other Elf", "Creature — Elf", 1, 1)
				effectstest.FloatMana(t, g, me, "{G}{C}{C}{C}{C}{C}")
				activate(t, g, me.ID, id, 0, game.ActivateAbilityParams{})
			},
			result: onBear("Other Elf"), want: 3,
		},
		{
			name: "Bloodthirsty Ogre", typeLine: "Creature — Ogre Warrior Shaman", oracle: "9778dd66-6770-4230-9ee1-9b9419e322e6", counters: map[string]int{"devotion": 2},
			stack: func(t *testing.T, g *game.Game, me, opp *game.Player, id uuid.UUID) {
				effectstest.B12Creature(g, me.ID, "Pit Fiend", "Creature — Demon", 6, 6)
				victim := effectstest.B12Creature(g, opp.ID, "Victim", "Creature — Giant", 5, 5)
				activate(t, g, me.ID, id, 1, game.ActivateAbilityParams{Targets: []game.TargetRef{effectstest.CardRef(victim)}})
			},
			result: onBear("Victim"), want: 3,
		},
		{
			name: "Communal Brewing", typeLine: "Enchantment", oracle: "99deac41-584b-43f2-804e-c56ae0fef047", counters: map[string]int{"ingredient": 2},
			stack: func(t *testing.T, g *game.Game, me, _ *game.Player, _ uuid.UUID) {
				effectstest.Cmdr2B23Cast(t, g, "Arrival", "Creature — Bear", "", 1, 1)
			},
			result: func(t *testing.T, g *game.Game, me, _ *game.Player) int {
				// A Communal Brewing that came back asks for its own targets.
				if c := effectstest.LatestPickTarget(g, me.ID); c != nil {
					if err := g.ResolvePickTargets(c.ID, me.ID, nil); err != nil {
						t.Fatal(err)
					}
				}
				effectstest.PassPriorityAroundTable(t, g)
				return effectstest.CountersOn(g, effectstest.TmtB1Named(g, "Arrival")[0], game.CounterPlusOne)
			},
			want: 2,
		},
		{
			name: "Peace in Our Time", typeLine: "Enchantment", oracle: "b19ce6f2-7778-4779-8173-973eb7ee0b02", counters: map[string]int{"peace": 12},
			stack: func(t *testing.T, g *game.Game, me, _ *game.Player, _ uuid.UUID) {
				// Once around the table, everybody declining to draw.
				seat, left := g.Turn.ActiveSeat, false
				for i := 0; i < 400 && !(left && g.Turn.ActiveSeat == seat && g.Turn.Step == game.StepUpkeep); i++ {
					_, err := g.AdvanceStep()
					if err != nil && !errors.Is(err, game.ErrChoicePending) {
						t.Fatal(err)
					}
					for _, p := range g.Seats {
						if effectstest.ConfirmChoiceFor(g, p.ID) != nil {
							effectstest.AnswerMayChoice(t, g, p.ID, false)
						}
					}
					if err != nil {
						effectstest.PassPriorityAroundTable(t, g)
					}
					left = left || g.Turn.ActiveSeat != seat
				}
			},
			result: won, want: 1,
		},
		{
			name: "Twenty-Toed Toad", typeLine: "Creature — Frog Wizard", oracle: "cce643fb-cd88-457c-8f13-c203554df675", counters: map[string]int{game.CounterPlusOne: 20},
			stack: attack, result: won, want: 1,
		},
		{
			name: "Sierra, Nuka's Biggest Fan", typeLine: "Legendary Creature — Human Citizen", oracle: "e4fb15b6-02bb-4923-953a-69784ca780b8", counters: map[string]int{"quest": 2},
			stack: func(t *testing.T, g *game.Game, me, _ *game.Player, _ uuid.UUID) {
				bear := effectstest.B12Creature(g, me.ID, "My Bear", "Creature — Bear", 1, 1)
				food := effectstest.B12Permanent(g, me.ID, "Snack", "Artifact — Food")
				g.WithWriteLock(func() {
					if err := g.SacrificePermanentForEffect(food); err != nil {
						t.Fatal(err)
					}
				})
				effectstest.PickCard(t, g, me.ID, bear)
			},
			result: onBear("My Bear"), want: 3,
		},
		{
			name: "Energy Vortex", typeLine: "Enchantment", oracle: "bcb2f489-9d58-424d-96c1-a124a8d25a14", counters: map[string]int{"vortex": 2},
			stack: func(t *testing.T, g *game.Game, _, opp *game.Player, id uuid.UUID) {
				g.WithWriteLock(func() { effectstest.FindBattlefieldCardForTest(g, id).ChosenPlayer = opp.ID })
				effectstest.AdvanceToUpkeepOf(t, g, (g.Turn.ActiveSeat+1)%len(g.Seats))
			},
			// Two counters are a {2} question; none are damage at once.
			result: func(t *testing.T, g *game.Game, me, opp *game.Player) int {
				if len(g.PendingChoices) > 0 { // one that came back asks as it enters
					effectstest.AnswerChosenPlayer(t, g, me.ID, opp.ID)
				}
				return lost(theirs)(t, g, me, opp)
			},
			want: 0,
		},
		{
			name: "Malignant Growth", typeLine: "Enchantment", oracle: "b3235d21-ce52-4a99-a2fe-99b0fe7cc8bc", counters: map[string]int{"growth": 2},
			stack: func(t *testing.T, g *game.Game, _, _ *game.Player, _ uuid.UUID) {
				effectstest.AdvanceToDrawStepOf(t, g, (g.Turn.ActiveSeat+1)%len(g.Seats))
			},
			result: lost(theirs), want: 2,
		},
		{
			name: "Craig Boone, Novac Guard", typeLine: "Legendary Creature — Human Soldier", oracle: "74f4743b-06a9-48e3-9fdf-27a56660ac8e",
			stack: func(t *testing.T, g *game.Game, me, opp *game.Player, id uuid.UUID) {
				bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 0, 9)
				victim := effectstest.B12Creature(g, opp.ID, "Victim", "Creature — Ogre", 0, 5)
				effectstest.DeclareAttack(t, g, opp.ID, id, bear)
				effectstest.PassPriorityAroundTable(t, g)
				effectstest.PickCard(t, g, me.ID, victim)
			},
			result: func(t *testing.T, g *game.Game, _, opp *game.Player) int {
				effectstest.PassPriorityAroundTable(t, g)
				if effectstest.LatestOptionPickFor(g, opp.ID) == nil {
					return 0
				}
				was := opp.Life
				effectstest.AnswerOptionPick(t, g, opp.ID, 1)
				return was - opp.Life
			},
			want: 2,
		},
	}
}

func activate(t *testing.T, g *game.Game, controller, card uuid.UUID, index int, params game.ActivateAbilityParams) {
	t.Helper()
	if err := g.ActivateCatalogAbility(controller, card, index, params); err != nil {
		t.Fatalf("activate %d: %v", index, err)
	}
}

// resolveTheSpell passes priority until the spell on the stack has resolved,
// leaving what that triggered.
func resolveTheSpell(t *testing.T, g *game.Game) {
	t.Helper()
	for i := 0; i < 8 && g.Stack.Size() > 0; i++ {
		if err := g.PassPriority(); err != nil {
			t.Fatal(err)
		}
	}
}

func TestAnAbilityReadsItsOwnSourceAsItLastExisted(t *testing.T) {
	for _, c := range selfReaders() {
		for _, comesBack := range []bool{false, true} {
			name := c.name + "/stays"
			if comesBack {
				name = c.name + "/dies and comes back"
			}
			t.Run(name, func(t *testing.T) {
				g := effectstest.NewCatalogGame(t)
				me, opp := effectstest.SeatsForCombat(g)
				effectstest.AdvanceToMain(t, g)
				id := effectstest.B12Push(g, me.ID, c.name, c.typeLine, c.oracle, 1, 1)
				effectstest.UntapForTest(g, id)
				if c.counters != nil {
					effectstest.SetCountersOn(g, id, maps.Clone(c.counters))
				}
				c.stack(t, g, me, opp, id)
				if effectstest.StackFullyEmpty(g) {
					t.Fatal("setup: no ability on the stack")
				}
				if comesBack {
					diesAndIsReanimated(t, g, me.ID, id)
				}
				if got := c.result(t, g, me, opp); got != c.want {
					t.Errorf("got %d, want %d", got, c.want)
				}
			})
		}
	}
}

// Osseous Sticktwister, a 2/2 with two +1/+1 counters, deals 4 to each opponent
// who gives nothing up, whatever the others were asked to do first.
func TestOsseousSticktwisterDealsThePowerItLastHad(t *testing.T) {
	for _, comesBack := range []bool{false, true} {
		for _, answer := range []string{"nothing", "neither", "sacrifice", "discard"} {
			g := effectstest.NewCatalogGame(t)
			effectstest.AdvanceToMain(t, g)
			me := g.Seats[g.Turn.ActiveSeat]
			first, last := g.Seats[(g.Turn.ActiveSeat+1)%4], g.Seats[(g.Turn.ActiveSeat+3)%4]
			for _, p := range g.Seats {
				p.Hand.Cards = nil
			}
			id := effectstest.B12Push(g, me.ID, "Osseous Sticktwister", "Artifact Creature — Scarecrow", "33c3a81a-6cea-48c9-b966-67084d96e74f", 2, 2)
			effectstest.SetCountersOn(g, id, map[string]int{game.CounterPlusOne: 2})
			effectstest.DskRT2Delirium(g, me, 4)
			var gives uuid.UUID
			switch answer {
			case "neither", "sacrifice":
				gives = effectstest.B12Permanent(g, first.ID, "Their Rock", "Artifact")
			case "discard":
				gives = effectstest.HandCardForTest(first, "Their Card", "Sorcery", "")
			}
			effectstest.AdvanceToEndStep(t, g)
			if effectstest.StackFullyEmpty(g) {
				t.Fatal("setup: no ability on the stack")
			}
			if comesBack {
				diesAndIsReanimated(t, g, me.ID, id)
			}
			was, wasFirst := last.Life, first.Life
			effectstest.PassPriorityAroundTable(t, g)
			wantFirst := 4
			switch answer {
			case "neither":
				effectstest.AnswerOptionPick(t, g, first.ID, 0)
			case "sacrifice":
				effectstest.AnswerOptionPick(t, g, first.ID, 1)
				if g.Battlefield.Contains(gives) {
					effectstest.AnswerSacrifice(t, g, first.ID, gives)
				}
				wantFirst = 0
			case "discard":
				effectstest.AnswerOptionPick(t, g, first.ID, 1)
				if first.Hand.Contains(gives) {
					effectstest.AnswerDiscard(t, g, first.ID, gives)
				}
				wantFirst = 0
			}
			if got := was - last.Life; got != 4 {
				t.Errorf("came back %v, the first opponent gives %s: the last one took %d, want 4", comesBack, answer, got)
			}
			if got := wasFirst - first.Life; got != wantFirst {
				t.Errorf("came back %v, the first opponent gives %s: they took %d, want %d", comesBack, answer, got, wantFirst)
			}
		}
	}
}

// Iron Mastiff hits its controller on 1—9, the player it attacked on 10—19 and
// every opponent on 20. Each roll hits somebody for the power it last had.
func TestIronMastiffDealsThePowerItLastHad(t *testing.T) {
	seen := map[string]bool{}
	for i := 0; i < 60; i++ {
		g := effectstest.NewCatalogGame(t)
		me, opp := effectstest.SeatsForCombat(g)
		effectstest.AdvanceToMain(t, g)
		id := effectstest.B12Push(g, me.ID, "Iron Mastiff", "Artifact Creature — Dog", "6d00e24f-c89f-49fa-869e-d788021aa084", 1, 1)
		effectstest.UntapForTest(g, id)
		effectstest.SetCountersOn(g, id, map[string]int{game.CounterPlusOne: 2})
		effectstest.DeclareAttack(t, g, opp.ID, id)
		diesAndIsReanimated(t, g, me.ID, id)
		was := map[uuid.UUID]int{}
		for _, p := range g.Seats {
			was[p.ID] = p.Life
		}
		effectstest.PassPriorityAroundTable(t, g)
		hit := 0
		for _, p := range g.Seats {
			switch was[p.ID] - p.Life {
			case 0:
			case 3:
				hit++
			default:
				t.Fatalf("a player took %d, want 3", was[p.ID]-p.Life)
			}
		}
		if hit == 0 {
			t.Fatal("nobody was dealt damage")
		}
		if hit == 1 && opp.Life < was[opp.ID] {
			seen["defending player"] = true
		}
		if me.Life < was[me.ID] {
			seen["you"] = true
		}
	}
	if !seen["you"] || !seen["defending player"] {
		t.Errorf("60 rolls only hit %v", seen)
	}
}
