package cardse

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Enigma Sphinx Avatar — Vanguard (MTGO Vanguard, hand -1, life +5; S82
// GAP8 seam S8-33, #6479):
//
//	"Whenever you cast a colored artifact spell for the first time each
//	 turn, search your library for a colored artifact card chosen at
//	 random whose mana value is less than that spell's mana value. You may
//	 play that card without paying its mana cost. If you don't, put that
//	 card on the bottom of your library."
//
// A triggered ability of a vanguard, working from its owner's command zone
// (CR 902.7, ADR 0232). "For the first time each turn" reads the turn's
// per-spell cast records, each spell's colours and artifact type as it was
// cast (CR 601.2i), so the trigger is the first colored artifact spell of
// the turn and no other. The spell's mana value is read as the trigger is
// put on the stack (CR 202.3e) and carried on the item, as Rashmi does.
//
// As it resolves the searcher finds one colored artifact card of lesser
// mana value at random (the seek pick) and is its only knower: nothing is
// revealed. Every such card is a nonland card as it sits in a library (the
// colored artifact cards with a land face have it on the back), so "play"
// is a free cast: the resolution-cast offer over that one card
// (CR 608.2g), and a decline, or a card that cannot be cast, puts it on
// the bottom. The text never shuffles. No such card finds nothing.
//
// No simplification.
func init() {
	const name = "Enigma Sphinx Avatar"
	const label = name + " — search your library for a colored artifact card of lesser mana value at random; you may cast it free, or put it on the bottom"
	t := effects.On(game.EventCast, enigmaSphinxFirstColoredArtifact, label,
		func(g *game.Game, item *game.StackItem) error {
			return enigmaSphinxSearch(effects.NewContext(g, item), name, item.Params.Amount)
		})
	t.Build = func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) *game.StackItem {
		item := game.NewTriggeredItem(source, label)
		item.Params.Amount = effects.SpellManaValueForEffect(g, ev.CardID)
		return item
	}
	effects.Register(effects.Spec{
		OracleID:     "139efb5c-55a1-4890-9212-ac2e8ea4ee7d",
		Name:         name,
		Completeness: effects.CompletenessFull,
		Triggered:    []game.TriggeredAbility{t},
	})
}

// enigmaSphinxFirstColoredArtifact is "whenever you cast a colored artifact
// spell for the first time each turn": the cast record of this spell is
// written before EventCast fires, so the spell is the turn's first exactly
// when it is a colored artifact spell and the count is one.
func enigmaSphinxFirstColoredArtifact(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
	if ev.Kind != game.EventCast || source == nil || ev.Actor != source.Controller {
		return false
	}
	isOne := false
	for _, r := range g.TurnTally.SpellColors {
		if r.Spell == ev.CardID && r.Player == ev.Actor {
			isOne = r.Artifact && r.Colors != ""
		}
	}
	return isOne && g.ColoredArtifactSpellsCastThisTurnForEffect(ev.Actor) == 1
}

// enigmaSphinxSearch finds the card and offers its free cast.
func enigmaSphinxSearch(ctx *effects.Context, name string, mv int) error {
	g, you := ctx.Game, ctx.Controller()
	ids := effects.SeekCandidates(g, you, func(c game.Card) bool {
		return c.IsArtifact() && !c.IsColorless() && c.ManaValue() < mv
	})
	if len(ids) == 0 {
		return nil
	}
	pick := g.ChooseAtRandomForEffect(effects.RandomDraw(ctx), ids, 1)
	if len(pick) == 0 {
		return nil
	}
	if p := g.PlayerByIDForEffect(you); p != nil && p.Library != nil {
		for i := range p.Library.Cards {
			if p.Library.Cards[i].InstanceID == pick[0] {
				p.Library.Cards[i].AddKnower(you)
			}
		}
	}
	perm := g.FreeCastFromLibraryPermission(you, ctx.Source(), name)
	perm.LapseOnPass = game.LapseStaysInHand
	if g.OfferResolutionCastForEffect(game.ResolutionCastOffer{
		Chooser:      you,
		Source:       ctx.Source(),
		Reason:       name,
		Cards:        effects.FreeCastCandidates(g, &perm, pick),
		Permission:   &perm,
		Keyword:      game.MayCastKeywordFreeCast,
		AcceptLabel:  "Cast it free",
		DeclineLabel: "Put it on the bottom",
		Then:         effects.LookedAtRestToBottom,
		Carry:        pick,
	}) {
		return nil
	}
	return g.PutOnBottomInRandomOrderForEffect(you, game.ZoneLibrary, effects.CardsStillInALibrary(g, pick))
}
