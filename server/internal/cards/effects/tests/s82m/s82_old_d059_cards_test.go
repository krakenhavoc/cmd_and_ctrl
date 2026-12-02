package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Morningtide gap batch d059 (S82, #5592).

const (
	oldD059Meadowboon = "708bf989-dd8d-4066-a463-96cc5eadbb06"
	oldD059Clanger    = "b57e13ac-12fc-4b6a-9ca4-3ffb60c6b6ad"
	oldD059Schemers   = "fd7b0b56-2f55-4933-bedc-e7711dbdd556"
	oldD059Noggin     = "c637fedc-b7b9-4da8-bab4-0488e7c1fac1"
	oldD059Throng     = "b1461f2a-2f12-49ae-8821-d934dddcb567"
	oldD059Axe        = "e015ea73-8260-4dd7-9531-7d5cbff9a1e7"
	oldD059Warden     = "8afc6147-80b4-4296-a5aa-ce892cefb1a7"
	oldD059Disdain    = "8b5659bd-a272-44cd-811f-9feec7d9825f"
	oldD059Teeth      = "9c966ba3-3408-4bdd-a4cf-97c9183e1115"
	oldD059Consul     = "095ec64c-390a-4d21-a29c-590e0147938e"
)

func TestOldD059CardsAreFullWithNoCaveats(t *testing.T) {
	for oracle, name := range map[string]string{
		oldD059Meadowboon: "Meadowboon", oldD059Clanger: "Mudbutton Clanger", oldD059Schemers: "Nightshade Schemers",
		oldD059Noggin: "Noggin Whack", oldD059Throng: "Notorious Throng", oldD059Axe: "Obsidian Battle-Axe",
		oldD059Warden: "Orchard Warden", oldD059Disdain: "Pack's Disdain", oldD059Teeth: "Pulling Teeth",
		oldD059Consul: "Pyroclast Consul",
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok || spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: registered %v as %q (%v, caveats %v)", name, ok, spec.Name, spec.Completeness, spec.Caveats)
		}
	}
}

func oldD059KinshipUpkeep(t *testing.T, g *game.Game, me *game.Player, topType string, reveal bool) {
	t.Helper()
	effectstest.SeedLibraryTop(me, "Top Card", topType, "{3}{G}")
	effectstest.BeginUpkeep(t, g, me.ID)
	effectstest.AnswerLatestTriggerPrompt(t, g, me.ID, true)
	effectstest.PassPriorityAroundTable(t, g)
	if reveal {
		effectstest.AnswerConfirmFor(t, g, me, true)
		effectstest.PassPriorityAroundTable(t, g)
	}
}

func TestOldD059KinshipCards(t *testing.T) {
	t.Run("Mudbutton Clanger pumps", func(t *testing.T) {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[g.Turn.ActiveSeat]
		c := effectstest.B12Push(g, me.ID, "Mudbutton Clanger", "Creature — Goblin Warrior", oldD059Clanger, 1, 1)
		oldD059KinshipUpkeep(t, g, me, "Creature — Goblin", true)
		g.WithWriteLock(func() { g.RecomputeLayersIfStaleLocked() })
		if eff := effectstest.FindBattlefieldCardByID(g, c).Effective(); eff.Power != 2 || eff.Toughness != 2 {
			t.Errorf("Clanger is %d/%d, want 2/2", eff.Power, eff.Toughness)
		}
	})
	t.Run("Nightshade Schemers drains each opponent", func(t *testing.T) {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[g.Turn.ActiveSeat]
		opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
		effectstest.B12Push(g, me.ID, "Nightshade Schemers", "Creature — Faerie Wizard", oldD059Schemers, 3, 2)
		life := opp.Life
		oldD059KinshipUpkeep(t, g, me, "Creature — Wizard", true)
		if opp.Life != life-2 {
			t.Errorf("opponent at %d, want %d", opp.Life, life-2)
		}
	})
	t.Run("Pyroclast Consul damages every creature", func(t *testing.T) {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[g.Turn.ActiveSeat]
		opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
		consul := effectstest.B12Push(g, me.ID, "Pyroclast Consul", "Creature — Elemental Shaman", oldD059Consul, 3, 3)
		small := effectstest.B12Creature(g, opp.ID, "Small", "Creature — Bear", 1, 2)
		big := effectstest.B12Creature(g, opp.ID, "Big", "Creature — Bear", 5, 5)
		oldD059KinshipUpkeep(t, g, me, "Creature — Shaman", true)
		if g.Battlefield.Contains(small) {
			t.Error("the 1/2 survived 2 damage")
		}
		if !g.Battlefield.Contains(big) || !g.Battlefield.Contains(consul) {
			t.Error("a 5/5 or the 3/3 Consul died to 2 damage")
		}
	})
}

func TestOldD059MeadowboonEvokedStillPutsCounters(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	card := effectstest.PutInHand(me, game.Card{Name: "Meadowboon", TypeLine: "Creature — Elemental", OracleID: oldD059Meadowboon, ManaCost: "{2}{W}{W}", Power: 3, Toughness: 3})
	effectstest.FloatMana(t, g, me, "{C}{C}{C}{W}")
	if err := g.CastSpell(me.ID, card, game.CastSpellParams{Strict: true, AlternativeCost: "evoke"}); err != nil {
		t.Fatalf("evoke cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerTriggerTargets2(t, g, me.ID, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(card) {
		t.Error("the evoked Meadowboon was not sacrificed")
	}
	if n := effectstest.FindBattlefieldCardByID(g, bear).Counters[game.CounterPlusOne]; n != 1 {
		t.Errorf("the Bear has %d +1/+1 counters, want 1", n)
	}
}

func TestOldD059NogginWhackDiscardsTwoOfThreeRevealed(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	opp.Hand.Cards = nil
	var hand []uuid.UUID
	for _, n := range []string{"A", "B", "C"} {
		hand = append(hand, effectstest.PutInHand(opp, game.Card{Name: "Card " + n, TypeLine: "Creature — Bear"}))
	}
	effectstest.CastCatalogSpell(t, g, "Noggin Whack", "Kindred Sorcery — Rogue", oldD059Noggin,
		[]game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}})
	effectstest.PassPriorityAroundTable(t, g)
	// The target shows exactly the three cards (a three-card hand is revealed whole), the caster picks two.
	pick := effectstest.LatestRevealPickFor(g, me.ID)
	if pick == nil {
		t.Fatal("no reveal pick prompt for the caster")
	}
	if err := g.ResolveRevealPick(pick.ID, me.ID, hand[:2]); err != nil {
		t.Fatalf("pick: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Hand.Size() != 1 || !opp.Hand.Contains(hand[2]) {
		t.Errorf("the opponent's hand has %d cards, want only the unchosen one", opp.Hand.Size())
	}
}

func TestOldD059ThrongMakesAFaerieRoguePerDamageDealtToOpponents(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	src := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	g.WithWriteLock(func() { _ = g.DealDamageToPlayerForEffect(src, opp.ID, 3) })
	effectstest.CastCatalogSpell(t, g, "Notorious Throng", "Kindred Sorcery — Rogue", oldD059Throng, nil)
	effectstest.PassPriorityAroundTable(t, g)
	n := 0
	for _, c := range g.BattlefieldCardsForEffect() {
		if c.Controller == me.ID && effects.IsToken(c) && c.Name == "Faerie Rogue" {
			n++
		}
	}
	if n != 3 {
		t.Errorf("%d Faerie Rogue tokens, want 3", n)
	}
}

func TestOldD059ObsidianBattleAxeAttachesToAWarriorThatEnters(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	axe := effectstest.B12Push(g, me.ID, "Obsidian Battle-Axe", "Kindred Artifact — Warrior Equipment", oldD059Axe, 0, 0)
	warrior := effectstest.PutInHand(me, game.Card{Name: "Warrior", TypeLine: "Creature — Human Warrior", Power: 1, Toughness: 1})
	if err := g.CastSpell(me.ID, warrior, game.CastSpellParams{}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerLatestTriggerPrompt(t, g, me.ID, true)
	effectstest.PassPriorityAroundTable(t, g)
	g.WithWriteLock(func() { g.RecomputeLayersIfStaleLocked() })
	c := effectstest.FindBattlefieldCardByID(g, warrior)
	if eff := c.Effective(); eff.Power != 3 || eff.Toughness != 2 {
		t.Errorf("the equipped Warrior is %d/%d, want 3/2", eff.Power, eff.Toughness)
	}
	if !effectstest.HasKeywordOnBattlefield(t, g, warrior, "haste") {
		t.Error("the equipped Warrior has no haste")
	}
	_ = axe
}

func TestOldD059OrchardWardenGainsLifeEqualToATreefolksToughness(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.B12Push(g, me.ID, "Orchard Warden", "Creature — Treefolk Shaman", oldD059Warden, 4, 6)
	life := me.Life
	treefolk := effectstest.PutInHand(me, game.Card{Name: "Small Treefolk", TypeLine: "Creature — Treefolk", Power: 2, Toughness: 5})
	if err := g.CastSpell(me.ID, treefolk, game.CastSpellParams{}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerLatestTriggerPrompt(t, g, me.ID, true)
	effectstest.PassPriorityAroundTable(t, g)
	if me.Life != life+5 {
		t.Errorf("life %d, want %d", me.Life, life+5)
	}
}

func TestOldD059PacksDisdainShrinksByThePermanentsOfTheType(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	effectstest.B12Creature(g, me.ID, "Elf A", "Creature — Elf", 1, 1)
	effectstest.B12Creature(g, me.ID, "Elf B", "Creature — Elf", 1, 1)
	target := effectstest.B12Creature(g, opp.ID, "Bear", "Creature — Bear", 3, 3)
	effectstest.CastCatalogSpell(t, g, "Pack's Disdain", "Instant", oldD059Disdain, effectstest.CardRefs(target))
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerCreatureType(t, g, me.ID, "Elf")
	effectstest.PassPriorityAroundTable(t, g)
	g.WithWriteLock(func() { g.RecomputeLayersIfStaleLocked() })
	if eff := effectstest.FindBattlefieldCardByID(g, target).Effective(); eff.Power != 1 || eff.Toughness != 1 {
		t.Errorf("the target is %d/%d, want 1/1", eff.Power, eff.Toughness)
	}
}

// oldD059Top puts a card of the given mana cost on top of p's library.
func oldD059Top(p *game.Player, name, cost string) {
	c := game.NewCard(name, p.ID)
	c.TypeLine = "Sorcery"
	c.ManaCost = cost
	p.Library.PushTop(c)
}

// oldD059Clash answers a clash with `opponent`: the controller picks them and both
// clashers keep their card on top.
func oldD059Clash(t *testing.T, g *game.Game, opponent uuid.UUID) {
	t.Helper()
	answered := false
	for i := 0; i < 8; i++ {
		var open *game.PendingChoice
		for _, c := range g.PendingChoices {
			if c != nil && c.Kind == game.PendingChoiceOptionPick {
				open = c
				break
			}
		}
		if open == nil {
			break
		}
		pick := 0
		if !answered {
			for j, o := range open.PickOptions {
				if o.Player == opponent {
					pick = j
				}
			}
			answered = true
		}
		if err := g.ResolveOptionPick(open.ID, open.Chooser, pick); err != nil {
			t.Fatalf("answer the clash question: %v", err)
		}
	}
	effectstest.PassPriorityAroundTable(t, g)
}

func TestOldD059PullingTeethDiscardsTwoOnAWinAndOneOtherwise(t *testing.T) {
	for _, win := range []bool{true, false} {
		g := effectstest.NewCatalogGame(t)
		effectstest.AdvanceToMain(t, g)
		me := g.Seats[g.Turn.ActiveSeat]
		opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
		opp.Hand.Cards = nil
		for i := 0; i < 2; i++ {
			effectstest.PutInHand(opp, game.Card{Name: "Spare", TypeLine: "Creature — Bear"})
		}
		if win {
			oldD059Top(me, "My Five", "{3}{R}{R}")
			oldD059Top(opp, "Their One", "{U}")
		} else {
			oldD059Top(me, "My One", "{R}")
			oldD059Top(opp, "Their Five", "{3}{U}{U}")
		}
		effectstest.CastCatalogSpell(t, g, "Pulling Teeth", "Sorcery", oldD059Teeth,
			[]game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}})
		effectstest.PassPriorityAroundTable(t, g)
		oldD059Clash(t, g, opp.ID)
		want := "Pulling Teeth — discard a card"
		if win {
			want = "Pulling Teeth — discard 2 cards"
		}
		found := false
		for _, c := range g.PendingChoices {
			if c.Kind == game.PendingChoiceChooseCards && c.Reason == want {
				found = true
			}
		}
		if !found {
			t.Errorf("win=%v: no %q prompt", win, want)
		}
	}
}
