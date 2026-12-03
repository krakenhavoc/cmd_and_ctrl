package cardsn

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Nashi, Illusion Gadgeteer — Legendary Creature — Rat Rogue
// {1}{B}{G}{U}, 4/4 (Alchemy: Outlaws of
// Thunder Junction; S82 GAP7 batch f186, #6479):
//
//	"Menace, Ward {2}
//	 When Nashi enters, secretly choose a card in your graveyard and conjure
//	 a duplicate of it into your hand. If the duplicate isn't a land card,
//	 it perpetually gains flash."
//
// The choice is a prompt only its chooser sees (the graveyard is open, but
// which card was picked is not told to the table). The duplicate (S7-13)
// is the chosen card's printed card and perpetual changes, in the
// controller's hand; "isn't a land card" is read on the duplicate itself,
// and then it perpetually gains flash (S7-04).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "acbdac9b-55b5-455d-858d-3b329f52aa09",
		Name:            "Nashi, Illusion Gadgeteer",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"menace"},
		Triggered: []game.TriggeredAbility{
			effects.Ward(effects.WardMana("{2}"), "Nashi, Illusion Gadgeteer — ward {2}"),
			effects.WhenThisEnters("Nashi, Illusion Gadgeteer — secretly choose a card in your graveyard and conjure a duplicate of it into your hand", nashiEnters),
		},
	})
}

// nashiFlash is "If the duplicate isn't a land card, it perpetually gains
// flash", told the duplicate once it has landed in the hand. An on-disk key.
var nashiFlash = game.RegisterTail("s82-gap7-f186/nashi-flash", func(g *game.Game, o game.TailOutcome) error {
	for _, id := range o.IDs {
		c, ok := g.LookupCardForEffect(id)
		if !ok || c.IsLand() {
			continue
		}
		if err := g.GainKeywordPerpetuallyForEffect(id, "flash"); err != nil {
			return err
		}
	}
	return nil
})

// nashiChosen is the secret pick: conjure the duplicate. An on-disk key.
var nashiChosen = game.RegisterChooseCardsThen("choose-cards/s82-gap7-f186-nashi", func(g *game.Game, r game.CardsChosen) error {
	if len(r.Picked) == 0 {
		return nil
	}
	_, err := g.ConjureDuplicateForEffect(game.ConjureSpec{
		Player: r.Chooser, Source: r.Source, Zone: game.ZoneHand,
		Then: game.KeyedTail{Ref: nashiFlash, Player: r.Chooser, Source: r.Source},
	}, r.Picked[0])
	return err
})

func nashiEnters(g *game.Game, item *game.StackItem) error {
	var ids []uuid.UUID
	if p := g.PlayerByIDForEffect(item.Controller); p != nil && p.Graveyard != nil {
		for _, c := range p.Graveyard.Cards {
			ids = append(ids, c.InstanceID)
		}
	}
	if len(ids) == 0 {
		return nil
	}
	g.QueueChooseCardsForEffect(game.ChooseCardsPrompt{
		Chooser:    item.Controller,
		FromPlayer: item.Controller,
		Source:     item.SourceCardID,
		Question:   "Nashi, Illusion Gadgeteer — secretly choose a card in your graveyard",
		Cards:      ids,
		Min:        1,
		Max:        1,
		ThenKey:    nashiChosen,
		LiveZone:   game.ZoneGraveyard,
	})
	return nil
}
