package cardsb

import (
	"fmt"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Backdraft — Instant {1}{R} (Legends, #5639):
//
//	"Choose a player who cast one or more sorcery spells this turn.
//	 Backdraft deals damage to that player equal to half the damage dealt
//	 by one of those sorcery spells this turn, rounded down."
//
// Nothing is targeted (CR 115.1): both choices are made on resolution by
// Backdraft's controller. The players are those with a cast sorcery spell
// this turn (game.SorceriesCastThisTurnForEffect, a copy was never cast, CR
// 707.10); the spell is one of that player's. The damage the spell dealt is
// read off the turn's noncombat damage record, which keeps each event's
// source and amount as it was dealt (CR 608.2h), so prevented damage is not
// counted. Half of it rounds down (CR 107.1a); a spell that dealt no damage
// (or one) makes zero, and zero damage is not dealt. With only one sorcery
// no question is asked about the spell, and no player is asked when nobody
// cast one.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "80734bb0-5032-4355-9304-49f4a4557aba",
		Name:         "Backdraft",
		Purpose:      game.Purpose{Answers: game.AnswerRemove},
		Completeness: effects.CompletenessFull,
		OnResolve:    backdraftResolve,
	})
}

func backdraftResolve(item *game.StackItem, ctx *effects.Context) error {
	g := ctx.Game
	var among []uuid.UUID
	for _, p := range g.Seats {
		if p == nil || p.Eliminated {
			continue
		}
		if len(g.SorceriesCastThisTurnForEffect(p.ID)) > 0 {
			among = append(among, p.ID)
		}
	}
	g.QueueChoosePlayerForEffect(game.ChoosePlayerPrompt{
		Chooser:  item.Controller,
		Among:    among,
		Source:   item.SourceCardID,
		Question: "Backdraft — choose a player who cast one or more sorcery spells this turn",
		ThenKey:  backdraftPlayerChosen,
	})
	return nil
}

// backdraftPlayerChosen asks which of that player's sorceries when there is
// more than one. An on-disk key.
var backdraftPlayerChosen = game.RegisterOptionPickThen("option-pick/backdraft-player", func(g *game.Game, r game.OptionPicked) error {
	if r.Option == nil || r.Option.Player == uuid.Nil {
		return nil
	}
	player := r.Option.Player
	spells := g.SorceriesCastThisTurnForEffect(player)
	switch len(spells) {
	case 0:
		return nil
	case 1:
		return backdraftDeal(g, r.Source, player, spells[0])
	}
	options := make([]game.ChoiceOption, 0, len(spells))
	for _, s := range spells {
		name := "a sorcery"
		if c, ok := g.LookupCardForEffect(s); ok {
			name = c.Name
		}
		options = append(options, game.ChoiceOption{
			Label: fmt.Sprintf("%s — %d damage dealt", name, g.NoncombatDamageDealtBySourceThisTurnForEffect(s)),
			Cards: []uuid.UUID{s},
		})
	}
	g.QueueOptionPickForEffect(game.OptionPickPrompt{
		Chooser:  r.Chooser,
		Source:   r.Source,
		Question: "Backdraft — choose one of those sorcery spells",
		Options:  options,
		ThenKey:  backdraftSpellChosen,
		Carry:    []uuid.UUID{player},
	})
	return nil
})

// backdraftSpellChosen deals the half. An on-disk key.
var backdraftSpellChosen = game.RegisterOptionPickThen("option-pick/backdraft-spell", func(g *game.Game, r game.OptionPicked) error {
	if r.Option == nil || len(r.Option.Cards) != 1 || len(r.Carry) == 0 {
		return nil
	}
	return backdraftDeal(g, r.Source, r.Carry[0], r.Option.Cards[0])
})

// backdraftDeal deals half (rounded down) of what `spell` dealt to `player`.
func backdraftDeal(g *game.Game, source, player, spell uuid.UUID) error {
	half := g.NoncombatDamageDealtBySourceThisTurnForEffect(spell) / 2
	if half <= 0 {
		return nil
	}
	return g.DealDamageToPlayerForEffect(source, player, half)
}
