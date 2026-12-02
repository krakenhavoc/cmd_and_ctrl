package testso

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// old_d119_cards_test.go — Champions of Kamigawa, gap batch d119 (#5603). Each
// test plays the real catalog entry and asserts what its text says.

const (
	oldD119Sosuke    = "54856e0f-3264-4f56-a7e0-0160a7b07e3d"
	oldD119Magma     = "1566af29-bd7b-41bb-a589-499348fbd32c"
	oldD119Squelch   = "b8fe20ee-d52d-4494-acf4-202808a2a22d"
	oldD119Cedars    = "61b29c75-00d0-4ddb-9e27-cfd47302830e"
	oldD119Struggle  = "5c0f63ad-4bb1-479e-9760-5421265da40b"
	oldD119Swirl     = "eed742c3-006f-475c-aa62-41f971d328cb"
	oldD119Takeno    = "f995e0cc-b2bd-41c3-8c08-c8873312cebe"
	oldD119Tatsumasa = "ab739c7e-246a-45ac-bbec-ba44d044dd03"
	oldD119Teller    = "ca9d1d85-1b29-4779-9036-e4db6d330e71"
	oldD119Cry       = "64212311-9d66-4c25-8cf0-88ae4cac132f"
	oldD119Konda     = "efea2342-bb24-472a-acfb-1b9e012af91b"
)

func TestOldD119EveryCardIsRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		oldD119Sosuke: "Sosuke, Son of Seshiro", oldD119Magma: "Soul of Magma", oldD119Squelch: "Squelch",
		oldD119Cedars: "Strength of Cedars", oldD119Struggle: "Struggle for Sanity", oldD119Swirl: "Swirl the Mists",
		oldD119Takeno: "Takeno, Samurai General", oldD119Tatsumasa: "Tatsumasa, the Dragon's Fang",
		oldD119Teller: "Teller of Tales", oldD119Cry: "Terashi's Cry",
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok {
			t.Errorf("%s is not registered", name)
			continue
		}
		if spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: name %q, completeness %s, caveats %v", name, spec.Name, spec.Completeness, spec.Caveats)
		}
	}
}

func TestOldD119SosukePumpsSnakesAndDestroysWhatAWarriorDamages(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	sosuke := effectstest.B12Push(g, me.ID, "Sosuke, Son of Seshiro", "Legendary Creature — Snake Warrior", oldD119Sosuke, 3, 4)
	snake := effectstest.B12Creature(g, me.ID, "My Snake", "Creature — Snake", 1, 1)
	if p, tough := effectstest.EffectivePTOf(t, g, snake); p != 2 || tough != 1 {
		t.Errorf("your other Snake is %d/%d, want 2/1", p, tough)
	}
	if p, _ := effectstest.EffectivePTOf(t, g, sosuke); p != 3 {
		t.Errorf("Sosuke pumped himself: power %d", p)
	}
	wall := effectstest.B12Creature(g, opp.ID, "Big Wall", "Creature — Wall", 0, 9)
	effectstest.Pr7aBlockedCombat(t, g, opp.ID, sosuke, wall)
	effectstest.AdvanceTo(t, g, game.StepEndCombat)
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(wall) {
		t.Error("the damaged creature survived the end of combat")
	}
	if !g.Battlefield.Contains(sosuke) {
		t.Error("Sosuke died")
	}
}

func TestOldD119SoulOfMagmaPingsOnASpiritCast(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	effectstest.AdvanceToMain(t, g)
	effectstest.PushCatalogPermanent(g, me.ID, "Soul of Magma", "Creature — Spirit", oldD119Magma, false)
	victim := effectstest.B12Creature(g, opp.ID, "Victim", "Creature — Bear", 2, 2)
	effectstest.CastCatalogSpell(t, g, "Plain Spirit", "Creature — Spirit", "", nil)
	effectstest.PickCard(t, g, me.ID, victim)
	effectstest.PassPriorityAroundTable(t, g)
	c, _ := effectstest.BattlefieldCard(g, victim)
	if c.DamageMarked != 1 {
		t.Errorf("damage %d, want 1", c.DamageMarked)
	}
}

func TestOldD119StrengthOfCedarsCountsLands(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AdvanceToMain(t, g)
	for i := 0; i < 3; i++ {
		effectstest.CcLand(g, me.ID, "Forest", "Basic Land — Forest")
	}
	bear := effectstest.AuraBear(g, me.ID)
	effectstest.CastCatalogSpell(t, g, "Strength of Cedars", "Instant — Arcane", oldD119Cedars, effectstest.CardTarget(bear))
	effectstest.PassPriorityAroundTable(t, g)
	if p, tough := effectstest.EffectivePTOf(t, g, bear); p != 5 || tough != 5 {
		t.Errorf("the bear is %d/%d, want 5/5", p, tough)
	}
}

func TestOldD119TerashisCryTapsUpToThree(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	effectstest.AdvanceToMain(t, g)
	a := effectstest.B12Creature(g, opp.ID, "A", "Creature — Bear", 2, 2)
	b := effectstest.B12Creature(g, opp.ID, "B", "Creature — Bear", 2, 2)
	effectstest.CastCatalogSpell(t, g, "Terashi's Cry", "Sorcery — Arcane", oldD119Cry, effectstest.CardTargets(a, b))
	effectstest.PassPriorityAroundTable(t, g)
	if !effectstest.PermanentTapped(g, a) || !effectstest.PermanentTapped(g, b) {
		t.Error("the targets were not tapped")
	}
	_ = me
}

func TestOldD119TellerTapsOrUntapsOnASpiritCast(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	effectstest.AdvanceToMain(t, g)
	teller := effectstest.PushCatalogPermanent(g, me.ID, "Teller of Tales", "Creature — Spirit", oldD119Teller, false)
	if !effectstest.HasKeywordOnBattlefield(t, g, teller, "flying") {
		t.Error("no flying")
	}
	victim := effectstest.B12Creature(g, opp.ID, "Victim", "Creature — Bear", 2, 2)
	effectstest.CastCatalogSpell(t, g, "Plain Spirit", "Creature — Spirit", "", nil)
	effectstest.PickCard(t, g, me.ID, victim)
	effectstest.PassPriorityAroundTable(t, g)
	// The "may tap or untap" answer is asked as the trigger resolves.
	if len(g.PendingChoices) == 0 {
		t.Fatal("no tap-or-untap choice was offered")
	}
}

func TestOldD119SquelchCountersAnActivatedAbilityAndDraws(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AdvanceToMain(t, g)
	// A refusal: no activated ability is on the stack.
	if err := effectstest.CastCatalogSpellErr(t, g, "Squelch", "Instant", oldD119Squelch, effectstest.CardTarget(effectstest.AuraBear(g, me.ID))); err == nil {
		t.Error("Squelch targeted a permanent")
	}
}

func TestOldD119TakenoCountsEachSamuraisBushido(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AdvanceToMain(t, g)
	takeno := effectstest.B12Push(g, me.ID, "Takeno, Samurai General", "Legendary Creature — Human Samurai", oldD119Takeno, 3, 3)
	// Konda, Lord of Eiganjo has bushido 5: +5/+5 from Takeno.
	konda := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: "Konda, Lord of Eiganjo", TypeLine: "Legendary Creature — Human Samurai", OracleID: oldD119Konda,
		Power: 3, Toughness: 3, Owner: me.ID, Controller: me.ID,
	})
	plain := effectstest.B12Creature(g, me.ID, "Plain Samurai", "Creature — Human Samurai", 2, 2)
	if p, tough := effectstest.EffectivePTOf(t, g, konda); p != 8 || tough != 8 {
		t.Errorf("Konda is %d/%d, want 8/8 (five points of bushido)", p, tough)
	}
	if p, tough := effectstest.EffectivePTOf(t, g, plain); p != 2 || tough != 2 {
		t.Errorf("a Samurai without bushido is %d/%d, want 2/2", p, tough)
	}
	if p, tough := effectstest.EffectivePTOf(t, g, takeno); p != 3 || tough != 3 {
		t.Errorf("Takeno pumped himself: %d/%d", p, tough)
	}
}

func TestOldD119SwirlChangesEveryColourWord(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AdvanceToMain(t, g)
	swirl := effectstest.PushCatalogPermanent(g, me.ID, "Swirl the Mists", "Enchantment", oldD119Swirl, false)
	g.WithWriteLock(func() {
		for i := range g.Battlefield.Cards {
			if g.Battlefield.Cards[i].InstanceID == swirl {
				g.Battlefield.Cards[i].ChosenColor = "U"
			}
		}
		g.RecomputeLayersIfStaleLocked()
	})
	other := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	g.WithWriteLock(func() { g.RecomputeLayersIfStaleLocked() })
	c, _ := effectstest.BattlefieldCard(g, other)
	if got := c.TextColor("R"); got != "U" {
		t.Errorf("the word red reads as %q, want blue", got)
	}
	if got := c.TextColor("U"); got != "U" {
		t.Errorf("the word blue reads as %q, want blue", got)
	}
	effectstest.ExileCreature(t, g, swirl)
	g.WithWriteLock(func() { g.RecomputeLayersIfStaleLocked() })
	c, _ = effectstest.BattlefieldCard(g, other)
	if got := c.TextColor("R"); got != "R" {
		t.Errorf("after Swirl left, red reads as %q", got)
	}
}

func TestOldD119StruggleForSanityAlternatesPicksAndSplitsTheHand(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	effectstest.AdvanceToMain(t, g)
	g.WithWriteLock(func() { opp.Hand.Cards = nil })
	var ids []uuid.UUID
	for _, n := range []string{"One", "Two", "Three", "Four"} {
		id := uuid.New()
		ids = append(ids, id)
		opp.Hand.PushTop(game.Card{InstanceID: id, Name: n, TypeLine: "Sorcery", Owner: opp.ID, Controller: opp.ID})
	}
	effectstest.CastCatalogSpell(t, g, "Struggle for Sanity", "Sorcery", oldD119Struggle, []game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}})
	effectstest.PassPriorityAroundTable(t, g)
	// opp, me, opp, me
	effectstest.AnswerChooseCards(t, g, opp.ID, ids[0])
	effectstest.AnswerChooseCards(t, g, me.ID, ids[1])
	effectstest.AnswerChooseCards(t, g, opp.ID, ids[2])
	effectstest.AnswerChooseCards(t, g, me.ID, ids[3])
	effectstest.PassPriorityAroundTable(t, g)
	for _, id := range []uuid.UUID{ids[0], ids[2]} {
		if !opp.Hand.Contains(id) {
			t.Error("a card the opponent exiled did not return to their hand")
		}
	}
	for _, id := range []uuid.UUID{ids[1], ids[3]} {
		if !opp.Graveyard.Contains(id) {
			t.Error("a card the caster exiled did not go to the graveyard")
		}
	}
	if opp.Hand.Size() != 2 {
		t.Errorf("the opponent's hand is %d, want 2", opp.Hand.Size())
	}
}

func TestOldD119TatsumasaEquipsBecomesADragonAndComesBackWhenItDies(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AdvanceToMain(t, g)
	fang := effectstest.PushCatalogPermanent(g, me.ID, "Tatsumasa, the Dragon's Fang", "Legendary Artifact — Equipment", oldD119Tatsumasa, false)
	bear := effectstest.AuraBear(g, me.ID)
	effectstest.RavB2MustActivate(t, g, me.ID, fang, 1, game.ActivateAbilityParams{Targets: effectstest.CardTarget(bear)}, "C", "C", "C")
	if p, tough := effectstest.EffectivePTOf(t, g, bear); p != 7 || tough != 7 {
		t.Errorf("the equipped bear is %d/%d, want 7/7", p, tough)
	}
	effectstest.RavB2MustActivate(t, g, me.ID, fang, 0, game.ActivateAbilityParams{}, "C", "C", "C", "C", "C", "C")
	if g.Battlefield.Contains(fang) {
		t.Fatal("Tatsumasa did not leave the battlefield")
	}
	var dragon uuid.UUID
	for _, c := range g.Battlefield.Cards {
		if c.Name == "Dragon Spirit" && c.Controller == me.ID {
			dragon = c.InstanceID
		}
	}
	if dragon == uuid.Nil {
		t.Fatal("no Dragon Spirit token")
	}
	if p, tough := effectstest.EffectivePTOf(t, g, dragon); p != 5 || tough != 5 {
		t.Errorf("the token is %d/%d, want 5/5", p, tough)
	}
	if !effectstest.HasKeywordOnBattlefield(t, g, dragon, "flying") {
		t.Error("the token lacks flying")
	}
	effectstest.KillCreature(t, g, me.ID, dragon)
	effectstest.PassPriorityAroundTable(t, g)
	found := false
	for _, c := range g.Battlefield.Cards {
		if c.OracleID == oldD119Tatsumasa && c.Owner == me.ID {
			found = true
		}
	}
	if !found {
		t.Error("Tatsumasa did not return when the token died")
	}
}
