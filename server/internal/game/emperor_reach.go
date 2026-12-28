package game

import (
	"slices"

	"github.com/google/uuid"
)

// emperor_reach.go: the parts of CR 801 that decide what a spell, an
// ability or a source can reach under a limited range of influence (an
// Emperor table, ADR 0250 §11). From the pinned text (CR 2026-09-25):
//
//	801.2   range of influence covers spells, abilities, effects,
//	        damage dealing, attacking, making choices, and winning the
//	        game.
//	801.5a  if a player is asked to choose an object or player, they
//	        must choose one within their range of influence.
//	801.7   a triggered ability doesn't trigger unless its trigger event
//	        happens entirely within the range of influence of its
//	        source's controller.
//	801.10  spells and abilities can't affect objects or players outside
//	        their controller's range of influence. The parts of the
//	        effect that attempt to affect an out-of-range object or
//	        player will do nothing. The rest of the effect will work
//	        normally.
//	801.18  in multiplayer Planechase games, plane and phenomenon cards
//	        are exempt.
//
// Every gate here answers "yes" at a table without a limited range, so
// a free-for-all or Two-Headed Giant game is unchanged by construction.
// A gate only ever refuses what the rules refuse: when it can't tell who
// controls a source (no last-known information, no resolving item), it
// lets the event through, which is the free-for-all reading.

// damageOutOfInfluenceLocked reports whether a damage event is one a
// limited range stops (CR 801.2, 801.10): its source's controller can't
// reach the player dealt damage, or the controller of the permanent
// dealt damage. A plane or phenomenon is exempt (801.18), and so is the
// sandbox's manual damage mark: that is a player's hand on the table,
// not a source dealing damage, and manual control always stays
// available.
//
// Called once per event, as damageThroughReplacementsLocked opens it,
// after prepareDamageEventLocked has moved the source's last-known
// information onto it.
//
// Caller must hold g.mu.
func (g *Game) damageOutOfInfluenceLocked(ev *ReplacementEvent) bool {
	if ev == nil || !g.emperorInPlayLocked() || ev.DamageSource == uuid.Nil {
		return false
	}
	if t := ev.damageTail; t == nil || t.kind == damageTailManualMark {
		return false
	}
	if g.planarCardLocked(ev.DamageSource) != nil {
		return false
	}
	ctrl := uuid.Nil
	if ev.SourceLKI != nil {
		ctrl = ev.SourceLKI.Controller
	}
	if ctrl == uuid.Nil {
		return false
	}
	return !g.reachesLocked(ctrl, ev.DamageTarget)
}

// reachesLocked reports whether player `of` reaches `id`, which names a
// player or a card in any zone (CR 801.2, 801.2d). An ID that is neither
// is reached: the gate refuses only what it can place.
//
// Caller must hold g.mu.
func (g *Game) reachesLocked(of, id uuid.UUID) bool {
	if id == uuid.Nil || !g.emperorInPlayLocked() {
		return true
	}
	if g.playerByIDLocked(id) != nil {
		return g.WithinInfluenceLocked(of, id)
	}
	c, zone := g.findCardAndZoneLocked(id)
	if c == nil {
		return true
	}
	return g.objectWithinInfluenceLocked(of, c, zone)
}

// resolvingControllerLocked is the controller of the spell or ability
// whose resolution is on the Go stack right now, or uuid.Nil outside one
// (the same reading life_instead.go makes). A plane's or phenomenon's
// ability answers uuid.Nil: it is exempt (CR 801.18).
//
// Caller must hold g.mu.
func (g *Game) resolvingControllerLocked() uuid.UUID {
	r := g.resolving
	if g.resolutionDepth <= 0 || r == nil || r.item == nil {
		return uuid.Nil
	}
	if g.planarCardLocked(r.item.SourceCardID) != nil {
		return uuid.Nil
	}
	return r.item.Controller
}

// effectReachesLocked reports whether the resolving spell or ability may
// affect `id`, a player or a card (CR 801.10). Outside a resolution, or
// at a table without a limited range, it always may. The engine's
// fire-and-forget effect entry points ask it, so "destroy all
// creatures", "each player discards a card" or "each player sacrifices a
// creature" does nothing to the players and objects out of range and the
// rest of the effect works normally.
//
// Caller must hold g.mu.
func (g *Game) effectReachesLocked(id uuid.UUID) bool {
	if !g.emperorInPlayLocked() {
		return true
	}
	ctrl := g.resolvingControllerLocked()
	if ctrl == uuid.Nil {
		return true
	}
	return g.reachesLocked(ctrl, id)
}

// effectReachesAllLocked is effectReachesLocked over a list: the IDs the
// resolving effect may affect, in order. The input is returned as it is
// when nothing is filtered.
//
// Caller must hold g.mu.
func (g *Game) effectReachesAllLocked(ids []uuid.UUID) []uuid.UUID {
	if !g.emperorInPlayLocked() || g.resolvingControllerLocked() == uuid.Nil {
		return ids
	}
	out := ids[:0:0]
	for _, id := range ids {
		if g.effectReachesLocked(id) {
			out = append(out, id)
		}
	}
	return out
}

// affectedWithinInfluenceLocked is CR 801.10 for the locked set of a
// continuous effect a spell or ability makes as it resolves ("all
// creatures get -X/-X until end of turn", Toxic Deluge): the members the
// resolving effect may affect (#9146). The set is locked at resolution
// (CR 611.2c), so this is asked once, as the record is registered. The
// input is returned as it is when nothing is filtered.
//
// Caller must hold g.mu.
func (g *Game) affectedWithinInfluenceLocked(set []AffectedObject) []AffectedObject {
	if !g.emperorInPlayLocked() || g.resolvingControllerLocked() == uuid.Nil {
		return set
	}
	out := set[:0:0]
	for _, a := range set {
		if g.effectReachesLocked(a.ID) {
			out = append(out, a)
		}
	}
	return out
}

// continuousEffectReachesLocked is CR 801.10 for a continuous effect
// that picks its objects as each layer pass runs: a static ability ("Creatures
// your opponents control get -2/-2", Elesh Norn, Grand Cenobite) or a
// live-rule record. It affects `target` only when the target is within
// the range of influence of the effect's controller: the source's
// controller, or its owner when it has none. The target is placed with
// its controller, or its owner when it has none, and a battle with its
// protector too (CR 801.2d). Always true at a table without a limited
// range, for a source or target the gate can't place, and for a plane or
// phenomenon (CR 801.18) (#9146).
//
// Caller must hold g.mu (the layer pass does).
func (g *Game) continuousEffectReachesLocked(source, target *Card) bool {
	if g == nil || source == nil || target == nil || !g.emperorInPlayLocked() {
		return true
	}
	ctrl := source.Controller
	if ctrl == uuid.Nil {
		ctrl = source.Owner
	}
	if g.cardWithinInfluenceLocked(ctrl, target) {
		return true
	}
	return g.planarCardLocked(source.InstanceID) != nil
}

// cardWithinInfluenceLocked reports whether the card c is within the
// range of influence of player `of`, placed with its controller, or its
// owner when it has none, and a battle with its protector too (CR
// 801.2d). True at a table without a limited range, and for a player or
// card the gate can't place.
//
// Caller must hold g.mu.
func (g *Game) cardWithinInfluenceLocked(of uuid.UUID, c *Card) bool {
	if c == nil || of == uuid.Nil || !g.emperorInPlayLocked() {
		return true
	}
	holder := c.Controller
	if holder == uuid.Nil {
		holder = c.Owner
	}
	if holder == uuid.Nil || g.WithinInfluenceLocked(of, holder) {
		return true
	}
	return c.ProtectorPlayerID != uuid.Nil && g.WithinInfluenceLocked(of, c.ProtectorPlayerID)
}

// SeesForEffect is CR 801.11 for one object: "If a spell or ability
// requires information from the game, it gets only information from
// within its controller's range of influence. It doesn't see objects or
// events outside its controller's range of influence." It reports
// whether a spell or ability `viewer` controls sees the card c, placed
// as cardWithinInfluenceLocked places it (#9148). A count over the board
// ("for each other creature on the battlefield", Coat of Arms) asks it
// of each card it counts, through effects.CountSeenOnBattlefield. Always
// true at a table without a limited range.
//
// Caller must hold g.mu (a resolution or a layer pass does).
func (g *Game) SeesForEffect(viewer uuid.UUID, c *Card) bool {
	return g.cardWithinInfluenceLocked(viewer, c)
}

// triggerEventInInfluenceLocked reports whether a trigger event happened
// entirely within the range of influence of the source's controller (CR
// 801.7). The event is placed by what it names: its actor, its target
// (a player or an object) and its card. CR 801.7a looks at the game
// state before or after the event as appropriate (603.6, 603.10): a
// permanent that has left the battlefield (EventLTB, which looks back,
// 603.10a) is placed with the player who controlled it as it last existed
// there, so a creature Carissa controls but Alex owns dies within
// Carissa's range, not Alex's (the rule's Extractor Demon example). Any
// other card is placed where it is now, the after-state.
//
// The beginning of a step or phase names no object and is not gated: it
// is an event of the turn, which every player shares.
//
// Caller must hold g.mu.
func (g *Game) triggerEventInInfluenceLocked(ev Event, source Card) bool {
	if !g.emperorInPlayLocked() || ev.Kind == EventStepBegan {
		return true
	}
	ctrl := source.Controller
	if ctrl == uuid.Nil {
		ctrl = source.Owner
	}
	if ctrl == uuid.Nil || g.planarCardLocked(source.InstanceID) != nil {
		return true
	}
	// CR 801.7a (#8523): a permanent changing controller moves out of one
	// player's range of influence and into another's. Its own "when you
	// gain control of ~" or "when you lose control of ~" is about that
	// move: the after-state places it with the player who gained it and
	// the before-state with the player who lost it, and the trigger's
	// controller is that player, so the event is within their range. The
	// other player is where the permanent came from or went to, which
	// the rule's Extractor Demon example leaves out, as it leaves out the
	// graveyard. A control change another permanent watches still names
	// both players and the permanent, so all three must be in range.
	if ev.Kind == EventControlChanged && ev.CardID == source.InstanceID {
		return true
	}
	for _, id := range [...]uuid.UUID{ev.Actor, ev.Target, ev.CardID} {
		if id == source.InstanceID {
			continue
		}
		if id == ev.CardID {
			// CR 801.7a, 603.10a (#9148): a leaves-the-battlefield event
			// looks back in time, so the permanent is placed with the
			// player who controlled it on the battlefield, not with the
			// owner whose graveyard it went to.
			if was, known := ev.LeftUnderControlOf(); known {
				if !g.WithinInfluenceLocked(ctrl, was) {
					return false
				}
				continue
			}
		}
		if !g.reachesLocked(ctrl, id) {
			return false
		}
	}
	return true
}

// chooserReachesAllLocked is CR 801.5a for a "choose a player" or
// "choose a permanent" question: the candidates the chooser may pick,
// those within their range of influence. The input is returned as it is
// at a table without a limited range.
//
// Caller must hold g.mu.
func (g *Game) chooserReachesAllLocked(chooser uuid.UUID, ids []uuid.UUID) []uuid.UUID {
	if !g.emperorInPlayLocked() || chooser == uuid.Nil {
		return ids
	}
	out := ids[:0:0]
	for _, id := range ids {
		if g.reachesLocked(chooser, id) {
			out = append(out, id)
		}
	}
	return out
}

// ClosestDeciderToTheLeftForEffect is CR 801.5c for a question whose
// answer is the player who then makes a choice ("an opponent separates
// those cards into two piles"): "If an effect requires a choice and
// there's no player who can make that choice within its controller's
// range of influence, the closest appropriate player to its controller's
// left makes that choice." `among` is the players the card admits (its
// opponents, say). It answers that closest player when none of them who
// is still in the game is within the controller's range, and uuid.Nil
// otherwise: at a table without a limited range, when someone in range
// can decide (CR 801.5a then has the controller pick among them), or
// when nobody is left to decide at all.
//
// The left is the direction turns pass (CR 809.4: "Turn order goes to
// the players' left"), so the walk follows SeatInTurnOrderForEffect.
//
// Caller must hold g.mu.
func (g *Game) ClosestDeciderToTheLeftForEffect(controller uuid.UUID, among []uuid.UUID) uuid.UUID {
	if !g.emperorInPlayLocked() || controller == uuid.Nil {
		return uuid.Nil
	}
	cp := g.playerByIDLocked(controller)
	if cp == nil {
		return uuid.Nil
	}
	eligible := g.eligibleChosenPlayersLocked(among)
	if len(eligible) == 0 || len(g.chooserReachesAllLocked(controller, eligible)) > 0 {
		return uuid.Nil
	}
	for k := 1; k < len(g.Seats); k++ {
		p := g.Seats[g.SeatInTurnOrderForEffect(cp.Seat, k)]
		if p != nil && slices.Contains(eligible, p.ID) {
			return p.ID
		}
	}
	return uuid.Nil
}

// decidingOpponentsLocked is who may be named as the opponent who makes
// a choice for `controller`'s spell or ability, "an opponent chooses
// one" or "target creature of an opponent's choice": the opponents
// within range (CR 801.5a, GiftOpponentsLocked), or, when none of them
// is, the closest opponent to the controller's left alone (CR 801.5c).
//
// Caller must hold g.mu.
func (g *Game) decidingOpponentsLocked(controller uuid.UUID) []uuid.UUID {
	in := g.GiftOpponentsLocked(controller)
	if len(in) > 0 || !g.emperorInPlayLocked() {
		return in
	}
	var all []uuid.UUID
	for _, p := range g.Seats {
		if p != nil && !p.Eliminated && g.IsOpponent(controller, p.ID) {
			all = append(all, p.ID)
		}
	}
	if d := g.ClosestDeciderToTheLeftForEffect(controller, all); d != uuid.Nil {
		return []uuid.UUID{d}
	}
	return nil
}

// chooserReachesTargetsLocked is CR 801.5a for targets an opponent picks
// for someone else's spell ("of an opponent's choice"): what they pick
// must be within their own range too, as well as the controller's (CR
// 801.4, which the targeting walk already applies). The rule's example
// is Cuombajj Witches. The input is returned as it is at a table
// without a limited range.
//
// Caller must hold g.mu.
func (g *Game) chooserReachesTargetsLocked(chooser uuid.UUID, lt LegalTargets) LegalTargets {
	if !g.emperorInPlayLocked() || chooser == uuid.Nil {
		return lt
	}
	return LegalTargets{
		Players: g.chooserReachesAllLocked(chooser, lt.Players),
		Cards:   g.chooserReachesAllLocked(chooser, lt.Cards),
	}
}

// shieldWithinInfluenceLocked is CR 801.13b for a prevention shield a
// spell or ability made (a scoped record): it prevents damage only where
// its controller's range reaches. A shield that names the source of the
// damage ("prevent all damage a source of your choice would deal")
// affects only a source within range; one that names who is dealt the
// damage ("prevent the next 4 damage that would be dealt to any target")
// affects only a recipient within range; one that names neither ("prevent
// all combat damage that would be dealt this turn", Fog) prevents damage
// only when both are within range. Always true at a table without a
// limited range, for a record with no controller, and for one a plane or
// phenomenon made (CR 801.18).
//
// Caller must hold g.mu.
func (g *Game) shieldWithinInfluenceLocked(e ScopedEffect, m Mod, ev *ReplacementEvent) bool {
	switch {
	case preventsFromASource(m.Kind):
		return g.PreventionReachesForEffect(e.Controller, e.Source.ID, ev, true, false)
	case m.Kind == ModPreventCombatDamage && m.Player == uuid.Nil:
		return g.PreventionReachesForEffect(e.Controller, e.Source.ID, ev, false, false)
	case scopedKindPrevents(m.Kind):
		return g.PreventionReachesForEffect(e.Controller, e.Source.ID, ev, false, true)
	}
	return true
}

// PreventionReachesForEffect is CR 801.13b for one damage event and one
// prevention effect controlled by `controller`, made by `effectSource`'s
// spell or ability (a scoped shield, or a static ability on a permanent:
// the rule's first example is an enchantment's "prevent all damage that
// would be dealt by creatures"). An effect that names the source of the
// damage (namesSource) affects only a source within the controller's
// range; one that names who is dealt it (namesRecipient) affects only a
// recipient within range; one that names both needs both; and one that
// names neither prevents damage only when both are within range. Always
// true at a table without a limited range, for an effect with no
// controller, and for one a plane or phenomenon made (CR 801.18).
//
// Caller must hold g.mu (the AppliesTo of a replacement effect does).
func (g *Game) PreventionReachesForEffect(controller, effectSource uuid.UUID, ev *ReplacementEvent, namesSource, namesRecipient bool) bool {
	if !g.emperorInPlayLocked() || ev == nil || ev.Kind != RepEventDamage || controller == uuid.Nil {
		return true
	}
	if g.planarCardLocked(effectSource) != nil {
		return true
	}
	source := func() bool {
		if ev.SourceLKI != nil && ev.SourceLKI.Controller != uuid.Nil {
			return g.WithinInfluenceLocked(controller, ev.SourceLKI.Controller)
		}
		return g.reachesLocked(controller, ev.DamageSource)
	}
	recipient := func() bool { return g.reachesLocked(controller, ev.DamageTarget) }
	if !namesSource && !namesRecipient {
		return source() && recipient()
	}
	return (!namesSource || source()) && (!namesRecipient || recipient())
}

// PreventionNames is what a prevention static's text names, for CR
// 801.13b: "If a spell or ability creates an effect that prevents damage
// that would be dealt by a source, it can affect only sources within the
// spell or ability's controller's range of influence. If [it] prevents
// damage that would be dealt to a permanent or player, it can affect only
// permanents and players within [that] range. If [it] prevents damage,
// but neither the source nor the would-be recipient of the damage is
// specified, it prevents damage only if both the source and recipient of
// that damage are within [that] range."
type PreventionNames uint8

const (
	// PreventionNamesUndeclared is the zero value: no range is applied.
	// No catalog row is left at it.
	PreventionNamesUndeclared PreventionNames = iota
	// PreventionNamesRecipient is "damage that would be dealt to X":
	// "prevent all damage that would be dealt to this creature", "if a
	// source would deal damage to you".
	PreventionNamesRecipient
	// PreventionNamesSource is "damage that would be dealt by X":
	// "prevent all damage that would be dealt by enchanted creature",
	// "by instant and sorcery spells".
	PreventionNamesSource
	// PreventionNamesBoth is "damage X would deal to Y": "if a creature
	// would deal damage to you", "dealt to this creature by Walls".
	PreventionNamesBoth
	// PreventionNamesNeither is damage with neither named: "prevent all
	// combat damage", which needs both in range.
	PreventionNamesNeither
	// PreventionNamesSourceOrRecipient is "dealt to and dealt by X" (Fog
	// Bank, Gaseous Form): two preventions in one row, one naming the
	// recipient and one the source, so it applies when either the
	// recipient or the source is within range.
	PreventionNamesSourceOrRecipient
	// PreventionNamesGated marks a row whose own AppliesTo already asks
	// PreventionReachesForEffect (the effects.PreventionStatic builder).
	PreventionNamesGated
)

// WithPreventionReach returns the rows with CR 801.13b applied to every
// prevention static that declares what it names (#9147): its AppliesTo
// then also asks whether its controller's range reaches what it names.
// The catalog calls it once, as a card's, a token's or an emblem's rows
// are registered, so every reader of the rows sees the same answer. A
// row with nothing to apply is returned as it is, and so is a slice with
// no such row.
func WithPreventionReach(rows []ReplacementEffect) []ReplacementEffect {
	var out []ReplacementEffect
	for i, r := range rows {
		if !r.Prevention || r.PreventionNames == PreventionNamesUndeclared || r.PreventionNames == PreventionNamesGated {
			continue
		}
		if out == nil {
			out = slices.Clone(rows)
		}
		out[i] = r.withPreventionReach()
	}
	if out == nil {
		return rows
	}
	return out
}

func (r ReplacementEffect) withPreventionReach() ReplacementEffect {
	inner, names := r.AppliesTo, r.PreventionNames
	r.AppliesTo = func(ev *ReplacementEvent, g *Game, src *Card) bool {
		if inner != nil && !inner(ev, g, src) {
			return false
		}
		return g.staticPreventionReachesLocked(names, src, ev)
	}
	return r
}

// staticPreventionReachesLocked is CR 801.13b for a prevention static on
// `src` that names what `names` says. Its controller is the card's
// controller, or its owner when it has none (an emblem, CR 114.2).
//
// Caller must hold g.mu (the AppliesTo of a replacement effect does).
func (g *Game) staticPreventionReachesLocked(names PreventionNames, src *Card, ev *ReplacementEvent) bool {
	if g == nil || src == nil || !g.emperorInPlayLocked() {
		return true
	}
	ctrl := src.Controller
	if ctrl == uuid.Nil {
		ctrl = src.Owner
	}
	switch names {
	case PreventionNamesRecipient:
		return g.PreventionReachesForEffect(ctrl, src.InstanceID, ev, false, true)
	case PreventionNamesSource:
		return g.PreventionReachesForEffect(ctrl, src.InstanceID, ev, true, false)
	case PreventionNamesBoth:
		return g.PreventionReachesForEffect(ctrl, src.InstanceID, ev, true, true)
	case PreventionNamesNeither:
		return g.PreventionReachesForEffect(ctrl, src.InstanceID, ev, false, false)
	case PreventionNamesSourceOrRecipient:
		return g.PreventionReachesForEffect(ctrl, src.InstanceID, ev, true, false) ||
			g.PreventionReachesForEffect(ctrl, src.InstanceID, ev, false, true)
	}
	return true
}
