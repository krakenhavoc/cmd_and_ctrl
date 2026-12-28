package testsds

import (
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// #9427, CR 208.2b, 613.2a, 707.2: what an "as this creature enters" ability that
// sets power and toughness makes the permanent is copiable. Every card of the
// class, and the paths the form takes.

const (
	copyA7Plasma    = "540c5225-845e-4498-baae-0fbb836c1f38"
	copyA7Corrupted = "5c4cbf1c-95ee-4555-8351-ea962e17ae1f"
	copyA7Aquamorph = "ed47dd31-f7cd-4ecb-960f-470cb8f4ed3c"
	copyA7Sentry    = "66742e88-88cd-4c89-b04b-806577fe5f67"
	copyA7Elephant  = "af0b1bfd-9b19-4ea8-9a53-8c663d8e55ed"
	copyA7Catch     = "9681be84-240c-4ea9-9aa0-5563c7933ceb"
	copyA7Elves     = "ed416b99-681a-4c83-8c4c-335766766d16"
	copyA7Vesuvan   = "ec577886-fb25-455b-9c3d-5fd610959436"
	copyA7DressDown = "c1cbbda0-e02b-4b9c-8669-ea87ca629520"
)

// copyA7Cast casts a card of the class and answers its as-enters questions.
func copyA7Cast(t *testing.T, g *game.Game, name, typeLine, oracle string, picks ...int) uuid.UUID {
	t.Helper()
	me := g.Seats[g.Turn.ActiveSeat]
	id := effectstest.CastCatalogSpell(t, g, name, typeLine, oracle, nil)
	effectstest.PassPriorityAroundTable(t, g)
	for _, pick := range picks {
		c := effectstest.PendingOfKind(g, game.PendingChoiceOptionPick)
		if c == nil {
			t.Fatalf("%s: a question was not asked", name)
		}
		if err := g.ResolveOptionPick(c.ID, me.ID, pick); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
	}
	effectstest.PassPriorityAroundTable(t, g)
	return id
}

func copyA7Is(t *testing.T, g *game.Game, what string, id uuid.UUID, p, tough int, keywords ...string) {
	t.Helper()
	if !g.Battlefield.Contains(id) {
		t.Errorf("%s is not on the battlefield, want a %d/%d", what, p, tough)
		return
	}
	if gp, gt := effectstest.PtOf(t, g, id); gp != p || gt != tough {
		t.Errorf("%s is %d/%d, want %d/%d", what, gp, gt, p, tough)
	}
	for _, kw := range []string{"flying", "defender", "vigilance", "haste", "ward", "islandwalk"} {
		if got, want := effectstest.HasKeywordOnBattlefield(t, g, id, kw), slices.Contains(keywords, kw); got != want {
			t.Errorf("%s: %s = %v, want %v", what, kw, got, want)
		}
	}
}

func TestCopyA6EveryChosenFormIsCopiable(t *testing.T) {
	for _, tc := range []struct {
		name, typeLine, oracle string
		picks                  []int
		p, tough               int
		keywords               []string
	}{
		{"Primal Clay", "Artifact Creature — Shapeshifter", effectstest.CopyPrimalClayOracle, []int{0}, 3, 3, nil},
		{"Primal Clay", "Artifact Creature — Shapeshifter", effectstest.CopyPrimalClayOracle, []int{1}, 2, 2, []string{"flying"}},
		{"Primal Clay", "Artifact Creature — Shapeshifter", effectstest.CopyPrimalClayOracle, []int{2}, 1, 6, []string{"defender"}},
		{"Primal Plasma", "Creature — Elemental Shapeshifter", copyA7Plasma, []int{1}, 2, 2, []string{"flying"}},
		{"Primal Plasma", "Creature — Elemental Shapeshifter", copyA7Plasma, []int{2}, 1, 6, []string{"defender"}},
		{"Corrupted Shapeshifter", "Creature — Eldrazi Shapeshifter", copyA7Corrupted, []int{0}, 3, 3, []string{"flying"}},
		{"Corrupted Shapeshifter", "Creature — Eldrazi Shapeshifter", copyA7Corrupted, []int{1}, 2, 5, []string{"vigilance"}},
		{"Corrupted Shapeshifter", "Creature — Eldrazi Shapeshifter", copyA7Corrupted, []int{2}, 0, 12, []string{"defender"}},
		{"Aquamorph Entity", "Creature — Shapeshifter", copyA7Aquamorph, []int{0}, 5, 1, nil},
		{"Aquamorph Entity", "Creature — Shapeshifter", copyA7Aquamorph, []int{1}, 1, 5, nil},
		{"Catch of the Day", "Creature — Serpent", copyA7Catch, []int{0, 0, 0}, 6, 2, []string{"vigilance"}},
		{"Catch of the Day", "Creature — Serpent", copyA7Catch, []int{1, 1, 2}, 2, 6, []string{"ward"}},
	} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[g.Turn.ActiveSeat]
		mirror := effectstest.DcSeed(g, me.ID, "Mirage Mirror", "Artifact", effectstest.OracleMirageMirror, 0, 0)
		id := copyA7Cast(t, g, tc.name, tc.typeLine, tc.oracle, tc.picks...)
		copyA7Is(t, g, tc.name, id, tc.p, tc.tough, tc.keywords...)
		effectstest.MirageMirrorCopies(t, g, me, mirror, id)
		copyA7Is(t, g, "the Mirror as "+tc.name, mirror, tc.p, tc.tough, tc.keywords...)
		if a, b := effectstest.EffectiveSubtypes(t, g, id), effectstest.EffectiveSubtypes(t, g, mirror); !slices.Equal(a, b) {
			t.Errorf("%s: subtypes %v, the Mirror's %v", tc.name, a, b)
		}
		// The table is a restore point, and the restored one says the same.
		r := effectstest.RestoreRoundTrip(t, g, true)
		copyA7Is(t, r, "restored "+tc.name, id, tc.p, tc.tough, tc.keywords...)
		copyA7Is(t, r, "the restored Mirror as "+tc.name, mirror, tc.p, tc.tough, tc.keywords...)
		// The Mirror is itself again after the turn, the original unchanged.
		effectstest.EndTurn(t, g)
		if c := effectstest.DcCard(t, g, mirror); c.Name != "Mirage Mirror" || c.IsCreature() {
			t.Errorf("after the turn the Mirror is %q %q", c.Name, c.TypeLine)
		}
		copyA7Is(t, g, tc.name+" after the turn", id, tc.p, tc.tough, tc.keywords...)
	}
}

func TestCopyA6EveryRolledSizeIsCopiable(t *testing.T) {
	for _, tc := range []struct{ name, typeLine, oracle string }{
		{"Molten Sentry", "Creature — Elemental", copyA7Sentry},
		{"Lydari Elephant", "Creature — Elephant", copyA7Elephant},
		{"Elvish Impersonators", "Creature — Elves", copyA7Elves},
	} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[g.Turn.ActiveSeat]
		mirror := effectstest.DcSeed(g, me.ID, "Mirage Mirror", "Artifact", effectstest.OracleMirageMirror, 0, 0)
		id := copyA7Cast(t, g, tc.name, tc.typeLine, tc.oracle)
		p, tough := effectstest.PtOf(t, g, id)
		if p == 0 || tough == 0 {
			t.Fatalf("%s is %d/%d", tc.name, p, tough)
		}
		var kws []string
		for _, kw := range []string{"haste", "defender"} {
			if effectstest.HasKeywordOnBattlefield(t, g, id, kw) {
				kws = append(kws, kw)
			}
		}
		if (tc.oracle == copyA7Sentry) != (len(kws) == 1) {
			t.Errorf("%s has %v", tc.name, kws)
		}
		effectstest.MirageMirrorCopies(t, g, me, mirror, id)
		copyA7Is(t, g, "the Mirror as "+tc.name, mirror, p, tough, kws...)
		copyA7Is(t, effectstest.RestoreRoundTrip(t, g, true), "restored "+tc.name, id, p, tough, kws...)
	}
}

// Dracoplasm's path (ReplacementEvent.EntersWithBasePT), which Wood Elemental
// shares.
func TestCopyA6DracoplasmsSizeIsCopiable(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	mirror := effectstest.DcSeed(g, me.ID, "Mirage Mirror", "Artifact", effectstest.OracleMirageMirror, 0, 0)
	giant := effectstest.SeedCopyableCreature(g, me.ID, "Hill Giant", "Creature — Giant", 3, 4)
	id := effectstest.CastCatalogSpell(t, g, "Dracoplasm", "Creature — Shapeshifter", "3155c833-8170-4166-8f47-c3c1fad1575a", nil)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerEntryChoice(t, g, game.PendingChoiceEntrySacrifice, me.ID, giant)
	effectstest.PassPriorityAroundTable(t, g)
	copyA7Is(t, g, "Dracoplasm", id, 3, 4, "flying")
	effectstest.MirageMirrorCopies(t, g, me, mirror, id)
	copyA7Is(t, g, "the Mirror as Dracoplasm", mirror, 3, 4, "flying")
}

// The Primal Clay and Corrupted Shapeshifter rulings: a Clone that enters as a
// copy has the copied form's abilities and its own choice's, and the size of its
// own choice.
func TestCopyA6ACloneOfAPrimalClayChoosesForItself(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	clay := copyA7Cast(t, g, "Primal Clay", "Artifact Creature — Shapeshifter", effectstest.CopyPrimalClayOracle, 1)
	clone := effectstest.CastCatalogSpell(t, g, "Clone", "Creature — Shapeshifter", effectstest.OracleClone, nil)
	effectstest.ResolveWithCopyChoice(t, g, clay)
	effectstest.AnswerOptionPick(t, g, me.ID, 2)
	effectstest.PassPriorityAroundTable(t, g)
	copyA7Is(t, g, "the Clone", clone, 1, 6, "flying", "defender")
	copyA7Is(t, g, "the Clay", clay, 2, 2, "flying")
	if subs := effectstest.EffectiveSubtypes(t, g, clone); !slices.Contains(subs, "Wall") || !slices.Contains(subs, "Shapeshifter") {
		t.Errorf("the Clone's subtypes are %v, want Shapeshifter and Wall", subs)
	}
	// It is a Clone, with none of this, once it leaves.
	effectstest.KillCreature(t, g, me.ID, clone)
	c := effectstest.FindCardAnywhere(t, g, clone)
	if c.Name != "Clone" || c.Power != 0 || c.Toughness != 0 || len(c.Keywords) != 0 || c.PrintedSelf != nil {
		t.Errorf("in the graveyard it is %q %d/%d %v", c.Name, c.Power, c.Toughness, c.Keywords)
	}
}

func TestCopyA6APrimalClayInTheGraveyardIsAZeroZero(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	clay := copyA7Cast(t, g, "Primal Clay", "Artifact Creature — Shapeshifter", effectstest.CopyPrimalClayOracle, 2)
	effectstest.KillCreature(t, g, me.ID, clay)
	c := effectstest.FindCardAnywhere(t, g, clay)
	if c.Power != 0 || c.Toughness != 0 || len(c.Keywords) != 0 || c.HasSubtype("Wall") || c.PrintedSelf != nil {
		t.Errorf("in the graveyard the Clay is %d/%d %v %q", c.Power, c.Toughness, c.Keywords, c.TypeLine)
	}
}

// Two Clays: the one that becomes a copy of the other is the other's form until
// the copy ends, then its own again.
func TestCopyA6AClayThatBecomesACopyOfAnotherClay(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	three := copyA7Cast(t, g, "Primal Clay", "Artifact Creature — Shapeshifter", effectstest.CopyPrimalClayOracle, 0)
	wall := copyA7Cast(t, g, "Primal Clay", "Artifact Creature — Shapeshifter", effectstest.CopyPrimalClayOracle, 2)
	g.WithWriteLock(func() {
		v, _ := g.CopiableValuesForEffect(three)
		g.BecomeCopyForEffect(three, three, []uuid.UUID{wall}, v, g.UntilEndOfTurnDuration(), "test copy")
	})
	copyA7Is(t, g, "the Wall as the other Clay", wall, 3, 3)
	effectstest.EndTurn(t, g)
	copyA7Is(t, g, "the Wall after the copy ended", wall, 1, 6, "defender")
}

// Cursed Mirror enters as a copy only until end of turn; the form is the copy's
// and goes with it.
func TestCopyA6ACursedMirrorAsAPrimalClayIsItselfAfterTheTurn(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	clay := copyA7Cast(t, g, "Primal Clay", "Artifact Creature — Shapeshifter", effectstest.CopyPrimalClayOracle, 0)
	mirror := effectstest.CastCatalogSpell(t, g, "Cursed Mirror", "Artifact", effectstest.CursedMirrorOracle, nil)
	effectstest.ResolveWithCopyChoice(t, g, clay)
	effectstest.AnswerOptionPick(t, g, me.ID, 1)
	effectstest.PassPriorityAroundTable(t, g)
	copyA7Is(t, g, "Cursed Mirror", mirror, 2, 2, "flying", "haste")
	effectstest.EndTurn(t, g)
	c := effectstest.DcCard(t, g, mirror)
	if c.Name != "Cursed Mirror" || c.IsCreature() || c.PrintedSelf != nil {
		t.Errorf("after the turn it is %q %q", c.Name, c.TypeLine)
	}
}

// The Aquamorph Entity ruling: "a Vesuvan Shapeshifter turns face up as a copy of
// one, the controller ... gets to make the choice".
func TestCopyA6AVesuvanShapeshifterTurnedUpAsAnAquamorphEntityChooses(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AdvanceToMain(t, g)
	entity := copyA7Cast(t, g, "Aquamorph Entity", "Creature — Shapeshifter", copyA7Aquamorph, 0)
	vs := effectstest.RfdHandCard(me, "Vesuvan Shapeshifter", "Creature — Shapeshifter", "{3}{U}{U}", copyA7Vesuvan, 0, 0)
	effectstest.FloatMana(t, g, me, "{C}{C}{C}")
	if err := g.CastSpell(me.ID, vs, game.CastSpellParams{AlternativeCost: "morph", Strict: true}); err != nil {
		t.Fatalf("cast face down: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.FloatMana(t, g, me, "{C}{U}")
	if err := g.PerformSpecialAction(me.ID, vs, game.SpecialActionTurnFaceUp, game.SpecialActionParams{Strict: true, CopyID: entity}); err != nil {
		t.Fatalf("turn face up: %v", err)
	}
	effectstest.AnswerOptionPick(t, g, me.ID, 1)
	effectstest.PassPriorityAroundTable(t, g)
	copyA7Is(t, g, "the Shapeshifter", vs, 1, 5)
	copyA7Is(t, g, "the Entity", entity, 5, 1)
	// Turned face down it is the Shapeshifter again (CR 708.2a).
	g.WithWriteLock(func() { g.TurnFaceDownForEffect(entity, vs) })
	c := effectstest.DcCard(t, g, vs)
	if !c.FaceDown || c.Name != "Vesuvan Shapeshifter" {
		t.Errorf("turned face down it is %q, face down %v", c.Name, c.FaceDown)
	}
}

// The size is no ability: an effect that takes every ability leaves it, and
// takes the form's flying.
func TestCopyA6APrimalClayWithoutAbilitiesKeepsItsSize(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	clay := copyA7Cast(t, g, "Primal Clay", "Artifact Creature — Shapeshifter", effectstest.CopyPrimalClayOracle, 1)
	effectstest.B12Push(g, me.ID, "Dress Down", "Enchantment", copyA7DressDown, 0, 0)
	copyA7Is(t, g, "the Clay under Dress Down", clay, 2, 2)
}

// A permanent saved before the form was copiable has only its word.
func TestCopyA6AnOldSavesPrimalClayKeepsItsForm(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	id := effectstest.B12Push(g, me.ID, "Primal Clay", "Artifact Creature — Shapeshifter", effectstest.CopyPrimalClayOracle, 0, 0)
	g.WithWriteLock(func() {
		for i := range g.Battlefield.Cards {
			if g.Battlefield.Cards[i].InstanceID == id {
				g.Battlefield.Cards[i].ChosenOption = "2/2 artifact creature with flying"
			}
		}
	})
	copyA7Is(t, effectstest.RestoreRoundTrip(t, g, true), "the old Clay", id, 2, 2, "flying")
}

// A copy of Catch of the Day has the attack trigger chosen for it.
func TestCopyA6ACopyOfCatchOfTheDayHasItsAttackTrigger(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	catch := copyA7Cast(t, g, "Catch of the Day", "Creature — Serpent", copyA7Catch, 0, 0, 1)
	bear := effectstest.SeedCopyableCreature(g, g.Seats[g.Turn.ActiveSeat].ID, "Grizzly Bears", "Creature — Bear", 2, 2)
	g.WithWriteLock(func() {
		v, _ := g.CopiableValuesForEffect(catch)
		g.BecomeCopyForEffect(catch, catch, []uuid.UUID{bear}, v, g.UntilEndOfTurnDuration(), "test copy")
	})
	copyA7Is(t, g, "the Bears", bear, 4, 4, "vigilance")
	effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
	if err := g.DeclareAttacker(bear, g.Seats[(g.Turn.ActiveSeat+1)%4].ID); err != nil {
		t.Fatalf("attack: %v", err)
	}
	effectstest.LockInAttacks(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.PendingOfKind(g, game.PendingChoiceScry) == nil {
		t.Error("the copy attacked and did not scry 2")
	}
}
