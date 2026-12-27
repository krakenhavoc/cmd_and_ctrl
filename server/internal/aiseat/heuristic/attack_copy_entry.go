package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// attack_copy_entry.go is Config.AttackCopyEntry (#8699): the damage a
// creature's attack trigger deals through the token copy it makes.
//
// In judged-ea0a9fdb-1166-s2 (#3615 judged74, seed 7474307, round 6) the
// bot at 9 life sent two Overclocked Electromancers and a Pyrogoyf 5/6 and
// kept Satya, Aetherflux Genius home, though no opponent had two untapped
// creatures to block her menace. Her attack trigger copies a nontoken
// creature of hers, and a copy of Pyrogoyf sets off two rows as it
// enters: the copy's own ("this creature") and the Pyrogoyf's ("another
// Lhurgoyf"), each dealing the copy's power, 5, to any target. The bot
// priced her 3 combat damage against her worth as a blocker; the 10 were
// read only by AttackCopyKill, and only when one firing killed a seat.
//
// copyEntryHit (attack_copy_kill.go) picks the copy; this counts the rows
// its entry sets off and prices each firing at its best use: the damage
// at an opponent, or an opposing creature it kills, as the bot's target
// pick reads it (pick_by_outcome.go). The damage lands in the declare
// attackers step, before blocks, so it is worth the same whatever the
// defender does. The copy's own combat damage is not counted: it enters
// attacking and can be blocked.
//
// At 9 life, below ReserveLife, Satya was also the one body the flat
// reserve (AttackReserve) keeps home, and decideAttack skipped her before
// any price was read. An attacker with such a copy is priced instead: its
// attack still pays keepValue (#6608), the defence it takes away, so the
// copy's damage has to outweigh what she is worth at home. In the window
// it did: her attack triggers came to +13.81 (the energy and two 5s,
// each priced at the opposing creature it kills), against −6.43 for the
// home.

// copyEntryValue is what atk's self_attacks copy row deals as its token
// copy enters. Each firing is priced at the better of its damage at an
// opponent and the removal price (targetsValue, as enter_damage.go prices
// an enters kill) of the best opposing creature it kills, a creature
// counted once. Zero with the switch off, or with no copy whose entry
// deals its power.
func (p *Policy) copyEntryValue(st *state, atk *protocol.CardView) float64 {
	if !p.cfg.AttackCopyEntry || len(st.opps) == 0 {
		return 0
	}
	copied, hit := st.copyEntryHit(atk)
	if copied == nil || hit <= 0 {
		return 0
	}
	face := float64(hit) * p.cfg.DamageToOpponent
	taken := map[string]bool{}
	var v float64
	for range st.copyEntryFirings(copied) {
		best, pick := face, ""
		for i := range st.view.Battlefield.Cards {
			t := &st.view.Battlefield.Cards[i]
			if t.Controller == st.me || st.evals[t.Controller] == nil || !isCreature(t) || taken[t.InstanceID] ||
				hasKeyword(t, "hexproof") || hasKeyword(t, "shroud") || !damageKills(copied, t, limitedDamage(t, hit)) {
				continue
			}
			if k := st.targetsValue(p.cfg, []targetRef{{Kind: "card", ID: t.InstanceID}}); k > best {
				best, pick = k, t.InstanceID
			}
		}
		if pick != "" {
			taken[pick] = true
		}
		v += best
	}
	return v
}

// copyEntryFirings counts the EntryPowerDamage rows a token copy of c
// sets off as it enters under the bot's control: the copy's own, which
// it has from c, and each of the bot's permanents' that fires for
// another creature of its type (c's own row among them).
func (st *state) copyEntryFirings(c *protocol.CardView) int {
	n := 0
	for i := range st.view.Battlefield.Cards {
		src := &st.view.Battlefield.Cards[i]
		if src.Controller != st.me || src.Unimplemented {
			continue
		}
		for ri := range src.AbilityRows {
			r := &src.AbilityRows[ri]
			if r.Kind != "triggered" || r.Purpose == nil || r.Purpose.EntryPowerDamage == nil {
				continue
			}
			e := r.Purpose.EntryPowerDamage
			if src.InstanceID == c.InstanceID && !e.Others {
				n++ // the copy's own row, for itself
			}
			if e.Subtype == "" || hasSubtypeWord(c, e.Subtype) {
				n++ // this row, for another creature entering
			}
		}
	}
	return n
}
