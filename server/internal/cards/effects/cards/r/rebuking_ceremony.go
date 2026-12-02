package cardsr

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Rebuking Ceremony — Sorcery {3}{G}{G} (Darksteel, S82 OLD gap batch d067, #5605):
//
//	"Put two target artifacts on top of their owners' libraries."
//
// Two target artifacts (any, whoever controls them). Each goes to its OWNER's
// library; when two share an owner, that owner arranges them (CR 401.4), through
// the one top-of-library placement prompt (Plan for All Outcomes' owner-as-chooser
// shape). A target that has left is skipped (CR 608.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "ddd97b56-a80f-4515-9883-ae5fc1de0c5d",
		Name:         "Rebuking Ceremony",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerRemove},
		Targets:      effects.TargetPermanent("two target artifacts", effects.Artifact()).WithCount(2, 2),
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			byOwner := map[uuid.UUID][]uuid.UUID{}
			var owners []uuid.UUID
			for _, t := range ctx.LegalTargets() {
				c, ok := ctx.Game.LookupCardForEffect(t.ID)
				if !ok || c.Owner == uuid.Nil {
					continue
				}
				if _, seen := byOwner[c.Owner]; !seen {
					owners = append(owners, c.Owner)
				}
				byOwner[c.Owner] = append(byOwner[c.Owner], t.ID)
			}
			for _, owner := range owners {
				if err := (effects.PutInLibraryInAnyOrder{
					Chooser:   owner,
					Cards:     byOwner[owner],
					From:      game.ZoneBattlefield,
					Placement: game.LibraryPlaceTop,
					Label:     "Rebuking Ceremony — put the artifacts on top of your library",
				}).Apply(ctx); err != nil {
					return err
				}
			}
			return nil
		},
	})
}
