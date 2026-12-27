package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Consuming Vapors — Sorcery {3}{B}:
//
//	"Target player sacrifices a creature of their choice. You gain life
//	 equal to that creature's toughness.
//	 Rebound (If you cast this spell from your hand, exile it as it
//	 resolves. At the beginning of your next upkeep, you may cast this
//	 card from exile without paying its mana cost.)"
//
// The life gain waits for the sacrifice (PlayerSacrificesThenKeyedForEffect)
// and reads the creature's toughness as it last existed on the
// battlefield (CR 608.2h), so an anthem or a counter on it counts. A
// player with no creature sacrifices nothing and you gain nothing.
//
// No simplification.
func init() {
	Register(Spec{
		OracleID:        "a10ce333-48d7-499b-9355-f381f2395497",
		Name:            "Consuming Vapors",
		Completeness:    CompletenessFull,
		PrintedKeywords: []string{game.KeywordRebound},
		Targets:         TargetPlayer("target player"),
		Purpose:         ForTargets(game.TargetPurpose{Slot: 0, Sacrifices: "creature"}),
		OnResolve: func(item *game.StackItem, ctx *Context) error {
			return EdictGainToughness(ctx, "Consuming Vapors")
		},
	})
}

// departedCreatureToughness is departedCreaturePower's twin: the
// toughness of the permanent object `cardID` most recently was, live
// or as it last existed this turn (CR 608.2h), clamped at zero.
//
// Caller holds g.mu in write mode.
func DepartedCreatureToughness(g *game.Game, cardID uuid.UUID) int {
	ref, ok := g.PermanentRefForEffect(cardID)
	if !ok {
		return 0
	}
	info, ok := g.PermanentForEffect(ref)
	if !ok || info.Toughness < 0 {
		return 0
	}
	return info.Toughness
}

// consumingVaporsGain is "you gain life equal to that creature's
// toughness", once the victim's creature has left the battlefield. The
// carry is the caster, then the victim.
var ConsumingVaporsGain = game.RegisterPromptRunThen("prompt-run/consuming-vapors-gain", func(g *game.Game, r game.RunDone) error {
	if len(r.Carry) < 2 {
		return nil
	}
	me, victim := r.Carry[0], r.Carry[1]
	ids := r.Sacrifices().By(victim)
	if len(ids) == 0 {
		return nil
	}
	toughness := DepartedCreatureToughness(g, ids[0])
	if toughness <= 0 {
		return nil
	}
	return GainLife{Player: me, Amount: toughness}.Apply(KeyedContext(g, me, r.Source))
})
