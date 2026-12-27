package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap7_f053_helpers.go — shared shapes of the GAP7 batch f053 cards
// (#6479). A file of its own, so concurrent batches never collide.

// ControlledByDefendingPlayerOfTarget is "target creature defending player
// controls", where slot names the earlier "target attacking creature you
// control" clause and defending player is the player that creature attacks
// (CGI Fight Sequence). It is game.TargetControlledByDefendingPlayerOfTarget,
// judged as the ability is put on the stack (CR 601.2c) and again as it
// resolves (CR 608.2b); a creature that has stopped attacking names no
// defending player, so the clause is then illegal.
func ControlledByDefendingPlayerOfTarget(spec *game.TargetSpec, slot int) *game.TargetSpec {
	spec.Relation = &game.TargetRelation{Slot: slot, Kind: game.TargetControlledByDefendingPlayerOfTarget}
	return spec
}

// SacrificeATreasureTokenOrThisAnswer is the answer to "sacrifice this unless
// you sacrifice a Treasure token": index 0 asks for the Treasure token, any
// other sacrifices the permanent (CGI Fight Sequence). An on-disk key.
var SacrificeATreasureTokenOrThisAnswer = sacrificeOneOrThisAnswer(
	"option-pick/sacrifice-this-unless-you-sacrifice-a-treasure-token", "a Treasure token",
	And(HasSubtype("Treasure"), IsTokenPredicate()))

// SacrificeThisUnlessYouSacrificeATreasureToken is the upkeep tax of CGI Fight
// Sequence: with no Treasure token the permanent is sacrificed outright.
func SacrificeThisUnlessYouSacrificeATreasureToken(name string) Effect {
	return SacrificeThisUnlessYouSacrificeA(name, "a Treasure token",
		And(HasSubtype("Treasure"), IsTokenPredicate()), SacrificeATreasureTokenOrThisAnswer)
}

// AnOpponentHasAtLeastFiveMoreLife is "If an opponent has at least 5 more
// life than you, choose any number instead" (Catch-Up Mechanic), read for the
// chooser as the modes are chosen (CR 603.3c): some opponent still in the
// game whose life total is five or more above theirs.
var AnOpponentHasAtLeastFiveMoreLife = game.ModeCondition("an-opponent-has-at-least-5-more-life", func(g *game.Game, chooser uuid.UUID) bool {
	me := g.PlayerByIDForEffect(chooser)
	if me == nil {
		return false
	}
	for _, p := range g.Seats {
		if g.IsOpponent(chooser, p.ID) && !p.Eliminated && p.Life >= me.Life+5 {
			return true
		}
	}
	return false
})

// MulliganPlayersFrom is "<these players> mulligan" as an effect (Chancellor of
// the Mulligan): each in turn shuffles their hand into their library, draws
// that many cards, then puts one of them on the bottom of their library. The
// players come one after another, each step waiting for the last, so a
// restore point can be written in the middle (the tails and the prompt carry
// the rest of the list). A player with an empty hand has nothing to shuffle
// or draw, and puts nothing on the bottom.
func MulliganPlayersFrom(g *game.Game, source uuid.UUID, players []uuid.UUID) error {
	if len(players) == 0 {
		return nil
	}
	id := players[0]
	return g.TuckCardsToLibraryKeyedForEffect(AllHandCardIDs(g, id), game.TuckOptions{},
		game.KeyedTail{Ref: MulliganShuffled, Player: id, Source: source, Carry: append([]uuid.UUID(nil), players...)})
}

// MulliganShuffled is the shuffle and the draw of one mulligan: the cards that
// reached the library are counted, the library is shuffled and that many are
// drawn; then the player chooses one to put on the bottom. An on-disk key:
// never renamed, never reused.
var MulliganShuffled game.TailRef

// This blank variable files the MulliganShuffled tail. It is a variable initialiser, not
// an init(), so this core file stays free of card init functions.
var _ = func() bool {
	MulliganShuffled = game.RegisterTail("then/mulligan-shuffled", mulliganShuffled)
	return true
}()

func mulliganShuffled(g *game.Game, o game.TailOutcome) error {
	id := o.Tail.Player
	rest := o.Tail.Carry[1:]
	if len(o.IDs) == 0 {
		return MulliganPlayersFrom(g, o.Tail.Source, rest)
	}
	if err := g.ShuffleLibraryForEffect(id); err != nil {
		return err
	}
	if err := g.DrawNForEffect(id, len(o.IDs)); err != nil {
		return err
	}
	hand := AllHandCardIDs(g, id)
	if len(hand) == 0 {
		return MulliganPlayersFrom(g, o.Tail.Source, rest)
	}
	g.QueueChooseCardsForEffect(game.ChooseCardsPrompt{
		Chooser:  id,
		Source:   o.Tail.Source,
		Question: "Mulligan — put one of the cards you drew on the bottom of your library",
		Cards:    hand,
		Min:      1,
		Max:      1,
		ThenKey:  mulliganBottomChosen,
		Carry:    append([]uuid.UUID(nil), rest...),
		LiveZone: game.ZoneHand,
	})
	return nil
}

// mulliganBottomChosen puts the chosen card on the bottom, then goes on to the
// next player. An on-disk key.
var mulliganBottomChosen = game.RegisterChooseCardsThen("choose-cards/mulligan-bottom", func(g *game.Game, r game.CardsChosen) error {
	next := game.KeyedTail{Ref: mulliganNext, Source: r.Source, Carry: append([]uuid.UUID(nil), r.Carry...)}
	if len(r.Picked) == 0 {
		return next.Run(g, nil)
	}
	return g.TuckCardsToLibraryKeyedForEffect(r.Picked[:1], game.TuckOptions{ToBottom: true}, next)
})

// mulliganNext is the next player's mulligan. An on-disk key.
var mulliganNext = game.RegisterTail("then/mulligan-next", func(g *game.Game, o game.TailOutcome) error {
	return MulliganPlayersFrom(g, o.Tail.Source, o.Tail.Carry)
})
