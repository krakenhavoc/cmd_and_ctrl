package heuristic

// keep_sorcery.go is #8227's Config.KeepSorceryAnswers: keep_answers.go's
// bar for a sorcery answer too.
//
// KeepAnswers (#6626) waits with an instant that removes an opposing
// permanent priced below KeepAnswerThreat, shared among the instant
// answers in hand, while an opponent still holds a card. A sorcery was
// cast at the first pick that cleared PassThreshold. In bot120's 72
// four-seat precon games on roll-up 90, 16 of 29 targeted sorcery
// removal casts were priced under 4.0, 10 of them in rounds 1–4: Feed the
// Swarm at a 1/1 Walking Ballista (seed 12012003 R2) and at a 2/1 Ainok
// Survivalist (12016005 R2), Damn's single-target mode at a 2/2 Common
// Crook (12018007 R2), Feed the Swarm at Stella Lee while the same rule
// kept Putrefy at her (12013005 R3).
//
// With the switch a targeted sorcery is kept by the same test: not a
// damage pick, not when it opens this turn's attack, not when no
// opponent holds a card, and the bar shared among the sorcery and instant
// answers in hand. A kept sorcery is held removal to decideGeneral, so
// the mana goes to what the bot develops; holdup.go keeps mana open only
// for an instant, so none is held for it. The cleanup release
// (cleanup_release.go) still casts it before a discard. Off (BaselineConfig
// and `heuristic-without:KeepSorceryAnswers`) only instants are kept.

// sorceryAnswers counts the sorceries in the bot's hand that remove a
// permanent, as instantAnswers counts the instants.
func (st *state) sorceryAnswers() int {
	n := 0
	for i := range st.seat.Hand.Cards {
		if c := &st.seat.Hand.Cards[i]; isType(c, "sorcery") && answerPurpose(c) {
			n++
		}
	}
	return n
}
