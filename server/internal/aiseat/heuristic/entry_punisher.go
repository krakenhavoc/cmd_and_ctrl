package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// entry_punisher.go is Config.RefuseFatalEntries (#9415): the bot makes no
// creature whose entering takes its last life.
//
// Blood Seeker: "Whenever a creature an opponent controls enters, you may
// have that player lose 1 life." In seed 9400001, turn 10, the bot was on 1
// life under one, cast Gonti, Canny Acquisitor (+7.32) and lost, with Beast
// Within for the Seeker in hand. Nothing said what the trigger does.
//
// Such a row now declares `fires: opponent_creature_enters` and
// `enterer_loses_life`, with `enterer_any_player` on one that watches every
// player's creatures (Poisonbelly Ogre). With the switch, a move that puts
// creatures onto the battlefield under the bot's control is refused when the
// rows they set off take all its life. "You may" is read as "will": the
// controller takes it when it kills. A loss the bot survives costs the move
// nothing, as before.
//
// The creatures counted are the ones the move declares: a creature spell or
// creature land itself, and the creature tokens and face-down creatures of
// its purpose. Tokens counted off the board are not, so the count is low
// where the card doesn't say.
//
// What is not refused, because the bot would live or win:
//   - a cast whose own cast triggers (Guttersnipe), or whose damage as a
//     noncreature spell, kill the punisher's controller before the trigger;
//   - a noncreature move that removes the punisher or sweeps the board, or
//     whose life gain comes first;
//   - a creature that stops the loss as it enters (Platinum Angel, Platinum
//     Emperion), and any creature under a Torpor Orb.
//
// On the bot's own turn a creature's enters trigger resolves after the
// punisher's, so its life gain does not save it. On another turn
// it may come first, and is counted.

// entry is what a move puts onto the battlefield and does on the way.
type entry struct {
	// body is 1 when the move's own card enters as a creature, and tokens
	// the creatures its effect makes.
	body, tokens int
	// first is life gained before any of it enters, and then the life
	// gained with the tokens, after the body's triggers.
	first, then int
	// hits is what the move takes from each opponent before the triggers
	// resolve, and face from single seats.
	hits int
	face map[string]int
	// removes are the permanents a noncreature move takes off the
	// battlefield as it makes the tokens.
	removes map[string]bool
}

// entryPunishLethal reports whether the creatures m makes take the bot's last
// life through the entry punishers on the battlefield.
func (p *Policy) entryPunishLethal(st *state, m legal.Move) bool {
	if !p.cfg.RefuseFatalEntries || st.view == nil || st.myEval == nil || st.myEval.CantLoseLife || st.myEval.Life <= 0 {
		return false
	}
	switch m.Kind {
	case legal.KindCast, legal.KindLand, legal.KindActivate:
	default:
		return false
	}
	if !st.entryPunished() {
		return false
	}
	e, ok := p.moveEntry(st, m)
	if !ok || e.body+e.tokens == 0 {
		return false
	}
	per := st.entryPunishLoss(&e)
	if per <= 0 {
		return false
	}
	// The other punishers of the cast resolve before the creature does.
	life := st.punishedLife(m) + e.first - p.ownCastLifeLoss(st, m) - p.castPunishLoss(st, m) - p.targetPunishLoss(st, m)
	return per*e.body >= life && e.body > 0 || per*(e.body+e.tokens) >= life+e.then
}

// refuseFatalEntry is what a move that entryPunishLethal reports is worth.
func (p *Policy) refuseFatalEntry(st *state, m legal.Move, v float64, reason string) (float64, string) {
	if v > suicideValue && p.entryPunishLethal(st, m) {
		return suicideValue, "declined: the creature entering takes the bot's last life"
	}
	return v, reason
}

// punishesEntry reports whether row r of c fires on the bot's creatures.
func (st *state) punishesEntry(c *protocol.CardView, r *protocol.AbilityRowView) bool {
	if c.Unimplemented || c.PhasedOut || r.Kind != "triggered" || r.Purpose == nil ||
		r.Purpose.Fires != "opponent_creature_enters" || r.Purpose.EntererLosesLife <= 0 {
		return false
	}
	return r.Purpose.EntererAnyPlayer || c.Controller != st.me && !st.mate(c.Controller)
}

// entryPunished reports whether a permanent punishes the bot's creatures for
// entering, and nothing stops such triggers.
func (st *state) entryPunished() bool {
	found := false
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		for j := range c.AbilityRows {
			r := &c.AbilityRows[j]
			if r.Kind == "static" && !c.Unimplemented && !c.PhasedOut &&
				strings.HasPrefix(strings.ToLower(r.Label), "creatures entering don't cause abilities to trigger") {
				return false
			}
			found = found || st.punishesEntry(c, r)
		}
	}
	return found
}

// entryPunishLoss is the life one creature of the bot's entering takes from
// it, once e's own damage and removal have been done.
func (st *state) entryPunishLoss(e *entry) int {
	loss := 0
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if e.removes[c.InstanceID] {
			continue
		}
		if o := st.evals[c.Controller]; c.Controller != st.me && o != nil && !o.CantLoseLife && o.Life <= e.hits+e.face[c.Controller] {
			continue
		}
		for j := range c.AbilityRows {
			r := &c.AbilityRows[j]
			if !st.punishesEntry(c, r) {
				continue
			}
			n := r.Purpose.EntererLosesLife
			if strings.Contains(strings.ToLower(r.Label), "damage") {
				if st.myEval.NoDamage {
					continue
				}
				n *= st.damageToMeFactor()
			}
			loss += n
		}
	}
	return loss
}

// moveEntry reads what m puts onto the battlefield; ok is false when it
// can't tell, or when the bot is safe whatever enters.
func (p *Policy) moveEntry(st *state, m legal.Move) (entry, bool) {
	var e entry
	if m.Kind == legal.KindActivate {
		ap := decode[activateParams](m.Params)
		pv := rowPurpose(st.bf[ap.SourceCardID], ap.AbilityIndex)
		if pv == nil || pv.Sweep != nil {
			return e, false
		}
		p.addEntryPurpose(st, &e, pv, ap.XValue, true)
		return e, true
	}
	cp := decode[castParams](m.Params)
	card := st.castCard(cp)
	if card == nil {
		return e, false
	}
	if entersAsCreature(card, cp) {
		if !castFaceDown(cp) && stopsOwnLifeLoss(card) {
			return e, false
		}
		e.body = 1
	}
	if m.Kind == legal.KindLand {
		return e, true
	}
	if !castFaceDown(cp) {
		for _, pv := range castPurposeViews(card, cp) {
			if e.body == 0 && pv.Sweep != nil {
				return e, false
			}
			p.addEntryPurpose(st, &e, pv, cp.XValue, e.body == 0)
		}
	}
	if e.body == 0 {
		for _, t := range cp.Targets {
			te := castEntryFor(card, cp, t)
			switch {
			case te == nil:
			case t.Kind == "player":
				if e.face == nil {
					e.face = map[string]int{}
				}
				e.face[t.ID] += te.Damage + te.LifeLoss
			case card.Purpose.Declares("remove"):
				if e.removes == nil {
					e.removes = map[string]bool{}
				}
				e.removes[t.ID] = true
			}
		}
	}
	st.addCastTriggers(&e, card, cp)
	return e, true
}

// addEntryPurpose adds what the declared purpose pv does to e. direct is an
// effect that does it as it resolves; a creature's comes from its enters
// trigger, after the punisher's on the bot's own turn.
func (p *Policy) addEntryPurpose(st *state, e *entry, pv *protocol.PurposeView, x int, direct bool) {
	e.tokens += pv.CreatureTokens + pv.FaceDown
	if pv.TokensCounted == "x" {
		e.tokens += max(x, 0)
	}
	gain := pv.LifeGain
	if st.lifeGainLocked(p.cfg) {
		gain = 0
	}
	switch {
	case direct:
		e.first += gain
		e.hits += pv.DamageEachOpponent + pv.LoseLifeEachOpponent
	case !st.myTurn:
		e.first += gain
	default:
		e.then += gain
	}
}

// addCastTriggers adds the damage the bot's own "whenever you cast" rows deal
// each opponent for this cast, before the spell resolves.
func (st *state) addCastTriggers(e *entry, card *protocol.CardView, cp castParams) {
	k := &killPiece{
		creature: isCreature(card),
		instSorc: isType(card, "instant") || isType(card, "sorcery"),
		mv:       manaValue(card.ManaCost, cp.XValue),
	}
	for _, b := range st.bfCards() {
		if b.Controller != st.me || b.Unimplemented {
			continue
		}
		for i := range b.AbilityRows {
			r := &b.AbilityRows[i]
			if r.Kind != "triggered" || r.Purpose == nil || r.Purpose.CastPayoff == nil {
				continue
			}
			pay := *r.Purpose.CastPayoff
			if !pay.FirstEachTurn && (!pay.FromHand || cp.FromZone == "hand") && castPays(pay, k) {
				e.hits += pay.DamageEachOpponent + pay.LoseLifeEachOpponent
			}
		}
	}
}

// entersAsCreature reports whether card, played as cp says, is a creature as
// it enters. A bestowed card is an Aura, a mutating one joins a creature that
// is already there, and a God short of devotion is no creature.
func entersAsCreature(card *protocol.CardView, cp castParams) bool {
	if castFaceDown(cp) {
		return true
	}
	if !isCreature(card) || cp.AlternativeCost == bestowKey || strings.Contains(cp.AlternativeCost, "mutate") ||
		strings.HasPrefix(cp.AlternativeCost, "impending") {
		return false
	}
	return !hasStaticLabel(card, "isn't a creature unless")
}

// stopsOwnLifeLoss reports a permanent that keeps its controller in the game
// at no life, or their life total where it is.
func stopsOwnLifeLoss(card *protocol.CardView) bool {
	return hasStaticLabel(card, "you can't lose", "your life total can't change")
}

// hasStaticLabel reports whether a static row of card says one of texts.
func hasStaticLabel(card *protocol.CardView, texts ...string) bool {
	for i := range card.AbilityRows {
		if card.AbilityRows[i].Kind != "static" {
			continue
		}
		l := strings.ToLower(card.AbilityRows[i].Label)
		for _, t := range texts {
			if strings.Contains(l, t) {
				return true
			}
		}
	}
	return false
}
