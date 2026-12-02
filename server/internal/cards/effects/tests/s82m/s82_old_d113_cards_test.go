package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_d113_cards_test.go — Champions of Kamigawa, S82 OLD gap batch d113
// (#5603), played through the real catalog entries.

const (
	d113Graveyard = "73a39a1b-2fb7-4328-8718-18569ae28e9e"
	d113Gohei     = "897910d5-13a4-4e1d-8f83-235b773b8322"
	d113Seism     = "6faa6b62-d516-415c-8029-223c3f18f8af"
	d113Decoy     = "90d8020c-a3e4-4dee-9abf-25d80406b8ab"
	d113Covenant  = "f3f2db4b-4a07-453c-ae18-aeec0adc8d3d"
	d113Mindblaze = "31f3a9f3-881e-4dc9-b71d-5d1fc86477bf"
	d113Mirror    = "037c49e4-39ca-4d72-8f5c-9adc5687601b"
	d113MossKami  = "3ddd58a3-85f6-40ba-812f-057c0c4417a7"
	d113Mothrider = "38530399-d2c9-4445-92ba-14c5cd438055"
)

func TestD113EveryCardIsRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		d113Graveyard: "Lantern-Lit Graveyard", d113Gohei: "Long-Forgotten Gohei", d113Seism: "Mana Seism",
		d113Decoy: "Matsu-Tribe Decoy", d113Covenant: "Midnight Covenant", d113Mindblaze: "Mindblaze",
		d113Mirror: "Moonring Mirror", d113MossKami: "Moss Kami", d113Mothrider: "Mothrider Samurai",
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

func TestD113LanternLitGraveyardColorlessUntapsButColoredSitsOut(t *testing.T) {
	for _, c := range []struct {
		name     string
		ability  int
		color    string
		stayTapd bool
	}{{"colorless", 0, "C", false}, {"black", 1, "B", true}, {"red", 1, "R", true}} {
		t.Run(c.name, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			me := g.Seats[0]
			effectstest.AdvanceToMain(t, g)
			land := effectstest.PushCatalogPermanent(g, me.ID, "Lantern-Lit Graveyard", "Land", d113Graveyard, false)
			params := game.ManaAbilityParams{}
			if c.ability == 1 {
				params.Colors = []string{c.color}
			}
			if err := g.ActivateManaAbility(me.ID, land, c.ability, params); err != nil {
				t.Fatalf("tap for %s: %v", c.color, err)
			}
			if cols := effectstest.Batch01PoolColors(me); len(cols) != 1 || cols[0] != c.color {
				t.Errorf("pool %v, want {%s}", cols, c.color)
			}
			effectstest.AdvanceToUpkeepOf(t, g, 0)
			if got := effectstest.BattlefieldCardFor(g, land).Tapped; got != c.stayTapd {
				t.Errorf("tapped after the next untap step = %v, want %v", got, c.stayTapd)
			}
		})
	}
}

func TestD113GoheiPumpsYourSpiritsOnlyAndDiscountsArcaneSpells(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	mine := effectstest.B12Creature(g, me.ID, "My Spirit", "Creature — Spirit", 2, 2)
	bear := effectstest.B12Creature(g, me.ID, "My Bear", "Creature — Bear", 2, 2)
	theirs := effectstest.B12Creature(g, opp.ID, "Their Spirit", "Creature — Spirit", 2, 2)
	effectstest.PushCatalogPermanent(g, me.ID, "Long-Forgotten Gohei", "Artifact", d113Gohei, false)
	for id, want := range map[uuid.UUID]int{mine: 3, bear: 2, theirs: 2} {
		if got := effectstest.EffectivePower(t, g, id); got != want {
			t.Errorf("power %d, want %d", got, want)
		}
	}
	// {1}{R} Arcane with one Mountain: affordable only through the discount.
	if _, err := effectstest.TrekB37CastFromHand(t, g, game.Card{Name: "Arcane Bolt", TypeLine: "Instant — Arcane", ManaCost: "{1}{R}"}, 1); err != nil {
		t.Errorf("Arcane spell not discounted: %v", err)
	}
	if _, err := effectstest.TrekB37CastFromHand(t, g, game.Card{Name: "Plain Bolt", TypeLine: "Instant", ManaCost: "{2}{R}"}, 1); err == nil {
		t.Error("a non-Arcane spell was discounted")
	}
}

func TestD113ManaSeismSacrificesAnyNumberOfLandsForThatMuchColorless(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	l1 := effectstest.B12Permanent(g, me.ID, "Land One", "Land")
	l2 := effectstest.B12Permanent(g, me.ID, "Land Two", "Land")
	rock := effectstest.B12Permanent(g, me.ID, "My Rock", "Artifact")
	effectstest.CastCatalogSpell(t, g, "Mana Seism", "Sorcery", d113Seism, nil)
	effectstest.PassPriorityAroundTable(t, g)
	p := effectstest.LatestChoiceOfKindFor(g, game.PendingChoiceOwnPermanents, me.ID)
	if p == nil {
		t.Fatal("no sacrifice pick")
	}
	if !effectstest.HasID(p.ChooseCards, l1) || !effectstest.HasID(p.ChooseCards, l2) || effectstest.HasID(p.ChooseCards, rock) {
		t.Errorf("only lands are offered: %v", p.ChooseCards)
	}
	if p.ChooseMin != 0 {
		t.Errorf("any number: min %d, want 0", p.ChooseMin)
	}
	g.WithWriteLock(func() { me.ManaPool.EmptyPool() })
	if err := g.ResolveOwnPermanents(p.ID, me.ID, []uuid.UUID{l1, l2}); err != nil {
		t.Fatalf("ResolveOwnPermanents: %v", err)
	}
	if g.Battlefield.Contains(l1) || g.Battlefield.Contains(l2) || !g.Battlefield.Contains(rock) {
		t.Error("exactly the chosen lands are sacrificed")
	}
	if cols := effectstest.Batch01PoolColors(me); len(cols) != 2 || cols[0] != "C" || cols[1] != "C" {
		t.Errorf("pool %v, want {C}{C}", cols)
	}
}

func d113Mindblazed(t *testing.T, copies, number int) (*game.Game, *game.Player, int) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	g.WithWriteLock(func() {
		opp.Library.Cards = nil
		for i := 0; i < copies; i++ {
			opp.Library.PushTop(game.Card{InstanceID: uuid.New(), Name: "Lightning Bolt", TypeLine: "Instant", Owner: opp.ID, Controller: opp.ID})
		}
		opp.Library.PushTop(game.Card{InstanceID: uuid.New(), Name: "Shock", TypeLine: "Instant", Owner: opp.ID, Controller: opp.ID})
	})
	before := effectstest.LifeOf(g, opp.ID)
	effectstest.CastCatalogSpell(t, g, "Mindblaze", "Sorcery", d113Mindblaze, []game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}})
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerNumber(t, g, me.ID, number)
	effectstest.PassPriorityAroundTable(t, g)
	prompt := effectstest.LatestChoiceOfKindFor(g, game.PendingChoiceCardName, me.ID)
	if prompt == nil {
		t.Fatal("the caster was not asked for a card name")
	}
	if err := g.ResolveCardNameChoice(prompt.ID, me.ID, "lightning bolt"); err != nil {
		t.Fatalf("ResolveCardNameChoice: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	return g, opp, before
}

func TestD113MindblazeDealsEightOnAnExactCount(t *testing.T) {
	g, opp, before := d113Mindblazed(t, 2, 2)
	if got := effectstest.LifeOf(g, opp.ID); got != before-8 {
		t.Errorf("life %d, want %d", got, before-8)
	}
	if opp.Library.Size() != 3 {
		t.Errorf("library size %d, want 3 (nothing leaves it)", opp.Library.Size())
	}
}

func TestD113MindblazeDoesNothingOffByOne(t *testing.T) {
	g, opp, before := d113Mindblazed(t, 2, 3)
	if got := effectstest.LifeOf(g, opp.ID); got != before {
		t.Errorf("life %d, want %d", got, before)
	}
}

func TestD113MoonringMirrorExilesEachDrawFaceDownAndTakesThemBackWithTheHand(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToUpkeepOf(t, g, 1) // no upkeep trigger before my own turns
	effectstest.SeedLibrary(me, "L1", "L2", "L3", "L4", "L5", "L6")
	mirror := effectstest.PushCatalogPermanent(g, me.ID, "Moonring Mirror", "Artifact", d113Mirror, false)
	effectstest.DrawN(g, me, 2)
	effectstest.PassPriorityAroundTable(t, g)
	ref := game.PermissionCardRef{ID: mirror, Epoch: effectstest.BattlefieldCardPtr(t, g, mirror).ObjectEpoch}
	var linked []uuid.UUID
	g.WithWriteLock(func() {
		for _, c := range g.ExiledWithForEffect(ref) {
			linked = append(linked, c.InstanceID)
			if c.IsKnownTo(me.ID) {
				t.Error("the controller can look at a card exiled face down")
			}
		}
	})
	if len(linked) != 2 {
		t.Fatalf("%d cards exiled with the Mirror, want 2 (one per card drawn)", len(linked))
	}
	held := effectstest.HandCardFull(me, "Held Card", "Instant", "{U}", "", []string{"U"})
	effectstest.AdvanceToUpkeepOf(t, g, 0)
	effectstest.AssistCardSettle(t, g, me.ID, nil, true)
	if effectstest.ZoneOf(g, held) != game.ZoneExile {
		t.Errorf("the hand card is in %v, want exile", effectstest.ZoneOf(g, held))
	}
	for _, id := range linked {
		if !me.Hand.Contains(id) {
			t.Errorf("an exiled card did not come back to hand: %v", effectstest.ZoneOf(g, id))
		}
	}
}
