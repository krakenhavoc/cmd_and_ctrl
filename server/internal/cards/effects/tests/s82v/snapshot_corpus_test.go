package testss82v

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"flag"
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	cardsco "github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/cards/co"
	cardsmi "github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/cards/mi"
	cardsn "github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/cards/n"
	cardssh "github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/cards/sh"
	cardssy "github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/cards/sy"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// snapshot_corpus_test.go is #522's compatibility guard: the test that
// decodes a snapshot this binary did not write.
//
// The round-trip tests in internal/game have the same binary on both
// sides, so a renamed mirror field, a changed unit or a repurposed key
// passes them all while yesterday's restore point decodes into today's
// binary as a zero value. This file restores a COMMITTED corpus of
// restore points on every CI run:
//
//	internal/game/testdata/snapshots/v<N>/*.json   generated, one frozen set per schema version
//	internal/game/testdata/snapshots/real/*.json   scrubbed real files from cmd-dev (cmd/snapshotscrub)
//
// It lives in the effects package, not in internal/game, because a
// fixture holds tokens, a Clone, an Equipment and a planeswalker, and
// restoring those means rebuilding their abilities from the real
// catalog — which internal/game cannot import.
//
// For every fixture it checks, in order:
//
//  1. no card comes back with fewer catalog abilities than the file
//     recorded (the #522 parity check, GameSnapshot.AbilityShortfalls);
//  2. RestoreStrict accepts it;
//  3. every key and value in the fixture is still in a fresh capture of
//     the restored game (corpusSubset). A key this binary no longer
//     reads — renamed, removed, retyped — is gone from the recapture,
//     and that is the failure. New keys in the recapture are fine;
//  4. the restored game round-trips exactly through this binary;
//  5. it is a working game: layers recompute and it accepts an action.
//
// Fixtures are APPEND-ONLY. Each generated file is written once, by
// TestWriteSnapshotCorpus, and never regenerated (a later board under
// the same version may ADD a file, never change one): rewriting a
// fixture to make this test pass converts the guard back into the
// comment it replaced (ADR 0044 decision 7). A schema bump gets a NEW
// directory; the old ones stay and keep being restored.

var writeCorpus = flag.Bool("write-corpus", false,
	"write the generated snapshot fixtures for the current SnapshotSchemaVersion (TestWriteSnapshotCorpus)")

// corpusRoot is the fixture corpus, in the game package's testdata
// because the files are game.GameSnapshot's on-disk format.
var corpusRoot = filepath.Join("..", "..", "..", "..", "game", "testdata", "snapshots")

// corpusFile is the restore-point envelope ws writes to
// <dataDir>/restore/<id>.json, so a real file drops straight in.
type corpusFile struct {
	Seq      uint64             `json:"seq"`
	Snapshot *game.GameSnapshot `json:"snapshot"`
}

// corpusEpoch is every wall-clock time in a generated fixture.
var corpusEpoch = time.Date(2026, 9, 24, 0, 0, 0, 0, time.UTC)

// corpusMigrations lists, per schema version K, the JSON paths a
// fixture written BELOW K may legitimately disagree on after a restore
// — the paths K's migration rewrites. A bump that migrates a field adds
// its paths here, with the reason, in the same change; nothing else
// may. Paths are normalised: indices become [] and UUID map keys {}.
var corpusMigrations = map[int]map[string]string{}

// corpusIgnored are paths no fixture is held to, and why.
var corpusIgnored = map[string]string{
	".takenAt":      "capture metadata, not game state",
	".schema":       "the one field a fixture is expected to disagree on once the version moves",
	".layerVersion": "restore advances it by one so the first read recomputes the layers",
}

// corpusIgnoredLeaves are keys ignored wherever they appear. All three
// measure the running binary's CATALOG, not the game: a build that adds
// an ability to a card changes them legitimately. The parity check is
// what holds them to anything, and it only objects to FEWER.
var corpusIgnoredLeaves = map[string]string{
	"catalogAbilities":      "a measurement of the catalog; checked by AbilityShortfalls",
	"manaAbilityCount":      "a measurement of the catalog; checked by AbilityShortfalls",
	"activatedAbilityCount": "a measurement of the catalog; checked by AbilityShortfalls",
}

// ---------------------------------------------------------------
// The scripted boards
// ---------------------------------------------------------------

type corpusBoard struct {
	name  string
	build func(t *testing.T) *game.Game
}

const (
	corpusElspethOracle = "05e6b243-48a6-4a42-bc5f-413441de9c33"
	corpusCollarOracle  = "f5f4dd28-f4ae-4d39-b9b8-6ebfd63c93fe"
)

// corpusBoards is the generated half of the corpus. A board added here
// is written as a NEW file in the current version's set, or in the next
// version's; a file already written is never touched.
//
// #4943: a spell cast or a land played as a player's own action opens its
// own event batch now (CR 601.2a, 116.2a), so every board that casts or
// plays one logs later batch numbers than the file it wrote: a history
// this engine no longer makes. Each such board's earlier file stays and is
// still restored; the same board is a new file, named with the suffix
// _cast_batch.
func corpusBoards() []corpusBoard {
	return []corpusBoard{
		{"fresh", func(t *testing.T) *game.Game { return effectstest.NewCorpusGame(t) }},
		{"tokens", corpusTokens},
		{"counters_planeswalker", corpusCountersAndPlaneswalker},
		{"commanders", corpusCommanders},
		{"face_down", corpusFaceDown},
		{"attached", corpusAttached},
		{"combat", corpusCombat},
		{"clone_cast_batch", corpusClone},
		// v7 (#1497): ADR 0041 phase 3's data-backed scoped effects.
		{"control", corpusControl},
		{"amass", corpusAmass},
		{"scoped_effect_kinds", corpusScopedEffectKinds},
		{"mass_diminish_cast_batch", corpusMassDiminish},
		// v7, added by tier 2 (#1497) as new files: delayed triggers as data.
		// #5276: the board that wrote earthbend.json earthbent without
		// announcing it, a history this engine no longer makes (an
		// earthbend raises EventEarthbend as its return trigger is
		// created, CR 701.66b). The file stays and is still restored;
		// the same board is a new file.
		{"earthbend_announced", corpusEarthbend},
		// #3942: the board that wrote suspend_haste.json logged a counter
		// placement with no placer, a history this engine no longer
		// makes (every placement names who put the counters). The file
		// stays and is still restored; the same board is a new file.
		// #4250: and the board that wrote suspend_haste_counter_placer.json
		// cast the card after the last-counter trigger had finished
		// resolving, a history this engine no longer makes (the cast is
		// made inside that resolution, CR 608.2g, so it is logged before
		// the trigger's "resolution finished"). That file stays and is
		// still restored; the same board is a new file.
		{"suspend_haste_cast_during_resolution", corpusSuspendHaste},
		// v7, added by the #1568 review as new files: params, condParams
		// and a fired keyed item on disk.
		{"queued_mana_drain", corpusQueuedManaDrain},
		{"queued_doublecast", corpusQueuedDoublecast},
		{"fired_arcane_denial", corpusFiredArcaneDenial},
		// v7, added by tier 3a (#1497) as new files: until-end-of-turn
		// effects, which only became restore points with it.
		{"until_eot_pump_cast_batch", corpusUntilEOTPump},
		{"crewed_vehicle", corpusCrewedVehicleAsFrozen},
		// Added by #3545 (ADR 0186 §2) as a new file: the same crew
		// activation, now that the payment loop also emits
		// EventCrewedVehicle after each creature's tap, so the event log
		// carries one more entry than crewed_vehicle's frozen one.
		{"crewed_vehicle_event", corpusCrewedVehicleEventAsFrozen},
		// Added by #5671 (CR 702.122e) as a new file: the same crew
		// activation, now that the crew ability's resolution also emits
		// EventBecameCrewed and writes TurnTally.BecameCrewed, so the
		// event log carries one more entry than crewed_vehicle_event's
		// frozen one.
		{"crewed_vehicle_became_crewed", corpusCrewedVehicle},
		// v7, added by ADR 0093 PR 4 (#1584) as a new file: duration
		// grants — the grantAbilities mod on disk.
		{"duration_grants_cast_batch", corpusDurationGrants},
		// v7, added by tier 4-0 (#1497) as a new file: a CR 603.12
		// reflexive trigger on the stack, its target already chosen —
		// a keyed stack item whose clause is re-derived from its Body
		// rather than carried as a captured closure.
		// #2494: the board that wrote reflexive_trigger.json asked the
		// parent's "you may" before the stack, a history this engine no
		// longer makes (the question now pauses the parent's
		// resolution, one more event). The file stays and is still
		// restored; the same board, built the CR 603.5 way, is a new
		// file.
		{"reflexive_trigger_asked_at_resolution", corpusReflexiveTrigger},
		// v7, added by tier 4's first slice (#1497, ADR 0041 P9) as new
		// files: a stamped activated ability waiting on the stack (an
		// own row and a granted row), and a countered spell's last-known
		// information, which the snapshot carries from this slice on.
		{"activated_on_stack", corpusActivatedOnStack},
		{"granted_activated_on_stack", corpusGrantedActivatedOnStack},
		{"countered_spell_lki_cast_batch", corpusCounteredSpellLKI},
		// v7, added by tier 3b-1 (#1497) as new files: replacement
		// effects a spell creates, which only became restore points with
		// it — the replacement mods, ScopeGame, ScopeYourPermanents,
		// seq, amount and then on disk.
		{"fog_cast_batch", corpusFog},
		// #2047: the board that wrote mending_hands_partial.json prevented damage
		// without announcing it; a prevention that prevents something
		// now emits EventDamagePrevented (CR 615.13), one more event in
		// the log. The file stays and is still restored; the same board
		// is a new file.
		{"mending_hands_partial_announced_cast_batch", corpusMendingHandsPartial},
		{"whip_redirect", corpusWhipRedirect},
		{"cosmic_intervention_cast_batch", corpusCosmicIntervention},
		// v7, added by tier 3b-2 (#1497) as new files: block-rule
		// effects a spell or ability creates, which only became restore
		// points with it — the cantBeBlockedExceptBy and
		// limitBlockersPerDefender mods, and Text, on disk.
		{"gingerbrute", corpusGingerbrute},
		// #8879: Mirri's "this combat" now ends with the combat, so the
		// live card builds the second board; the first stays as frozen.
		{"mirri_limit", corpusMirriLimitAsFrozen},
		{"mirri_limit_this_combat", corpusMirriLimit},
		// v7, added by #1650 as a new file: a restriction whose
		// affected set is a live rule — addRestrictions under the
		// creaturesWithoutFlying scope on disk.
		{"falter_cast_batch", corpusFalter},
		// v7, added by #1651: a hexproof waiver under the live
		// opponentsAndTheirCreatures scope, and a cantHaveKeywords record
		// pinned to an opponent's creature. Written by #1707's v7
		// regeneration (ADR 0044's 2026-09-28 #1698 amendment).
		{"detection_tower", corpusDetectionTower},
		{"arcane_lighthouse", corpusArcaneLighthouse},
		// v7, added by tier 4's second slice (#1497, ADR 0041 P9) as new
		// files: declared triggered abilities waiting to resolve, named
		// by their catalog row — a card's own row, a granted bundle's,
		// a token's, an emblem's, a modal one, one whose clause is
		// built from the trigger context, and a storm trigger over a
		// countered spell's last-known information.
		{"etb_trigger_on_stack_cast_batch", corpusETBTriggerOnStack},
		{"granted_dies_trigger_cast_batch", corpusGrantedDiesTrigger},
		{"token_trigger", corpusTokenTrigger},
		{"emblem_trigger", corpusEmblemTrigger},
		{"modal_trigger_cast_batch", corpusModalTrigger},
		{"targets_from_trigger", effectstest.CorpusTargetsFromTrigger},
		{"storm_after_counter_cast_batch", effectstest.CorpusStormAfterCounter},
		// Tier 4-0's prowess/pump body, which merged while 4-2 was open:
		// an engine trigger with no catalog row, keyed by its body.
		{"prowess_on_stack_cast_batch", corpusProwessOnStack},
		// v7, added by #1805 (ADR 0106 §3) as a new file: an evolve
		// trigger — the second engine keyword trigger, keyed by its
		// evolve/grow body — waiting on the stack, carrying the entered
		// creature on its trigger context.
		{"evolve_on_stack", corpusEvolveOnStack},
		// v7, added by #2073 (ADR 0113 §2) as a new file: an annihilator
		// trigger — the third engine keyword trigger, keyed by its
		// annihilator/sacrifice body — waiting on the stack, carrying
		// the defending player and N in its params.
		{"annihilator_trigger_pending", corpusAnnihilatorTriggerPending},
		// v7, added by #2049 (ADR 0071 amendment 2026-10-09) as a new
		// file: a renown trigger — an engine keyword trigger keyed by
		// its renown/grow body — waiting on the stack after combat
		// damage, with N in its params, beside a creature that is
		// already renowned (Card.renowned on disk).
		{"renown_trigger_pending", corpusRenownTriggerPending},
		// v7, added by #1858 (ADR 0107 §1) as a new file: a CR 603.8
		// state trigger — a catalog row with a State condition and no
		// event — waiting on the stack. Its latch is derived from this
		// item, so the restored table must not trigger it again.
		{"state_trigger_on_stack", corpusStateTriggerOnStack},
		// v7, added by #1858 as a new file: a CR 603.8 state trigger
		// about one of several objects (Bomb Squad) waiting on the
		// stack. The creature it is about rides its trigger context,
		// which is also what the per-object latch reads.
		{"state_each_trigger_on_stack", corpusStateEachTriggerOnStack},
		// v7, added by #1593: duration copy effects — the becomeCopy mod
		// carrying its copied values, and the carried durationCopyBase
		// under a Cytoshaped Clone. Written by #1712, alongside the
		// regeneration of gingerbrute.json and whip_redirect.json that
		// unblocked it (ADR 0044's 2026-09-28 #1712 amendment).
		{"duration_copy_cast_batch", corpusDurationCopy},
		// v7, added by ADR 0101 (#1753) as a new file: keyword counters
		// and their CR 613.7c timestamps (counterStampedAt), one older and
		// one newer than a "loses all abilities" record on the same
		// creature, so a restore keeps the order.
		// #3942: the board that wrote keyword_counters.json logged a counter
		// placement with no placer, a history this engine no longer
		// makes (every placement names who put the counters). The file
		// stays and is still restored; the same board is a new file.
		{"keyword_counters_counter_placer", corpusKeywordCounters},
		// v7, added by ADR 0100 sub-PR 1 as a new file: a delved spell
		// on the stack — PaidCost.Delved, the objects in exile, on disk.
		// #4281: the board that wrote delved_spell_on_stack.json logged the
		// delve exiles with no actor and no cause, a history this engine
		// no longer makes (delve's exile is a cost of the spell, so it
		// names the caster and the spell). The file stays and is still
		// restored; the same board is a new file.
		{"delved_spell_on_stack_cost_cause_cast_batch", corpusDelvedSpellOnStack},
		// v7, added by ADR 0100 sub-PR 3 as a new file: an either/or
		// spell on the stack — PaidCost.CostBranch and
		// PaidCost.Discarded on disk.
		{"either_or_spell_on_stack_cast_batch", corpusEitherOrSpellOnStack},
		// v7, added by ADR 0103 as a new file: a Room on the battlefield
		// with one door unlocked (Card.Unlocked on disk) and a Room spell
		// on the stack cast as its RIGHT half (ActiveFace 1 on a split
		// card whose catalog key stays bare).
		{"room_doors_cast_batch", corpusRoomDoors},
		// v7, added by ADR 0104 (#1745) as a new file: control of a
		// spell — a setController record pinned to a spell on the stack
		// (affected onStack/epoch, duration PinnedOnStack/PinnedEpoch,
		// StackItem.baseController), and a stolen permanent spell that
		// has resolved, its record re-pinned to the permanent by epoch
		// and its baseController the caster.
		{"stolen_spell_cast_batch", corpusStolenSpell},
		// v7, added by ADR 0100 sub-PR 2 as a new file: the CR 607.2q
		// delve link on a permanent (CastProvenance.Delved) and on a
		// departed one's last-known information (PermanentInfo.Delved).
		// #3942: the board that wrote delve_linked_permanents.json logged a counter
		// placement with no placer, a history this engine no longer
		// makes (every placement names who put the counters). The file
		// stays and is still restored; the same board is a new file.
		// #4279: the board that wrote delve_linked_permanents_counter_placer.json
		// logged the second spell's delve exile with the FIRST spell's
		// cause, read off a resolving slot that had finished resolving.
		// A cause is read only inside an open resolution now, so that
		// exile names none. The file stays and is still restored; the
		// same board is a new file.
		// #4281: the delve exiles on that board carried no cause at all;
		// they are a cost of the spell and name it now. Same board, a
		// new file.
		{"delve_linked_permanents_cost_cause_cast_batch", corpusDelveLinkedPermanents},
		// v7, added by ADR 0106 PR 3 (#1806) as a new file: "can't be
		// countered" as data — a turn grant and an unspent one-use
		// promise on a seat (PlayerStatic.CantBeCountered), and a spell
		// on the stack with two marks (StackItem.CantBeCountered), one
		// from a spent promise and one from Vexing Shusher.
		{"counter_shields_cast_batch", corpusCounterShields},
		// v7, added by ADR 0107 PR 3 (#1854) as new files: rebound as
		// data — a rebound card in exile with its upkeep delayed
		// trigger queued (body rebound/cast, the exiled object in
		// Params.Object), the same trigger fired and waiting on the
		// stack, and the free cast granted after "yes" (a CastPermission
		// whose LapseOnPass is "exile").
		{"rebound_waiting_cast_batch", corpusReboundWaiting},
		{"rebound_on_stack_cast_batch", corpusReboundOnStack},
		// #4250: the board that wrote rebound_free_cast_grant.json
		// stamped the grant after "yes" and let the trigger finish
		// resolving, a history this engine no longer makes (the grant
		// is stamped under a resolution_cast prompt that holds the
		// trigger's resolution open, CR 608.2g). That file stays and is
		// still restored; the board as it is now built is a new file.
		{"rebound_free_cast_offered_during_resolution_cast_batch", corpusReboundFreeCastGrant},
		// v7, added by ADR 0107 PR 6 (#1853, #1880) as a new file: the
		// rules gates as data — a resolved Skullcrack's
		// damageCantBePrevented and cantGainLife turn grants, Flames of
		// the Blood Hand's gainNoLife replacement, a pinned
		// damageCantBePrevented + damageCantBeRedirected pair (Whippoorwill's
		// shape) and a rest-of-the-game cantGainLife on one player.
		{"rules_gates_cast_batch", corpusRulesGates},
		// v7, added by ADR 0107 PR 4 (#1854) as a new file: a spell
		// GIVEN rebound — a ScopedEffect pinned to the spell on the
		// stack with an addKeywords mod, the record Taigam's trigger
		// writes, with a Taigam on the battlefield as its source.
		{"granted_rebound_on_stack_cast_batch", corpusGrantedReboundOnStack},
		// v7, added by ADR 0107 PR 7 (#1860) as a new file: the next-damage
		// shield as data — a chosen source with a colour recheck and a
		// follow-up body protecting a player and their creatures, already
		// spent in this batch (SpentBatch); a no-choice "creature of the
		// chosen type" shield; and a shield pinned to one permanent.
		// #2047: the board that wrote next_damage_shields.json prevented damage
		// without announcing it; a prevention that prevents something
		// now emits EventDamagePrevented (CR 615.13), one more event in
		// the log. The file stays and is still restored; the same board
		// is a new file.
		{"next_damage_shields_announced", corpusNextDamageShields},
		// v7, added by ADR 0108 PR 1 (#1886, #1887) as a new file: the
		// turn-scoped death and regeneration marks as data — a pinned
		// exileIfWouldDie (Lava Coil), the same kind over the live
		// creatures and opponentsCreatures scopes (Flaying Tendrils,
		// Malicious Eclipse), a pinned cantBeRegenerated (Incinerate),
		// and Whippoorwill's "when the creature dies this turn" delayed
		// trigger waiting on its object.
		{"exile_if_dies_cast_batch", corpusExileIfDies},
		// v7, added by ADR 0108 PR 3 (#1823) as a new file: a resolved
		// Yawgmoth's Will — the exileInsteadOfYourGraveyard record (a
		// game-wide replacement naming one player) and the stored
		// ScopeStanding graveyard cast permission written beside it, with
		// the Will itself already exiled by its own replacement.
		{"yawgmoths_will_cast_batch", corpusYawgmothsWill},
		// v7, added by ADR 0108 PR 2 (#1890) as a new file: the
		// multiplyDamage kind in each of its shapes — Insult's "your
		// sources" (a resolved Insult, beside its can't-be-prevented
		// grant), Isengard's triple to opponents and their permanents,
		// Lightning's "that player and their permanents" until your next
		// turn, Blind Fury's combat-only creature-to-creature, and a
		// pinned "next time" multiplier already spent by its instance.
		{"multiply_damage_cast_batch", corpusMultiplyDamage},
		// v7, added by ADR 0108 PR 2 (#1890) as a new file: Impulsive
		// Maneuvers' losing flip — a preventNextCombatFromSource shield on
		// an attacking creature, its own kind so that a binary from before
		// it refuses the file rather than reading an ordinary next-damage
		// shield.
		{"next_combat_damage_shield", corpusNextCombatDamageShield},
		// v7, added by ADR 0109 PR 5 (#1895) as a new file: a resolved
		// Turf Wound — the cantPlayLands record (a game-scope rule kind
		// naming the one banned player) beside a standing Territorial
		// Dispute, whose land-play restriction is catalog data and so adds
		// nothing to the file but the permanent.
		{"cant_play_lands_cast_batch", corpusCantPlayLands},
		// v7, added by #2039 (ADR 0096 amendment) as a new file: Jared
		// Carthalion's cantBecomeMonarch record naming his controller,
		// beside the opponent he crowned.
		{"cant_become_monarch", corpusCantBecomeMonarch},
		// v8, added by #3515 (ADR 0032 amendment 2026-10-14) as a new
		// file: a resolved Hall of Echoes — the legendRuleDoesntApply
		// record naming the activator (a game-scope rule kind), beside
		// the land that is a copy of the legend until end of turn and
		// the legend itself, which is the pair the record keeps.
		{"legend_rule_doesnt_apply", corpusLegendRuleDoesntApply},
		// v8, added by #3516 (ADR 0116 amendment 2026-10-14) as a new
		// file: a Null Summoner's revealed-hand pick waiting on the
		// controller, whose exile is linked to the Summoner object
		// (pickExiledWith).
		{"revealed_hand_pick_exile_linked_cast_batch", corpusRevealedHandPickExileLinked},
		// v8, added by #2928 (ADR 0146 amendment 2026-10-13) as a new
		// file: a vote over cards in a graveyard (Custodi Squire's
		// councilVote.zone) waiting on a ballot that Illusion of Choice
		// puts to its caster (a voteChooser record, and a prompt owed by
		// the chooser for another voter).
		{"vote_zone_chooser", corpusVoteZoneChooser},
		// v8, added by #3569 (ADR 0187 §4) as a new file: a creature
		// marked "assigns no combat damage this turn" — the
		// assignsNoCombatDamage rule kind, pinned to the creature (a
		// new vocabulary value an older binary must refuse rather than
		// read as nothing).
		{"assigns_no_combat_damage", corpusAssignsNoCombatDamage},
		// v7, added by #2559 (ADR 0066 amendment 2026-10-10) as a new
		// file: a resolved Memory Vessel — the cantPlayFromHand record
		// (a game-scope rule kind naming every player) and each player's
		// stored permission over the cards they exiled, both "until your
		// next turn" against the activator.
		{"memory_vessel", corpusMemoryVessel},
		// v7, added by ADR 0109 PR 1 (#1881) as a new file: CR 305.7
		// from a resolved effect as data — setBasicLandTypes records
		// until end of turn (Tidal Warrior), until the land's controller's
		// next turn (Orcish Farmer), for as long as the source remains
		// (Gaea's Liege) and indefinitely (Thelonite Monk), and an
		// addSubtypes Forest in addition to the land's own types
		// (Navigator's Compass).
		{"land_types", corpusLandTypes},
		// v7, added by ADR 0108 PR 6 (#1904) as a new file: the shields
		// against a source that are not one-use as data — Samite
		// Ministration's all-turn preventFromSource with a follow-up, a
		// charged one (Healing Grace) already partly spent, a
		// combat-only one pinned to a protected creature, Prismatic
		// Strands' property-only shape, and Dark Sphere's half shield
		// (Mod.Half on preventNextFromSource).
		// #2047: the board that wrote source_shields.json prevented damage
		// without announcing it; a prevention that prevents something
		// now emits EventDamagePrevented (CR 615.13), one more event in
		// the log. The file stays and is still restored; the same board
		// is a new file.
		{"source_shields_announced", corpusSourceShields},
		// v7, added by ADR 0109 PR 2 (#1894, #1604) as a new file: a
		// duration with two conditions (Seasinger's "for as long as you
		// control this creature and this creature remains tapped",
		// Duration.Also) and a counter-held one (Minas Morgul's "for as
		// long as that creature has a shadow counter on it",
		// WhilePinnedHasCounter with its CounterKind).
		// #3942: the board that wrote durations.json logged a counter
		// placement with no placer, a history this engine no longer
		// makes (every placement names who put the counters). The file
		// stays and is still restored; the same board is a new file.
		{"durations_counter_placer", corpusDurations},
		// v7, added by ADR 0109 PR 6 (#1899) as a new file: Narset
		// Transcendent's −2 waiting — a delayed trigger naming the
		// condition key cast/you-next-cast-from-hand and the body key
		// rebound/the-spell-you-just-cast — and Narset's emblem on its
		// owner's seat, whose cast restriction is catalog data and so adds
		// nothing to the file but the emblem.
		{"narset_emblem_and_rebound_waiting", corpusNarset},
		// v7, added by ADR 0109 PR 3 (#1604) as a new file: the
		// loseLandTypes kind, in Ultima, Origin of Oblivion's record
		// (loses all land types and abilities and has "{T}: Add {C}"
		// for as long as the land has a blight counter on it).
		// #3942: the board that wrote lose_land_types.json logged a counter
		// placement with no placer, a history this engine no longer
		// makes (every placement names who put the counters). The file
		// stays and is still restored; the same board is a new file.
		{"lose_land_types_counter_placer", corpusLoseLandTypes},
		// v7, added by ADR 0109 PR 4 (#1604) as a new file: a granted
		// loyalty ability on the stack, named by its grant ref and
		// carrying its grantor (Teferi's Talent's −12, stackMeta's
		// grantedBy).
		{"granted_loyalty_on_stack", corpusGrantedLoyaltyOnStack},
		// v7, added by ADR 0109 PR 10 (#1552) as a new file: the two new
		// spend-rider shapes waiting in a pool (Generator Servant's
		// spell_gains {C}{C}, Opal Palace's counted {G}), Solar Array's
		// "when you next cast an artifact spell" delayed trigger, and a
		// Dragon that kept the haste-until-end-of-turn its spell was given
		// (a record re-pinned to the permanent with its duration).
		// #3939: the board that wrote granted_mana_spent_readers.json
		// produced a multi-mana ability slot by slot, one production id
		// per slot; an activation is one production now, so the ids
		// minted after it moved. The file stays and is still restored;
		// the same board is a new file.
		{"granted_mana_spent_readers_one_production_cast_batch", corpusGrantedManaSpentReaders},
		// v7, added by ADR 0108 PR 8 (#1906) as a new file: the scoped
		// shields' CR 615.5 follow-ups (owner decision 2) as data — Test
		// of Faith's charged shield with its Then, partly spent; Vengeful
		// Archon's, whose follow-up deals its damage to a chosen player
		// (Mod.To); and a combat shield with a follow-up (Inkshield's
		// shape).
		// #2047: the board that wrote shield_follow_ups.json prevented damage
		// without announcing it; a prevention that prevents something
		// now emits EventDamagePrevented (CR 615.13), one more event in
		// the log. The file stays and is still restored; the same board
		// is a new file.
		{"shield_follow_ups_announced", corpusShieldFollowUps},
		// v7, added by ADR 0108 PR 7 (#1904) as a new file: the
		// recipient and to-and-by shields as data — Energy Arc's one
		// to-and-by record over two creatures (Mod.AndDealtBy, an
		// affected set of two), Redeem's one record protecting two, and
		// Brace for Impact's pinned shield with its counters follow-up.
		{"to_and_by_shields_cast_batch", corpusToAndByShields},
		// v7, added by ADR 0108 PR 9 (#1905) as a new file: the
		// redirectDamage kind in each of its shapes — Beacon of Destiny's
		// "next time" from a chosen source to a permanent, spent by an
		// instance; Harm's Way's charge, partly spent, to a player;
		// Reflect Damage's toSourceController; Eye for an Eye's follow-up
		// with no destination; Glarecaster's pinned permanent beside its
		// player; Soltari Guerrillas' opponents — Refraction Trap's
		// charged source shield carrying its follow-up's target (Mod.To),
		// and the turn's red instant in the cast tally.
		{"redirections", corpusRedirections},
		// v7, added by ADR 0113 §1 (#2072) as a new file: Fling on the
		// stack after its cost was paid — paid.sacrificedObjects naming
		// the creature it sacrificed, and that creature's last-known
		// record beside it.
		{"sacrifice_cost_objects_cast_batch", corpusSacrificeCostObjects},
		// v7, added by ADR 0113 §3 (#2074) as a new file: a player's
		// "no maximum hand size for the rest of the game" grant with its
		// CR 613.7b timestamp (players[].maxHandSizeAt), and a Null
		// Profusion that entered after it, whose "your maximum hand size
		// is two" is catalog data and so adds nothing but the permanent.
		{"max_hand_size_grant", corpusMaxHandSizeGrant},
		// v7, added by ADR 0113 §4 (#2075) as a new file: a persist
		// trigger — an engine dies trigger with no catalog row, keyed by
		// its persist/return body — waiting on the stack, its source
		// object the graveyard card (CR 400.7e) and its trigger context
		// the departed permanent whose last-known counters it re-reads.
		{"persist_trigger_pending", corpusPersistTriggerPending},
		// v7, added by ADR 0115 PR 2 (#2085) as new files: CR 903.9a as
		// a state-based action — a commander in its owner's graveyard
		// with the check still owed (card.commanderReturnDue), and the
		// commander_return prompt open to its owner, which is plain
		// data and so a restore point.
		{"commander_return_due", corpusCommanderReturnDue},
		{"commander_return_prompt", corpusCommanderReturnPrompt},
		// v7, added by ADR 0114 PR 2 (#2076) as a new file: the Ring
		// tempts two players once each — each one's Ring emblem
		// (emblem:the-ring, Card.ringTemptations) and their Ring-bearer
		// (Card.ringBearer), one chosen at the prompt and one the only
		// creature. PR 3 adds the level 4 board.
		{"the_ring", corpusTheRing},
		// v7, added by ADR 0114 PR 3 (#2076) as a new file: the Ring at
		// two levels — one player tempted four times, the other once —
		// a Ring-bearer each, and the level 3 delayed sacrifice
		// (the-ring/sacrifice-blocker-at-end-of-combat) waiting on the
		// other player's creature.
		{"the_ring_level_4", corpusTheRingLevel4},
		// v7, added by ADR 0116 (#2078) as a new file: Thoughtseize's
		// pick open over a revealed hand of a land and two spells —
		// pendingChoices[].discardOptions naming the two spells and
		// discardLabel, every card in the hand known to every seat.
		{"revealed_hand_discard_filtered", corpusRevealedHandDiscard},
		// v7, added by ADR 0121 PR 2 (#2229) as a new file: a four-seat
		// table mid-way through the opening roll — round 1 rolled in
		// full (one die by the host for a seat that had not), seats 2
		// and 3 tied on 8, and round 2 half rolled (openingRoll, with
		// its rounds, seats, results and presser). No hand dealt yet.
		{"opening_roll_tie", corpusOpeningRollTie},
		// v7, added by #2115 (ADR 0116's 2026-10-05 amendment) as new
		// files: the revealed_hand_pick kind. Nightsnare's optional pick
		// with its keyed "if you don't" (pickOptional, pickThen);
		// Agonizing Remorse's exile with the graveyard open
		// (pickDestination, pickFromGraveyard, a graveyard card among the
		// discardOptions); and Talara's Bane's continuation printed
		// before the discard, with each candidate's toughness read as
		// the pick went up (pickMeasures).
		{"revealed_hand_pick_optional_then", corpusRevealedHandPickOptional},
		{"revealed_hand_pick_exile_graveyard", corpusRevealedHandPickExile},
		{"revealed_hand_pick_measures", corpusRevealedHandPickMeasures},
		// v7, added by #2538 (ADR 0101 amendment 2026-10-08) as a new
		// file: a Noble Hierarch's exalted trigger — the fourth engine
		// keyword trigger, keyed by its exalted/pump body — waiting on
		// the stack, carrying the lone attacker in its params.
		{"exalted_trigger_pending", corpusExaltedTriggerPending},
		// v7, added by #2539 (ADR 0066's 2026-10-08 amendment) as a new
		// file: an Unstable Amulet activated twice — the first card's
		// window ended (duration.Ended) and the second's open, both
		// UntilSourceExilesAnother naming the Amulet object
		// (duration.Source, duration.SourceEpoch).
		// #3942: the board that wrote until_you_exile_another.json logged a counter
		// placement with no placer, a history this engine no longer
		// makes (every placement names who put the counters). The file
		// stays and is still restored; the same board is a new file.
		{"until_you_exile_another_counter_placer", corpusUntilYouExileAnother},
		// v8, added by ADR 0172 (#3401) as a new file: a companion
		// waiting outside the game (seats[].companion) for seat 0, and
		// seat 1's companion already taken into its hand
		// (cards[].isCompanion). Additive within v8: an older binary
		// drops both keys.
		{"companion_waiting", corpusCompanionWaiting},
		// v8, added by ADR 0191 (#3506) as a new file: seat 0's
		// sideboard outside the game (seats[].sideboard, three cards, one
		// of them revealed to the table) and seat 1 with a sideboard card
		// already brought into its hand (cards[].isSideboard). Additive
		// within v8: an older binary drops both keys.
		{"sideboard_outside_the_game", corpusSideboardOutsideTheGame},
		// v9, added by #3041: mana as runs. A floating pool of runs
		// (seats[].manaPool[].count): a long run from one source and a
		// restricted run of {C}. And a spell on the stack paid partly
		// out of the long run (stackMeta[].paid.Mana[]).
		{"mana_pool_runs_cast_batch", corpusManaPoolRuns},
		// v9, added by #3275 as a new file: a creature that "can't be
		// sacrificed this turn" — the cantBeSacrificed rule kind,
		// pinned to the creature (a new vocabulary value an older
		// binary must refuse rather than read as nothing).
		{"cant_be_sacrificed", corpusCantBeSacrificed},
		// v9, added by #2099 (ADR 0026's second 2026-10-16 amendment)
		// as a new file: Rescue from the Underworld's upkeep return
		// waiting, its body keyed and its two objects, the target and
		// the card the cost sacrificed, each with its CR 400.7 epoch in
		// the graveyard (delayedTriggers[].params.objects).
		{"delayed_trigger_objects_cast_batch", corpusDelayedTriggerObjects},
		// v9, added by #1987 (ADR 0066 amendment 2026-10-16) as a new
		// file: a resolved Shaman's Trance — the cantPlayFromOwnGraveyard
		// record (a game-scope rule kind, one mod per other player) and
		// the caster's stored standing permissions, one per other seat's
		// graveyard (castPermissions[].zoneOwner over a graveyard).
		{"shamans_trance_cast_batch", corpusShamansTrance},
		// v9, added by #1986 (ADR 0109 §4 amendment 2026-10-23) as a new
		// file: a Damping Engine whose controller has ignored it by
		// sacrificing a permanent — the ignoreEffect record (a game-scope
		// rule kind naming the player, its source the Engine as an object
		// with its CR 400.7 epoch, until end of turn).
		{"damping_engine_ignore", corpusDampingEngineIgnore},
		// v9, added by #4253 (ADR 0013 amendment 2026-10-23) as new files:
		// two CR 616 prompts whose resume frame is data. A draw paused on
		// Golgari Thug's dredge offer (pendingChoices[].replacementResume
		// over a draw, the tail key on pickThen, the object serials beside
		// the prompts); and a riot creature spell's entry paused on riot's
		// question, its frame carrying the resolving spell
		// (replacementResume.event.stackItem).
		{"dredge_offer", corpusDredgeOffer},
		{"riot_entry_cast_batch", corpusRiotEntry},
		// v9, added by #4253 slice 2 (ADR 0013 amendment 2026-10-24) as
		// new files: a counter placement and a life change paused on a
		// CR 616 ordering prompt (the event mirror's counter and life
		// fields), and a land's entry paused on Heart of Yavimaya's
		// sacrifice (an entry card choice, its zone frame rebuilt from
		// the prompt kind).
		{"counter_order", corpusCounterOrder},
		{"life_order", corpusLifeOrder},
		{"entry_sacrifice_cast_batch", corpusEntrySacrifice},
		// v9, added by #4253 slice 3 (ADR 0013 amendment 2026-10-24) as
		// new files: CR 616 prompts whose event carries a continuation
		// that is now data. A fetched shockland's question with the rest
		// of the search on its entry tail (entryTail.search); the second
		// question of a two-card put, the first card's settled event in
		// the batch (entryTail.batch); a token creation's ordering prompt
		// (the event mirror's token fields) and a token copy's entry
		// question with the staged tokens beside it (entryTail.tokens,
		// enteringTokens); Monstrosity's counters (counterTail.then); an
		// extort drain over an opponent's loss (lifeTail.each); a
		// face-down exile leg under Necropotence (zoneRoute.faceDownLegs);
		// and Preordain's scry with its keyed draw (pendingChoices[].scryThen).
		{"fetched_shockland", corpusFetchedShockland},
		{"put_batch_second_question", corpusPutBatchSecondQuestion},
		{"token_creation_order", corpusTokenCreationOrder},
		{"token_copy_entry", corpusTokenCopyEntryAsFrozen},
		// Added by #4867 (ADR 0061 amendment 2026-11-05) as a new file:
		// the same creation of two Clone token copies, now that a
		// creation of several tokens enters them together, so the
		// question is the simultaneous entry's frame (move-token-batch)
		// and not token_copy_entry's one-at-a-time move-tail.
		{"token_copy_entry_together", corpusTokenCopyEntry},
		{"monstrosity_order", corpusMonstrosityOrder},
		{"drain_order", corpusDrainOrder},
		{"face_down_exile_leg", corpusFaceDownExileLeg},
		{"preordain_scry_cast_batch", corpusPreordainScry},
		// #4253 slice 4: a card's own registered tail on a battlefield
		// search (entryTail.search.thenTail), one that carries the asking
		// item (KeyedTail.asked), and a surveil's that does.
		{"cultivate_fetch_cast_batch", corpusCultivateFetch},
		{"hour_of_promise_fetch_cast_batch", corpusHourOfPromiseFetch},
		{"eye_of_jace_surveil", corpusEyeOfJaceSurveil},
		// #4253 slice 6: a single permanent's return keeps its tail on the
		// entry (entryTail.keyed), and an amass's token creation carries the
		// keyword action's data and the card's own tail (keyed tail word and
		// next).
		{"it_doesnt_add_up_clone_cast_batch", corpusItDoesntAddUpClone},
		{"amass_army_order_cast_batch", corpusAmassArmyOrderAsFrozen},
		// #4253 slice 5: the library-search prompt itself, written as data
		// (pendingChoices[].searchPrompt, its marker on pickThen). Myriad
		// Landscape's, whose set rule is registered (searchPrompt.rule);
		// and Assassin's Trophy's "you may search", asked before it begins
		// (searchPrompt.undecided).
		{"myriad_landscape_search", corpusMyriadLandscapeSearch},
		{"trophy_search_undecided_cast_batch", corpusTrophySearchUndecided},
		// #4253 slice 9: a route batch paused on its second card with the
		// rest of the batch as data (zoneRoute.batchLegs), a discard leg
		// (zoneRoute.discardLegs, the discard's own event fields), and a
		// discard a replacement turned into an entry (entryTail.batch.discard).
		{"crypt_incursion_exile_leg_cast_batch", corpusCryptIncursionExileLeg},
		{"mind_rot_discard_leg_cast_batch", corpusMindRotDiscardLeg},
		{"obstinate_baloth_discard_entry_cast_batch", corpusObstinateBalothDiscardEntry},
		// v9, added by #4691 as a new file: the loseAllCreatureTypes kind
		// (layer 4, CR 613.1d), made by the card that writes it. Two
		// resolved Nameless Inversions, each one record until end of turn
		// holding modifyPT +3/-3 and loseAllCreatureTypes: one on a Goblin
		// and one on a changeling (CR 702.73a), whose every-creature-type
		// marking goes too while it keeps the keyword. A new vocabulary
		// value an older binary must refuse rather than read as nothing.
		{"lose_all_creature_types_cast_batch", corpusLoseAllCreatureTypes},
		// v9, added by #5277 (ADR 0188 Decision 13) as new files, made by
		// the card that writes them, Bumi, Unleashed: a rules effect
		// waiting for one combat phase (phaseEffects[]) under the new
		// creaturesThatArentLands scope, and the same rule registered in
		// Bumi's combat (scopedEffects[] with that scope and an
		// until-end-of-combat duration). A new field and a new scope value
		// an older binary must refuse or drop, never read as more.
		{"bumi_combat_rule_waiting", corpusBumiCombatRuleWaiting},
		{"bumi_combat_rule_in_force", corpusBumiCombatRuleInForce},
		// #5685, ADR 0188 Decision 14: a waiting phaseEffects[] record
		// over named objects (affected[] members pinned by stamp and
		// controller, no scope), made by Illusionist's Gambit. No new
		// field; the board pins the shape an older binary also reads.
		{"gambit_combat_rule_waiting", corpusGambitCombatRuleWaiting},
		// #8522, ADR 0249: an Oathbreaker table (settings.format
		// "oathbreaker") with seat 0's Oathbreaker on the battlefield and
		// its signature spell back in the command zone after one cast
		// (cards[].isSignatureSpell, both seats[].commanderCasts entries).
		// Additive within v9: an older binary drops isSignatureSpell and
		// restores the spell as a plain commander.
		{"oathbreaker_signature_spell_home", corpusOathbreakerSignatureSpellHome},
	}
}

// corpusBumiCombatRuleWaiting is #5277's waiting rule: Bumi, Unleashed
// connected in the first combat and its trigger resolved, so one
// phaseEffects[] record waits for the combat it added.
func corpusBumiCombatRuleWaiting(t *testing.T) *game.Game {
	g := effectstest.NewCorpusGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	bumi := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: "Bumi, Unleashed", TypeLine: "Legendary Creature — Human Noble Ally",
		OracleID: effectstest.BumiUnleashedOracle, Power: 5, Toughness: 4, Owner: me.ID, Controller: me.ID,
	})
	effectstest.AttackWith(t, g, opp.ID, bumi)
	effectstest.PassPriorityAroundTable(t, g)
	if len(g.PhaseEffects) != 1 || g.PhaseEffects[0].Effect.Scope != game.ScopeCreaturesThatArentLands {
		t.Fatalf("setup: waiting rules %+v, want one creaturesThatArentLands record", g.PhaseEffects)
	}
	return g
}

// corpusGambitCombatRuleWaiting is #5685's waiting rule: an opponent cast
// Illusionist's Gambit in the declare blockers step, so the two removed
// attackers are named by one phaseEffects[] record waiting for the
// combat the spell added.
func corpusGambitCombatRuleWaiting(t *testing.T) *game.Game {
	g := effectstest.NewCorpusGame(t)
	s := g.Turn.ActiveSeat
	me, caster := g.Seats[s], g.Seats[(s+1)%len(g.Seats)]
	a := effectstest.B12Creature(g, me.ID, "First Attacker", "Creature — Bear", 2, 2)
	b := effectstest.B12Creature(g, me.ID, "Second Attacker", "Creature — Bear", 2, 2)
	effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
	for _, id := range []uuid.UUID{a, b} {
		if err := g.DeclareAttacker(id, caster.ID); err != nil {
			t.Fatalf("setup: DeclareAttacker: %v", err)
		}
	}
	effectstest.AdvanceTo(t, g, game.StepDeclareBlockers)
	effectstest.FinishBlockDeclarations(t, g)
	effectstest.CastInPlace(t, g, caster.ID, "Illusionist's Gambit", effectstest.IllusionistsGambitOracle)
	effectstest.PassPriorityAroundTable(t, g)
	if len(g.PhaseEffects) != 1 || g.PhaseEffects[0].Effect.Scope != game.ScopeNone || len(g.PhaseEffects[0].Effect.Affected) != 2 {
		t.Fatalf("setup: waiting rules %+v, want one record naming two creatures", g.PhaseEffects)
	}
	return g
}

// corpusBumiCombatRuleInForce is the same game in the declare attackers
// step of Bumi's combat: the rule is a registered scoped effect lasting
// until the end of that combat.
func corpusBumiCombatRuleInForce(t *testing.T) *game.Game {
	g := corpusBumiCombatRuleWaiting(t)
	effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
	if len(g.PhaseEffects) != 0 || len(g.ScopedEffects) != 1 || g.ScopedEffects[0].Scope != game.ScopeCreaturesThatArentLands {
		t.Fatalf("setup: waiting %+v, registered %+v; want the rule registered", g.PhaseEffects, g.ScopedEffects)
	}
	return g
}

// corpusLoseAllCreatureTypes is #4691's loseAllCreatureTypes kind, made
// by the card that writes it: Nameless Inversion on a Goblin and on a
// changeling, both still on the battlefield with their records live.
func corpusLoseAllCreatureTypes(t *testing.T) *game.Game {
	g := effectstest.NewCorpusGame(t)
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)].ID
	goblin := effectstest.PushTribalCreature(g, opp, "Goblin Brute", "Creature — Goblin", 2, 4)
	shifter := effectstest.PushTribalCreature(g, opp, "Woodland Changeling", "Creature — Shapeshifter", 2, 4, game.KeywordChangeling)
	effectstest.CastNamelessInversion(t, g, goblin)
	effectstest.CastNamelessInversion(t, g, shifter)
	if len(g.ScopedEffects) != 2 {
		t.Fatalf("setup: two Nameless Inversions registered %d scoped effects, want 2", len(g.ScopedEffects))
	}
	for _, id := range []uuid.UUID{goblin, shifter} {
		if c := effectstest.LayeredCard(t, g, id); len(effectstest.EffectiveSubtypes(t, g, id)) != 0 || game.HasAllCreatureTypes(&c) {
			t.Fatalf("setup: %s still has a creature type", c.Name)
		}
	}
	return g
}

// corpusCryptIncursionExileLeg is Crypt Incursion's exile of two creature
// cards paused on the second's ordering prompt (#4253 slice 9).
func corpusCryptIncursionExileLeg(t *testing.T) *game.Game {
	g := effectstest.NewCorpusGame(t)
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	for _, name := range []string{"First", "Needle"} {
		opp.Graveyard.PushTop(game.Card{InstanceID: uuid.New(), Name: name, TypeLine: "Creature — Test", Owner: opp.ID, Controller: opp.ID})
	}
	effectstest.SeedExileOrderProbes(g, opp.ID)
	effectstest.CastCatalogSpell(t, g, "Crypt Incursion", "Instant", effectstest.B42CryptIncursionOracle,
		[]game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}})
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.PendingOfKind(g, game.PendingChoiceReplacementOrder) == nil {
		t.Fatal("setup: the Needle's exile did not ask for an order")
	}
	return g
}

// corpusHandCard files a card in p's hand, known to p.
func corpusHandCard(g *game.Game, p *game.Player, name, typeLine, oracle string) uuid.UUID {
	c := game.Card{InstanceID: uuid.New(), Name: name, TypeLine: typeLine, OracleID: oracle, Owner: p.ID, Controller: p.ID, Power: 4, Toughness: 4}
	c.AddKnower(p.ID)
	g.WithWriteLock(func() { p.Hand.PushTop(c) })
	return c.InstanceID
}

// corpusMindRotDiscard casts an opponent's Mind Rot at the other seat and
// discards a filler and `second`, which asks.
func corpusMindRotDiscard(t *testing.T, g *game.Game, victim *game.Player, second uuid.UUID, filler uuid.UUID) {
	t.Helper()
	effectstest.CastCatalogSpell(t, g, "Mind Rot", "Sorcery", effectstest.MindRotOracleID, []game.TargetRef{{Kind: game.TargetPlayer, ID: victim.ID}})
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerDiscard(t, g, victim.ID, filler, second)
	if effectstest.PendingOfKind(g, game.PendingChoiceReplacementOrder) == nil {
		t.Fatal("setup: the second discarded card did not ask for an order")
	}
}

// corpusMindRotDiscardLeg is an opponent's Mind Rot over a filler and a
// Needle, paused on the Needle's discard order (#4253 slice 9).
func corpusMindRotDiscardLeg(t *testing.T) *game.Game {
	g := effectstest.NewCorpusGame(t)
	victim := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	filler := corpusHandCard(g, victim, "Filler", "Sorcery", "")
	needle := corpusHandCard(g, victim, "Needle", "Sorcery", "")
	effectstest.SeedOrderProbes(g, victim.ID, effectstest.GraveyardOrderProbeOracles, "Graveyard Order Probe")
	corpusMindRotDiscard(t, g, victim, needle, filler)
	return g
}

// corpusObstinateBalothDiscardEntry is an opponent's Mind Rot over a filler
// and an Obstinate Baloth whose entry asks for an order, the rest of the
// discard on the entry (#4253 slice 9).
func corpusObstinateBalothDiscardEntry(t *testing.T) *game.Game {
	g := effectstest.NewCorpusGame(t)
	victim := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	filler := corpusHandCard(g, victim, "Filler", "Sorcery", "")
	baloth := corpusHandCard(g, victim, "Obstinate Baloth", "Creature — Beast", effectstest.ObstinateBalothOracle)
	effectstest.SeedOrderProbes(g, victim.ID, effectstest.EntryOrderProbeOracles, "Entry Order Probe")
	corpusMindRotDiscard(t, g, victim, baloth, filler)
	return g
}

// corpusItDoesntAddUpClone is It Doesn't Add Up returning a Clone, paused on
// its "copy a creature?" question with the suspect on the entry's tail as
// data (#4253 slice 6).
func corpusItDoesntAddUpClone(t *testing.T) *game.Game {
	g := effectstest.NewCorpusGame(t)
	me := g.Seats[0]
	effectstest.SeedCopyableCreature(g, me.ID, "Grizzly Bears", "Creature — Bear", 2, 2)
	clone := uuid.New()
	me.Graveyard.PushTop(game.Card{
		InstanceID: clone, Name: "Clone", TypeLine: "Creature — Shapeshifter", OracleID: effectstest.OracleClone,
		ManaCost: "{3}{U}", Owner: me.ID, Controller: me.ID,
	})
	effectstest.CastCatalogSpell(t, g, "It Doesn't Add Up", "Instant", effectstest.SbItDoesntAddUp, effectstest.DgCardRef(clone))
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.CopyPrompt(g) == nil {
		t.Fatal("setup: the returning Clone did not ask")
	}
	return g
}

// corpusAmassArmyOrderAsFrozen is Widespread Brutality's amass with the
// Army's creation held on the CR 616 order prompt, the amass's data and the
// card's sweep on the creation's tail (#4253 slice 6). The prompt is
// between Doubling Season and Parallel Lives, which apply without one since
// #7549, so the scripted cast no longer pauses there; a table saved at the
// prompt still has to restore, and this board keeps building what the
// frozen fixture holds by restoring it.
func corpusAmassArmyOrderAsFrozen(t *testing.T) *game.Game {
	return corpusFrozenBoard(t, "amass_army_order_cast_batch")
}

// corpusFetchedShockland is Polluted Delta cracked for Watery Grave,
// paused on the Grave's "pay 2 life?" with the rest of the search (the
// shuffle) on its entry tail (#4253 slice 3).
func corpusFetchedShockland(t *testing.T) *game.Game {
	g := effectstest.NewCorpusGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	delta := effectstest.PushCatalogPermanent(g, me.ID, "Polluted Delta", "Land", effectstest.PollutedDeltaOracle, false)
	effectstest.PushLibraryCardForTest(me, game.Card{
		Name: "Watery Grave", TypeLine: "Land — Island Swamp", OracleID: effectstest.ShocklandOracleIDs["Watery Grave"],
	})
	if err := g.ActivateCatalogAbility(me.ID, delta, 0, game.ActivateAbilityParams{}); err != nil {
		t.Fatal(err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.TakeSearchPrompts(t, g)
	if effectstest.PendingOfKind(g, game.PendingChoiceEntryPayLife) == nil {
		t.Fatal("setup: the fetched Grave did not ask")
	}
	return g
}

// corpusPutBatchSecondQuestion is two shocklands put together, the first
// answered and the second asking (#4253 slice 3).
func corpusPutBatchSecondQuestion(t *testing.T) *game.Game {
	g := effectstest.NewCorpusGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	fountain := effectstest.PushLibraryCardForTest(me, game.Card{
		Name: "Hallowed Fountain", TypeLine: "Land — Plains Island", OracleID: effectstest.HallowedFountainOracle,
	})
	crypt := effectstest.PushLibraryCardForTest(me, game.Card{
		Name: "Blood Crypt", TypeLine: "Land — Swamp Mountain", OracleID: effectstest.BloodCryptOracle,
	})
	g.WithWriteLock(func() {
		if _, err := g.PutCardsFromLibraryOntoBattlefieldForEffect([]uuid.UUID{fountain, crypt},
			game.LibraryEntryOptions{Controller: me.ID}); err != nil {
			t.Fatal(err)
		}
	})
	effectstest.AnswerEntryPayLife(t, g, me.ID, true)
	if effectstest.PendingOfKind(g, game.PendingChoiceEntryPayLife) == nil {
		t.Fatal("setup: the second land did not ask")
	}
	return g
}

// corpusTokenCreationOrder is a Treasure's creation paused on the
// ordering prompt between Doubling Season and Academy Manufactor
// (#4253 slice 3).
func corpusTokenCreationOrder(t *testing.T) *game.Game {
	g := effectstest.NewCorpusGame(t)
	me := g.Seats[g.Turn.ActiveSeat].ID
	effectstest.PushTokenReplacementCard(g, effectstest.DoublingSeasonOracle, "Doubling Season", "Enchantment", me)
	effectstest.PushTokenReplacementCard(g, effectstest.AcademyManufactorOracle, "Academy Manufactor", "Artifact Creature — Assembly-Worker", me)
	effectstest.MakeTokens(t, g, me, effects.TreasureToken(), 1)
	if effectstest.PendingOfKind(g, game.PendingChoiceReplacementOrder) == nil {
		t.Fatal("setup: the creation did not ask for an order")
	}
	return g
}

// corpusTokenCopyEntry is the first of two token copies of Clone paused
// on its "enter as a copy?", the second staged behind it (#4253 slice 3).
func corpusTokenCopyEntry(t *testing.T) *game.Game {
	g := effectstest.NewCorpusGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.SeedCopyableCreature(g, me.ID, "Grizzly Bears", "Creature — Bear", 2, 2)
	clone := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: "Clone", TypeLine: "Creature — Shapeshifter", OracleID: effectstest.OracleClone,
		Owner: me.ID, Controller: me.ID,
	})
	g.WithWriteLock(func() {
		tmpl, ok := effects.TokenCopyTemplate(g, clone)
		if !ok {
			t.Fatal("setup: TokenCopyTemplate failed")
		}
		if err := g.CreateTokenForEffect(me.ID, tmpl, 2); err != nil {
			t.Fatal(err)
		}
	})
	if effectstest.PendingOfKind(g, game.PendingChoiceCopyTarget) == nil {
		t.Fatal("setup: the token copy did not ask")
	}
	return g
}

// corpusMonstrosityOrder is Monstrosity 2 paused on the ordering prompt
// between Hardened Scales and Doubling Season, "it becomes monstrous"
// waiting as a keyed tail (#4253 slice 3).
func corpusMonstrosityOrder(t *testing.T) *game.Game {
	g := effectstest.NewCorpusGame(t)
	me := g.Seats[g.Turn.ActiveSeat].ID
	effectstest.SeedReplacementPermanent(g, effectstest.HardenedScalesOracle, "Hardened Scales", me)
	effectstest.SeedReplacementPermanent(g, effectstest.DoublingSeasonOracle, "Doubling Season", me)
	bear := effectstest.SeedCreature(g, "Bears", me)
	g.WithWriteLock(func() {
		if err := g.MonstrosityForEffect(bear, 2); err != nil {
			t.Fatal(err)
		}
	})
	if effectstest.PendingOfKind(g, game.PendingChoiceReplacementOrder) == nil {
		t.Fatal("setup: Monstrosity did not ask for an order")
	}
	return g
}

// corpusDrainOrder is an extort drain paused on the opponent's ordering
// prompt between Bloodletter of Aclazotz and a life-loss probe, the gain
// waiting as a keyed tail (#4253 slice 3).
func corpusDrainOrder(t *testing.T) *game.Game {
	g := effectstest.NewCorpusGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	blood := effectstest.SeedReplacementPermanent(g, effectstest.BloodletterOracle, "Bloodletter of Aclazotz", me.ID)
	effectstest.SeedReplacementPermanent(g, effectstest.LifeLossPlusOneProbeOracle, "Life Loss Probe", me.ID)
	g.WithWriteLock(func() {
		if err := effects.B21DrainEachOpponentAndGainTheTotal(g, &game.StackItem{Controller: me.ID, SourceCardID: blood}, 1); err != nil {
			t.Fatal(err)
		}
	})
	if effectstest.PendingOfKind(g, game.PendingChoiceReplacementOrder) == nil {
		t.Fatal("setup: the drain did not ask for an order")
	}
	return g
}

// corpusFaceDownExileLeg is Necropotence's face-down exile paused on an
// ordering prompt, the delivery waiting as a keyed tail (#4253 slice 3).
func corpusFaceDownExileLeg(t *testing.T) *game.Game {
	g := effectstest.NewCorpusGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	necro := effectstest.SeedReplacementPermanent(g, effectstest.NecropotenceOracle, "Necropotence", me.ID)
	effectstest.PushLibraryTopForTest(me, "Needle")
	effectstest.SeedExileOrderProbes(g, me.ID)
	if err := g.ActivateCatalogAbility(me.ID, necro, 0, game.ActivateAbilityParams{}); err != nil {
		t.Fatal(err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.PendingOfKind(g, game.PendingChoiceReplacementOrder) == nil {
		t.Fatal("setup: the exile did not ask for an order")
	}
	return g
}

// corpusPreordainScry is Preordain's scry 2 waiting, its "then draw a
// card" a keyed tail on the prompt (#4253 slice 3).
func corpusPreordainScry(t *testing.T) *game.Game {
	g := effectstest.NewCorpusGame(t)
	effectstest.CastCatalogSpell(t, g, "Preordain", "Sorcery", effectstest.PreordainOracle, nil)
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.PendingOfKind(g, game.PendingChoiceScry) == nil {
		t.Fatal("setup: Preordain did not scry")
	}
	return g
}

// corpusCultivateFetch is Cultivate's first half paused on the fetched
// land's question, the hand half a registered tail on the search (#4253
// slice 4).
func corpusCultivateFetch(t *testing.T) *game.Game {
	g := effectstest.NewCorpusGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	crypt := effectstest.SeedSearchLibrary(me, effectstest.BasicShockland(), game.Card{Name: "Forest", TypeLine: "Basic Land — Forest"})[0]
	effectstest.CastCatalogSpell(t, g, "Cultivate", "Sorcery", effectstest.CultivateOracle, nil)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerSearchByID(t, g, me.ID, crypt)
	if effectstest.PendingOfKind(g, game.PendingChoiceEntryPayLife) == nil {
		t.Fatal("setup: the fetched land did not ask")
	}
	return g
}

// corpusHourOfPromiseFetch is Hour of Promise's search paused on the first
// land's question, the spell's item on the search's tail as data (#4253
// slice 4).
func corpusHourOfPromiseFetch(t *testing.T) *game.Game {
	g := effectstest.NewCorpusGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.SeedLand(g, me.ID, "Desert of the Glorified", "Land — Desert", "")
	ids := effectstest.SeedSearchLibrary(me,
		game.Card{Name: "Blood Crypt", TypeLine: "Land — Swamp Mountain", OracleID: effectstest.BloodCryptOracle},
		game.Card{Name: "Desert A", TypeLine: "Land — Desert"},
	)
	effectstest.CastCatalogSpell(t, g, "Hour of Promise", "Sorcery", effectstest.B30HourOfPromiseOracle, nil)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerSearchByID(t, g, me.ID, ids[0], ids[1])
	if effectstest.PendingOfKind(g, game.PendingChoiceEntryPayLife) == nil {
		t.Fatal("setup: the fetched Blood Crypt did not ask")
	}
	return g
}

// corpusMyriadLandscapeSearch is Myriad Landscape's search prompt open: two
// basic lands that share a land type, the set rule registered (#4253
// slice 5).
func corpusMyriadLandscapeSearch(t *testing.T) *game.Game {
	g := effectstest.NewCorpusGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	landscape := effectstest.PushCatalogPermanent(g, me.ID, "Myriad Landscape", "Land", effectstest.MyriadLandscapeOracle, false)
	effectstest.SeedSearchLibrary(me,
		game.Card{Name: "Forest", TypeLine: "Basic Land — Forest"},
		game.Card{Name: "Plains", TypeLine: "Basic Land — Plains"},
		game.Card{Name: "Plains", TypeLine: "Basic Land — Plains"},
	)
	if err := g.ActivateCatalogAbility(me.ID, landscape, 0, game.ActivateAbilityParams{}); err != nil {
		t.Fatal(err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.PendingOfKind(g, game.PendingChoiceSearchLibrary) == nil {
		t.Fatal("setup: Myriad Landscape did not search")
	}
	return g
}

// corpusTrophySearchUndecided is Assassin's Trophy's victim asked whether
// they search, before the search begins (#4253 slice 5).
func corpusTrophySearchUndecided(t *testing.T) *game.Game {
	g := effectstest.NewCorpusGame(t)
	victim := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	target := effectstest.SeedPermanentFor(g, victim.ID, "Gaea's Cradle", "Legendary Land")
	effectstest.SeedSearchLibrary(victim,
		game.Card{Name: "Forest", TypeLine: "Basic Land — Forest"},
		game.Card{Name: "Bear", TypeLine: "Creature — Bear"},
	)
	effectstest.CastCatalogSpell(t, g, "Assassin's Trophy", "Instant", effectstest.AssassinsTrophyOracle,
		[]game.TargetRef{{Kind: game.TargetCard, ID: target}})
	effectstest.PassPriorityAroundTable(t, g)
	if c := effectstest.PendingOfKind(g, game.PendingChoiceSearchLibrary); c == nil || !c.SearchIsUndecided() || c.Chooser != victim.ID {
		t.Fatal("setup: the victim was not asked whether they search")
	}
	return g
}

// corpusEyeOfJaceSurveil is Eye of Jace's upkeep surveil waiting, the
// trigger's item on its keyed "then" as data (#4253 slice 4).
func corpusEyeOfJaceSurveil(t *testing.T) *game.Game {
	g := effectstest.NewCorpusGame(t)
	me := g.Seats[0]
	effectstest.RfmaPush(g, me.ID, "Eye of Jace", "Artifact", effectstest.RfmaEyeOfJace, 0, 0)
	for i := 0; i < 6; i++ {
		effectstest.Batch01GraveyardCard(me, "Fodder", "Sorcery")
	}
	effectstest.SeedLibrary(me, "Top", "Next")
	// The corpus game starts on turn 1's upkeep, which the Eye missed: walk
	// off it and on to the next one.
	if _, err := g.AdvanceStep(); err != nil {
		t.Fatal(err)
	}
	effectstest.AdvanceToUpkeepOf(t, g, 0)
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.PendingOfKind(g, game.PendingChoiceSurveil) == nil {
		t.Fatal("setup: the Eye did not surveil")
	}
	return g
}

// corpusCounterOrder is a +1/+1 counter paused on the ordering prompt
// between Hardened Scales and Doubling Season (#4253).
func corpusCounterOrder(t *testing.T) *game.Game {
	g := effectstest.NewCorpusGame(t)
	me := g.Seats[g.Turn.ActiveSeat].ID
	effectstest.SeedReplacementPermanent(g, effectstest.HardenedScalesOracle, "Hardened Scales", me)
	effectstest.SeedReplacementPermanent(g, effectstest.DoublingSeasonOracle, "Doubling Season", me)
	bear := effectstest.SeedCreature(g, "Bears", me)
	if err := g.AddCounter(bear, game.CounterPlusOne, 1); err != nil {
		t.Fatal(err)
	}
	if effectstest.PendingOfKind(g, game.PendingChoiceReplacementOrder) == nil {
		t.Fatal("setup: the counter did not ask for an order")
	}
	return g
}

// corpusLifeOrder is a life gain paused on the ordering prompt between
// Rhox Faithmender and Alhammarret's Archive (#4253).
func corpusLifeOrder(t *testing.T) *game.Game {
	g := effectstest.NewCorpusGame(t)
	me := g.Seats[g.Turn.ActiveSeat].ID
	effectstest.SeedReplacementPermanent(g, effectstest.RhoxFaithmenderOracle, "Rhox Faithmender", me)
	effectstest.SeedReplacementPermanent(g, effectstest.AlhammarretsArchiveOracle, "Alhammarret's Archive", me)
	if _, err := g.ChangePlayerLife(me, 3); err != nil {
		t.Fatal(err)
	}
	if effectstest.PendingOfKind(g, game.PendingChoiceReplacementOrder) == nil {
		t.Fatal("setup: the gain did not ask for an order")
	}
	return g
}

// corpusEntrySacrifice is Heart of Yavimaya's entry paused on its
// "sacrifice a Forest" (#4253).
func corpusEntrySacrifice(t *testing.T) *game.Game {
	g := effectstest.NewCorpusGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.PushSacrificeCandidate(g, me.ID, "Forest", "Basic Land — Forest", false)
	effectstest.PlayLandFromHand(t, g, "Heart of Yavimaya", effectstest.SacrificeInsteadLandOracleIDs["Heart of Yavimaya"])
	if effectstest.PendingOfKind(g, game.PendingChoiceEntrySacrifice) == nil {
		t.Fatal("setup: Heart of Yavimaya did not ask")
	}
	return g
}

// corpusDredgeOffer is a draw paused on a dredge offer (#4253).
func corpusDredgeOffer(t *testing.T) *game.Game {
	g := effectstest.NewCorpusGame(t)
	p := g.Seats[g.Turn.ActiveSeat]
	effectstest.GyCardWithOracle(p, "Golgari Thug", "Creature — Human Warrior", effectstest.GolgariThugOracle)
	effectstest.DrawN(g, p, 1)
	if effectstest.OptionalOffer(g, p) == nil {
		t.Fatal("setup: Golgari Thug's dredge was not offered")
	}
	return g
}

// corpusRiotEntry is a riot creature spell's entry paused on riot's
// question (#4253).
func corpusRiotEntry(t *testing.T) *game.Game {
	g := effectstest.NewCorpusGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	id := uuid.New()
	me.Hand.PushTop(game.Card{
		InstanceID: id, Name: "Zhur-Taa Goblin", TypeLine: "Creature — Goblin Berserker",
		Power: 2, Toughness: 2, Keywords: []string{game.KeywordRiot}, Owner: me.ID, Controller: me.ID,
	})
	effectstest.AdvanceToMain(t, g)
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{}); err != nil {
		t.Fatal(err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.PendingOfKind(g, game.PendingChoiceEntryRiot) == nil {
		t.Fatal("setup: riot was not asked")
	}
	return g
}

// corpusDampingEngineIgnore is #1986's stored shape: the ignore record a
// CR 116.2d special action writes, live when the restore point is taken.
func corpusDampingEngineIgnore(t *testing.T) *game.Game {
	g := effectstest.NewCorpusGame(t)
	effectstest.ToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	engine := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: "Damping Engine", TypeLine: "Artifact",
		OracleID: effectstest.DampingEngineOracle, Owner: me.ID, Controller: me.ID,
	})
	bear := effectstest.PushBattlefieldCardWithTimestamp(g, corpusCreature(me.ID, "Grizzly Bears", 2, 2))
	if err := g.PerformSpecialAction(me.ID, engine, game.SpecialActionIgnoreEffect,
		game.SpecialActionParams{SacrificeID: bear}); err != nil {
		t.Fatalf("setup: ignore: %v", err)
	}
	if n := len(g.ScopedEffects); n != 1 || g.ScopedEffects[0].Mods[0].Kind != game.ModIgnoreEffect {
		t.Fatalf("setup: scoped records = %+v, want one ignoreEffect", g.ScopedEffects)
	}
	return g
}

// corpusShamansTrance is #1987's stored shapes: the own-graveyard ban
// on every other player and a permission over each of their graveyards.
func corpusShamansTrance(t *testing.T) *game.Game {
	g := effectstest.NewCorpusGame(t)
	effectstest.ToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.CastCatalogSpell(t, g, cardssh.ShamansTranceName, "Instant", cardssh.ShamansTranceOracle, nil)
	effectstest.PassPriorityAroundTable(t, g)
	if n := len(g.ScopedEffects); n != 1 || g.ScopedEffects[0].Mods[0].Kind != game.ModCantPlayFromOwnGraveyard {
		t.Fatalf("setup: scoped records = %+v, want one cantPlayFromOwnGraveyard", g.ScopedEffects)
	}
	if got, want := len(me.CastPermissions), len(g.Seats)-1; got != want {
		t.Fatalf("setup: the caster holds %d permissions, want %d", got, want)
	}
	return g
}

// corpusDelayedTriggerObjects is #2099's stored shape: a delayed
// trigger whose body names more than one object.
func corpusDelayedTriggerObjects(t *testing.T) *game.Game {
	g := effectstest.NewCorpusGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	target := effectstest.PushGraveyardCardTyped(me, "Old Friend", "Creature — Human")
	bear := effectstest.PushBattlefieldCardWithTimestamp(g, corpusCreature(me.ID, "Grizzly Bears", 2, 2))
	if _, err := effectstest.CastWithTapParams(t, g, "Rescue from the Underworld", "Instant", "{4}{B}", effectstest.RescueFromTheUnderworldOracle, game.CastSpellParams{
		Targets:      []game.TargetRef{{Kind: game.TargetCard, ID: target}},
		SacrificeIDs: []uuid.UUID{bear},
	}); err != nil {
		t.Fatalf("setup: cast Rescue from the Underworld: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if len(g.DelayedTriggers) != 1 || len(g.DelayedTriggers[0].Params.Objects) != 2 {
		t.Fatalf("setup: want one delayed trigger naming two objects, got %+v", g.DelayedTriggers)
	}
	return g
}

// corpusManaPoolRuns is #3041's stored shape: a pool of runs, and a
// payment record that took part of one.
func corpusManaPoolRuns(t *testing.T) *game.Game {
	g := effectstest.NewCorpusGame(t)
	active := g.Seats[g.Turn.ActiveSeat]
	for g.Turn.Step != game.StepPrecombatMain {
		if _, err := g.AdvanceStep(); err != nil {
			t.Fatalf("AdvanceStep: %v", err)
		}
	}
	marwyn, temple := uuid.New(), uuid.New()
	g.WithWriteLock(func() {
		for range 7 {
			active.ManaPool.AddMana(game.ManaToken{Color: "G", Source: marwyn, SourceKinds: game.ManaSourceCreature})
		}
		active.ManaPool.AddMana(game.ManaToken{Color: "R"})
		for range 2 {
			active.ManaPool.AddMana(game.ManaToken{
				Color: "C", Source: temple, SourceKinds: game.ManaSourceLand,
				Restrictions: []string{game.ManaRestrictSubtype("Eldrazi")},
			})
		}
	})
	id := uuid.New()
	active.Hand.PushTop(game.Card{
		InstanceID: id, Name: "Grizzly Bears", TypeLine: "Creature — Bear",
		ManaCost: "{1}{G}", Power: 2, Toughness: 2,
		Owner: active.ID, Controller: active.ID,
	})
	if err := g.CastSpell(active.ID, id, game.CastSpellParams{Strict: true}); err != nil {
		t.Fatalf("cast Grizzly Bears: %v", err)
	}
	// The {G} pays {G} out of the long run and the {R} pays the {1}
	// (colourless first, then W U B R G), so the record holds two runs.
	if len(active.ManaPool) != 2 || active.ManaPool.Total() != 8 {
		t.Fatalf("setup: pool is %v, want two runs holding 6 {G} and 2 restricted {C}", active.ManaPool)
	}
	return g
}

// corpusSideboardOutsideTheGame is newCorpusGame's table with a
// sideboard on each seat (ADR 0191): seat 0 keeps three cards outside
// the game and has revealed one of them, seat 1 has already brought one
// into its hand.
func corpusSideboardOutsideTheGame(t *testing.T) *game.Game {
	t.Helper()
	g := game.NewGame()
	for i, name := range []string{"P1", "P2"} {
		deck := []game.Card{{
			InstanceID:  uuid.New(),
			Name:        fmt.Sprintf("Test Commander %d", i+1),
			TypeLine:    "Legendary Creature — Test",
			Power:       3,
			Toughness:   3,
			IsCommander: true,
		}}
		for range 11 {
			deck = append(deck, game.Card{InstanceID: uuid.New(), Name: "Forest", TypeLine: "Basic Land — Forest"})
		}
		for _, side := range []struct{ Name, TypeLine string }{
			{"Burning Wish", "Sorcery"}, {"Lightning Bolt", "Instant"}, {"Grizzly Bears", "Creature — Bear"},
		} {
			deck = append(deck, game.Card{
				InstanceID: uuid.New(), Name: side.Name, TypeLine: side.TypeLine, IsSideboard: true,
			})
		}
		if _, err := g.AddPlayer(name, deck); err != nil {
			t.Fatalf("AddPlayer: %v", err)
		}
	}
	if err := g.StartWithSource(rand.NewPCG(522, 7)); err != nil {
		t.Fatalf("StartWithSource: %v", err)
	}
	for _, p := range g.Seats {
		if err := g.KeepHand(p.ID); err != nil {
			t.Fatalf("KeepHand: %v", err)
		}
	}
	g.WithWriteLock(func() {
		// Seat 0 revealed its Burning Wish.
		g.RevealOutsideForEffect(game.RevealSpec{
			Player: g.Seats[0].ID, Reason: "corpus — reveal a card from outside the game",
			Cards: []uuid.UUID{g.Seats[0].SideboardCards()[0].InstanceID},
		})
		// Seat 1 brought its Grizzly Bears into its hand.
		if err := g.BringFromOutsideForEffect(g.Seats[1].ID, g.Seats[1].SideboardCards()[2].InstanceID); err != nil {
			t.Fatalf("bring in seat 1's card: %v", err)
		}
	})
	return g
}

// corpusCompanionWaiting is newCorpusGame with a Jegantha, the
// Wellspring revealed by each seat (ADR 0172): seat 0's still outside
// the game, seat 1's taken with the companion special action.
func corpusCompanionWaiting(t *testing.T) *game.Game {
	t.Helper()
	g := game.NewGame()
	for i, name := range []string{"P1", "P2"} {
		deck := []game.Card{{
			InstanceID:  uuid.New(),
			Name:        fmt.Sprintf("Test Commander %d", i+1),
			TypeLine:    "Legendary Creature — Test",
			Power:       3,
			Toughness:   3,
			IsCommander: true,
		}}
		for range 11 {
			deck = append(deck, game.Card{InstanceID: uuid.New(), Name: "Forest", TypeLine: "Basic Land — Forest"})
		}
		deck = append(deck, game.Card{
			InstanceID:  uuid.New(),
			Name:        "Jegantha, the Wellspring",
			OracleID:    "f0587c55-06c1-4930-a62e-668f37464ce9",
			TypeLine:    "Legendary Creature — Elemental Elk",
			ManaCost:    "{4}{R/G}",
			Power:       5,
			Toughness:   5,
			IsCompanion: true,
		})
		if _, err := g.AddPlayer(name, deck); err != nil {
			t.Fatalf("AddPlayer: %v", err)
		}
	}
	if err := g.StartWithSource(rand.NewPCG(522, 6)); err != nil {
		t.Fatalf("StartWithSource: %v", err)
	}
	for _, p := range g.Seats {
		if err := g.KeepHand(p.ID); err != nil {
			t.Fatalf("KeepHand: %v", err)
		}
	}
	// Seat 1 has already paid {3} for its companion.
	p := g.Seats[1]
	c, ok := p.CompanionCard()
	if !ok {
		t.Fatal("setup: seat 1 has no companion waiting")
	}
	g.WithWriteLock(func() {
		g.Turn.ActiveSeat = 1
		g.Turn.PriorityHolder = 1
		g.Turn.Phase = game.PhasePrecombatMain
		g.Turn.Step = game.StepPrecombatMain
		for range 3 {
			p.ManaPool.AddMana(game.ManaToken{Color: "G"})
		}
	})
	if err := g.PerformSpecialAction(p.ID, c.InstanceID, game.SpecialActionCompanion, game.SpecialActionParams{Strict: true}); err != nil {
		t.Fatalf("take seat 1's companion: %v", err)
	}
	g.WithWriteLock(func() {
		g.Turn.ActiveSeat = 0
		g.Turn.PriorityHolder = 0
	})
	return g
}

// corpusExaltedTriggerPending is a real Noble Hierarch's exalted
// trigger (#2538: an engine trigger with no catalog row) waiting on the
// stack in the declare attackers step, a lone 2/2 attacking.
func corpusExaltedTriggerPending(t *testing.T) *game.Game {
	g := effectstest.NewCorpusGame(t)
	me := g.Seats[g.Turn.ActiveSeat].ID
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)].ID
	hierarch := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: "Noble Hierarch", TypeLine: "Creature — Human Druid",
		OracleID: effectstest.NobleHierarchOracle, Power: 0, Toughness: 1, Keywords: []string{game.KeywordExalted},
		Owner: me, Controller: me,
	})
	bear := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: "Grizzly Bears", TypeLine: "Creature — Bear",
		Power: 2, Toughness: 2, Owner: me, Controller: me,
	})
	effectstest.DeclareAttack(t, g, opp, bear)
	it := effectstest.CorpusSettleTrigger(t, g, hierarch)
	if it.Body != "exalted/pump" || it.Params.Object.ID != bear {
		t.Fatalf("setup: the exalted trigger is %+v, want body exalted/pump pinned to the attacker", it)
	}
	return g
}

// corpusUntilYouExileAnother is #2539's stored shape, made by the card
// that makes it.
func corpusUntilYouExileAnother(t *testing.T) *game.Game {
	g := effectstest.NewCorpusGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	amulet := effectstest.PushCatalogPermanent(g, me.ID, "Unstable Amulet", "Artifact", effectstest.EuaUnstableAmulet, false)
	effectstest.SetEnergy(t, g, me, 4)
	first := effectstest.EuaTop(g, me, "Lightning Bolt", "Instant", "{R}")
	effectstest.EuaActivate(t, g, me, amulet)
	second := effectstest.EuaTop(g, me, "Mountain", "Basic Land — Mountain", "")
	effectstest.EuaActivate(t, g, me, amulet)
	if effectstest.EuaPlayable(g, me, first) || !effectstest.EuaPlayable(g, me, second) {
		t.Fatal("setup: want the first window ended and the second open")
	}
	if n := len(me.CastPermissions); n != 2 {
		t.Fatalf("setup: %d stored permissions, want the ended one and the open one", n)
	}
	return g
}

// corpusRevealedHandPickHand gives seat 1 a land and two spells, seat 1
// a graveyard card, and returns the chooser and the victim.
func corpusRevealedHandPickHand(g *game.Game) (*game.Player, *game.Player) {
	chooser, victim := g.Seats[0], g.Seats[1]
	g.WithWriteLock(func() {
		victim.Hand.Cards = nil
		for _, c := range []game.Card{
			{Name: "Forest", TypeLine: "Basic Land — Forest"},
			{Name: "Grizzly Bears", TypeLine: "Creature — Bear", ManaCost: "{1}{G}", Colors: []string{"G"}, Power: 2, Toughness: 2},
			{Name: "Divination", TypeLine: "Sorcery", ManaCost: "{2}{U}", Colors: []string{"U"}},
		} {
			c.InstanceID, c.Owner, c.Controller = uuid.New(), victim.ID, victim.ID
			victim.Hand.PushTop(c)
		}
		victim.Graveyard.PushTop(game.Card{InstanceID: uuid.New(), Name: "Swamp", TypeLine: "Basic Land — Swamp",
			Owner: victim.ID, Controller: victim.ID})
	})
	return chooser, victim
}

// corpusRevealedHandPick raises d and fails unless a prompt went up.
func corpusRevealedHandPick(t *testing.T, g *game.Game, d game.RevealedHandDiscard) {
	t.Helper()
	var id uuid.UUID
	var err error
	g.WithWriteLock(func() { id, err = g.RevealedHandPickForEffect(d) })
	if err != nil || id == uuid.Nil {
		t.Fatalf("setup: the revealed-hand pick did not go up: %v", err)
	}
}

func corpusRevealedHandPickOptional(t *testing.T) *game.Game {
	g := effectstest.NewCorpusGame(t)
	chooser, victim := corpusRevealedHandPickHand(g)
	corpusRevealedHandPick(t, g, game.RevealedHandDiscard{
		Chooser: chooser.ID, FromPlayer: victim.ID, Count: 1, Reason: "Nightsnare",
		Filter: func(c game.Card) bool { return !c.IsLand() }, Label: "nonland card",
		Optional: true, Then: cardsn.NightsnareIfYouDont,
	})
	return g
}

func corpusRevealedHandPickExile(t *testing.T) *game.Game {
	g := effectstest.NewCorpusGame(t)
	chooser, victim := corpusRevealedHandPickHand(g)
	corpusRevealedHandPick(t, g, game.RevealedHandDiscard{
		Chooser: chooser.ID, FromPlayer: victim.ID, Count: 1, Reason: "Agonizing Remorse",
		Filter: func(c game.Card) bool { return !c.IsLand() }, Label: "nonland card",
		Destination: game.PickExile, FromGraveyard: true,
	})
	return g
}

func corpusRevealedHandPickMeasures(t *testing.T) *game.Game {
	g := effectstest.NewCorpusGame(t)
	chooser, victim := corpusRevealedHandPickHand(g)
	corpusRevealedHandPick(t, g, game.RevealedHandDiscard{
		Chooser: chooser.ID, FromPlayer: victim.ID, Count: 1, Reason: "Talara's Bane",
		Filter: func(c game.Card) bool { return c.IsCreature() }, Label: "green or white creature card",
		Then: cardssy.TalarasBaneGainToughness, Measure: func(c game.Card) int { return c.Toughness },
	})
	return g
}

// corpusOpeningRollTie is ADR 0121 §1's board: four seats roll for the
// first turn on a key whose round 1 ties seats 2 and 3 on 8. Seats 2,
// 0 and 3 roll for themselves, the host (seat 0) rolls for seat 1, and
// in round 2 seat 3 has rolled and seat 2 has not.
func corpusOpeningRollTie(t *testing.T) *game.Game {
	t.Helper()
	g := game.NewGame()
	for i, name := range []string{"P1", "P2", "P3", "P4"} {
		deck := []game.Card{{
			InstanceID:  uuid.New(),
			Name:        fmt.Sprintf("Test Commander %d", i+1),
			TypeLine:    "Legendary Creature — Test",
			Power:       3,
			Toughness:   3,
			IsCommander: true,
		}}
		for range 11 {
			deck = append(deck, game.Card{InstanceID: uuid.New(), Name: "Forest", TypeLine: "Basic Land — Forest"})
		}
		if _, err := g.AddPlayer(name, deck); err != nil {
			t.Fatalf("AddPlayer: %v", err)
		}
	}
	if err := g.StartWithOpeningRoll(rand.New(rand.NewPCG(22, 2048))); err != nil {
		t.Fatalf("StartWithOpeningRoll: %v", err)
	}
	for _, seat := range []int{2, 0, 3} {
		if err := g.RollOpening(g.Seats[seat].ID); err != nil {
			t.Fatalf("RollOpening seat %d: %v", seat, err)
		}
	}
	if err := g.HostRollRemaining(g.Seats[0].ID); err != nil {
		t.Fatalf("HostRollRemaining: %v", err)
	}
	if err := g.RollOpening(g.Seats[3].ID); err != nil {
		t.Fatalf("RollOpening seat 3 in round 2: %v", err)
	}
	or := g.OpeningRoll
	if or == nil || len(or.Rounds) != 2 || len(or.Rounds[1].Seats) != 2 || len(or.Rounds[1].Rolls) != 1 || or.Chooser != -1 {
		t.Fatalf("opening roll = %+v, want round 2 of seats 2 and 3 with one die rolled", or)
	}
	return g
}

// corpusRevealedHandDiscard is ADR 0116 §9's board: seat 1 has
// revealed a hand of a Forest and two spells, and seat 0's "choose a
// nonland card" prompt is open over the two spells.
func corpusRevealedHandDiscard(t *testing.T) *game.Game {
	g := effectstest.NewCorpusGame(t)
	chooser, victim := g.Seats[0], g.Seats[1]
	g.WithWriteLock(func() {
		victim.Hand.Cards = nil
		for _, c := range []game.Card{
			{Name: "Forest", TypeLine: "Basic Land — Forest"},
			{Name: "Lightning Bolt", TypeLine: "Instant", ManaCost: "{R}", Colors: []string{"R"}},
			{Name: "Divination", TypeLine: "Sorcery", ManaCost: "{2}{U}", Colors: []string{"U"}},
		} {
			c.InstanceID, c.Owner, c.Controller = uuid.New(), victim.ID, victim.ID
			victim.Hand.PushTop(c)
		}
		g.QueueDiscardFromRevealedHand(game.RevealedHandDiscard{
			Chooser: chooser.ID, FromPlayer: victim.ID, Count: 1, Reason: "Thoughtseize",
			Filter: func(c game.Card) bool { return !c.IsLand() },
			Label:  "nonland card",
		})
	})
	if len(g.PendingChoices) != 1 || len(g.PendingChoices[0].DiscardOptions) != 2 {
		t.Fatal("setup: the revealed-hand pick is not open over the two spells")
	}
	return g
}

// corpusCommanderInGraveyard moves seat 1's commander from its command
// zone into its graveyard and returns it.
func corpusCommanderInGraveyard(t *testing.T, g *game.Game) (*game.Player, uuid.UUID) {
	t.Helper()
	p := g.Seats[1]
	if p.Command.Size() == 0 {
		t.Fatal("setup: seat 1 has no commander in the command zone")
	}
	id := p.Command.Cards[0].InstanceID
	g.WithWriteLock(func() {
		if _, err := game.MoveCard(p.Command, p.Graveyard, id); err != nil {
			t.Fatalf("setup: move the commander to the graveyard: %v", err)
		}
	})
	return p, id
}

// corpusCommanderReturnDue is ADR 0115 §8's first board: a commander
// put into its graveyard since the last state-based action check, so
// CR 903.9a still owes its owner the question. The mark is set by hand
// because ADR 0115 PR 2 ships the state-based action switched off.
func corpusCommanderReturnDue(t *testing.T) *game.Game {
	g := effectstest.NewCorpusGame(t)
	p, id := corpusCommanderInGraveyard(t, g)
	g.WithWriteLock(func() {
		for i := range p.Graveyard.Cards {
			if p.Graveyard.Cards[i].InstanceID == id {
				p.Graveyard.Cards[i].CommanderReturnDue = true
			}
		}
	})
	return g
}

// corpusCommanderReturnPrompt is ADR 0115 §8's second board: the check
// has asked, so the mark is gone and the commander_return prompt is
// open to the commander's owner.
func corpusCommanderReturnPrompt(t *testing.T) *game.Game {
	g := effectstest.NewCorpusGame(t)
	p, id := corpusCommanderInGraveyard(t, g)
	g.WithWriteLock(func() {
		g.QueueChoiceForEffect(game.PendingChoice{
			Kind:    game.PendingChoiceCommanderReturn,
			Chooser: p.ID,
			Count:   1,
			Source:  id,
			Reason:  "Test Commander 2 — put it into the command zone?",
		})
	})
	return g
}

// corpusSacrificeCostObjects is Fling cast at the next seat, its
// additional cost paid with a 3/3 that has a +1/+1 counter (ADR 0113
// §1): the payment record names the creature and the turn's last-known
// record holds it as it left.
func corpusSacrificeCostObjects(t *testing.T) *game.Game {
	g := effectstest.NewCorpusGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	foe := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	beast := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: "Beast", TypeLine: "Creature — Beast",
		Power: 3, Toughness: 3, Owner: me.ID, Controller: me.ID,
		Counters: map[string]int{game.CounterPlusOne: 1},
	})
	id, err := effectstest.CastWithTapParams(t, g, "Fling", "Instant", "{1}{R}", flingOracle, game.CastSpellParams{
		Targets:      []game.TargetRef{{Kind: game.TargetPlayer, ID: foe.ID}},
		SacrificeIDs: []uuid.UUID{beast},
	})
	if err != nil {
		t.Fatalf("setup: cast Fling: %v", err)
	}
	if item := g.StackMeta[id]; item == nil || len(item.Paid.SacrificedObjects) != 1 {
		t.Fatal("setup: Fling's payment record names no sacrificed creature")
	}
	return g
}

// corpusTheRing is two players the Ring has tempted once each, a
// Ring-bearer each: one chosen at the ring_bearer prompt, one forced.
func corpusTheRing(t *testing.T) *game.Game {
	g := effectstest.NewCorpusGame(t)
	me, opp := g.Seats[0].ID, g.Seats[1].ID
	bearer := effectstest.PushBattlefieldCardWithTimestamp(g, corpusCreature(me, "Grizzly Bears", 2, 2))
	effectstest.PushBattlefieldCardWithTimestamp(g, corpusCreature(me, "Runeclaw Bear", 2, 2))
	theirs := effectstest.PushBattlefieldCardWithTimestamp(g, corpusCreature(opp, "Balduvian Bears", 2, 2))
	var err error
	g.WithWriteLock(func() {
		if err = g.RingTemptsKeyedForEffect(me, uuid.Nil, game.KeyedTail{}); err == nil {
			err = g.RingTemptsKeyedForEffect(opp, uuid.Nil, game.KeyedTail{})
		}
	})
	if err != nil {
		t.Fatalf("setup: %v", err)
	}
	var prompt *game.PendingChoice
	for _, c := range g.PendingChoices {
		if c != nil && c.Kind == game.PendingChoiceRingBearer {
			prompt = c
		}
	}
	if prompt == nil {
		t.Fatal("setup: two creatures and no ring_bearer prompt")
	}
	if err := g.ResolveRingBearer(prompt.ID, me, []uuid.UUID{bearer}); err != nil {
		t.Fatalf("setup: ResolveRingBearer: %v", err)
	}
	g.ReadSnapshot(func() {
		if game.RingBearerOf(g, me) != bearer || game.RingBearerOf(g, opp) != theirs {
			t.Fatal("setup: the Ring-bearers are not the ones chosen")
		}
	})
	return g
}

// corpusTheRingLevel4 is the Ring at levels 4 and 1, a Ring-bearer
// each, and line 3's delayed sacrifice scheduled against the second
// player's Ring-bearer, as if it had blocked the first player's.
func corpusTheRingLevel4(t *testing.T) *game.Game {
	g := effectstest.NewCorpusGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	mine := effectstest.PushBattlefieldCardWithTimestamp(g, corpusCreature(me.ID, "Grizzly Bears", 2, 2))
	theirs := effectstest.PushBattlefieldCardWithTimestamp(g, corpusCreature(opp.ID, "Balduvian Bears", 2, 2))
	var err error
	g.WithWriteLock(func() {
		for i := 0; i < 4 && err == nil; i++ {
			err = g.RingTemptsKeyedForEffect(me.ID, uuid.Nil, game.KeyedTail{})
		}
		if err == nil {
			err = g.RingTemptsKeyedForEffect(opp.ID, uuid.Nil, game.KeyedTail{})
		}
		if err != nil {
			return
		}
		var emblem *game.Card
		for i := range me.Emblems.Cards {
			if me.Emblems.Cards[i].IsRingEmblem() {
				emblem = &me.Emblems.Cards[i]
			}
		}
		if emblem == nil {
			t.Fatal("setup: no Ring emblem")
		}
		blocker, _ := g.LookupCardForEffect(theirs)
		item := game.NewTriggeredItem(emblem, effects.TheRingSacrificeLabel)
		item.Params.Object = game.ObjectRef{ID: theirs, Epoch: blocker.ObjectEpoch}
		err = effects.TheRingScheduleBlockerSacrifice(g, item)
	})
	if err != nil {
		t.Fatalf("setup: %v", err)
	}
	g.ReadSnapshot(func() {
		if game.RingBearerOf(g, me.ID) != mine || game.RingBearerOf(g, opp.ID) != theirs ||
			game.RingTemptCount(g, me.ID) != 4 || game.RingTemptCount(g, opp.ID) != 1 {
			t.Fatal("setup: the Ring-bearers or the counts are not the ones arranged")
		}
	})
	if len(g.DelayedTriggers) != 1 {
		t.Fatalf("setup: %d delayed triggers, want the one sacrifice", len(g.DelayedTriggers))
	}
	return g
}

// corpusMaxHandSizeGrant is ADR 0113 §3's one stored shape: a stamped
// player grant (Finale of Revelation's), folded before a later Null
// Profusion, so the player's maximum is two.
func corpusMaxHandSizeGrant(t *testing.T) *game.Game {
	g := effectstest.NewCorpusGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	g.WithWriteLock(func() {
		if err := g.SetMaxHandSizeForEffect(me.ID, game.NoMaxHandSize); err != nil {
			t.Fatalf("setup: grant: %v", err)
		}
	})
	effectstest.PushCatalogPermanent(g, me.ID, "Null Profusion", "Enchantment", effectstest.MhNullProfusionOracle, false)
	if me.MaxHandSizeAt == 0 {
		t.Fatal("setup: the grant was not stamped")
	}
	if got := effectstest.MhMax(g, me); got != 2 {
		t.Fatalf("setup: maximum hand size = %d, want 2", got)
	}
	return g
}

// corpusToAndByShields is ADR 0108 Delivery PR 7's shapes, made by the
// cards that make them.
func corpusToAndByShields(t *testing.T) *game.Game {
	g := effectstest.NewCorpusGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	a := effectstest.PushBattlefieldCardWithTimestamp(g, corpusCreature(me.ID, "Grizzly Bears", 2, 2))
	b := effectstest.PushBattlefieldCardWithTimestamp(g, corpusCreature(opp.ID, "Hill Giant", 3, 3))
	c := effectstest.PushBattlefieldCardWithTimestamp(g, corpusCreature(me.ID, "Knight", 2, 2))
	gold := effectstest.PushBattlefieldCardWithTimestamp(g, corpusCreature(me.ID, "Gold Knight", 2, 2))
	effectstest.FindBattlefieldCardForTest(g, gold).Colors = []string{"W", "U"}
	effectstest.CastCatalogSpell(t, g, "Energy Arc", "Instant", effectstest.Pr7aEnergyArc, []game.TargetRef{effectstest.Pr7aCard(a), effectstest.Pr7aCard(b)})
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.CastCatalogSpell(t, g, "Redeem", "Instant", effectstest.Pr7aRedeem, []game.TargetRef{effectstest.Pr7aCard(a), effectstest.Pr7aCard(c)})
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.CastCatalogSpell(t, g, "Brace for Impact", "Instant", effectstest.Pr7aBraceForImpact, []game.TargetRef{effectstest.Pr7aCard(gold)})
	effectstest.PassPriorityAroundTable(t, g)
	if n := effectstest.Pr7aShields(g); n != 3 {
		t.Fatalf("setup: %d preventFromSource records, want 3", n)
	}
	return g
}

// corpusShieldFollowUps is ADR 0108 owner decision 2: preventDamage and
// preventCombatDamage carrying Then, and Mod.To.
func corpusShieldFollowUps(t *testing.T) *game.Game {
	g := effectstest.NewCorpusGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	dragon := effectstest.PushBattlefieldCardWithTimestamp(g, corpusCreature(opp.ID, "Shivan Dragon", 5, 5))
	knight := effectstest.PushBattlefieldCardWithTimestamp(g, corpusCreature(me.ID, "Knight", 2, 4))
	g.WithWriteLock(func() {
		g.RecomputeLayersIfStaleLocked()
		g.PreventNextDamageThenThisTurnForEffect(uuid.Nil, knight, 3, false,
			game.ShieldFollowUp{Controller: me.ID, Body: effects.CountersOnItPerPreventedBody}, "Test of Faith — prevent the next 3 damage")
		g.PreventNextDamageThenThisTurnForEffect(uuid.Nil, me.ID, 4, false,
			game.ShieldFollowUp{Controller: me.ID, Body: effects.DealThatMuchToTheChosenTargetBody, To: opp.ID}, "Vengeful Archon — prevent the next 4 damage")
		g.PreventCombatDamageThenThisTurnForEffect(uuid.Nil, me.ID,
			game.ShieldFollowUp{Controller: me.ID, Body: effects.ShieldGainLifeEqualBody}, "prevent all combat damage that would be dealt to you this turn")
		// Test of Faith's shield takes 1 of the dragon's damage, leaving 2,
		// and its follow-up puts the counter on.
		if err := g.DealDamageToCreatureForEffect(dragon, knight, 1); err != nil {
			t.Fatal(err)
		}
	})
	if n := len(g.ScopedEffects); n != 3 {
		t.Fatalf("setup: %d scoped records, want 3", n)
	}
	return g
}

// corpusGrantedManaSpentReaders is ADR 0109 §11's data, made by the cards
// that write it.
func corpusGrantedManaSpentReaders(t *testing.T) *game.Game {
	g := effectstest.NewCorpusGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AdvanceToMain(t, g)
	orb := effectstest.PushCatalogPermanent(g, me.ID, "Carnelian Orb of Dragonkind", "Artifact", effectstest.GmrCarnelianOrbOracle, false)
	effectstest.ActivateManaFor(t, g, me.ID, orb, 0, game.ManaAbilityParams{})
	dragon := effectstest.CastFromHandForTest(t, g, me, "Test Dragon", "Creature — Dragon", "{R}", "", game.CastSpellParams{Strict: true})
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Battlefield.Contains(dragon) {
		t.Fatal("setup: the Dragon did not resolve")
	}
	servant := effectstest.PushCatalogPermanent(g, me.ID, "Generator Servant", "Creature — Elemental", effectstest.GmrGeneratorServantOracle, false)
	effectstest.ActivateManaFor(t, g, me.ID, servant, 0, game.ManaAbilityParams{})
	palace := effectstest.PushCatalogPermanent(g, me.ID, "Opal Palace", "Land", effectstest.GmrOpalPalaceOracle, false)
	effectstest.FloatForTest(g, me, "C")
	effectstest.ActivateManaFor(t, g, me.ID, palace, 1, game.ManaAbilityParams{Colors: []string{"G"}})
	array := effectstest.PushCatalogPermanent(g, me.ID, "Solar Array", "Artifact", effectstest.GmrSolarArrayOracle, false)
	effectstest.ActivateManaFor(t, g, me.ID, array, 0, game.ManaAbilityParams{Colors: []string{"W"}})
	return g
}

// corpusNarset is ADR 0109 §5's stored shapes, made by the card: the −2
// resolved (its delayed trigger waiting for the next instant or sorcery
// cast from hand) and the −9 resolved from a second Narset (its emblem).
func corpusNarset(t *testing.T) *game.Game {
	g := effectstest.NewCorpusGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.ToMain(t, g)
	// The frozen v8 fixture records the type line the old helper built
	// from the name ("— Narset Transcendent"), and a fixture is never
	// edited, so this board keeps building exactly that (#2803).
	const fixtureLine = "Legendary Planeswalker — Narset Transcendent"
	waiting := effectstest.PushCatalogWalkerWithLine(g, me.ID, "Narset Transcendent", fixtureLine, effectstest.NarsetOracle, 6)
	effectstest.B16Activate(t, g, me.ID, waiting, 1, game.ActivateAbilityParams{})
	ultimate := effectstest.PushCatalogWalkerWithLine(g, me.ID, "Narset Transcendent", fixtureLine, effectstest.NarsetOracle, 9)
	effectstest.B16Activate(t, g, me.ID, ultimate, 2, game.ActivateAbilityParams{})
	if len(g.DelayedTriggers) != 1 || me.Emblems == nil || len(me.Emblems.Cards) != 1 {
		t.Fatalf("setup: %d delayed triggers and an emblem zone %v, want one of each", len(g.DelayedTriggers), me.Emblems)
	}
	return g
}

// corpusGrantedLoyaltyOnStack is Teferi's Talent's granted −12,
// activated on the planeswalker it enchants and waiting on the stack:
// a grant ref, and the Talent as the item's grantor.
func corpusGrantedLoyaltyOnStack(t *testing.T) *game.Game {
	g := effectstest.NewCorpusGame(t)
	effectstest.ToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat].ID
	walker := effectstest.TalentWalker(g, me, 13)
	talent := effectstest.TalentOn(g, me, "Teferi's Talent", effectstest.TeferisTalentOracle, walker)
	idx, ref := effectstest.GrantedLoyaltyRow(t, g, walker, "−12")
	if err := g.ActivateCatalogAbility(me, walker, idx, game.ActivateAbilityParams{Ref: ref}); err != nil {
		t.Fatalf("setup: activate the granted −12: %v", err)
	}
	if it := effectstest.TalentStackItem(g, walker); it == nil || it.GrantedBy != talent {
		t.Fatalf("setup: the −12 is not on the stack with its grantor: %+v", it)
	}
	return g
}

// corpusLoseLandTypes is ADR 0109 §2's loseLandTypes kind, made by the
// card that writes it: Ultima attacks and blights a land.
func corpusLoseLandTypes(t *testing.T) *game.Game {
	g := effectstest.NewCorpusGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	land := effectstest.PushLandFor(g, opp.ID, "Forest", "Basic Land — Forest")
	effectstest.LlAttackWithUltima(t, g, me.ID, opp.ID, land)
	effectstest.AdvanceTo(t, g, game.StepPostcombatMain)
	if len(g.ScopedEffects) != 1 {
		t.Fatalf("setup: %d scoped records, want 1", len(g.ScopedEffects))
	}
	return g
}

// corpusDurations is ADR 0109's new duration fields, made by the cards
// that write them.
func corpusDurations(t *testing.T) *game.Game {
	g := effectstest.NewCorpusGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	effectstest.PushLandFor(g, me.ID, "Island", "Basic Land — Island") // or Seasinger's state trigger sacrifices it
	effectstest.PushLandFor(g, opp.ID, "Island", "Basic Land — Island")
	seasinger := effectstest.PushCatalogPermanent(g, me.ID, "Seasinger", "Creature — Merfolk", effectstest.RtSeasingerOracle, false)
	victim := effectstest.CtrlPushCreature(g, opp.ID, "Bear")
	if err := g.ActivateCatalogAbility(me.ID, seasinger, 0, game.ActivateAbilityParams{Targets: effectstest.LtCardTarget(victim)}); err != nil {
		t.Fatalf("setup: Seasinger: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	morgul := effectstest.PushCatalogPermanent(g, me.ID, "Minas Morgul, Dark Fortress", "Legendary Land", effectstest.RtMinasMorgulOracle, false)
	mine := effectstest.CtrlPushCreature(g, me.ID, "Wolf")
	effectstest.B06AddMana(me, "B", "C", "C", "C")
	if err := g.ActivateCatalogAbility(me.ID, morgul, 0, game.ActivateAbilityParams{Targets: effectstest.LtCardTarget(mine)}); err != nil {
		t.Fatalf("setup: Minas Morgul: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if len(g.ScopedEffects) != 2 {
		t.Fatalf("setup: %d scoped records, want 2", len(g.ScopedEffects))
	}
	return g
}

// corpusNextCombatDamageShield is Impulsive Maneuvers on the
// battlefield and the combat-only next-damage shield its losing flip
// makes on an attacker.
func corpusNextCombatDamageShield(t *testing.T) *game.Game {
	g := effectstest.NewCorpusGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	maneuvers := effectstest.B12Push(g, me.ID, "Impulsive Maneuvers", "Enchantment", "39a9323d-dddc-42ac-929d-3f4fa7c87567", 0, 0)
	attacker := effectstest.PushBattlefieldCardWithTimestamp(g, corpusCreature(me.ID, "Raider", 3, 3))
	g.WithWriteLock(func() {
		g.RecomputeLayersIfStaleLocked()
		ref, zone, ok := g.DamageSourceRefLocked(attacker)
		if !ok {
			t.Fatal("setup: the attacker is in no zone")
		}
		g.PreventNextDamageFromSourceForEffect(game.NextDamageShield{
			EffectSource: maneuvers, Controller: me.ID, Source: ref, SourceZone: zone, CombatOnly: true,
			Label: "Impulsive Maneuvers — prevent the next damage",
		})
	})
	if n := len(g.ScopedEffects); n != 1 || g.ScopedEffects[0].Mods[0].Kind != game.ModPreventNextCombatFromSource {
		t.Fatalf("setup: %d scoped records, want the one combat-only shield", n)
	}
	return g
}

// corpusMultiplyDamage is ADR 0108 §3's multiplier in each of its shapes.
func corpusMultiplyDamage(t *testing.T) *game.Game {
	g := effectstest.NewCorpusGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	effectstest.CastCatalogSpell(t, g, "Insult", "Sorcery", "47543892-4d60-4c6b-a6a4-69b9172af01e", nil)
	effectstest.PassPriorityAroundTable(t, g)
	gambler := effectstest.PushBattlefieldCardWithTimestamp(g, corpusCreature(me.ID, "Gambler", 2, 2))
	g.WithWriteLock(func() {
		g.RecomputeLayersIfStaleLocked()
		g.MultiplyDamageForEffect(game.DamageMultiplier{Controller: me.ID, Factor: 3, Sources: game.DamageSourcesYours,
			Recipients: game.DamageRecipientsOpponentsAndTheirPermanents, Label: "Isengard Unleashed"})
		g.MultiplyDamageForEffect(game.DamageMultiplier{Controller: me.ID, Factor: 2,
			Recipients: game.DamageRecipientsPlayerAndTheirPermanents, Player: opp.ID, UntilNextTurnOf: me.ID,
			Label: "Lightning, Army of One — Stagger"})
		g.MultiplyDamageForEffect(game.DamageMultiplier{Controller: me.ID, Factor: 2, Sources: game.DamageSourcesCreatures,
			Recipients: game.DamageRecipientsCreatures, CombatOnly: true, Label: "Blind Fury"})
		ref, zone, ok := g.DamageSourceRefLocked(gambler)
		if !ok {
			t.Fatal("setup: the gambler is in no zone")
		}
		g.MultiplyDamageForEffect(game.DamageMultiplier{Controller: me.ID, Factor: 2, Source: ref, SourceZone: zone,
			Next: true, Label: "Desperate Gambit — double the next damage"})
		// The next-time multiplier doubles the gambler's damage and is
		// spent for the rest of this batch.
		if err := g.DealDamageToPlayerForEffect(gambler, opp.ID, 1); err != nil {
			t.Fatal(err)
		}
	})
	n := 0
	for _, e := range g.ScopedEffects {
		for _, m := range e.Mods {
			if m.Kind == game.ModMultiplyDamage {
				n++
			}
		}
	}
	if n != 5 {
		t.Fatalf("setup: %d multipliers, want 5", n)
	}
	return g
}

// corpusLandTypes is ADR 0109 §1's setBasicLandTypes kind in each
// duration the catalog writes it with, made by the cards that write it.
func corpusLandTypes(t *testing.T) *game.Game {
	g := effectstest.NewCorpusGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	lands := make([]uuid.UUID, 4)
	for i := range lands {
		lands[i] = effectstest.PushLandFor(g, opp.ID, "Plains", "Basic Land — Plains")
	}
	mine := effectstest.PushLandFor(g, me.ID, "Swamp", "Basic Land — Swamp")
	// Gaea's Liege is a */* counting your Forests: one keeps it alive.
	effectstest.PushLandFor(g, me.ID, "Forest", "Basic Land — Forest")
	elf := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Llanowar Elves",
		TypeLine: "Creature — Elf Druid", Colors: []string{"G"}, Power: 1, Toughness: 1, Owner: me.ID, Controller: me.ID})
	activate := func(name, typeLine, oracle string, params game.ActivateAbilityParams) {
		t.Helper()
		src := effectstest.PushCatalogPermanent(g, me.ID, name, typeLine, oracle, false)
		if err := g.ActivateCatalogAbility(me.ID, src, 0, params); err != nil {
			t.Fatalf("setup: %s: %v", name, err)
		}
		effectstest.PassPriorityAroundTable(t, g)
	}
	activate("Tidal Warrior", "Creature — Merfolk Warrior", effectstest.LtTidalWarriorOracle, game.ActivateAbilityParams{Targets: effectstest.LtCardTarget(lands[0])})
	activate("Orcish Farmer", "Creature — Orc", effectstest.LtOrcishFarmerOracle, game.ActivateAbilityParams{Targets: effectstest.LtCardTarget(lands[1])})
	activate("Gaea's Liege", "Creature — Avatar", effectstest.LtGaeasLiegeOracle, game.ActivateAbilityParams{Targets: effectstest.LtCardTarget(lands[2])})
	activate("Thelonite Monk", "Creature — Insect Monk Cleric", effectstest.LtTheloniteMonkOracle,
		game.ActivateAbilityParams{Targets: effectstest.LtCardTarget(lands[3]), SacrificeIDs: []uuid.UUID{elf}})
	activate("Navigator's Compass", "Artifact", effectstest.LtNavigatorsCompassOracle, game.ActivateAbilityParams{Targets: effectstest.LtCardTarget(mine)})
	effectstest.AnswerOptionPick(t, g, me.ID, 4) // Forest
	if len(g.ScopedEffects) != 5 {
		t.Fatalf("setup: %d scoped records, want 5", len(g.ScopedEffects))
	}
	return g
}

// corpusSourceShields is ADR 0108 §7's ModPreventFromSource in each of
// its shapes, and Dark Sphere's half shield.
func corpusSourceShields(t *testing.T) *game.Game {
	g := effectstest.NewCorpusGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	dragon := effectstest.PushBattlefieldCardWithTimestamp(g, corpusCreature(opp.ID, "Shivan Dragon", 5, 5))
	knight := effectstest.PushBattlefieldCardWithTimestamp(g, corpusCreature(me.ID, "Knight", 2, 2))
	g.WithWriteLock(func() {
		g.RecomputeLayersIfStaleLocked()
		ref, zone, ok := g.DamageSourceRefLocked(dragon)
		if !ok {
			t.Fatal("setup: the dragon is in no zone")
		}
		g.PreventDamageFromSourceThisTurnForEffect(game.DamageShield{
			Controller: me.ID, Source: ref, SourceZone: zone, ProtectPlayer: me.ID,
			Then:  effects.PreventedBlackOrRedTriggerBody,
			Label: "Samite Ministration — prevent damage from a source this turn",
		})
		g.PreventDamageFromSourceThisTurnForEffect(game.DamageShield{
			Controller: me.ID, Source: ref, SourceZone: zone, ProtectPlayer: me.ID,
			ProtectTypes: []string{"creature"}, Amount: 3,
			Label: "Healing Grace — prevent damage from a source this turn",
		})
		g.PreventDamageFromSourceThisTurnForEffect(game.DamageShield{
			Controller: me.ID, Source: ref, SourceZone: zone, ProtectPermanent: knight, CombatOnly: true,
			Label: "Maze — prevent damage from a source this turn",
		})
		g.PreventDamageFromSourceThisTurnForEffect(game.DamageShield{
			Controller: me.ID, Queries: []game.PermanentQuery{effects.QueryColors("B"), effects.QueryColors("R")},
			Label: "Prismatic Strands — prevent damage from a source this turn",
		})
		g.PreventNextDamageFromSourceForEffect(game.NextDamageShield{
			Controller: me.ID, Source: ref, SourceZone: zone, ProtectPlayer: me.ID, Half: true,
			Label: "Dark Sphere — prevent the next damage from a source",
		})
		// The charged shield takes 1 of the dragon's damage to the
		// knight (the all-turn shield protects only me), leaving 2.
		if err := g.DealDamageToCreatureForEffect(dragon, knight, 1); err != nil {
			t.Fatal(err)
		}
	})
	if n := len(g.ScopedEffects); n != 5 {
		t.Fatalf("setup: %d scoped records, want 5", n)
	}
	return g
}

// corpusExileIfDies is ADR 0108 §1 and §2's two kinds in each of their
// shapes, made by the cards that make them.
func corpusExileIfDies(t *testing.T) *game.Game {
	g := effectstest.NewCorpusGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	ogre := effectstest.PushBattlefieldCardWithTimestamp(g, corpusCreature(opp.ID, "Hill Giant", 3, 10))
	troll := effectstest.PushBattlefieldCardWithTimestamp(g, corpusCreature(opp.ID, "Troll Ascetic", 3, 10))
	bear := effectstest.PushBattlefieldCardWithTimestamp(g, corpusCreature(opp.ID, "Grizzly Bears", 2, 8))
	effectstest.CastCatalogSpell(t, g, "Lava Coil", "Sorcery", effectstest.P1LavaCoilOracle, effectstest.Pr6Card(ogre))
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.CastCatalogSpell(t, g, "Incinerate", "Instant", effectstest.P1IncinerateOracle, effectstest.Pr6Card(troll))
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.CastCatalogSpell(t, g, "Flaying Tendrils", "Sorcery", effectstest.P1FlayingOracle, nil)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.CastCatalogSpell(t, g, "Malicious Eclipse", "Sorcery", effectstest.P1EclipseOracle, nil)
	effectstest.PassPriorityAroundTable(t, g)
	bird := effectstest.PushCatalogPermanent(g, me.ID, "Whippoorwill", "Creature — Bird", effectstest.P1WhippoorwillOracle, false)
	if err := g.ActivateCatalogAbility(me.ID, bird, 0, game.ActivateAbilityParams{Targets: effectstest.Pr6Card(bear)}); err != nil {
		t.Fatalf("setup: Whippoorwill: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if len(g.DelayedTriggers) != 1 {
		t.Fatalf("setup: %d delayed triggers, want Whippoorwill's", len(g.DelayedTriggers))
	}
	return g
}

// corpusYawgmothsWill is a real Yawgmoth's Will after it resolved.
func corpusYawgmothsWill(t *testing.T) *game.Game {
	g := effectstest.NewCorpusGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.PushGraveyardCardTyped(me, "Dead Forest", "Basic Land — Forest")
	will := effectstest.CastCatalogSpell(t, g, "Yawgmoth's Will", "Sorcery", effectstest.YawgmothsWillOracle, nil)
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Exile.Contains(will) || len(g.ScopedEffects) != 1 || len(me.CastPermissions) != 1 {
		t.Fatalf("setup: Will exiled=%v, %d scoped records, %d permissions; want exiled, 1 and 1",
			g.Exile.Contains(will), len(g.ScopedEffects), len(me.CastPermissions))
	}
	return g
}

// corpusGrantedReboundOnStack is Lightning Bolt cast from hand and
// given rebound on the stack by Taigam, Ojutai Master (#1854).
func corpusGrantedReboundOnStack(t *testing.T) *game.Game {
	g := effectstest.NewCorpusGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	foe := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	taigam := effectstest.PushCatalogPermanent(g, me.ID, "Taigam, Ojutai Master", "Legendary Creature — Human Monk", effectstest.TaigamOracle, false)
	id := effectstest.CastCatalogSpell(t, g, "Lightning Bolt", "Instant", effectstest.BoltOracleCombat,
		[]game.TargetRef{{Kind: game.TargetPlayer, ID: foe.ID}})
	var ok bool
	g.WithWriteLock(func() {
		ok = g.GrantKeywordsToSpellForEffect(taigam, id, []string{game.KeywordRebound}, game.IndefiniteDuration(),
			"Taigam, Ojutai Master — that spell gains rebound")
	})
	if !ok {
		t.Fatal("setup: Lightning Bolt was not given rebound")
	}
	return g
}

// corpusNextDamageShields is ADR 0107 §6's ModPreventNextFromSource in
// each of its shapes.
func corpusNextDamageShields(t *testing.T) *game.Game {
	g := effectstest.NewCorpusGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	dragon := effectstest.PushBattlefieldCardWithTimestamp(g, corpusCreature(opp.ID, "Shivan Dragon", 5, 5))
	knight := effectstest.PushBattlefieldCardWithTimestamp(g, corpusCreature(me.ID, "Knight", 2, 2))
	g.WithWriteLock(func() {
		g.RecomputeLayersIfStaleLocked()
		ref, zone, ok := g.DamageSourceRefLocked(dragon)
		if !ok {
			t.Fatal("setup: the dragon is in no zone")
		}
		g.PreventNextDamageFromSourceForEffect(game.NextDamageShield{
			Controller: me.ID, Source: ref, SourceZone: zone, Queries: []game.PermanentQuery{effects.QueryColors("R")},
			ProtectPlayer: me.ID, ProtectTypes: []string{"creature"}, Then: effects.PreventedGainLifeBody,
			Label: "Shadowbane — prevent the next damage from a source",
		})
		g.PreventNextDamageFromSourceForEffect(game.NextDamageShield{
			Controller: me.ID, ProtectPlayer: me.ID,
			Queries: []game.PermanentQuery{{Types: []string{"creature"}, Subtypes: []string{"Dragon"}}},
			Label:   "Circle of Solace — prevent the next damage from a source",
		})
		g.PreventNextDamageFromSourceForEffect(game.NextDamageShield{
			Controller: me.ID, Source: ref, SourceZone: zone, ProtectPermanent: knight,
			Label: "Charm Peddler — prevent the next damage from a source",
		})
		// The first shield takes the dragon's damage to the knight and is
		// spent for the rest of this batch.
		if err := g.DealDamageToCreatureForEffect(dragon, knight, 1); err != nil {
			t.Fatal(err)
		}
	})
	if n := len(g.ScopedEffects); n != 3 {
		t.Fatalf("setup: %d scoped records, want 3", n)
	}
	return g
}

// corpusReboundWaiting is Staggershock cast from hand, resolved and
// exiled by rebound, its delayed trigger queued for its controller's
// next upkeep (#1854).
func corpusReboundWaiting(t *testing.T) *game.Game {
	g := effectstest.NewCorpusGame(t)
	foe := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	id := effectstest.CastCatalogSpell(t, g, "Staggershock", "Instant", "056c3b7d-b603-40b8-8404-18c2eb7e7129",
		[]game.TargetRef{{Kind: game.TargetPlayer, ID: foe.ID}})
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Exile.Contains(id) || len(g.DelayedTriggers) != 1 {
		t.Fatalf("setup: exiled %v, delayed triggers %d", g.Exile.Contains(id), len(g.DelayedTriggers))
	}
	return g
}

// corpusReboundOnStack is that trigger fired at the controller's next
// upkeep and waiting on the stack, a keyed item (#1854).
func corpusReboundOnStack(t *testing.T) *game.Game {
	g := corpusReboundWaiting(t)
	seat := g.Turn.ActiveSeat
	effectstest.AdvanceToUpkeepOf(t, g, (seat+1)%len(g.Seats))
	effectstest.AdvanceToUpkeepOf(t, g, seat)
	found := false
	for _, it := range g.PendingTriggers {
		if it != nil && it.Body == "rebound/cast" {
			found = true
		}
	}
	for _, it := range g.StackMeta {
		if it != nil && it.Body == "rebound/cast" {
			found = true
		}
	}
	if !found {
		t.Fatal("setup: the rebound trigger is not waiting")
	}
	return g
}

// corpusReboundFreeCastGrant is the offer made: the free cast is a
// per-object CastPermission that leaves the card in exile when it is not
// taken (#1854). Since #4250 the trigger's resolution is still open on a
// resolution_cast prompt over the card when the grant is there.
func corpusReboundFreeCastGrant(t *testing.T) *game.Game {
	g := corpusReboundOnStack(t)
	me := g.Seats[g.Turn.ActiveSeat]
	for i := 0; i < 8 && effectstest.LatestChoiceOfKind(g, game.PendingChoiceResolutionCast) == nil; i++ {
		if err := g.PassPriority(); err != nil {
			t.Fatalf("PassPriority: %v", err)
		}
	}
	if effectstest.LatestChoiceOfKind(g, game.PendingChoiceResolutionCast) == nil {
		t.Fatal("setup: no rebound offer")
	}
	granted := false
	for _, perm := range me.CastPermissions {
		if perm.LapseOnPass == game.LapseStaysInExile {
			granted = true
		}
	}
	if !granted {
		t.Fatal("setup: no rebound grant")
	}
	return g
}

// corpusRulesGates is ADR 0107 §5's four new mod kinds on one board.
func corpusRulesGates(t *testing.T) *game.Game {
	g := effectstest.NewCorpusGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	effectstest.CastCatalogSpell(t, g, "Skullcrack", "Instant", effectstest.Pr6SkullcrackOracle, effectstest.Pr6Player(opp.ID))
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.CastCatalogSpell(t, g, "Flames of the Blood Hand", "Instant", effectstest.Pr6FlamesOracle, effectstest.Pr6Player(opp.ID))
	effectstest.PassPriorityAroundTable(t, g)
	bear := effectstest.PushBattlefieldCardWithTimestamp(g, corpusCreature(opp.ID, "Grizzly Bears", 2, 2))
	g.WithWriteLock(func() {
		g.DamageToCantBePreventedThisTurnForEffect(uuid.Nil, bear, true, "Whippoorwill")
		g.PlayerCantGainLifeForEffect(uuid.Nil, me.ID, game.IndefiniteDuration(), "Screaming Nemesis")
	})
	if n := len(g.ScopedEffects); n != 5 {
		t.Fatalf("setup: %d scoped records, want 5 (two grants, a replacement, a pinned pair, a rest-of-game)", n)
	}
	return g
}

// corpusCantPlayLands is ADR 0109 §4's one stored shape: Turf Wound
// resolved on the opponent, so a cantPlayLands record names them.
func corpusCantPlayLands(t *testing.T) *game.Game {
	g := effectstest.NewCorpusGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	effectstest.PushCatalogPermanent(g, me.ID, "Territorial Dispute", "Enchantment", effectstest.LpTerritorialDisputeOracle, false)
	effectstest.CastCatalogSpell(t, g, "Turf Wound", "Instant", effectstest.LpTurfWoundOracle, effectstest.Pr6Player(opp.ID))
	effectstest.PassPriorityAroundTable(t, g)
	if n := len(g.ScopedEffects); n != 1 || g.ScopedEffects[0].Mods[0].Kind != game.ModCantPlayLands {
		t.Fatalf("setup: scoped records = %+v, want one cantPlayLands", g.ScopedEffects)
	}
	return g
}

// corpusCantBecomeMonarch is #2039's one stored shape.
func corpusCantBecomeMonarch(t *testing.T) *game.Game {
	g := effectstest.NewCorpusGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	g.WithWriteLock(func() {
		g.CantBecomeMonarchThisTurnForEffect(uuid.Nil, me.ID, "Jared Carthalion — can't become the monarch this turn")
		if err := g.SetMonarchForEffect(opp.ID); err != nil {
			t.Fatal(err)
		}
	})
	return g
}

// corpusLegendRuleDoesntApply is a resolved Hall of Echoes (#3515): the
// land is a copy of the legend until end of turn, and the activator's
// legend rule is suspended for the turn by a stored record.
func corpusLegendRuleDoesntApply(t *testing.T) *game.Game {
	g := effectstest.NewCorpusGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	hall := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: "Hall of Echoes", TypeLine: "Land",
		OracleID: effectstest.OracleHallOfEchoes, Owner: me.ID, Controller: me.ID,
	})
	legend := effectstest.B12Creature(g, me.ID, effectstest.LegendName, effectstest.LegendTypeLine, 2, 2)
	g.WithWriteLock(func() {
		if err := g.AddManaForEffect(me.ID, uuid.Nil, "{C}{C}{C}{C}{C}"); err != nil {
			t.Fatal(err)
		}
	})
	if err := g.ActivateCatalogAbility(me.ID, hall, 0, game.ActivateAbilityParams{
		Targets: []game.TargetRef{{Kind: game.TargetCard, ID: legend}},
	}); err != nil {
		t.Fatal(err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	return g
}

// corpusCantBeSacrificed is #3275's one stored shape: a pinned
// cantBeSacrificed record on a creature (Slicer's "this turn").
func corpusCantBeSacrificed(t *testing.T) *game.Game {
	g := effectstest.NewCorpusGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	slicer := effectstest.PushBattlefieldCardWithTimestamp(g, corpusCreature(me.ID, "Slicer, Hired Muscle", 3, 4))
	g.WithWriteLock(func() {
		if !g.CantBeSacrificedThisTurnForEffect(uuid.Nil, slicer, "Slicer, Hired Muscle — can't be sacrificed this turn") {
			t.Fatal("setup: no record written")
		}
	})
	return g
}

// corpusAssignsNoCombatDamage is #3569's one stored shape: a pinned
// assignsNoCombatDamage record on a creature (Carrion Rats' mark).
func corpusAssignsNoCombatDamage(t *testing.T) *game.Game {
	g := effectstest.NewCorpusGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	rats := effectstest.PushBattlefieldCardWithTimestamp(g, corpusCreature(me.ID, "Carrion Rats", 2, 1))
	g.WithWriteLock(func() {
		if !g.AssignsNoCombatDamageThisTurnForEffect(uuid.Nil, rats, "Carrion Rats — assigns no combat damage this turn") {
			t.Fatal("setup: no record written")
		}
	})
	return g
}

// corpusRevealedHandPickExileLinked is #3516's prompt: Null Summoner's
// enters trigger has resolved and the controller has yet to choose, so
// the pick carries the Summoner object it will link the exiled card to.
func corpusRevealedHandPickExileLinked(t *testing.T) *game.Game {
	g := effectstest.NewCorpusGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	effectstest.RevealHand(opp, effectstest.RhForest(), effectstest.RhBolt(),
		game.Card{Name: "Big Bear", TypeLine: "Creature — Bear", ManaCost: "{3}{R}{R}", Colors: []string{"R"}, Power: 3, Toughness: 3})
	effectstest.CastCatalogSpell(t, g, "Null Summoner", "Creature — Human Warlock", effectstest.NullSummonerOracle, nil)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PickPlayer(t, g, me.ID, opp.ID)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.OpenVariant(t, g)
	return g
}

// corpusVoteZoneChooser is #2928's two stored shapes at once: a
// councilVote over graveyard cards, and the voteChooser record that
// makes its open ballot the caster's.
func corpusVoteZoneChooser(t *testing.T) *game.Game {
	g := effectstest.NewCorpusGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	source := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: "Custodi Squire", TypeLine: "Creature — Spirit Cleric",
		OracleID: effectstest.CustodiSquireOracle, Power: 3, Toughness: 3, Owner: me.ID, Controller: me.ID,
	})
	bear := effectstest.PushGraveyardTyped(me, "Grizzly Bears", "Creature — Bear")
	rock := effectstest.PushGraveyardTyped(me, "Sol Ring", "Artifact")
	g.WithWriteLock(func() {
		g.ChooseHowEachPlayerVotesThisTurnForEffect(uuid.Nil, opp.ID, "Illusion of Choice — you choose how each player votes this turn")
		err := g.StartVoteForEffect(game.VotePrompt{
			Starting:   me.ID,
			Controller: me.ID,
			Source:     source,
			Question:   "Custodi Squire — vote for an artifact, creature, or enchantment card in its controller's graveyard",
			Options:    effects.VoteForPermanents(g, []uuid.UUID{bear, rock}),
			OptionZone: game.ZoneGraveyard,
			Then:       cardsco.CustodiSquireVoted,
		})
		if err != nil {
			t.Fatal(err)
		}
	})
	return g
}

// corpusMemoryVessel is #2559's stored shapes: the hand ban and one
// permission per player.
func corpusMemoryVessel(t *testing.T) *game.Game {
	g := effectstest.NewCorpusGame(t)
	effectstest.ToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	vessel := effectstest.PushCatalogPermanent(g, me.ID, "Memory Vessel", "Artifact", effectstest.MemoryVesselOracle, false)
	if err := g.ActivateCatalogAbility(me.ID, vessel, 0, game.ActivateAbilityParams{}); err != nil {
		t.Fatalf("setup: activate Memory Vessel: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if n := len(g.ScopedEffects); n != 1 || g.ScopedEffects[0].Mods[0].Kind != game.ModCantPlayFromHand {
		t.Fatalf("setup: scoped records = %+v, want one cantPlayFromHand", g.ScopedEffects)
	}
	for _, p := range g.Seats {
		if len(p.CastPermissions) != 1 {
			t.Fatalf("setup: seat %s holds %d permissions, want 1", p.Name, len(p.CastPermissions))
		}
	}
	return g
}

// corpusCounterShields is ADR 0106 §4's three stored shapes at once.
// Insist resolved and its promise was spent by the Grizzly Bears on the
// stack, which Vexing Shusher then marked again; Veil of Summer's turn
// grant is on the caster, and so is Mistrise Village's promise, which
// nothing has spent yet.
func corpusCounterShields(t *testing.T) *game.Game {
	g := effectstest.NewCorpusGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.CastCatalogSpell(t, g, "Insist", "Sorcery", effectstest.CgInsistOracle, nil)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.CastCatalogSpell(t, g, "Veil of Summer", "Instant", effectstest.CgVeilOfSummerOracle, nil)
	effectstest.PassPriorityAroundTable(t, g)
	// Veil of Summer also grants hexproof from blue and from black
	// (#3172). This board is about the counter shield, and its fixture
	// predates that half ("never edit the fixture"), so the board keeps
	// building what the fixture holds: only the shield grant stays.
	kept := me.Statics[:0:0]
	for _, st := range me.Statics {
		if st.Keyword == "" {
			kept = append(kept, st)
		}
	}
	me.Statics = kept
	g.ScopedEffects = nil
	village := effectstest.PushCatalogPermanent(g, me.ID, "Mistrise Village", "Land", effectstest.CgMistriseVillageOracle, false)
	shusher := effectstest.PushCatalogPermanent(g, me.ID, "Vexing Shusher", "Creature — Goblin Shaman", effectstest.CgVexingShusherOracle, false)
	bear := effectstest.CastCatalogSpell(t, g, "Grizzly Bears", "Creature — Bear", "", nil)
	if err := g.ActivateCatalogAbility(me.ID, village, 0, game.ActivateAbilityParams{}); err != nil {
		t.Fatalf("setup: Mistrise Village: %v", err)
	}
	effectstest.CgResolveTop(t, g)
	if err := g.ActivateCatalogAbility(me.ID, shusher, 0, game.ActivateAbilityParams{Targets: effectstest.CardRefs(bear)}); err != nil {
		t.Fatalf("setup: Vexing Shusher: %v", err)
	}
	effectstest.CgResolveTop(t, g)
	if it := g.StackMeta[bear]; it == nil || len(it.CantBeCountered) != 2 || len(me.Statics) != 2 {
		t.Fatalf("setup: want the Bears with two marks and two statics on the caster, got %+v / %+v", it, me.Statics)
	}
	return g
}

// corpusDelveLinkedPermanents is a Murktide Regent on the battlefield
// that delved two instants and entered with their counters, and an
// Ethereal Forager that delved one and has since left: the permanent
// carries its link to the cards in exile, and the Forager's last-known
// information carries its own, which is how its attack trigger finds
// them after it has gone (ADR 0100 sub-PR 2).
func corpusDelveLinkedPermanents(t *testing.T) *game.Game {
	g := effectstest.NewCorpusGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	murktide, err := effectstest.CastWithTapParams(t, g, "Murktide Regent", "Creature — Dragon", "{5}{U}{U}",
		cardsmi.MurktideRegentOracle, game.CastSpellParams{DelveIDs: effectstest.DelveFuel(me, 2)})
	if err != nil {
		t.Fatalf("setup: cast Murktide Regent: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	forager, err := effectstest.CastWithTapParams(t, g, "Ethereal Forager", "Creature — Elemental Whale", "{4}{U}{U}",
		effectstest.EtherealForagerOracle, game.CastSpellParams{DelveIDs: effectstest.DelveFuel(me, 1)})
	if err != nil {
		t.Fatalf("setup: cast Ethereal Forager: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	g.WithWriteLock(func() {
		if err := g.BounceToHandForEffect(forager); err != nil {
			t.Fatalf("setup: bounce the Forager: %v", err)
		}
	})
	var linked int
	for _, c := range g.Battlefield.Cards {
		if c.InstanceID == murktide {
			linked = len(c.Delved())
		}
	}
	if linked != 2 {
		t.Fatalf("setup: want Murktide Regent on the battlefield linked to two cards, got %d", linked)
	}
	var lki game.PermanentInfo
	var ok bool
	g.WithWriteLock(func() { lki, ok = g.LastKnownPermanentForEffect(forager) })
	if !ok || len(lki.Delved) != 1 {
		t.Fatal("setup: want the departed Forager's last-known information to carry its delve link")
	}
	return g
}

// corpusStolenSpell is ADR 0104 on disk: a creature spell stolen on the
// stack and resolved under the thief, then an instant stolen and still
// waiting on the stack.
func corpusStolenSpell(t *testing.T) *game.Game {
	g := effectstest.NewCorpusGame(t)
	effectstest.AdvanceToMain(t, g)
	caster := g.Seats[g.Turn.ActiveSeat]
	thief := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	cast := func(name, typeLine string) uuid.UUID {
		c := game.Card{InstanceID: uuid.New(), Name: name, TypeLine: typeLine, ManaCost: "{0}",
			Owner: caster.ID, Controller: caster.ID}
		if c.IsCreature() {
			c.Power, c.Toughness = 2, 2
		}
		g.WithWriteLock(func() { caster.Hand.PushTop(c) })
		if err := g.CastSpell(caster.ID, c.InstanceID, game.CastSpellParams{}); err != nil {
			t.Fatalf("setup: cast %s: %v", name, err)
		}
		g.WithWriteLock(func() {
			if !g.GainControlOfSpellForEffect(uuid.Nil, c.InstanceID, thief.ID, "corpus — Aethersnatch") {
				t.Fatalf("setup: the steal of %s registered nothing", name)
			}
		})
		return c.InstanceID
	}
	cast("Grizzly Bears", "Creature — Bear")
	effectstest.PassPriorityAroundTable(t, g)
	cast("Divination", "Sorcery")
	return g
}

// corpusRoomDoors is a Room that entered with its right door unlocked
// (CR 709.5d) and a second Room's right half waiting on the stack.
func corpusRoomDoors(t *testing.T) *game.Game {
	g := effectstest.NewCorpusGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	// An oracle ID no test registers: the board is the engine's Room
	// lifecycle, not a card file, and a test that registered this
	// Room's ID would leave its definition behind for the corpus run.
	room := func() game.Card {
		c := effectstest.TestRoomCard(me.ID)
		c.OracleID = "corpus-room-doors-oracle"
		return c
	}
	first, second := room(), room()
	me.Hand.PushTop(first)
	me.Hand.PushTop(second)
	if err := g.CastSpell(me.ID, first.InstanceID, game.CastSpellParams{Face: 1}); err != nil {
		t.Fatalf("setup: cast the first Room's right half: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Battlefield.Contains(first.InstanceID) {
		t.Fatal("setup: the first Room did not resolve")
	}
	if err := g.CastSpell(me.ID, second.InstanceID, game.CastSpellParams{Face: 1}); err != nil {
		t.Fatalf("setup: cast the second Room's right half: %v", err)
	}
	return g
}

// corpusEitherOrSpellOnStack is a Demand Answers on the stack that paid
// its discard branch (ADR 0100 §2): the record names the branch and the
// discarded card, which a restore has to carry for "the discarded card"
// (Grab the Prize) and "if the modified creature was sacrificed"
// (Lethal Throwdown).
func corpusEitherOrSpellOnStack(t *testing.T) *game.Game {
	g := effectstest.NewCorpusGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	pitch := effectstest.HandCard(me, "Pitch", "Instant")
	id, err := effectstest.CastWithTapParams(t, g, "Demand Answers", "Instant", "{1}{R}", effectstest.DemandAnswersOracle,
		game.CastSpellParams{CostBranch: effectstest.Branch(1), DiscardIDs: []uuid.UUID{pitch}})
	if err != nil {
		t.Fatalf("setup: CastSpell: %v", err)
	}
	if it := g.StackMeta[id]; it == nil || it.Paid.CostBranch != 2 || len(it.Paid.Discarded) != 1 {
		t.Fatal("setup: want Demand Answers on the stack with its discard branch recorded")
	}
	return g
}

// corpusDelvedSpellOnStack is a Treasure Cruise on the stack that
// delved three cards (CR 702.66a, ADR 0100): its payment record names
// the three objects that landed in exile, which is what a restore has
// to carry for sub-PR 2's "exiled with it" readers (CR 607.2q).
func corpusDelvedSpellOnStack(t *testing.T) *game.Game {
	g := effectstest.NewCorpusGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	fuel := effectstest.DelveFuel(me, 3)
	id, err := effectstest.CastCruise(t, g, game.CastSpellParams{DelveIDs: fuel})
	if err != nil {
		t.Fatalf("setup: CastSpell: %v", err)
	}
	if it := g.StackMeta[id]; it == nil || len(it.Paid.Delved) != 3 {
		t.Fatal("setup: want Treasure Cruise on the stack with three delved cards")
	}
	return g
}

// corpusKeywordCounters is two Bears, each with a flying counter and a
// "loses all abilities" scoped effect. On the first the counter came
// first, so the removal takes flying; on the second the removal came
// first, so the counter's flying applies after it (CR 613.3, 613.7c).
func corpusKeywordCounters(t *testing.T) *game.Game {
	g := effectstest.NewCorpusGame(t)
	me := g.Seats[0].ID
	grounded := effectstest.PushBattlefieldCardWithTimestamp(g, corpusCreature(me, "Grizzly Bears", 2, 2))
	flier := effectstest.PushBattlefieldCardWithTimestamp(g, corpusCreature(me, "Runeclaw Bear", 2, 2))
	lose := func(id uuid.UUID) {
		g.WithWriteLock(func() {
			if !g.RegisterScopedEffectForEffect(uuid.Nil, g.PinnedObjectsLocked(id),
				[]game.Mod{game.LoseAllAbilitiesMod()}, game.IndefiniteDuration(), "corpus — loses all abilities") {
				t.Fatal("setup: the removal registered nothing")
			}
		})
	}
	counter := func(id uuid.UUID) {
		g.WithWriteLock(func() {
			if err := g.AddCounterForEffect(id, game.CounterFlying, 1); err != nil {
				t.Fatalf("setup: flying counter: %v", err)
			}
		})
	}
	counter(grounded)
	lose(grounded)
	lose(flier)
	counter(flier)
	return g
}

// corpusDurationCopy is a Clone of Grizzly Bears that Cytoshape turned
// into a Hill Giant until end of turn (a becomeCopy record, and the
// Clone's entry copy as its durationCopyBase), beside an Unstable
// Shapeshifter that has become a copy of a Runeclaw Bear for good (an
// indefinite record whose copied values carry a granted bundle).
func corpusDurationCopy(t *testing.T) *game.Game {
	g := effectstest.NewCorpusGame(t)
	me := g.Seats[g.Turn.ActiveSeat].ID
	bears := effectstest.PushBattlefieldCardWithTimestamp(g, corpusCreature(me, "Grizzly Bears", 2, 2))
	giant := effectstest.PushBattlefieldCardWithTimestamp(g, corpusCreature(me, "Hill Giant", 3, 3))
	clone := effectstest.CastCatalogSpell(t, g, "Clone", "Creature — Shapeshifter", effectstest.OracleClone, nil)
	effectstest.ResolveWithCopyChoice(t, g, bears)
	effectstest.CastCatalogSpell(t, g, "Cytoshape", "Instant", effectstest.OracleCytoshape,
		[]game.TargetRef{{Kind: game.TargetCard, ID: clone}})
	effectstest.DcAnswerChooseCards(t, g, giant)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: "Unstable Shapeshifter", TypeLine: "Creature — Shapeshifter",
		OracleID: effectstest.OracleUnstableShapeshifter, Power: 0, Toughness: 1, Owner: me, Controller: me,
	})
	effectstest.DcEnter(t, g, me, "Runeclaw Bear", "Creature — Bear", 2, 2)
	effectstest.PassPriorityAroundTable(t, g)
	if len(g.ScopedEffects) != 2 {
		t.Fatalf("setup: want the Cytoshape and the Shapeshifter records, have %d", len(g.ScopedEffects))
	}
	return g
}

// ---------------------------------------------------------------
// v7 boards added by ADR 0041 phase 3's tier 3b-1 (#1497)
// ---------------------------------------------------------------
//
// NEW files in v7/: a replacement effect a spell created held the
// restore point back until cleanup (and the Whip's redirect for as long
// as it lasted) before tier 3b, so none of these could be a fixture.

// corpusFog is a real Fog: one preventCombatDamage record, ScopeGame.
func corpusFog(t *testing.T) *game.Game {
	g := effectstest.NewCorpusGame(t)
	effectstest.CastCatalogSpell(t, g, "Fog", "Instant", effectstest.FogOracle, nil)
	effectstest.PassPriorityAroundTable(t, g)
	if n := effectstest.ScopedReplacementCount(g); n != 1 {
		t.Fatalf("setup: Fog registered %d scoped replacements, want 1", n)
	}
	return g
}

// corpusMendingHandsPartial is a real Mending Hands on a creature that
// has since been dealt 3: a preventDamage shield with 1 charge left.
func corpusMendingHandsPartial(t *testing.T) *game.Game {
	g := effectstest.NewCorpusGame(t)
	me := g.Seats[g.Turn.ActiveSeat].ID
	bear := effectstest.PushBattlefieldCardWithTimestamp(g, corpusCreature(me, "Grizzly Bears", 2, 6))
	effectstest.CastCatalogSpell(t, g, "Mending Hands", "Instant", effectstest.MendingHandsOracl,
		[]game.TargetRef{{Kind: game.TargetCard, ID: bear}})
	effectstest.PassPriorityAroundTable(t, g)
	g.WithWriteLock(func() { _ = g.DealDamageToCreatureForEffect(bear, bear, 3) })
	if len(g.ScopedEffects) != 1 || g.ScopedEffects[0].Mods[0].Amount != 1 {
		t.Fatalf("setup: want one shield with 1 charge left, have %+v", g.ScopedEffects)
	}
	return g
}

// corpusWhipRedirect is a real Whip of Erebos activation: the returned
// creature, its end-step exile queued, and the exileInsteadOfLeaving
// record pinned to it with an indefinite duration.
func corpusWhipRedirect(t *testing.T) *game.Game {
	g := effectstest.NewCorpusGame(t)
	seat := g.Turn.ActiveSeat
	me := g.Seats[seat]
	effectstest.AdvanceToMainOf(t, g, seat)
	whip := effectstest.PushCatalogPermanent(g, me.ID, "Whip of Erebos", "Legendary Enchantment Artifact", effectstest.B06WhipOfErebosOracle, false)
	dead := effectstest.SeedGraveyardCreature(me, "Giant", "{4}{B}")
	effectstest.B06AddMana(me, "B", "B", "C", "C")
	if err := g.ActivateCatalogAbility(me.ID, whip, 0, game.ActivateAbilityParams{
		Targets: []game.TargetRef{{Kind: game.TargetCard, ID: dead}},
	}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Battlefield.Contains(dead) || effectstest.ScopedReplacementCount(g) != 1 {
		t.Fatalf("setup: the creature is back %v, scoped replacements %d", g.Battlefield.Contains(dead), effectstest.ScopedReplacementCount(g))
	}
	return g
}

// corpusCosmicIntervention is a real Cosmic Intervention after it
// saved a creature: the exileInsteadOfGraveyard record
// (ScopeYourPermanents, with its then body) and the delayed return it
// scheduled.
func corpusCosmicIntervention(t *testing.T) *game.Game {
	g := effectstest.NewCorpusGame(t)
	me := g.Seats[g.Turn.ActiveSeat].ID
	bear := effectstest.PushBattlefieldCardWithTimestamp(g, corpusCreature(me, "Grizzly Bears", 2, 2))
	effectstest.CastCatalogSpell(t, g, "Cosmic Intervention", "Instant", effectstest.CosmicInterventionOracle, nil)
	effectstest.PassPriorityAroundTable(t, g)
	g.WithWriteLock(func() {
		if err := g.DestroyPermanentForEffect(bear); err != nil {
			t.Fatalf("destroy: %v", err)
		}
	})
	if !g.Exile.Contains(bear) || len(g.DelayedTriggers) != 1 {
		t.Fatalf("setup: exiled %v, delayed triggers %d", g.Exile.Contains(bear), len(g.DelayedTriggers))
	}
	return g
}

// ---------------------------------------------------------------
// v7 boards added by ADR 0041 phase 3's tier 3b-2 (#1497)
// ---------------------------------------------------------------
//
// NEW files in v7/: a block rule a spell or ability created held the
// restore point back until cleanup before tier 3b-2, so neither of
// these could be a fixture.

// corpusGingerbrute is a real Gingerbrute activation: the
// cantBeBlockedExceptBy record pinned to it, Keywords ["haste"] and
// Text on disk.
func corpusGingerbrute(t *testing.T) *game.Game {
	g := effectstest.NewCorpusGame(t)
	me := g.Seats[g.Turn.ActiveSeat].ID
	brute := effectstest.PushCatalogPermanent(g, me, "Gingerbrute", "Artifact Creature — Food Golem", effectstest.GingerbruteOracle, false)
	effectstest.GingerbruteActivate(t, g, me, brute)
	if n := effectstest.ScopedBlockRuleCount(g); n != 1 {
		t.Fatalf("setup: Gingerbrute registered %d scoped block rules, want 1", n)
	}
	return g
}

// corpusMirriLimitAsFrozen is the mirri_limit board as its fixture holds
// it: her limit used to last until end of turn, and a file written then
// must still restore. The live card builds mirri_limit_this_combat.
func corpusMirriLimitAsFrozen(t *testing.T) *game.Game {
	return corpusFrozenBoard(t, "mirri_limit")
}

// corpusMirriLimit is a real Mirri, Weatherlight Duelist attack: the
// limitBlockersPerDefender record (ScopeOpponentsCreatures) her attack
// trigger registered.
func corpusMirriLimit(t *testing.T) *game.Game {
	g := effectstest.NewCorpusGame(t)
	seat := g.Turn.ActiveSeat
	me, opp := g.Seats[seat], g.Seats[(seat+1)%len(g.Seats)]
	mirri := effectstest.B12Push(g, me.ID, "Mirri, Weatherlight Duelist", "Legendary Creature — Cat Warrior", effectstest.MirriWeatherlightDuelistOracle, 3, 2)
	effectstest.DeclareAttack(t, g, opp.ID, mirri)
	effectstest.PassPriorityAroundTable(t, g)
	if n := effectstest.ScopedBlockRuleCount(g); n != 1 {
		t.Fatalf("setup: Mirri's trigger registered %d scoped block rules, want 1", n)
	}
	return g
}

// corpusFalter is a real Falter: one addRestrictions record over the
// live creaturesWithoutFlying scope (#1650), with a creature on the
// board it reaches.
func corpusFalter(t *testing.T) *game.Game {
	g := effectstest.NewCorpusGame(t)
	seat := g.Turn.ActiveSeat
	opp := g.Seats[(seat+1)%len(g.Seats)]
	effectstest.PushSizedCreature(g, opp.ID, "Grizzly Bears", 2, 2)
	effectstest.CastCatalogSpell(t, g, "Falter", "Instant", effectstest.FalterOracle, nil)
	effectstest.PassPriorityAroundTable(t, g)
	if len(g.ScopedEffects) != 1 || g.ScopedEffects[0].Scope != game.ScopeCreaturesWithoutFlying {
		t.Fatalf("setup: Falter registered %+v, want one creaturesWithoutFlying record", g.ScopedEffects)
	}
	return g
}

// corpusDetectionTower is a real Detection Tower activation: one
// waiveHexproof record over the live opponentsAndTheirCreatures scope
// (#1651), with a hexproof creature on the board it reaches.
func corpusDetectionTower(t *testing.T) *game.Game {
	g := effectstest.NewCorpusGame(t)
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	effectstest.PushSizedCreature(g, opp.ID, "Slippery Bogle", 1, 1, "hexproof")
	effectstest.ActivateLand(t, g, "Detection Tower", effectstest.DetectionTowerOracle)
	if len(g.ScopedEffects) != 1 || g.ScopedEffects[0].Scope != game.ScopeOpponentsAndTheirCreatures {
		t.Fatalf("setup: Detection Tower registered %+v, want one opponentsAndTheirCreatures record", g.ScopedEffects)
	}
	return g
}

// corpusArcaneLighthouse is a real Arcane Lighthouse activation: one
// cantHaveKeywords record pinned to the opponent's hexproof creature
// (#1651), so CantHave is on disk in the characteristic's shape too.
func corpusArcaneLighthouse(t *testing.T) *game.Game {
	g := effectstest.NewCorpusGame(t)
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	effectstest.PushSizedCreature(g, opp.ID, "Slippery Bogle", 1, 1, "hexproof")
	effectstest.ActivateLand(t, g, "Arcane Lighthouse", effectstest.ArcaneLighthouseOracle)
	if len(g.ScopedEffects) != 1 || g.ScopedEffects[0].Mods[0].Kind != game.ModCantHaveKeywords {
		t.Fatalf("setup: Arcane Lighthouse registered %+v, want one cantHaveKeywords record", g.ScopedEffects)
	}
	return g
}

func corpusCreature(owner uuid.UUID, name string, p, tough int) game.Card {
	return game.Card{
		InstanceID: uuid.New(),
		Name:       name,
		TypeLine:   "Creature — Bear",
		Power:      p,
		Toughness:  tough,
		Owner:      owner,
		Controller: owner,
	}
}

func corpusTokens(t *testing.T) *game.Game {
	g := effectstest.NewCorpusGame(t)
	me := g.Seats[0].ID
	for _, tok := range []game.Card{effects.TreasureToken(), effects.FoodToken(), effects.ClueToken(), effects.BloodToken()} {
		effectstest.PushToken(g, me, tok)
	}
	return g
}

func corpusCountersAndPlaneswalker(t *testing.T) *game.Game {
	g := effectstest.NewCorpusGame(t)
	me := g.Seats[0].ID
	bear := corpusCreature(me, "Grizzly Bears", 2, 2)
	bear.Counters = map[string]int{"+1/+1": 2}
	effectstest.PushBattlefieldCardWithTimestamp(g, bear)
	effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID:      uuid.New(),
		Name:            "Elspeth, Sun's Champion",
		TypeLine:        "Legendary Planeswalker — Elspeth",
		OracleID:        corpusElspethOracle,
		StartingLoyalty: 4,
		Counters:        map[string]int{"loyalty": 5},
		Owner:           me,
		Controller:      me,
	})
	return g
}

func corpusCommanders(t *testing.T) *game.Game {
	g := effectstest.NewCorpusGame(t)
	// Seat 0's commander stays in the command zone; seat 1's has been
	// exiled.
	p := g.Seats[1]
	if p.Command.Size() == 0 {
		t.Fatal("setup: seat 1 has no commander in the command zone")
	}
	id := p.Command.Cards[0].InstanceID
	g.WithWriteLock(func() {
		if _, err := game.MoveCard(p.Command, g.Exile, id); err != nil {
			t.Fatalf("exile the commander: %v", err)
		}
	})
	return g
}

func corpusFaceDown(t *testing.T) *game.Game {
	g := effectstest.NewCorpusGame(t)
	me := g.Seats[0].ID
	manifested := corpusCreature(me, "Grizzly Bears", 2, 2)
	manifested.SetFaceDown(game.FaceDownManifested)
	manifested.KnownBy = map[uuid.UUID]bool{me: true}
	effectstest.PushBattlefieldCardWithTimestamp(g, manifested)

	foretold := game.Card{
		InstanceID: uuid.New(),
		Name:       "Behold the Multitude",
		TypeLine:   "Sorcery",
		Owner:      me,
		Controller: me,
		KnownBy:    map[uuid.UUID]bool{me: true},
	}
	foretold.SetFaceDown(game.FaceDownForetold)
	g.Exile.PushTop(foretold)
	return g
}

func corpusAttached(t *testing.T) *game.Game {
	g := effectstest.NewCorpusGame(t)
	me := g.Seats[0].ID
	host := effectstest.PushBattlefieldCardWithTimestamp(g, corpusCreature(me, "Grizzly Bears", 2, 2))
	collar := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(),
		Name:       "Basilisk Collar",
		TypeLine:   "Artifact — Equipment",
		OracleID:   corpusCollarOracle,
		Owner:      me,
		Controller: me,
	})
	g.WithWriteLock(func() {
		if err := g.AttachForEffect(collar, game.TargetRef{Kind: game.TargetCard, ID: host}); err != nil {
			t.Fatalf("attach: %v", err)
		}
	})
	return g
}

func corpusCombat(t *testing.T) *game.Game {
	g := effectstest.NewCorpusGame(t)
	attacker := g.Seats[g.Turn.ActiveSeat]
	defender := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	a := effectstest.PushBattlefieldCardWithTimestamp(g, corpusCreature(attacker.ID, "Grizzly Bears", 2, 2))
	b := effectstest.PushBattlefieldCardWithTimestamp(g, corpusCreature(attacker.ID, "Runeclaw Bear", 2, 2))
	effectstest.PushBattlefieldCardWithTimestamp(g, corpusCreature(defender.ID, "Balduvian Bears", 2, 2))
	for g.Turn.Step != game.StepDeclareAttackers {
		if _, err := g.AdvanceStep(); err != nil {
			t.Fatalf("AdvanceStep to declare attackers: %v", err)
		}
	}
	for _, id := range []uuid.UUID{a, b} {
		if err := g.DeclareAttacker(id, defender.ID); err != nil {
			t.Fatalf("DeclareAttacker: %v", err)
		}
	}
	return g
}

func corpusClone(t *testing.T) *game.Game {
	g := effectstest.NewCorpusGame(t)
	active := g.Seats[g.Turn.ActiveSeat]
	bears := effectstest.PushBattlefieldCardWithTimestamp(g, corpusCreature(active.ID, "Grizzly Bears", 2, 2))
	effectstest.CastCatalogSpell(t, g, "Clone", "Creature — Shapeshifter", effectstest.OracleClone, nil)
	effectstest.ResolveWithCopyChoice(t, g, bears)
	return g
}

// ---------------------------------------------------------------
// v7 boards: ADR 0041 phase 3's data-backed scoped effects (#1497)
// ---------------------------------------------------------------

// corpusControl is the two control shapes: a Sower-of-Temptation-style
// theft that lasts while its source remains, and a Switcheroo exchange
// (two records, one timestamp, indefinite and pinned).
func corpusControl(t *testing.T) *game.Game {
	g := effectstest.NewCorpusGame(t)
	me, opp := g.Seats[0].ID, g.Seats[1].ID
	sower := effectstest.PushBattlefieldCardWithTimestamp(g, corpusCreature(me, "Sower of Temptation", 2, 2))
	stolen := effectstest.PushBattlefieldCardWithTimestamp(g, corpusCreature(opp, "Grizzly Bears", 2, 2))
	mine := effectstest.PushBattlefieldCardWithTimestamp(g, corpusCreature(me, "Runeclaw Bear", 2, 2))
	theirs := effectstest.PushBattlefieldCardWithTimestamp(g, corpusCreature(opp, "Balduvian Bears", 2, 2))
	g.WithWriteLock(func() {
		d, ok := g.ForAsLongAsOnBattlefieldDuration(sower)
		if !ok {
			t.Fatal("setup: the Sower is not on the battlefield")
		}
		if !g.GainControlForEffect(sower, stolen, me, d, "Sower of Temptation — gain control") {
			t.Fatal("GainControlForEffect registered nothing")
		}
		if !g.ExchangeControlForEffect(uuid.Nil, mine, theirs, "Switcheroo — exchange control") {
			t.Fatal("ExchangeControlForEffect registered nothing")
		}
	})
	return g
}

// corpusAmass is amass's "it's also an Orc" on a Zombie Army: the
// indefinite, pinned addSubtypes record.
func corpusAmass(t *testing.T) *game.Game {
	g := effectstest.NewCorpusGame(t)
	me := g.Seats[0].ID
	g.WithWriteLock(func() {
		for _, subtype := range []string{"Zombie", "Orc"} {
			if err := g.AmassKeyedForEffect(me, uuid.Nil, effects.ArmyToken("Zombie"), subtype, 1, game.KeyedTail{}); err != nil {
				t.Fatalf("amass %s: %v", subtype, err)
			}
		}
	})
	if len(g.ScopedEffects) != 1 {
		t.Fatalf("setup: the Orc amass registered %d scoped effects, want 1", len(g.ScopedEffects))
	}
	return g
}

// corpusScopedEffectKinds freezes every mod kind and every duration
// kind the v7 vocabulary has, registered through the one write path so
// the file is exactly what a live game would write. One record per
// kind, all on one creature; the suspend-shaped member (EnteredAt 0,
// a controller) is on a second.
func corpusScopedEffectKinds(t *testing.T) *game.Game {
	g := effectstest.NewCorpusGame(t)
	me, opp := g.Seats[0].ID, g.Seats[1].ID
	target := effectstest.PushBattlefieldCardWithTimestamp(g, corpusCreature(me, "Grizzly Bears", 2, 2))
	hasty := effectstest.PushBattlefieldCardWithTimestamp(g, corpusCreature(me, "Rift Bolt Bear", 3, 3))
	g.WithWriteLock(func() {
		pinned := g.PinnedObjectsLocked(target)
		type entry struct {
			mods []game.Mod
			d    game.Duration
		}
		whileOnBattlefield, ok := g.ForAsLongAsOnBattlefieldDuration(target)
		if !ok {
			t.Fatal("setup: the target is not on the battlefield")
		}
		entries := []entry{
			{[]game.Mod{game.SetControllerMod(opp)}, g.UntilEndOfTurnDuration()},
			{[]game.Mod{game.AddTypesMod("Artifact")}, g.UntilYourNextTurnDuration(me)},
			{[]game.Mod{game.RemoveTypesMod("Creature")}, whileOnBattlefield},
			{[]game.Mod{game.AddSubtypesMod("Island")}, g.PinnedTo(game.IndefiniteDuration(), target)},
			{[]game.Mod{game.AllCreatureTypesMod()}, g.UntilEndOfYourNextTurnDuration(me)},
			{[]game.Mod{game.SetColorsMod("U")}, g.UntilEndOfTurnDuration()},
			{[]game.Mod{game.AddKeywordsMod("flying", "toxic 1")}, g.UntilEndOfTurnDuration()},
			{[]game.Mod{game.RemoveKeywordsMod("hexproof")}, g.UntilEndOfTurnDuration()},
			{[]game.Mod{game.LoseAllAbilitiesMod("defender")}, g.UntilEndOfTurnDuration()},
			{[]game.Mod{game.AddRestrictionsMod(game.CantAttackOrBlock)}, g.UntilEndOfTurnDuration()},
			{game.SetBasePTMods(0, 2), g.UntilEndOfTurnDuration()},
			{[]game.Mod{game.ModifyPTMod(3, -1)}, g.UntilEndOfTurnDuration()},
		}
		for i, e := range entries {
			if !g.RegisterScopedEffectForEffect(uuid.Nil, pinned, e.mods, e.d,
				fmt.Sprintf("corpus scoped effect %d", i)) {
				t.Fatalf("entry %d registered nothing", i)
			}
		}
		// Suspend's shape: any entry of the object, while its caster
		// controls it.
		if !g.RegisterScopedEffectForEffect(hasty,
			[]game.AffectedObject{{ID: hasty, Controller: me}},
			[]game.Mod{game.AddKeywordsMod("haste")},
			game.UntilYouLoseControlOfDuration(hasty, me), "Suspend — haste (CR 702.62a)") {
			t.Fatal("the suspend-shaped entry registered nothing")
		}
	})
	return g
}

// corpusMassDiminish casts the real card, so the file holds what the
// catalog writes rather than what a test registered by hand.
func corpusMassDiminish(t *testing.T) *game.Game {
	g := effectstest.NewCorpusGame(t)
	other := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	effectstest.PushBattlefieldCardWithTimestamp(g, corpusCreature(other.ID, "Craw Wurm", 6, 4))
	effectstest.PushBattlefieldCardWithTimestamp(g, corpusCreature(other.ID, "Grizzly Bears", 2, 2))
	effectstest.CastCatalogSpell(t, g, "Mass Diminish", "Sorcery", effectstest.MassDiminishOracle,
		[]game.TargetRef{{Kind: game.TargetPlayer, ID: other.ID}})
	effectstest.PassPriorityAroundTable(t, g)
	if len(g.ScopedEffects) != 1 {
		t.Fatalf("setup: Mass Diminish registered %d scoped effects, want 1", len(g.ScopedEffects))
	}
	return g
}

// ---------------------------------------------------------------
// v7 boards added by ADR 0041 phase 3's tier 2 (#1497)
// ---------------------------------------------------------------
//
// NEW files in v7/, under the narrowed rule: the writer never touches
// an existing file. Both shapes only became restore points with tier 2.

// corpusEarthbend is a real earthbend: the animation record AND the
// "return it tapped when it dies or is exiled" delayed trigger, whose
// body and event condition are registered keys.
func corpusEarthbend(t *testing.T) *game.Game {
	g := effectstest.NewCorpusGame(t)
	me := g.Seats[0].ID
	land := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: "Forest", TypeLine: "Basic Land — Forest",
		Owner: me, Controller: me,
	})
	g.WithWriteLock(func() {
		if err := g.EarthbendForEffect(me, uuid.Nil, land, 2); err != nil {
			t.Fatalf("EarthbendForEffect: %v", err)
		}
	})
	if len(g.DelayedTriggers) != 1 || len(g.ScopedEffects) != 1 {
		t.Fatalf("setup: earthbend left %d delayed triggers and %d scoped effects, want 1 and 1",
			len(g.DelayedTriggers), len(g.ScopedEffects))
	}
	return g
}

// corpusSuspendHaste is a real suspend cast (#1558 item 6): Judoon
// Enforcers suspended, its countdown run to the last counter, the free
// cast taken, and the creature on the battlefield with CR 702.62a's
// haste — the record whose member follows the card from the stack
// (EnteredAt 0) while its caster controls it.
func corpusSuspendHaste(t *testing.T) *game.Game {
	g := effectstest.NewCorpusGame(t)
	active := g.Seats[g.Turn.ActiveSeat]
	for g.Turn.Step != game.StepPrecombatMain {
		if _, err := g.AdvanceStep(); err != nil {
			t.Fatalf("AdvanceStep: %v", err)
		}
	}
	id := uuid.New()
	active.Hand.PushTop(game.Card{
		InstanceID: id, Name: "Judoon Enforcers", TypeLine: "Creature — Rhino Soldier",
		OracleID: corpusJudoonOracle, ManaCost: "{3}{R}{W}", Power: 5, Toughness: 5,
		Owner: active.ID, Controller: active.ID,
	})
	for _, c := range []string{"C", "R", "W"} {
		active.ManaPool.AddMana(game.ManaToken{Color: c})
	}
	if err := g.PerformSpecialAction(active.ID, id, game.SpecialActionSuspend, game.SpecialActionParams{Strict: true}); err != nil {
		t.Fatalf("suspend Judoon Enforcers: %v", err)
	}
	// Six counters is six turns of draws from an eleven-card library;
	// take all but the last off by effect, so the next upkeep's tick is
	// the one that offers the cast.
	g.WithWriteLock(func() {
		if err := g.AddCounterForEffect(id, game.CounterTime, -5); err != nil {
			t.Fatalf("AddCounterForEffect: %v", err)
		}
	})
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AdvanceToUpkeepOf(t, g, g.Turn.ActiveSeat)
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.LatestChoiceOfKind(g, game.PendingChoiceResolutionCast) == nil {
		t.Fatal("setup: the last time counter offered no cast")
	}
	// #4250: the cast answers the resolution_cast prompt.
	if err := g.CastSpell(active.ID, id, game.CastSpellParams{Strict: true, FromZone: "exile"}); err != nil {
		t.Fatalf("the free cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if len(g.ScopedEffects) != 1 {
		t.Fatalf("setup: the suspended creature carries %d scoped effects, want its haste", len(g.ScopedEffects))
	}
	return g
}

// corpusQueuedManaDrain is a queued Mana Drain refund: a delayed trigger
// whose body reads PARAMS (the mana value), waiting for its controller's
// next main phase (#1568 review).
func corpusQueuedManaDrain(t *testing.T) *game.Game {
	g := effectstest.NewCorpusGame(t)
	me := g.Seats[g.Turn.ActiveSeat].ID
	g.WithWriteLock(func() {
		g.ScheduleDelayedTriggerForEffect(game.DelayedTrigger{
			Controller: me, Label: "Mana Drain — add {C} × 3",
			At: game.StepPrecombatMain, ControllerTurnOnly: true,
			Body: effects.ManaDrainRefundBody, Params: game.EffectParams{Amount: 3},
		})
	})
	return g
}

// corpusQueuedDoublecast is a queued Doublecast: an event-conditioned
// delayed trigger whose condition reads CONDPARAMS (the spell filter).
func corpusQueuedDoublecast(t *testing.T) *game.Game {
	g := effectstest.NewCorpusGame(t)
	me := g.Seats[g.Turn.ActiveSeat].ID
	g.WithWriteLock(func() {
		g.ScheduleDelayedTriggerForEffect(game.DelayedTrigger{
			Controller: me, Label: "Doublecast — copy that spell",
			On:         []game.EventKind{game.EventCast},
			Condition:  effects.YouNextCastCondition,
			CondParams: game.EffectParams{Filter: game.CastFilter{Types: []string{"Instant", "Sorcery"}}},
			Body:       effects.CopyTheSpellBody,
		})
	})
	return g
}

// corpusFiredArcaneDenial is a FIRED keyed trigger waiting on the stack:
// Arcane Denial's upkeep draws, with its victim as params, put on the
// stack by the upkeep that fires it — so the file holds a stack item
// with `body` and `params`.
func corpusFiredArcaneDenial(t *testing.T) *game.Game {
	g := effectstest.NewCorpusGame(t)
	me := g.Seats[g.Turn.ActiveSeat].ID
	victim := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)].ID
	g.WithWriteLock(func() {
		g.ScheduleDelayedTriggerForEffect(game.DelayedTrigger{
			Controller: me, Label: "Arcane Denial — its controller draws two cards, you draw a card",
			At: game.StepEnd, Body: effects.ArcaneDenialDrawsBody, Params: game.EffectParams{Player: victim},
		})
	})
	for g.Turn.Step != game.StepEnd {
		if _, err := g.AdvanceStep(); err != nil {
			t.Fatalf("AdvanceStep: %v", err)
		}
	}
	if len(g.StackMeta)+len(g.PendingTriggers) == 0 {
		t.Fatal("setup: the delayed trigger did not fire at the end step")
	}
	return g
}

// corpusDurationGrants is two real duration grants (ADR 0093 PR 4,
// #1584): Feign Death's lone grantAbilities mod, and Fake Your Own
// Death's "+2/+0 and gains …" — a modifyPT and a grantAbilities mod in
// one record. The file holds `grants` keys a restore must resolve.
func corpusDurationGrants(t *testing.T) *game.Game {
	g := effectstest.NewCorpusGame(t)
	me := g.Seats[g.Turn.ActiveSeat].ID
	bear := effectstest.PushBattlefieldCardWithTimestamp(g, corpusCreature(me, "Grizzly Bears", 2, 2))
	wurm := effectstest.PushBattlefieldCardWithTimestamp(g, corpusCreature(me, "Craw Wurm", 6, 4))
	effectstest.CastCatalogSpell(t, g, "Feign Death", "Instant", effectstest.FeignDeathOracle, effectstest.DgCardRef(bear))
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.CastCatalogSpell(t, g, "Fake Your Own Death", "Instant", effectstest.FakeYourOwnDeathOracle, effectstest.DgCardRef(wurm))
	effectstest.PassPriorityAroundTable(t, g)
	if len(g.ScopedEffects) != 2 {
		t.Fatalf("setup: the two spells registered %d scoped effects, want 2", len(g.ScopedEffects))
	}
	return g
}

// corpusReflexiveTrigger is a real CR 603.12 reflexive trigger sitting
// on the stack with its target already chosen (ADR 0041 P9, #1497,
// tier 4): Undead Butler dies, its controller exiles it, and "when you
// do" — the reflexive half — has picked the creature card to return
// and is waiting to resolve. The file holds a keyed stack item whose
// clause is re-derived from its Body ("undead-butler/return-to-hand")
// rather than carried as a captured *TargetSpec. Since #2494 the
// Butler's "you may exile it" is asked as its dies trigger resolves.
func corpusReflexiveTrigger(t *testing.T) *game.Game {
	g := effectstest.NewCorpusGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	target := effectstest.PushGraveyardPermanent(me, "Dead Fatty", "Creature — Bear", "{5}{B}")
	butler := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: "Undead Butler", TypeLine: "Creature — Zombie",
		OracleID: effectstest.B41UndeadButlerOracle, Power: 1, Toughness: 2,
		Owner: me.ID, Controller: me.ID,
	})
	g.WithWriteLock(func() { _ = g.DestroyPermanentForEffect(butler) })
	// The dies trigger goes on the stack at the boundary, and "you may
	// exile it" is asked as it resolves (CR 603.5, #2494); the
	// reflexive "when you do" that follows is mandatory.
	g.RunStateChecksForTest()
	effectstest.AnswerLatestTriggerPrompt(t, g, me.ID, true)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.B04WaitForPick(t, g, me.ID)
	effectstest.PickCard(t, g, me.ID, target)
	if len(g.StackMeta) == 0 {
		t.Fatal("setup: the reflexive trigger is not on the stack")
	}
	return g
}

const corpusJudoonOracle = "ca04089c-24b6-465e-9303-ea28c0d6f3c7"

// ---------------------------------------------------------------
// v7 boards added by ADR 0041 phase 3's tier 3a (#1497)
// ---------------------------------------------------------------
//
// NEW files in v7/: an until-end-of-turn effect held the restore point
// back until cleanup before tier 3a, so neither shape could be a
// fixture until now.

// corpusUntilEOTPump is a real Giant Growth cast on a prowess creature:
// the spell's +3/+3 and the prowess trigger's +1/+1, two modifyPT
// records ending at this turn's cleanup — what the catalog and the
// engine write, not what a test registered by hand.
func corpusUntilEOTPump(t *testing.T) *game.Game {
	g := effectstest.NewCorpusGame(t)
	me := g.Seats[g.Turn.ActiveSeat].ID
	monk := effectstest.PushProwessCreature(g, me, "Monastery Swiftspear", 1, 2)
	effectstest.CastCatalogSpell(t, g, "Giant Growth", "Instant", effectstest.GiantGrowthOracle,
		[]game.TargetRef{{Kind: game.TargetCard, ID: monk}})
	effectstest.PassPriorityAroundTable(t, g)
	if len(g.ScopedEffects) != 2 {
		t.Fatalf("setup: Giant Growth on a prowess creature registered %d scoped effects, want 2", len(g.ScopedEffects))
	}
	return g
}

// corpusCrewedVehicleAsFrozen is the crewed_vehicle board as its fixture
// holds it: the game that file restores to. A crew activation now writes
// one more event than it did when the file was frozen (EventCrewedVehicle,
// #3545), so the scripted activation builds a different game on purpose;
// that game is the crewed_vehicle_event board, and this one keeps building
// what the frozen fixture holds (corpusDriftAdvice's rule) by restoring it.
func corpusCrewedVehicleAsFrozen(t *testing.T) *game.Game {
	return corpusFrozenBoard(t, "crewed_vehicle")
}

// corpusCrewedVehicleEventAsFrozen is the crewed_vehicle_event board as
// its fixture holds it. A crew ability that resolves now writes one more
// event than it did when that file was frozen (EventBecameCrewed, #5671),
// so the scripted activation builds the crewed_vehicle_became_crewed
// board, and this one keeps building what the frozen fixture holds by
// restoring it.
func corpusCrewedVehicleEventAsFrozen(t *testing.T) *game.Game {
	return corpusFrozenBoard(t, "crewed_vehicle_event")
}

// corpusTokenCopyEntryAsFrozen is the token_copy_entry board as its
// fixture holds it: two Clone token copies entering one at a time, the
// first asking with the second behind it on its entry tail. Since #4867 a
// creation of several tokens enters them together, so the scripted
// creation builds a different game on purpose; that game is the
// token_copy_entry_together board, and this one keeps building what the
// frozen fixture holds by restoring it.
func corpusTokenCopyEntryAsFrozen(t *testing.T) *game.Game {
	return corpusFrozenBoard(t, "token_copy_entry")
}

// corpusFrozenBoard restores the current version's fixture `name`: the
// board of a fixture whose scripted game the engine no longer builds.
func corpusFrozenBoard(t *testing.T, name string) *game.Game {
	raw, err := os.ReadFile(filepath.Join(corpusRoot, fmt.Sprintf("v%d", game.SnapshotSchemaVersion), name+".json"))
	if err != nil {
		t.Fatal(err)
	}
	var file corpusFile
	if err := json.Unmarshal(raw, &file); err != nil {
		t.Fatalf("decode as a restore point: %v", err)
	}
	g, err := file.Snapshot.RestoreStrict()
	if err != nil {
		t.Fatalf("RestoreStrict: %v", err)
	}
	return g
}

// corpusCrewedVehicle is a real crew activation: Smuggler's Copter
// crewed, one record adding Artifact Creature until end of turn.
func corpusCrewedVehicle(t *testing.T) *game.Game {
	g := effectstest.NewCorpusGame(t)
	me := g.Seats[g.Turn.ActiveSeat].ID
	copter := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: "Smuggler's Copter", OracleID: effectstest.SmugglersCopterOracle,
		TypeLine: "Artifact — Vehicle", Power: 3, Toughness: 3, Owner: me, Controller: me,
	})
	crewer := effectstest.PushBattlefieldCardWithTimestamp(g, corpusCreature(me, "Grizzly Bears", 2, 2))
	if err := g.ActivateCatalogAbility(me, copter, 0, game.ActivateAbilityParams{CrewIDs: []uuid.UUID{crewer}}); err != nil {
		t.Fatalf("crew: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if len(g.ScopedEffects) != 1 {
		t.Fatalf("setup: crew registered %d scoped effects, want 1", len(g.ScopedEffects))
	}
	return g
}

// ---------------------------------------------------------------
// v7 boards added by ADR 0041 phase 3's tier 4, first slice (#1497)
// ---------------------------------------------------------------
//
// NEW files in v7/: an ability waiting on the stack held the restore
// point back until it resolved before this slice, so none of these
// could be a fixture until now.

// corpusActivatedOnStack is a real Goblin Bombardment activation waiting
// on the stack: the sacrifice paid, the ping at the opponent unresolved.
// The file holds a stack item with body catalog/activated and an own:0
// ability ref.
func corpusActivatedOnStack(t *testing.T) *game.Game {
	g := effectstest.NewCorpusGame(t)
	me := g.Seats[g.Turn.ActiveSeat].ID
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)].ID
	bomb := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: "Goblin Bombardment", OracleID: effectstest.GoblinBombardmentOracle,
		TypeLine: "Enchantment", Owner: me, Controller: me,
	})
	fodder := effectstest.PushBattlefieldCardWithTimestamp(g, corpusCreature(me, "Grizzly Bears", 2, 2))
	if err := g.ActivateCatalogAbility(me, bomb, 0, game.ActivateAbilityParams{
		SacrificeIDs: []uuid.UUID{fodder},
		Targets:      []game.TargetRef{{Kind: game.TargetPlayer, ID: opp}},
	}); err != nil {
		t.Fatalf("activate Goblin Bombardment: %v", err)
	}
	if len(g.StackMeta) != 1 {
		t.Fatalf("setup: %d stack items, want the Bombardment's ping", len(g.StackMeta))
	}
	return g
}

// corpusGrantedActivatedOnStack is a real Squirrel Nest's granted
// ability, activated on the enchanted land and waiting on the stack: a
// grant:<bundle>:<i>:<n> ability ref on disk.
func corpusGrantedActivatedOnStack(t *testing.T) *game.Game {
	g := effectstest.NewCorpusGame(t)
	me := g.Seats[g.Turn.ActiveSeat].ID
	land := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: "Forest", TypeLine: "Basic Land — Forest",
		Owner: me, Controller: me,
	})
	effectstest.PushAuraOnLand(t, g, me, "Squirrel Nest", effectstest.GaSquirrelNestOracle, land)
	idx, ref := effectstest.GrantedActivatedIndex(t, g, land)
	if idx < 0 {
		t.Fatal("setup: the enchanted land has no granted ability")
	}
	if err := g.ActivateCatalogAbility(me, land, idx, game.ActivateAbilityParams{Ref: ref}); err != nil {
		t.Fatalf("activate the granted ability: %v", err)
	}
	if len(g.StackMeta) != 1 {
		t.Fatalf("setup: %d stack items, want the Squirrel", len(g.StackMeta))
	}
	return g
}

// corpusCounteredSpellLKI is a real Lightning Bolt countered by a real
// Counterspell: the stack is empty, and the Bolt as it last stood on it
// is in the game's last-known information — `lastKnownStack` on disk.
func corpusCounteredSpellLKI(t *testing.T) *game.Game {
	g := effectstest.NewCorpusGame(t)
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)].ID
	bolt := effectstest.CastCatalogSpell(t, g, "Lightning Bolt", "Instant", effectstest.LightningBoltOracle,
		[]game.TargetRef{{Kind: game.TargetPlayer, ID: opp}})
	effectstest.CastCatalogSpell(t, g, "Counterspell", "Instant", effectstest.CorpusCounterspellOracle,
		[]game.TargetRef{{Kind: game.TargetCard, ID: bolt}})
	effectstest.PassPriorityAroundTable(t, g)
	snap := g.CaptureSnapshot()
	if len(snap.StackMeta) != 0 || len(snap.LastKnownStack) != 1 {
		t.Fatalf("setup: %d stack items and %d last-known spells, want 0 and the Bolt",
			len(snap.StackMeta), len(snap.LastKnownStack))
	}
	return g
}

// ---------------------------------------------------------------
// v7 boards added by ADR 0041 phase 3's tier 4, second slice (#1497)
// ---------------------------------------------------------------
//
// NEW files in v7/: a triggered ability waiting on the stack held the
// restore point back until it resolved before this slice. Each board
// asserts the stamp it is there to freeze, so a card that slips back to
// a hand-written Build fails here rather than writing a fixture that
// proves nothing.

const (
	corpusMulldrifterOracle = "24d0f5e7-0d9e-4b76-900e-a7274e80312d"
	corpusTeferiHeroOracle  = "f2f165b6-ef0a-42ad-9352-ba68be8248b0"
)

// corpusETBTriggerOnStack is a real Mulldrifter's "when this enters,
// draw two cards" waiting on the stack: an own:0 triggered ref.
func corpusETBTriggerOnStack(t *testing.T) *game.Game {
	g := effectstest.NewCorpusGame(t)
	drifter := effectstest.CastCatalogSpell(t, g, "Mulldrifter", "Creature — Elemental", corpusMulldrifterOracle, nil)
	effectstest.CorpusRequireTriggeredStamp(t, effectstest.CorpusSettleTrigger(t, g, drifter), "own:")
	return g
}

// corpusGrantedDiesTrigger is Feign Death's GRANTED "when this creature
// dies, return it" waiting on the stack: the key comes off the dead
// creature's last-known information, and the ref names the bundle.
func corpusGrantedDiesTrigger(t *testing.T) *game.Game {
	g := effectstest.NewCorpusGame(t)
	me := g.Seats[g.Turn.ActiveSeat].ID
	bear := effectstest.PushBattlefieldCardWithTimestamp(g, corpusCreature(me, "Grizzly Bears", 2, 2))
	effectstest.CastCatalogSpell(t, g, "Feign Death", "Instant", effectstest.FeignDeathOracle, effectstest.DgCardRef(bear))
	effectstest.PassPriorityAroundTable(t, g)
	g.WithWriteLock(func() { _ = g.DestroyPermanentForEffect(bear) })
	effectstest.CorpusRequireTriggeredStamp(t, effectstest.CorpusSettleTrigger(t, g, bear), "grant:")
	return g
}

// corpusTokenTrigger is a real Pest token's "when this token dies, you
// gain 1 life" waiting on the stack: a token template's row, whose
// source has ceased to exist.
func corpusTokenTrigger(t *testing.T) *game.Game {
	g := effectstest.NewCorpusGame(t)
	me := g.Seats[g.Turn.ActiveSeat].ID
	pest := effects.PestToken()
	pest.InstanceID, pest.Owner, pest.Controller = uuid.New(), me, me
	id := effectstest.PushBattlefieldCardWithTimestamp(g, pest)
	g.WithWriteLock(func() { _ = g.DestroyPermanentForEffect(id) })
	// The board as an engine from before #9356 left it: the token still in
	// the graveyard with its trigger placed (CR 704.5d would take it first).
	g.EndStepWithoutChecksForTest()
	it := effectstest.CorpusSettleTrigger(t, g, id)
	effectstest.CorpusRequireTriggeredStamp(t, it, "own:")
	if it.Params.Ability.Key != game.TokenKey("pest") {
		t.Fatalf("setup: the Pest's trigger names %q, want the token key", it.Params.Ability.Key)
	}
	return g
}

// corpusEmblemTrigger is Teferi, Hero of Dominaria's emblem —
// "whenever you draw a card, exile target permanent an opponent
// controls" — triggered by a draw, its target chosen, waiting on the
// stack: an emblem's row, with a target clause.
func corpusEmblemTrigger(t *testing.T) *game.Game {
	g := effectstest.NewCorpusGame(t)
	me := g.Seats[g.Turn.ActiveSeat].ID
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)].ID
	victim := effectstest.PushBattlefieldCardWithTimestamp(g, corpusCreature(opp, "Grizzly Bears", 2, 2))
	teferi := uuid.New()
	g.Seats[g.Turn.ActiveSeat].Graveyard.PushTop(game.Card{
		InstanceID: teferi, Name: "Teferi, Hero of Dominaria",
		TypeLine: "Legendary Planeswalker — Teferi", OracleID: corpusTeferiHeroOracle,
		Owner: me, Controller: me,
	})
	var err error
	g.WithWriteLock(func() {
		if err = g.CreateEmblemForEffect(me, teferi); err == nil {
			err = g.DrawNForEffect(me, 1)
		}
	})
	if err != nil {
		t.Fatalf("setup: %v", err)
	}
	effectstest.PickTriggerTarget(t, g, me, victim)
	var it *game.StackItem
	for _, item := range g.StackMeta {
		if item.Kind == game.StackItemTriggered {
			it = item
		}
	}
	effectstest.CorpusRequireTriggeredStamp(t, it, "own:")
	if it.Params.Ability.Key != game.EmblemKey(corpusTeferiHeroOracle) {
		t.Fatalf("setup: the emblem's trigger names %q, want the emblem key", it.Params.Ability.Key)
	}
	return g
}

// corpusModalTrigger is a real Gala Greeters' alliance trigger with its
// mode chosen (CR 603.3c), waiting on the stack: the row's mode clause
// comes back from the catalog on restore.
func corpusModalTrigger(t *testing.T) *game.Game {
	g := effectstest.NewCorpusGame(t)
	me := g.Seats[g.Turn.ActiveSeat].ID
	greeters := effectstest.B12Push(g, me, "Gala Greeters", "Creature — Elf Druid", effectstest.B15GalaGreetersOracle, 1, 1)
	effectstest.CastCatalogSpell(t, g, "Grizzly Bears", "Creature — Bear", "", nil)
	effectstest.PassPriorityAroundTable(t, g)
	c := effectstest.ModePickChoiceFor(g, me)
	if c == nil {
		t.Fatal("setup: the alliance trigger asked for no mode")
	}
	if err := g.ResolveModePick(c.ID, me, []int{1}); err != nil {
		t.Fatalf("setup: ResolveModePick: %v", err)
	}
	effectstest.CorpusRequireTriggeredStamp(t, effectstest.TriggerOnStack(g, greeters), "own:")
	return g
}

// corpusProwessOnStack is a prowess trigger — an engine trigger with no
// catalog row, keyed by tier 4-0's prowess/pump body — waiting on the
// stack above the Lightning Bolt that triggered it.
func corpusProwessOnStack(t *testing.T) *game.Game {
	g := effectstest.NewCorpusGame(t)
	me := g.Seats[g.Turn.ActiveSeat].ID
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)].ID
	monk := effectstest.PushProwessCreature(g, me, "Monastery Swiftspear", 1, 2, game.KeywordProwess, "haste")
	effectstest.CastCatalogSpell(t, g, "Lightning Bolt", "Instant", effectstest.LightningBoltOracle,
		[]game.TargetRef{{Kind: game.TargetPlayer, ID: opp}})
	if it := effectstest.CorpusSettleTrigger(t, g, monk); it.Body != "prowess/pump" {
		t.Fatalf("setup: the prowess trigger names body %q, want prowess/pump", it.Body)
	}
	return g
}

// corpusPersistTriggerPending is a persist trigger (#2075) waiting on
// the stack after a vanilla persist creature died.
func corpusPersistTriggerPending(t *testing.T) *game.Game {
	g := effectstest.NewCorpusGame(t)
	me := g.Seats[g.Turn.ActiveSeat].ID
	elite := effectstest.PushDiesKeywordCreature(g, me, "Safehold Elite", 2, 2, game.KeywordPersist)
	effectstest.B25Destroy(g, elite)
	if it := effectstest.CorpusSettleTrigger(t, g, elite); it.Body != "persist/return" {
		t.Fatalf("setup: the persist trigger names body %q, want persist/return", it.Body)
	}
	return g
}

// corpusEvolveOnStack is an evolve trigger — an engine trigger with no
// catalog row, keyed by its evolve/grow body (#1805) — waiting on the
// stack after a bigger creature entered under its controller's control.
func corpusEvolveOnStack(t *testing.T) *game.Game {
	g := effectstest.NewCorpusGame(t)
	me := g.Seats[g.Turn.ActiveSeat].ID
	raptor := effectstest.PushEvolveCreature(g, me, "Cloudfin Raptor", 0, 1, "flying", game.KeywordEvolve)
	effectstest.EnterCreature(t, g, me, "Grizzly Bears", 2, 2)
	if it := effectstest.CorpusSettleTrigger(t, g, raptor); it.Body != "evolve/grow" {
		t.Fatalf("setup: the evolve trigger names body %q, want evolve/grow", it.Body)
	}
	return g
}

// corpusAnnihilatorTriggerPending is an "annihilator 2" trigger — an
// engine trigger with no catalog row, keyed by its annihilator/sacrifice
// body (#2073) — waiting on the stack in the declare attackers step,
// before the defending player has been asked anything.
func corpusAnnihilatorTriggerPending(t *testing.T) *game.Game {
	g := effectstest.NewCorpusGame(t)
	me := g.Seats[g.Turn.ActiveSeat].ID
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)].ID
	eldrazi := effectstest.PushAnnihilatorCreature(g, me, "annihilator 2")
	effectstest.PushAnnFodder(g, opp, 3)
	effectstest.DeclareAttack(t, g, opp, eldrazi)
	it := effectstest.CorpusSettleTrigger(t, g, eldrazi)
	if it.Body != "annihilator/sacrifice" || it.Params.Player != opp || it.Params.Amount != 2 {
		t.Fatalf("setup: the annihilator trigger is %+v, want body annihilator/sacrifice for the defender, N = 2", it)
	}
	return g
}

// corpusRenownTriggerPending is a "renown 2" trigger waiting on the
// stack in the combat damage step, its creature not yet renowned, with
// a second creature that is renowned already (#2049).
func corpusRenownTriggerPending(t *testing.T) *game.Game {
	g := effectstest.NewCorpusGame(t)
	me := g.Seats[g.Turn.ActiveSeat].ID
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)].ID
	castellan := corpusCreature(me, "Citadel Castellan", 2, 3)
	castellan.Keywords = []string{"vigilance", "renown 2"}
	knight := effectstest.PushBattlefieldCardWithTimestamp(g, castellan)
	famous := corpusCreature(me, "Topan Freeblade", 3, 3)
	famous.Keywords = []string{"vigilance", "renown 1"}
	famous.Renowned = true
	famous.Counters = map[string]int{game.CounterPlusOne: 1}
	effectstest.PushBattlefieldCardWithTimestamp(g, famous)
	effectstest.AttackWith(t, g, opp, knight)
	it := effectstest.CorpusSettleTrigger(t, g, knight)
	if it.Body != "renown/grow" || it.Params.Amount != 2 {
		t.Fatalf("setup: the renown trigger is %+v, want body renown/grow with N = 2", it)
	}
	return g
}

// corpusStateTriggerOnStack is a real Emperor Crocodile alone on its
// controller's side, its "When you control no other creatures, sacrifice
// this creature" waiting on the stack: an own:0 triggered ref with no
// trigger context.
func corpusStateTriggerOnStack(t *testing.T) *game.Game {
	g := effectstest.NewCorpusGame(t)
	me := g.Seats[g.Turn.ActiveSeat].ID
	croc := corpusCreature(me, "Emperor Crocodile", 5, 5)
	croc.TypeLine, croc.OracleID = "Creature — Crocodile", effectstest.StEmperorCrocodile
	id := effectstest.PushBattlefieldCardWithTimestamp(g, croc)
	it := effectstest.CorpusSettleTrigger(t, g, id)
	effectstest.CorpusRequireTriggeredStamp(t, it, "own:")
	if it.Trigger != nil {
		t.Fatalf("setup: a state trigger carries a trigger context %+v; it fired off no event", it.Trigger)
	}
	return g
}

// corpusStateEachTriggerOnStack is a real Bomb Squad beside a bear with
// four fuse counters, its "Whenever a creature has four or more fuse
// counters on it" waiting on the stack: an own: triggered ref whose
// trigger context names the bear and no event.
func corpusStateEachTriggerOnStack(t *testing.T) *game.Game {
	g := effectstest.NewCorpusGame(t)
	me := g.Seats[g.Turn.ActiveSeat].ID
	squad := corpusCreature(me, "Bomb Squad", 1, 1)
	squad.TypeLine, squad.OracleID = "Creature — Dwarf", effectstest.BsBombSquad
	id := effectstest.PushBattlefieldCardWithTimestamp(g, squad)
	bear := corpusCreature(me, "Grizzly Bears", 2, 2)
	bear.Counters = map[string]int{"fuse": 4}
	bearID := effectstest.PushBattlefieldCardWithTimestamp(g, bear)
	it := effectstest.CorpusSettleTrigger(t, g, id)
	effectstest.CorpusRequireTriggeredStamp(t, it, "own:")
	if it.Trigger == nil || it.Trigger.Object == nil || it.Trigger.Object.ID != bearID || it.Trigger.Fired() {
		t.Fatalf("setup: the trigger does not name the bear with no event: %+v", it.Trigger)
	}
	return g
}

// ---------------------------------------------------------------
// Rendering a board deterministically
// ---------------------------------------------------------------

// detReader is a counter-mode SHA-256 stream: the same seed gives the
// same bytes, so uuid.New gives the same IDs.
type detReader struct {
	seed []byte
	ctr  uint64
	buf  []byte
}

func (r *detReader) Read(p []byte) (int, error) {
	for i := range p {
		if len(r.buf) == 0 {
			var c [8]byte
			binary.BigEndian.PutUint64(c[:], r.ctr)
			r.ctr++
			sum := sha256.Sum256(append(append([]byte(nil), r.seed...), c[:]...))
			r.buf = sum[:]
		}
		p[i] = r.buf[0]
		r.buf = r.buf[1:]
	}
	return len(p), nil
}

// renderBoard builds one board with every source of nondeterminism
// pinned — IDs, the engine clock, the RNG, the wall-clock fields — and
// returns the fixture bytes.
func renderBoard(t *testing.T, b corpusBoard) []byte {
	t.Helper()
	uuid.SetRand(&detReader{seed: []byte("cmdctrl-corpus/" + b.name)})
	defer uuid.SetRand(nil)
	tick := corpusEpoch.UnixNano()
	restoreClock := game.SetClockForTest(func() int64 { tick += 1000; return tick })
	defer restoreClock()

	g := b.build(t)
	g.CreatedAt = corpusEpoch
	snap := g.CaptureSnapshot()
	if !snap.Restorable() {
		t.Fatalf("board %q is not a restore point, so it cannot be a fixture: %+v", b.name, snap.Continuations)
	}
	snap.TakenAt = corpusEpoch
	for i := range snap.Seats {
		for j := range snap.Seats[i].LifeHistory {
			snap.Seats[i].LifeHistory[j].At = corpusEpoch
		}
	}
	raw, err := json.MarshalIndent(corpusFile{Seq: 1, Snapshot: snap}, "", "  ")
	if err != nil {
		t.Fatalf("marshal %q: %v", b.name, err)
	}
	return append(raw, '\n')
}

func firstDifferingLine(a, b []byte) string {
	al, bl := strings.Split(string(a), "\n"), strings.Split(string(b), "\n")
	for i := 0; i < len(al) && i < len(bl); i++ {
		if al[i] != bl[i] {
			return fmt.Sprintf("line %d:\n  -%s\n  +%s", i+1, al[i], bl[i])
		}
	}
	return fmt.Sprintf("lengths differ: %d vs %d lines", len(al), len(bl))
}

// renderCorpusBoards renders every scripted board, twice, and fails if a
// board comes out different the second time: a board that does not pin
// all of its nondeterminism cannot be a fixture.
func renderCorpusBoards(t *testing.T) map[string][]byte {
	t.Helper()
	rendered := map[string][]byte{}
	for _, b := range corpusBoards() {
		first, second := renderBoard(t, b), renderBoard(t, b)
		if !bytes.Equal(first, second) {
			t.Fatalf("board %q renders differently twice in a row, so it cannot be a fixture — something in it is not pinned:\n%s",
				b.name, firstDifferingLine(first, second))
		}
		rendered[b.name] = first
	}
	return rendered
}

// corpusFixtureDrift compares every rendered board with the fixture
// already written for it in dir. It returns the boards that have no
// file yet, and one entry per existing fixture that is NOT a subset of
// its board's fresh render (#1801).
//
// Subset, not byte identity, because the rule within a schema version is
// additive only (SnapshotSchemaVersion's comment): a field added later in
// the version renders in the fresh capture and is absent from an older
// fixture, and that is exactly what the version allows. What it does not
// allow — a key in the fixture that the build no longer writes, or writes
// with another type or value — is what this reports. The comparison is
// the restore guard's own (corpusSubset, with the same ignore lists), so
// "may this build still write into v<N>?" and "does this build still
// read v<N>?" are one rule, not two.
func corpusFixtureDrift(t *testing.T, dir string, rendered map[string][]byte) (fresh map[string][]byte, drift []string) {
	t.Helper()
	fresh = map[string][]byte{}
	for name, raw := range rendered {
		existing, err := os.ReadFile(filepath.Join(dir, name+".json"))
		if err != nil {
			fresh[name] = raw
			continue
		}
		if diffs := corpusFixtureNotInRender(t, existing, raw); len(diffs) > 0 {
			drift = append(drift, name+".json:\n    "+strings.Join(diffs, "\n    "))
		}
	}
	sort.Strings(drift)
	return fresh, drift
}

// corpusFixtureNotInRender lists every key or value in a fixture's
// snapshot that a fresh render of the same board does not carry.
func corpusFixtureNotInRender(t *testing.T, fixtureRaw, renderRaw []byte) []string {
	t.Helper()
	fixture, err := decodeGeneric(fixtureRaw)
	if err != nil {
		t.Fatalf("decode fixture: %v", err)
	}
	render, err := decodeGeneric(renderRaw)
	if err != nil {
		t.Fatalf("decode render: %v", err)
	}
	want, _ := fixture.(map[string]any)["snapshot"]
	got, _ := render.(map[string]any)["snapshot"]
	if want == nil {
		return []string{`no "snapshot" in the fixture`}
	}
	var diffs []string
	corpusSubset(want, got, "", game.SnapshotSchemaVersion, &diffs)
	return diffs
}

// corpusDriftAdvice is what to do when a fixture is not a subset of its
// board's render. Shared by the writer and the always-on test.
func corpusDriftAdvice() string {
	return fmt.Sprintf(`Each line is a key or value in a fixture that a fresh render of its
board no longer carries. New keys in the render are fine (additive, the
v%[1]d rule); these are not.

If the snapshot's shape changed — a key renamed, removed or retyped —
that is a new schema version: bump SnapshotSchemaVersion (see its
comment for when that is required) and run the writer again to write
v%[2]d beside the old set. If a scripted board now builds a different
game on purpose, keep the old board building what its fixture holds and
add the new game as a new board. Never edit the fixture.`,
		game.SnapshotSchemaVersion, game.SnapshotSchemaVersion+1)
}

// TestWriteSnapshotCorpus writes the generated fixture set for the
// current schema version. It runs only when asked:
//
//	go test ./internal/cards/effects -run TestWriteSnapshotCorpus -args -write-corpus
//
// The writer NEVER TOUCHES AN EXISTING FILE (ADR 0041's 2026-09-24
// phase 3 amendment, owner decision 6 — narrowed from "never touches an
// existing directory"). For a version whose directory already exists it
// re-renders every board and fails unless every file already there is a
// SUBSET of its board's fresh render (corpusFixtureDrift, #1801): a key
// added later in the version is fine, a key lost or changed is a new
// version, in a new directory. A board with no file yet — one a later
// change under the same version added — is written beside the others,
// which is how a shape that becomes a restore point after its version
// was introduced gets frozen without a bump.
//
// TestSnapshotCorpusBoardsStillMatchTheirFixtures runs the same check on
// every CI run, so this refusal is never the first place drift shows up.
func TestWriteSnapshotCorpus(t *testing.T) {
	if !*writeCorpus {
		t.Skip("writes fixtures; run with -args -write-corpus")
	}
	dir := filepath.Join(corpusRoot, fmt.Sprintf("v%d", game.SnapshotSchemaVersion))
	fresh, drift := corpusFixtureDrift(t, dir, renderCorpusBoards(t))
	if len(drift) > 0 {
		t.Fatalf("%s holds fixtures written by an earlier build of schema v%d, and fixtures are never rewritten.\n\n  %s\n\n%s\n\nNothing was written.",
			dir, game.SnapshotSchemaVersion, strings.Join(drift, "\n  "), corpusDriftAdvice())
	}
	if len(fresh) == 0 {
		t.Logf("%s already holds a fixture for every board; nothing to write", dir)
		return
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	names := make([]string, 0, len(fresh))
	for name := range fresh {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		path := filepath.Join(dir, name+".json")
		// O_EXCL: the one guarantee this function makes is that it
		// never overwrites a fixture, so it asks the filesystem to
		// refuse rather than trusting the read above.
		f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := f.Write(fresh[name]); err != nil {
			f.Close()
			t.Fatal(err)
		}
		if err := f.Close(); err != nil {
			t.Fatal(err)
		}
	}
	t.Logf("wrote %d new fixtures to %s: %s", len(fresh), dir, strings.Join(names, ", "))
}

// TestSnapshotCorpusBoardsStillMatchTheirFixtures is the writer's
// precondition, on every CI run (#1801): each fixture in the current
// version's set is a subset of a fresh render of its board. Without it,
// a change that stops rendering a key (or renders it differently) passes
// CI and is found only by the next person who adds a board — which is
// how #1801 surfaced, two PRs after the change that caused it.
//
// A registered board with no fixture fails too: the writer only adds
// files, so it runs in the change that registers the board. The
// restore guard (TestSnapshotCorpusRestores) is the other half:
// it checks the fixture against a RESTORED game, this against a BUILT
// one.
func TestSnapshotCorpusBoardsStillMatchTheirFixtures(t *testing.T) {
	dir := filepath.Join(corpusRoot, fmt.Sprintf("v%d", game.SnapshotSchemaVersion))
	fresh, drift := corpusFixtureDrift(t, dir, renderCorpusBoards(t))
	if len(drift) > 0 {
		t.Errorf("%s:\n\n  %s\n\n%s", dir, strings.Join(drift, "\n  "), corpusDriftAdvice())
	}
	if len(fresh) > 0 {
		names := make([]string, 0, len(fresh))
		for name := range fresh {
			names = append(names, name)
		}
		sort.Strings(names)
		t.Errorf(`these boards are registered in corpusBoards but %s has no fixture for them: %s

Write them in the same change that registers them (it only adds files):

  go test ./internal/cards/effects -run TestWriteSnapshotCorpus -args -write-corpus`,
			dir, strings.Join(names, ", "))
	}
}

// TestSnapshotCorpusBoardsStillBuild keeps the writer honest between
// bumps: every scripted board still builds and is still a restore
// point, so the next version's set can be written when it is needed
// rather than debugged then.
func TestSnapshotCorpusBoardsStillBuild(t *testing.T) {
	for _, b := range corpusBoards() {
		t.Run(b.name, func(t *testing.T) { renderBoard(t, b) })
	}
}

// ---------------------------------------------------------------
// Restoring the corpus
// ---------------------------------------------------------------

var versionDirRe = regexp.MustCompile(`^v([0-9]+)$`)

// TestSnapshotCorpusRestores is the guard. See the file comment.
func TestSnapshotCorpusRestores(t *testing.T) {
	entries, err := os.ReadDir(corpusRoot)
	if err != nil {
		t.Fatalf("read %s: %v", corpusRoot, err)
	}
	haveCurrent := false
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		version := 0
		if m := versionDirRe.FindStringSubmatch(e.Name()); m != nil {
			version, _ = strconv.Atoi(m[1])
			if version == game.SnapshotSchemaVersion {
				haveCurrent = true
			}
			if version > game.SnapshotSchemaVersion {
				t.Errorf("%s holds fixtures for schema v%d, newer than this binary's v%d", e.Name(), version, game.SnapshotSchemaVersion)
				continue
			}
		} else if e.Name() != "real" {
			t.Errorf("%s: unexpected directory in the corpus (want v<N> or real)", e.Name())
			continue
		}
		dir := filepath.Join(corpusRoot, e.Name())
		files, err := filepath.Glob(filepath.Join(dir, "*.json"))
		if err != nil {
			t.Fatal(err)
		}
		if version > 0 && len(files) == 0 {
			t.Errorf("%s holds no fixtures", dir)
		}
		for _, f := range files {
			t.Run(e.Name()+"/"+filepath.Base(f), func(t *testing.T) {
				// Parallel (#2766): each fixture is read and restored
				// into its own game.
				t.Parallel()
				checkCorpusFixture(t, f, version)
			})
		}
	}
	if !haveCurrent {
		t.Errorf(`SnapshotSchemaVersion is %d and %s/v%d does not exist.

Every schema version gets one frozen fixture set, written when the
version is introduced. Write it:

  go test ./internal/cards/effects -run TestWriteSnapshotCorpus -args -write-corpus`,
			game.SnapshotSchemaVersion, corpusRoot, game.SnapshotSchemaVersion)
	}
}

func checkCorpusFixture(t *testing.T, path string, version int) {
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	fixture, err := decodeGeneric(raw)
	if err != nil {
		t.Fatalf("decode as JSON: %v", err)
	}
	var file corpusFile
	if err := json.Unmarshal(raw, &file); err != nil {
		t.Fatalf("decode as a restore point: %v", err)
	}
	if file.Snapshot == nil {
		t.Fatal(`no "snapshot" in the file`)
	}
	schema := file.Snapshot.Schema
	if version > 0 && schema != version {
		t.Fatalf("fixture in v%d/ says schema %d", version, schema)
	}

	// 1. The parity check.
	for _, sf := range file.Snapshot.AbilityShortfalls() {
		t.Errorf("%s (%s%s) in %s comes back with fewer catalog abilities than the fixture recorded: captured %+v, restored %+v, entry missing %v — a deploy would restore it flagged manual",
			sf.Name, sf.OracleID, sf.TokenKey, sf.Zone, sf.Captured, sf.Restored, sf.EntryMissing)
	}

	// 2. RestoreStrict.
	g, err := file.Snapshot.RestoreStrict()
	if err != nil {
		t.Fatalf("RestoreStrict: %v", err)
	}

	// 3. Nothing in the fixture was lost on the way in.
	recap := g.CaptureSnapshot()
	recapAny, err := decodeGeneric(effectstest.MustMarshal(t, recap))
	if err != nil {
		t.Fatal(err)
	}
	want, _ := fixture.(map[string]any)["snapshot"]
	var diffs []string
	corpusSubset(want, recapAny, "", schema, &diffs)
	if len(diffs) > 0 {
		t.Errorf(`this binary does not read %s the way the binary that wrote it did.
Each line is a key or value in the fixture that is not in a fresh capture
of the restored game — a mirror field renamed, removed or retyped, or a
change of meaning, under schema v%d:

  %s

Do not edit the fixture. If the change is deliberate it is a schema bump
with a migration: raise SnapshotSchemaVersion, migrate the old shape in
restore, and list the migrated paths in corpusMigrations.`,
			path, schema, strings.Join(diffs, "\n  "))
	}

	// 4. The restored game round-trips exactly through this binary.
	again, err := effectstest.DecodeRestorePoint(t, effectstest.MustMarshal(t, recap)).RestoreStrict()
	if err != nil {
		t.Fatalf("second RestoreStrict: %v", err)
	}
	recap2 := again.CaptureSnapshot()
	if recap2.LayerVersion != recap.LayerVersion+1 {
		t.Errorf("second restore layerVersion %d, want %d", recap2.LayerVersion, recap.LayerVersion+1)
	}
	recap2.LayerVersion, recap2.TakenAt = recap.LayerVersion, recap.TakenAt
	if a, b := effectstest.MustMarshal(t, recap), effectstest.MustMarshal(t, recap2); !bytes.Equal(a, b) {
		t.Errorf("the restored game does not round-trip through this binary:\n%s", firstDifferingLine(a, b))
	}

	// 5. A usable game: the layers recompute against the restored
	// board (every catalog static on it runs), and it takes an action.
	g.ReadSnapshot(func() {})
	if len(g.Seats) == 0 {
		t.Fatal("restored game has no seats")
	}
	seat := g.Seats[0]
	if seat.Library.Size() > 0 {
		if err := g.DrawCard(seat.ID); err != nil {
			t.Errorf("the restored game refused an action: %v", err)
		}
	}
}

func decodeGeneric(raw []byte) (any, error) {
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	var v any
	err := dec.Decode(&v)
	return v, err
}

var (
	indexRe   = regexp.MustCompile(`\[[0-9]+\]`)
	uuidKeyRe = regexp.MustCompile(`\.[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}`)
)

// normalisePath turns ".seats[1].commanderDamage.<uuid>" into
// ".seats[].commanderDamage.{}", the form the ignore lists use.
func normalisePath(p string) string {
	return uuidKeyRe.ReplaceAllString(indexRe.ReplaceAllString(p, "[]"), ".{}")
}

func corpusPathIgnored(path string, schema int) bool {
	norm := normalisePath(path)
	if _, ok := corpusIgnored[norm]; ok {
		return true
	}
	leaf := norm[strings.LastIndex(norm, ".")+1:]
	if _, ok := corpusIgnoredLeaves[leaf]; ok {
		return true
	}
	for k, paths := range corpusMigrations {
		if schema < k {
			if _, ok := paths[norm]; ok {
				return true
			}
		}
	}
	return false
}

const corpusDiffCap = 40

// corpusSubset appends a line for every key or value in want that got
// does not carry. Keys only in got are additions and are fine.
func corpusSubset(want, got any, path string, schema int, out *[]string) {
	if len(*out) >= corpusDiffCap || corpusPathIgnored(path, schema) {
		return
	}
	switch w := want.(type) {
	case map[string]any:
		g, ok := got.(map[string]any)
		if !ok {
			*out = append(*out, fmt.Sprintf("%s: an object in the fixture, %s in the recapture", path, describe(got)))
			return
		}
		keys := make([]string, 0, len(w))
		for k := range w {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			child := path + "." + k
			gv, ok := g[k]
			if !ok {
				if !corpusPathIgnored(child, schema) {
					*out = append(*out, fmt.Sprintf("%s: in the fixture (%s), absent from the recapture", child, describe(w[k])))
				}
				continue
			}
			corpusSubset(w[k], gv, child, schema, out)
		}
	case []any:
		g, ok := got.([]any)
		if !ok {
			*out = append(*out, fmt.Sprintf("%s: a list in the fixture, %s in the recapture", path, describe(got)))
			return
		}
		if len(w) != len(g) {
			*out = append(*out, fmt.Sprintf("%s: %d entries in the fixture, %d in the recapture", path, len(w), len(g)))
			return
		}
		for i := range w {
			corpusSubset(w[i], g[i], fmt.Sprintf("%s[%d]", path, i), schema, out)
		}
	default:
		if !reflect.DeepEqual(want, got) {
			*out = append(*out, fmt.Sprintf("%s: %s in the fixture, %s in the recapture", path, describe(want), describe(got)))
		}
	}
}

func describe(v any) string {
	switch x := v.(type) {
	case map[string]any:
		return fmt.Sprintf("an object of %d keys", len(x))
	case []any:
		return fmt.Sprintf("a list of %d", len(x))
	case nil:
		return "null"
	default:
		s := fmt.Sprintf("%v", x)
		if len(s) > 60 {
			s = s[:60] + "…"
		}
		return fmt.Sprintf("%q", s)
	}
}

// TestCorpusSubsetSeesARename proves the comparison is not vacuous: a
// key the binary no longer reads shows up as absent.
func TestCorpusSubsetSeesARename(t *testing.T) {
	want, _ := decodeGeneric([]byte(`{"cards":[{"counters":{"+1/+1":2},"name":"Bear"}],"takenAt":"x"}`))
	got, _ := decodeGeneric([]byte(`{"cards":[{"counterMap":{"+1/+1":2},"name":"Bear","extra":1}],"takenAt":"y"}`))
	var diffs []string
	corpusSubset(want, got, "", game.SnapshotSchemaVersion, &diffs)
	if len(diffs) != 1 || !strings.Contains(diffs[0], ".cards[0].counters") {
		t.Fatalf("diffs = %v, want exactly the renamed key", diffs)
	}
}

// corpusRedirections is ADR 0108 §9's data, every shape of it. Each
// record names its own source, so the two deals that spend Beacon of
// Destiny's and Harm's Way's meet one record each.
func corpusRedirections(t *testing.T) *game.Game {
	g := effectstest.NewCorpusGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	dragon := effectstest.PushBattlefieldCardWithTimestamp(g, corpusCreature(opp.ID, "Shivan Dragon", 5, 5))
	goblin := effectstest.PushBattlefieldCardWithTimestamp(g, corpusCreature(opp.ID, "Goblin", 1, 1))
	mage := effectstest.PushBattlefieldCardWithTimestamp(g, corpusCreature(opp.ID, "Mage", 1, 1))
	ogre := effectstest.PushBattlefieldCardWithTimestamp(g, corpusCreature(opp.ID, "Ogre", 3, 3))
	beacon := effectstest.PushBattlefieldCardWithTimestamp(g, corpusCreature(me.ID, "Beacon of Destiny", 1, 9))
	glare := effectstest.PushBattlefieldCardWithTimestamp(g, corpusCreature(me.ID, "Glarecaster", 3, 3))
	g.WithWriteLock(func() {
		g.RecomputeLayersIfStaleLocked()
		pin := func(id uuid.UUID) (game.ObjectRef, game.ZoneKind) {
			ref, zone, ok := g.DamageSourceRefLocked(id)
			if !ok {
				t.Fatal("setup: a source is in no zone")
			}
			return ref, zone
		}
		register := func(r game.DamageRedirection) {
			if !g.RedirectDamageThisTurnForEffect(r) {
				t.Fatalf("setup: %s registered nothing", r.Label)
			}
		}
		dragonRef, dragonZone := pin(dragon)
		register(game.DamageRedirection{Controller: me.ID, Source: dragonRef, SourceZone: dragonZone,
			ProtectPlayer: me.ID, Next: true, To: beacon, Label: "Beacon of Destiny"})
		// The dragon's 2 to me is dealt to the Beacon, and its record is
		// spent by that instance.
		if err := g.DealDamageToPlayerForEffect(dragon, me.ID, 2); err != nil {
			t.Fatal(err)
		}
		goblinRef, goblinZone := pin(goblin)
		register(game.DamageRedirection{Controller: me.ID, Source: goblinRef, SourceZone: goblinZone,
			ProtectPlayer: me.ID, ProtectTypes: []string{"creature", "planeswalker", "battle"}, Amount: 3,
			To: opp.ID, Label: "Harm's Way"})
		// The goblin's 1 to the Beacon is dealt to the opponent: 2 left.
		if err := g.DealDamageToCreatureForEffect(goblin, beacon, 1); err != nil {
			t.Fatal(err)
		}
		mageRef, mageZone := pin(mage)
		register(game.DamageRedirection{Controller: me.ID, Source: mageRef, SourceZone: mageZone,
			Next: true, ToSourceController: true, Label: "Reflect Damage"})
		ogreRef, ogreZone := pin(ogre)
		register(game.DamageRedirection{Controller: me.ID, Source: ogreRef, SourceZone: ogreZone,
			ProtectPlayer: me.ID, Next: true, Then: effects.ThatMuchToTheSourcesControllerBody, Label: "Eye for an Eye"})
		register(game.DamageRedirection{Controller: me.ID, ProtectPermanent: glare, ProtectPlayer: me.ID,
			Next: true, To: opp.ID, Label: "Glarecaster"})
		register(game.DamageRedirection{Controller: me.ID, Source: dragonRef, SourceZone: dragonZone,
			ProtectRecipients: game.DamageRecipientsOpponents, CombatOnly: true, Next: true, To: glare,
			Label: "Soltari Guerrillas"})
		g.PreventDamageFromSourceThisTurnForEffect(game.DamageShield{
			Controller: me.ID, Source: dragonRef, SourceZone: dragonZone, ProtectPlayer: me.ID, Amount: 3,
			Then: effects.DealThatMuchToTheChosenTargetBody, To: opp.ID, Label: "Refraction Trap",
		})
		g.SpellsCastThisTurn = map[uuid.UUID]game.CastTally{opp.ID: {Total: 1, Noncreature: 1, InstantSorceryColors: "R"}}
	})
	if n := len(g.ScopedEffects); n != 7 {
		t.Fatalf("setup: %d scoped records, want 7", n)
	}
	if c := effectstest.FindBattlefieldCardForTest(g, beacon); c == nil || c.DamageMarked != 2 {
		t.Fatal("setup: the dragon's damage was not dealt to the Beacon")
	}
	return g
}
