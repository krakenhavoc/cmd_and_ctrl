package heuristic

// plan_hand_discard.go is Config.PlanHandDiscardsLast (#7634): a spell that
// discards the bot's whole hand goes after everything else the turn plan
// casts.
//
// Windfall declared no purpose, so the plan ordered it by value like any
// other spell. With two mana rocks and Lightning Greaves in hand and the
// mana for all of them, the bot cast Windfall first and threw the three
// away (judged-f9fb3936-1329-s3). The opponents' hands set how many cards
// it draws there, so casting the three first costs nothing.
//
// Purpose.DiscardsHand now says so, and such a member goes last. Only the
// order moves: which casts the plan holds and what each is worth are
// unchanged, so a cast the bot can't pay for beside the wheel doesn't
// stop it. A spell that also sweeps the board (Apocalypse) keeps a sweep's
// place, since what is cast before it is lost anyway.

// planHandDiscardClass is the place in §4's order of a whole-hand discard:
// after a counted draw (planCountedDrawClass).
const planHandDiscardClass = planCountedDrawClass + 1

// orderHandDiscardsLast moves each candidate that discards the bot's hand
// after the rest of the window's candidates.
func (p *Policy) orderHandDiscardsLast(cands []*planCandidate) {
	if !p.cfg.PlanHandDiscardsLast {
		return
	}
	for _, c := range cands {
		if c.sweep {
			continue
		}
		if castPurpose(c.card, decode[castParams](c.move.Params)).discardsHand {
			c.class, c.baseClass = planHandDiscardClass, planHandDiscardClass
		}
	}
}
