package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// discard_tutor.go is Config.DiscardKeepsTutors (#8456): a tutor in hand
// is kept like the card it would find.
//
// An instant or a sorcery is kept at DiscardSpellPerMana a mana
// (card_choices.go's spellKeepValue), which is right for a burn spell and
// wrong for a tutor: Demonic Tutor's {1}{B} kept it at 2.00, below every
// creature in the hand. data109's seed 10910101 turn 8
// (`mono-black-aristocrats`, nine cards and seven the maximum) pitched
// Demonic Tutor and Go for the Throat (−4.50) over Morbid Opportunist,
// Exquisite Blood and Burnished Hart, while the hand still held Plague
// Belcher and the commander Syr Konrad.
//
// A tutor to hand becomes whatever card of the library the bot wants
// most when it resolves. The bot can't price a library it can't see, but
// the best spell it holds is a fair lower bound for what that is: so a
// hand tutor keeps at least the highest keep price of the bot's other
// nonland cards in hand (each priced against the hand as it stands, so
// with CleanupPricesKeptHand it is the hand the discard keeps). Another
// tutor is left out of that maximum, so two tutors don't price each
// other, and the floor is cut by the tutor's own distance from castable,
// as spellKeepValue cuts every spell.
//
// Only an instant or a sorcery that declares Tutors and puts none onto
// the battlefield and none that can only be a land (Demonic, Diabolic,
// Vampiric, Grim Tutor). A creature tutor keeps its body's price, and a
// land search is a land drop, priced by the land paths.
//
// On in DefaultConfig; off in BaselineConfig and
// `heuristic-without:DiscardKeepsTutors`.

// handTutor reports whether c is an instant or sorcery in hand that
// searches out a card to hand or the top of the library that need not be
// a land.
func handTutor(c *protocol.CardView) bool {
	if c == nil || c.Purpose == nil || isLand(c) || isCreature(c) || isPermanentSpell(c) {
		return false
	}
	p := c.Purpose
	return p.Tutors > 0 && p.TutorsOntoBattlefield == 0 && p.Tutors > p.TutorsLandToHand
}

// tutorKeep is the keep floor of hand tutor c: the best keep price among
// the bot's other nonland, non-tutor hand cards. spellKeepValue then cuts
// it by c's own distance from castable. Zero when c isn't a hand tutor or
// the switch is off.
func (st *state) tutorKeep(cfg Config, c *protocol.CardView) float64 {
	if !cfg.DiscardKeepsTutors || !handTutor(c) {
		return 0
	}
	best := 0.0
	hand := st.seatHand()
	for i := range hand {
		o := &hand[i]
		if o.InstanceID == c.InstanceID || isLand(o) || handTutor(o) {
			continue
		}
		best = max(best, st.handKeepValue(cfg, o))
	}
	return best
}
