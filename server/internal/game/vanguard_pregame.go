package game

import "github.com/google/uuid"

// vanguard_pregame.go — a vanguard's start-of-game choice (S82 GAP7 batch f231,
// ADR 0232's "what this does not decide", #6479).
//
//	103.1  At the start of a game, the players determine which player will
//	       choose who goes first. …
//	902.7  Any abilities of a face-up vanguard card in the command zone
//	       function from that zone. …
//
// Seshiro the Anointed Avatar's "At the beginning of the game, choose a creature
// type." is made before the opening hands are drawn, as a conspiracy's start-of-
// game choices are (conspiracy_pregame.go): the vanguard is already in the command
// zone (CR 902.3), the deal waits for the answer, and the type is the vanguard's
// own Card.NamedTribe, which its static abilities read. It is declared on the
// card's catalog entry as data (ConspiracyPregame.ChooseCreatureType). A restart
// or a match's next game deals afresh and asks again.

// vanguardPregameOf is c's start-of-game rules when c is a vanguard whose catalog
// entry declares any, nil otherwise.
func vanguardPregameOf(c Card) *ConspiracyPregame {
	if !IsVanguard(c) {
		return nil
	}
	if d := catalogDef(CatalogKey(c)); d != nil {
		return d.Pregame
	}
	return nil
}

// vanguardTypeChosen stores a vanguard's chosen creature type on it (the tail's
// Source) and lets the waiting deal go on. A prompt dropped unanswered (its owner
// left) stores nothing. An on-disk key.
var vanguardTypeChosen TailRef

func init() {
	vanguardTypeChosen = RegisterTail("vanguard/pre-deal-creature-type", vanguardTypeAnswered)
}

func vanguardTypeAnswered(g *Game, o TailOutcome) error {
	if o.Tail.Word != "" {
		if c, _ := g.emblemByIDLocked(o.Tail.Source); c != nil && IsVanguard(*c) {
			c.NamedTribe = o.Tail.Word
			g.layerVersion.Add(1)
		}
	}
	g.dealIfAgendasChosenLocked()
	return nil
}

// askVanguardStartChoicesLocked asks the owner of each vanguard that makes a
// start-of-game creature-type choice and has not made it, and reports whether any
// prompt was queued. A prompt already open for a vanguard is not asked twice.
//
// Caller must hold g.mu (write).
func (g *Game) askVanguardStartChoicesLocked() bool {
	asked := false
	for _, p := range g.Seats {
		if p == nil || p.Eliminated || p.Emblems == nil {
			continue
		}
		for _, c := range p.Emblems.Cards {
			pg := vanguardPregameOf(c)
			if pg == nil || !pg.ChooseCreatureType || c.NamedTribe != "" {
				continue
			}
			if g.vanguardTypePromptOpenLocked(c.InstanceID) {
				asked = true
				continue
			}
			g.QueueCreatureTypeChoiceThenForEffect(CreatureTypePrompt{
				Chooser:  c.Owner,
				Source:   c.InstanceID,
				Question: c.Name + ": at the beginning of the game, choose a creature type",
				ThenTail: KeyedTail{Ref: vanguardTypeChosen, Player: c.Owner, Source: c.InstanceID},
			})
			asked = true
		}
	}
	return asked
}

// vanguardTypePromptOpenLocked reports whether the creature-type prompt for the
// vanguard `id` is still waiting for its answer.
func (g *Game) vanguardTypePromptOpenLocked(id uuid.UUID) bool {
	for _, c := range g.PendingChoices {
		if c != nil && c.Kind == PendingChoiceCreatureType && c.nameThen.Ref.key == vanguardTypeChosen.key && c.Source == id {
			return true
		}
	}
	return false
}

// vanguardTypePromptsOpenLocked reports whether any vanguard's creature-type
// prompt is still waiting for its answer: the deal waits for them all
// (dealWaitsLocked). The keyed tail is read, which a restore keeps.
func (g *Game) vanguardTypePromptsOpenLocked() bool {
	for _, c := range g.PendingChoices {
		if c != nil && c.Kind == PendingChoiceCreatureType && c.nameThen.Ref.key == vanguardTypeChosen.key {
			return true
		}
	}
	return false
}

// createVanguardStartingTokensLocked creates, for each seat in turn order
// from the starting seat, the tokens its vanguard says it begins the game
// with (ConspiracyPregame.BeginWithTokens). Called once, as the mulligan
// window closes and the game begins (mulligan_order.go).
//
// Caller must hold g.mu (write).
func (g *Game) createVanguardStartingTokensLocked() error {
	n := len(g.Seats)
	for k := 0; k < n; k++ {
		p := g.Seats[(g.StartingSeat+k)%n]
		if p == nil || p.Eliminated {
			continue
		}
		v := vanguardOf(p)
		if v == nil {
			continue
		}
		pre := vanguardPregameOf(*v)
		if pre == nil {
			continue
		}
		for _, tmpl := range pre.BeginWithTokens {
			made, err := g.CreateTokensForEffect(p.ID, tmpl, 1, TokenEntryOptions{})
			if err != nil {
				return err
			}
			// CR 302.6: there before the first turn began, so its
			// controller has controlled it since their most recent turn
			// began; the first turn does not clear the marker
			// (restartTailEntered's reason).
			for _, id := range made {
				if z, pos := g.locateCardLocked(id); z != nil && z.Kind == ZoneBattlefield && pos >= 0 {
					z.Cards[pos].SummonedThisTurn = false
				}
			}
		}
	}
	return nil
}
