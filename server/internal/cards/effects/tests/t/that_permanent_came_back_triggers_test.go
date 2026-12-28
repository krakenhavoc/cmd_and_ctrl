package testst

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// that_permanent_came_back_triggers_test.go: "it" and "that creature" name the object
// the trigger's event was about. One that died in response and came back
// under the same card is a new object (CR 400.7), so the trigger leaves it
// alone. Each case also runs with nothing in response, so a trigger that never
// fires can't pass, and with a save and restore while the trigger waits.

type subjectCase struct {
	name string
	// setUp leaves the card's trigger on the stack about subject.
	setUp func(t *testing.T, g *game.Game, me, opp *game.Player) (subject uuid.UUID, owner *game.Player)
	// measure reads what the trigger does to subject: here when subject never
	// left, back when it died and came back and the trigger left it alone.
	measure    func(t *testing.T, g *game.Game, subject uuid.UUID) int
	here, back int
	// bypass says how the card acts without a guarded primitive. Until that
	// changes the came-back case pins the wrong answer, `here`: a case that
	// starts to pass fails, and loses its mark.
	bypass string
}

func subjectAttacks(t *testing.T, g *game.Game, me, opp *game.Player, id uuid.UUID) {
	t.Helper()
	effectstest.DeclareAttack(t, g, opp.ID, id)
	effectstest.LockInAttacks(t, g)
}

func pushSubject(g *game.Game, owner uuid.UUID, name, typeLine string, keywords ...string) uuid.UUID {
	return effectstest.PushTestPermanent(g, owner, game.Card{Name: name, TypeLine: typeLine, Power: 2, Toughness: 9, Keywords: keywords})
}

func oneIf(b bool) int {
	if b {
		return 1
	}
	return 0
}

// attachedNamed reports whether a permanent of a name is attached to id.
func attachedNamed(g *game.Game, name string, id uuid.UUID) bool {
	found := false
	g.ReadSnapshot(func() {
		for _, c := range g.Battlefield.Cards {
			found = found || (c.Name == name && c.IsAttachedTo(id))
		}
	})
	return found
}

// subjectTrigger is the trigger on the stack whose event names id.
func subjectTrigger(t *testing.T, g *game.Game, id uuid.UUID) uuid.UUID {
	t.Helper()
	for key, item := range g.StackMeta {
		if item.Trigger != nil && item.Trigger.Event.CardID == id {
			return key
		}
	}
	t.Fatal("setup: no trigger about the creature is on the stack")
	return uuid.Nil
}

var subjectCases = []subjectCase{
	{name: "Fervent Charge", // BoostUntilEOT
		setUp: func(t *testing.T, g *game.Game, me, opp *game.Player) (uuid.UUID, *game.Player) {
			effectstest.B12Push(g, me.ID, "Fervent Charge", "Enchantment", "6226db2b-d1a8-4c41-b802-67d3f65d2ca3", 0, 0)
			bear := pushSubject(g, me.ID, "Bear", "Creature — Bear")
			subjectAttacks(t, g, me, opp, bear)
			return bear, me
		},
		// A 2/9 with +2/+2, or a 3/10 with the counter Undying Evil gave it.
		measure: effectstest.EffectivePowerWithCounters, here: 4, back: 3},
	{name: "Surrak and Goreclaw", // AddCounter
		setUp: func(t *testing.T, g *game.Game, me, _ *game.Player) (uuid.UUID, *game.Player) {
			effectstest.B12Push(g, me.ID, "Surrak and Goreclaw", "Legendary Creature — Human Bear", "95be5f72-1f81-4ec6-9bd9-f0b07bfc874b", 6, 5)
			effectstest.AdvanceToMain(t, g)
			bear := pushSubject(g, me.ID, "Bear", "Creature — Bear")
			effectstest.EmitETBForTest(g, me.ID, bear)
			return bear, me
		},
		// The one that came back has Undying Evil's counter and the counter of
		// its own entry. A third is the old trigger's.
		measure: func(_ *testing.T, g *game.Game, id uuid.UUID) int {
			return effectstest.CounterCount(g, id, game.CounterPlusOne)
		}, here: 1, back: 2},
	{name: "Circle of Flame", // DealDamage
		setUp: func(t *testing.T, g *game.Game, me, opp *game.Player) (uuid.UUID, *game.Player) {
			effectstest.B12Push(g, opp.ID, "Circle of Flame", "Enchantment", "c31801e6-2444-4158-8e19-2afe751d7cff", 0, 0)
			bear := pushSubject(g, me.ID, "Bear", "Creature — Bear")
			subjectAttacks(t, g, me, opp, bear)
			return bear, me
		},
		measure: effectstest.DamageOn, here: 1, back: 0,
		bypass: "DealDamage does not ask (ADR 0018)"},
	{name: "Cryoshatter", // DestroyTarget
		setUp: func(t *testing.T, g *game.Game, me, opp *game.Player) (uuid.UUID, *game.Player) {
			bear := pushSubject(g, opp.ID, "Bear", "Creature — Bear")
			effectstest.CastCatalogSpell(t, g, "Cryoshatter", "Enchantment — Aura", "865715e9-6759-4e01-803d-702c959e386e", effectstest.CardRefs(bear))
			effectstest.PassPriorityAroundTable(t, g)
			effectstest.TapForTest(t, g, bear)
			return bear, opp
		},
		measure: func(_ *testing.T, g *game.Game, id uuid.UUID) int {
			return oneIf(!g.Battlefield.Contains(id))
		}, here: 1, back: 0},
	{name: "Gruul Ragebeast", // fight
		setUp: func(t *testing.T, g *game.Game, me, opp *game.Player) (uuid.UUID, *game.Player) {
			wall := pushSubject(g, opp.ID, "Wall", "Creature — Wall")
			effectstest.B12Push(g, me.ID, "Gruul Ragebeast", "Creature — Beast", "e5fa93a3-0b2b-4477-ad3f-4fc1b325ca19", 6, 6)
			effectstest.AdvanceToMain(t, g)
			bear := pushSubject(g, me.ID, "Bear", "Creature — Bear")
			effectstest.EmitETBForTest(g, me.ID, bear)
			effectstest.AnswerTriggerTargets(t, g, me.ID, wall)
			return bear, me
		},
		// The one that came back fights for its own entry, once.
		measure: effectstest.DamageOn, here: 2, back: 2},
	{name: "Super-Soldier Serum", // AttachForEffect
		setUp: func(t *testing.T, g *game.Game, me, opp *game.Player) (uuid.UUID, *game.Player) {
			bear := pushSubject(g, me.ID, "Bear", "Creature — Bear")
			effectstest.CastCatalogSpell(t, g, "Super-Soldier Serum", "Enchantment — Aura", "6f2ba142-5e7c-4709-ae03-e028cb2a9872", effectstest.CardRefs(bear))
			effectstest.PassPriorityAroundTable(t, g)
			blade := effectstest.B12Permanent(g, me.ID, "Blade", "Artifact — Equipment")
			subjectAttacks(t, g, me, opp, bear)
			effectstest.AnswerTriggerTargets(t, g, me.ID, blade)
			return bear, me
		},
		measure: func(_ *testing.T, g *game.Game, id uuid.UUID) int {
			return oneIf(attachedNamed(g, "Blade", id))
		}, here: 1, back: 0,
		bypass: "AttachForEffect takes no item"},
	{name: "Wand of Orcus", // GrantKeywordUntilEOT.Match
		setUp: func(t *testing.T, g *game.Game, me, opp *game.Player) (uuid.UUID, *game.Player) {
			bear := pushSubject(g, me.ID, "Bear", "Creature — Bear")
			wand := effectstest.B12Push(g, me.ID, "Wand of Orcus", "Legendary Artifact — Equipment", "9fd521d5-baa3-4054-a990-d23265863c71", 0, 0)
			effectstest.AttachForTest(t, g, wand, bear)
			subjectAttacks(t, g, me, opp, bear)
			return bear, me
		},
		measure: func(t *testing.T, g *game.Game, id uuid.UUID) int {
			return oneIf(effectstest.EffectiveAbilitiesContain(t, g, id, "deathtouch"))
		}, here: 1, back: 0,
		bypass: "a Match closure compares the ID"},
	{name: "Fighter Class", // an ObjectRef made at resolution
		setUp: func(t *testing.T, g *game.Game, me, opp *game.Player) (uuid.UUID, *game.Player) {
			class := effectstest.PushClass(g, me.ID, "Fighter Class", "Enchantment — Class", "8a280ba8-6b7b-46dd-9c2b-6d0027cfff30")
			g.WithWriteLock(func() {
				if err := g.SetClassLevelForEffect(class, 3); err != nil {
					t.Fatal(err)
				}
			})
			bear := pushSubject(g, me.ID, "Bear", "Creature — Bear")
			wall := pushSubject(g, opp.ID, "Wall", "Creature — Wall")
			subjectAttacks(t, g, me, opp, bear)
			effectstest.AnswerTriggerTargets(t, g, me.ID, wall)
			return bear, me
		},
		measure: func(_ *testing.T, g *game.Game, _ uuid.UUID) int {
			return len(effectstest.BlocksAttackerRecords(g))
		}, here: 1, back: 0,
		bypass: "the ObjectRef is made at resolution"},
}

func TestATriggerLeavesAPermanentThatDiedAndCameBackAlone(t *testing.T) {
	const stillThere, cameBack, savedAfter = "still there", "came back", "came back, saved and restored"
	for _, tc := range subjectCases {
		for _, mode := range []string{stillThere, cameBack, savedAfter} {
			t.Run(tc.name+"/"+mode, func(t *testing.T) {
				g := effectstest.NewCatalogGame(t)
				me, opp := effectstest.SeatsForCombat(g)
				subject, owner := tc.setUp(t, g, me, opp)
				g.RunStateChecksForTest()
				waiting := subjectTrigger(t, g, subject)
				if mode != stillThere {
					diesAndReturnsTo(t, g, opp, owner, subject)
					if g.StackMeta[waiting] == nil {
						t.Fatal("setup: the trigger resolved before the creature came back")
					}
				}
				if mode == savedAfter {
					g = effectstest.RestoreThroughJSON(t, g)
				}
				for i := 0; i < 4; i++ {
					// The entry trigger of the one that came back wants a target.
					effectstest.PassPriorityAroundTable(t, g)
					if c := effectstest.LatestPickTarget(g, me.ID); c != nil {
						effectstest.AnswerTriggerTargets(t, g, me.ID, c.PickTargetCards[0])
					}
				}
				got := tc.measure(t, g, subject)
				switch {
				case mode == stillThere && got != tc.here:
					t.Errorf("%s: got %d, want %d", tc.name, got, tc.here)
				case mode != stillThere && tc.bypass != "" && got != tc.here:
					t.Errorf("%s: got %d; it no longer acts on the new object, so drop its bypass mark (%s)", tc.name, got, tc.bypass)
				case mode != stillThere && tc.bypass == "" && got != tc.back:
					t.Errorf("%s: got %d, want %d", tc.name, got, tc.back)
				}
			})
		}
	}
}
