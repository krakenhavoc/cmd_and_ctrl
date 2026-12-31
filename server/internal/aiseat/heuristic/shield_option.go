package heuristic

import (
	"math"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// shield_option.go is #9908's Config.ShieldOptionValue: a team shield in
// hand is worth what it would save from a sweep, not only a card.
//
// A spell that shields the bot's whole side (Heroic Intervention, Teferi's
// Protection, Flawless Maneuver, Dawn's Truce) was cast whenever its save
// cleared Weights.Hand (shieldCastValue). In seed 288205, turn 14,
// group-hug cast Heroic Intervention to save two of seven 1/2 Spider
// tokens from combat damage while the last opponent held five cards: the
// hand a wipe comes from.
//
// An earlier attempt (bot294's KeepShields) kept a save below a fixed bar,
// counter_threat.go's 4.0 × threatsToCome, whatever the board. Here the
// card's price is what keeping it is worth: the bot's side a sweep would
// take (each creature's permanentValue) times the chance one of the
// opponents' cards in hand is a sweep (shieldSweepShare per card). The
// shield is cast when the save now clears the larger of that and
// Weights.Hand. So a big board facing full hands keeps it for small saves,
// and a small board, or empty hands, spends it as before. A save of
// shieldMinorSave or more is not a small one, and is never kept.
//
// It prices only a save from combat damage, with the stack empty. A spell or
// trigger on the stack aimed at the bot's side is a card already spent, and
// the moment a shield is for: a sweep, Path to Exile at Titania (seed
// 288204), or the suite's Dawn's Truce at a Patron trigger that would make
// four Vampires lethal (judged-e13449ff-1808-s0). Nor is a lethal save
// charged, nor a shield cast from anywhere but hand or command zone.
//
// With Config.ShieldKeepsFromOneRemoval (#10431) the stack is exempt only
// when it holds the moment the shield is for. Look52's audit of 64 games
// found Teferi's Protection cast for a Naturalize at Rabbit Battery (a
// save of about 3.8, seed 520001103) and Heroic Intervention for a
// Lightning Bolt at Nissa, Resurgent Animist (about 3.5, seed 520004106),
// each with full opposing hands. So the keep now applies to a stack whose
// only threat to the bot's side is one item at one or more creatures that
// are not the bot's commander. A sweep, two or more items, the bot's
// commander, a lethal save, or a stack that threatens none of the bot's
// creatures (a save priced from elsewhere) stays exempt, as do saves of
// shieldMinorSave or more.

// shieldSweepShare is the chance one unseen card in an opponent's hand is
// a sweep the shield answers: a Commander deck plays three to six wipes
// among about 65 spells.
const shieldSweepShare = 0.07

// shieldMinorSave is the save at and above which the shield is never kept:
// the keep is for a minor save (the owner's 12-30 call on #9908), and 4.0
// is the bar counter_threat.go keeps a counter below (KeepCounterThreat).
// Without it, a wide board facing full hands priced the option above any
// save: on the curated tables (seed 1002, table 1, mono-white-weenie)
// Flawless Maneuver was kept at an 11.15 save under a 14.84 option, and
// the game that develop won went to the pin.
const shieldMinorSave = 4.0

// shieldOption is what keeping the team shield for a sweep is worth: q ×
// the bot's creatures, q the chance the opponents' hands hold a sweep.
// Zero with the switch off, for a shield that neither protects nor makes
// indestructible (a team pump answers no sweep), with anything on the
// stack, or with nothing in the opponents' hands.
func (p *Policy) shieldOption(st *state, card *protocol.CardView, saved float64) float64 {
	if !p.cfg.ShieldOptionValue || saved >= shieldLethalSave || saved >= shieldMinorSave || card.Purpose == nil ||
		!card.Purpose.Declares("survive") && !card.Purpose.Declares("protect") {
		return 0
	}
	if len(st.view.StackItems) > 0 && (!p.cfg.ShieldKeepsFromOneRemoval || st.shieldStackExempt(p.cfg.RemovalConfidence)) {
		return 0
	}
	hand := 0
	for _, o := range st.opps {
		if o != nil && !o.Eliminated {
			hand += o.Hand
		}
	}
	if hand == 0 {
		return 0
	}
	var stake float64
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if c.Controller == st.me && isCreature(c) {
			stake += st.permanentValue(c)
		}
	}
	q := 1 - math.Pow(1-shieldSweepShare, float64(hand))
	return q * stake
}

// shieldStackExempt reports whether the stack is the moment a team shield
// is for (Config.ShieldKeepsFromOneRemoval): a sweep or two or more items
// threaten the bot's creatures, one of them is the bot's commander, or
// nothing on it threatens them at all.
func (st *state) shieldStackExempt(conf float64) bool {
	items := map[int]bool{}
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if c.Controller != st.me || !isCreature(c) {
			continue
		}
		t, ok := st.threatsTo(c, conf)
		if !ok {
			continue
		}
		if t.sweep || c.IsCommander && c.Owner == st.me {
			return true
		}
		for _, i := range t.items {
			items[i] = true
		}
	}
	return len(items) != 1
}
