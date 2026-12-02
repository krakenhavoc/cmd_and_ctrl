package testsp

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// psychicPaperTestNames is a small card database for the creature card
// name prompt: the names it knows, in their printed spelling.
type psychicPaperTestNames []string

func (f psychicPaperTestNames) CreatureCardName(name string) (string, bool) {
	for _, n := range f {
		if strings.EqualFold(n, strings.TrimSpace(name)) {
			return n, true
		}
	}
	return "", false
}

func (f psychicPaperTestNames) SearchCreatureCardNames(string, int) []string { return nil }

const psychicPaperTestOracle = "110b601c-bf38-4985-8de6-fcb477f543a8"

func psychicPaperInstallNames(t *testing.T) {
	t.Helper()
	prev := game.CreatureCardNames
	game.CreatureCardNames = psychicPaperTestNames{"Serra Angel", "Grizzly Bears", "Krenko, Mob Boss"}
	t.Cleanup(func() { game.CreatureCardNames = prev })
}

// psychicPaperAnswer answers the Paper's two prompts for `me`.
func psychicPaperAnswer(t *testing.T, g *game.Game, me uuid.UUID, name, tribe string) {
	t.Helper()
	nameChoice := effectstest.LatestChoiceOfKindFor(g, game.PendingChoiceCardName, me)
	typeChoice := effectstest.LatestChoiceOfKindFor(g, game.PendingChoiceCreatureType, me)
	if nameChoice == nil || typeChoice == nil {
		t.Fatalf("the Paper asked for name %v and type %v, want both", nameChoice != nil, typeChoice != nil)
	}
	if !nameChoice.CreatureCardName {
		t.Fatal("the name prompt does not ask for a creature card name")
	}
	if err := g.ResolveCardNameChoice(nameChoice.ID, me, name); err != nil {
		t.Fatalf("name %q: %v", name, err)
	}
	if err := g.ResolveCreatureTypeChoice(typeChoice.ID, me, tribe); err != nil {
		t.Fatalf("type %q: %v", tribe, err)
	}
}

func psychicPaperEffectiveName(t *testing.T, g *game.Game, id uuid.UUID) string {
	t.Helper()
	name, found := "", false
	g.ReadSnapshot(func() {
		for _, c := range g.Battlefield.Cards {
			if c.InstanceID == id {
				name, found = c.Effective().Name, true
			}
		}
	})
	if !found {
		t.Fatalf("card %s not on battlefield", id)
	}
	return name
}

// TestPsychicPaperNamesAndTypesTheEquippedCreature: as it becomes
// attached, the Paper asks for a creature card name (a name no creature
// card has is refused, CR 201.4b-d, and the answer takes the database's
// spelling) and a creature type; the equipped creature then has only that
// name (CR 612.8) and that creature type in place of its own (CR 205.1a),
// and can't be blocked.
func TestPsychicPaperNamesAndTypesTheEquippedCreature(t *testing.T) {
	psychicPaperInstallNames(t)
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	bear := effectstest.SeedBear(g, me.ID)
	paper := effectstest.SeedEquipment(g, me.ID, "Psychic Paper", psychicPaperTestOracle)
	effectstest.EquipTo(t, g, me.ID, paper, bear)

	nameChoice := effectstest.LatestChoiceOfKindFor(g, game.PendingChoiceCardName, me.ID)
	if nameChoice == nil {
		t.Fatal("no card name prompt as the Paper became attached")
	}
	for _, bad := range []string{"Lightning Bolt", "Not A Card"} {
		err := g.ResolveCardNameChoice(nameChoice.ID, me.ID, bad)
		if !errors.Is(err, game.ErrInvalidParam) {
			t.Errorf("name %q: err %v, want ErrInvalidParam (not a creature card's name)", bad, err)
		}
	}
	psychicPaperAnswer(t, g, me.ID, "serra angel", "Angel")

	if got := psychicPaperEffectiveName(t, g, bear); got != "Serra Angel" {
		t.Errorf("equipped creature's name %q, want Serra Angel", got)
	}
	subs := effectstest.EffectiveSubtypes(t, g, bear)
	if !slices.Contains(subs, "Angel") || slices.Contains(subs, "Bear") {
		t.Errorf("equipped creature's subtypes %v, want Angel in place of Bear", subs)
	}
	effectstest.AssertRestrictions(t, g, bear, game.CantBeBlocked)
}

// TestPsychicPaperChoosesAgainForANewCreature: moving the Paper asks again
// for the new creature, which never wears the last creature's name, and
// the creature it left has its own name and type back.
func TestPsychicPaperChoosesAgainForANewCreature(t *testing.T) {
	psychicPaperInstallNames(t)
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	first := effectstest.SeedBear(g, me.ID)
	second := effectstest.SeedBear(g, me.ID)
	paper := effectstest.SeedEquipment(g, me.ID, "Psychic Paper", psychicPaperTestOracle)
	effectstest.EquipTo(t, g, me.ID, paper, first)
	psychicPaperAnswer(t, g, me.ID, "Serra Angel", "Angel")

	effectstest.EquipTo(t, g, me.ID, paper, second)
	if got := psychicPaperEffectiveName(t, g, second); got != "Bear" {
		t.Errorf("before the new answers the new creature is named %q, want its own name", got)
	}
	if got := psychicPaperEffectiveName(t, g, first); got != "Bear" {
		t.Errorf("the creature the Paper left is named %q, want its own name back", got)
	}
	psychicPaperAnswer(t, g, me.ID, "Grizzly Bears", "Dwarf")
	if got := psychicPaperEffectiveName(t, g, second); got != "Grizzly Bears" {
		t.Errorf("new creature's name %q, want Grizzly Bears", got)
	}
	if subs := effectstest.EffectiveSubtypes(t, g, first); !slices.Contains(subs, "Bear") || slices.Contains(subs, "Angel") {
		t.Errorf("the creature the Paper left has subtypes %v, want Bear again", subs)
	}
}
