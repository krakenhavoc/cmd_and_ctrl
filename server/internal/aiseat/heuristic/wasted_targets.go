package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// wasted_targets.go is #3615's Config.PriceWastedTargets: two picks an
// instant or a sorcery makes that its target price counted as removal
// but that remove nothing, or nothing more.
//
// cardTargetValue prices every opposing permanent a spell points at as
// removed, because the wire does not say what the spell does to it. Two
// picks break that reading on sight, whatever the spell does:
//
//   - AN INDESTRUCTIBLE PERMANENT. Most removal destroys, and destroy
//     does nothing to an indestructible permanent (CR 702.12b). The
//     pass-5 curated-deck logs had Krosan Grip, Feed the Swarm and
//     Withering Torment at Purphoros, God of the Forge, six casts in
//     four games of one table, every one a card for nothing. An exile or
//     a bounce does work, but the view cannot tell which this spell is,
//     so the pick keeps IndestructibleShare of its price: the spell
//     prefers a target it can remove, and is still cast at the
//     indestructible one when nothing else is worth it.
//     When every pick of the cast is one, the mana-value proxy that
//     stands for what an undeclared spell does goes too, so the card
//     is kept unless the indestructible pick alone is worth it.
//   - THE SAME PERMANENT OR SPELL TWICE. Mystic Confluence's three modes
//     may each pick the same creature, and the logs had it return one
//     2/2 three times at +14.44, three removals' price for one bounce,
//     over drawing three. After the first, the target is gone and the
//     rest do nothing (CR 608.2b), so each later pick of an opposing
//     permanent or spell is priced at nothing, and the cast loses the
//     proxy.
//
//   - A CREATURE ALREADY TAPPED, PICKED BY A SPELL THAT ONLY TAPS (#9479).
//     With PriceTapSpells off, Downpour's "Tap up to three target
//     creatures." is priced as removal of each pick, so it was cast at an
//     opposing creature that was tapped already (+7.39 at a tapped 5/5),
//     which it leaves as it was. Such a pick is priced at nothing when the
//     spell declares no draw (idleTapCast): a cantrip like Pressure Point
//     keeps its removal price, since #9479's three measured versions lost
//     or broke even by holding those (docs/bot-measurements).
//
// Only a pick its clause declares nothing for is read this way (an
// entry with no amount, pump or reanimation, like Path to Exile's
// return): a declared damage pick is priced by whether it kills
// (damageKills already reads indestructible), and a pick of the bot's
// own permanent is a benefit, which may be given twice.

// IndestructibleShare is how much of a removal price an indestructible
// opposing permanent keeps when the spell may only destroy it.
const indestructibleShare = 0.25

// plainPick reports whether e declares nothing that prices its pick
// apart from removal: no damage, gift, pump, reanimation, graveyard
// exile, token copy or change until end of turn. A nil entry is plain.
func plainPick(e *protocol.TargetPurposeView) bool {
	if e == nil {
		return true
	}
	return e.Damage == 0 && !e.DamageIsX && e.DamagePerTapped == 0 && !givesPlayer(e) &&
		e.Pump == nil && !e.PumpPowerIsX && !e.PumpToughnessIsX && !e.Reanimates && !e.Exiles &&
		e.UntilEndOfTurn == "" && !e.Flickers && !e.MakesTokenCopy
}

// wastedTargetsValue is how much of a cast's target price the picks
// above did not earn, for the caller to subtract. Zero with the switch
// off and for a permanent spell (an Aura's or a bestow's pick is its
// host). The second result is the share of the mana-value proxy that
// stood for what the spell does and that the caller drops: all of it
// when every pick of the cast is one of them, since the spell then does
// nothing the bot can count on, and all of it when any pick repeats one
// before it. A modal cast that names a mode with a declared purpose
// (Mystic Confluence's draw) is priced by that purpose and gets no
// proxy, so a proxy left on the cast that repeats a pick instead would
// outbid the honest one for the mode that does nothing.
func (p *Policy) wastedTargetsValue(st *state, card *protocol.CardView, cp castParams, targets []targetRef, entryOf func(targetRef) *protocol.TargetPurposeView) (float64, float64) {
	if !p.cfg.PriceWastedTargets || card == nil || isPermanentSpell(card) || len(targets) == 0 {
		return 0, 0
	}
	exiles := p.cfg.ExileIgnoresIndestructible && castRemovesByExile(card, cp) ||
		p.cfg.BounceIgnoresIndestructible && card.Purpose != nil && card.Purpose.RemovesByBounce
	var waste float64
	all := true
	repeats := 0
	seen := make(map[string]bool, len(targets))
	idleTaps := p.idleTapCast(card)
	for _, t := range targets {
		// #9479: a tap of a creature already tapped, by a cast that does
		// nothing else (tappedTapPick).
		if idleTaps && tappedTapPick(st, card, cp, t) {
			waste += st.cardTargetValue(p.cfg, t.ID)
			continue
		}
		// #9479: a tap entry, read only with PriceTapSpells, is no removal.
		if e := entryOf(t); t.Kind == "player" || !plainPick(e) || (e != nil && e.Taps != "") {
			all = false
			continue
		}
		// #7456: a fight bullet's picks are priced by fight_bullets.go,
		// which reads indestructible itself.
		if p.fightBulletPick(card, cp, t) {
			all = false
			continue
		}
		opposing := false
		if c := st.bf[t.ID]; c != nil {
			// data199: a permanent the bot holds that passes on is removed
			// as an opponent's is (ownItemDooms), so its repeat is waste too.
			opposing = c.Controller != st.me || st.ownItemDooms(c)
		} else if c := st.stack[t.ID]; c != nil {
			opposing = c.Controller != st.me
		}
		if !opposing {
			all = false
			continue
		}
		v := st.cardTargetValue(p.cfg, t.ID)
		// #7629 (own_spell_pick.go): or a spell of its own already takes it.
		if seen[t.ID] || st.ownSpellTakes(p.cfg, t.ID) {
			waste += v
			repeats++
			continue
		}
		seen[t.ID] = true
		// #7088: exile ignores indestructible (CR 702.12b names only
		// destroy and lethal damage), so a cast that declares it
		// removes by exile keeps the whole price, as stack_doom.go's
		// read of a trigger's removal does. So does a bounce
		// (RemovesByBounce).
		if c := st.bf[t.ID]; c != nil && hasKeyword(c, "indestructible") && !exiles && !p.modeBounces(card, cp, t) {
			waste += (1 - indestructibleShare) * v
			continue
		}
		// #10371 (removal_saver.go): its controller's untapped Mother of
		// Runes shields it in response.
		if p.saverShields(st, card, st.bf[t.ID]) {
			waste += v
			continue
		}
		// #10416 (removal_self_sacrifice.go): or it sacrifices itself
		// in response (Sakura-Tribe Elder, Ranger-Captain of Eos).
		if p.cfg.WasteAtSelfSacrifice && p.selfSacrificeDodges(st, st.bf[t.ID]) {
			waste += v
			continue
		}
		all = false
	}
	if all || repeats > 0 {
		return waste, 1
	}
	return waste, 0
}

// modeBounces reports whether pick t belongs to a chosen mode whose own
// purpose declares RemovesByBounce (Config.BounceModesIgnoreIndestructible,
// #7088): Cryptic Command's "Return target permanent to its owner's
// hand." Only the mode's purpose counts, so a modal card's other modes
// (Crosis's Charm's destroys) keep the indestructible discount.
func (p *Policy) modeBounces(card *protocol.CardView, cp castParams, t targetRef) bool {
	if !p.cfg.BounceModesIgnoreIndestructible || card.Modes == nil || len(cp.Modes) == 0 {
		return false
	}
	pv := castStatementPurpose(card, cp, t)
	return pv != nil && pv.RemovesByBounce
}

// castRemovesByExile reports whether the purpose of the way card is cast
// (its card, the modes or the kicker cp names) declares that its removal
// exiles (#6789's RemovesByExile): Anguished Unmaking, Deadly Rollick.
func castRemovesByExile(card *protocol.CardView, cp castParams) bool {
	if card.Purpose != nil && card.Purpose.RemovesByExile {
		return true
	}
	for _, pv := range castPurposeViews(card, cp) {
		if pv != nil && pv.RemovesByExile {
			return true
		}
	}
	return false
}

// idleTapCast reports whether card, with PriceTapSpells off, is a spell
// whose only declared effect on its picks is a plain tap and that declares
// no draw (#9479): Downpour, Lead Astray, Tidal Surge. With the switch on,
// tap_spells.go prices every tap pick itself.
func (p *Policy) idleTapCast(card *protocol.CardView) bool {
	if p.cfg.PriceTapSpells || card == nil || card.Purpose == nil {
		return false
	}
	pv := card.Purpose
	return pv.Draws == 0 && !pv.DrawsIsX && pv.EachPlayerDraws == 0 && pv.Tokens == 0 && pv.CreatureTokens == 0
}

// tappedTapPick reports whether pick t of card is a plain tap ("tap", with
// nothing else declared) of an opposing creature on the battlefield that is
// already tapped, which the tap leaves as it was.
func tappedTapPick(st *state, card *protocol.CardView, cp castParams, t targetRef) bool {
	if t.Kind == "player" {
		return false
	}
	e := castEntryFor(card, cp, t)
	if e == nil || e.Taps != "tap" || !plainPick(e) {
		return false
	}
	c := st.bf[t.ID]
	return c != nil && c.Controller != st.me && c.Tapped
}
