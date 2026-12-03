package game

import (
	"strconv"

	"github.com/google/uuid"
)

// un_one_offs.go — S7-12 (#6479): the Un and playtest cards that each bend
// one rule their own way. The plan (s82/GAP7PLAN.md, "S7-12 Un rule-bending
// one-offs") builds each card's piece as the card needs it, as plain data on
// the catalog entry and never as a func reachable from Game. The pieces are
// named for the rule they bend, not for the card, so a later card that bends
// the same rule reuses them:
//
//   - BeginInGraveyard (this file): "You may begin the game with this card
//     in your graveyard. If you do, you lose N life." (Buried Ogre).
//   - AbilityCost.PlayerCounter (player_counter_cost.go): "+N" / "−N" paid
//     with counters on the activating player (Spark: Blood Poet).
//   - The aggressive combat (aggressive.go): "During your turn, there is an
//     additional combat phase after the first, and only creatures with
//     aggressive may attack during it."

// BeginInGraveyard is a card's "You may begin the game with this card in your
// graveyard. If you do, you lose N life." (Buried Ogre). Catalog data
// (CardDef.BeginInGraveyard).
//
// The card does not say "if it's in your opening hand" (the CR 103.6 shape
// the Leylines print), so the choice is about the deck: its owner is asked,
// for each such card of their deck, before the libraries are shuffled and
// the opening hands drawn, beside the drafted-deck exiles of
// draft_pregame.go, and the deal waits for the answers the same way. A card
// put there never reaches the library, so it is never in an opening hand and
// the hand is seven other cards. The question is private to its chooser:
// it names a card of a deck nobody else has seen.
type BeginInGraveyard struct {
	// LoseLife is the life its owner loses if they do. Zero loses none.
	LoseLife int
}

// beginInGraveyardThen is the answer to the question. An on-disk key: never
// renamed, never reused.
var beginInGraveyardThen ConfirmThen

func init() {
	beginInGraveyardThen = RegisterConfirmThen("confirm/begin-game-in-graveyard", beginInGraveyardAnswered)
}

// placeBeginInGraveyardLocked asks each player, once a game, about every card
// of their library whose catalog entry says it may begin the game in its
// owner's graveyard. Reports whether a question is waiting.
//
// Caller must hold g.mu (write).
func (g *Game) placeBeginInGraveyardLocked() bool {
	waiting := false
	for _, p := range g.Seats {
		if p == nil || p.Eliminated || p.BeginInGraveyardAsked {
			continue
		}
		p.BeginInGraveyardAsked = true
		if p.Library == nil {
			continue
		}
		for _, c := range p.Library.Cards {
			d := catalogDef(CatalogKey(c))
			if d == nil || d.BeginInGraveyard == nil {
				continue
			}
			q := "Begin the game with " + c.Name + " in your graveyard?"
			if n := d.BeginInGraveyard.LoseLife; n > 0 {
				q += " If you do, you lose " + lifeWord(n) + "."
			}
			id, err := g.QueueConfirmKeyedForEffect(ConfirmPrompt{
				Chooser:      p.ID,
				Source:       c.InstanceID,
				Question:     q,
				AcceptLabel:  "Begin the game with it in my graveyard",
				DeclineLabel: "Keep it in my deck",
			}, beginInGraveyardThen, nil)
			if err != nil {
				continue
			}
			if _, pc := g.findChoiceLocked(id); pc != nil {
				pc.private = true
			}
			waiting = true
		}
	}
	return waiting
}

// lifeWord is "1 life" / "N life".
func lifeWord(n int) string {
	return strconv.Itoa(n) + " life"
}

// beginInGraveyardAnswered puts the card into its owner's graveyard from
// their library and takes the life, then goes on with the deal. A decline,
// or a card no longer in the library, does nothing but go on.
func beginInGraveyardAnswered(g *Game, r ConfirmAnswer) error {
	if r.Accepted {
		if err := g.beginInGraveyardLocked(r.Chooser, r.Source); err != nil {
			return err
		}
	}
	g.dealIfAgendasChosenLocked()
	return nil
}

// beginInGraveyardLocked moves the card and takes the life.
//
// Caller must hold g.mu (write).
func (g *Game) beginInGraveyardLocked(player, cardID uuid.UUID) error {
	p := g.playerByIDLocked(player)
	if p == nil || p.Library == nil || p.Graveyard == nil || !p.Library.Contains(cardID) {
		return nil
	}
	c, err := p.Library.Remove(cardID)
	if err != nil {
		return nil
	}
	d := catalogDef(CatalogKey(c))
	c.ClearKnown()
	for _, s := range g.Seats {
		if s != nil {
			c.AddKnower(s.ID)
		}
	}
	p.Graveyard.PushTop(c)
	g.EmitEvent(Event{Kind: EventZoneMove, Actor: p.ID, CardID: cardID, OldZone: ZoneLibrary, NewZone: ZoneGraveyard})
	g.layerVersion.Add(1)
	if d != nil && d.BeginInGraveyard != nil && d.BeginInGraveyard.LoseLife > 0 {
		return g.ChangePlayerLifeForEffect(cardID, p.ID, -d.BeginInGraveyard.LoseLife)
	}
	return nil
}

// beginInGraveyardPromptsOpenLocked reports whether a question is still
// waiting.
func (g *Game) beginInGraveyardPromptsOpenLocked() bool {
	return g.openPromptKeyedLocked(beginInGraveyardThen.key)
}
