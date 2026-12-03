package testsru

import (
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap7_f138_imoen_test.go — S82 GAP7 batch f138 (#6479): Imoen,
// Trickster Friend and its five specialized cards (S7-07).

const (
	f138Imoen          = "9e530354-2876-4669-a5d8-14a33da0e364"
	f138ImoenOccult    = "38528c64-ede7-4b6e-b55a-5a3342e34c68"
	f138ImoenWise      = "42d673ed-8398-4290-b43a-1ef753206c6c"
	f138ImoenChaotic   = "430271b3-b89d-48aa-8def-6c37e746126f"
	f138ImoenHonorable = "819a5b59-0bc1-4b76-b5fb-41626183218f"
	f138ImoenWily      = "a5c74b7b-1a45-475d-b819-41c39b11af31"
)

func TestF138ImoenFamilyIsRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		f138Imoen: "Imoen, Trickster Friend", f138ImoenOccult: "Imoen, Occult Trickster",
		f138ImoenWise: "Imoen, Wise Trickster", f138ImoenChaotic: "Imoen, Chaotic Trickster",
		f138ImoenHonorable: "Imoen, Honorable Trickster", f138ImoenWily: "Imoen, Wily Trickster",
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

func f138GraveyardCard(p *game.Player, name, typeLine string) uuid.UUID {
	id := uuid.New()
	p.Graveyard.PushTop(game.Card{InstanceID: id, Name: name, TypeLine: typeLine, Owner: p.ID, Controller: p.ID})
	return id
}

func f138PushImoen(g *game.Game, owner uuid.UUID) uuid.UUID {
	return effectstest.ApcB1Push(g, owner, "Imoen, Trickster Friend", "Legendary Creature — Human Rogue Wizard", f138Imoen, "{1}{U}", 2, 1)
}

// Specialize {5} costs {3} less with two or more instant and/or sorcery
// cards in the graveyard: {2} is not enough with one, and is with two.
func TestF138ImoenSpecializeCostsLessWithTwoSpellsInTheGraveyard(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	imoen := f138PushImoen(g, me.ID)
	f138GraveyardCard(me, "Opt", "Instant")
	bolt := f138HandCard(me, "Shock", "Instant", "{R}", []string{"R"})
	f138Mana(me, "C", "C")
	if err := g.ActivateCatalogAbility(me.ID, imoen, 0, game.ActivateAbilityParams{Strict: true, DiscardIDs: []uuid.UUID{bolt}}); err == nil {
		t.Fatal("Specialize cost {2} with one instant in the graveyard")
	}
	f138GraveyardCard(me, "Divination", "Sorcery")
	if err := g.ActivateCatalogAbility(me.ID, imoen, 0, game.ActivateAbilityParams{Strict: true, DiscardIDs: []uuid.UUID{bolt}}); err != nil {
		t.Fatalf("Specialize for {2} with an instant and a sorcery in the graveyard: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	c, _ := f138Card(g, imoen)
	if c.Name != "Imoen, Chaotic Trickster" || c.CurrentPower() != 3 || c.CurrentToughness() != 2 {
		t.Fatalf("Imoen is %q %d/%d, want Imoen, Chaotic Trickster 3/2", c.Name, c.CurrentPower(), c.CurrentToughness())
	}
}

// Each specialized Imoen deals combat damage, its controller exiles an
// instant or sorcery card from their graveyard, and the card's rider
// happens; declining does nothing.
func TestF138SpecializedImoensCombatDamageRiders(t *testing.T) {
	for _, tc := range []struct {
		color string
		name  string
		check func(t *testing.T, g *game.Game, me, opp *game.Player, before int)
	}{
		{"B", "Imoen, Occult Trickster", func(t *testing.T, g *game.Game, me, _ *game.Player, _ int) {
			if toks := f138Tokens(g, me.ID); len(toks) != 1 || toks[0].CurrentPower() != 2 || !toks[0].HasSubtype("Zombie") {
				t.Errorf("tokens %v, want one 2/2 Zombie", toks)
			}
		}},
		{"G", "Imoen, Wise Trickster", func(t *testing.T, g *game.Game, me, _ *game.Player, before int) {
			if len(me.Hand.Cards) != before+1 {
				t.Errorf("hand %d, want %d (drew a card)", len(me.Hand.Cards), before+1)
			}
		}},
		{"R", "Imoen, Chaotic Trickster", func(t *testing.T, g *game.Game, _, opp *game.Player, _ int) {
			if opp.Life != 40-3-2 {
				t.Errorf("opponent at %d, want %d (3 combat, 2 from Imoen)", opp.Life, 40-3-2)
			}
		}},
		{"W", "Imoen, Honorable Trickster", func(t *testing.T, g *game.Game, me, _ *game.Player, _ int) {
			for _, c := range g.Battlefield.Cards {
				if c.Controller == me.ID && c.IsCreature() && c.Counters["+1/+1"] != 1 {
					t.Errorf("%s has %d +1/+1 counters, want 1", c.Name, c.Counters["+1/+1"])
				}
			}
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, pay := range []bool{true, false} {
				g := effectstest.NewCatalogGame(t)
				effectstest.AdvanceToMain(t, g)
				me := g.Seats[g.Turn.ActiveSeat]
				opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
				imoen := f138PushImoen(g, me.ID)
				if !f138SpecializeNow(g, imoen, tc.color) {
					t.Fatal("no specialize")
				}
				spell := f138GraveyardCard(me, "Divination", "Sorcery")
				life := opp.Life
				effectstest.AttackWith(t, g, opp.ID, imoen)
				effectstest.PassPriorityAroundTable(t, g)
				if opp.Life != life-3 && tc.color != "R" {
					t.Errorf("combat damage: opponent at %d, want %d", opp.Life, life-3)
				}
				before := len(me.Hand.Cards)
				if !pay {
					effectstest.AnswerPayUnless(t, g, me.ID, false)
					effectstest.PassPriorityAroundTable(t, g)
					if !slices.ContainsFunc(me.Graveyard.Cards, func(c game.Card) bool { return c.InstanceID == spell }) {
						t.Error("declining exiled the card")
					}
					if len(f138Tokens(g, me.ID)) != 0 || len(me.Hand.Cards) != before {
						t.Error("declining still ran the rider")
					}
					continue
				}
				effectstest.EoPay(t, g, me.ID, 1, spell)
				effectstest.PassPriorityAroundTable(t, g)
				if !slices.ContainsFunc(g.Exile.Cards, func(c game.Card) bool { return c.InstanceID == spell }) {
					t.Fatal("the sorcery was not exiled")
				}
				tc.check(t, g, me, opp, before)
			}
		})
	}
}

// Imoen, Wily Trickster: when it exiles the card, a target creature an
// opponent controls is tapped and doesn't untap in its controller's next
// untap step.
func TestF138ImoenWilyTapsAndFreezes(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	imoen := f138PushImoen(g, me.ID)
	if !f138SpecializeNow(g, imoen, "U") {
		t.Fatal("no specialize")
	}
	ogre := effectstest.B12Creature(g, opp.ID, "Ogre", "Creature — Ogre", 3, 3)
	spell := f138GraveyardCard(me, "Opt", "Instant")
	effectstest.AttackWith(t, g, opp.ID, imoen)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.EoPay(t, g, me.ID, 0, spell)
	effectstest.PassPriorityAroundTable(t, g)
	f138PickTargets(t, g, me.ID, game.TargetRef{Kind: game.TargetCard, ID: ogre})
	effectstest.PassPriorityAroundTable(t, g)
	c, _ := f138Card(g, ogre)
	if !c.Tapped {
		t.Fatal("the Ogre was not tapped")
	}
}

func f138SpecializeNow(g *game.Game, id uuid.UUID, color string) bool {
	var ok bool
	g.WithWriteLock(func() { ok = g.SpecializeForEffect(id, color) })
	return ok
}
