package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// tutor_cast.go is Config.PriceTutorCasts (#8457, ADR 0247 amendment 3):
// the cast of a tutor to hand reads what the bot's own library could give
// it.
//
// purposeValue priced every tutor's find at Hand × TutorWeight
// (1.20 × 1.50 = 1.80), less the card spent, so Demonic Tutor and
// Diabolic Tutor were +0.60 in every window, whatever was left to find.
// That is a cantrip's price with a small bonus: data109's seed 10910401
// (`mono-black-aristocrats`, Planechase) offered Diabolic Tutor on turns
// 5, 7 and 8 and lost it each time to a free planar die roll (+1.00) or
// Strip Mine at a Snarl (+0.84); across 24 games it was offered in 10
// main-phase windows and cast in none.
//
// A player casting a tutor knows their own deck, and ADR 0247's
// own-library model (own_library.go) is what that player knows: the
// decklist less the cards they can see elsewhere. The find is priced as
// the most expensive nonland card the model still expects in the library
// that the bot could cast next turn (its mana sources and one land
// drop): a card in hand (Weights.Hand) plus PermanentPerMana a mana, the
// mana-value floor ADR 0126 §3 gives a permanent. That puts a tutor for a
// 6-drop at +3.00, on the scale of the 4-mana permanents it competes with,
// and a tutor with only 2-drops left near its old price. The flat price
// stays its floor.
//
// Only a hand tutor (discard_tutor.go's handTutor: an instant or sorcery
// to hand or top that need not find a land), only the bot's own card, and
// only while the model is on (Config.DrawsReadOwnLibrary and a decklist
// told for this seat). Anything else keeps Hand × TutorWeight.
//
// On in DefaultConfig; off in BaselineConfig and
// `heuristic-without:PriceTutorCasts`.

// tutorFindPremium is what the own-library model adds to tutor self's
// flat find price: for each nonland card it finds, the best reachable
// card's price less Hand × TutorWeight, never below zero.
func (p *Policy) tutorFindPremium(st *state, ps purposeSet, self *protocol.CardView) float64 {
	if !p.cfg.PriceTutorCasts || st.ownLib == nil || self == nil || self.Owner != st.me || !handTutor(self) {
		return 0
	}
	finds := ps.tutors - ps.tutorsLandToHand
	if finds <= 0 {
		return 0
	}
	mv := st.ownLib.bestSpellMV(st.manaSources() + 1)
	if mv < 0 {
		return 0
	}
	find := st.w.Hand + st.w.PermanentPerMana*float64(mv)
	return float64(finds) * max(0, find-st.w.Hand*p.cfg.TutorWeight)
}

// bestSpellMV is the highest mana value, at most reach, of which the model
// expects at least half a nonland card in the library, or -1 when none.
func (m *ownLibrary) bestSpellMV(reach int) int {
	if m == nil {
		return -1
	}
	for i := min(reach, ownLibraryMaxMV); i >= 0; i-- {
		if m.spellsAt[i] >= 0.5 {
			return i
		}
	}
	return -1
}
