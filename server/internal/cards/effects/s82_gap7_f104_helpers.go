package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap7_f104_helpers.go — shared pieces for GAP7 batch f104, the
// Historic Horizons seek cards (S82, #6479, seam S7-03).

// S82F104SeekGate is the Historic Horizons Gate cycle (Gate to Manorborn,
// Gate to Seatower, Gate of the Black Dragon, Gate to Tumbledown, Gate to
// the Citadel), one colour each:
//
//	"({T}: Add {C}.)
//	 This land enters the battlefield tapped.
//	 {3}{C}, {T}: Seek a nonland card. Activate only once."
//
// The mana ability is the basic land type's (CR 305.6), declared as the
// Triomes declare theirs. The tapped entry is the CR 614 self-replacement.
// "Activate only once" is the OnlyOnce bit (CR 602.5b), so it is once per
// object: a Gate that leaves and comes back may seek again (CR 400.7). The
// seek is effects.Seek: one nonland card of the library, at random, into
// the hand, and nothing at all when the library holds no nonland card.
func S82F104SeekGate(oracleID, name, color string) Spec {
	pip := "{" + color + "}"
	return Spec{
		OracleID:     oracleID,
		Name:         name,
		Completeness: CompletenessFull,
		Replacements: []game.ReplacementEffect{SelfEntersTapped()},
		ManaAbilities: []ManaAbility{{
			Cost:     ManaAbilityCost{Tap: true},
			Produced: pip,
			Label:    "Add " + pip,
		}},
		Activated: []ActivatedAbility{{
			Label:    "{3}" + pip + ", {T}: Seek a nonland card. Activate only once.",
			Purpose:  game.Purpose{Answers: game.AnswerValue, Tutors: 1},
			Cost:     Plus(ManaCost("{3}"+pip), TapCost()),
			OnlyOnce: true,
			Effect:   Do(Seek{N: 1, Match: SeekNonland}),
		}},
	}
}

// S82F104ModeTargetPlayerGainsLife is a modal bullet's "target player gains
// N life": the player the bullet targeted gains it, if that target is
// still a player as it resolves (Sune's Intervention).
func S82F104ModeTargetPlayerGainsLife(n int) Instruction {
	return func(ctx *Context) error {
		t, ok := ModeTarget(ctx, ctx.Occurrence())
		if !ok || t.Kind != game.TargetPlayer || t.ID == uuid.Nil {
			return nil
		}
		return GainLife{Player: t.ID, Amount: n}.Apply(ctx)
	}
}
