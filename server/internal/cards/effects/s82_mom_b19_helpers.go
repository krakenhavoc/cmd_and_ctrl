package effects

import (
	"github.com/google/uuid"
)

// s82_mom_b19_helpers.go — shared shapes for March of the Machine and its
// Commander set, S82 batch 19 (#5477).

// s82CopiesHasteSacrifice is Orthion's body: "create N tokens that are
// copies of another target creature you control. They gain haste.
// Sacrifice them at the beginning of the next end step." The haste has no
// duration printed. The sacrifice is one delayed trigger over all the tokens.
func S82CopiesHasteSacrifice(ctx *Context, n int, label string) error {
	copyOf := FirstLegalBattlefieldTarget(ctx)
	if copyOf == uuid.Nil {
		return nil
	}
	return CreateTokenCopy{
		Controller: ctx.Controller(), Copy: copyOf, N: n,
		Then: WithTheTokens{Card: label, Gain: []string{"haste"}, Sacrifice: true}.Then(ctx, ctx.Controller()),
	}.Apply(ctx)
}
