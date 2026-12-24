package testsu

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// optionMoveLabels is the enumerator's label for each of voter's open
// option pick's answers, by option index.
func optionMoveLabels(t *testing.T, g *game.Game, voter uuid.UUID) map[int]string {
	t.Helper()
	out := map[int]string{}
	for _, m := range legal.EnumerateFor(g, voter) {
		if m.Type != legal.TypeResolveChoice {
			continue
		}
		var p struct {
			OptionIndex *int `json:"option_index"`
		}
		if err := json.Unmarshal(m.Params, &p); err != nil {
			t.Fatal(err)
		}
		if p.OptionIndex != nil {
			out[*p.OptionIndex] = m.Label
		}
	}
	return out
}

// #7591: vote options that share a name say whose permanent each is and
// its ID, for every voter; a name only one option has is left as it was,
// and a face-down permanent is told apart without giving its name away.
func TestVoteOptionsWithOneNameSayWhoseTheyAre(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	order := effectstest.VoteOrder(g)
	push := func(p *game.Player, name string, faceDown bool) uuid.UUID {
		c := game.Card{
			InstanceID: uuid.New(), Name: name, TypeLine: effectstest.TestCreatureTypeLine,
			Power: 2, Toughness: 2, Owner: p.ID, Controller: p.ID,
		}
		if faceDown {
			c.FaceDown, c.FaceDownKind = true, game.FaceDownMorphed
		}
		return effectstest.PushBattlefieldCardWithTimestamp(g, c)
	}
	push(order[1], "Twin", false)
	push(order[2], "Twin", false)
	push(order[2], "Twin", false)
	push(order[3], "Loner", false)
	push(order[1], "Secret One", true)
	push(order[3], "Secret Two", true)
	effectstest.CastCatalogSpell(t, g, "Council's Judgment", "Sorcery", effectstest.CouncilsJudgmentOracle, nil)
	effectstest.PassPriorityAroundTable(t, g)

	for _, voter := range order {
		ballot := effectstest.BallotFor(g, voter.ID)
		if ballot == nil {
			t.Fatalf("no ballot for %s", voter.Name)
		}
		got := optionMoveLabels(t, g, voter.ID)
		if len(got) != len(ballot.PickOptions) {
			t.Fatalf("%d moves for %d options", len(got), len(ballot.PickOptions))
		}
		noted := 0
		for i, o := range ballot.PickOptions {
			c, _ := effectstest.BattlefieldCard(g, o.Cards[0])
			want := ": " + o.Label
			if o.Label != "Loner" {
				noted++
				if c.Controller == voter.ID {
					want += fmt.Sprintf(" (yours, [%s])", c.InstanceID)
				} else {
					p := g.PlayerByIDForEffect(c.Controller)
					want += fmt.Sprintf(" (controlled by %s (seat %d), [%s])", p.Name, p.Seat, c.InstanceID)
				}
			}
			if !strings.HasSuffix(got[i], want) {
				t.Errorf("%s's option %d reads %q, want it to end %q", voter.Name, i, got[i], want)
			}
			if strings.Contains(got[i], "Secret") {
				t.Errorf("%s's option %d names a face-down card: %q", voter.Name, i, got[i])
			}
		}
		if noted != 5 {
			t.Errorf("%d options told apart, want the three Twins and the two face-down creatures", noted)
		}
		effectstest.VoteFor(t, g, voter.ID, "Loner")
	}
}

// #7591: two cards with one name in a graveyard (Custodi Squire) have no
// controller; the ID tells them apart.
func TestGraveyardVoteOptionsWithOneNameShowTheirIDs(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := effectstest.VoteOrder(g)[0]
	for range 2 {
		me.Graveyard.PushTop(game.Card{
			InstanceID: uuid.New(), Name: "Twin", TypeLine: effectstest.TestCreatureTypeLine,
			Owner: me.ID, Controller: me.ID,
		})
	}
	effectstest.CastCatalogSpell(t, g, "Custodi Squire", "Creature — Spirit Cleric", "07c7193e-f591-4aee-a3cc-3a2c52a38f9b", nil)
	effectstest.PassPriorityAroundTable(t, g)
	ballot := effectstest.BallotFor(g, me.ID)
	if ballot == nil {
		effectstest.PassPriorityAroundTable(t, g)
		ballot = effectstest.BallotFor(g, me.ID)
	}
	if ballot == nil || len(ballot.PickOptions) != 2 {
		t.Fatalf("want a ballot over two cards, got %+v", ballot)
	}
	got := optionMoveLabels(t, g, me.ID)
	for i, o := range ballot.PickOptions {
		if want := fmt.Sprintf(": Twin ([%s])", o.Cards[0]); !strings.HasSuffix(got[i], want) {
			t.Errorf("option %d reads %q, want it to end %q", i, got[i], want)
		}
	}
}
