package game

import (
	"fmt"

	"github.com/google/uuid"
)

// scoped_replacements.go is ADR 0041 phase 3's tier 3b for replacement
// effects (Decision P8, #1497): a replacement effect a resolving spell
// or ability creates (CR 611.2) is a ScopedEffect record, not a
// closure.
//
// WHAT IT REPLACED. `Game.TurnScopedReplacements` was a slice of
// `ReplacementEffect` values — three closures each — emptied wholesale
// at cleanup. A table holding one was not a restore point
// (`ContinuationCensus.TurnScopedReplacements`), an undo could not
// rewind a prevention shield's spent charge (the charge was a variable
// the closure captured), and the Whip of Erebos / unearth redirect
// ended at cleanup whatever had happened to the creature (#1591).
//
// WHAT IT IS NOW. Mod kinds whose reader is the replacement gather
// rather than the layer pass (modKindSpec.reader):
//
//   - preventCombatDamage — Fog, Holy Day, Tangle, Constant Mists, and
//     with Player set, Druid's Deliverance;
//   - preventDamage — Mending Hands' charged shield (CR 615.7);
//   - preventNextFromSource — the Circles of Protection's one-use
//     shield against the next damage from a source (CR 615.8, ADR 0107
//     §6, prevent_next_from_source.go), and its combat-only form,
//     preventNextCombatFromSource (Impulsive Maneuvers, ADR 0108 PR 2);
//   - preventFromSource — Pay No Heed's "all damage a source of your
//     choice would deal this turn" and Healing Grace's charged "next 3
//     damage … by a source of your choice" (ADR 0108 §7,
//     prevent_from_source.go). A charged shield that meets several
//     events of one damage instance is divided by its protected player
//     (divide_shield.go), and so is preventDamage;
//   - gainNoLife — Flames of the Blood Hand (ADR 0107 §5);
//   - exileInsteadOfLeaving — the Whip's and unearth's redirect,
//     INDEFINITE and pinned to the returned object, so it lasts exactly
//     as long as that object is on the battlefield (#1591);
//   - exileInsteadOfYourGraveyard — Yawgmoth's Will (ADR 0108 §4): every
//     card moved or discarded into one player's graveyard this turn;
//   - exileInsteadOfGraveyard — Cosmic Intervention, whose per-card
//     return is a registered delayed-trigger body named by Mod.Then;
//   - exileIfWouldDie — Lava Coil's and Disintegrate's "if it would die
//     this turn, exile it instead", pinned to one object, or Flaying
//     Tendrils' "if a creature would die this turn" over a live scope
//     (ADR 0108 §1, #1886);
//   - multiplyDamage — Insult's "if a source you control would deal
//     damage this turn, it deals double that damage instead", Isengard
//     Unleashed's triple and the "next time" doublers (ADR 0108 §3,
//     #1890, multiply_damage.go);
//   - redirectDamage — Beacon of Destiny's "the next time a source of
//     your choice would deal damage to you this turn, that damage is
//     dealt to this creature instead", Harm's Way's charged "next 2" and
//     Kor Chant's "all damage … this turn" (ADR 0108 §9, #1905,
//     redirect_damage.go). A charged one is divided as a charged shield
//     is (divide_shield.go).
//
// The gather adapts each live record into the ReplacementEffect it
// already consumes, with closures the RUNNING binary builds from the
// record — the same "rebuilt, never persisted" status the layer
// adapter has. Every closure reads the record back through the game it
// is handed, by Seq, at call time: an effect held by an open CR 616
// prompt resolves against whatever the registry says NOW, which is
// what makes a shield spent by an earlier event, a record an undo
// removed, and a redirect whose object has gone all answer "does not
// apply" rather than acting on a stale copy.

// scopedReplacementModStride is how many mods of one record the ID
// encoding can tell apart: ID = base + Seq×stride + mod index. Every
// record the engine writes has one replacement mod; the stride leaves
// room without letting two records' IDs overlap.
const scopedReplacementModStride = 8

// scopedReplacementID mints the ReplacementEffectID for mod `mod` of the
// record with Seq `seq`. ok is false for anything the scheme cannot
// represent — a record with no Seq, a mod past the stride, or a Seq
// large enough to run into the test range.
func scopedReplacementID(seq int64, mod int) (ReplacementEffectID, bool) {
	if seq <= 0 || mod < 0 || mod >= scopedReplacementModStride {
		return 0, false
	}
	span := uint64(testReplacementIDBase - scopedReplacementIDBase)
	if uint64(seq) >= span/scopedReplacementModStride {
		return 0, false
	}
	return scopedReplacementIDBase + ReplacementEffectID(uint64(seq)*scopedReplacementModStride+uint64(mod)), true
}

// decodeScopedReplacementID is scopedReplacementID's exact inverse.
func decodeScopedReplacementID(id ReplacementEffectID) (seq int64, mod int, ok bool) {
	if id < scopedReplacementIDBase || id >= testReplacementIDBase {
		return 0, 0, false
	}
	n := uint64(id - scopedReplacementIDBase)
	seq, mod = int64(n/scopedReplacementModStride), int(n%scopedReplacementModStride)
	if seq <= 0 {
		return 0, 0, false
	}
	return seq, mod, true
}

// scopedEffectIndexBySeqLocked finds the live record with Seq `seq`.
// Caller must hold g.mu.
func (g *Game) scopedEffectIndexBySeqLocked(seq int64) (int, bool) {
	if seq <= 0 {
		return -1, false
	}
	for i := range g.ScopedEffects {
		if g.ScopedEffects[i].Seq == seq {
			return i, true
		}
	}
	return -1, false
}

// scopedReplacementModLocked is the live record and mod an adapted
// closure names, or false when the record is gone (swept, spent, undone)
// or no longer holds a replacement mod of that kind at that index.
// Caller must hold g.mu.
func (g *Game) scopedReplacementModLocked(seq int64, mod int, kind ModKind) (ScopedEffect, Mod, bool) {
	i, ok := g.scopedEffectIndexBySeqLocked(seq)
	if !ok {
		return ScopedEffect{}, Mod{}, false
	}
	e := g.ScopedEffects[i]
	if mod < 0 || mod >= len(e.Mods) || e.Mods[mod].Kind != kind {
		return ScopedEffect{}, Mod{}, false
	}
	return e, e.Mods[mod], true
}

// replacementModProblem is registration's check on a replacement mod's
// parameters — "" when there is none. Registration panics on a problem,
// as it does on an unknown kind: every caller is an engine function
// below, and a bad parameter is a programming error in it.
func replacementModProblem(m Mod) string {
	switch m.Kind {
	case ModPreventDamage, ModPreventCombatDamage:
		if m.Kind == ModPreventDamage && m.Amount < 1 {
			return fmt.Sprintf("a preventDamage shield needs a charge of at least 1, got %d", m.Amount)
		}
		if m.Then != "" && !KnownEffectBody(m.Then) {
			return fmt.Sprintf("%s names follow-up body %q, which is not registered", m.Kind, m.Then)
		}
	case ModDamageRemovesCounters:
		// S82: Soul Echo (budgeted_shields.go).
		return damageRemovesCountersModProblem(m)
	case ModNextDamageInstead:
		// S82: Kill-Suit Cultist (next_damage_instead.go).
		return nextDamageInsteadModProblem(m)
	case ModExileInsteadOfGraveyard:
		if m.Then == "" || !KnownEffectBody(m.Then) {
			return fmt.Sprintf("exileInsteadOfGraveyard names delayed-trigger body %q, which is not registered", m.Then)
		}
	case ModGainNoLife:
		if m.Player == uuid.Nil {
			return "a gainNoLife replacement names no player"
		}
	case ModRollExtraDieIgnoreOne:
		// #4307: Squid Fire Knight's sticker names the player who rolls.
		if m.Player == uuid.Nil {
			return "a rollExtraDieIgnoreOne replacement names no player"
		}
	case ModRollTwoSummedNext:
		// S9-03: The Big Idea names the player who rolls.
		if m.Player == uuid.Nil {
			return "a rollTwoSummedNext replacement names no player"
		}
	case ModNextDrawExileTopPlay:
		// #5875: Urabrask, Heretic Praetor names the player who draws.
		if m.Player == uuid.Nil {
			return "a nextDrawExileTopPlay replacement names no player"
		}
	case ModNextDrawInstead:
		// #5641: Aladdin's Lamp and Ring of Ma'rûf name the player who draws
		// and a registered body.
		if m.Player == uuid.Nil {
			return "a nextDrawInstead replacement names no player"
		}
		if !KnownNextDrawBody(m.Then) {
			return fmt.Sprintf("nextDrawInstead names body %q, which is not registered", m.Then)
		}
	case ModDrawsGoToController:
		// #5612: Plagiarize names the player whose draws are skipped.
		if m.Player == uuid.Nil {
			return "a drawsGoToController replacement names no player"
		}
	case ModDrawsDoubled:
		// S10-18: Syr Acha names the player whose draws are doubled.
		if m.Player == uuid.Nil {
			return "a drawsDoubled replacement names no player"
		}
	case ModNextDrawFromLinkedPile:
		// S82: Mangara's Tome names the drawer and the pile's object.
		if m.Player == uuid.Nil || len(m.Objects) == 0 {
			return "a nextDrawFromLinkedPile replacement names no player or no pile"
		}
	case ModOneMoreCounter:
		// #4973: Brad Boimler names whose permanents get the extra counter.
		if m.Player == uuid.Nil {
			return "a oneMoreCounter replacement names no player"
		}
	case ModOneMorePlusOneCounter:
		// #5235: Prairie Dog names who puts the counters.
		if m.Player == uuid.Nil {
			return "a oneMorePlusOneCounter replacement names no player"
		}
	case ModMultiplyTokens:
		// #5368: Kaya, Geist Hunter names whose tokens are multiplied.
		if m.Player == uuid.Nil || m.Amount < 2 {
			return "a multiplyTokens replacement names no player or a factor below 2"
		}
	case ModRedirectTokens:
		// Crafty Cutpurse names who the tokens are redirected to.
		if m.Player == uuid.Nil {
			return "a redirectTokens replacement names no player"
		}
	case ModLandManaIsColor:
		// #1997: Hall of Gemstone's chosen colour.
		return landManaColorProblem(m)
	case ModAttackingDoesntTap:
		// S82: Johan (attacking_doesnt_tap.go), a rules gate checked here
		// as False Dawn's spend grant is.
		return attackingDoesntTapModProblem(m)
	case ModCantBecomeTapped:
		// S11-06: Ood Sphere (cant_become_tapped.go), a rules gate.
		return cantBecomeTappedModProblem(m)
	case ModManaYouAddIsColor, ModSpendColorAsAnyColor, ModLandManaIsTypeForPlayer:
		// S82: False Dawn (mana_color_replacement.go); the spend grant is
		// a rules gate, checked here with its sibling.
		return playerColorModProblem(m)
	case ModLandManaOfChosenColor:
		if m.Player == uuid.Nil {
			return "a landManaOfChosenColor replacement names no player"
		}
	case ModNonbasicLandManaColorless:
		// Pale Moon: no parameters.
	case ModLandManaWhiteToColorless:
		// Quarum Trench Gnomes: no parameters; the land is the record's Affected.
	case ModLandSubtypeManaColorless:
		if len(m.Subtypes) != 1 {
			return "a landSubtypeManaColorless replacement names no single land type"
		}
	case ModExileInsteadOfYourGraveyard:
		if m.Player == uuid.Nil {
			return "an exileInsteadOfYourGraveyard replacement names no player"
		}
	case ModBottomInsteadOfYourGraveyardOrExile:
		if m.Player == uuid.Nil {
			return "a bottomInsteadOfYourGraveyardOrExile replacement names no player"
		}
	case ModNextEntersAsCopies:
		// #6160: Mystic Reflection names the creature to copy.
		return nextEntersAsCopiesModProblem(m)
	case ModPermanentsEnterTapped:
		// #6147: a card-type filter naming a non-permanent type.
		return permanentsEnterTappedModProblem(m)
	case ModCreaturesEnterWithPlusOneCounter:
		// #5521: Combine Guildmage names the player whose creatures grow.
		return creaturesEnterWithPlusOneCounterModProblem(m)
	}
	return ""
}

var (
	watchDamage   = []EventKind{EventDealDamage}
	watchZoneMove = []EventKind{EventZoneMove}
	watchLife     = []EventKind{EventChangeLife}
	// watchRollDie is a dice roll instruction (RepEventRollDice, #4307).
	watchRollDie = []EventKind{EventRollDie}
	// watchDraw is a card draw (RepEventDraw, #5875).
	watchDraw = []EventKind{EventDrawCard}
	// watchMoveOrDiscard is "from anywhere": a discard is its own
	// replacement window (RepEventDiscard, #650), not a RepEventMove.
	watchMoveOrDiscard = []EventKind{EventZoneMove, EventDiscardCard}
)

// scopedReplacementWatches is the watch key of a replacement kind — the
// pre-filter the gather applies before it builds anything.
func scopedReplacementWatches(kind ModKind) []EventKind {
	switch kind {
	case ModPreventCombatDamage, ModPreventDamage, ModPreventNextFromSource, ModPreventNextCombatFromSource, ModMultiplyDamage,
		ModPreventFromSource, ModRedirectDamage, ModAddDamage, ModDamageRemovesCounters, ModSetDamage, ModNextDamageInstead:
		return watchDamage
	case ModExileInsteadOfLeaving, ModExileInsteadOfGraveyard, ModExileIfWouldDie, ModExileUncastCreatures,
		ModExileUncastCreaturesAndTokens:
		return watchZoneMove
	case ModGainNoLife:
		return watchLife
	case ModRollExtraDieIgnoreOne, ModEachRollExtraDieIgnoreOne, ModRollTwoSummedNext:
		return watchRollDie
	case ModNextDrawExileTopPlay, ModNextDrawInstead, ModNextDrawFromLinkedPile, ModDrawsGoToController, ModDrawsDoubled:
		return watchDraw
	case ModOneMoreCounter, ModOneMorePlusOneCounter:
		return watchCounterPlaced
	case ModMultiplyTokens, ModRedirectTokens:
		return []EventKind{EventTokenCreated}
	case ModExileInsteadOfYourGraveyard, ModBottomInsteadOfYourGraveyardOrExile:
		return watchMoveOrDiscard
	case ModShuffleInsteadOfEnteringFromExile:
		return watchZoneMove
	case ModCreaturesEnterTappedForOpponents, ModPermanentsEnterTapped, ModCreaturesEnterUnderYourControl,
		ModCreaturesEnterWithPlusOneCounter:
		// #5521 (Combine Guildmage) watches an entry too.
		// #6260 (Gather Specimens) watches an entry too.
		// #6093: Cone of Cold's timed enters-tapped replacement; #6147,
		// its "this turn" sibling.
		return watchZoneMove
	case ModNextEntersAsCopies:
		// #6160: Mystic Reflection's one-shot entry copy.
		return watchZoneMove
	case ModNextDestroyRemovesDamage:
		// S82: Pyramids' one-shot destruction replacement.
		return watchZoneMove
	case ModLandManaIsColor, ModLandManaOfChosenColor, ModNonbasicLandManaColorless, ModLandSubtypeManaColorless, ModManaYouAddIsColor,
		ModLandManaWhiteToColorless, ModLandManaIsTypeForPlayer:
		return watchManaAdded
	}
	return nil
}

// ---------------------------------------------------------------
// Registration — the only writers of these kinds
// ---------------------------------------------------------------

// PreventCombatDamageThisTurnForEffect is "prevent all combat damage
// that would be dealt this turn" (CR 615.1, Fog) — or, with `player`
// set, "… that would be dealt to <player> this turn" (Druid's
// Deliverance). Non-combat damage is untouched. Reports whether a
// record was written.
//
// Caller must hold g.mu (write) — every caller is a resolving effect.
func (g *Game) PreventCombatDamageThisTurnForEffect(sourceID, player uuid.UUID, label string) bool {
	return g.PreventCombatDamageThenThisTurnForEffect(sourceID, player, ShieldFollowUp{}, label)
}

// ShieldFollowUp is a ModPreventDamage or ModPreventCombatDamage shield's
// CR 615.5 additional effect (ADR 0108 owner decision 2): "you gain life
// equal to the damage prevented this way" (Candles' Glow), "for each 1
// damage prevented this way, put a +1/+1 counter on that creature" (Test
// of Faith), "deals that much damage to any target" (Acolyte's Reward).
// It is owed once per shield and damage instance, through the queue every
// prevention follow-up shares (PreventionFollowUp), and under damage that
// can't be prevented it runs with nothing prevented (CR 615.12). The zero
// value is no follow-up.
type ShieldFollowUp struct {
	// Controller is "you": the follow-up's controller.
	Controller uuid.UUID
	// Body is the follow-up, a registered body.
	Body BodyRef
	// To is the player or permanent the follow-up deals its damage to,
	// chosen as the shield was made; uuid.Nil is none. A permanent is
	// pinned to the object it is now (CR 400.7).
	To uuid.UUID
}

// mod writes the follow-up onto a shield's mod. A To naming a permanent
// that is not on the battlefield is left off: the shield is still made,
// and its follow-up has nothing to deal damage to.
//
// Caller must hold g.mu.
func (f ShieldFollowUp) mod(g *Game, m *Mod) {
	m.Then = f.Body.key
	if f.Body.key == "" || f.To == uuid.Nil {
		return
	}
	if g.playerByIDLocked(f.To) != nil {
		m.To = []ObjectRef{{ID: f.To}}
		return
	}
	if c := findBattlefieldCard(g, f.To); c != nil {
		m.To = []ObjectRef{{ID: f.To, Epoch: c.ObjectEpoch}}
	}
}

// PreventCombatDamageThenThisTurnForEffect is PreventCombatDamageThisTurn
// with a CR 615.5 follow-up (Inkshield: "For each 1 damage prevented this
// way, create a 2/1 … Inkling"). The record's controller is the
// follow-up's.
//
// Caller must hold g.mu (write).
func (g *Game) PreventCombatDamageThenThisTurnForEffect(sourceID, player uuid.UUID, then ShieldFollowUp, label string) bool {
	m := Mod{Kind: ModPreventCombatDamage, Player: player}
	then.mod(g, &m)
	return g.RegisterScopedRuleEffectForEffect(sourceID, ScopeGame, then.Controller,
		[]Mod{m}, g.UntilEndOfTurnDuration(), label)
}

// PreventNextDamageThisTurnForEffect is the charged shield (CR 615.7):
// "prevent the next `amount` damage that would be dealt to <target>
// this turn". `target` is a player or a permanent. A shield on a
// permanent is pinned to that object (CR 400.7), so it neither follows
// a flicker nor outlives the permanent. Registers nothing for a charge
// below 1 or a target that is neither a player nor a permanent.
//
// Caller must hold g.mu (write).
func (g *Game) PreventNextDamageThisTurnForEffect(sourceID, target uuid.UUID, amount int, combatOnly bool, label string) bool {
	return g.PreventNextDamageThenThisTurnForEffect(sourceID, target, amount, combatOnly, ShieldFollowUp{}, label)
}

// PreventNextDamageThenThisTurnForEffect is PreventNextDamageThisTurn
// with a CR 615.5 follow-up, owed with what the charge prevented from
// each damage instance (Test of Faith, Temper, Sacred Boon, Vengeful
// Archon). The record's controller is the follow-up's.
//
// Caller must hold g.mu (write).
func (g *Game) PreventNextDamageThenThisTurnForEffect(sourceID, target uuid.UUID, amount int, combatOnly bool, then ShieldFollowUp, label string) bool {
	if target == uuid.Nil || amount < 1 {
		return false
	}
	m := Mod{Kind: ModPreventDamage, Amount: amount, CombatOnly: combatOnly}
	then.mod(g, &m)
	d := g.UntilEndOfTurnDuration()
	if g.playerByIDLocked(target) != nil {
		m.Player = target
		return g.RegisterScopedRuleEffectForEffect(sourceID, ScopeGame, then.Controller, []Mod{m}, d, label)
	}
	affected := g.PinnedObjectsLocked(target)
	if len(affected) == 0 {
		return false
	}
	return g.appendScopedEffectLocked(sourceID, affected, ScopeNone, then.Controller, []Mod{m},
		g.PinnedTo(d, target), label, timeNowUnixNano())
}

// ExileInsteadOfLeavingBattlefieldForEffect is "if it would leave the
// battlefield, exile it instead of putting it anywhere else" on the one
// permanent `cardID` (Whip of Erebos, unearth — CR 702.84a).
// `controller` controls the replacement effect.
//
// The duration is INDEFINITE and pinned to the object (#1591): the
// printed clause has no duration, so it lasts exactly as long as that
// object is on the battlefield — past cleanup too, when the end-step
// exile was countered. Registers nothing for a card that is not on the
// battlefield.
//
// Caller must hold g.mu (write).
func (g *Game) ExileInsteadOfLeavingBattlefieldForEffect(sourceID, cardID, controller uuid.UUID, label string) bool {
	affected := g.PinnedObjectsLocked(cardID)
	if len(affected) == 0 {
		return false
	}
	return g.appendScopedEffectLocked(sourceID, affected, ScopeNone, controller,
		[]Mod{{Kind: ModExileInsteadOfLeaving}}, g.PinnedTo(IndefiniteDuration(), cardID),
		label, timeNowUnixNano())
}

// ExileInsteadOfGraveyardThisTurnForEffect is "if a permanent you
// control would be put into a graveyard from the battlefield this turn,
// exile it instead" (Cosmic Intervention), with `then` — a registered
// delayed-trigger body — scheduled at the next end step for each card
// it redirects, carrying that card. "You" is `controller`, and the set
// is read live, so a permanent that enters after the spell resolved is
// saved too (a replacement effect is not a characteristic, so CR 611.2c
// does not lock it).
//
// Caller must hold g.mu (write).
func (g *Game) ExileInsteadOfGraveyardThisTurnForEffect(sourceID, controller uuid.UUID, then BodyRef, label string) bool {
	if then.key == "" {
		effectKeyFault(fmt.Sprintf("game: %q exiles instead of the graveyard with no delayed-trigger body — dropped", label))
		return false
	}
	return g.RegisterScopedRuleEffectForEffect(sourceID, ScopeYourPermanents, controller,
		[]Mod{{Kind: ModExileInsteadOfGraveyard, Then: then.key}}, g.UntilEndOfTurnDuration(), label)
}

// ExileIfItWouldDieThisTurnForEffect is "if that creature would die
// this turn, exile it instead" on the one permanent `cardID` (ADR 0108
// §1, #1886; CR 614.1a, 700.4): Lava Coil, Disintegrate, Bleed Dry, and
// — registered from the damage's continuation — Demonfire's "a creature
// dealt damage this way". The record is pinned to the object (CR 400.7)
// and lasts until cleanup (CR 514.2), so a creature that is flickered
// comes back free of it. `controller` controls the replacement effect;
// uuid.Nil reads it off the source. Registers nothing for a card that is
// not on the battlefield.
//
// Caller must hold g.mu (write).
func (g *Game) ExileIfItWouldDieThisTurnForEffect(sourceID, cardID, controller uuid.UUID, label string) bool {
	affected := g.PinnedObjectsLocked(cardID)
	if len(affected) == 0 {
		return false
	}
	return g.appendScopedEffectLocked(sourceID, affected, ScopeNone, controller,
		[]Mod{{Kind: ModExileIfWouldDie}}, g.PinnedTo(g.UntilEndOfTurnDuration(), cardID),
		label, timeNowUnixNano())
}

// ExileIfItWouldDieThisTurnLinkedForEffect is ExileIfItWouldDieThisTurnForEffect
// with the exile linked to the source OBJECT `source` (CR 607.2a): "If the
// creature you don't control would die this turn, exile it instead" on Gut,
// Fanatical Priestess, whose specialized cards read "a creature card exiled
// with this creature" (S7-07, #6479). The record's source is `source`, so
// the card lands in exile with Card.ExiledWith naming that object. A
// source that left and came back is a new object with no claim on the card
// (CR 400.7).
//
// Caller must hold g.mu (write).
func (g *Game) ExileIfItWouldDieThisTurnLinkedForEffect(source ObjectRef, cardID, controller uuid.UUID, label string) bool {
	affected := g.PinnedObjectsLocked(cardID)
	if len(affected) == 0 {
		return false
	}
	e := g.buildScopedEffectLocked(source.ID, affected, ScopeNone, controller,
		[]Mod{{Kind: ModExileIfWouldDie, ExileLinked: true}}, g.PinnedTo(g.UntilEndOfTurnDuration(), cardID),
		label, timeNowUnixNano())
	// The object the ability was of, not whatever has its ID now.
	e.Source.Epoch = source.Epoch
	g.appendBuiltScopedEffectLocked(e)
	return true
}

// exileLinkedModProblem is the registration and restore check for
// Mod.ExileLinked: only ModExileIfWouldDie reads it. "" when sound.
func exileLinkedModProblem(m Mod) string {
	if m.ExileLinked && m.Kind != ModExileIfWouldDie {
		return fmt.Sprintf("a %s mod carries exileLinked, which only exileIfWouldDie reads", m.Kind)
	}
	return ""
}

// ExileIfCreaturesWouldDieThisTurnForEffect is "if a creature would die
// this turn, exile it instead" over a live set (ADR 0108 §1; CR 611.2c:
// the effect changes no characteristic, so it reaches a creature that
// was not there when it began): ScopeCreatures for every creature
// (Flaying Tendrils, Malicious Malfunction), ScopeOpponentsCreatures for
// "a creature an opponent controls" (Malicious Eclipse), the opponents
// being `controller`'s. Whether the permanent is a creature, and who
// controls it, is read as it would die. Reports false, registering
// nothing, for any other scope.
//
// Caller must hold g.mu (write).
func (g *Game) ExileIfCreaturesWouldDieThisTurnForEffect(sourceID, controller uuid.UUID, scope AffectedScope, label string) bool {
	if scope != ScopeCreatures && scope != ScopeOpponentsCreatures {
		return false
	}
	return g.RegisterScopedRuleEffectForEffect(sourceID, scope, controller,
		[]Mod{{Kind: ModExileIfWouldDie}}, g.UntilEndOfTurnDuration(), label)
}

// exileIfWouldDieAppliesLocked is ModExileIfWouldDie's AppliesTo: a move
// from the battlefield to a graveyard (CR 700.4's "dies") of a permanent
// the record covers. The permanent is judged as it is before the move —
// the window runs while it is still on the battlefield — so a pinned
// record matches the same object only (CR 400.7) and a scoped one reads
// its type and controller then. A dealt-damage-by record (#1946,
// Runesword) asks whether the creature is one its dealer damaged.
//
// Caller must hold g.mu.
func exileIfWouldDieAppliesLocked(g *Game, e ScopedEffect, m Mod, ev *ReplacementEvent) bool {
	if ev.Kind != RepEventMove || ev.OldZone != ZoneBattlefield || ev.NewZone != ZoneGraveyard {
		return false
	}
	if e.Scope == ScopeNone {
		return scopedAffectsLiveObjectLocked(g, e, ev.CardID)
	}
	if e.Scope == ScopeDealtDamageBy {
		return g.dealtDamageByModCoversLocked(m, findBattlefieldCard(g, ev.CardID))
	}
	c := findBattlefieldCard(g, ev.CardID)
	return c != nil && scopePredicate(e.Scope, e.Controller)(c, g, nil)
}

// ExileIfItWouldDieLabels lists the labels of the live records pinned to
// the permanent `cardID` that would exile it instead if it died now,
// oldest first — the chip on the permanent (ADR 0108 §1 decision 6). A
// record over a live scope (Flaying Tendrils) is the game banner's line
// instead (ExileIfCreaturesWouldDieThisTurnLabels), not a chip on every
// creature. Empty for nearly every permanent.
//
// Caller must hold g.mu (read or write).
func (g *Game) ExileIfItWouldDieLabels(cardID uuid.UUID) []string {
	var out []string
	for i := range g.ScopedEffects {
		e := &g.ScopedEffects[i]
		if e.Scope == ScopeNone && scopedEffectHasMod(e, ModExileIfWouldDie) && scopedAffectsLiveObjectLocked(g, *e, cardID) {
			out = append(out, scopedEffectDisplayName(e))
		}
		// #1946: Runesword's record is about the creatures one object
		// damaged, so it is a chip on each of them, not a banner.
		if e.Scope == ScopeDealtDamageBy && g.dealtDamageByRecordCoversLocked(e, ModExileIfWouldDie, findBattlefieldCard(g, cardID)) {
			out = append(out, scopedEffectDisplayName(e))
		}
	}
	return out
}

// ExileIfCreaturesWouldDieThisTurnLabels lists the live scoped "if a
// creature would die this turn, exile it instead" records, oldest first
// — the game banner's line (ADR 0108 §1 decision 6).
//
// Caller must hold g.mu (read or write).
func (g *Game) ExileIfCreaturesWouldDieThisTurnLabels() []string {
	var out []string
	for i := range g.ScopedEffects {
		e := &g.ScopedEffects[i]
		if e.Scope == ScopeNone || e.Scope == ScopeDealtDamageBy || !scopedEffectHasMod(e, ModExileIfWouldDie) {
			continue
		}
		out = append(out, scopedEffectDisplayName(e))
	}
	return out
}

// scopedEffectDisplayName is what the table is shown for a record: the
// name of the card that made it, or its label.
func scopedEffectDisplayName(e *ScopedEffect) string {
	if e.SourceName != "" {
		return e.SourceName
	}
	return e.Label
}

// ExileInsteadOfYourGraveyardThisTurnForEffect is "if a card would be
// put into your graveyard from anywhere this turn, exile that card
// instead" (CR 614.1a, Yawgmoth's Will). `player` is "you" and the
// graveyard owner the clause names. The record is a game-wide one with
// no object pinned: it covers a card from any zone, the resolving
// spell itself included, and a token never (a token is not a card).
//
// Caller must hold g.mu (write) — every caller is a resolving effect.
func (g *Game) ExileInsteadOfYourGraveyardThisTurnForEffect(sourceID, player uuid.UUID, label string) bool {
	if g.playerByIDLocked(player) == nil {
		return false
	}
	return g.RegisterScopedRuleEffectForEffect(sourceID, ScopeGame, uuid.Nil,
		[]Mod{{Kind: ModExileInsteadOfYourGraveyard, Player: player}}, g.UntilEndOfTurnDuration(), label)
}

// BottomInsteadOfYourGraveyardOrExileThisTurnForEffect is "if a card would be put into your
// graveyard or exile from anywhere this turn, put it on the bottom of your library instead"
// (CR 614.1a, Yawgmoth's Testament). `player` is "you". The record is game-wide with no object
// pinned, like Yawgmoth's Will's.
//
// Caller must hold g.mu (write) — every caller is a resolving effect.
func (g *Game) BottomInsteadOfYourGraveyardOrExileThisTurnForEffect(sourceID, player uuid.UUID, label string) bool {
	if g.playerByIDLocked(player) == nil {
		return false
	}
	return g.RegisterScopedRuleEffectForEffect(sourceID, ScopeGame, uuid.Nil,
		[]Mod{{Kind: ModBottomInsteadOfYourGraveyardOrExile, Player: player}}, g.UntilEndOfTurnDuration(), label)
}

// ShuffleInsteadOfEnteringFromExileThisTurnForEffect is Don't Blink's "until
// end of turn, if one or more creatures would enter from exile or after
// being cast from exile, their owners shuffle them into their libraries
// instead" (CR 614.1a). The record is game-wide with no object pinned.
//
// Caller must hold g.mu (write) — every caller is a resolving effect.
func (g *Game) ShuffleInsteadOfEnteringFromExileThisTurnForEffect(sourceID uuid.UUID, label string) bool {
	return g.RegisterScopedRuleEffectForEffect(sourceID, ScopeGame, uuid.Nil,
		[]Mod{{Kind: ModShuffleInsteadOfEnteringFromExile}}, g.UntilEndOfTurnDuration(), label)
}

// shuffleInsteadOfEnteringFromExileAppliesLocked is the kind's test: a
// creature card moving onto the battlefield out of exile, or the creature
// spell that was cast from exile as it resolves. Not a token, and not a
// card that is entering as a copy of something else (its characteristics
// as it enters are the copy's).
//
// Caller must hold g.mu.
func shuffleInsteadOfEnteringFromExileAppliesLocked(g *Game, ev *ReplacementEvent) bool {
	if ev.Kind != RepEventMove || ev.NewZone != ZoneBattlefield || ev.Canceled {
		return false
	}
	fromExile := ev.OldZone == ZoneExile
	if ev.stackItem != nil && !ev.stackItem.IsCopy && ev.stackItem.CastFromZone == ZoneExile {
		fromExile = true
	}
	if !fromExile {
		return false
	}
	c, ok := g.LookupCardForEffect(ev.CardID)
	return ok && !c.IsToken() && c.IsCreature()
}

// ---------------------------------------------------------------
// The gather adapter
// ---------------------------------------------------------------

// gatherScopedReplacementsLocked appends every scoped replacement that
// applies to ev and has not applied to it yet. Called from
// gatherActiveReplacementsLocked, between the catalog and the test
// registries. Caller must hold g.mu.
func (g *Game) gatherScopedReplacementsLocked(ev *ReplacementEvent, applied map[ReplacementEffectID]bool, out []activeReplacement) []activeReplacement {
	for i := range g.ScopedEffects {
		e := &g.ScopedEffects[i]
		if e.Seq == 0 {
			continue
		}
		for j, m := range e.Mods {
			if modKinds[m.Kind].reader != readerReplacement {
				continue
			}
			if !eventKindMatches(scopedReplacementWatches(m.Kind), ev.Kind) {
				continue
			}
			id, ok := scopedReplacementID(e.Seq, j)
			if !ok || applied[id] {
				continue
			}
			if !scopedReplacementAppliesLocked(g, *e, j, m, ev) {
				continue
			}
			a := activeReplacement{effect: scopedReplacementEffect(e.Seq, j, m.Kind, e.Label), id: id}
			// #7932: Fog, Take the Bait.
			a.effect.PreventsAll = scopedShieldPreventsAll(m)
			if m.Kind == ModRedirectDamage {
				// ADR 0108 §9: a redirection declares itself one, so
				// "can't be dealt instead" stops it (settleUnpreventable
				// Locked). Eye for an Eye's shape deals nothing instead
				// (§9 decision 3) and does not.
				a.effect.RedirectsDamage = redirectsAnywhere(m)
				// #2056: "you may have that damage dealt to you instead"
				// (Blood of the Martyr) is a "may" its controller answers
				// for this event (offerOptionalReplacementLocked), asked
				// once per event (CR 614.5).
				a.effect.Optional = m.Optional
			}
			if m.Kind == ModAddDamage {
				// #4468: two additions on one event commute (+X+Y is
				// +Y+X), so no order is asked between them; beside a
				// multiplier or a prevention shield it still is.
				a.identity = replacementIdentity{card: "scoped:" + string(m.Kind)}
			}
			if m.Kind == ModSetDamage {
				// S82: two settings to the same N (two Equal Treatments)
				// commute — the second changes nothing — so no order is
				// asked between them; beside an adder, a multiplier or a
				// prevention shield it still is.
				a.identity = replacementIdentity{card: fmt.Sprintf("scoped:%s:%d", m.Kind, m.Amount)}
			}
			if m.Kind == ModMultiplyDamage {
				// Two multipliers on one event (two Insults, an Insult and
				// an Isengard) commute — ×2×3 is ×3×2 — so CR 616 has one
				// answer and no order is asked between them (the Insult //
				// Injury ruling: two Insults are ×4). Beside a prevention
				// shield or a static doubler the order is still asked.
				a.identity = replacementIdentity{card: "scoped:" + string(m.Kind)}
			}
			if m.Kind == ModDrawsDoubled {
				// S10-18: two doublings of one draw commute (×2×2 either
				// way), so CR 616 has one answer and no order is asked
				// between them, as two Thought Reflections (#792).
				a.identity = replacementIdentity{card: "scoped:" + string(m.Kind)}
			}
			if m.Kind == ModExileIfWouldDie {
				// Two "exile it instead" records on one dying creature
				// (two Lava Coils, whoever cast them) are one
				// modification: either order exiles it, so CR 616 has
				// one answer and no prompt is asked (sameModification,
				// #792). The controller is left out on purpose — it
				// changes nothing about the result.
				a.identity = replacementIdentity{card: "scoped:" + string(m.Kind)}
				// S7-07: a linked one exiles the card WITH its source, so
				// two linked to different objects differ, and the CR 616
				// order is asked.
				if m.ExileLinked {
					a.identity = replacementIdentity{card: "scoped:" + string(m.Kind) + ":" + e.Source.ID.String()}
				}
			}
			out = append(out, a)
		}
	}
	return out
}

// scopedReplacementLabelLocked is the prompt label of a scoped
// replacement's ID, "" when it no longer resolves. Caller must hold g.mu.
func (g *Game) scopedReplacementLabelLocked(id ReplacementEffectID) string {
	seq, _, ok := decodeScopedReplacementID(id)
	if !ok {
		return ""
	}
	i, ok := g.scopedEffectIndexBySeqLocked(seq)
	if !ok {
		return ""
	}
	return g.ScopedEffects[i].Label
}

// scopedReplacementsWatchLocked reports whether any live scoped
// replacement watches `kind` — producesManaReplacementsExistLocked's
// cheap gate. Caller must hold g.mu.
func (g *Game) scopedReplacementsWatchLocked(kind ReplacementEventKind) bool {
	for i := range g.ScopedEffects {
		for _, m := range g.ScopedEffects[i].Mods {
			if modKinds[m.Kind].reader == readerReplacement && eventKindMatches(scopedReplacementWatches(m.Kind), kind) {
				return true
			}
		}
	}
	return false
}

// scopedManaRaisingReplacementsLocked is scopedReplacementsWatchLocked
// for RepEventProduceMana asked about the amount alone (#7794): a mod
// that only recolours a production or makes less of it is skipped, and
// any other mod that watches one counts. Caller must hold g.mu.
func (g *Game) scopedManaRaisingReplacementsLocked() bool {
	for i := range g.ScopedEffects {
		for _, m := range g.ScopedEffects[i].Mods {
			if modKinds[m.Kind].reader == readerReplacement && eventKindMatches(scopedReplacementWatches(m.Kind), RepEventProduceMana) &&
				!scopedManaModNeverMore(m.Kind) {
				return true
			}
		}
	}
	return false
}

// scopedManaModNeverMore reports whether a scoped production mod never
// raises the amount of mana an event holds: every one of them today
// recolours it (Hall of Gemstone, False Dawn, Deep Water, Pale Moon,
// Quarum Trench Gnomes) or makes it one mana of a chosen colour.
func scopedManaModNeverMore(kind ModKind) bool {
	switch kind {
	case ModLandManaIsColor, ModLandManaOfChosenColor, ModNonbasicLandManaColorless, ModLandSubtypeManaColorless, ModManaYouAddIsColor,
		ModLandManaWhiteToColorless, ModLandManaIsTypeForPlayer:
		return true
	}
	return false
}

// scopedReplacementEffect is the ReplacementEffect the gather hands the
// pipeline for mod `mod` of record `seq`. Every closure re-reads the
// record through the game it is handed (see the file comment); nothing
// is captured but the record's name and the kind.
func scopedReplacementEffect(seq int64, mod int, kind ModKind, label string) ReplacementEffect {
	eff := ReplacementEffect{
		Watches: scopedReplacementWatches(kind),
		// CR 615.1a: the three damage shields say "prevent", so CR 615.12
		// reads them (unpreventable_damage.go). The two exile
		// redirects and "gains no life instead" are replacements.
		Prevention: scopedKindPrevents(kind),
		// CR 616.1b: a change of the entering controller is applied
		// before the window's other effects (#6260). Crafty Cutpurse's
		// ruling says the same of whose control a token is created under:
		// an opponent's Anointed Procession doesn't double what you take.
		ChangesEntryController: kind == ModCreaturesEnterUnderYourControl || kind == ModRedirectTokens,
		// CR 616.1c: Mystic Reflection's copy comes next (#8182).
		EntersAsCopy: kind == ModNextEntersAsCopies,
		AppliesTo: func(ev *ReplacementEvent, g *Game, _ *Card) bool {
			e, m, ok := g.scopedReplacementModLocked(seq, mod, kind)
			return ok && scopedReplacementAppliesLocked(g, e, mod, m, ev)
		},
		Replace: func(ev *ReplacementEvent, g *Game, _ *Card) error {
			e, m, ok := g.scopedReplacementModLocked(seq, mod, kind)
			if !ok {
				return nil
			}
			return g.applyScopedReplacementLocked(e, mod, m, ev)
		},
		Controller: func(ev *ReplacementEvent, g *Game, _ *Card) uuid.UUID {
			if kind == ModRedirectDamage {
				// #2056: an optional redirection's "you may" is its
				// record's controller's to answer
				// (optionalReplacementChooserLocked reads this). The CR
				// 616 ordering is still the affected player's: a damage
				// event names its chooser itself (affectedPlayerForEvent).
				if e, m, ok := g.scopedReplacementModLocked(seq, mod, kind); ok && m.Optional {
					return e.Controller
				}
			}
			switch kind {
			case ModPreventCombatDamage, ModPreventDamage, ModPreventNextFromSource, ModPreventNextCombatFromSource,
				ModPreventFromSource, ModRedirectDamage, ModDamageRemovesCounters,
				// #4307: the roller orders dice replacements (CR 616.1).
				ModRollExtraDieIgnoreOne, ModEachRollExtraDieIgnoreOne, ModRollTwoSummedNext,
				// #5875: and the drawer draw replacements.
				ModNextDrawExileTopPlay, ModNextDrawInstead, ModNextDrawFromLinkedPile, ModDrawsGoToController,
				// S10-18: Syr Acha's turn-long doubling.
				ModDrawsDoubled:
				// CR 616.1 gives the ordering choice to the AFFECTED
				// player — whoever is being dealt the damage — so a
				// prevention shield or a redirection reports no
				// controller (S17's Fog).
				return uuid.Nil
			}
			if kind == ModNonbasicLandManaColorless || kind == ModLandSubtypeManaColorless || kind == ModLandManaWhiteToColorless {
				// Pale Moon reaches every player's lands: the one whose land
				// is making the mana orders it (CR 616.1).
				return ev.ManaPlayer
			}
			e, _, ok := g.scopedReplacementModLocked(seq, mod, kind)
			if !ok {
				return uuid.Nil
			}
			if kind == ModExileInsteadOfYourGraveyard || kind == ModBottomInsteadOfYourGraveyardOrExile {
				// CR 616.1: the affected object's controller orders the
				// replacements — its owner when it has no controller
				// (every zone but the battlefield, where the two agree).
				if c, found := g.LookupCardForEffect(ev.CardID); found {
					return c.Controller
				}
			}
			return e.Controller
		},
		Label: label,
	}
	if kind == ModNextDrawExileTopPlay {
		// #5875: the draw is replaced by a body that runs once the
		// window has settled (draw_instead.go); Replace above still runs
		// as it applies, to spend the record.
		eff.DrawInstead = nextDrawExileTopInstead
	}
	if kind == ModNextDrawInstead {
		// #5641: the same, with the body the record names.
		eff.DrawInstead = nextDrawInsteadRun
	}
	if kind == ModNextDrawFromLinkedPile {
		// S82: Mangara's Tome, the same shape (next_draw_linked_pile.go).
		eff.DrawInstead = nextDrawFromPileInstead
	}
	return eff
}

// scopedKindPrevents reports whether a replacement kind is a CR 615
// prevention effect.
func scopedKindPrevents(kind ModKind) bool {
	return kind == ModPreventCombatDamage || kind == ModPreventDamage || preventsFromASource(kind)
}

// scopedShieldPreventsAll reports whether a shield's record is a plain
// "prevent all" of the damage it covers (ReplacementEffect.PreventsAll):
// one of the two standing kinds, with no charge, no random amount and no
// additional effect. A next-time shield is not one: it is used up.
func scopedShieldPreventsAll(m Mod) bool {
	return (m.Kind == ModPreventCombatDamage || m.Kind == ModPreventFromSource) &&
		m.Amount == 0 && m.EachRandomUpTo == 0 && m.Then == ""
}

// scopedReplacementAppliesLocked is the AppliesTo of mod `mod` of record
// e: the kind's own test (scopedReplacementMeetsLocked) and, for a
// CR 615.7 charged shield, the division its protected player made when
// it met several events of one damage instance (divide_shield.go).
// Caller must hold g.mu.
func scopedReplacementAppliesLocked(g *Game, e ScopedEffect, mod int, m Mod, ev *ReplacementEvent) bool {
	// ADR 0108 amendment 2026-10-07 (#2027): a replacement whose duration
	// is a condition or a combat is over the moment that stops being
	// true (CR 611.2b), not at the next layer pass that would sweep the
	// record. A Saga that has just left, or an end of combat step that
	// has just ended, must not shield one more event in between. The
	// other kinds are swept at their own boundaries, as before.
	if (e.Duration.Kind == ForAsLongAs || e.Duration.Kind == UntilEndOfCombat) && g.durationExpiredLocked(e.Duration, false) {
		return false
	}
	if !scopedReplacementMeetsLocked(g, e, m, ev) {
		return false
	}
	// CR 801.13b (ADR 0250 §11): under a limited range a shield prevents
	// only the damage its controller's range reaches.
	if scopedKindPrevents(m.Kind) && !g.shieldWithinInfluenceLocked(e, m, ev) {
		return false
	}
	if _, charged := g.chargedShieldChargeLocked(m); charged {
		return g.chargedShieldOpenToLocked(e.Seq, mod, ev)
	}
	return true
}

// scopedReplacementMeetsLocked is each kind's own applicability. Caller
// must hold g.mu.
func scopedReplacementMeetsLocked(g *Game, e ScopedEffect, m Mod, ev *ReplacementEvent) bool {
	switch m.Kind {
	case ModPreventCombatDamage:
		// Non-combat damage is untouched: ReplacementEvent.IsCombatDamage
		// is set by the combat-damage resolver and by nothing else.
		return ev.Kind == RepEventDamage && ev.IsCombatDamage &&
			(m.Player == uuid.Nil || ev.DamageTarget == m.Player)
	case ModPreventDamage:
		if ev.Kind != RepEventDamage || m.Amount < 1 {
			return false
		}
		if m.CombatOnly && !ev.IsCombatDamage {
			return false
		}
		if e.Scope == ScopeGame {
			return m.Player != uuid.Nil && ev.DamageTarget == m.Player
		}
		return scopedAffectsLiveObjectLocked(g, e, ev.DamageTarget)
	case ModExileInsteadOfLeaving:
		// `NewZone != ZoneExile` is what stops the effect replacing its
		// own result — CR 614.5 forbids it anyway, and it would be an
		// infinite loop if it did not.
		return ev.Kind == RepEventMove && ev.OldZone == ZoneBattlefield && ev.NewZone != ZoneExile &&
			scopedAffectsLiveObjectLocked(g, e, ev.CardID)
	case ModExileInsteadOfGraveyard:
		if ev.Kind != RepEventMove || ev.OldZone != ZoneBattlefield || ev.NewZone != ZoneGraveyard {
			return false
		}
		c, ok := g.LookupCardForEffect(ev.CardID)
		return ok && c.Controller == e.Controller
	case ModExileInsteadOfYourGraveyard:
		if (ev.Kind != RepEventMove && ev.Kind != RepEventDiscard) || ev.NewZone != ZoneGraveyard {
			return false
		}
		c, ok := g.LookupCardForEffect(ev.CardID)
		if !ok || c.IsToken() {
			return false
		}
		// The graveyard a card goes to is its owner's.
		dest := ev.NewZoneOwner
		if dest == uuid.Nil {
			dest = c.Owner
		}
		return dest == m.Player
	case ModBottomInsteadOfYourGraveyardOrExile:
		if (ev.Kind != RepEventMove && ev.Kind != RepEventDiscard) || (ev.NewZone != ZoneGraveyard && ev.NewZone != ZoneExile) {
			return false
		}
		c, ok := g.LookupCardForEffect(ev.CardID)
		if !ok || c.IsToken() {
			return false
		}
		if ev.NewZone == ZoneExile {
			// Exile is shared: the card's owner is the "your" of "a card you own".
			return c.Owner == m.Player
		}
		dest := ev.NewZoneOwner
		if dest == uuid.Nil {
			dest = c.Owner
		}
		return dest == m.Player
	case ModShuffleInsteadOfEnteringFromExile:
		return shuffleInsteadOfEnteringFromExileAppliesLocked(g, ev)
	case ModCreaturesEnterTappedForOpponents:
		return creaturesEnterTappedForOpponentsAppliesLocked(g, e, ev)
	case ModExileUncastCreatures:
		return exileUncastCreaturesAppliesLocked(g, ev)
	case ModExileUncastCreaturesAndTokens:
		return exileUncastCreaturesAndTokensAppliesLocked(g, ev)
	case ModCreaturesEnterUnderYourControl:
		return creaturesEnterUnderYourControlAppliesLocked(g, e, ev)
	case ModNextEntersAsCopies:
		return nextEntersAsCopiesAppliesLocked(g, m, ev)
	case ModPermanentsEnterTapped:
		return permanentsEnterTappedAppliesLocked(g, m, ev)
	case ModCreaturesEnterWithPlusOneCounter:
		return creaturesEnterWithPlusOneCounterAppliesLocked(g, m, ev)
	case ModGainNoLife:
		// CR 119.10: "if a player would gain life" — a positive change
		// only. A gain of 0 is no life gain event at all.
		return ev.Kind == RepEventLife && ev.LifeDelta > 0 && ev.LifePlayer == m.Player
	case ModRollExtraDieIgnoreOne:
		return rollExtraDieAppliesLocked(m, ev)
	case ModEachRollExtraDieIgnoreOne:
		return ev.Kind == RepEventRollDice && ev.RollCount > 0
	case ModRollTwoSummedNext:
		return rollTwoSummedAppliesLocked(m, ev)
	case ModNextDrawExileTopPlay:
		return nextDrawExileTopAppliesLocked(m, ev)
	case ModNextDrawInstead:
		return nextDrawInsteadAppliesLocked(m, ev)
	case ModNextDrawFromLinkedPile:
		return nextDrawFromPileAppliesLocked(m, ev)
	case ModDrawsGoToController:
		return drawsGoToControllerAppliesLocked(m, ev)
	case ModDrawsDoubled:
		return drawsDoubledAppliesLocked(m, ev)
	case ModOneMoreCounter:
		return oneMoreCounterAppliesLocked(g, m, ev)
	case ModOneMorePlusOneCounter:
		return oneMorePlusOneCounterAppliesLocked(g, m, ev)
	case ModMultiplyTokens:
		return multiplyTokensAppliesLocked(m, ev)
	case ModRedirectTokens:
		return redirectTokensAppliesLocked(g, m, ev)
	case ModLandManaIsColor:
		return landManaColorAppliesLocked(g, m, ev)
	case ModLandManaOfChosenColor:
		return landManaOfChosenColorAppliesLocked(g, m, ev)
	case ModManaYouAddIsColor:
		return manaYouAddIsColorAppliesLocked(g, m, ev)
	case ModLandManaIsTypeForPlayer:
		return landManaIsTypeForPlayerAppliesLocked(g, m, ev)
	case ModNonbasicLandManaColorless:
		return nonbasicLandManaColorlessAppliesLocked(g, m, ev)
	case ModLandSubtypeManaColorless:
		return landSubtypeManaColorlessAppliesLocked(g, m, ev)
	case ModLandManaWhiteToColorless:
		return landManaWhiteToColorlessAppliesLocked(g, e, ev)
	case ModExileIfWouldDie:
		return exileIfWouldDieAppliesLocked(g, e, m, ev)
	case ModNextDestroyRemovesDamage:
		return nextDestroyRemovesDamageAppliesLocked(g, e, ev)
	case ModPreventNextFromSource, ModPreventNextCombatFromSource:
		return g.nextFromSourceAppliesLocked(e, m, ev)
	case ModPreventFromSource:
		return g.fromSourceMeetsLocked(e, m, ev)
	case ModMultiplyDamage:
		return g.multiplyDamageAppliesLocked(e, m, ev)
	case ModAddDamage:
		return g.addDamageAppliesLocked(e, m, ev)
	case ModSetDamage:
		return g.setDamageAppliesLocked(e, m, ev)
	case ModNextDamageInstead:
		return nextDamageInsteadAppliesLocked(g, e, m, ev)
	case ModRedirectDamage:
		return g.redirectDamageAppliesLocked(e, m, ev)
	case ModDamageRemovesCounters:
		return g.damageRemovesCountersAppliesLocked(m, ev)
	}
	return false
}

// scopedAffectsLiveObjectLocked reports whether the object `id` is a
// member of e's pinned set NOW: the same instance, still the object
// that carried the pinned entry stamp (CR 400.7). The card is read
// wherever it is — a battlefield exit is judged before the move, while
// the permanent still carries its stamp.
func scopedAffectsLiveObjectLocked(g *Game, e ScopedEffect, id uuid.UUID) bool {
	if id == uuid.Nil || len(e.Affected) == 0 {
		return false
	}
	c, ok := g.LookupCardForEffect(id)
	if !ok {
		return false
	}
	return affectedPredicate(e.Affected)(&c, g, nil)
}

// applyScopedReplacementLocked is the Replace of each kind. Caller must
// hold g.mu (write).
func (g *Game) applyScopedReplacementLocked(e ScopedEffect, mod int, m Mod, ev *ReplacementEvent) error {
	switch m.Kind {
	case ModPreventCombatDamage:
		// ADR 0108 owner decision 2: the follow-up (Inkshield) is owed
		// with the whole event.
		damage := ev.DamageAmount
		ev.Cancel()
		g.queuePreventionFollowUpLocked(e, m, ev, damage, damage)
	case ModPreventNextFromSource, ModPreventNextCombatFromSource:
		g.applyNextFromSourceLocked(e, mod, m, ev)
	case ModPreventFromSource:
		g.applyFromSourceLocked(e, mod, m, ev)
	case ModMultiplyDamage:
		g.applyMultiplyDamageLocked(e, mod, m, ev)
	case ModAddDamage:
		applyAddDamageLocked(m, ev)
	case ModSetDamage:
		applySetDamageLocked(m, ev)
	case ModNextDamageInstead:
		g.applyNextDamageInsteadLocked(e, mod, m, ev)
	case ModRedirectDamage:
		g.applyRedirectDamageLocked(e, mod, m, ev)
	case ModDamageRemovesCounters:
		g.applyDamageRemovesCountersLocked(e, mod, m, ev)
	case ModPreventDamage:
		// CR 615.7's arithmetic, not "cancel if the shield covers any
		// of it": a 4-point shield facing 6 damage prevents 4 and lets
		// 2 through; facing 3 it prevents all 3 and keeps 1 — or, when
		// the protected player divided it among one instance's events
		// (ADR 0108 owner decision 1), the share they gave this one. Its
		// follow-up (ADR 0108 owner decision 2) is owed with what the
		// charge prevented, out of the damage the event carried.
		damage := ev.DamageAmount
		prevented := g.applyChargedShieldLocked(e, mod, m, ev)
		g.queuePreventionFollowUpLocked(e, m, ev, prevented, damage)
	case ModExileInsteadOfLeaving:
		ev.NewZone = ZoneExile
	case ModExileIfWouldDie, ModExileInsteadOfYourGraveyard, ModExileUncastCreatures, ModExileUncastCreaturesAndTokens:
		// "Exile it instead". For exileIfWouldDie the move still leaves
		// the battlefield, so leaves-the-battlefield triggers see it, but
		// it is not a death (CR 700.4), so no "dies" trigger does. A
		// commander may still go to the command zone (CR 903.9a), through
		// the engine's own path.
		ev.NewZone = ZoneExile
		ev.NewZoneOwner = uuid.Nil
		// S7-07: "exiled with" the record's source object (CR 607.2a).
		if m.ExileLinked && e.Source.ID != uuid.Nil {
			ev.ExiledWith = PermissionCardRef(e.Source)
		}
	case ModBottomInsteadOfYourGraveyardOrExile:
		// "Put it on the bottom of your library instead": the card goes to its OWNER's library
		// (CR 400.3), placed at the bottom once the move has landed.
		ev.NewZone = ZoneLibrary
		ev.NewZoneOwner = uuid.Nil
		ev.PutOnLibraryBottom = true
	case ModShuffleInsteadOfEnteringFromExile:
		// "Their owners shuffle them into their libraries instead": the
		// card goes to its OWNER's library, which is then shuffled
		// (ShuffleDestinationLibrary, as Darksteel Colossus does).
		ev.NewZone = ZoneLibrary
		ev.NewZoneOwner = uuid.Nil
		ev.ShuffleDestinationLibrary = true
	case ModCreaturesEnterUnderYourControl:
		// #6260: "it enters under your control instead" (CR 614.12,
		// CR 110.2a's "unless the effect states otherwise").
		g.setEntryControllerLocked(ev, e.Controller, e.Controller)
	case ModCreaturesEnterTappedForOpponents, ModPermanentsEnterTapped:
		// "Enter tapped" (CR 614.1c): the permanent is tapped as it
		// enters, so nothing sees it untapped.
		ev.EntersTapped = true
	case ModCreaturesEnterWithPlusOneCounter:
		// #5521: "enters with an additional +1/+1 counter" (CR 614.1c).
		n := m.Amount
		if n < 1 {
			n = 1
		}
		ev.AddCounterAtETB(CounterPlusOne, n)
	case ModNextEntersAsCopies:
		// #6160: "they enter as copies of the chosen creature" (CR 707.2,
		// 614.1c), landed by the entry path before any event.
		g.applyNextEntersAsCopiesLocked(e, mod, m, ev)
	case ModNextDestroyRemovesDamage:
		// S82: Pyramids' "remove all damage marked on it instead" (CR
		// 614.1a, 120.6).
		g.applyNextDestroyRemovesDamageLocked(e, mod, ev)
	case ModGainNoLife:
		// "That player gains no life instead": CR 614.10's null
		// replacement. No EventChangeLife, so "whenever you gain life"
		// sees nothing.
		ev.Cancel()
	case ModRollExtraDieIgnoreOne:
		g.applyRollExtraDieLocked(e, ev)
	case ModEachRollExtraDieIgnoreOne:
		applyEachRollExtraDie(e, ev)
	case ModRollTwoSummedNext:
		g.applyRollTwoSummedLocked(e, ev)
	case ModNextDrawExileTopPlay:
		g.applyNextDrawExileTopLocked(e, ev)
	case ModNextDrawInstead:
		g.applyNextDrawInsteadLocked(e, ev)
	case ModNextDrawFromLinkedPile:
		g.applyNextDrawFromPileLocked(e, m, ev)
	case ModDrawsGoToController:
		// "That player skips that draw and you draw a card": the draw is
		// the record's controller's.
		ev.DrawPlayer = e.Controller
	case ModDrawsDoubled:
		// "Draw two cards instead": the count the event carries, doubled,
		// as DrawBecomes composes (CR 616.1).
		ev.DrawCount *= 2
	case ModOneMoreCounter, ModOneMorePlusOneCounter:
		// "That many plus one": one window per kind, so one more each.
		ev.CounterDelta++
	case ModMultiplyTokens:
		// "Twice that many of those tokens": ×Amount, one window per record.
		ev.MultiplyTokens(m.Amount)
	case ModRedirectTokens:
		// "Created under your control instead".
		ev.TokenController = m.Player
		ev.Actor = m.Player
	case ModLandManaIsColor, ModManaYouAddIsColor:
		// #1997: every coloured mana becomes the chosen colour; S82's
		// False Dawn the same for every spell and ability you control.
		applyLandManaColorLocked(m, ev)
	case ModLandManaIsTypeForPlayer:
		// S82: Deep Water, every type, colourless included (CR 106.1b).
		applyLandManaIsTypeLocked(m, ev)
	case ModLandManaOfChosenColor:
		// #6210: one mana of the colour chosen at the tap.
		ev.ManaColors = []string{ManaOfChosenColor}
	case ModNonbasicLandManaColorless, ModLandSubtypeManaColorless:
		// Pale Moon, Chaos Moon: every mana of the production is colourless.
		applyNonbasicLandManaColorlessLocked(ev)
	case ModLandManaWhiteToColorless:
		// Quarum Trench Gnomes: each white mana of the production is colourless.
		applyLandManaWhiteToColorlessLocked(ev)
	case ModExileInsteadOfGraveyard:
		ev.NewZone = ZoneExile
		ev.NewZoneOwner = uuid.Nil
		label := e.Label
		if e.SourceName != "" {
			label = e.SourceName + " — return the exiled permanent"
		}
		// One delayed trigger per redirected card, because the
		// replacement fires once per move event — a wrath is one
		// event per creature.
		g.ScheduleDelayedTriggerForEffect(DelayedTrigger{
			Controller:   e.Controller,
			SourceCardID: e.Source.ID,
			Label:        label,
			At:           StepEnd,
			Cards:        []uuid.UUID{ev.CardID},
			Body:         BodyRef{key: m.Then},
			Params:       EffectParams{Objects: g.pinExiledNextLocked(m.Then, ev.CardID)},
		})
	}
	return nil
}

// setShieldChargeLocked writes a prevention shield's new charge — the
// one change a record ever sees (ADR 0041 P8). COPY ON WRITE: the
// registry slice and the record's Mods are both rebuilt, never written
// in place, because a clone taken before the damage shares them and
// must keep the old charge (an undo rewinds it). A shield with no
// charge left is removed. Caller must hold g.mu (write).
func (g *Game) setShieldChargeLocked(seq int64, mod int, left int) {
	i, ok := g.scopedEffectIndexBySeqLocked(seq)
	if !ok {
		return
	}
	rec := g.ScopedEffects[i]
	next := make([]ScopedEffect, 0, len(g.ScopedEffects))
	next = append(next, g.ScopedEffects[:i]...)
	if left > 0 || len(rec.Mods) > 1 {
		rec.Mods = cloneMods(rec.Mods)
		rec.Mods[mod].Amount = left
		next = append(next, rec)
	}
	next = append(next, g.ScopedEffects[i+1:]...)
	if len(next) == 0 {
		next = nil
	}
	g.ScopedEffects = next
}

// maxScopedEffectSeq is the largest Seq among the records — what restore
// sets Game.scopedEffectSeq to.
func maxScopedEffectSeq(records []ScopedEffect) int64 {
	var n int64
	for i := range records {
		if records[i].Seq > n {
			n = records[i].Seq
		}
	}
	return n
}
