package testscr

import (
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// discard_replacement_not_graveyard_test.go: a discard Rest in Peace or
// madness has already sent to exile is no longer going to the graveyard, so
// "instead of into your graveyard" has nothing to replace (#9714, CR 616.1f).

// ownEffect stands for a replacement of the discarded card itself (madness,
// Obstinate Baloth), which the prompt's metadata gives no label.
const ownEffect = "the card's own"

// orderFirst answers p's CR 616 prompt with the effect whose label starts
// with `first` ahead of the rest.
func orderFirst(t *testing.T, g *game.Game, p *game.Player, first string) {
	t.Helper()
	c := effectstest.B06ReplacementOrderFor(g, p.ID)
	if c == nil {
		t.Fatalf("no ordering prompt: %+v", g.PendingChoices)
	}
	var ids, rest []game.ReplacementEffectID
	var labels []string
	for _, id := range c.ReplacementEffectIDs {
		label, _ := g.ReplacementOptionMetaForEffect(id)
		if label == "" {
			label = ownEffect
		}
		labels = append(labels, label)
		if strings.HasPrefix(label, first) {
			ids = append(ids, id)
		} else {
			rest = append(rest, id)
		}
	}
	if len(ids) != 1 {
		t.Fatalf("%d effects labelled %q in %q", len(ids), first, labels)
	}
	if err := g.ResolveReplacementOrder(c.ID, p.ID, append(ids, rest...)); err != nil {
		t.Fatal(err)
	}
}

func TestDiscardToTheLibraryBesideAnExile(t *testing.T) {
	const leng, academy = "Library of Leng", "Nephalia Academy"
	for _, tc := range []struct {
		saver, exiler, first string
		answer               bool
		want                 game.ZoneKind
	}{
		{leng, "Rest in Peace", "Rest in Peace", false, game.ZoneExile},
		{leng, "Rest in Peace", leng, true, game.ZoneLibrary},
		{leng, "Rest in Peace", leng, false, game.ZoneExile},
		{leng, "Madness", ownEffect, false, game.ZoneExile},
		{leng, "Madness", leng, true, game.ZoneLibrary},
		{leng, "", "", true, game.ZoneLibrary},
		{leng, "", "", false, game.ZoneGraveyard},
		{academy, "Rest in Peace", "Rest in Peace", false, game.ZoneExile},
		{academy, "Rest in Peace", academy, true, game.ZoneLibrary},
		{academy, "Rest in Peace", academy, false, game.ZoneExile},
		{academy, "Madness", ownEffect, false, game.ZoneExile},
		{academy, "Madness", academy, true, game.ZoneLibrary},
		{academy, "", "", true, game.ZoneLibrary},
		{academy, "", "", false, game.ZoneGraveyard},
	} {
		name := tc.saver + "/" + tc.exiler + "/first " + tc.first
		if tc.answer {
			name += "/yes"
		}
		t.Run(name, func(t *testing.T) {
			d := effectstest.NewDBOTable(t)
			if tc.saver == leng {
				d.Permanent(d.Victim, leng, "Artifact", effectstest.LibraryOfLengOracle)
			} else {
				d.Permanent(d.Victim, academy, "Land", effectstest.NephaliaAcademyOracle)
			}
			oracle := ""
			switch tc.exiler {
			case "Rest in Peace":
				d.Permanent(d.Caster, "Rest in Peace", "Enchantment", effectstest.RestInPeaceOracle)
			case "Madness":
				oracle = effectstest.FieryTemperOracle
			}
			card := d.HandCard(d.Victim, "Pitch", "Instant", "{1}{R}{R}", oracle, 0, 0)
			effectstest.CastCatalogSpell(t, d.G, "Mind Rot", "Sorcery", effectstest.MindRotOracleID,
				[]game.TargetRef{{Kind: game.TargetPlayer, ID: d.Victim.ID}})
			effectstest.PassPriorityAroundTable(t, d.G)
			if effectstest.DiscardChoiceFor(d.G, d.Victim.ID) != nil {
				effectstest.AnswerDiscard(t, d.G, d.Victim.ID, card)
			}
			if tc.exiler != "" {
				orderFirst(t, d.G, d.Victim, tc.first)
			}
			if tc.exiler == "" || tc.first == tc.saver {
				effectstest.AnswerLengPrompt(t, d.G, d.Victim.ID, tc.answer)
			}
			for _, c := range d.G.PendingChoices {
				if c.Kind == game.PendingChoiceOptionalReplacement {
					t.Fatalf("asked %q about a card that is no longer going to the graveyard", c.Reason)
				}
			}
			if got := d.ZoneOf(card); got != string(tc.want) {
				t.Errorf("the card is in %q, want %q", got, tc.want)
			}
		})
	}
}

// Obstinate Baloth is mandatory, so the order alone decides.
func TestObstinateBalothBesideRestInPeace(t *testing.T) {
	for first, want := range map[string]game.ZoneKind{
		"Rest in Peace": game.ZoneExile,
		ownEffect:       game.ZoneBattlefield,
		"":              game.ZoneBattlefield,
	} {
		t.Run("first "+first, func(t *testing.T) {
			d := effectstest.NewDBOTable(t)
			if first != "" {
				d.Permanent(d.Caster, "Rest in Peace", "Enchantment", effectstest.RestInPeaceOracle)
			}
			baloth := d.HandCard(d.Victim, "Obstinate Baloth", "Creature — Beast", "{2}{G}{G}", effectstest.ObstinateBalothOracle, 4, 4)
			d.TheyDiscard(t, []uuid.UUID{baloth}...)
			if first != "" {
				orderFirst(t, d.G, d.Victim, first)
			}
			if got := d.ZoneOf(baloth); got != string(want) {
				t.Errorf("the Baloth is in %q, want %q", got, want)
			}
		})
	}
}
