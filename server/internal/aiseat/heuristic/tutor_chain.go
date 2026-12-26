package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// tutor_chain.go is Config.TutorPicksSkipTutors (#8471): a tutor's pick
// to hand or top prices another instant or sorcery tutor below the best
// other card the same search could take.
//
// #8456 (discard_tutor.go) gave a tutor in hand a keep floor, the best
// keep price among the bot's other nonland hand cards, so a cleanup
// discard ranks it against the hand it could improve. tutorPickBase reads
// nonlandKeepValue, which reads that floor, so a tutor offered by another
// tutor's search was priced as the best card already in hand. Seed
// 1790003, turn 2 (bot179): Demonic Tutor took Diabolic Tutor at 5.29
// over Sheoldred, the Apocalypse at 4.72, with Gray Merchant in hand.
//
// A tutor fetched by a tutor becomes some other card of the library only
// after a second card's mana and a turn, so taking that card now is at
// least as good. Its price is capped at the best other take less one card
// in hand (Weights.Hand), the step that keeps it below every take it
// could have been. A creature tutor (Goblin Matron, Imperial Recruiter)
// keeps its body's price; handTutor leaves permanents out.
//
// On in DefaultConfig; off in BaselineConfig and
// `heuristic-without:TutorPicksSkipTutors`.

// tutorChainCap is the most tutor c, a candidate of tutor pick ch, may be
// worth, and whether a cap applies: the best tutorHandValue among ch's
// other options that are not tutors, less one card in hand.
func (st *state) tutorChainCap(cfg Config, ch *protocol.PendingChoiceView, c *protocol.CardView) (float64, bool) {
	if !cfg.TutorPicksSkipTutors || ch == nil || !handTutor(c) {
		return 0, false
	}
	best, found := 0.0, false
	for i := range ch.Options {
		o := &ch.Options[i]
		if o.InstanceID == c.InstanceID || handTutor(o) {
			continue
		}
		answers := 0
		v := st.tutorHandValue(cfg, ch, o, &answers)
		if !found || v > best {
			best, found = v, true
		}
	}
	if !found {
		return 0, false
	}
	return best - st.w.Hand, true
}
