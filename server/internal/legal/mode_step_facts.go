package legal

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

// mode_step_facts.go is bot281's half in this package: what each chosen
// bullet of a modal cast declares it does to its pick, told to the
// seat's target order (TargetCandidate.Helps and Damage).
//
// A modal cast's offers are capped (MaxExpansionPerSource) and built
// from each clause's first candidates in the seat's order, about two
// per selection of bullets. A bot orders players by threat and puts
// them ahead of permanents, and the order is told nothing about the
// bullet, so:
//
//   - every "Target player creates a Treasure token" of Prismari
//     Command went to an opponent (the bot gave a seat a Treasure with
//     its artifact kill), and so did its loot;
//   - every "deals 2 damage to any target" of Prismari and Kolaghan's
//     Command was offered at a player's face, never at the 1/1s and
//     2/2s it would kill.
//
// The catalog declares both on the bullet's purpose (TargetPurpose
// Tokens, Draws, Damage), seldom as Beneficial on the clause. Nothing
// here changes which moves are legal, only which of them survive the
// cap; the policy decides what to do with the facts.

// modeStepFacts is what one announced step's bullet declares it does to
// its pick.
type modeStepFacts struct {
	// helps: it only gives the player it picks something.
	helps bool
	// damage: the fixed damage it deals to its pick.
	damage int
}

// modeStepFactsOf lists the facts per announced step. Nil when no step
// declares any, or the cast is not modal.
func modeStepFactsOf(ms *game.ModeSpec, steps []game.AnnouncedClause) []modeStepFacts {
	if ms == nil {
		return nil
	}
	var out []modeStepFacts
	for i, st := range steps {
		if st.Option < 0 || st.Option >= len(ms.Options) {
			continue
		}
		for _, tp := range ms.Options[st.Option].Purpose.Targets.List() {
			if tp.Slot != st.Slot {
				continue
			}
			f := modeStepFacts{helps: onlyGivesPlayer(tp)}
			if !tp.DamageIsX {
				f.damage = max(tp.Damage, 0)
			}
			if f == (modeStepFacts{}) {
				continue
			}
			if out == nil {
				out = make([]modeStepFacts, len(steps))
			}
			out[i] = f
		}
	}
	return out
}

// onlyGivesPlayer reports whether a target entry gives its player
// something and takes nothing: tokens, cards drawn at least as many as
// discarded, life gained, untapped basics or extra turns, with no life
// lost and nothing else said about the target.
func onlyGivesPlayer(tp game.TargetPurpose) bool {
	gives := tp.Tokens > 0 || tp.Draws > 0 || tp.DrawsIsX || tp.LifeGain > 0 || tp.LifeGainPerX > 0 ||
		tp.LifeGainPerCreature > 0 || tp.UntapsBasics || tp.ExtraTurns > 0
	if !gives || tp.LifeLoss != 0 || tp.LifeLossPerControlled != "" || tp.Discards > tp.Draws {
		return false
	}
	if tp.Discards > 0 && tp.DrawsIsX {
		return false
	}
	rest := tp
	rest.Slot, rest.Tokens, rest.Draws, rest.DrawsIsX, rest.Discards = 0, 0, 0, false, 0
	rest.LifeGain, rest.LifeGainPerX, rest.LifeGainPerCreature, rest.UntapsBasics, rest.ExtraTurns = 0, 0, 0, false, 0
	return rest.IsZero()
}
