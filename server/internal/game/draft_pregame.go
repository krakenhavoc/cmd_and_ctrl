package game

import (
	"slices"
	"strings"

	"github.com/google/uuid"
)

// "Before you shuffle your deck to start the game, you may reveal this
// card from your deck and exile [a card] you drafted that isn't in your
// deck." (Arcane Savant, Caller of the Untamed, Volatile Chimera; #6102,
// ADR 0227 as amended, §11.)
//
// A drafted deck's cards it does not play are its sideboard (CR 100.4b,
// ADR 0222), so "a card you drafted that isn't in your deck" is a card of
// the sideboard of a player with a draft record. The question is asked as
// the deal begins, before the libraries are shuffled, beside the hidden
// agenda names, and the deal waits for it the same way. A player with no
// draft record drafted nothing and is not asked.

// DraftPregameExile is a card's "before you shuffle your deck" exile, as
// its catalog entry declares it.
type DraftPregameExile struct {
	// Creature, InstantOrSorcery: what may be exiled.
	Creature, InstantOrSorcery bool
	// AtLeast is "three or more" (Volatile Chimera); 0 is "a card" (one).
	AtLeast int
}

// DraftExile links a card a player exiled before the game to the name of
// the card that exiled it: "a card you exiled with cards named X".
type DraftExile struct {
	Card string    `json:"card"`
	ID   uuid.UUID `json:"id"`
}

// The continuations of the pregame pick: one card, or none or three or
// more. On-disk keys.
var (
	draftPregameExiled      ChooseCardsThen
	draftPregameExiledThree ChooseCardsThen
)

func init() {
	draftPregameExiled = RegisterChooseCardsThen("choose-cards/draft-pregame-exile", draftPregameExiledFn)
	draftPregameExiledThree = RegisterChooseCardsThenRule("choose-cards/draft-pregame-exile-three",
		func(picked []Card) bool { return len(picked) == 0 || len(picked) >= 3 }, draftPregameExiledFn)
}

// pregameFits reports whether a sideboard card may be exiled.
func (x DraftPregameExile) fits(c Card) bool {
	if IsConspiracy(c) {
		return false
	}
	front, _, _ := strings.Cut(c.TypeLine, "//")
	types, _, _ := strings.Cut(front, "—")
	words := strings.Fields(types)
	if x.Creature && slices.Contains(words, "Creature") {
		return true
	}
	return x.InstantOrSorcery && (slices.Contains(words, "Instant") || slices.Contains(words, "Sorcery"))
}

// placeDraftExilesLocked asks each drafted player, once a game, for every
// card of its library that may exile drafted cards before the shuffle.
// It reports whether a question is waiting.
//
// Caller must hold g.mu (write).
func (g *Game) placeDraftExilesLocked() bool {
	waiting := false
	for _, p := range g.Seats {
		if p == nil || p.Eliminated || p.Draft == nil || p.Draft.PregameAsked {
			continue
		}
		p.Draft.PregameAsked = true
		if p.Library == nil || p.Sideboard == nil {
			continue
		}
		for _, c := range p.Library.Cards {
			d := catalogDef(CatalogKey(c))
			if d == nil || d.DraftPregameExile == nil {
				continue
			}
			x := *d.DraftPregameExile
			var cands []uuid.UUID
			for _, s := range p.Sideboard.Cards {
				if x.fits(s) {
					cands = append(cands, s.InstanceID)
				}
			}
			if len(cands) < max(1, x.AtLeast) {
				continue
			}
			prompt := ChooseCardsPrompt{
				Chooser: p.ID, Source: c.InstanceID, Cards: cands, Min: 0, Max: 1,
				ThenKey: draftPregameExiled, CarryWord: c.Name,
				Question: c.Name + ": before you shuffle, you may reveal it and exile a card you drafted that isn't in your deck",
			}
			if x.AtLeast > 0 {
				prompt.Max, prompt.ThenKey = len(cands), draftPregameExiledThree
				prompt.Question = c.Name + ": before you shuffle, you may reveal it and exile " +
					"three or more creature cards you drafted that aren't in your deck"
			}
			g.QueueChooseCardsForEffect(prompt)
			waiting = true
		}
	}
	return waiting
}

// draftPregameExiledFn exiles the picked sideboard cards, links them to
// the name of the card that exiled them, and goes on with the deal.
func draftPregameExiledFn(g *Game, r CardsChosen) error {
	p := g.playerByIDLocked(r.Chooser)
	if p != nil && p.Draft != nil && p.Sideboard != nil && len(r.Picked) > 0 {
		// "You may reveal this card from your deck."
		g.EmitEvent(Event{Kind: EventRevealCards, Actor: p.ID, CardID: r.Source,
			Label: r.Word + " — revealed before the game to exile drafted cards", OldZone: ZoneLibrary})
		var all []uuid.UUID
		for _, s := range g.Seats {
			if s != nil {
				all = append(all, s.ID)
			}
		}
		for _, id := range r.Picked {
			c, err := p.Sideboard.Remove(id)
			if err != nil {
				continue
			}
			c.IsSideboard = false
			c.Owner, c.Controller = p.ID, p.ID
			c.ClearKnown()
			c.AddKnowersAll(all)
			g.Exile.PushTop(c)
			p.Draft.Exiled = append(p.Draft.Exiled, DraftExile{Card: r.Word, ID: id})
			g.EmitEvent(Event{Kind: EventZoneMove, Actor: p.ID, CardID: id, OldZone: ZoneOutside, NewZone: ZoneExile})
		}
		g.layerVersion.Add(1)
	}
	g.dealIfAgendasChosenLocked()
	return nil
}

// draftExilePromptsOpenLocked reports whether a pregame exile question is
// still waiting.
func (g *Game) draftExilePromptsOpenLocked() bool {
	for _, c := range g.PendingChoices {
		if c != nil && c.Kind == PendingChoiceChooseCards &&
			(c.PickThen == draftPregameExiled.key || c.PickThen == draftPregameExiledThree.key) {
			return true
		}
	}
	return false
}

// DraftExiledWith is the cards `player` exiled before the game with cards
// named `card` that are still in exile, in the order exiled. Caller must
// hold g.mu.
func (g *Game) DraftExiledWith(player uuid.UUID, card string) []uuid.UUID {
	rec := g.DraftRecordOf(player)
	if rec == nil {
		return nil
	}
	var out []uuid.UUID
	for _, x := range rec.Exiled {
		if x.Card == card && g.Exile.Contains(x.ID) {
			out = append(out, x.ID)
		}
	}
	return out
}
