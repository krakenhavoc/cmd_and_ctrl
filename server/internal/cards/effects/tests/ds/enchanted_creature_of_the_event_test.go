package testsds

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// enchanted_creature_of_the_event_test.go — "Whenever enchanted creature
// <does something>, … it": "it" is the creature that did, also when the Aura
// is moved to another creature, or leaves, before the ability resolves
// (Laccolith Rig's ruling: "Moving the enchantment after the ability triggers
// will not affect which creatures are affected").

// auraTriggerBoard is my 2/2 Bear wearing the Aura and my 3/3 Ox beside it,
// with an opponent's 1/20 Victim and 0/20 Wall.
type auraTriggerBoard struct {
	g                             *game.Game
	me, opp                       *game.Player
	aura, bear, ox, victim, block uuid.UUID
}

func newAuraTriggerBoard(t *testing.T, name, oracle string) auraTriggerBoard {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	b := auraTriggerBoard{g: g, me: g.Seats[0], opp: g.Seats[1]}
	b.bear = effectstest.B12Creature(g, b.me.ID, "Bear", "Creature — Bear", 2, 2)
	b.ox = effectstest.B12Creature(g, b.me.ID, "Ox", "Creature — Ox", 3, 3)
	b.victim = effectstest.B12Creature(g, b.opp.ID, "Victim", "Creature — Test", 1, 20)
	b.block = effectstest.B12Creature(g, b.opp.ID, "Wall", "Creature — Wall", 0, 20)
	effectstest.AdvanceToMain(t, g)
	b.aura = effectstest.AuraCast(t, g, name, oracle, b.bear)
	return b
}

// respond casts Aura Finesse to move the Aura to the Ox, or Disenchant to
// destroy it, while the Aura's ability is on the stack, and resolves that.
func (b auraTriggerBoard) respond(t *testing.T, move bool) {
	t.Helper()
	spell := game.Card{InstanceID: uuid.New(), TypeLine: "Instant", Owner: b.me.ID, Controller: b.me.ID}
	targets := effectstest.CardTarget(b.aura)
	done := func() bool { return !b.g.Battlefield.Contains(b.aura) }
	spell.Name, spell.OracleID, spell.ManaCost, spell.Colors = "Disenchant", "a7e97fa9-4b72-4548-b854-5be5f18a6f1a", "{1}{W}", []string{"W"}
	if move {
		spell.Name, spell.OracleID, spell.ManaCost, spell.Colors = "Aura Finesse", "445c46d1-b571-4fe9-92cc-2873242d748f", "{U}", []string{"U"}
		targets = effectstest.CardTargets(b.aura, b.ox)
		done = func() bool { return effectstest.AttachedTo(t, b.g, b.aura, b.ox) }
	}
	b.me.Hand.PushTop(spell)
	if err := b.g.CastSpell(b.me.ID, spell.InstanceID, game.CastSpellParams{Targets: targets}); err != nil {
		t.Fatalf("cast %s: %v", spell.Name, err)
	}
	for i := 0; i < 8 && !done(); i++ {
		if err := b.g.PassPriority(); err != nil {
			t.Fatal(err)
		}
	}
	if !done() || effectstest.TriggerOnStack(b.g, b.aura) == nil {
		t.Fatalf("setup: %s did not resolve with the Aura's ability still on the stack", spell.Name)
	}
}

// attack sends the Bear at the opponent and, for an ability that waits for
// blocks, finishes the block declaration (the Wall blocking if `blocked`).
func (b auraTriggerBoard) attack(t *testing.T, toBlocks, blocked bool) {
	t.Helper()
	effectstest.B64ReadyToAttack(b.g, b.bear)
	effectstest.DeclareAttack(t, b.g, b.opp.ID, b.bear)
	if !toBlocks {
		return
	}
	effectstest.AdvanceTo(t, b.g, game.StepDeclareBlockers)
	if blocked {
		if err := b.g.DeclareBlocker(b.block, b.bear); err != nil {
			t.Fatal(err)
		}
	}
	effectstest.FinishBlockDeclarations(t, b.g)
}

// sayYes resolves the stack, answering the one yes-or-no question with yes.
func (b auraTriggerBoard) sayYes(t *testing.T) {
	t.Helper()
	effectstest.PassPriorityAroundTable(t, b.g)
	c := effectstest.PendingOfKind(b.g, game.PendingChoiceConfirm)
	if c == nil {
		t.Fatal("the ability asked nothing")
	}
	if err := b.g.ResolveConfirm(c.ID, c.Chooser, true); err != nil {
		t.Fatal(err)
	}
}

func TestExtraArmsDamageComesFromTheCreatureThatAttacked(t *testing.T) {
	for _, move := range []bool{true, false} {
		b := newAuraTriggerBoard(t, "Extra Arms", "1470f614-88eb-4d3c-bc4f-270dfb512b6c")
		b.attack(t, false, false)
		effectstest.AnswerPickTarget(t, b.g, b.victim)
		b.respond(t, move)
		effectstest.PassPriorityAroundTable(t, b.g)
		source := uuid.Nil
		for _, ev := range b.g.Events {
			if ev.Kind == game.EventDealDamage && ev.Target == b.victim {
				source = ev.Source
			}
		}
		if source != b.bear {
			t.Errorf("moved %v: the damage came from %v, want the Bear that attacked (%v; the Ox is %v)", move, source, b.bear, b.ox)
		}
	}
}

func TestThunderousMightPumpsTheCreatureThatAttacked(t *testing.T) {
	for _, move := range []bool{true, false} {
		b := newAuraTriggerBoard(t, "Thunderous Might", "d08117ec-e6ec-4c63-91d4-1bda59446c54")
		effectstest.B12Push(b.g, b.me.ID, "Red Rock", "Artifact", "", 0, 0)
		b.g.WithWriteLock(func() { b.g.Battlefield.Cards[len(b.g.Battlefield.Cards)-1].ManaCost = "{R}{R}" })
		b.attack(t, false, false)
		b.respond(t, move)
		effectstest.PassPriorityAroundTable(t, b.g)
		if got := effectstest.EffectivePower(t, b.g, b.bear); got != 4 {
			t.Errorf("moved %v: the 2/2 that attacked has power %d, want 4", move, got)
		}
		if got := effectstest.EffectivePower(t, b.g, b.ox); got != 3 {
			t.Errorf("moved %v: the 3/3 that did not attack has power %d, want 3", move, got)
		}
	}
}

func TestLaccolithRigShootsWithTheCreatureThatWasBlocked(t *testing.T) {
	for _, move := range []bool{true, false} {
		b := newAuraTriggerBoard(t, "Laccolith Rig", effectstest.NcdRig)
		b.attack(t, true, true)
		effectstest.AnswerPickTarget(t, b.g, b.victim)
		b.respond(t, move)
		b.sayYes(t)
		if got := effectstest.DamageMarkedOn(b.g, b.victim); got != 2 {
			t.Errorf("moved %v: the target took %d, want the Bear's 2", move, got)
		}
		if !effectstest.NcdMarked(b.g, b.bear) || effectstest.NcdMarked(b.g, b.ox) {
			t.Errorf("moved %v: assigns no combat damage: Bear %v (want true), Ox %v (want false)", move, effectstest.NcdMarked(b.g, b.bear), effectstest.NcdMarked(b.g, b.ox))
		}
	}
}

func TestFarrelsMantleShootsWithTheCreatureThatWasNotBlocked(t *testing.T) {
	for _, move := range []bool{true, false} {
		b := newAuraTriggerBoard(t, "Farrel's Mantle", effectstest.NcdMantle)
		b.attack(t, true, false)
		effectstest.AnswerPickTarget(t, b.g, b.victim)
		b.respond(t, move)
		b.sayYes(t)
		if got := effectstest.DamageMarkedOn(b.g, b.victim); got != 4 {
			t.Errorf("moved %v: the target took %d, want the Bear's 2 plus 2", move, got)
		}
		if !effectstest.NcdMarked(b.g, b.bear) || effectstest.NcdMarked(b.g, b.ox) {
			t.Errorf("moved %v: assigns no combat damage: Bear %v (want true), Ox %v (want false)", move, effectstest.NcdMarked(b.g, b.bear), effectstest.NcdMarked(b.g, b.ox))
		}
	}
}

func TestCloakOfConfusionStopsTheCreatureThatWasNotBlocked(t *testing.T) {
	for _, move := range []bool{true, false} {
		b := newAuraTriggerBoard(t, "Cloak of Confusion", effectstest.NcdCloak)
		effectstest.PushHandCard(b.g, b.opp)
		hand := b.opp.Hand.Size()
		b.attack(t, true, false)
		b.respond(t, move)
		b.sayYes(t)
		if got := hand - b.opp.Hand.Size(); got != 1 {
			t.Errorf("moved %v: the defending player discarded %d, want 1", move, got)
		}
		if !effectstest.NcdMarked(b.g, b.bear) || effectstest.NcdMarked(b.g, b.ox) {
			t.Errorf("moved %v: assigns no combat damage: Bear %v (want true), Ox %v (want false)", move, effectstest.NcdMarked(b.g, b.bear), effectstest.NcdMarked(b.g, b.ox))
		}
	}
}

func TestFatalMutationDestroysTheCreatureThatWasTurnedFaceUp(t *testing.T) {
	for _, move := range []bool{true, false} {
		b := newAuraTriggerBoard(t, "Fatal Mutation", "26d3077f-ad1f-47fb-a96d-8aac4bdef8a3")
		b.g.WithWriteLock(func() {
			b.g.EmitEvent(game.Event{Kind: game.EventTurnedFaceUp, CardID: b.bear, Actor: b.me.ID})
		})
		b.g.RunStateChecksForTest()
		b.respond(t, move)
		effectstest.PassPriorityAroundTable(t, b.g)
		if b.g.Battlefield.Contains(b.bear) || !b.g.Battlefield.Contains(b.ox) {
			t.Errorf("moved %v: on the battlefield: Bear %v (want false), Ox %v (want true)", move, b.g.Battlefield.Contains(b.bear), b.g.Battlefield.Contains(b.ox))
		}
	}
}
