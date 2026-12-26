package cardsst

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Stormkeld Curator // Giant Secrets — Creature — Giant {4}{W}{W}, 6/6 //
// Instant — Adventure {X}{U}{U} (Alchemy: Eldraine, Arena; S82 GAP9 S9-23,
// batch h037, #6479):
//
//	"When Stormkeld Curator enters, you may put any number of Aura cards
//	 from your graveyard and/or hand onto the battlefield attached to it."
//	// "Conjure X random cards from Giant Secrets's spellbook into your
//	 hand."
//
// The creature: one pick over the Aura cards in its controller's hand and
// graveyard that could enchant it (CR 303.4), any number of them; the
// chosen cards that are still where they were and still able to enchant
// it enter the battlefield together attached to it (CR 303.4f's question
// is not asked: the effect names the host). Nothing happens if it has left
// the battlefield (CR 608.2b), and a card is not an Aura card that a
// token is.
//
// The Adventure: X different cards drawn at random from Giant Secrets's
// spellbook (s82/data/spellbooks_s9_23.json, Wizards' Alchemy: Eldraine
// gallery; Q3 (a)), on the keyed pick stream so a restore replays them,
// each conjured into the hand (S7-18's DrawFromSpellbook, the engine's
// reading of "N random cards from a spellbook", capped at the list's
// thirteen). The Adventure's exile and the creature cast from exile are
// the engine's (CR 715).
//
// No simplification.
func init() {
	const oracleID = "fa642294-f654-461a-834e-1d654365cb6c"
	effects.Register(effects.Spec{
		OracleID:     oracleID,
		Name:         "Stormkeld Curator",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Stormkeld Curator — you may put any number of Aura cards from your graveyard and/or hand onto the battlefield attached to it",
				stormkeldCuratorAsk),
		},
	})
	effects.Register(effects.Spec{
		OracleID:     oracleID + "#1",
		Name:         "Giant Secrets",
		Completeness: effects.CompletenessFull,
		XMatters:     true,
		Purpose:      game.Purpose{Answers: game.AnswerValue},
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			names := effects.DrawFromSpellbook(ctx, effects.CheckSpellbook("Giant Secrets"), ctx.X())
			if len(names) == 0 {
				return nil
			}
			_, err := ctx.Game.ConjureForEffect(game.ConjureSpec{
				Player: ctx.Controller(),
				Source: ctx.Source(),
				Names:  names,
				Zone:   game.ZoneHand,
			})
			return err
		},
	})
}

// stormkeldCuratorAsk offers the Aura cards in hand and graveyard.
func stormkeldCuratorAsk(g *game.Game, item *game.StackItem) error {
	host := item.SourceCardID
	if !effects.OnBattlefield(g, host) || effects.SourceIsNewObject(g, item) {
		return nil
	}
	p := g.PlayerByIDForEffect(item.Controller)
	if p == nil {
		return nil
	}
	var ids []uuid.UUID
	for _, zone := range [][]game.Card{p.Graveyard.Cards, p.Hand.Cards} {
		for _, c := range zone {
			if c.HasSubtype("Aura") && !c.IsToken() && effects.CanBeAttachedTo(g, item.Controller, c, host) {
				ids = append(ids, c.InstanceID)
			}
		}
	}
	if len(ids) == 0 {
		return nil
	}
	g.QueueChooseCardsForEffect(game.ChooseCardsPrompt{
		Chooser:     item.Controller,
		Source:      host,
		Question:    "Stormkeld Curator — put any number of Aura cards from your graveyard and/or hand onto the battlefield attached to it",
		Destination: game.ChooseOntoBattlefield, // #8329
		Cards:       ids,
		Min:         0,
		Max:         len(ids),
		ThenKey:     stormkeldCuratorPut,
		Carry:       []uuid.UUID{host},
	})
	return nil
}

// stormkeldCuratorPut puts the chosen Aura cards onto the battlefield
// together, attached to the Curator: those still in the hand or graveyard
// and still able to enchant it. An on-disk key.
var stormkeldCuratorPut = game.RegisterChooseCardsThen("choose-cards/stormkeld-curator-auras", func(g *game.Game, r game.CardsChosen) error {
	if len(r.Picked) == 0 || len(r.Carry) == 0 || !effects.OnBattlefield(g, r.Carry[0]) {
		return nil
	}
	p := g.PlayerByIDForEffect(r.Chooser)
	if p == nil {
		return nil
	}
	var entries []game.BatchEntry
	for _, id := range r.Picked {
		card, ok := g.LookupCardForEffect(id)
		if !ok || !effects.CanBeAttachedTo(g, r.Chooser, card, r.Carry[0]) {
			continue
		}
		switch {
		case p.Hand.Contains(id):
			entries = append(entries, game.BatchEntry{CardID: id, From: game.ZoneHand})
		case p.Graveyard.Contains(id):
			entries = append(entries, game.BatchEntry{CardID: id, From: game.ZoneGraveyard})
		}
	}
	if len(entries) == 0 {
		return nil
	}
	return g.PutOntoBattlefieldTogetherKeyedForEffect(entries,
		game.ZoneEntryOptions{Controller: r.Chooser, AttachedTo: game.TargetRef{Kind: game.TargetCard, ID: r.Carry[0]}},
		game.KeyedTail{})
})
