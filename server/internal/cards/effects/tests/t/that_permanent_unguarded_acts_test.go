package testst

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// that_permanent_unguarded_acts_test.go: triggers whose act on "it" or "that
// creature" gets round the guarded primitives. "It" left and came back as a
// new object while the trigger waited (CR 400.7), so the trigger leaves the
// new object alone, does the rest of its text, and reads what it needs of the
// old one as it last existed (CR 608.2h). source_trigger_subject_test.go
// holds every other card to the same question.

type objectTable struct {
	g       *game.Game
	me, opp *game.Player
}

type objectRow struct {
	name string
	// setUp leaves the trigger waiting and returns its subject and a second
	// permanent measure may want.
	setUp func(t *testing.T, b objectTable) (subject, other uuid.UUID)
	// flickered runs once the subject is back.
	flickered  func(t *testing.T, b objectTable, subject, other uuid.UUID)
	measure    func(t *testing.T, b objectTable, subject, other uuid.UUID) int
	here, back int
}

// waitingAbout fails unless a trigger whose event names id is on the stack.
func waitingAbout(t *testing.T, name string, g *game.Game, id uuid.UUID) {
	t.Helper()
	for _, item := range g.StackMeta {
		if item.Trigger != nil && (item.Trigger.Event.CardID == id || item.Trigger.Event.Source == id || item.Trigger.Event.Target == id) {
			return
		}
	}
	t.Fatalf("%s: setup: no trigger about the permanent is on the stack", name)
}

func runObjectRows(t *testing.T, rows []objectRow) {
	t.Helper()
	for _, tc := range rows {
		for _, cameBack := range []bool{false, true} {
			g := effectstest.NewCatalogGame(t)
			me, opp := effectstest.SeatsForCombat(g)
			effectstest.AdvanceToMain(t, g)
			b := objectTable{g, me, opp}
			me.Hand.Cards = nil
			subject, other := tc.setUp(t, b)
			waitingAbout(t, tc.name, g, subject)
			want := tc.here
			if cameBack {
				effectstest.FlickerInResponse(t, g, subject)
				if tc.flickered != nil {
					tc.flickered(t, b, subject, other)
				}
				want = tc.back
			}
			settleObjects(t, g, me)
			if got := tc.measure(t, b, subject, other); got != want {
				t.Errorf("%s, came back %v: got %d, want %d", tc.name, cameBack, got, want)
			}
		}
	}
}

// settleObjects resolves what waits: a "you may" is a yes, a payment is paid
// and a discard is the first card in hand.
func settleObjects(t *testing.T, g *game.Game, me *game.Player) {
	t.Helper()
	for i := 0; i < 6; i++ {
		effectstest.PassPriorityAroundTable(t, g)
		if effectstest.PendingOfKind(g, game.PendingChoiceTriggerPrompt) != nil {
			effectstest.AnswerLatestTriggerPrompt(t, g, me.ID, true)
		}
		if pc := effectstest.DiscardChoiceFor(g, me.ID); pc != nil {
			effectstest.AnswerDiscard(t, g, me.ID, me.Hand.Cards[0].InstanceID)
		}
	}
}

func countNamed(g *game.Game, name string) int {
	n := 0
	for _, c := range g.Battlefield.Cards {
		n += oneIf(c.Name == name)
	}
	return n
}

func bear(size int) game.Card {
	return game.Card{Name: "Bear", TypeLine: "Creature — Bear", Power: size, Toughness: size}
}

// A nonland card to discard to connive, whatever is drawn.
func handOfOneSpell(me *game.Player) {
	effectstest.HandCard(me, "Pitch", "Sorcery")
}

func TestAnActThatGetsRoundTheGuardLeavesANewObjectAlone(t *testing.T) {
	prev := game.CatalogCardPool
	game.CatalogCardPool = oneCardPool{game.Card{Name: "Pool Blade", TypeLine: "Artifact — Equipment", ManaCost: "{1}", OracleID: "that-permanent-pool-blade"}}
	t.Cleanup(func() { game.CatalogCardPool = prev })
	runObjectRows(t, []objectRow{
		{name: "Hammer of Nazahn, itself", // "it" is the ability's own source
			setUp: func(t *testing.T, b objectTable) (uuid.UUID, uuid.UUID) {
				host := pushSubject(b.g, b.me.ID, "Host", "Creature — Bear")
				hammer := effectstest.B12Push(b.g, b.me.ID, "Hammer of Nazahn", "Legendary Artifact — Equipment", "e3955573-3db5-490e-903e-65e0172a9202", 0, 0)
				effectstest.EmitETBForTest(b.g, b.me.ID, hammer)
				effectstest.AnswerTriggerTargets(t, b.g, b.me.ID, host)
				return hammer, host
			},
			measure: func(_ *testing.T, b objectTable, _, host uuid.UUID) int {
				return oneIf(attachedNamed(b.g, "Hammer of Nazahn", host))
			}, here: 1, back: 0},
		{name: "Shielded by Faith", // AttachSourceForEffect
			setUp: func(t *testing.T, b objectTable) (uuid.UUID, uuid.UUID) {
				host := pushSubject(b.g, b.me.ID, "Host", "Creature — Bear")
				aura := effectstest.B12Push(b.g, b.me.ID, "Shielded by Faith", "Enchantment — Aura", shieldedByFaithOracle, 0, 0)
				effectstest.AttachForTest(t, b.g, aura, host)
				return enters(b.g, b.me.ID, bear(2)), aura
			},
			measure: func(t *testing.T, b objectTable, bear, aura uuid.UUID) int {
				return oneIf(effectstest.AttachedToNow(t, b.g, aura, bear))
			}, here: 1, back: 0},
		{name: "Emperor Apatzec Intli IV", // the sizes it had; haste for the object that entered
			setUp: func(_ *testing.T, b objectTable) (uuid.UUID, uuid.UUID) {
				effectstest.B12Push(b.g, b.me.ID, "Emperor Apatzec Intli IV", "Legendary Creature — Human Noble", "8539dbe6-02f2-4c7a-8caf-8ea4a7934b45", 3, 3)
				b.me.Life = 20
				id := effectstest.PushTestPermanent(b.g, b.me.ID, bear(3))
				effectstest.SetCountersOn(b.g, id, map[string]int{game.CounterPlusOne: 1})
				effectstest.EmitETBForTest(b.g, b.me.ID, id)
				b.g.RunStateChecksForTest()
				return id, uuid.Nil
			},
			measure: func(t *testing.T, b objectTable, bear, _ uuid.UUID) int {
				return b.me.Life + 100*oneIf(effectstest.EffectiveAbilitiesContain(t, b.g, bear, "haste"))
			}, here: 124, back: 24},
		{name: "Leaf-Leap Guide",
			setUp: func(_ *testing.T, b objectTable) (uuid.UUID, uuid.UUID) {
				guide := effectstest.B12Push(b.g, b.me.ID, "Leaf-Leap Guide", "Creature — Frog Scout", "06a2b72c-573c-46db-bc35-2429f696d026", 1, 1)
				return enters(b.g, b.me.ID, bear(2)), guide
			},
			measure: func(t *testing.T, b objectTable, bear, guide uuid.UUID) int {
				return 10*effectstest.EffectivePower(t, b.g, guide) + effectstest.EffectivePower(t, b.g, bear)
			}, here: 23, back: 22},
		{name: "Eye of Singularity", // the new object is another permanent with that name
			setUp: func(_ *testing.T, b objectTable) (uuid.UUID, uuid.UUID) {
				effectstest.B12Push(b.g, b.opp.ID, "Eye of Singularity", "World Enchantment", "e13edf92-cdba-4c24-b81b-088b1554fde6", 0, 0)
				effectstest.PushTestPermanent(b.g, b.opp.ID, bear(2))
				return enters(b.g, b.me.ID, bear(2)), uuid.Nil
			},
			measure: func(_ *testing.T, b objectTable, _, _ uuid.UUID) int { return countNamed(b.g, "Bear") },
			here:    1, back: 0},
		{name: "Martial Impetus", // the new object is another creature
			setUp: func(t *testing.T, b objectTable) (uuid.UUID, uuid.UUID) {
				id := pushSubject(b.g, b.me.ID, "Bear", "Creature — Bear")
				aura := effectstest.B12Push(b.g, b.me.ID, "Martial Impetus", "Enchantment — Aura", "c8decfdf-1421-4649-acde-5215e7f08bb9", 0, 0)
				effectstest.AttachForTest(t, b.g, aura, id)
				subjectAttacks(t, b.g, b.me, b.opp, id)
				return id, aura
			},
			flickered: func(t *testing.T, b objectTable, id, _ uuid.UUID) {
				effectstest.FindBattlefieldCardForTest(b.g, id).AttackingTarget = b.opp.ID
			},
			// 2/9, with the Aura's own +1/+1 while it is still enchanted.
			measure: func(t *testing.T, b objectTable, id, _ uuid.UUID) int { return effectstest.EffectivePower(t, b.g, id) },
			here:    3, back: 3},
		{name: "Steam Vines", // damages the last controller, destroys nothing
			setUp: func(t *testing.T, b objectTable) (uuid.UUID, uuid.UUID) {
				land := effectstest.B12Permanent(b.g, b.opp.ID, "Test Land", "Land")
				effectstest.PushAuraOnLand(t, b.g, b.me.ID, "Steam Vines", "1e687c04-b573-425d-b2d1-0e0cbe02bb52", land)
				b.opp.Life = 20
				effectstest.TapForTest(t, b.g, land)
				b.g.RunStateChecksForTest()
				return land, uuid.Nil
			},
			measure: func(_ *testing.T, b objectTable, land, _ uuid.UUID) int {
				return b.opp.Life + 100*oneIf(b.g.Battlefield.Contains(land))
			}, here: 19, back: 119},
		{name: "Stonehewer Giant Avatar", // the Equipment is made and attached to nothing
			setUp: func(t *testing.T, b objectTable) (uuid.UUID, uuid.UUID) {
				effectstest.GiveVanguard(t, b.g, b.me, "c11d27dc-ce50-450d-8632-6c3665be2577", 0, 0)
				c := bear(2)
				c.ManaCost = "{3}{G}"
				return enters(b.g, b.me.ID, c), uuid.Nil
			},
			measure: func(_ *testing.T, b objectTable, id, _ uuid.UUID) int {
				return 10*countNamed(b.g, "Pool Blade") + oneIf(attachedNamed(b.g, "Pool Blade", id))
			}, here: 11, back: 10},
		{name: "Sword of the Meek", // returns, and is attached to nothing
			setUp: func(_ *testing.T, b objectTable) (uuid.UUID, uuid.UUID) {
				sword := effectstest.GraveyardCardOf(b.g, b.me, "Sword of the Meek", "Artifact — Equipment", "{2}", "215c287d-56a5-46da-b49e-8524b6d320a4")
				return enters(b.g, b.me.ID, bear(1)), sword
			},
			measure: func(_ *testing.T, b objectTable, id, sword uuid.UUID) int {
				return 10*oneIf(b.g.Battlefield.Contains(sword)) + oneIf(attachedNamed(b.g, "Sword of the Meek", id))
			}, here: 11, back: 10},
		{name: "Baron Strucker, HYDRA Overlord", // still connives, for no counter (CR 701.50b)
			setUp: func(_ *testing.T, b objectTable) (uuid.UUID, uuid.UUID) {
				effectstest.B12Push(b.g, b.me.ID, "Baron Strucker, HYDRA Overlord", "Legendary Creature — Human Villain", "c91e64d4-e687-4ccd-a56e-796cff6e052c", 2, 2)
				handOfOneSpell(b.me)
				return enters(b.g, b.me.ID, game.Card{Name: "Goon", TypeLine: "Creature — Human Villain", Power: 2, Toughness: 2}), uuid.Nil
			},
			measure: func(_ *testing.T, b objectTable, id, _ uuid.UUID) int {
				return 10*len(b.me.Graveyard.Cards) + plusOnes(b.g, id)
			}, here: 11, back: 10},
		{name: "Flame-Kin War Scout", // sacrificed, and deals no damage
			setUp: func(_ *testing.T, b objectTable) (uuid.UUID, uuid.UUID) {
				scout := effectstest.B12Push(b.g, b.me.ID, "Flame-Kin War Scout", "Creature — Elemental Scout", "b00171b4-d1be-47e9-9293-ea57092f196b", 2, 4)
				return enters(b.g, b.opp.ID, bear(9)), scout
			},
			measure: func(t *testing.T, b objectTable, id, scout uuid.UUID) int {
				return 10*oneIf(!b.g.Battlefield.Contains(scout)) + effectstest.DamageOn(t, b.g, id)
			}, here: 14, back: 10},
		{name: "Jiang Yanggu, Alone",
			setUp: func(t *testing.T, b objectTable) (uuid.UUID, uuid.UUID) {
				effectstest.B12Push(b.g, b.me.ID, "Jiang Yanggu, Alone", "Legendary Creature — Human Druid", "fa8b3557-b35a-4a68-ab85-cf09683f3bc5", 4, 4)
				id := pushSubject(b.g, b.me.ID, "Bear", "Creature — Bear")
				handOfOneSpell(b.me)
				subjectAttacks(t, b.g, b.me, b.opp, id)
				return id, uuid.Nil
			},
			measure: func(_ *testing.T, b objectTable, id, _ uuid.UUID) int {
				return 10*len(b.me.Graveyard.Cards) + plusOnes(b.g, id)
			}, here: 11, back: 10},
	})
}

// dealsDamage has a permanent deal damage, combat damage to a player, and leaves what that
// triggers waiting.
func dealsDamage(t *testing.T, g *game.Game, source, target uuid.UUID, n int) {
	t.Helper()
	if g.Battlefield.Contains(target) {
		g.WithWriteLock(func() {
			if err := g.DealDamageToCreatureForEffect(source, target, n); err != nil {
				t.Fatal(err)
			}
		})
	} else {
		effectstest.DealCombatDamageToPlayer(g, source, target, n)
	}
	g.RunStateChecksForTest()
}

// "The creature that dealt the damage" is the event's Source, which the row
// records (AboutEventSource).
func TestATriggerAboutTheSourceOfItsEventLeavesANewObjectAlone(t *testing.T) {
	myBearHits := func(name, typeLine, oracle string, ready func(g *game.Game, bear uuid.UUID)) func(t *testing.T, b objectTable) (uuid.UUID, uuid.UUID) {
		return func(t *testing.T, b objectTable) (uuid.UUID, uuid.UUID) {
			card := effectstest.B12Push(b.g, b.me.ID, name, typeLine, oracle, 3, 3)
			id := pushSubject(b.g, b.me.ID, "Bear", "Creature — Bear")
			if ready != nil {
				ready(b.g, id)
			}
			dealsDamage(t, b.g, id, b.opp.ID, 2)
			return id, card
		}
	}
	runObjectRows(t, []objectRow{
		{name: "No Mercy",
			setUp: func(t *testing.T, b objectTable) (uuid.UUID, uuid.UUID) {
				effectstest.B12Push(b.g, b.opp.ID, "No Mercy", "Enchantment", "b9538d53-480b-481a-abbf-83ab17e1a45b", 0, 0)
				id := pushSubject(b.g, b.me.ID, "Bear", "Creature — Bear")
				dealsDamage(t, b.g, id, b.opp.ID, 2)
				return id, uuid.Nil
			},
			measure: func(_ *testing.T, b objectTable, id, _ uuid.UUID) int { return oneIf(b.g.Battlefield.Contains(id)) },
			here:    0, back: 1},
		{name: "Necropolis Regent",
			setUp:   myBearHits("Necropolis Regent", "Creature — Vampire", "33c3a6be-8cae-4de8-9d9b-43216d727e93", nil),
			measure: func(_ *testing.T, b objectTable, id, _ uuid.UUID) int { return plusOnes(b.g, id) },
			here:    2, back: 0},
		{name: "Marcus, Mutant Mayor", // draws for the counter it had
			setUp: myBearHits("Marcus, Mutant Mayor", "Legendary Creature — Mutant", "c9db8f36-2c72-403e-b2b7-7cdfba5feaa4", func(g *game.Game, id uuid.UUID) {
				effectstest.SetCountersOn(g, id, map[string]int{game.CounterPlusOne: 1})
			}),
			measure: func(_ *testing.T, b objectTable, id, _ uuid.UUID) int {
				return 10*len(b.me.Hand.Cards) + plusOnes(b.g, id)
			}, here: 11, back: 10},
		{name: "Tephraderm", // damage back at the creature
			setUp: func(t *testing.T, b objectTable) (uuid.UUID, uuid.UUID) {
				derm := effectstest.B12Push(b.g, b.me.ID, "Tephraderm", "Creature — Beast", "57d411c6-68d8-441d-885f-17412f6503c2", 4, 5)
				id := pushSubject(b.g, b.opp.ID, "Bear", "Creature — Bear")
				dealsDamage(t, b.g, id, derm, 3)
				return id, derm
			},
			measure: func(t *testing.T, b objectTable, id, _ uuid.UUID) int { return effectstest.DamageOn(t, b.g, id) },
			here:    3, back: 0},
		{name: "Mask of the Schemer", // connives, for no counter (CR 701.50b)
			setUp: func(t *testing.T, b objectTable) (uuid.UUID, uuid.UUID) {
				mask := effectstest.B12Push(b.g, b.me.ID, "Mask of the Schemer", "Artifact — Equipment", "584f9c45-9737-47bb-8ba4-a7cd9b0b2c1f", 0, 0)
				id := pushSubject(b.g, b.me.ID, "Bear", "Creature — Bear")
				effectstest.AttachForTest(t, b.g, mask, id)
				handOfOneSpell(b.me)
				dealsDamage(t, b.g, id, b.opp.ID, 1)
				return id, mask
			},
			measure: func(_ *testing.T, b objectTable, id, _ uuid.UUID) int {
				return 10*len(b.me.Graveyard.Cards) + plusOnes(b.g, id)
			}, here: 11, back: 10},
	})
}

// walkerOf is a planeswalker with four loyalty counters.
func walkerOf(b objectTable, p *game.Player) uuid.UUID {
	return effectstest.PushTestPermanent(b.g, p.ID, game.Card{Name: "Walker", TypeLine: "Planeswalker — Test", StartingLoyalty: 4, Counters: map[string]int{game.CounterLoyalty: 4}})
}

func loyaltyAgain(_ *testing.T, b objectTable, walker, _ uuid.UUID) {
	effectstest.SetCountersOn(b.g, walker, map[string]int{game.CounterLoyalty: 4})
}

func walkerLoyalty(_ *testing.T, b objectTable, walker, _ uuid.UUID) int {
	return effectstest.LoyaltyOf(b.g, walker)
}

// "That creature", dealt the damage, attached to or attacked, is the event's
// Target, which the row records (AboutEventTarget).
func TestATriggerAboutTheTargetOfItsEventLeavesANewObjectAlone(t *testing.T) {
	runObjectRows(t, []objectRow{
		{name: "Rite of Passage",
			setUp: func(t *testing.T, b objectTable) (uuid.UUID, uuid.UUID) {
				effectstest.B12Push(b.g, b.me.ID, "Rite of Passage", "Enchantment", "4b8d7d30-a97f-4169-a860-02783ca622ea", 0, 0)
				id := pushSubject(b.g, b.me.ID, "Bear", "Creature — Bear")
				dealsDamage(t, b.g, pushSubject(b.g, b.opp.ID, "Elk", "Creature — Elk"), id, 1)
				return id, uuid.Nil
			},
			measure: func(_ *testing.T, b objectTable, id, _ uuid.UUID) int { return plusOnes(b.g, id) },
			here:    1, back: 0},
		{name: "Cryoshatter, dealt damage",
			setUp: func(t *testing.T, b objectTable) (uuid.UUID, uuid.UUID) {
				aura := effectstest.B12Push(b.g, b.me.ID, "Cryoshatter", "Enchantment — Aura", "865715e9-6759-4e01-803d-702c959e386e", 0, 0)
				id := pushSubject(b.g, b.opp.ID, "Bear", "Creature — Bear")
				effectstest.AttachForTest(t, b.g, aura, id)
				dealsDamage(t, b.g, pushSubject(b.g, b.me.ID, "Elk", "Creature — Elk"), id, 1)
				return id, aura
			},
			measure: func(_ *testing.T, b objectTable, id, _ uuid.UUID) int { return oneIf(b.g.Battlefield.Contains(id)) },
			here:    0, back: 1},
		{name: "Ghyrson Starn, Kelermorph", // damage to a permanent
			setUp: func(t *testing.T, b objectTable) (uuid.UUID, uuid.UUID) {
				effectstest.B12Push(b.g, b.me.ID, "Ghyrson Starn, Kelermorph", "Legendary Creature — Tyranid Human", "b110b8e6-859b-4370-aceb-b21c6cf61532", 3, 2)
				id := pushSubject(b.g, b.opp.ID, "Bear", "Creature — Bear")
				dealsDamage(t, b.g, pushSubject(b.g, b.me.ID, "Elk", "Creature — Elk"), id, 1)
				return id, uuid.Nil
			},
			measure: func(t *testing.T, b objectTable, id, _ uuid.UUID) int { return effectstest.DamageOn(t, b.g, id) },
			here:    3, back: 0},
		{name: "Enormous Energy Blade", // attached to
			setUp: func(t *testing.T, b objectTable) (uuid.UUID, uuid.UUID) {
				blade := effectstest.B12Push(b.g, b.me.ID, "Enormous Energy Blade", "Artifact — Equipment", "7818e900-2f4e-4710-87a4-5a9ac170a677", 0, 0)
				id := pushSubject(b.g, b.me.ID, "Bear", "Creature — Bear")
				effectstest.AttachForTest(t, b.g, blade, id)
				b.g.RunStateChecksForTest()
				return id, blade
			},
			measure: func(_ *testing.T, b objectTable, id, _ uuid.UUID) int {
				return oneIf(effectstest.FindBattlefieldCardForTest(b.g, id).Tapped)
			}, here: 1, back: 0},
		{name: "Cavalcade of Calamity", // the planeswalker attacked
			setUp: func(t *testing.T, b objectTable) (uuid.UUID, uuid.UUID) {
				effectstest.B12Push(b.g, b.me.ID, "Cavalcade of Calamity", "Enchantment", "e29be33c-e5b0-428d-a057-b1cd61127557", 0, 0)
				walker := walkerOf(b, b.opp)
				small := effectstest.B12Creature(b.g, b.me.ID, "Mouse", "Creature — Mouse", 1, 1)
				effectstest.DeclareAttack(t, b.g, walker, small)
				effectstest.LockInAttacks(t, b.g)
				return walker, small
			},
			flickered: loyaltyAgain, measure: walkerLoyalty, here: 3, back: 4},
	})
}

// Eriette's trigger is about the permanent the Aura became attached to, and
// about that Aura: a new Aura on the same permanent is not the one it lasts
// for, though the new one has a trigger of its own.
func TestEriettesControlIsForTheAuraThatBecameAttached(t *testing.T) {
	for _, cameBack := range []bool{false, true} {
		g := effectstest.NewCatalogGame(t)
		me, opp := effectstest.SeatsForCombat(g)
		effectstest.AdvanceToMain(t, g)
		effectstest.B12Push(g, me.ID, "Eriette, the Beguiler", "Legendary Creature — Human Warlock", "710a3499-64f8-4d2c-8c9c-d58950e47ea7", 4, 4)
		id := pushSubject(g, opp.ID, "Bear", "Creature — Bear")
		aura := effectstest.B12Permanent(g, me.ID, "Test Aura", "Enchantment — Aura")
		effectstest.AttachForTest(t, g, aura, id)
		g.RunStateChecksForTest()
		waitingAbout(t, "Eriette", g, aura)
		if cameBack {
			effectstest.FlickerInResponse(t, g, aura)
			// Attached without the event, so only the first trigger waits.
			g.WithWriteLock(func() {
				effectstest.FindBattlefieldCardForTest(g, aura).AttachedTo = game.TargetRef{Kind: game.TargetCard, ID: id}
			})
		}
		effectstest.PassPriorityAroundTable(t, g)
		if got := effectstest.ControllerOf(t, g, id) == me.ID; got == cameBack {
			t.Errorf("came back %v: gained control = %v", cameBack, got)
		}
	}
}

// Myr Battlesphere asks before it deals the damage, and an item asked a
// question keeps no Params, so the answer rides the prompt.
func TestMyrBattlesphereHitsThePlaneswalkerItAttacked(t *testing.T) {
	for _, cameBack := range []bool{false, true} {
		g := effectstest.NewCatalogGame(t)
		me, opp := effectstest.SeatsForCombat(g)
		b := objectTable{g, me, opp}
		sphere := effectstest.B12Push(g, me.ID, "Myr Battlesphere", "Artifact Creature — Myr Construct", "c53ba31a-ba27-4e17-9a92-311acb1cab29", 4, 7)
		myr := effectstest.B12Creature(g, me.ID, "Myr", "Artifact Creature — Myr", 1, 1)
		walker := walkerOf(b, opp)
		effectstest.DeclareAttack(t, g, walker, sphere)
		effectstest.LockInAttacks(t, g)
		waitingAbout(t, "Myr Battlesphere", g, walker)
		want := 3
		if cameBack {
			effectstest.FlickerInResponse(t, g, walker)
			loyaltyAgain(t, b, walker, uuid.Nil)
			want = 4
		}
		effectstest.PassPriorityAroundTable(t, g)
		g = effectstest.RestoreThroughJSON(t, g)
		effectstest.AnswerChooseCards(t, g, me.ID, myr)
		if got := effectstest.LoyaltyOf(g, walker); got != want {
			t.Errorf("came back %v: loyalty %d, want %d", cameBack, got, want)
		}
		if got := effectstest.EffectivePower(t, g, sphere); got != 5 {
			t.Errorf("came back %v: power %d, want 5", cameBack, got)
		}
	}
}

// laterRow is a trigger that hands "it" to an ability resolving later: ready
// leaves that later ability waiting and returns its subject.
type laterRow struct {
	name       string
	ready      func(t *testing.T, b objectTable) (subject, other uuid.UUID)
	measure    func(t *testing.T, b objectTable, subject, other uuid.UUID) int
	here, back int
}

// A payload is a card ID, so the ability is pinned to the object
// (PinnedToSubject), or fires about it (DelayedEachCondition).
func TestALaterAbilityAboutThatPermanentLeavesANewObjectAlone(t *testing.T) {
	attackWith := func(b objectTable, t *testing.T, ids ...uuid.UUID) {
		effectstest.DeclareAttack(t, b.g, b.opp.ID, ids...)
		effectstest.LockInAttacks(t, b.g)
	}
	paid := func(b objectTable, t *testing.T, n int) {
		effectstest.PassPriorityAroundTable(t, b.g)
		effectstest.B09AddColorless(b.me, n)
		effectstest.AnswerPayUnless(t, b.g, b.me.ID, true)
	}
	onTheBattlefield := func(_ *testing.T, b objectTable, id, _ uuid.UUID) int { return oneIf(b.g.Battlefield.Contains(id)) }
	rows := []laterRow{
		{name: "Anointer of Valor", // when you do
			ready: func(t *testing.T, b objectTable) (uuid.UUID, uuid.UUID) {
				effectstest.B12Push(b.g, b.me.ID, "Anointer of Valor", "Creature — Angel", "e4f880f5-0639-4acb-a099-e48f5707f0db", 5, 5)
				id := effectstest.B12Creature(b.g, b.me.ID, "Bear", "Creature — Bear", 2, 2)
				attackWith(b, t, id)
				paid(b, t, 3)
				return id, uuid.Nil
			},
			measure: func(_ *testing.T, b objectTable, id, _ uuid.UUID) int { return plusOnes(b.g, id) },
			here:    1, back: 0},
		{name: "Halana, Kessig Ranger", // the power it had, and still its damage
			ready: func(t *testing.T, b objectTable) (uuid.UUID, uuid.UUID) {
				effectstest.B12Push(b.g, b.me.ID, "Halana, Kessig Ranger", "Legendary Creature — Human Archer Ranger", "f5aa7385-12ea-4ecb-86eb-e8622ebb6908", 3, 4)
				giant := effectstest.PushVanillaCreature(b.g, b.opp.ID, "Their Giant", 2, 9)
				id := effectstest.PushTestPermanent(b.g, b.me.ID, bear(3))
				effectstest.SetCountersOn(b.g, id, map[string]int{game.CounterPlusOne: 2})
				effectstest.EmitETBForTest(b.g, b.me.ID, id)
				b.g.RunStateChecksForTest()
				paid(b, t, 2)
				effectstest.PassPriorityAroundTable(t, b.g)
				effectstest.AnswerPickTarget(t, b.g, giant)
				return id, giant
			},
			measure: func(t *testing.T, b objectTable, _, giant uuid.UUID) int { return effectstest.DamageOn(t, b.g, giant) },
			here:    5, back: 5},
		{name: "Vraska the Unseen", // a delayed trigger, about the source
			ready: func(t *testing.T, b objectTable) (uuid.UUID, uuid.UUID) {
				vraska := effectstest.S82Walker(b.g, b.me.ID, "Vraska the Unseen", "0d2bbce0-8c27-4b82-ab62-51a0c3cfc9b0", 5)
				id := effectstest.B12Creature(b.g, b.opp.ID, "Bear", "Creature — Bear", 2, 2)
				effectstest.S82Activate(t, b.g, b.me.ID, vraska, 0, game.ActivateAbilityParams{})
				effectstest.PassPriorityAroundTable(t, b.g)
				effectstest.DealCombatDamageToPlayer(b.g, id, vraska, 2)
				b.g.RunStateChecksForTest()
				return id, vraska
			},
			measure: onTheBattlefield, here: 0, back: 1},
		{name: "Acidic Dagger", // a delayed trigger, about the target
			ready: func(t *testing.T, b objectTable) (uuid.UUID, uuid.UUID) {
				dagger := effectstest.B12Push(b.g, b.me.ID, "Acidic Dagger", "Artifact", "bf034a20-e362-4f38-9bf9-857777c62598", 0, 0)
				mine := effectstest.B12Creature(b.g, b.me.ID, "Mine", "Creature — Bear", 2, 5)
				id := effectstest.B12Creature(b.g, b.opp.ID, "Bear", "Creature — Bear", 0, 9)
				effectstest.B09AddColorless(b.me, 4)
				effectstest.S82Activate(t, b.g, b.me.ID, dagger, 0, game.ActivateAbilityParams{Targets: effectstest.S82TargetCard(mine)})
				effectstest.PassPriorityAroundTable(t, b.g)
				effectstest.DealCombatDamageToPlayer(b.g, mine, id, 1)
				b.g.RunStateChecksForTest()
				return id, dagger
			},
			measure: onTheBattlefield, here: 0, back: 1},
	}
	for _, tc := range rows {
		for _, cameBack := range []bool{false, true} {
			g := effectstest.NewCatalogGame(t)
			me, opp := effectstest.SeatsForCombat(g)
			effectstest.AdvanceToMain(t, g)
			b := objectTable{g, me, opp}
			subject, other := tc.ready(t, b)
			if len(g.StackMeta) == 0 {
				t.Fatalf("%s: setup: nothing is waiting", tc.name)
			}
			want := tc.here
			if cameBack {
				effectstest.FlickerInResponse(t, g, subject)
				want = tc.back
			}
			// The object is on the item, so it survives a restore.
			b.g = effectstest.RestoreThroughJSON(t, g)
			effectstest.PassPriorityAroundTable(t, b.g)
			if got := tc.measure(t, b, subject, other); got != want {
				t.Errorf("%s, came back %v: got %d, want %d", tc.name, cameBack, got, want)
			}
		}
	}
}

// Teferi's Veil schedules its delayed trigger as the attack trigger resolves,
// so the attacker can become a new object before it does or after.
func TestTeferisVeilPhasesOutOnlyTheCreatureThatAttacked(t *testing.T) {
	for _, when := range []string{"never", "before it resolves", "before end of combat"} {
		g := effectstest.NewCatalogGame(t)
		me, opp := effectstest.SeatsForCombat(g)
		effectstest.B12Push(g, me.ID, "Teferi's Veil", "Enchantment", "c6db2ea4-954c-443b-9603-c41596555c31", 0, 0)
		id := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
		effectstest.DeclareAttack(t, g, opp.ID, id)
		effectstest.LockInAttacks(t, g)
		if when == "before it resolves" {
			effectstest.FlickerInResponse(t, g, id)
		}
		effectstest.PassPriorityAroundTable(t, g)
		if when == "before end of combat" {
			effectstest.FlickerInResponse(t, g, id)
		}
		effectstest.AdvanceTo(t, g, game.StepEndCombat)
		effectstest.PassPriorityAroundTable(t, g)
		if got := effectstest.PhasedOutInCatalogGame(g, id); got != (when == "never") {
			t.Errorf("a new object %s: phased out = %v", when, got)
		}
	}
}

// Scriv's Contract: "its controller" of a creature that is gone is the player
// who last controlled it, not who controls its card now, nor who attacked.
func TestAContractCostsTheLastControllerOfTheCreature(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := effectstest.SeatsForCombat(g)
	third := g.Seats[3]
	id := effectstest.PushTestPermanent(g, opp.ID, game.Card{Name: "Bear", TypeLine: "Creature — Bear", Power: 2, Toughness: 2, Keywords: []string{"haste"}})
	g.WithWriteLock(func() {
		contract := effects.ContractToken()
		if _, err := g.CreateTokensForEffect(opp.ID, contract, 1, game.TokenEntryOptions{
			AttachedTo: game.TargetRef{Kind: game.TargetCard, ID: id},
		}); err != nil {
			t.Fatal(err)
		}
	})
	control := func(p *game.Player) {
		g.WithWriteLock(func() {
			if !g.GainControlForEffect(uuid.New(), id, p.ID, game.IndefiniteDuration(), "test") {
				t.Fatal("setup: control did not change")
			}
		})
		g.RunStateChecksForTest()
		if got := effectstest.ControllerOf(t, g, id); got != p.ID {
			t.Fatalf("setup: %v controls it", got)
		}
	}
	control(me)
	effectstest.DeclareAttack(t, g, opp.ID, id)
	effectstest.LockInAttacks(t, g)
	waitingAbout(t, "Contract", g, id)
	control(third)
	mine, theirs, last := me.Life, opp.Life, third.Life
	effectstest.FlickerInResponse(t, g, id) // back under its owner, opp
	effectstest.PassPriorityAroundTable(t, g)
	if me.Life != mine || opp.Life != theirs || third.Life != last-2 {
		t.Errorf("life changed by %d (attacked), %d (owns it), %d (controlled it last), want 0, 0, -2",
			me.Life-mine, opp.Life-theirs, third.Life-last)
	}
}

const shieldedByFaithOracle = "79085dea-8daa-41c0-a975-61e3e6da2e26"

// oneCardPool is a catalog of one card, for a random pick.
type oneCardPool struct{ card game.Card }

func (p oneCardPool) CatalogCardFacts() []game.CatalogCardFacts {
	return []game.CatalogCardFacts{game.FactsOfCatalogCard(p.card)}
}

func (p oneCardPool) CatalogCardTemplate(oracleID string) (game.Card, bool) {
	return p.card, oracleID == p.card.OracleID
}

// A token put onto the battlefield blocking a creature that has gone enters
// all the same and blocks nothing (CR 506.3e).
func TestATokenBlockingACreatureThatCameBackBlocksNothing(t *testing.T) {
	for _, cameBack := range []bool{false, true} {
		g := effectstest.NewCatalogGame(t)
		me, opp := effectstest.SeatsForCombat(g)
		brimaz := effectstest.B12Push(g, opp.ID, "Brimaz, King of Oreskos", "Legendary Creature — Cat Soldier", "49471b65-be9d-4ded-b2e5-dfc81b306b54", 3, 4)
		raider := pushSubject(g, me.ID, "Raider", "Creature — Bear")
		effectstest.AttackIntoBlocks(t, g, opp.ID, raider)
		if err := g.DeclareBlocker(brimaz, raider); err != nil {
			t.Fatal(err)
		}
		effectstest.LockInBlocks(t, g)
		waitingAbout(t, "Brimaz", g, raider)
		if cameBack {
			effectstest.FlickerInResponse(t, g, raider)
			// The new creature is attacking too, as one put in with ninjutsu is.
			effectstest.FindBattlefieldCardForTest(g, raider).AttackingTarget = opp.ID
		}
		effectstest.PassPriorityAroundTable(t, g)
		made, blocking := 0, false
		for _, c := range g.Battlefield.Cards {
			if c.Name == "Cat Soldier" {
				made++
				blocking = c.IsBlockingAttacker(raider)
			}
		}
		if made != 1 || blocking == cameBack {
			t.Errorf("came back %v: %d tokens, blocking %v", cameBack, made, blocking)
		}
	}
}
