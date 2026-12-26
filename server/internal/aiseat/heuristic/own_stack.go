package heuristic

import (
	"slices"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// own_stack.go is #6750's Config.AbilitiesOnStack: an activation at a
// pick an ability already on the stack takes does nothing.
//
// A graveyard exile is a targeted mana sink, and sink_stack.go lets a
// targeted sink go while the stack is busy, since it may answer the item
// there. Priority comes back to the bot after each activation, with the
// same pick on offer at the same price, so the bot stacked one exile on
// another: in the round-11 self-play scan Scavenging Ooze's {G} exile
// went at one Cathar Commando 27 times in one opponent's upkeep (B 13101
// round 7), and at one Emeria Angel 21 times the next round. The first item
// exiles the card; every later one finds its only target gone and does
// nothing (CR 608.2b), its mana spent for nothing.
//
// The same holds for damage. stack_doom.go read only spells on the
// stack, so four of Walking Ballista's 1-damage pings went at one 2/1
// Firebrand Archer (C 13200 round 7), the first enough to kill it.
//
// With the switch on:
//
//   - a pick of a graveyard card that a stack item the bot controls
//     already targets is worth nothing: neither the denial nor the
//     +1/+1 counter ExileGrows promises, since only the first item's
//     exile happens;
//   - stack_doom.go's read of what the stack already does to a
//     permanent counts a pending activated ability's declared damage or
//     exile pick as it counts a spell's, so a ping after the one that
//     kills is worth nothing, and the one before it counts toward the
//     kill.

// ownStackTargets reports whether a stack item the bot controls targets
// the card or permanent id.
func (st *state) ownStackTargets(id string) bool {
	for i := range st.view.StackItems {
		it := &st.view.StackItems[i]
		if it.Controller != st.me {
			continue
		}
		for _, ref := range it.Targets {
			if ref.ID == id {
				return true
			}
		}
	}
	return false
}

// stackItemRow is the source card and activated row of a pending
// activated ability, matched by the row's label (the item carries the
// label, not the row's index). The source may have left the battlefield
// since: Walking Ballista's last counter removed is a 0/0 in the
// graveyard, its ping still on the stack. Nil when neither is found.
func (st *state) stackItemRow(it *protocol.StackItemView) (*protocol.CardView, *protocol.ActivatedAbilityView) {
	src := st.bf[it.SourceCardID]
	if src == nil {
		src = st.graveyard[it.SourceCardID]
	}
	if src == nil || it.Label == "" {
		return nil, nil
	}
	for i := range src.ActivatedAbilities {
		if row := &src.ActivatedAbilities[i]; row.Label == it.Label {
			return src, row
		}
	}
	return nil, nil
}

// rowTargetEntry is the declared entry for one pick of an activated row.
func rowTargetEntry(row *protocol.ActivatedAbilityView, slot int) *protocol.TargetPurposeView {
	return entryAt(row.Purpose, slot)
}

// restackedValue is the price of an activation identical to one of the
// bot's own still on the stack: below a pass, so it is never taken.
const restackedValue = -1.0

// repeatsOwnStackItem reports whether m activates the same row of the same
// source at the same permanents or cards as an activation of the bot's own
// that is still on the stack, and the row's picks are ones a second
// resolution adds nothing to (Config.AbilitiesOnStack). The round-11 scan
// had Zacama destroy one Thassa four times, Phyrexian Reclamation return
// one card five times and Lazav become one copy six times, each item after
// the first finding its pick gone or the job done. A pick that stacks is
// left alone: damage (stack_doom.go sums it), a pump, a change until end
// of turn, and any pick of a player.
//
// With Config.RestacksAcrossCopies (#8376) the pending item may come from
// another permanent of the bot's with the same row, and a pick the row only
// restricts until end of turn (restrictionPick) counts as one a second
// resolution adds nothing to. In data101 (seed 10110500, round 10) three
// Endbringers' "{C}, {T}: Target creature can't attack or block this turn"
// went at one Ancient Stone Idol, the second and third with the first still
// on the stack, over the table's two other blockers.
func (p *Policy) repeatsOwnStackItem(st *state, m legal.Move) bool {
	if m.Kind != legal.KindActivate || len(st.view.StackItems) == 0 {
		return false
	}
	ap := decode[activateParams](m.Params)
	if p.cfg.GrantsOnStack && st.grantOnStack(ap) {
		return true
	}
	if !p.cfg.AbilitiesOnStack {
		return false
	}
	if st.ninjutsuOnStack(ap) {
		return true
	}
	if len(ap.Targets) == 0 {
		return false
	}
	src := st.bf[ap.SourceCardID]
	if src == nil {
		return false
	}
	row := activatedRow(src, ap.AbilityIndex)
	if row == nil || row.Label == "" || rowAnswers(row, "pump") {
		return false
	}
	copies := p.cfg.RestacksAcrossCopies
	for _, t := range ap.Targets {
		e := entryAt(row.Purpose, t.Slot)
		if t.Kind != "card" || (!restackPick(e) && (!copies || !restrictionPick(e))) {
			return false
		}
	}
	for i := range st.view.StackItems {
		it := &st.view.StackItems[i]
		if it.Controller == st.me && it.Kind == "activated" && (it.SourceCardID == ap.SourceCardID || copies) &&
			it.Label == row.Label && sameTargets(it.Targets, ap.Targets) {
			return true
		}
	}
	return false
}

// restrictionPick reports whether e only restricts its pick until end of
// turn (Config.RestacksAcrossCopies, #8376): Endbringer's "Target creature
// can't attack or block this turn", a "can't block" clause. A second
// resolution restricts nothing more. A pick whose power or toughness
// changes, by a number or by X, or that is dealt damage, adds up, and is
// left alone.
func restrictionPick(e *protocol.TargetPurposeView) bool {
	if e == nil || e.UntilEndOfTurn != targetHarm || e.Damage != 0 || e.DamageIsX || e.DamagePerTapped != 0 ||
		e.PumpPowerIsX || e.PumpToughnessIsX {
		return false
	}
	return e.Pump == nil || (e.Pump.Power == 0 && e.Pump.Toughness == 0)
}

// grantOnStack reports whether ap activates a row with no picks that
// declares only a combat grant (a keyword or permission for its own
// source, until end of turn), while the bot's own activation of the same
// row of the same source is still on the stack (Config.GrantsOnStack,
// #7353). A keyword does not stack: the first item to resolve gives
// lifelink, and every later one gives nothing, its cost spent. In data36
// (seed 836904 B, turn 9) Aethersphere Harvester's "Pay {E}: This Vehicle
// gains lifelink until end of turn" went 26 times in one declare-attackers
// step, where no pass is on offer and the flat ActivateBase beat the owed
// attacks. That spent 26 energy, and the 26 resolutions after the attacks
// tripped the CR 732 loop breaker, which the table stalled on (#7354). A row that
// also declares a pump is left alone, since a pump adds up.
func (st *state) grantOnStack(ap activateParams) bool {
	if len(ap.Targets) != 0 {
		return false
	}
	src := st.bf[ap.SourceCardID]
	if src == nil {
		return false
	}
	row := activatedRow(src, ap.AbilityIndex)
	if row == nil || row.Label == "" || !rowAnswers(row, "combat_grant") || rowAnswers(row, "pump") {
		return false
	}
	for i := range st.view.StackItems {
		it := &st.view.StackItems[i]
		if it.Controller == st.me && it.Kind == "activated" && it.SourceCardID == ap.SourceCardID &&
			it.Label == row.Label && len(it.Targets) == 0 {
			return true
		}
	}
	return false
}

// ninjutsuOnStack reports whether ap is a ninjutsu (or commander
// ninjutsu) of a Ninja whose own activation of the bot's is already on the
// stack (#6998). The card stays in hand (or the command zone) until the
// first activation resolves (CR 702.49a), so the enumerator offers the
// row again, and the heuristic took it: in passaudit2 Ingenious
// Infiltrator (seed 52806, turn 4) and Fallen Shinobi (52207, turn 11)
// each went twice in one declare-blockers step. The first puts the Ninja
// onto the battlefield; the second finds it gone and does nothing
// (CR 608.2b), but its cost has already returned a second unblocked
// attacker to hand and spent its mana. Another Ninja's ninjutsu is still
// priced as usual.
func (st *state) ninjutsuOnStack(ap activateParams) bool {
	if _, _, ok := st.ninjutsuSource(ap); !ok {
		return false
	}
	for i := range st.view.StackItems {
		it := &st.view.StackItems[i]
		if it.Controller == st.me && it.Kind == "activated" && it.SourceCardID == ap.SourceCardID {
			return true
		}
	}
	return false
}

// restackPick reports whether a second resolution at a pick its entry
// declares adds nothing: no damage, pump or change until end of turn.
func restackPick(e *protocol.TargetPurposeView) bool {
	return e == nil || (e.Damage == 0 && !e.DamageIsX && e.DamagePerTapped == 0 && e.Pump == nil &&
		!e.PumpPowerIsX && !e.PumpToughnessIsX && e.UntilEndOfTurn == "")
}

// rowAnswers reports whether row declares answer a.
func rowAnswers(row *protocol.ActivatedAbilityView, a string) bool {
	if row.Purpose == nil || row.Purpose.Answers == nil {
		return false
	}
	return slices.Contains(*row.Purpose.Answers, a)
}

// sameTargets reports whether a stack item's picks are exactly the move's.
func sameTargets(refs []protocol.TargetRefView, ts []targetRef) bool {
	if len(refs) != len(ts) {
		return false
	}
	ids := make([]string, 0, len(refs))
	for _, r := range refs {
		ids = append(ids, r.ID)
	}
	for _, t := range ts {
		if !slices.Contains(ids, t.ID) {
			return false
		}
	}
	return true
}
