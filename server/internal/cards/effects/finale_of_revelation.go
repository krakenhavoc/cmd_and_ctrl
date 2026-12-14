package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Finale of Revelation — Sorcery {X}{U}{U}:
//
//	"Draw X cards. If X is 10 or more, instead shuffle your graveyard
//	 into your library, draw X cards, untap up to five lands, and you
//	 have no maximum hand size for the rest of the game.
//	 Exile Finale of Revelation."
//
// One effect with a threshold branch on ctx.X(), not two modes — the
// "instead" makes the two branches mutually exclusive, so this is an
// ordinary `if`, not Spec.Modes.
//
// The exile is unconditional and happens in EITHER branch, and it's
// the resolving card exiling ITSELF — the same "the spell may have
// moved itself" shape Blue Sun's Zenith's self-tuck uses (CR 608.2n):
// Finale is still on the stack when OnResolve runs, so ExileTarget on
// ctx.Source() here is what the printed last sentence means, and the
// engine notices the card already left the stack and skips the
// ordinary graveyard routing.
//
// "You have no maximum hand size for the rest of the game" is a
// PLAYER-level grant with no battlefield dependency — unlike
// Spec.NoMaxHandSize (Reliquary Tower, Thought Vessel), which is
// derived from the battlefield at cleanup and lapses the moment its
// permanent does. This needed a new lock-free setter,
// Game.SetMaxHandSizeForEffect, mirroring the existing (but publicly
// locking, and therefore uncallable from inside a resolution)
// SetMaxHandSize.
//
// "Untap up to five lands" doesn't say "target" — the choice is made
// as the spell resolves, not announced. finaleUntapLands is that
// resolution-time choice (UntapUpToLands, with the rest as a registered
// continuation): a prompt over every tapped land at the table, any
// controller's. Everything printed after the untap — the hand-size grant,
// and the self-exile every branch ends with — runs after the prompt is
// answered rather than on the line after a synchronous call that hasn't
// happened yet.
func init() {
	Register(Spec{
		OracleID:     "755bd5d8-67f1-4f24-a4e8-d98edf2f2e03",
		Name:         "Finale of Revelation",
		Completeness: CompletenessFull,
		XMatters:     true,
		OnResolve: ResolveSteps(
			// The exile, or the untap, waits for a prompt the draw asks (CR 608.2c, #4155).
			Instruction(func(ctx *Context) error {
				x := ctx.X()
				if x >= 10 {
					if err := FinaleShuffleGraveyardIntoLibrary(ctx, ctx.Controller()); err != nil {
						return err
					}
				}
				return DrawCards{N: x}.Apply(ctx)
			}),
			Instruction(func(ctx *Context) error {
				if ctx.X() < 10 {
					return (ExileTarget{Target: ctx.Source()}).Apply(ctx)
				}
				return finaleUntapLands(ctx)
			}),
		),
	})
}

// finaleUntapLands is "untap up to five lands" with everything printed after
// it as a registered continuation (#4253), so the pick is a restore point:
// UntapUpToLands asks the same question with a closure. With no tapped land
// nothing is asked and the rest follows at once.
func finaleUntapLands(ctx *Context) error {
	// #3615: the controller's own lands first. Every tapped land is a
	// legal pick, but a move list built under an expansion budget reaches
	// the first candidates, and a bot untapping its own lands needs them.
	var tapped, theirs []uuid.UUID
	for _, c := range ctx.Game.BattlefieldCardsForEffect() {
		switch {
		case !c.IsLand() || !c.Tapped:
		case c.Controller == ctx.Controller():
			tapped = append(tapped, c.InstanceID)
		default:
			theirs = append(theirs, c.InstanceID)
		}
	}
	tapped = append(tapped, theirs...)
	if len(tapped) == 0 {
		return finaleAfterUntap(ctx)
	}
	ctx.Game.QueueChooseCardsForEffect(game.ChooseCardsPrompt{
		Chooser:     ctx.Controller(),
		Source:      ctx.Source(),
		Question:    "Finale of Revelation — untap up to five lands",
		Cards:       tapped,
		Min:         0,
		Max:         5,
		LiveZone:    game.ZoneBattlefield,
		Destination: game.ChooseUntap,
		ThenKey:     finaleLandsChosen,
		Asked:       game.NewAskedItem(ctx.Item),
	})
	return nil
}

// finaleLandsChosen untaps each land picked that is still on the battlefield
// and runs the rest, keyed (#4253).
var finaleLandsChosen = ItemChoice("choose-cards/finale-of-revelation-untap-lands", func(ctx *Context, r game.CardsChosen) error {
	for _, id := range r.Picked {
		if !OnBattlefield(ctx.Game, id) {
			continue
		}
		if err := (UntapTarget{Target: id}).Apply(ctx.AsGroupMember()); err != nil {
			return err
		}
	}
	return finaleAfterUntap(ctx)
})

// finaleAfterUntap is everything printed after the untap: no maximum hand
// size for the rest of the game, then the spell exiles itself.
func finaleAfterUntap(ctx *Context) error {
	if err := ctx.Game.SetMaxHandSizeForEffect(ctx.Controller(), game.NoMaxHandSize); err != nil {
		return err
	}
	return (ExileTarget{Target: ctx.Source()}).Apply(ctx)
}

// finaleShuffleGraveyardIntoLibrary is "shuffle your graveyard into
// your library" — every card presently in the controller's graveyard
// moves to their library, then the library is shuffled regardless of
// how many cards moved (an empty graveyard still leaves the library
// shuffled, the same as Blue Sun's Zenith shuffling itself in).
//
// The graveyard is snapshotted into an ID slice before anything
// moves — the same reason every mass primitive in mass.go does: the
// zone's slice shifts under a move made while walking it.
func FinaleShuffleGraveyardIntoLibrary(ctx *Context, controller uuid.UUID) error {
	p := ctx.Game.PlayerByIDForEffect(controller)
	if p != nil && p.Graveyard != nil {
		ids := make([]uuid.UUID, 0, len(p.Graveyard.Cards))
		for _, c := range p.Graveyard.Cards {
			ids = append(ids, c.InstanceID)
		}
		for _, id := range ids {
			if err := (ReturnFromGraveyard{Target: id, Dest: game.ZoneLibrary}).Apply(ctx); err != nil {
				return err
			}
		}
	}
	return ShuffleLibrary{Player: controller}.Apply(ctx)
}
