package game

import (
	"github.com/google/uuid"
)

// rhystic_mana.go — S82 (#5458), ADR 0150's amendment of 2026-11-30:
// a mana ability with an "unless any player pays" offer, Rhystic Cave's
//
//	"{T}: Choose a color. Add one mana of that color unless any player
//	 pays {1}. Activate only as an instant."
//
// THE RULES.
//
//   - CR 605.1a: it is a mana ability (no target, could add mana).
//   - CR 605.3a would let it be activated in the middle of paying a cost;
//     "Activate only as an instant" takes that away (CR 602.5e, CR 117.1a:
//     only when its controller could cast an instant). The 2004 ruling:
//     "it can't be activated during the casting of a spell or when paying
//     costs."
//   - CR 605.3b: it resolves immediately, off the stack. Its resolution
//     still asks every player, in APNAP order from the active player
//     (CR 101.4), whether they pay {1} (CR 118.12: "unless any player
//     pays"), as every member of the any-player family does.
//
// THE SHAPE. ManaAbilityShape.UnlessAnyPlayerPays names the payment. The
// activation pays its own cost as usual, then:
//
//  1. the colour: named up front with the activation (params.Colors), or
//     asked with a keyed choose_color prompt (rhysticManaColorTail);
//  2. the offer: QueueAnyPlayerPaysKeyedForEffect with a consequence key
//     per colour (rhystic-mana/add-<colour name>), carrying the source;
//  3. when every player has declined, the mana is produced through the one
//     production body (CR 106.12b's replacement window), the triggered
//     mana abilities fire for a tapped source (CR 605.1b), and the
//     ability is announced as resolved. A payer ends it with nothing
//     added.
//
// Only an activation made while its controller holds priority can reach
// here (the row's OnlyAsAnInstant condition), so the offer never pauses a
// cast or a payment, and the auto-tapper never plans the row
// (autoTapAcceptsBesidesManaCost). The offer's prompts are data, so a
// table waiting on one is a restore point.

// startUnlessAnyPlayerPaysManaLocked settles the colour and makes the
// offer for one activation, which it always takes over: a row with no
// colour to offer adds nothing.
//
// Caller must hold g.mu (write).
func (g *Game) startUnlessAnyPlayerPaysManaLocked(playerID, cardID uuid.UUID, ab ManaAbilityShape, slots []ProducedManaEntry, upfront []string) {
	var options []string
	for _, s := range slots {
		for _, c := range s.Options {
			if isFiveColor(c) && !containsColor(options, c) {
				options = append(options, c)
			}
		}
	}
	if len(options) == 0 {
		return
	}
	if len(upfront) > 0 && containsColor(options, upfront[0]) {
		g.offerRhysticManaLocked(playerID, cardID, ab.UnlessAnyPlayerPays, upfront[0])
		return
	}
	if len(options) == 1 {
		g.offerRhysticManaLocked(playerID, cardID, ab.UnlessAnyPlayerPays, options[0])
		return
	}
	g.QueueColorChoiceThenForEffect(ColorPrompt{
		Chooser:  playerID,
		Source:   cardID,
		Question: ab.Label + " — choose a color",
		Options:  options,
		Purpose:  ColorForMana,
		ThenTail: KeyedTail{Ref: rhysticManaColorTail, Player: playerID, Source: cardID, Words: []string{ab.UnlessAnyPlayerPays}},
	})
}

// rhysticManaColorTail receives the colour (the tail's Word, written by
// the answer) and makes the offer; the payment rides the tail's Words.
var rhysticManaColorTail = RegisterTail("rhystic-mana/color", func(g *Game, o TailOutcome) error {
	if !isFiveColor(o.Tail.Word) || len(o.Tail.Words) != 1 {
		return nil
	}
	g.offerRhysticManaLocked(o.Tail.Player, o.Tail.Source, o.Tail.Words[0], o.Tail.Word)
	return nil
})

// rhysticManaThens is the consequence key per colour: "if no one pays,
// add one mana of <colour>". On-disk identities.
var rhysticManaThens = map[string]AnyPlayerThen{
	"W": registerRhysticMana("W"),
	"U": registerRhysticMana("U"),
	"B": registerRhysticMana("B"),
	"R": registerRhysticMana("R"),
	"G": registerRhysticMana("G"),
}

func registerRhysticMana(color string) AnyPlayerThen {
	return RegisterAnyPlayerPays("rhystic-mana/add-"+map[string]string{
		"W": "white", "U": "blue", "B": "black", "R": "red", "G": "green",
	}[color], nil, func(g *Game, r AnyPlayerAnswer) error {
		g.addRhysticManaLocked(r.Controller, r.Source, color)
		return nil
	}, nil)
}

// offerRhysticManaLocked makes the offer for `color`.
//
// Caller must hold g.mu (write).
func (g *Game) offerRhysticManaLocked(playerID, cardID uuid.UUID, cost, color string) {
	then, ok := rhysticManaThens[color]
	if !ok {
		return
	}
	name := "this ability"
	if c, found := g.LookupCardForEffect(cardID); found && c.Name != "" {
		name = c.Name
	}
	if err := g.QueueAnyPlayerPaysKeyedForEffect(AnyPlayerPaysKeyed{
		Source:       cardID,
		Controller:   playerID,
		Cost:         cost,
		AcceptLabel:  "Pay " + cost,
		DeclineLabel: "Don't pay",
		Question:     name + " — pay " + cost + " so its controller doesn't add {" + color + "}?",
		Then:         then,
	}); err != nil {
		g.EmitEvent(Event{Kind: EventEffectError, Actor: playerID, Source: cardID, ErrorMsg: err.Error()})
	}
}

// addRhysticManaLocked is the "if no one does" branch: one mana of
// `color` for the activator, through the production window, with the
// triggered mana abilities of a source tapped for mana.
//
// Caller must hold g.mu (write).
func (g *Game) addRhysticManaLocked(playerID, cardID uuid.UUID, color string) {
	p := g.playerByIDLocked(playerID)
	if p == nil || p.Eliminated {
		return
	}
	colors := g.produceManaLocked(p, cardID, []string{color}, nil, nil, g.manaSourceKindsLocked(cardID), true, nil)
	label := ""
	if c, found := g.LookupCardForEffect(cardID); found {
		label = c.Name
	}
	g.emitManaAbilityResolvedLocked(playerID, cardID, label, len(colors), true)
	if len(colors) == 0 {
		return
	}
	if card := g.findCardByIDLocked(cardID); card != nil {
		g.fireManaTriggersLocked(ManaProduced{Source: *card, Controller: playerID, Colors: colors}, nil, nil)
	}
	g.runStateChecksLocked()
}
