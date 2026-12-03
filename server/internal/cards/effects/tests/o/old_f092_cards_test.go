package testso

import (
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// old_f092_cards_test.go — gap7 batch f092 (Astral and Alchemy cards): Hapato's
// Might, Cindercone Smite, Murgish Cemetery, Lydari Druid, Lydari Elephant,
// Saji's Torrent, Assemble the Team and Tempest Trapper.

const (
	f092MightOracle    = "b819990c-802c-4847-9857-756dd66ec74a"
	f092SmiteOracle    = "ea2662ce-36dd-44f4-8772-46daaae56b7a"
	f092CemeteryOracle = "13a4d0a2-211b-41a9-809f-30025326ac51"
	f092DruidOracle    = "e4afa53e-435e-4d0f-918b-e7b603c52f9c"
	f092ElephantOracle = "af0b1bfd-9b19-4ea8-9a53-8c663d8e55ed"
	f092TorrentOracle  = "b487435d-1988-4752-a505-1d500c025311"
	f092AssembleOracle = "d95997cc-5a80-4551-ad9f-3d6d34b319c5"
	f092TrapperOracle  = "8c886160-4895-40d1-a08d-10d5251ea512"
)

func TestOldF092CardsAreFullWithNoCaveats(t *testing.T) {
	for oracle, name := range map[string]string{
		f092MightOracle:    "Hapato's Might",
		f092SmiteOracle:    "Cindercone Smite",
		f092CemeteryOracle: "Murgish Cemetery",
		f092DruidOracle:    "Lydari Druid",
		f092ElephantOracle: "Lydari Elephant",
		f092TorrentOracle:  "Saji's Torrent",
		f092AssembleOracle: "Assemble the Team",
		f092TrapperOracle:  "Tempest Trapper",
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

func TestOldF092HapatosMightPumpsByZeroToSix(t *testing.T) {
	seen := map[int]bool{}
	for i := 0; i < 30; i++ {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[0]
		bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
		effectstest.CastCatalogSpell(t, g, "Hapato's Might", "Instant", f092MightOracle, effectstest.CardRefs(bear))
		effectstest.PassPriorityAroundTable(t, g)
		p, tough := effectstest.EffectivePTOf(t, g, bear)
		if p < 2 || p > 8 || tough != 2 {
			t.Fatalf("the Bear is %d/%d, want +0..+6 power and no toughness change", p, tough)
		}
		seen[p-2] = true
	}
	if len(seen) < 3 {
		t.Errorf("thirty draws gave only %v", seen)
	}
}

func TestOldF092CindeconeSmiteDealsTwoAndMakesATreasureUnlessYouStarted(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	g.WithWriteLock(func() { g.StartingSeat = 0 })
	big := effectstest.B12Creature(g, opp.ID, "Big", "Creature — Bear", 2, 5)
	effectstest.CastCatalogSpell(t, g, "Cindercone Smite", "Sorcery", f092SmiteOracle, effectstest.CardRefs(big))
	effectstest.PassPriorityAroundTable(t, g)
	if c, _ := effectstest.BattlefieldCard(g, big); c.DamageMarked != 2 {
		t.Errorf("the target has %d damage, want 2", c.DamageMarked)
	}
	if n := effectstest.CountBattlefieldByName(g, "Treasure"); n != 0 {
		t.Fatalf("%d Treasures as the starting player, want 0", n)
	}
	g.WithWriteLock(func() { g.StartingSeat = 1 })
	effectstest.CastCatalogSpell(t, g, "Cindercone Smite", "Sorcery", f092SmiteOracle, effectstest.CardRefs(big))
	effectstest.PassPriorityAroundTable(t, g)
	if n := effectstest.CountBattlefieldByName(g, "Treasure"); n != 1 {
		t.Errorf("%d Treasures when %s was not the starting player, want 1", n, me.Name)
	}
}

func TestOldF092MurgishCemeteryMakesABlackZombieOfTwoToSix(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	cem := effectstest.B12Push(g, me.ID, "Murgish Cemetery", "Enchantment", f092CemeteryOracle, 0, 0)
	effectstest.AdvanceToMain(t, g)
	effectstest.FillPoolColored(me, "B", 4)
	pitch := effectstest.HandCardFull(me, "Fodder", "Sorcery", "{1}", "", nil)
	if err := g.ActivateCatalogAbility(me.ID, cem, 0, game.ActivateAbilityParams{Strict: true}); err == nil {
		t.Fatal("activated without discarding")
	}
	if err := g.ActivateCatalogAbility(me.ID, cem, 0, game.ActivateAbilityParams{Strict: true, DiscardIDs: []uuid.UUID{pitch}}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	z := effectstest.BattlefieldTokenNamed(t, g, "Zombie")
	if z.Power != z.Toughness || z.Power < 2 || z.Power > 6 {
		t.Errorf("Zombie is %d/%d, want X/X with X from 2 to 6", z.Power, z.Toughness)
	}
	if cols := effectstest.EffectiveColors(t, g, z.InstanceID); len(cols) != 1 || cols[0] != "B" {
		t.Errorf("Zombie colours %v, want black", cols)
	}
	if !me.Graveyard.Contains(pitch) {
		t.Error("the discarded card is not in the graveyard")
	}
}

func TestOldF092LydariDruidMakesEveryLandARandomBasicType(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	var lands []uuid.UUID
	for i := 0; i < 12; i++ {
		owner := me
		if i%2 == 1 {
			owner = opp
		}
		lands = append(lands, effectstest.B12Push(g, owner.ID, "Wastes", "Land", "", 0, 0))
	}
	effectstest.CastAndResolveCreature(t, g, "Lydari Druid", "Creature — Druid", f092DruidOracle)
	effectstest.PassPriorityAroundTable(t, g)
	seen := map[string]bool{}
	for _, id := range lands {
		types := effectstest.EffectiveSubtypes(t, g, id)
		var basic []string
		for _, s := range types {
			if slices.Contains(game.BasicLandTypes, s) {
				basic = append(basic, s)
			}
		}
		if len(basic) != 1 {
			t.Fatalf("a land has basic types %v (all %v), want exactly one", basic, types)
		}
		seen[basic[0]] = true
	}
	if len(seen) < 2 {
		t.Errorf("twelve lands all became %v", seen)
	}
}

func TestOldF092LydariElephantEntersAsAThreeToSevenByThreeToSeven(t *testing.T) {
	seen := map[int]bool{}
	for i := 0; i < 20; i++ {
		g := effectstest.NewCatalogGame(t)
		elephant := effectstest.CastAndResolveCreature(t, g, "Lydari Elephant", "Creature — Elephant", f092ElephantOracle)
		p, tough := effectstest.EffectivePTOf(t, g, elephant)
		if p < 3 || p > 7 || tough < 3 || tough > 7 {
			t.Fatalf("the Elephant is %d/%d, want each from 3 to 7", p, tough)
		}
		seen[p*10+tough] = true
	}
	if len(seen) < 4 {
		t.Errorf("twenty Elephants had only %d different sizes", len(seen))
	}
}

func TestOldF092SajisTorrentTapsThatManyChosenCreatures(t *testing.T) {
	tapped := map[int]bool{}
	for i := 0; i < 20; i++ {
		g := effectstest.NewCatalogGame(t)
		me, opp := g.Seats[0], g.Seats[1]
		var ids []uuid.UUID
		for j := 0; j < 8; j++ {
			owner := me
			if j%2 == 1 {
				owner = opp
			}
			ids = append(ids, effectstest.B12Creature(g, owner.ID, "Bear", "Creature — Bear", 2, 2))
		}
		effectstest.CastCatalogSpell(t, g, "Saji's Torrent", "Instant", f092TorrentOracle, nil)
		effectstest.PassPriorityAroundTable(t, g)
		var pick *game.PendingChoice
		for _, c := range g.PendingChoices {
			if c != nil && c.Kind == game.PendingChoiceChooseCards && c.Chooser == me.ID {
				pick = c
			}
		}
		if pick != nil {
			if pick.ChooseMin < 1 || pick.ChooseMin > 5 {
				t.Fatalf("asked to tap %d creatures, want 1 to 5", pick.ChooseMin)
			}
			effectstest.SlChoose(t, g, me.ID, ids[:pick.ChooseMin]...)
		}
		n := 0
		for _, id := range ids {
			if effectstest.BattlefieldTapped(g, id) {
				n++
			}
		}
		if n > 5 {
			t.Fatalf("%d creatures tapped, want at most 5", n)
		}
		tapped[n] = true
	}
	if len(tapped) < 3 {
		t.Errorf("twenty casts tapped only %v", tapped)
	}
}

func TestOldF092AssembleTheTeamSearchesOnlyTheTopThirdRoundedUp(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	g.WithWriteLock(func() { me.Library.Cards = nil })
	var ids []uuid.UUID
	for i := 0; i < 7; i++ {
		ids = append(ids, effectstest.PushLibraryCard(me, game.Card{Name: "Card", TypeLine: "Creature — Bear"}))
	}
	// ids[6] is on top; the top third of seven, rounded up, is three cards.
	top := ids[4:]
	hand := len(me.Hand.Cards)
	effectstest.CastCatalogSpell(t, g, "Assemble the Team", "Sorcery", f092AssembleOracle, nil)
	effectstest.PassPriorityAroundTable(t, g)
	var pick *game.PendingChoice
	for _, c := range g.PendingChoices {
		if c != nil && c.Kind == game.PendingChoiceChooseCards && c.Chooser == me.ID {
			pick = c
		}
	}
	if pick == nil {
		t.Fatal("no search prompt")
	}
	if len(pick.ChooseCards) != 3 {
		t.Fatalf("offered %d cards, want the top three", len(pick.ChooseCards))
	}
	for _, id := range pick.ChooseCards {
		if !slices.Contains(top, id) {
			t.Errorf("offered a card from outside the top third")
		}
	}
	effectstest.SlChoose(t, g, me.ID, top[0])
	if got := len(me.Hand.Cards); got != hand+1 {
		t.Errorf("hand %d, want %d", got, hand+1)
	}
	if got := len(me.Library.Cards); got != 6 {
		t.Errorf("library %d, want 6", got)
	}
}

func TestOldF092TempestTrapperExilesARandomCardOnTheThirdSpell(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.B12Push(g, me.ID, "Tempest Trapper", "Creature — Otter Wizard", f092TrapperOracle, 2, 4)
	for i := 0; i < 5; i++ {
		effectstest.PushLibraryCard(me, game.Card{Name: "Library Card", TypeLine: "Creature — Bear"})
	}
	library := len(me.Library.Cards)
	for i := 0; i < 3; i++ {
		effectstest.CastCatalogSpell(t, g, "Hapato's Might", "Instant", f092MightOracle, effectstest.CardRefs(effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 1, 1)))
		if i < 2 && len(me.Library.Cards) != library {
			t.Fatalf("the library changed after spell %d", i+1)
		}
		effectstest.PassPriorityAroundTable(t, g)
	}
	if got := len(me.Library.Cards); got != library-1 {
		t.Errorf("library %d after the third spell, want %d", got, library-1)
	}
	if len(g.Exile.Cards) != 1 {
		t.Errorf("%d cards in exile, want the one random card", len(g.Exile.Cards))
	}
}
