package cardsbl

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Brutal Command — Instant {2}{R}{R} (Unknown Event, S82 gap7 f171,
// #6479):
//
//	"Choose two —
//	 • Create a Gingerbrute token. (Yes, it's technically red life gain.
//	   Sorry, color pie.)
//	 • Create a Brute Suit token.
//	 • Create a The Brute token, then attach it to a creature you control.
//	 • Cast a copy of Brute Strength without paying its mana cost."
//
// The Gingerbrute is the printed Gingerbrute token (GingerbruteToken). The
// Brute Suit and The Brute are named for cards and are those cards as
// tokens: their printed characteristics and abilities from their printed
// records (NamedCardToken).
// The Brute is created attached to the creature you control that you
// choose (with none, it enters as any Aura token does, CR 303.4f). The
// copy of Brute Strength is made outside the game from its record
// (CR 707.13) and cast while the spell resolves (CR 707.12, 608.2g),
// without paying its mana cost; the instruction has no "may", so it is
// cast if it can be.
func init() {
	const name = "Brutal Command"
	effects.CheckNamedCardTokens(name, "Brute Suit", "The Brute")
	effects.CheckNamedCardCopies(name, []string{"Brute Strength"})
	effects.Register(effects.Spec{
		OracleID:     "d0fec445-a2fd-4168-b9b9-86084244f005",
		Name:         name,
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerPump | game.AnswerCombatGrant | game.AnswerMakesBlocker},
		Modes: effects.ChooseN("Choose two", 2, 2,
			effects.ModeDoing("Create a Gingerbrute token.", nil, func(_ *game.StackItem, ctx *effects.Context, _ int) error {
				return effects.CreateToken{Template: effects.GingerbruteToken(), N: 1}.Apply(ctx)
			}),
			effects.ModeDoing("Create a Brute Suit token.", nil, func(_ *game.StackItem, ctx *effects.Context, _ int) error {
				return effects.CreateTokenCopies(ctx, uuid.Nil, effects.NamedCardToken("Brute Suit"), 1)
			}),
			effects.ModeDoing("Create a The Brute token, then attach it to a creature you control.", nil, brutalCommandTheBrute),
			effects.ModeDoing("Cast a copy of Brute Strength without paying its mana cost.", nil, func(item *game.StackItem, ctx *effects.Context, _ int) error {
				_, err := ctx.Game.CopyNamedCardAndOfferCastForEffect(game.CardCopyOffer{
					Player:           item.Controller,
					Source:           item.SourceCardID,
					SourceName:       name,
					Cost:             "{0}",
					Timing:           game.TimingFlash,
					DuringResolution: true,
					Must:             true,
				}, "Brute Strength")
				return err
			}),
		),
	})
}

func brutalCommandTheBrute(item *game.StackItem, ctx *effects.Context, _ int) error {
	brute := effects.NamedCardToken("The Brute")
	var hosts []uuid.UUID
	for _, c := range ctx.Game.BattlefieldCardsForEffect() {
		if c.Controller == item.Controller && c.IsCreature() && effects.CanBeAttachedTo(ctx.Game, item.Controller, brute, c.InstanceID) {
			hosts = append(hosts, c.InstanceID)
		}
	}
	if len(hosts) == 0 {
		return effects.CreateTokenCopies(ctx, uuid.Nil, brute, 1)
	}
	ctx.Game.QueueChooseCardsForEffect(game.ChooseCardsPrompt{
		Chooser:  item.Controller,
		Source:   item.SourceCardID,
		Question: "Brutal Command — choose a creature you control to attach the The Brute token to",
		Cards:    hosts,
		Min:      1,
		Max:      1,
		ThenKey:  brutalCommandBrutePick,
		LiveZone: game.ZoneBattlefield,
	})
	return nil
}

// brutalCommandBrutePick creates the The Brute token attached to the
// picked creature, if its chooser still controls it; otherwise the token
// enters as any Aura token does (CR 303.4f). An on-disk key.
var brutalCommandBrutePick = game.RegisterChooseCardsThen("choose-cards/brutal-command-the-brute", func(g *game.Game, r game.CardsChosen) error {
	brute := effects.NamedCardToken("The Brute")
	opts := game.TokenEntryOptions{}
	if len(r.Picked) > 0 {
		if host, ok := g.LookupCardForEffect(r.Picked[0]); ok && effects.OnBattlefield(g, host.InstanceID) && host.Controller == r.Chooser && host.IsCreature() {
			opts.AttachedTo = game.TargetRef{Kind: game.TargetCard, ID: host.InstanceID}
		}
	}
	_, err := g.CreateTokensForEffect(r.Chooser, effects.CopiedToken(brute), 1, opts)
	return err
})
