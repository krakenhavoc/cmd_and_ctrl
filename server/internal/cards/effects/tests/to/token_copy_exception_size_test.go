package teststo

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// token_copy_exception_size_test.go — #9063, CR 707.9d: a copy effect that
// provides a specific size ("except it's 1/1") doesn't copy the ability that
// defines the original's `*`. Tarmogoyf and Adeline are the originals.

const (
	sizeAdeline  = "38515f89-348b-4cf3-b7bd-1f6fe4ce2fba"
	sizeGoyf     = "45900b2f-f6a9-4c42-9642-008f3c1cf6dd"
	sizeCroaking = "142b2f24-49f6-4ef8-9731-9ae2e513f796"
	sizeCackling = "9e2adca5-f39c-4a09-bcce-8238ebac2c4a"
)

// sizeAdelineDouble is a nonlegendary body with Adeline's text, so the legend
// rule stays out of the test. Its power counts its controller's creatures.
func sizeAdelineDouble(g *game.Game, owner uuid.UUID) uuid.UUID {
	return effectstest.B12Push(g, owner, "Adeline Double", "Creature — Human Knight", sizeAdeline, 0, 4)
}

// sizeOthersNamed is every permanent called name except the ones given.
func sizeOthersNamed(g *game.Game, name string, except ...uuid.UUID) []uuid.UUID {
	skip := map[uuid.UUID]bool{}
	for _, id := range except {
		skip[id] = true
	}
	var out []uuid.UUID
	for _, c := range g.Battlefield.Cards {
		if c.Name == name && !skip[c.InstanceID] {
			out = append(out, c.InstanceID)
		}
	}
	return out
}

func assertSize(t *testing.T, g *game.Game, what string, id uuid.UUID, p, tough int) {
	t.Helper()
	if gp, gt := effectstest.PtOf(t, g, id); gp != p || gt != tough {
		t.Errorf("%s is %d/%d, want %d/%d", what, gp, gt, p, tough)
	}
}

func sizeTarget(id uuid.UUID) []game.TargetRef {
	return []game.TargetRef{{Kind: game.TargetCard, ID: id}}
}

// TestSizedTokenCopyDropsTheDefiningAbility: Croaking Counterpart's 1/1 Frog
// of an Adeline stays 1/1, so does a plain copy of that Frog (the exception
// is part of its copiable values, CR 707.9b), and a restored game agrees. A
// plain copy of the original still counts creatures.
func TestSizedTokenCopyDropsTheDefiningAbility(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	ad := sizeAdelineDouble(g, me.ID)
	effectstest.CastCatalogSpell(t, g, "Croaking Counterpart", "Sorcery", sizeCroaking, sizeTarget(ad))
	effectstest.PassPriorityAroundTable(t, g)
	frogs := sizeOthersNamed(g, "Adeline Double", ad)
	if len(frogs) != 1 {
		t.Fatalf("%d Frogs, want 1", len(frogs))
	}
	assertSize(t, g, "the Frog", frogs[0], 1, 1)

	effectstest.CastCatalogSpell(t, g, "Cackling Counterpart", "Instant", sizeCackling, sizeTarget(frogs[0]))
	effectstest.PassPriorityAroundTable(t, g)
	copies := sizeOthersNamed(g, "Adeline Double", ad, frogs[0])
	if len(copies) != 1 {
		t.Fatalf("%d copies of the Frog, want 1", len(copies))
	}
	assertSize(t, g, "a copy of the Frog", copies[0], 1, 1)

	effectstest.CastCatalogSpell(t, g, "Cackling Counterpart", "Instant", sizeCackling, sizeTarget(ad))
	effectstest.PassPriorityAroundTable(t, g)
	plain := sizeOthersNamed(g, "Adeline Double", ad, frogs[0], copies[0])
	if len(plain) != 1 {
		t.Fatalf("%d plain copies, want 1", len(plain))
	}
	assertSize(t, g, "a plain copy of the original", plain[0], 4, 4)

	restored := effectstest.RestoreRoundTrip(t, g, false)
	assertSize(t, restored, "the restored Frog", frogs[0], 1, 1)
	assertSize(t, restored, "the restored copy of the Frog", copies[0], 1, 1)
	assertSize(t, restored, "the restored plain copy", plain[0], 4, 4)
}

// TestOffspringTokenOfAStarPowerCreatureIsOneOne: Zinnia's granted offspring
// ("create a 1/1 token copy of it") on Adeline.
func TestOffspringTokenOfAStarPowerCreatureIsOneOne(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.B12Push(g, me.ID, "Zinnia, Valley's Voice", "Legendary Creature — Bird Bard", "d8c16a3a-dd9d-410c-a5d5-06339a89970f", 1, 3)
	ad := effectstest.CastFromHand(t, g, game.Card{Name: "Adeline Double", TypeLine: "Creature — Human Knight",
		OracleID: sizeAdeline, ManaCost: "{1}{W}{W}", Toughness: 4}, game.CastSpellParams{OptionalCosts: []int{0}})
	effectstest.PassPriorityAroundTable(t, g)
	kids := sizeOthersNamed(g, "Adeline Double", ad)
	if len(kids) != 1 {
		t.Fatalf("%d offspring tokens, want 1", len(kids))
	}
	assertSize(t, g, "the offspring token", kids[0], 1, 1)
}

// TestScarabGodZombieOfATarmogoyfIsFourFour: the exception over a card in a
// graveyard, where both halves of the size are the ability's.
func TestScarabGodZombieOfATarmogoyfIsFourFour(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	god := effectstest.B12Push(g, me.ID, "The Scarab God", "Legendary Creature — God", "c75e55f2-fd6c-4816-9d96-21eeb8369aff", 5, 5)
	goyf := effectstest.PushGraveyardMaterial(me, game.Card{Name: "Tarmogoyf", TypeLine: "Creature — Lhurgoyf",
		OracleID: sizeGoyf, ManaCost: "{1}{G}", VariableToughness: true})
	effectstest.PushGraveyardCardWithTypeLine(g, me.ID, "Old Land", "Land")
	effectstest.AdvanceToMain(t, g)
	if err := g.ActivateCatalogAbility(me.ID, god, 0, game.ActivateAbilityParams{Targets: sizeTarget(goyf)}); err != nil {
		t.Fatal(err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	zombies := sizeOthersNamed(g, "Tarmogoyf")
	if len(zombies) != 1 {
		t.Fatalf("%d Zombies, want 1", len(zombies))
	}
	assertSize(t, g, "the Zombie", zombies[0], 4, 4)
}

// TestGargantuanCopyingATarmogoyfIsSevenSeven: the same rule on a permanent
// that enters as a copy, which reads its size the same way.
func TestGargantuanCopyingATarmogoyfIsSevenSeven(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.PushGraveyardCardWithTypeLine(g, me.ID, "Old Land", "Land")
	goyf := effectstest.B12Push(g, me.ID, "Tarmogoyf", "Creature — Lhurgoyf", sizeGoyf, 0, 0)
	garg := effectstest.CastCatalogSpell(t, g, "Quicksilver Gargantuan", "Creature — Shapeshifter", "c30ffe3f-ec1b-4af5-b817-7ef9a1c5d2f3", nil)
	effectstest.ResolveWithCopyChoice(t, g, goyf)
	assertSize(t, g, "the Gargantuan", garg, 7, 7)
	assertSize(t, g, "the Tarmogoyf", goyf, 1, 2)
}
