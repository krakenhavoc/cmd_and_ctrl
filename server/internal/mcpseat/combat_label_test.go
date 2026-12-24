package mcpseat

import (
	"context"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// #7599: every shape of block line says who already blocks, in the window
// and in legal_moves(match: …), and a face-down blocker the seat may not
// look at is never named, whatever the view carries.
func TestEveryBlockLineNamesTheBlockersAlreadyThere(t *testing.T) {
	f := newFakeServer(t)
	s := newTestSeat(t, nil)
	joinFake(t, f, s)
	me := f.playerID.String()
	v := activeView(f)
	v.Turn.Step = "declare_blockers"
	attacker := func(name string) protocol.CardView {
		return protocol.CardView{InstanceID: uuid.NewString(), Name: name, TypeLine: "Creature — Beast", Power: 4, Toughness: 4,
			Owner: f.oppID.String(), Controller: f.oppID.String(), AttackingTarget: me}
	}
	ogre, wurm := attacker("Ogre"), attacker("Wurm")
	morph := attacker("Secret Attacker")
	morph.FaceDown, morph.FaceDownKind = true, "morphed"
	a, b := pest(me, nil), pest(me, func(c *protocol.CardView) { c.Name = "Bear" })
	on := func(id string) func(*protocol.CardView) { return func(c *protocol.CardView) { c.BlockingTarget = id } }
	hidden := pest(f.oppID.String(), on(ogre.InstanceID))
	hidden.Name, hidden.FaceDown, hidden.FaceDownKind = "Secret Blocker", true, "morphed"
	v.Battlefield.Cards = []protocol.CardView{ogre, wurm, morph, a, b, pest(me, on(ogre.InstanceID)), hidden, pest(me, on(morph.InstanceID))}

	set := func(label string, required bool, pairs ...[2]string) legal.Move {
		var blocks []map[string]string
		for _, p := range pairs {
			blocks = append(blocks, map[string]string{"blocker": p[0], "attacker": p[1]})
		}
		return legal.Move{Type: legal.TypeDeclareBlockers, Player: f.playerID, Kind: legal.KindBlock, Label: label, AlwaysLegal: required,
			Source: uuid.MustParse(pairs[0][0]), Params: mustJSON(map[string]any{"blocks": blocks})}
	}
	x, y := a.InstanceID, b.InstanceID
	f.setState(v, []legal.Move{
		set("Block Ogre with Pest and Bear", false, [2]string{x, ogre.InstanceID}, [2]string{y, ogre.InstanceID}),
		set("Block as required: Ogre with Pest and Wurm with Bear", true, [2]string{x, ogre.InstanceID}, [2]string{y, wurm.InstanceID}),
		blockMove(f, x, morph.InstanceID, "Block a face-down creature with Pest"),
	}, false)
	_, window := decisionWindow(t, s)
	r, _ := s.LegalMoves(context.Background(), LegalMovesInput{Match: "block"})
	const by = "blocked by Pest, a face-down 2/2 creature"
	for where, text := range map[string]string{"window": window, "match": r.Text} {
		for _, want := range []string{
			"  0: Block Ogre (already " + by + ") with Pest and Bear\n",
			"  1: Block as required: Ogre with Pest and Wurm with Bear (Ogre is already " + by + "; always legal)\n",
			"  2: Block a face-down creature with Pest (a face-down 2/2 creature is already blocked by Pest)\n",
		} {
			if !strings.Contains(text, want) {
				t.Errorf("%s: want %q in:\n%s", where, want, text)
			}
		}
		if strings.Contains(text, "Secret") {
			t.Errorf("%s names a card the seat may not see:\n%s", where, text)
		}
	}
}
