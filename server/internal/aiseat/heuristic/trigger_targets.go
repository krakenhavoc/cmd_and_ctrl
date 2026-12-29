package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// trigger_targets.go is Config.PriceTriggerTargets (#6679): the target of
// one of the bot's own triggers is priced by what the trigger's row
// declares it does to the pick, as a cast's or an activation's is
// (target_purpose.go), not by targetsValue's "every opposing permanent is
// removed".
//
// Niv-Mizzet, Parun's "deal 1 damage to any target" was priced like a
// kill spell: in the round-8 logs it pinged a 6/6 Sun Titan, a 4/7 Myr
// Battlesphere and a 1/4 Padeem, none of which the point kills, while an
// opponent sat at 16 life and an Ophiomancer Snake was on the board. The
// row declares its damage (`targets: [{slot: 0, damage: 1}]`), so the
// pick is priced through pricedTargetsValue: a creature at removal only
// if the damage kills it (DamageChip of it if not), a player at the
// damage's strength change.
//
// The row is the source's triggered row with declared target entries:
// the only one, or the one whose label the prompt's SharedTargetKey
// names. A source with none, or one the bot does not control, keeps
// targetsValue's price.

// triggerTargetValue prices a pick_target answer for the bot's own
// trigger by its row's declared entries. ok is false when the Config
// does not price it or no declared row is found.
func (p *Policy) triggerTargetValue(st *state, ch *protocol.PendingChoiceView, targets []targetRef) (float64, bool) {
	if !p.cfg.PriceTriggerTargets || ch == nil || ch.PickTarget == nil || len(targets) == 0 {
		return 0, false
	}
	src := st.bf[ch.Source]
	if src == nil {
		src = st.departedSource(p.cfg, ch.Source)
	}
	if src == nil && p.cfg.PriceCastTriggerPicks {
		// #6699: a cast trigger's source is still on the stack (Artisan of
		// Kozilek).
		src = st.stack[ch.Source]
	}
	if src == nil || (src.Controller != "" && src.Controller != st.me) {
		return 0, false
	}
	// #7022: a steal from the opponent the attack kills this turn
	// (owner_leaves.go).
	if triggerSteals(src, ch.SharedTargetKey) && !p.declaredThreaten(src, ch.SharedTargetKey) && p.onlyDoomedSteals(st, targets) {
		return 0, true
	}
	// #10091: a steal of what the bot or its teammate already controls
	// (own_steal.go).
	if triggerSteals(src, ch.SharedTargetKey) && !p.declaredThreaten(src, ch.SharedTargetKey) && p.stealPickOnlyAllied(st, targets) {
		return alliedStealPick, true
	}
	pu := triggerRowTargets(src, ch.SharedTargetKey)
	if pu == nil {
		// #7381: an entering creature's power in damage
		// (entry_power_damage.go).
		pu = p.entryPowerTargets(st, ch, src)
	}
	if pu == nil {
		// #7025 (threaten.go): a steal until end of turn whose row
		// declares nothing is read from its label.
		if pu = p.threatenRow(st, ch); pu == nil {
			return 0, false
		}
	}
	// #7629: a declared edict is edictPickValue's (edict_aim.go), and says
	// nothing with the switch off.
	for i := range *pu.Targets {
		if (*pu.Targets)[i].Sacrifices != "" {
			return 0, false
		}
	}
	// #7213: Kaervek's damage is the cast spell's mana value
	// (cast_mv_damage.go).
	for i := range *pu.Targets {
		e, ok := p.castMVEntry(st, &(*pu.Targets)[i])
		if ok {
			// #6719: Pyrogoyf's is a power (pick_by_outcome.go).
			_, ok = p.enteredPowerEntry(st, e)
		}
		if !ok || p.countedLossEntry(st, &(*pu.Targets)[i]) == nil {
			return 0, false
		}
	}
	entryOf := func(t targetRef) *protocol.TargetPurposeView {
		// One entry: it is this pick's whatever slot the prompt asks.
		e := entryAt(pu, t.Slot)
		if len(*pu.Targets) == 1 {
			e = &(*pu.Targets)[0]
		}
		e, _ = p.castMVEntry(st, e)
		e, _ = p.enteredPowerEntry(st, e)
		return p.countedLossEntry(st, e)
	}
	v, priced := p.pricedTargetsValue(st, targets, entryOf, nil, src)
	// #9157 (gift_to_player.go): of the opponents a gift costs the bot the
	// same at, the least threat.
	v -= p.giftTieBreak(st, targets, entryOf)
	// #6699: the life the trigger takes for the card it returns
	// (return_aftermath.go).
	return v + p.recastKill(st, src, pu, targets) + p.flickerUntaps(st, targets, entryOf) - p.returnLifeLoss(st, pu, targets), priced
}

// triggerRowTargets is the purpose of src's triggered row with declared
// target entries: the only one, or the one key names. Nil when none is
// found, or when several are and key names none of them.
func triggerRowTargets(src *protocol.CardView, key string) *protocol.PurposeView {
	var found *protocol.PurposeView
	n := 0
	for i := range src.AbilityRows {
		r := &src.AbilityRows[i]
		if r.Kind != "triggered" || r.Purpose == nil || r.Purpose.Targets == nil || len(*r.Purpose.Targets) == 0 {
			continue
		}
		if keyNamesRow(key, r.Label) {
			return r.Purpose
		}
		found = r.Purpose
		n++
	}
	if n == 1 {
		return found
	}
	return nil
}

// keyNamesRow reports whether a shared target key is a row's own. The key
// holds the row's name in the catalog ("Topplegeist — tap target creature an
// opponent controls") and the row its text as shown, without the card's
// name and with a capital ("Tap target creature an opponent controls").
func keyNamesRow(key, label string) bool {
	if key == "" || label == "" {
		return false
	}
	if strings.Contains(key, "|"+label+"|") {
		return true
	}
	key, label = strings.ToLower(key), strings.ToLower(label)
	return strings.Contains(key, "— "+label+"|")
}
