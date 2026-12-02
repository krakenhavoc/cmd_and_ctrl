package testscr

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// S82 gap batch d131 (#5465): Avacyn's Collar, the Symbol of Her Church and
// Arcanum Things.

const (
	d131CollarOracle = "2aa38529-9ae6-4479-99f6-ffb8065bd6e6"
	d131ThingsOracle = "91b316ed-c7c2-495a-b160-7f6cb1a78943"
)

func TestD131EveryCardIsRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		d131CollarOracle: "Avacyn's Collar, the Symbol of Her Church",
		d131ThingsOracle: "Arcanum Things",
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok || spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s registration: %+v", name, spec)
		}
	}
}

// Shackle {3}: attach to a creature you don't control, at sorcery speed only;
// the creature then can't attack, block or transform and its activated abilities
// (mana abilities too) can't be activated. Your own creature is not a legal target.
func TestD131CollarShackleLocksAnOpponentsCreature(t *testing.T) {
	g, me, opp := effectstest.P7Table(t)
	collar := effectstest.PushCatalogPermanent(g, me.ID, "Avacyn's Collar, the Symbol of Her Church", "Artifact — Equipment", d131CollarOracle, false)
	mine := effectstest.PushPermanent(g, me.ID, game.Card{Name: "Bear", TypeLine: "Creature — Bear", Power: 2, Toughness: 2})
	theirs := effectstest.PushPermanent(g, opp.ID, game.Card{Name: "Ogre", TypeLine: "Creature — Ogre", Power: 3, Toughness: 3})
	effectstest.FloatMana(t, g, me, "{C}{C}{C}")
	if err := g.ActivateCatalogAbility(me.ID, collar, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.B16TargetCard(mine)}); err == nil {
		t.Fatal("Shackle accepted a creature I control")
	}
	if err := g.ActivateCatalogAbility(me.ID, collar, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.B16TargetCard(theirs)}); err != nil {
		t.Fatalf("Shackle: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if host := effectstest.AttachmentHostOf(t, g, collar); host.ID != theirs {
		t.Fatalf("Collar attached to %v, want the Ogre", host.ID)
	}
	eff := effectstest.LayeredCard(t, g, theirs).Effective()
	if eff.Restrictions&game.CantAttackOrBlock != game.CantAttackOrBlock || eff.Restrictions&game.CantActivate == 0 ||
		eff.Restrictions&game.CantActivateMana == 0 || !eff.CantTransform {
		t.Fatalf("shackled creature restrictions %v transform-lock %v", eff.Restrictions, eff.CantTransform)
	}
	if mineEff := effectstest.LayeredCard(t, g, mine).Effective(); mineEff.Restrictions&game.CantAttack != 0 {
		t.Fatal("an unequipped creature was restricted")
	}
}

// Equip is not printed on the Collar: its only activated ability is Shackle.
func TestD131CollarHasOnlyShackle(t *testing.T) {
	spec, _ := effects.Lookup(d131CollarOracle)
	if len(spec.Activated) != 1 || spec.Activated[0].Equip || !spec.Activated[0].SorcerySpeed {
		t.Fatalf("activated abilities %+v, want one sorcery-speed non-equip Shackle", spec.Activated)
	}
}

// Equipped creature has flying.
func TestD131ArcanumThingsGivesFlying(t *testing.T) {
	g, me, _ := effectstest.P7Table(t)
	things := effectstest.PushCatalogPermanent(g, me.ID, "Arcanum Things", "Artifact — Equipment", d131ThingsOracle, false)
	bear := effectstest.PushPermanent(g, me.ID, game.Card{Name: "Bear", TypeLine: "Creature — Bear", Power: 2, Toughness: 2})
	effectstest.AttachForTest(t, g, things, bear)
	if !effectstest.HasEffectiveKeyword(t, g, bear, "flying") {
		t.Fatal("equipped creature lacks flying")
	}
}

// Equipment swap: this Equipment returns to hand, the chosen Equipment card
// enters attached to the creature this one was attached to.
func TestD131ArcanumThingsSwapExchangesAndReattaches(t *testing.T) {
	g, me, _ := effectstest.P7Table(t)
	things := effectstest.PushCatalogPermanent(g, me.ID, "Arcanum Things", "Artifact — Equipment", d131ThingsOracle, false)
	bear := effectstest.PushPermanent(g, me.ID, game.Card{Name: "Bear", TypeLine: "Creature — Bear", Power: 2, Toughness: 2})
	effectstest.AttachForTest(t, g, things, bear)
	rod := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: rod, Name: "Plain Rod", TypeLine: "Artifact — Equipment", Owner: me.ID, Controller: me.ID})
	other := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: other, Name: "Bolt", TypeLine: "Instant", Owner: me.ID, Controller: me.ID})
	effectstest.FloatMana(t, g, me, "{W}{C}{C}")
	idx := len(game.ActivatedAbilitiesForCard(game.Card{OracleID: d131ThingsOracle})) - 1
	if err := g.ActivateCatalogAbility(me.ID, things, idx, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("Equipment swap: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerChooseCards(t, g, me.ID, rod)
	effectstest.PassPriorityAroundTable(t, g)
	if _, ok := effectstest.BattlefieldCard(g, things); ok || !me.Hand.Contains(things) {
		t.Fatal("Arcanum Things did not return to hand")
	}
	if _, ok := effectstest.BattlefieldCard(g, rod); !ok {
		t.Fatal("the Equipment card did not enter")
	}
	if host := effectstest.AttachmentHostOf(t, g, rod); host.ID != bear {
		t.Fatalf("new Equipment attached to %v, want the Bear", host.ID)
	}
	if !me.Hand.Contains(other) {
		t.Fatal("the Instant left the hand")
	}
}

// An unattached Equipment swaps and the new one enters unattached; the swap
// does nothing when no Equipment card is in hand.
func TestD131ArcanumThingsSwapUnattachedAndEmptyHand(t *testing.T) {
	g, me, _ := effectstest.P7Table(t)
	things := effectstest.PushCatalogPermanent(g, me.ID, "Arcanum Things", "Artifact — Equipment", d131ThingsOracle, false)
	idx := len(game.ActivatedAbilitiesForCard(game.Card{OracleID: d131ThingsOracle})) - 1
	effectstest.FloatMana(t, g, me, "{W}{C}{C}")
	if err := g.ActivateCatalogAbility(me.ID, things, idx, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("swap with an empty hand: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if _, ok := effectstest.BattlefieldCard(g, things); !ok {
		t.Fatal("it left without an Equipment card in hand")
	}
	rod := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: rod, Name: "Plain Rod", TypeLine: "Artifact — Equipment", Owner: me.ID, Controller: me.ID})
	effectstest.FloatMana(t, g, me, "{W}{C}{C}")
	if err := g.ActivateCatalogAbility(me.ID, things, idx, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("swap: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerChooseCards(t, g, me.ID, rod)
	effectstest.PassPriorityAroundTable(t, g)
	if _, ok := effectstest.BattlefieldCard(g, rod); !ok {
		t.Fatal("the Equipment card did not enter")
	}
	if host := effectstest.AttachmentHostOf(t, g, rod); host.ID != uuid.Nil {
		t.Fatalf("an unattached swap attached the new Equipment to %v", host.ID)
	}
}
