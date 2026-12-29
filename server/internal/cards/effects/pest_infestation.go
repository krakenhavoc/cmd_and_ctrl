package effects

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Pest Infestation — Sorcery {X}{X}{G} (Secrets of Strixhaven Commander,
// #4834):
//
//	"Destroy up to X target artifacts and/or enchantments. Create twice X
//	 1/1 black and green Pest creature tokens with "When this token dies, you
//	 gain 1 life.""
//
// "Up to X targets" is CountFromX with UpToX (March of Swirling Mist): the
// announced X is the ceiling and fewer targets are legal. The Pests count X,
// not the targets, so the clause declares XBeyondTargets and a cast with no
// targets at all is offered at the largest X (#9974). The cost is
// {X}{X}{G}, so one announced X pays twice (CR 107.3). Each target still legal
// as the spell resolves is destroyed, then the tokens are made whether or not
// anything was (they are not conditional on the destruction). The Pest is the
// catalog's, with its own dies trigger. X is 0 on the stack of a spell that
// was cast for {G}: nothing is destroyed and no token made, so the spell
// declares XMatters. It declares "remove" as Red Sun's Twilight does, so the
// bot prices destroying its own or its teammate's permanent as a loss and
// not as a pump (#9974). The Pests are twice X, no printed number, so Tokens
// stays undeclared.
//
// No simplification.
func init() {
	Register(Spec{
		OracleID:     "1b704798-0c69-4c18-ac7e-42933ce90028",
		Name:         "Pest Infestation",
		XMatters:     true,
		Completeness: CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerRemove},
		Targets:      pestInfestationOwnTargets(),
		OnResolve: func(item *game.StackItem, ctx *Context) error {
			ctx.Game.DestroyPermanentsForEffect(LegalTargetCards(item, ctx.Game))
			return CreateToken{Template: PestToken(), N: 2 * ctx.X()}.Apply(ctx)
		},
	})
}

// pestInfestationOwnTargets is the card's own clause: the Pests count X
// whatever is destroyed, so it declares XBeyondTargets (#9974). Klauth's
// Will shares the wording but not the Pests, so the flag is not on the
// shared clause.
func pestInfestationOwnTargets() *game.TargetSpec {
	spec := SocB10PestInfestationTargets()
	spec.XBeyondTargets = true
	return spec
}

// socB10PestInfestationTargets is "up to X target artifacts and/or
// enchantments".
func SocB10PestInfestationTargets() *game.TargetSpec {
	spec := TargetPermanent("up to X target artifacts and/or enchantments", Or(Artifact(), Enchantment()))
	spec.CountFromX = true
	spec.UpToX = true
	return spec
}
