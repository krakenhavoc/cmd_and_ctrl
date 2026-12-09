package cardslu

import (
	"strconv"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Memory Test — Artifact — Attraction (unf; S82 GAP11 seam S11-10, #6479):
//
//	"When this Attraction enters, target opponent exiles cards from the
//	 bottom of their library until they exile five nonland cards, then
//	 turns those nonland cards face down.
//	 Visit — Name the exiled face-down cards, then look at them. If you named
//	 them correctly, turn them face up, then claim the prize!
//	 Prize — Create three 1/1 red Balloon creature tokens with flying, then
//	 sacrifice this Attraction and open an Attraction."
//
// The opponent exiles from the bottom one card at a time, each linked to
// this Attraction as the object it is (CR 607.2a), and stops after the fifth
// nonland card or when the library is empty; the nonland ones are then
// turned face down in exile, where no player may look at them
// (game.TurnExiledFaceDownForEffect). "The exiled face-down cards" are the
// cards still in exile, linked to this object and face down.
//
// The visit asks one card name for each of them (the Q17 card-name prompt),
// the visitor then looks at them (they stay known to that player until they
// leave exile, CR 406.3), and the names are right when each card is named
// once (CR 201.2, every face counts), in any order. Then they are turned face
// up and the prize is claimed. With no face-down card left to name, every
// one of none was named correctly, so the prize is claimed (CR 609.3).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     MemoryTestOracleID,
		Name:         "Memory Test",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.Targeting(effects.WhenThisEnters("Memory Test — target opponent exiles cards from the bottom of their library until five nonland cards, then turns those face down", memoryTestExile),
				effects.TargetPlayer("target opponent", effects.Opponent())),
			effects.Visit("Memory Test", func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				ref, ok := ctx.SourceRef()
				if !ok {
					return nil
				}
				return memoryTestAsk(ctx, memoryTestFaceDown(g, ref), ctx.ItemTail(memoryTestNamed), nil)
			}),
		},
	})
}

// MemoryTestOracleID is the card's oracle_id.
const MemoryTestOracleID = "4f37171c-a435-4de0-86c8-3d721d276816"

// memoryTestExile is the enters ability's resolution.
func memoryTestExile(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	opp := effects.FirstLegalTargetPlayer(ctx)
	p := ctx.PlayerByID(opp)
	if p == nil {
		return nil
	}
	ref, ok := ctx.SourceRef()
	if !ok || ctx.SourceLeftBattlefield(ctx.Source()) {
		ref = game.ObjectRef{}
	}
	var nonland []uuid.UUID
	for len(nonland) < 5 {
		bottom, err := p.Library.Bottom()
		if err != nil {
			break
		}
		if err := g.ExileLinkedForEffect(ref, bottom.InstanceID); err != nil {
			return err
		}
		if !g.Exile.Contains(bottom.InstanceID) {
			if p.Library.Contains(bottom.InstanceID) {
				break // the exile was replaced away and the card stayed put
			}
			continue
		}
		if !bottom.IsLand() {
			nonland = append(nonland, bottom.InstanceID)
		}
	}
	g.TurnExiledFaceDownForEffect(nonland)
	return nil
}

// memoryTestFaceDown lists the cards in exile linked to the Attraction object
// `ref` that are face down, in exile order.
func memoryTestFaceDown(g *game.Game, ref game.ObjectRef) []uuid.UUID {
	var out []uuid.UUID
	for _, c := range g.ExiledWithForEffect(game.PermissionCardRef(ref)) {
		if c.FaceDown {
			out = append(out, c.InstanceID)
		}
	}
	return out
}

// memoryTestAsk asks for the next name, or judges the names once there is
// one for every face-down card. The tail carries the cards and the names so
// far, so a table waiting on a prompt is a restore point.
func memoryTestAsk(ctx *effects.Context, cards []uuid.UUID, then game.KeyedTail, names []string) error {
	if len(names) >= len(cards) {
		return memoryTestJudge(ctx, cards, names)
	}
	then.Carry = append([]uuid.UUID(nil), cards...)
	then.Words = append([]string(nil), names...)
	ctx.Game.QueueCardNameChoiceKeyedForEffect(ctx.Controller(), ctx.Source(),
		"Memory Test — name exiled face-down card "+strconv.Itoa(len(names)+1)+" of "+strconv.Itoa(len(cards)), then)
	return nil
}

// memoryTestNamed takes one answer and asks for the next. An on-disk key.
var memoryTestNamed = effects.CardTail("card-name/memory-test-name", func(ctx *effects.Context, o game.TailOutcome) error {
	names := append(append([]string(nil), o.Tail.Words...), o.Tail.Word)
	next := o.Tail
	next.Word = ""
	return memoryTestAsk(ctx, o.Tail.Carry, next, names)
})

// memoryTestJudge looks at the cards, then, when every one was named, turns
// them face up and claims the prize.
func memoryTestJudge(ctx *effects.Context, cards []uuid.UUID, names []string) error {
	g := ctx.Game
	var still []game.Card
	for _, id := range cards {
		if c, ok := g.LookupCardForEffect(id); ok && c.FaceDown && g.Exile.Contains(id) {
			still = append(still, c)
		}
	}
	ids := make([]uuid.UUID, 0, len(still))
	for _, c := range still {
		ids = append(ids, c.InstanceID)
	}
	g.LookAtFaceDownExileForEffect(ctx.Controller(), ids)
	if !memoryTestNamedCorrectly(still, names) {
		return nil
	}
	for _, id := range ids {
		g.TurnExiledFaceUpForEffect(ctx.Source(), id, "Memory Test — named correctly")
	}
	if ctx.Item == nil {
		return nil
	}
	return effects.ClaimThePrize(g, ctx.Item, memoryTestPrize)
}

// memoryTestNamedCorrectly reports whether each card has its own name among
// `names`, every name naming one card.
func memoryTestNamedCorrectly(cards []game.Card, names []string) bool {
	if len(names) != len(cards) {
		return false
	}
	used := make([]bool, len(names))
	for _, c := range cards {
		found := false
		for i, n := range names {
			if !used[i] && game.CardNameMatches(c, n) {
				used[i], found = true, true
				break
			}
		}
		if !found {
			return false
		}
	}
	return true
}

// memoryTestPrize is the prize: three Balloons, then sacrifice this
// Attraction and open an Attraction.
func memoryTestPrize(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	if err := (effects.CreateToken{Controller: item.Controller, Template: effects.TokenCard("1/1 red Balloon with flying"), N: 3}).Apply(ctx); err != nil {
		return err
	}
	if err := effects.SacrificeThisIfStillOnBattlefield(g, item); err != nil {
		return err
	}
	return effects.OpenAttractions{N: 1}.Apply(ctx)
}
