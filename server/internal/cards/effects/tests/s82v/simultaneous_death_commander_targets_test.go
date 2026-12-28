package testss82v

import (
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/actions"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// #9496: Wrath of God takes Myr Retriever and an artifact creature
// commander. CR 903.9a asks its owner before the Retriever's trigger goes on
// the stack and chooses its target (CR 704.3, 603.3d).

// sdtWrath is that board after the Wrath, with the question open.
func sdtWrath(t *testing.T) (g *game.Game, me *game.Player, retriever, commander uuid.UUID) {
	t.Helper()
	g = effectstest.NewCatalogGame(t)
	me = g.Seats[g.Turn.ActiveSeat]
	retriever = sdtArtifact(g, me, "Myr Retriever", sdtMyrRetriever, "{2}")
	commander = effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: "Test Commander", TypeLine: "Legendary Artifact Creature — Golem",
		ManaCost: "{4}", Power: 4, Toughness: 4, Owner: me.ID, Controller: me.ID, IsCommander: true,
	})
	effectstest.CastWipe(t, g, "Wrath of God", "Sorcery", effectstest.WrathOfGodOracle, game.CastSpellParams{})
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.LatestPickTarget(g, me.ID) == nil || effectstest.CommanderReturnPromptFor(g, me.ID) == nil {
		t.Fatal("setup: both the Retriever's pick and the commander question should be queued")
	}
	return g, me, retriever, commander
}

// sdtCheckQuestionAlone: the commander question is the one prompt on the wire
// and the one thing any seat can answer, and every answer offered is taken.
func sdtCheckQuestionAlone(t *testing.T, g *game.Game, me *game.Player) {
	t.Helper()
	view := protocol.ViewOfGame(g).PendingChoices
	if len(view) != 1 || view[0].Kind != string(game.PendingChoiceCommanderReturn) {
		t.Errorf("prompts on the wire = %+v, want the commander question alone", view)
	}
	for _, p := range g.Seats {
		moves := legal.EnumerateFor(g, p.ID)
		if want := map[bool]int{true: 2, false: 0}[p == me]; len(moves) != want {
			t.Errorf("%s has %d moves, want %d", p.Name, len(moves), want)
		}
		for _, m := range moves {
			if err := actions.Dispatch(g.Clone(), actions.Action{Type: actions.Type(m.Type), Player: p.ID, Caller: p.ID, Params: m.Params}); err != nil {
				t.Errorf("offered move %q was refused: %v", m.Label, err)
			}
		}
	}
}

func TestMyrRetrieverChoosesAfterTheCommanderQuestion(t *testing.T) {
	for _, restore := range []bool{false, true} {
		for _, home := range []bool{true, false} {
			g, me, retriever, commander := sdtWrath(t)
			if restore {
				id := me.ID
				g = effectstest.RestoreRoundTrip(t, g, true)
				me = g.Seats[slices.IndexFunc(g.Seats, func(p *game.Player) bool { return p.ID == id })]
			}
			sdtCheckQuestionAlone(t, g, me)
			effectstest.AnswerCommanderReturn(t, g, me.ID, home)

			pick := effectstest.LatestPickTarget(g, me.ID)
			if home {
				if pick != nil || len(g.StackMeta) != 0 || !me.Command.Contains(commander) {
					t.Errorf("restored %v: after yes, pick %v and %d stack items, want the ability removed", restore, pick != nil, len(g.StackMeta))
				}
				if len(legal.EnumerateFor(g, g.Seats[g.Turn.PriorityHolder].ID)) == 0 {
					t.Errorf("restored %v: nobody can move after yes", restore)
				}
				continue
			}
			if pick == nil || !slices.Equal(pick.PickTargetCards, []uuid.UUID{commander}) {
				t.Fatalf("restored %v: after no, the commander should be the one candidate", restore)
			}
			effectstest.PickCard(t, g, me.ID, commander)
			effectstest.PassPriorityAroundTable(t, g)
			if !me.Hand.Contains(commander) && effectstest.LatestPickTarget(g, me.ID) == nil {
				// CR 903.9b asks again on the way to the hand.
				for _, c := range g.PendingChoices {
					if c.Kind == game.PendingChoiceOptionalReplacement {
						if err := g.ResolveOptionalReplacement(c.ID, me.ID, false); err != nil {
							t.Fatal(err)
						}
						break
					}
				}
			}
			if !me.Hand.Contains(commander) || !me.Graveyard.Contains(retriever) {
				t.Errorf("restored %v: the commander should be back in hand", restore)
			}
		}
	}
}
