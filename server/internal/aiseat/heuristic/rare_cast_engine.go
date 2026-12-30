package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// rare_cast_engine.go is #7331's Config.RareCastEngines: a surveil prices
// a "whenever you cast a <kind> spell" permanent by how often the bot's
// own cards set it off.
//
// A Surveil 2 kept Ugin's Mastery ("whenever you cast a colorless creature
// spell, manifest the top card of your library") on top at two a card,
// half a point for each of its four mana. Of the twelve nonland cards the
// bot had seen of its deck one was a colorless creature, and none was in
// its hand (judged-45586775-1547-s1).
//
// Such a permanent is now worth, as the next draw, at most what one firing
// gives (castFiring) times the firings expected over engineTurns: the
// cards of the kind in the bot's hand, and one draw a turn at the share
// of the kind among the nonland cards it has seen of its own. It is only
// ever a lower price, and only where the view says enough:
//
//   - at least rareCastSeen nonland cards seen, under rareCastShare of
//     them of the kind. An engine the deck is built for is worth more than
//     two turns of it, so it keeps its price;
//   - every ability row of the card is such a trigger. An undeclared row
//     may be the reason to play it. The one exception is "you may turn a
//     face-down creature you control face up", known by its text as the
//     prompt is (free_face_up.go), which does nothing without one;
//   - for that same reason, no face-down permanent on the bot's side;
//   - no creature and no planeswalker, whose body or loyalty is worth
//     having anyway.
//
// A morph or disguise card in hand counts as a colorless creature, since
// cast face down it is one (CR 708.2a). The view names those costs on hand
// cards only, so one in the graveyard, or already face up, is not counted.

// rareCastSeen is the nonland cards of its own the bot must have seen to
// judge its deck by them.
const rareCastSeen = 10

// rareCastShare is the share of them under which a kind is rare.
const rareCastShare = 0.2

// rareEngineLoss is how much less than drawValue the binned cards that are
// rarely fired engines are worth.
func (p *Policy) rareEngineLoss(st *state, binned []*protocol.CardView) float64 {
	if !p.cfg.RareCastEngines {
		return 0
	}
	var v float64
	for _, c := range binned {
		if worth, ok := st.rareEngineValue(p.cfg, c, binned); ok {
			v += max(st.drawValue(p.cfg, withoutRows(c))-worth, 0)
		}
	}
	return v
}

// rareEngineValue is what c's you_cast rows are expected to give. ok is
// false when the rule above does not apply to it. The looked-at cards are
// left out of what the bot has seen: it may draw neither.
func (st *state) rareEngineValue(cfg Config, c *protocol.CardView, looked []*protocol.CardView) (float64, bool) {
	if c == nil || st.seat == nil || c.Unimplemented || len(c.AbilityRows) == 0 ||
		!isPermanentSpell(c) || isCreature(c) || isType(c, "planeswalker") {
		return 0, false
	}
	var v float64
	engine := false
	for i := range c.AbilityRows {
		r := &c.AbilityRows[i]
		if !castEngineRow(r) {
			if r.Purpose == nil && faceUpGiftReason(r.Label) {
				continue
			}
			return 0, false
		}
		once := st.castFiring(cfg, r.Purpose)
		held, seen, of, faceDown := st.seenOfKind(r.Purpose.CastSpells, r.Purpose.FiresSubtype, looked)
		if once <= 0 || faceDown || seen < rareCastSeen || float64(of) >= rareCastShare*float64(seen) {
			return 0, false
		}
		engine = true
		casts := float64(held) + float64(of)/float64(seen)*engineTurns
		v += once * min(casts, classCastsPerTurn*engineTurns)
	}
	return v, engine
}

// seenOfKind counts the bot's own nonland cards it can see in its hand,
// graveyard and command zone, on the battlefield and in exile: how many
// (seen), how many of them are spells of kind (of), and how many of those
// are in its hand (held). faceDown reports a face-down permanent it
// controls.
func (st *state) seenOfKind(kind, sub string, but []*protocol.CardView) (held, seen, of int, faceDown bool) {
	count := func(c *protocol.CardView, hand bool) {
		if c.Name == "" || c.IsToken || c.FaceDown || isLand(c) || c.Owner != st.me {
			return
		}
		for _, b := range but {
			if b != nil && b.InstanceID == c.InstanceID {
				return
			}
		}
		seen++
		if (castKindMatches(c, kind) || (kind == "colorless_creature" && castsFaceDown(c))) && spellOfFiresSubtype(c, sub) {
			of++
			if hand {
				held++
			}
		}
	}
	for i := range st.seat.Hand.Cards {
		count(&st.seat.Hand.Cards[i], true)
	}
	for _, zone := range [][]protocol.CardView{st.seat.Graveyard.Cards, st.seat.Command.Cards, st.view.Exile.Cards} {
		for i := range zone {
			count(&zone[i], false)
		}
	}
	for _, b := range st.bfCards() {
		faceDown = faceDown || (b.FaceDown && b.Controller == st.me)
		count(b, false)
	}
	return held, seen, of, faceDown
}

// castsFaceDown reports whether c offers a face-down cast (CR 702.37,
// 702.168).
func castsFaceDown(c *protocol.CardView) bool {
	for i := range c.AlternativeCosts {
		switch c.AlternativeCosts[i].Key {
		case "morph", "megamorph", "disguise":
			return true
		}
	}
	return false
}
