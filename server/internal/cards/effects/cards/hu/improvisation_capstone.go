package cardshu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Improvisation Capstone — Sorcery — Lesson {5}{R}{R}:
//
//	"Exile cards from the top of your library until you exile cards
//	 with total mana value 4 or greater. You may cast any number of
//	 spells from among them without paying their mana costs.
//	 Paradigm (Then exile this spell. After you first resolve a spell
//	 with this name, you may cast a copy of it from exile without
//	 paying its mana cost at the beginning of each of your first main
//	 phases.)"
//
// The body ships whole, in two halves.
//
// # The depth is a running total, not a count
//
// MillToZone{To: ZoneExile} with an Until predicate is exactly the
// printed sentence: Until ends the run after the first card it
// answers true for, so a closure that adds each card's mana value and
// asks "am I at 4 yet" stops on the card that carries the total over
// the line, and that card is exiled too. N is left at 0, which with
// Until set means "no limit but the library" — a library that cannot
// reach 4 exiles what it has, because "until" is satisfied by
// exhaustion, and nobody loses for it (only a draw from an empty
// library does, CR 104.3c).
//
// The IDs come back through the continuation rather than being
// guessed at from a pre-count of the library. That is the difference
// CR 400.7 cares about: a card a replacement sent somewhere else —
// a commander taking the command zone, "if a card would be put into
// exile, instead …" — never reached exile, so it is not one of the
// cards the second sentence is about, and it is not granted.
//
// THE RUNNING TOTAL GETS IT RIGHT TOO, since #1159, and the caveat
// this card shipped with (#1158) is gone. `Until` used to be answered
// in millPlanLocked against the cards that came OFF the library,
// before the CR 614 window had said where any of them went, so a
// diverted commander's mana value still counted toward the 4 and could
// end the run one card short. It is now answered in the routing loop
// against the cards that LANDED, which is the same list the second
// sentence reads — one rule, asked once. The plan is still the flat
// list of IDs the batch body can proceed around (#529), because the
// plan no longer carries the verdict.
//
// # The spells are cast as it resolves
//
// "You may cast any number of spells from among them" names no duration, so
// the casts are made while Improvisation Capstone resolves, or not at all
// (CR 608.2g, #9256). Each spell is offered through one prompt, whatever its
// own timing, until the caster stops. A card not cast then stays exiled and
// can't be cast later. A land among them is stranded: playing a land is not
// casting (CR 305.1, 116.2a).
//
// This card first shipped with a permission that lasted while the cards stayed
// exiled, which is stronger than printed. A game saved with one keeps it.
//
// # Paradigm
//
// The printed keyword, and the engine does the rest (game/paradigm.go,
// #1866): the spell exiles itself as it resolves, and the first time
// you resolve one, each of your precombat main phases for the rest of
// the game offers you a free cast of a copy of it.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "fd4f0315-567a-4cc5-bc7e-88a9d2cee910",
		Name:            "Improvisation Capstone",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{game.KeywordParadigm},
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			controller := item.Controller
			return effects.MillToZone{
				Player:   controller,
				To:       game.ZoneExile,
				Until:    effects.UntilTotalManaValueOf(improvisationCapstoneThreshold),
				ThenTail: ctx.ItemTail(improvisationCapstoneMilled),
			}.Apply(ctx)
		},
	})
}

// improvisationCapstoneThreshold is the printed "total mana value 4
// or greater".
const improvisationCapstoneThreshold = 4

// improvisationCapstoneMilled is the clause after the mill (#4253 slice 9):
// the casts, over the cards that actually reached exile.
var improvisationCapstoneMilled = effects.CardTail("improvisation-capstone/after-mill", func(ctx *effects.Context, o game.TailOutcome) error {
	effects.GrantFreeCasts(ctx.Game, ctx.Controller(), ctx.Source(), "Improvisation Capstone",
		game.TimingFlash, game.LapseStaysInExile, o.IDs)
	return nil
})
