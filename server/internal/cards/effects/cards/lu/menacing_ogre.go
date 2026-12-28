package cardslu

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Menacing Ogre — Creature — Ogre {3}{R}{R}, 3/3 (Onslaught, S82 gap batch d047,
// #5610):
//
//	"Trample, haste
//	 When this creature enters, each player secretly chooses a number. Then those
//	 numbers are revealed. Each player with the highest number loses that much life.
//	 If you are one of those players, put two +1/+1 counters on this creature."
//
// Wheel of Misfortune's secret choice round: every player in the game, you first and
// then in turn order, names a number 0 or greater with no ceiling; nobody sees another's
// number until the last is in. Each player who named the highest number loses that much
// life (life loss, not damage; none for 0). If you are among them, even at 0, the Ogre
// gets two +1/+1 counters, if it is still on the battlefield as the same object.
//
// No simplification.
func init() {
	const name = "Menacing Ogre"
	effects.Register(effects.Spec{
		OracleID:        "8efcd591-c576-4d25-9670-578c5e3263a1",
		Name:            name,
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"trample", "haste"},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters(name+" — each player secretly chooses a number; the highest loses that much life",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					var asks []game.VoteAsk
					players := append([]uuid.UUID{ctx.Controller()}, effects.OtherPlayersInTurnOrder(g, ctx.Controller())...)
					for _, p := range players {
						asks = append(asks, game.VoteAsk{
							Voter:    p,
							Question: name + " — secretly choose a number (the highest loses that much life)",
							Number:   &game.VoteNumber{Min: 0, NoMax: true, SelfDamage: true},
						})
					}
					return effects.SecretChoices{
						Question: name + " — secretly choose a number",
						Asks:     asks,
						Then:     menacingOgreRevealed,
						Carry:    []uuid.UUID{ctx.Source()},
					}.Apply(ctx)
				}),
		},
	})
}

// menacingOgreRevealed reads the highest number, has each player who named it lose that
// much life, and puts the counters on the Ogre if its controller is one of them. An
// on-disk key.
var menacingOgreRevealed = effects.VoteResultThen("secret/menacing-ogre", func(ctx *effects.Context, r game.VoteResult) error {
	hi := -1
	for _, b := range r.Ballots {
		if b.Option == game.VoteNumberIndex && effects.VoterStillIn(ctx.Game, b.Voter) && b.Number > hi {
			hi = b.Number
		}
	}
	if hi < 0 {
		return nil
	}
	you := false
	for _, b := range r.Ballots {
		if b.Option != game.VoteNumberIndex || !effects.VoterStillIn(ctx.Game, b.Voter) || b.Number != hi {
			continue
		}
		if hi > 0 {
			if err := ctx.Game.ChangePlayerLifeForEffect(ctx.Source(), b.Voter, -hi); err != nil {
				return err
			}
		}
		if b.Voter == ctx.Controller() {
			you = true
		}
	}
	if !you || !effects.OnBattlefield(ctx.Game, ctx.Source()) {
		return nil
	}
	return effects.AddCounter{Target: ctx.Source(), Kind: "+1/+1", N: 2}.Apply(ctx)
})
