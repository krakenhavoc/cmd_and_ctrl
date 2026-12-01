package cardsfl

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Forbidden Ritual — Sorcery {2}{B}{B} (Visions, S82 OLD batch 791, #5631):
//
//	"Sacrifice a nontoken permanent. If you do, target opponent loses 2 life
//	 unless that player sacrifices a permanent of their choice or discards a
//	 card. You may repeat this process any number of times."
//
// One pass of the process is the caster's sacrifice (a mandatory pick among
// the nontoken permanents they control; with none, nothing happens and the
// spell is over), then the three-way punisher asked once of the targeted
// opponent (PunisherRepeat with AnyPermanent: lands may be given). The
// punisher's After asks the caster whether to repeat; a yes runs the pass
// again against the same target, so the loop ends the first time the
// caster declines or has no nontoken permanent left to sacrifice. Every
// step is a keyed prompt carrying the spell as data (its target), so the
// table waiting on any of them is a restore point. Each pass runs after the
// one before; a player knocked out mid-loop is asked nothing more (CR
// 800.4a), and the caster may still repeat the sacrifice with no legal
// opponent left (CR 609.3: the punisher then does only as much as it can).
//
// No simplification.
func init() {
	// Set here, not in the var: the offer reaches the punisher again.
	forbiddenRitualPunisher.After = forbiddenRitualOfferRepeat
	effects.RegisterPunisher(forbiddenRitualPunisher, "forbidden-ritual")
	effects.Register(effects.Spec{
		OracleID:     "4b5d9c76-8be8-4e25-b978-9750df3d8c15",
		Name:         "Forbidden Ritual",
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetPlayer("target opponent", effects.Opponent()),
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			return forbiddenRitualPass(ctx)
		},
	})
}

// forbiddenRitualPunisher is the printed punisher: 2 life a refusal, any
// permanent may be sacrificed, and the repeat offer after it.
var forbiddenRitualPunisher = effects.PunisherRepeat{Name: "Forbidden Ritual", Life: 2, AnyPermanent: true}

// forbiddenRitualSacrificeable is the caster's nontoken permanents that can
// be sacrificed (CR 101.2).
func forbiddenRitualSacrificeable(ctx *effects.Context) []uuid.UUID {
	var out []uuid.UUID
	for _, c := range ctx.Game.Battlefield.Cards {
		if c.Controller != ctx.Controller() || c.IsToken() || ctx.Game.CantBeSacrificedForEffect(c.InstanceID) {
			continue
		}
		out = append(out, c.InstanceID)
	}
	return out
}

// forbiddenRitualPass is one pass of the process: the sacrifice, then (in
// its tail) the punisher. With nothing to sacrifice, "if you do" fails and
// the loop is over.
func forbiddenRitualPass(ctx *effects.Context) error {
	candidates := forbiddenRitualSacrificeable(ctx)
	if len(candidates) == 0 {
		return nil
	}
	return effects.SacrificeChoice{
		Player:     ctx.Controller(),
		Candidates: candidates,
		Question:   "Forbidden Ritual — sacrifice a nontoken permanent",
		ThenTail:   ctx.ItemTail(forbiddenRitualSacrificed),
	}.Apply(ctx)
}

// forbiddenRitualSacrificed is "if you do, target opponent loses 2 life
// unless ...": the punisher of the target, or straight to the repeat offer
// when the opponent is no longer a legal target. An on-disk key.
var forbiddenRitualSacrificed = effects.CardTail("then/forbidden-ritual-sacrificed", func(ctx *effects.Context, _ game.TailOutcome) error {
	for _, t := range ctx.LegalTargets() {
		if t.Kind == game.TargetPlayer {
			return forbiddenRitualPunisher.OnTargetPlayer(ctx)
		}
	}
	return forbiddenRitualOfferRepeat(ctx)
})

// forbiddenRitualOfferRepeat is "you may repeat this process any number of
// times", asked only while a pass could still be made.
func forbiddenRitualOfferRepeat(ctx *effects.Context) error {
	if len(forbiddenRitualSacrificeable(ctx)) == 0 {
		return nil
	}
	return effects.MayChoice{
		Question:        "Forbidden Ritual — repeat this process?",
		YesLabel:        "Repeat",
		NoLabel:         "Stop",
		DeclineEndsLoop: true,
		Then:            forbiddenRitualRepeat,
	}.Apply(ctx)
}

// forbiddenRitualRepeat is the caster's answer: a yes is the next pass, run
// against the spell carried as data. Assigned in init because the pass
// reaches this variable again. An on-disk key.
var forbiddenRitualRepeat game.ConfirmThen

func init() {
	forbiddenRitualRepeat = effects.MayYes("confirm/forbidden-ritual-repeat", func(ctx *effects.Context, _ game.ConfirmAnswer) error {
		return forbiddenRitualPass(ctx)
	})
}
