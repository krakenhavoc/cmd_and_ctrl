package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_b887_cards_test.go — Antiquities, combat, library and Auras, batch 887 (#5640, S82 OLD). Every test
// plays the real catalog entry through the engine.

const (
	oldB887Weakstone   = "004584f8-fd89-4a3e-9782-c117dbe1532b"
	oldB887Avenger     = "1cfeb5c4-a2d0-4872-a907-a6d484be85a5"
	oldB887Mightstone  = "2f578020-9b39-4c61-8b0b-6d29187e022a"
	oldB887Staff       = "52c53132-146a-4912-8e0f-1d4d9937fff3"
	oldB887Miter       = "57f0c89c-79ad-4786-9497-c7e668620fc0"
	oldB887Transmute   = "dbe792f9-22be-4972-b418-99a6190c4421"
	oldB887Artisans    = "ec85a375-fe38-4b11-af0e-f2b466181dd7"
	oldB887Possession  = "5c641df8-97d7-484b-8d0e-790279fd6177"
	oldB887PowerAnArt  = "9a8c8d52-1701-4ae0-9d2d-cce4e476673b"
	oldB887ArtifactWrd = "9bd3a4bb-cc12-4e5f-a33f-77ab0c7788db"
)

func TestOldB887CardsAreRegisteredAndWhole(t *testing.T) {
	for oracle, name := range map[string]string{
		oldB887Weakstone: "Weakstone", oldB887Avenger: "Urza's Avenger", oldB887Mightstone: "Mightstone",
		oldB887Staff: "Staff of Zegon", oldB887Miter: "Urza's Miter", oldB887Transmute: "Transmute Artifact",
		oldB887Artisans: "Goblin Artisans", oldB887Possession: "Artifact Possession", oldB887PowerAnArt: "Power Artifact",
		oldB887ArtifactWrd: "Artifact Ward",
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

func oldB887Edit(g *game.Game, id uuid.UUID, edit func(c *game.Card)) {
	g.WithWriteLock(func() {
		for i := range g.Battlefield.Cards {
			if g.Battlefield.Cards[i].InstanceID == id {
				edit(&g.Battlefield.Cards[i])
			}
		}
	})
}

func oldB887Aura(g *game.Game, owner uuid.UUID, name, oracle string, host uuid.UUID) uuid.UUID {
	id := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: name, TypeLine: "Enchantment — Aura", OracleID: oracle, Owner: owner, Controller: owner,
	})
	oldB887Edit(g, id, func(c *game.Card) { c.AttachedTo = game.TargetRef{Kind: game.TargetCard, ID: host} })
	return id
}

// Mightstone and Weakstone: attacking creatures, whoever controls them, get +1/+0 and -1/-0; others do not.
func TestOldB887MightstoneAlone(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.PushArtifactToBattlefieldForTest(g, me.ID, "Mightstone", "Artifact", oldB887Mightstone)
	attacker := effectstest.B12Creature(g, me.ID, "Attacker", "Creature — Bear", 3, 3)
	idle := effectstest.B12Creature(g, me.ID, "Idle", "Creature — Bear", 3, 3)
	effectstest.DeclareAttack(t, g, opp.ID, attacker)
	if p, _ := effectstest.PtOf(t, g, attacker); p != 4 {
		t.Errorf("Mightstone attacker power %d, want 4", p)
	}
	if p, _ := effectstest.PtOf(t, g, idle); p != 3 {
		t.Errorf("idle power %d, want 3", p)
	}
}

func TestOldB887WeakstoneAlone(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.PushArtifactToBattlefieldForTest(g, opp.ID, "Weakstone", "Artifact", oldB887Weakstone)
	attacker := effectstest.B12Creature(g, me.ID, "Attacker", "Creature — Bear", 3, 3)
	effectstest.DeclareAttack(t, g, opp.ID, attacker)
	if p, _ := effectstest.PtOf(t, g, attacker); p != 2 {
		t.Errorf("Weakstone attacker power %d, want 2", p)
	}
}

// Urza's Avenger: {0} shrinks it and grants the chosen keyword.
func TestOldB887UrzasAvengerShrinksAndGrantsAKeyword(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.ToMainForCost(t, g)
	av := effectstest.PushArtifactToBattlefieldForTest(g, me.ID, "Urza's Avenger", "Artifact Creature — Shapeshifter", oldB887Avenger)
	oldB887Edit(g, av, func(c *game.Card) { c.Power, c.Toughness = 4, 4 })
	if err := g.ActivateCatalogAbility(me.ID, av, 0, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerOptionPick(t, g, me.ID, 1) // flying
	p, tough := effectstest.PtOf(t, g, av)
	if p != 3 || tough != 3 {
		t.Errorf("after one activation it is %d/%d, want 3/3", p, tough)
	}
	if !effectstest.HasKeywordOnBattlefield(t, g, av, "flying") {
		t.Error("it did not gain flying")
	}
}

func oldB887Card(g *game.Game, id uuid.UUID) game.Card {
	c, _ := g.LookupCardForEffect(id)
	return c
}

// Staff of Zegon: -2/-0 on the target until end of turn.
func TestOldB887StaffOfZegon(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.ToMainForCost(t, g)
	staff := effectstest.PushArtifactToBattlefieldForTest(g, me.ID, "Staff of Zegon", "Artifact", oldB887Staff)
	bear := effectstest.B12Creature(g, opp.ID, "Bear", "Creature — Bear", 3, 3)
	effectstest.FillPool(me, 3)
	if err := g.ActivateCatalogAbility(me.ID, staff, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardRefs(bear)}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if p, tough := effectstest.PtOf(t, g, bear); p != 1 || tough != 3 {
		t.Errorf("the Bear is %d/%d, want 1/3", p, tough)
	}
}

// Urza's Miter: a destroyed artifact lets you pay {3} to draw; a sacrificed one doesn't.
func TestOldB887UrzasMiter(t *testing.T) {
	for _, sacrificed := range []bool{false, true} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[0]
		effectstest.ToMainForCost(t, g)
		effectstest.PushArtifactToBattlefieldForTest(g, me.ID, "Urza's Miter", "Artifact", oldB887Miter)
		rock := effectstest.PushArtifactToBattlefieldForTest(g, me.ID, "Rock", "Artifact", "")
		hand := me.Hand.Size()
		g.WithWriteLock(func() {
			if sacrificed {
				if err := g.SacrificePermanentForEffect(rock); err != nil {
					t.Fatal(err)
				}
			} else {
				g.DestroyPermanentsForEffect([]uuid.UUID{rock})
			}
		})
		effectstest.PassPriorityAroundTable(t, g)
		if sacrificed {
			if effectstest.HasPayUnlessFor(g, me.ID) {
				t.Error("a sacrificed artifact asked for a payment")
			}
			continue
		}
		if !effectstest.HasPayUnlessFor(g, me.ID) {
			t.Fatal("a destroyed artifact asked for no payment")
		}
		effectstest.FillPool(me, 3)
		effectstest.AnswerPayUnless(t, g, me.ID, true)
		effectstest.PassPriorityAroundTable(t, g)
		if me.Hand.Size() != hand+1 {
			t.Errorf("hand %d, want %d", me.Hand.Size(), hand+1)
		}
	}
}

func oldB887Library(me *game.Player, name, manaCost string) uuid.UUID {
	c := game.Card{InstanceID: uuid.New(), Name: name, TypeLine: "Artifact", ManaCost: manaCost, Owner: me.ID, Controller: me.ID}
	me.Library.PushTop(c)
	return c.InstanceID
}

// Transmute Artifact: the found card enters when it costs no more than the sacrifice, for {X} when it
// costs more, and goes to the graveyard when you won't pay.
func TestOldB887TransmuteArtifact(t *testing.T) {
	for _, mode := range []string{"cheaper", "pay", "decline", "nothing"} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[0]
		effectstest.ToMainForCost(t, g)
		rock := effectstest.PushArtifactToBattlefieldForTest(g, me.ID, "Rock", "Artifact", "")
		oldB887Edit(g, rock, func(c *game.Card) { c.ManaCost = "{2}" })
		if mode == "nothing" {
			g.WithWriteLock(func() { g.DestroyPermanentsForEffect([]uuid.UUID{rock}) })
		}
		var target uuid.UUID
		if mode == "cheaper" {
			target = oldB887Library(me, "Cheap Thing", "{1}")
		} else {
			target = oldB887Library(me, "Big Thing", "{5}")
		}
		card := effectstest.HandCardForTest(me, "Transmute Artifact", "Sorcery", oldB887Transmute)
		effectstest.FloatForTest(g, me, "UU")
		if err := g.CastSpell(me.ID, card, game.CastSpellParams{Strict: true}); err != nil {
			t.Fatalf("%s: cast: %v", mode, err)
		}
		effectstest.PassPriorityAroundTable(t, g)
		if mode == "nothing" {
			if effectstest.SearchChoiceFor(g, me.ID) != nil {
				t.Error("no artifact to sacrifice, yet a search was offered")
			}
			continue
		}
		effectstest.AnswerSacrifice(t, g, me.ID, rock)
		effectstest.AnswerSearchByID(t, g, me.ID, target)
		switch mode {
		case "cheaper":
			if !g.Battlefield.Contains(target) {
				t.Error("cheaper: the card did not enter")
			}
		case "pay":
			if !effectstest.HasPayUnlessFor(g, me.ID) {
				t.Fatal("pay: no {X} prompt")
			}
			effectstest.FillPool(me, 3)
			prompt := effectstest.AnswerPayUnless(t, g, me.ID, true)
			if prompt.PayCost != "{3}" {
				t.Errorf("pay: cost %q, want {3}", prompt.PayCost)
			}
			if !g.Battlefield.Contains(target) {
				t.Error("pay: the card did not enter")
			}
		case "decline":
			effectstest.AnswerPayUnless(t, g, me.ID, false)
			if g.Battlefield.Contains(target) || !me.Graveyard.Contains(target) {
				t.Error("decline: the card should be in the graveyard")
			}
		}
	}
}

// Goblin Artisans: a won flip draws, a lost one counters the chosen artifact spell; another Artisans' target is refused.
func TestOldB887GoblinArtisansFlip(t *testing.T) {
	sawWin, sawLoss := false, false
	for i := 0; i < 64 && !(sawWin && sawLoss); i++ {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[0]
		effectstest.ToMainForCost(t, g)
		first := effectstest.B12Push(g, me.ID, "Goblin Artisans", "Creature — Goblin Artificer", oldB887Artisans, 1, 1)
		second := effectstest.B12Push(g, me.ID, "Goblin Artisans", "Creature — Goblin Artificer", oldB887Artisans, 1, 1)
		spell := effectstest.CastCatalogSpell(t, g, "Rock", "Artifact", "", nil)
		if err := g.ActivateCatalogAbility(me.ID, first, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardRefs(spell)}); err != nil {
			t.Fatalf("activate: %v", err)
		}
		if err := g.ActivateCatalogAbility(me.ID, second, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardRefs(spell)}); err == nil {
			t.Fatal("a second Goblin Artisans targeted the same spell")
		}
		hand := me.Hand.Size()
		if err := g.PassPriority(); err != nil {
			t.Fatal(err)
		}
		effectstest.PassPriorityAroundTable(t, g)
		flip := effectstest.LatestChoiceOfKind(g, game.PendingChoiceCoinCall)
		if flip == nil {
			t.Fatal("no coin call")
		}
		if err := g.ResolveCoinCall(flip.ID, me.ID, "heads"); err != nil {
			t.Fatalf("coin: %v", err)
		}
		effectstest.PassPriorityAroundTable(t, g)
		flips := effectstest.RandomEvents(g, game.EventFlipCoin)
		won := len(flips) > 0 && flips[len(flips)-1].Won
		if won {
			sawWin = true
			if me.Hand.Size() != hand+1 {
				t.Errorf("won: hand %d, want %d", me.Hand.Size(), hand+1)
			}
		} else {
			sawLoss = true
			if !me.Graveyard.Contains(spell) {
				t.Error("lost: the artifact spell was not countered")
			}
		}
	}
	if !sawWin || !sawLoss {
		t.Fatalf("did not see both branches (win %v, loss %v)", sawWin, sawLoss)
	}
}

// Artifact Possession: 2 damage to the artifact's controller when it taps or an ability without {T} is activated.
func TestOldB887ArtifactPossession(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.ToMainForCost(t, g)
	staff := effectstest.PushArtifactToBattlefieldForTest(g, opp.ID, "Staff of Zegon", "Artifact", oldB887Staff)
	other := effectstest.PushArtifactToBattlefieldForTest(g, opp.ID, "Other Rock", "Artifact", "")
	oldB887Aura(g, me.ID, "Artifact Possession", oldB887Possession, staff)
	life := opp.Life
	if err := g.TapTargetForEffect(other); err != nil {
		t.Fatal(err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Life != life {
		t.Errorf("tapping an unenchanted artifact cost %d life", life-opp.Life)
	}
	if err := g.TapTargetForEffect(staff); err != nil {
		t.Fatal(err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Life != life-2 {
		t.Errorf("tapping the enchanted artifact: life %d, want %d", opp.Life, life-2)
	}
}

// Power Artifact: the enchanted artifact's ability costs {2} less, never below one mana.
func TestOldB887PowerArtifactReducesTheEnchantedArtifactsAbilities(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.ToMainForCost(t, g)
	staff := effectstest.PushArtifactToBattlefieldForTest(g, me.ID, "Staff of Zegon", "Artifact", oldB887Staff)
	bear := effectstest.B12Creature(g, opp.ID, "Bear", "Creature — Bear", 3, 3)
	effectstest.FillPool(me, 2)
	if err := g.ActivateCatalogAbility(me.ID, staff, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardRefs(bear)}); err == nil {
		t.Fatal("activated {3} with two mana and no Power Artifact")
	}
	oldB887Aura(g, me.ID, "Power Artifact", oldB887PowerAnArt, staff)
	if err := g.ActivateCatalogAbility(me.ID, staff, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardRefs(bear)}); err != nil {
		t.Fatalf("with Power Artifact, {3} should cost {1}: %v", err)
	}
}

// Artifact Ward: artifact creatures can't block, artifact sources' damage is prevented, and artifact
// sources' abilities can't target.
func TestOldB887ArtifactWard(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.ToMainForCost(t, g)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 4)
	oldB887Aura(g, me.ID, "Artifact Ward", oldB887ArtifactWrd, bear)
	staff := effectstest.PushArtifactToBattlefieldForTest(g, opp.ID, "Staff of Zegon", "Artifact", oldB887Staff)
	rock := effectstest.PushArtifactToBattlefieldForTest(g, opp.ID, "Rock", "Artifact", "")
	effectstest.FillPool(opp, 3)
	g.WithWriteLock(func() {})
	if err := g.ActivateCatalogAbility(opp.ID, staff, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardRefs(bear)}); err == nil {
		t.Error("an ability from an artifact source targeted the enchanted creature")
	}
	g.WithWriteLock(func() {
		if err := g.DealDamageToCreatureForEffect(rock, bear, 3); err != nil {
			t.Fatal(err)
		}
	})
	if c, _ := g.LookupCardForEffect(bear); c.DamageMarked != 0 {
		t.Errorf("artifact damage marked %d on the enchanted creature, want 0", c.DamageMarked)
	}
	nonArtifact := effectstest.B12Creature(g, opp.ID, "Their Bear", "Creature — Bear", 2, 2)
	g.WithWriteLock(func() {
		if err := g.DealDamageToCreatureForEffect(nonArtifact, bear, 3); err != nil {
			t.Fatal(err)
		}
	})
	if c, _ := g.LookupCardForEffect(bear); c.DamageMarked != 3 {
		t.Errorf("non-artifact damage marked %d, want 3", c.DamageMarked)
	}
}

// Artifact Ward: artifact creatures can't block the enchanted creature, others can.
func TestOldB887ArtifactWardBlockBar(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	attacker := effectstest.B12Creature(g, me.ID, "Attacker", "Creature — Bear", 2, 2)
	oldB887Aura(g, me.ID, "Artifact Ward", oldB887ArtifactWrd, attacker)
	golem := effectstest.B12Creature(g, opp.ID, "Golem", "Artifact Creature — Golem", 1, 1)
	bear := effectstest.B12Creature(g, opp.ID, "Bear", "Creature — Bear", 1, 1)
	effectstest.DeclareAttack(t, g, opp.ID, attacker)
	effectstest.AdvanceTo(t, g, game.StepDeclareBlockers)
	if err := g.DeclareBlocker(golem, attacker); err == nil {
		t.Error("an artifact creature blocked the enchanted creature")
	}
	if err := g.DeclareBlocker(bear, attacker); err != nil {
		t.Errorf("a plain creature could not block: %v", err)
	}
}
