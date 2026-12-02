package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Champions of Kamigawa, S82 OLD gap batch d108 (#5603): each test plays the
// real cast, activation, trigger or combat on a catalog table.

const (
	d108CutTheTethers   = "9af9b8de-eff6-48da-979b-4125e7965a11"
	d108DanceOfShadows  = "67758f9f-4c5a-444b-957c-3a801bdb7eba"
	d108DevotedRetainer = "54970935-b3d3-4f65-a262-c4975f2787e5"
	d108DrippingTongue  = "78b1cb2d-1b48-4068-b6f3-8727ef9e8080"
	d108Earthshaker     = "944904a4-aab6-4ad9-96d7-6a3e47c118ca"
	d108EerieProcession = "58dde1b0-bb01-4f72-9408-21c0404c1cfd"
	d108EmberFist       = "52a98d1c-602b-4893-870c-190317294181"
	d108FeastOfWorms    = "905889fb-a123-4f7a-afc6-b4c6ccac9105"
	d108FeralDeceiver   = "c3b8ea58-d84f-4c60-9f72-e4ec389eb93c"
	d108FieldOfReality  = "4e16f537-8c36-4bd5-9ae6-0877ccfd983e"
)

func TestD108CardsAreRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		d108CutTheTethers: "Cut the Tethers", d108DanceOfShadows: "Dance of Shadows",
		d108DevotedRetainer: "Devoted Retainer", d108DrippingTongue: "Dripping-Tongue Zubera",
		d108Earthshaker: "Earthshaker", d108EerieProcession: "Eerie Procession",
		d108EmberFist: "Ember-Fist Zubera", d108FeastOfWorms: "Feast of Worms",
		d108FeralDeceiver: "Feral Deceiver", d108FieldOfReality: "Field of Reality",
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok {
			t.Errorf("%s is not registered", name)
			continue
		}
		if spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: name %q, completeness %v, caveats %v", name, spec.Name, spec.Completeness, spec.Caveats)
		}
	}
}

func d108Kill(t *testing.T, g *game.Game, ids ...uuid.UUID) {
	t.Helper()
	g.WithWriteLock(func() {
		for _, id := range ids {
			if err := g.DestroyPermanentForEffect(id); err != nil {
				t.Fatalf("destroy: %v", err)
			}
		}
	})
	effectstest.PassPriorityAroundTable(t, g)
}

func TestD108CutTheTethersAsksEachSpiritsOwner(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], effectstest.OpponentOf(g)
	mine := effectstest.B12Creature(g, me.ID, "My Spirit", "Creature — Spirit", 2, 2)
	theirs := effectstest.B12Creature(g, opp.ID, "Their Spirit", "Creature — Spirit", 2, 2)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.CastCatalogSpell(t, g, "Cut the Tethers", "Sorcery", d108CutTheTethers, nil)
	effectstest.PassPriorityAroundTable(t, g)
	if !effectstest.HasPayUnlessFor(g, me.ID) || !effectstest.HasPayUnlessFor(g, opp.ID) {
		t.Fatal("each Spirit's owner was not offered the {3}")
	}
	effectstest.FloatMana(t, g, me, "{C}{C}{C}")
	effectstest.AnswerPayUnless(t, g, me.ID, true)
	effectstest.AnswerPayUnless(t, g, opp.ID, false)
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Battlefield.Contains(mine) {
		t.Error("the Spirit whose owner paid {3} was returned")
	}
	if g.Battlefield.Contains(theirs) || !opp.Hand.Contains(theirs) {
		t.Error("the Spirit whose owner declined was not returned to its owner's hand")
	}
	if !g.Battlefield.Contains(bear) {
		t.Error("a non-Spirit was returned")
	}
}

func TestD108DanceOfShadowsGivesYourCreaturesPowerAndFear(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], effectstest.OpponentOf(g)
	mine := effectstest.B12Creature(g, me.ID, "Mine", "Creature — Bear", 2, 2)
	theirs := effectstest.B12Creature(g, opp.ID, "Theirs", "Creature — Bear", 2, 2)
	effectstest.CastCatalogSpell(t, g, "Dance of Shadows", "Sorcery — Arcane", d108DanceOfShadows, nil)
	effectstest.PassPriorityAroundTable(t, g)
	if p, tough := effectstest.EffectivePTOf(t, g, mine); p != 3 || tough != 2 || !effectstest.HasEffectiveKeyword(t, g, mine, "fear") {
		t.Errorf("my creature is %d/%d, fear %v; want 3/2 with fear", p, tough, effectstest.HasEffectiveKeyword(t, g, mine, "fear"))
	}
	if p, _ := effectstest.EffectivePTOf(t, g, theirs); p != 2 || effectstest.HasEffectiveKeyword(t, g, theirs, "fear") {
		t.Error("an opponent's creature got the bonus")
	}
	effectstest.EndTurn(t, g)
	if effectstest.HasEffectiveKeyword(t, g, mine, "fear") {
		t.Error("fear outlasted the turn")
	}
}

func TestD108DevotedRetainerHasBushido(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	id := effectstest.B12Push(g, me.ID, "Devoted Retainer", "Creature — Human Samurai", d108DevotedRetainer, 1, 1)
	g.WithWriteLock(func() {
		g.EmitEvent(game.Event{Kind: game.EventBecomesBlocked, Actor: opp.ID, Source: id, CardID: id, Target: id})
	})
	effectstest.PassPriorityAroundTable(t, g)
	if p, tough := effectstest.EffectivePTOf(t, g, id); p != 2 || tough != 2 {
		t.Errorf("the Retainer is %d/%d after becoming blocked, want 2/2", p, tough)
	}
}

func TestD108DrippingTongueZuberaMakesATokenPerZuberaThatDied(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], effectstest.OpponentOf(g)
	dripping := effectstest.B12Push(g, me.ID, "Dripping-Tongue Zubera", "Creature — Zubera Spirit", d108DrippingTongue, 1, 2)
	other := effectstest.B12Creature(g, opp.ID, "Other Zubera", "Creature — Zubera Spirit", 1, 2)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	d108Kill(t, g, bear, other)
	d108Kill(t, g, dripping)
	if n := effectstest.CountBattlefieldByName(g, "Spirit"); n != 2 {
		t.Errorf("%d Spirit tokens, want 2 (two Zubera died this turn)", n)
	}
}

func TestD108EmberFistZuberaDealsDamagePerZuberaThatDied(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], effectstest.OpponentOf(g)
	ember := effectstest.B12Push(g, me.ID, "Ember-Fist Zubera", "Creature — Zubera Spirit", d108EmberFist, 1, 2)
	other := effectstest.B12Creature(g, me.ID, "Other Zubera", "Creature — Zubera Spirit", 1, 2)
	d108Kill(t, g, other)
	life := opp.Life
	d108Kill(t, g, ember)
	effectstest.AnswerPickTargetPlayer(t, g, opp.ID)
	effectstest.PassPriorityAroundTable(t, g)
	if got := life - opp.Life; got != 2 {
		t.Errorf("the target lost %d life, want 2 (two Zubera died this turn)", got)
	}
}

func TestD108EarthshakerDamagesCreaturesWithoutFlyingOnSpiritOrArcaneCasts(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], effectstest.OpponentOf(g)
	shaker := effectstest.B12Push(g, me.ID, "Earthshaker", "Creature — Spirit", d108Earthshaker, 4, 5)
	bear := effectstest.B12Creature(g, opp.ID, "Bear", "Creature — Bear", 2, 2)
	big := effectstest.B12Creature(g, opp.ID, "Big", "Creature — Giant", 3, 3)
	bird := effectstest.B12Creature(g, opp.ID, "Bird", "Creature — Bird", 2, 2)
	g.WithWriteLock(func() {
		if c := effectstest.FindBattlefieldCardForTest(g, bird); c != nil {
			c.Keywords = append(c.Keywords, "flying")
		}
	})
	effectstest.CastCatalogSpell(t, g, "Plain Sorcery", "Sorcery", "", nil)
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Battlefield.Contains(bear) {
		t.Fatal("a spell that is neither Spirit nor Arcane triggered Earthshaker")
	}
	effectstest.CastCatalogSpell(t, g, "Arcane Spell", "Instant — Arcane", "", nil)
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(bear) {
		t.Error("the 2/2 without flying survived 2 damage")
	}
	for name, id := range map[string]uuid.UUID{"the 3/3": big, "the flier": bird, "Earthshaker": shaker} {
		if !g.Battlefield.Contains(id) {
			t.Errorf("%s died", name)
		}
	}
	if effectstest.TmtB1Card(t, g, bird).DamageMarked != 0 {
		t.Error("the flying creature was dealt damage")
	}
	if effectstest.TmtB1Card(t, g, big).DamageMarked != 2 || effectstest.TmtB1Card(t, g, shaker).DamageMarked != 2 {
		t.Error("the 3/3 and Earthshaker itself were each dealt 2")
	}
}

func TestD108EerieProcessionFetchesAnArcaneCard(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	me.Library.Cards = nil
	arcane := effectstest.TopOfLibrary(me, "Arcane Thing", "Instant — Arcane", "{U}")
	effectstest.TopOfLibrary(me, "Plain Thing", "Instant", "{U}")
	effectstest.CastCatalogSpell(t, g, "Eerie Procession", "Sorcery — Arcane", d108EerieProcession, nil)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerSearchByID(t, g, me.ID, arcane)
	effectstest.PassPriorityAroundTable(t, g)
	if !me.Hand.Contains(arcane) {
		t.Error("the Arcane card was not put into hand")
	}
}

func TestD108FeastOfWormsDestroysALandAndPunishesALegendaryOne(t *testing.T) {
	for _, legendary := range []bool{true, false} {
		g := effectstest.NewCatalogGame(t)
		effectstest.AdvanceToMain(t, g)
		opp := effectstest.OpponentOf(g)
		typeLine := "Land"
		if legendary {
			typeLine = "Legendary Land"
		}
		target := effectstest.SeedLandOnBattlefield(g, opp.ID, "Target Land", typeLine)
		extra := effectstest.SeedLandOnBattlefield(g, opp.ID, "Extra Land", "Basic Land — Forest")
		effectstest.CastCatalogSpell(t, g, "Feast of Worms", "Sorcery — Arcane", d108FeastOfWorms,
			[]game.TargetRef{effectstest.CardRef(target)})
		effectstest.PassPriorityAroundTable(t, g)
		effectstest.AnswerSacrifice(t, g, opp.ID, extra)
		effectstest.PassPriorityAroundTable(t, g)
		if g.Battlefield.Contains(target) {
			t.Errorf("legendary %v: the target land survived", legendary)
		}
		if got := !g.Battlefield.Contains(extra); got != legendary {
			t.Errorf("legendary %v: the other land was sacrificed = %v", legendary, got)
		}
	}
}

func TestD108FeralDeceiverRevealsForALand(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	id := effectstest.B12Push(g, me.ID, "Feral Deceiver", "Creature — Spirit", d108FeralDeceiver, 3, 2)
	effectstest.TopOfLibrary(me, "Forest", "Basic Land — Forest", "")
	effectstest.FloatMana(t, g, me, "{C}{C}")
	effectstest.B16Activate(t, g, me.ID, id, 1, game.ActivateAbilityParams{})
	effectstest.PassPriorityAroundTable(t, g)
	if p, tough := effectstest.EffectivePTOf(t, g, id); p != 5 || tough != 4 || !effectstest.HasEffectiveKeyword(t, g, id, "trample") {
		t.Errorf("after revealing a land the creature is %d/%d, trample %v; want 5/4 with trample", p, tough, effectstest.HasEffectiveKeyword(t, g, id, "trample"))
	}
}

func TestD108FieldOfRealityStopsSpiritBlockersAndReturnsToHand(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], effectstest.OpponentOf(g)
	attacker := effectstest.PushVanillaCreature(g, me.ID, "Attacker", 2, 2)
	spirit := effectstest.PushVanillaCreature(g, opp.ID, "Spirit Blocker", 1, 1)
	g.WithWriteLock(func() {
		if c := effectstest.FindBattlefieldCardForTest(g, spirit); c != nil {
			c.TypeLine = "Creature — Spirit"
		}
	})
	bear := effectstest.PushVanillaCreature(g, opp.ID, "Bear Blocker", 1, 1)
	effectstest.CastCatalogSpell(t, g, "Field of Reality", "Enchantment — Aura", d108FieldOfReality, []game.TargetRef{effectstest.CardRef(attacker)})
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
	if err := g.DeclareAttacker(attacker, opp.ID); err != nil {
		t.Fatalf("DeclareAttacker: %v", err)
	}
	effectstest.AdvanceTo(t, g, game.StepDeclareBlockers)
	if err := g.DeclareBlocker(spirit, attacker); err == nil {
		t.Error("a Spirit blocked the enchanted creature")
	}
	if err := g.DeclareBlocker(bear, attacker); err != nil {
		t.Errorf("a non-Spirit could not block it: %v", err)
	}
}

func TestD108FieldOfRealityReturnsToItsOwnersHand(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	host := effectstest.PushVanillaCreature(g, me.ID, "Host", 2, 2)
	aura := effectstest.CastCatalogSpell(t, g, "Field of Reality", "Enchantment — Aura", d108FieldOfReality, []game.TargetRef{effectstest.CardRef(host)})
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.FloatMana(t, g, me, "{U}{U}")
	effectstest.B16Activate(t, g, me.ID, aura, 0, game.ActivateAbilityParams{})
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(aura) || !me.Hand.Contains(aura) {
		t.Error("the Aura did not return to its owner's hand")
	}
}
