package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// signature_spell_hold.go is #8522's Config.SignatureSpellWaits: an
// Oathbreaker deck's instant signature spell, aimed only at players, is
// cast in the end step before the bot's turn.
//
// At an Oathbreaker table (ADR 0249) the signature spell goes back to
// the command zone every time it resolves. So casting it costs no card,
// only its mana: the printed cost plus its own tax. In 4 four-seat
// heuristic games on the curated Oathbreaker decks (seeds 85220–85223)
// every Lightning Bolt was cast in the bot's own precombat main phase,
// and 7 of 19 went at a player's face. That mana was the bot's turn: a
// creature it didn't cast, or the Chandra activation it couldn't pay
// for.
//
// Mana left untapped in the bot's turn is still there in the end step
// before its next one (CR 502.3: nothing untaps until its untap step).
// So a face-only signature spell loses nothing by waiting for that step
// (state.beforeMyUntap, ADR 0126 §5). There it spends mana that would
// otherwise go unused, and it can be cast again as soon as it is back,
// at its new tax, while any mana is left.
//
// The spell is NOT held when:
//
//   - the window is that end step, or the bot's upkeep or draw step
//     (WaitForMain holds it there already);
//   - an opponent's spell or ability is on the stack: the spell may
//     answer it, with a new pick;
//   - the damage is lethal on a player it picks. A seat that can't lose
//     for life never counts as lethal (SeatEval.CantLoseLife);
//   - any pick is a permanent. A creature is hold_removal.go's to hold
//     or not, and a planeswalker is cast at now, before its controller's
//     next turn adds loyalty;
//   - its damage isn't declared, or is X: the bot can't tell whether it
//     is lethal.
//
// A sorcery signature spell (Overrun) has no later window, so it is
// priced as before. A signature spell in a hand (a sandbox move) is not
// read either, because it is no free cast there.
//
// Holding the cast is half of it: the bot taps out in its own turn, so
// on the opponents' turns the spell was never affordable (in those 4
// games, 0 of 544 opponent-turn windows with Chandra out had the mana
// for Bolt and its tax). So the signature spell is also a hold card for
// holdup.go (signatureHoldCast): a sure hold, at half its price now,
// weighed against what the mana would develop.
//
// A held cast goes in decideGeneral's end-step bucket beside a held draw
// (eot_draws.go): it isn't the window's best move, so what the bot
// develops gets the mana first, and the bot passes when nothing else
// clears the bar.

// signatureHoldCast reports whether cp casts the bot's own instant
// signature spell from the command zone, which holdup.go keeps mana open
// for as it does for an instant in hand (Config.SignatureSpellWaits).
func (p *Policy) signatureHoldCast(st *state, cp castParams) bool {
	if !p.cfg.SignatureSpellWaits || cp.FromZone != "command" {
		return false
	}
	card := st.castCard(cp)
	return card != nil && card.IsSignatureSpell && isType(card, "instant") && !isPermanentSpell(card)
}

// holdsSignatureSpell reports whether m casts the bot's own instant
// signature spell from the command zone at players' faces only, short of
// lethal, outside the end step before the bot's turn
// (Config.SignatureSpellWaits).
func (p *Policy) holdsSignatureSpell(st *state, m legal.Move) bool {
	if !p.cfg.SignatureSpellWaits || m.Kind != legal.KindCast || st.beforeMyUntap || st.beforeMyMain {
		return false
	}
	if st.opponentOnStack() || p.turnGrantEnds(st, m) {
		return false
	}
	cp := decode[castParams](m.Params)
	if cp.FromZone != "command" {
		return false
	}
	card := st.castCard(cp)
	if card == nil || !card.IsSignatureSpell || !isType(card, "instant") || isPermanentSpell(card) {
		return false
	}
	targets := spellTargets(card, cp)
	if len(targets) == 0 {
		return false
	}
	damage := map[string]int{}
	for _, t := range targets {
		if t.Kind != "player" {
			return false
		}
		e := castEntryFor(card, cp, t)
		if e == nil || e.Damage <= 0 || e.DamageIsX {
			return false
		}
		damage[t.ID] += e.Damage
	}
	for id, d := range damage {
		s := st.evals[id]
		if s == nil {
			return false
		}
		if !s.CantLoseLife && s.Life <= d {
			return false
		}
	}
	return true
}
