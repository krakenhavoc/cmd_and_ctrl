package game

import (
	"reflect"
	"sort"
	"strings"

	"github.com/google/uuid"
)

// trigger_independence.go — "Ask only when the order matters" skips the
// CR 603.3b prompt for a batch whose triggers cannot change what each
// other does (#2884, ADR 0018's #2884 amendment).
//
// Two items are INDEPENDENT when, given the targets each was put on the
// stack with (CR 603.3d), nothing one of them writes is read or written
// by the other, and nothing on the board reacts to what either of them
// does. A batch whose items are pairwise independent goes on the stack
// in the order it was collected, the order every skipped batch uses.
//
// The check reads only declared data: each catalog row's Footprint,
// which the registry derives from an effects.Do of primitives that each
// declare a step (cards/effects/footprint.go). Anything it cannot read
// keeps the prompt. The direction is the one #1968 chose: a batch left
// asking costs a click; a batch wrongly skipped takes a real choice away.

// FootprintKind names one declared step of a triggered row's effect.
type FootprintKind string

const (
	// FootprintGainLife: the item's controller gains N life, or, with
	// AmountFromSubject, life equal to a characteristic of the trigger's
	// subject.
	FootprintGainLife FootprintKind = "gain_life"
	// FootprintCreateOneOfTokens: the controller creates one token, from
	// the template it picks as the item resolves (CR 608.2c): "create a
	// Food token or a Treasure token". Options holds one
	// FootprintCreateToken step per template, each held to the same test
	// as a FootprintCreateToken of its own, and the check reads the step
	// as all of them, the conservative reading of "one of" (#3556).
	FootprintCreateOneOfTokens FootprintKind = "create_one_of_tokens"
	// FootprintDamageEachOpponent: the item's source deals N damage to
	// each opponent of the item's controller.
	FootprintDamageEachOpponent FootprintKind = "damage_each_opponent"
	// FootprintLoseLifeEachOpponent: each opponent of the item's
	// controller still in the game loses N life. Life loss, not damage,
	// and it names no damage source, so it has no lifelink, infect,
	// wither or toxic question (#3013).
	FootprintLoseLifeEachOpponent FootprintKind = "lose_life_each_opponent"
	// FootprintDamageController: the item's source deals N damage to the
	// item's controller (City of Brass, Midnight Reaper). The same damage
	// source questions as FootprintDamageEachOpponent.
	FootprintDamageController FootprintKind = "damage_controller"
	// FootprintLoseLife: the item's controller loses N life (Phyrexian
	// Arena's and Bitterblossom's upkeep cost, #7779). Life loss named to
	// no damage source, like FootprintLoseLifeEachOpponent, so it has no
	// lifelink, infect, wither or toxic question.
	FootprintLoseLife FootprintKind = "lose_life"
	// FootprintTargetPlayerLosesLife: the player the item targets loses
	// N life (Blood Artist's and Falkenrath Noble's half of a drain).
	// Life loss, named to no damage source, like
	// FootprintLoseLifeEachOpponent.
	FootprintTargetPlayerLosesLife FootprintKind = "target_player_loses_life"
	// FootprintDamageAttackedPlayer: the item's source deals N damage to
	// the player its triggering attack is at, the item's
	// Trigger.Event.Target (Hellrider's "1 damage to the player or
	// planeswalker it's attacking", Falkenrath Perforator's "to defending
	// player", #7754). The check reads the step only while that target is
	// a player still in the game: an attack at a planeswalker or a battle
	// damages a permanent, which the step does not describe, so the item
	// keeps its prompt. The same damage-source questions as
	// FootprintDamageEachOpponent.
	FootprintDamageAttackedPlayer FootprintKind = "damage_attacked_player"
	// FootprintDamageDrawer: the item's source deals N damage to the
	// player whose draw triggered it, the item's Trigger.Event.Actor on
	// an EventDrawCard (Underworld Dreams' "1 damage to that player",
	// #7824). One player fixed by the triggering event, as for
	// FootprintDamageAttackedPlayer, read only while that player is in
	// the game, with the same damage-source questions.
	FootprintDamageDrawer FootprintKind = "damage_drawer"
	// FootprintDrawerLosesLife: the player whose draw triggered the item
	// loses N life (Sheoldred, the Apocalypse's 2, #7824). Life loss
	// named to no damage source, like FootprintLoseLifeEachOpponent.
	FootprintDrawerLosesLife FootprintKind = "drawer_loses_life"
	// FootprintDrawStepPlayerDraws: the player whose draw step triggered
	// the item, its Trigger.Event.Actor on an EventBeginDrawStep, draws N
	// cards (Howling Mine's and Rites of Flourishing's "that player draws
	// an additional card", #7984). One player fixed by the triggering
	// event, as for FootprintDamageDrawer, read only while that player is
	// in the game. The player whose upkeep triggered it, the Actor of an
	// EventBeginUpkeep, is the same one fixed player (Ghirapur Orrery's
	// "that player draws three cards", #8581).
	FootprintDrawStepPlayerDraws FootprintKind = "draw_step_player_draws"
	// FootprintLeaverControllerDraws: the player who controlled the
	// permanent whose leaving the battlefield triggered the item, as it
	// last existed (its Trigger.Event on an EventLTB, LastKnownController,
	// CR 603.10a), draws N cards (Takenuma's "its controller draws a
	// card", #8089). One player fixed by the triggering event, as for
	// FootprintDrawStepPlayerDraws, read only while the event names that
	// player and they are in the game.
	FootprintLeaverControllerDraws FootprintKind = "leaver_controller_draws"
	// FootprintLeaverControllerLosesLife: the same player, the one who
	// controlled the departing permanent as it last existed, loses N
	// life (Massacre Wurm's "that player loses 2 life", Archfiend of the
	// Dross's "its controller loses 2 life", #8295). Read only from a
	// stamped exit and while that player is in the game.
	FootprintLeaverControllerLosesLife FootprintKind = "leaver_controller_loses_life"
	// FootprintLeaverOpponentsDraw and FootprintLeaverOpponentsGainLife:
	// each opponent of that same player, the one who controlled the
	// departing permanent as it last existed, draws N cards or gains N
	// life (Bounty Board's "each of its controller's opponents draws a
	// card and gains 2 life", #9897). Read only from a stamped exit and
	// while that player is in the game.
	FootprintLeaverOpponentsDraw     FootprintKind = "leaver_opponents_draw"
	FootprintLeaverOpponentsGainLife FootprintKind = "leaver_opponents_gain_life"
	// FootprintUpkeepPlayerLosesLife: the player whose upkeep triggered
	// the item, its Trigger.Event.Actor on an EventBeginUpkeep, loses N
	// life (Persistent Constrictor's "they lose 1 life", #8536). One
	// player fixed by the triggering event, as for
	// FootprintDrawStepPlayerDraws, read only while that player is in the
	// game. Life loss named to no damage source, like
	// FootprintLoseLifeEachOpponent.
	FootprintUpkeepPlayerLosesLife FootprintKind = "upkeep_player_loses_life"
	// FootprintBlockedDefenderLosesLife: the player who is the actor of
	// the item's triggering EventBecomesBlocked, the attacker's defending
	// player, loses N life (afflict's "defending player loses N life",
	// CR 702.130a, and Vedalken Ghoul's, #8693). One player fixed by the
	// triggering event, as for FootprintUpkeepPlayerLosesLife, read only
	// while that player is in the game. Life loss named to no damage
	// source, like FootprintLoseLifeEachOpponent.
	FootprintBlockedDefenderLosesLife FootprintKind = "blocked_defender_loses_life"
	// FootprintCasterDraws: the player who cast the spell that triggered
	// the item, its Trigger.Event.Actor on an EventCast, draws N cards
	// (Coal Hill School's "that player draws a card", #8089). One player
	// fixed by the triggering event, as for FootprintDrawStepPlayerDraws,
	// read only while the event is a cast and that player is in the game.
	// The player who played the land that triggered it, the Actor of a
	// Played EventZoneMove, is the same one fixed player (Horn of Greed's
	// "that player draws a card", #9070).
	FootprintCasterDraws FootprintKind = "caster_draws"
	// FootprintDamagerControllerDraws: the player whose creatures dealt
	// the triggering combat damage, its Trigger.Event.Actor on an
	// EventDealDamage, draws N cards (Nelly Borca, Impulsive Accuser's
	// "the controller of those creatures … draw a card", #8577). One
	// player fixed by the triggering event, as for FootprintCasterDraws,
	// read only while the event is damage and that player is in the game.
	FootprintDamagerControllerDraws FootprintKind = "damager_controller_draws"
	// FootprintCounterOnSource: N counters of kind Counter on the item's
	// source, if it is still on the battlefield.
	FootprintCounterOnSource FootprintKind = "counter_on_source"
	// FootprintProliferate: the item's controller proliferates once
	// (CR 701.34a), choosing as it resolves among the permanents and
	// players with counters (#8464). It reads every counter on the board
	// and on every player, and writes the ones chosen: each permanent
	// with a counter now is written, and the set is read
	// (triggerAccess.counterSetReads). The step is refused while a
	// counter it could add has a rule of its own: poison on a player, a
	// -1/-1 counter (or a toughness-lowering one) or a lore counter on a
	// permanent, or charge counters on a Spacecraft.
	FootprintProliferate FootprintKind = "proliferate"
	// FootprintWardTax: "counter that spell or ability unless its
	// controller pays {N}" (ward {N}, CR 702.21a), read off the row's
	// declared ManaTax rather than a Do step (#8342, wardTaxAccessLocked).
	// The item writes the spell or ability its triggering event names and
	// spends the mana of the player who controls it.
	FootprintWardTax FootprintKind = "ward_tax"
	// FootprintPayerMayPayTax: the player the item's triggering event
	// names may pay the fixed generic mana in ManaCost as the item
	// resolves, and the steps after it are what happens if they don't
	// (Smothering Tithe's "that player may pay {2}. If the player doesn't,
	// you create a Treasure token", #8736, ADR 0018's amendment of
	// 2026-12-27). Read off the row's declared ManaTax
	// (declinedTaxAccessLocked). The payer decides, so the item is
	// optional with the payer as its chooser.
	FootprintPayerMayPayTax FootprintKind = "payer_may_pay_tax"
	// FootprintDoubleCountersOnSource: as many counters of kind Counter
	// on the item's source as it has as the item resolves, if it is still
	// on the battlefield ("double the number of +1/+1 counters on this
	// creature", CR 701.10e; Mossborn Hydra's landfall, Primordial Hydra's
	// upkeep, #8377). The amount reads only the source's own counters, so
	// it touches what FootprintCounterOnSource touches: another item that
	// writes or reads the source still asks. The counters are placed as
	// any counter is, through the replacements that scale them.
	FootprintDoubleCountersOnSource FootprintKind = "double_counters_on_source"
	// FootprintCounterOnEachSubtype: N counters of kind Counter on each
	// creature the item's controller controls with subtype Subtype, as
	// the source's text names it (CR 612.2), read as the item resolves
	// (Cordial Vampire's "put a +1/+1 counter on each Vampire you
	// control", #8298). The creatures are read through the layers, and
	// the set changes with any permanent another item puts onto the
	// battlefield under that player.
	FootprintCounterOnEachSubtype FootprintKind = "counter_on_each_subtype"
	// FootprintCounterOnEachCreature: N counters of kind Counter on each
	// creature the item's controller controls, read as the item resolves
	// (Cathars' Crusade's "put a +1/+1 counter on each creature you
	// control", #8341). FootprintCounterOnEachSubtype without the subtype:
	// the creatures are read through the layers, and the set changes with
	// any permanent another item puts onto the battlefield under that
	// player.
	FootprintCounterOnEachCreature FootprintKind = "counter_on_each_creature"
	// FootprintKeywordsOnYourCreatures: each creature the item's
	// controller controls as it resolves gains Keywords until end of turn
	// (Ten Wizards Mountain's "creatures you control gain flying until end
	// of turn", #8089): one layer-6 record over the set locked in then
	// (CR 611.2c), and no event. Only keywords that nothing reads between
	// two resolutions are described (combatOnlyGrantKeywords); the rules
	// for what may stand beside it are in trigger_keyword_grant.go.
	FootprintKeywordsOnYourCreatures FootprintKind = "keywords_on_your_creatures"
	// FootprintCounterOnTargets: N counters of kind Counter on the first
	// card among the item's targets still legal as it resolves (CR
	// 608.2b), if it is on the battlefield (Strixhaven Rivalry's and Ten
	// Wizards Mountain's "put a +1/+1 counter on up to one target
	// creature", #8089). FootprintCounterOnSource for a chosen target:
	// each card target is read and, while on the battlefield, written (so
	// it also describes "on each of them", Heroic Feast, #8817),
	// and the placement emits EventCounterPlaced. With no target chosen
	// the item does nothing. The counters are placed as any counter is,
	// through the replacements that scale them.
	FootprintCounterOnTargets FootprintKind = "counter_on_targets"
	// FootprintExileTargets: exile the card the item targets, or each card
	// a delayed trigger lists that is on the battlefield. A commander is
	// refused (addExileTargetsLocked, #9122).
	FootprintExileTargets FootprintKind = "exile_targets"
	// FootprintDestroyTargets: destroy the permanent the item targets
	// (Bladegriff Prototype's "destroy target nonland permanent of that
	// player's choice that one of your opponents controls", #8487). The
	// target is written while it is on the battlefield; a nontoken card
	// goes to its owner's graveyard, so the step touches that player's
	// cards, and the move emits a zone move, a departure and an unattach.
	// An indestructible target is not destroyed (CR 702.12b), which does
	// less than the step declares. A target with a regeneration shield is
	// refused: the shield taps it and removes it from combat instead (CR
	// 701.19c), which the step does not describe.
	FootprintDestroyTargets FootprintKind = "destroy_targets"
	// FootprintDamageSubject: the item's source deals N damage to the
	// permanent whose entering triggered the item (its Trigger.Object on
	// an EventETB), if it is still that object on the battlefield
	// (Marauding Raptor's "this creature deals 2 damage to it", #8487).
	// FootprintCounterOnSubject's object: it is read, and written while
	// it is there. The damage emits EventDealDamage. Where it is lethal
	// (footprintDamageMayKillLocked) it destroys the object as
	// state-based actions follow (CR 704.5g, CR 704.5h), so the step
	// also emits that departure's kinds and touches its owner's cards. The source is read as a
	// damage step's source is: damage that does more than mark damage
	// (infect, wither) is refused, and lifelink's gain is declared. So is a subject with
	// a regeneration shield. The subject's characteristics are read
	// through the layers (charReads): its toughness says whether it
	// dies, and a rider may read its types.
	FootprintDamageSubject FootprintKind = "damage_subject"
	// FootprintSacrificeTargets: its controller sacrifices each permanent
	// the item lists that they still control (a delayed "sacrifice it at
	// the beginning of the next end step", #8038). A nontoken card goes to
	// its owner's graveyard, so the step touches that player's cards.
	FootprintSacrificeTargets FootprintKind = "sacrifice_targets"
	// FootprintSacrificeSource: the controller may have to sacrifice the
	// item's source, on what the item's own earlier steps found (Demonic
	// Covenant's "if two cards that share all their card types were
	// milled this way, sacrifice this enchantment", #8617). Declared as
	// if it happened: only the permanent they still control is written.
	FootprintSacrificeSource FootprintKind = "sacrifice_source"
	// FootprintReturnToHandTargets: each card the item lists that is on
	// the battlefield or in a graveyard goes to its owner's hand (a
	// delayed "return it to its owner's hand at the beginning of the next
	// end step": Ilharg's, Greasefang's, The Locust God's, #8216). A
	// token that leaves the battlefield ceases to exist (CR 111.7), so
	// only a nontoken card touches its owner's cards.
	FootprintReturnToHandTargets FootprintKind = "return_to_hand_targets"
	// FootprintReturnExiled: each card the item lists that is still in
	// exile returns to the battlefield under its owner's control, all of
	// them as one entry (a flicker's delayed "return the exiled card at
	// the beginning of the next end step", CR 603.7, #8039).
	// WithCounters marks the return that gives each creature or
	// planeswalker an additional counter (Semester's End).
	FootprintReturnExiled FootprintKind = "return_exiled"
	// FootprintReturnSourceFromGraveyard: the item's own card, if it is
	// still the graveyard object it became as it died, returns to the
	// battlefield under its owner's control with one counter of kind
	// Counter (undying, persist and oildying, CR 702.93a, CR 702.79a,
	// #8284). The intervening "if" reads the departed permanent's
	// last-known counters, which nothing can change. The card's own "When
	// this enters" triggers are read as part of the return
	// (dies_return_entry_footprint.go, #8297).
	FootprintReturnSourceFromGraveyard FootprintKind = "return_source_from_graveyard"
	// FootprintReturnFromGraveyard: each card the item lists that is
	// still in a graveyard returns to the battlefield under its owner's
	// control (Agyrem's delayed "return it to the battlefield under its
	// owner's control at the beginning of the next end step", CR 603.7,
	// #8089). The card leaves its owner's graveyard, so the step touches
	// that player's cards, and its entry is read as a flicker's return is
	// (returningCardInertLocked): a card that brings anything another
	// item can feel leaves the item undescribed. A Counter names a
	// counter each card enters with (Mirko, Obsessive Theorist's
	// finality counter, #10099).
	FootprintReturnFromGraveyard FootprintKind = "return_from_graveyard"
	// FootprintScheduleForEventCard: one delayed trigger is created
	// naming the card the item's triggering EventLTB moved, if that card
	// is still in a graveyard and not a token (Agyrem's "return it ... at
	// the beginning of the next end step", CR 603.7a, #8089). Creating it
	// emits no event and changes no object, player or zone; the step
	// reads the card, so another item that moves or changes it ties with
	// it. The delayed trigger it leaves is ordered on its own when it
	// triggers, so the order two of them were created in never shows.
	FootprintScheduleForEventCard FootprintKind = "schedule_for_event_card"
	// FootprintScheduleForObject: one delayed trigger is created about the
	// object the item names in Params.Object, whatever has become of it
	// (decayed's "sacrifice it at end of combat", CR 702.147a, CR 603.7a,
	// #8656). Creating it reads nothing, emits no event and changes no
	// object, player or zone, so the step touches nothing. The delayed
	// trigger is ordered on its own when it triggers, and finds the object
	// then, so the order two of them were created in never shows.
	FootprintScheduleForObject FootprintKind = "schedule_for_object"
	// FootprintExileEventAttacker: the creature the item's triggering
	// EventAttack names (Trigger.Event.CardID) is exiled, and once it is
	// in exile one delayed trigger is created naming it, to return it
	// under its owner's control at that player's next declare attackers
	// step (Math is for Blockers' "exile it. Return it to the battlefield
	// ... at the beginning of that player's next declare attackers step",
	// CR 603.7a, #8089). The exile is FootprintExileTargets' for that one
	// card: it is read and written, and the move emits a zone move, a
	// departure and an unattach. Creating the delayed trigger emits
	// nothing and changes nothing else; it is ordered on its own when it
	// triggers, so the order two of them were created in never shows. A
	// card no longer on the battlefield as the batch is read touches its
	// owner's cards too, since the exile takes it from any zone.
	FootprintExileEventAttacker FootprintKind = "exile_event_attacker"
	// FootprintKeywordOnSubject: the permanent whose entering triggered
	// the item (its Trigger.Object on an EventETB) gains keywords until
	// end of turn, a layer-6 record pinned to that object, if it is still
	// that object on the battlefield (Rapid Augmenter's "it gains haste
	// until end of turn", #8128). Registering the record emits no event.
	// On an EventAttack it is the declared attacker the event names
	// (Frontier Warmonger's menace, #8579).
	// The step writes the object, so anything else that touches it ties,
	// and markRulesLocked treats a rules-bearing one as it treats any
	// written object.
	FootprintKeywordOnSubject FootprintKind = "keyword_on_subject"
	// FootprintCounterOnSubject: N counters of kind Counter on the
	// permanent whose entering triggered the item (its Trigger.Object on
	// an EventETB), if it is still that object on the battlefield (Good-
	// Fortune Unicorn's "put a +1/+1 counter on that creature", The Great
	// Henge's "put a +1/+1 counter on it", #8439). FootprintKeywordOnSubject's
	// object with FootprintCounterOnSource's step: it writes that object,
	// so anything else that touches it ties, and it emits
	// EventCounterPlaced. The counters are placed as any counter is,
	// through the replacements that scale them.
	// On an EventTurnedFaceUp it is the permanent turned up, which gets
	// them only while it is a creature, so its types are read through the
	// layers (Salt Road Ambushers, #9070).
	FootprintCounterOnSubject FootprintKind = "counter_on_subject"
	// FootprintUntapSubject: the permanent whose entering triggered the
	// item (its Trigger.Object on an EventETB) is untapped, if it is still
	// that object on the battlefield (Amulet of Vigor's "untap it",
	// #8538). FootprintKeywordOnSubject's object with
	// FootprintUntapSource's step: it writes that object, so anything
	// else that touches it ties, and it emits EventUntapCard.
	FootprintUntapSubject FootprintKind = "untap_subject"
	// FootprintUntapCounteredYouControl: every permanent the item's
	// controller controls with a counter on it untaps (Xolatoyac, the
	// Smiling Flood, #8741). Each is read, and the set itself is read
	// (triggerAccess.counteredUntapReads): an item that puts a counter on
	// another of that player's permanents adds to it. Only a tapped one is
	// written, with an EventUntapCard: an untapped permanent doesn't
	// untap (CR 701.26b), and an item that taps one first ties on the read.
	FootprintUntapCounteredYouControl FootprintKind = "untap_countered_you_control"
	// FootprintUntapNonlandYouControl: every nonland permanent the item's
	// controller controls untaps (Paradox Engine, #8833). Read and written
	// as FootprintUntapCounteredYouControl's are; the set is read
	// (triggerAccess.nonlandUntapReads), so a permanent that could enter
	// tapped under that player ties.
	FootprintUntapNonlandYouControl FootprintKind = "untap_nonland_you_control"
	// FootprintDamageCaster and FootprintCasterLosesLife: N damage to, or
	// N life lost by, the player who cast the triggering spell ("to that
	// player", Pyrostatic Pillar, #8833), read from the event's Actor.
	FootprintDamageCaster    FootprintKind = "damage_caster"
	FootprintCasterLosesLife FootprintKind = "caster_loses_life"
	// FootprintPumpTargets: each of the item's targets gets +N/+N until
	// end of turn, neither number negative (Silverquill Apprentice,
	// #8833). Recorded as a pump, like FootprintPumpObject.
	FootprintPumpTargets FootprintKind = "pump_targets"
	// FootprintReturnSourceToHand and FootprintTapSource: the item's
	// source goes to its owner's hand (Jackalope Herd), or is tapped
	// (Ogre Recluse, #8833), as FootprintReturnToHandTargets and
	// FootprintTapTargets do to a target.
	FootprintReturnSourceToHand FootprintKind = "return_source_to_hand"
	FootprintTapSource          FootprintKind = "tap_source"
	// FootprintUntapTargets: each of the item's targets untaps.
	FootprintUntapTargets FootprintKind = "untap_targets"
	// FootprintGainControlTargets: the item's controller gains control of
	// each of its targets still on the battlefield (Hideous Taskmaster's
	// "gain control of up to one target creature each opponent controls
	// until end of turn", #9958). addGainControlTargetsLocked says what is
	// refused.
	FootprintGainControlTargets FootprintKind = "gain_control_targets"
	// FootprintTapOrUntapTargets: the controller taps or untaps each of the
	// item's targets, choosing which as it resolves (Merrow Reejerey,
	// #8838). A choice, so read as a "you may".
	FootprintTapOrUntapTargets FootprintKind = "tap_or_untap_targets"
	// FootprintAlterTargets: each of the item's targets gains a keyword, a
	// restriction or another layer record until end of turn (Rhonas's
	// Monument's trample, #8833). Written, with no event.
	FootprintAlterTargets FootprintKind = "alter_targets"
	// FootprintLoot: the controller draws N cards, then discards a card
	// of their choice, or the other way round (Gale, Temporal Conduit,
	// #8833). See addLootLocked.
	FootprintLoot FootprintKind = "loot"
	// FootprintManifest: the controller manifests the top N cards of
	// their library (Primordial Mist, #8741): each enters face down as a
	// 2/2 creature with no name, subtypes or abilities (CR 701.40a, CR
	// 708.2a), so what the card is never matters to what watches it enter.
	// The library is touched beyond a draw, and its controller may look at
	// the card, so the step counts as one that reveals.
	FootprintManifest FootprintKind = "manifest"
	// FootprintImpulseExile: the controller exiles the top N cards of
	// their library and may play them for a while (impulse draw: Stella
	// Lee, Wild Card's "exile the top card of your library; until the end
	// of your next turn, you may play that card", #8129). It touches that
	// library beyond a draw from its top, so a draw, mill, scry, surveil
	// or another impulse exile of the same library ties with it; it moves
	// cards to exile, which a zone-move watcher sees; and the play
	// permission it stamps names only the cards it exiled, which no other
	// step reads.
	FootprintImpulseExile FootprintKind = "impulse_exile"
	// FootprintUntapSource: the item's source untaps, if it is still on
	// the battlefield and still the object that triggered (Thermo-
	// Alchemist's "whenever you cast an instant or sorcery spell, untap
	// this creature", #8151). It writes the source, as
	// FootprintCounterOnSource does, and emits EventUntapCard when the
	// source was tapped (CR 701.26b: an untapped permanent does not
	// untap).
	FootprintUntapSource FootprintKind = "untap_source"
	// FootprintRestrictSource: the item's source gets a combat
	// restriction until end of turn ("this creature can't be blocked this
	// turn", Rapid Augmenter, #8578), if it is still on the battlefield. A
	// write of the source alone: registering the record emits no event,
	// the argument FootprintPumpSource makes (#7817).
	FootprintRestrictSource FootprintKind = "restrict_source"
	// FootprintKeywordOnSource: the item's source gains or loses keywords
	// until end of turn, a layer-6 record pinned to it, if it is still on
	// the battlefield (Snapping Creeper's "this creature gains vigilance
	// until end of turn", Shoal Serpent's "loses defender", #8724). The
	// access FootprintRestrictSource declares: a write of the source
	// alone, and registering the record emits no event. Anything that
	// reads or writes the source ties with it, and a static reading
	// characteristics sees the write.
	FootprintKeywordOnSource FootprintKind = "keyword_on_source"
	// FootprintGrantTargets: each chosen target still on the battlefield
	// gains subtypes and abilities, by one record pinned to it
	// (Clavileño, First of the Blessed: "becomes a Demon in addition to
	// its other types. It gains …", #8572), or only Keywords until end of
	// turn (#8817). A write of each target:
	// registering the record emits no event.
	FootprintGrantTargets FootprintKind = "grant_targets"
	// FootprintSacrificeSourceUnlessEscaped: the item's controller
	// sacrifices the item's source if they still control it and it did
	// not escape (Uro, Phlage: "sacrifice it unless it escaped", #8572).
	// How the source was cast is fixed (CR 400.7d), so for one that
	// escaped the step does nothing in any order.
	FootprintSacrificeSourceUnlessEscaped FootprintKind = "sacrifice_source_unless_escaped"
	// FootprintPutLandFromHand: the item's controller may put a land card
	// from their hand onto the battlefield, picked as the item resolves
	// (Uro, #8572). Read off the lands in that player's hand and library
	// together (put_land_footprint.go).
	FootprintPutLandFromHand FootprintKind = "put_land_from_hand"
	// FootprintReturnLandYouControl: the item's controller returns a land
	// they control, picked as the item resolves, to its owner's hand
	// (Simic Growth Chamber, #8572).
	FootprintReturnLandYouControl FootprintKind = "return_land_you_control"
	// FootprintTapTargets: each chosen target still on the battlefield
	// is tapped and doesn't untap during its controller's next untap step
	// (Junk Winder, #8578). A write of each target, and an EventTapCard
	// (CR 701.26a: one already tapped does not become tapped and emits
	// nothing). A face-down target is refused: a tap can turn one face
	// up (Illusionary Mask, #6219).
	FootprintTapTargets FootprintKind = "tap_targets"
	// FootprintUntapLandsYouControl: every land the item's controller
	// controls untaps (Sword of Feast and Famine's "you untap all lands
	// you control", #8346). Each such land is read and written, and the
	// set itself is read (triggerAccess.landSetReads): an item that can
	// put a permanent onto the battlefield under that player asks, as
	// FootprintCounterOnEachCreature's does. It emits EventUntapCard for
	// each land that was tapped (CR 701.26b).
	//
	// Only a tapped land is written, for the reason
	// FootprintUntapCounteredYouControl gives.
	FootprintUntapLandsYouControl FootprintKind = "untap_lands_you_control"
	// FootprintDamagedPlayerDiscards: the player the triggering damage
	// was dealt to, the item's Trigger.Event.Target on an
	// EventDealDamage, discards N cards of their choice (Sword of Feast
	// and Famine's "that player discards a card", #8346). That player's
	// hand and graveyard are touched beyond a draw, so a draw, mill or
	// discard of theirs in the same batch asks. The check reads it only
	// while every card in that player's hand and library is one a
	// discard moves to the graveyard and nothing more
	// (discardPoolInertLocked): a card with madness, a discard
	// replacement or an ability that works from a hidden zone, or one
	// the engine doesn't run, keeps the prompt. The hand and library are
	// read together, so whether the prompt appears says nothing about
	// which of the player's hidden cards is in their hand.
	FootprintDamagedPlayerDiscards FootprintKind = "damaged_player_discards"
	// FootprintDamageTargetPlayer: the item's source deals N damage to
	// its chosen target, read only while that target is a player still
	// in the game (Sword of Fire and Ice's "2 damage to any target",
	// #8346). A card target keeps the prompt: damage to a creature or a
	// planeswalker can destroy it, which the step does not describe. The
	// same damage-source questions as FootprintDamageEachOpponent.
	FootprintDamageTargetPlayer FootprintKind = "damage_target_player"
	// FootprintExileDeadCardWithSource: the card whose death triggered the
	// item (Trigger.Event.CardID on an EventLTB) is exiled from its
	// graveyard with the item's source, and every other card exiled with
	// that source goes to its owner's graveyard (Mimic Vat's "you may
	// exile that card. If you do, return each other card exiled with
	// Mimic Vat to its owner's graveyard", #8298). The dead card, the
	// source and every card now exiled with it are read and written, so
	// two such items of one source tie on it: which card stays exiled
	// depends on the order. The graveyards of the dead card's owner and
	// of each returned card's owner are touched beyond a draw.
	FootprintExileDeadCardWithSource FootprintKind = "exile_dead_card_with_source"
	// FootprintExileDiscardedCard: the card whose discard triggered the
	// item (Trigger.Event.CardID on an EventDiscardCard) is exiled from
	// its graveyard, linked to the item's source, if it is still the
	// object that was discarded (Bag of Holding's and Currency
	// Converter's "exile that card from your graveyard", #8508). The card
	// and the source are read, the card is written while it is in a
	// graveyard, and so is the source while it is on the battlefield: two
	// such items of one discard tie on the card, since the first to
	// resolve takes it and links it to its own source. The card's
	// owner's graveyard is touched beyond a draw, so a reader of
	// graveyards ties. An exiled graveyard card was already public, so
	// the step reveals nothing.
	FootprintExileDiscardedCard FootprintKind = "exile_discarded_card"
	// FootprintDamagedPlayerMills: the player the triggering damage was
	// dealt to, the item's Trigger.Event.Target on an EventDealDamage,
	// mills N cards (Sword of Body and Mind's "that player mills ten
	// cards", #8379). It is FootprintMill for that player: their library
	// and graveyard are touched beyond a draw, the cards reach a graveyard
	// from the library, and a milled card is public, so footprintReveals
	// counts the step.
	FootprintDamagedPlayerMills FootprintKind = "damaged_player_mills"
	// FootprintTargetPlayerMills: the item's first player target mills N
	// cards (Selhoff Occultist's "target player mills a card", #8726). It
	// is FootprintDamagedPlayerMills for a chosen player: the target is
	// fixed as the item is put on the stack, so no
	// other item in the batch can change who mills. An item with no
	// player target is refused.
	FootprintTargetPlayerMills FootprintKind = "target_player_mills"
	// FootprintDraw: the controller draws N cards.
	FootprintDraw FootprintKind = "draw"
	// FootprintMill: the controller mills N cards.
	FootprintMill FootprintKind = "mill"
	// FootprintMillEachOpponent: each opponent of the item's controller
	// still in the game mills N cards, one at a time in APNAP order
	// (Ruin Crab's "each opponent mills three cards", #8159). The same
	// step as FootprintMill, for each of those players' libraries and
	// graveyards instead of the controller's.
	FootprintMillEachOpponent FootprintKind = "mill_each_opponent"
	// FootprintScry and FootprintSurveil: the controller scries or
	// surveils N, with nothing hanging off the result.
	FootprintScry    FootprintKind = "scry"
	FootprintSurveil FootprintKind = "surveil"
	// FootprintEnergy: the controller gets N energy counters.
	FootprintEnergy FootprintKind = "energy"
	// FootprintPlayerCounter: the controller gets N counters of the kind
	// in Counter, a player counter with no rule of its own (S9-06: acorn
	// counters, "you get {A}"; experience counters, #8033). Never poison:
	// a state-based action reads that.
	FootprintPlayerCounter FootprintKind = "player_counter"
	// FootprintCreateToken: the controller creates N copies of Token.
	FootprintCreateToken FootprintKind = "create_token"
	// FootprintCreateTokenCopyOfSource: the controller creates one token
	// that is a copy of the item's source, as it is or as it last existed
	// (CR 707.2, CR 608.2h), except it's 1/1: offspring's "create a 1/1
	// token copy of it" (CR 702.175a, #8488). The check reads the copy's
	// definition as it reads a token template's, with two allowances. A
	// "When this enters" row of the copy (TriggeredAbility.Enters) fires
	// on the token's own entry and goes on the stack above the rest of the
	// batch, so it always resolves right after this item: its steps are
	// folded into this item's, from the short list foldableTokenEntryStep
	// allows. A row that fires only on the token's own death is read as a
	// template's is (#8409), and any other row that triggers from the
	// battlefield as a token keyword trigger is: by the events it watches,
	// which a batch that causes one keeps asking about. Its own printed
	// offspring row (OnlyIfCast) never fires. A static that only grants
	// keywords nothing reads between two resolutions is read by
	// trigger_keyword_grant.go. Anything else the copy carries, another
	// static, a replacement other than its own entry's, a state trigger,
	// or text the engine leaves to the table, keeps the batch asking, and
	// so does a legendary source.
	FootprintCreateTokenCopyOfSource FootprintKind = "create_token_copy_of_source"
	// FootprintCreateTokenCopyOfTarget: the controller creates one token
	// that is a copy of the item's first card target. With TokenAttacking
	// it is tapped and attacking what its controller chooses as it
	// resolves (CR 508.4; Satya, Aetherflux Genius, #8489, #9067), a
	// choice read as attackPick. Without, it enters attacking nothing
	// (Octomancer's end step, #8498). The copy is read exactly
	// as FootprintCreateTokenCopyOfSource reads its own, off the target's
	// copiable values, and refused for the same definitions; a creature
	// target whose printed toughness is 0 or less is refused too, since the
	// copy would die as it enters (CR 704.5f). With no target, or one that has left
	// the battlefield, no token is made (CR 608.2b). With Subtype set it
	// makes two copies, entering together, when the target has that
	// subtype as the item resolves (Hazel of the Rootbloom's "If that token
	// is a Squirrel, instead create two tokens that are copies of it",
	// #9883): the target's characteristics are read through the layers.
	FootprintCreateTokenCopyOfTarget FootprintKind = "create_token_copy_of_target"
	// FootprintCreateTokenCopyOfSubject: one token that is a copy of the
	// permanent whose entering triggered the item (its Trigger.Object on
	// an EventETB), made for that permanent's controller (Isle of
	// Vesuva's "whenever a nontoken creature enters, its controller
	// creates a token that's a copy of that creature", #8089). The copy
	// is read exactly as FootprintCreateTokenCopyOfSource reads its own,
	// off the subject's copiable values, and refused for the same
	// definitions. It is described only while the subject is that object
	// on the battlefield under the item's controller: a copy made for
	// another player, or from a creature already gone (CR 608.2h), is
	// refused, and so is a creature copy whose toughness is 0 or less (CR
	// 704.5f). The subject is read, so another item that changes it ties.
	FootprintCreateTokenCopyOfSubject FootprintKind = "create_token_copy_of_subject"
	// FootprintPayEnergy: "you may pay N {E}. If you do, <Paid>" (#8489),
	// asked and paid as the item resolves (CR 118.12). The controller's
	// energy is read and removed, so an item that changes it ties with the
	// payment: whether it can be paid is what the order decides. Paid is
	// the "if you do", read as if it always happens, the most the item can
	// do. The question is a "you may" like any other: another item that
	// could change what the controller knows when answering keeps the batch
	// asking (optionalOrderShows). It is one resolution, not a reflexive
	// trigger: targets were chosen as the item was put on the stack.
	FootprintPayEnergy FootprintKind = "pay_energy"
	// FootprintRemoveTimeCounterFromSource: one time counter is removed
	// from the item's source, a suspended card in exile (suspend's upkeep
	// tick, CR 702.62a, #8488). The card is read, and its counters
	// written; a card in exile bears no rules, so nothing else is. The
	// removal emits EventCounterPlaced. Refused unless the card is
	// suspended with two or more time counters: taking the last one
	// triggers its free cast (SuspendLastCounterTrigger), which the batch
	// would have to answer for. On a source on the battlefield it is
	// vanishing's upkeep removal (CR 702.63a, #10216), read by
	// addVanishingTickLocked.
	FootprintRemoveTimeCounterFromSource FootprintKind = "remove_time_counter_from_source"
	// FootprintRemoveCounterFromSource: N counters of kind Counter are
	// removed from the item's source, if it is still on the battlefield
	// (Arixmethes, Slumbering Isle's "you may remove a slumber counter
	// from it", #8616). The source is read and its counters written.
	// Refused for a counter with a rule of its own (inertCounterKind),
	// but for -1/-1 counters and +1/+1 counters (Purestrain Genestealer's
	// "you may remove a +1/+1 counter from it", #10099): taking a +1/+1
	// counter lowers the source's power and toughness by N, so it is
	// refused unless the source would survive that (plusCountersTakenSpareLocked).
	// Taking the last one of the kind can switch a static of the source's
	// (StaticAbility.WhileOwnCounter), so a batch whose items could take
	// it between them keeps asking (lastCounterTakenLocked).
	FootprintRemoveCounterFromSource FootprintKind = "remove_counter_from_source"
	// FootprintCopyTriggeringSpell: the controller copies the artifact or
	// creature spell whose casting triggered the item, except the copy is
	// a creature with the power in N and the subtype in Subtype in
	// addition to its other types (Salinae, the Ocean Mother, #8616). The
	// copy goes on the stack above the rest of the batch, so it always
	// resolves right after this item, into a token (CR 707.10f, CR
	// 608.3f): the step is read as creating that token, under the rules
	// FootprintCreateTokenCopyOfSource reads its copy by, and it emits
	// EventSpellCopied and EventResolve too. Refused for a spell with targets, a spliced or
	// face-down one, one that can't be copied, and a legendary one whose
	// token could meet the legend rule.
	FootprintCopyTriggeringSpell FootprintKind = "copy_triggering_spell"
	// FootprintReflexiveIfSourceCounters: "When you do, if this has N or
	// more <Counter> counters on it, …" (Earthbender Ascension's landfall,
	// #8576): a reflexive trigger (CR 603.12) with an intervening "if"
	// (CR 603.4) on the item's own source, made only if the source has N
	// or more such counters once the item's earlier steps have put theirs
	// on it. While the source, with the counters this item's own
	// FootprintCounterOnSource steps add, holds fewer than N, the
	// reflexive trigger can't be made this resolution and the step does
	// nothing more. From N on it is made and resolves right after the
	// item; only a ReflexiveGrowsChosen step describes it (a +1/+1
	// counter and a keyword on a creature the controller chooses then),
	// any other is refused. The source is read, and the item is not
	// interchangeable with a copy of itself (ownReads), so any other item
	// that could put a counter on the source (a second landfall of the
	// same permanent, a proliferate) conflicts with it and the batch asks.
	FootprintReflexiveIfSourceCounters FootprintKind = "reflexive_if_source_counters"
	// FootprintInvestigate: the controller investigates N times
	// (CR 701.16a, #5425): a FootprintCreateToken of the Clue in Token,
	// and an EventInvestigate each time.
	FootprintInvestigate FootprintKind = "investigate"
	// FootprintMonarch: the controller becomes the monarch.
	FootprintMonarch FootprintKind = "monarch"
	// FootprintHeadChef: the controller becomes the head chef (S9-06).
	// Ordered against another designation change as the monarch is.
	FootprintHeadChef FootprintKind = "head_chef"
	// FootprintPumpSource: the item's source gets +N/+N until end of
	// turn, a layer-7c record pinned to that object, if it is still the
	// object that triggered and still on the battlefield. Declared for
	// an engine keyword trigger's body (keyedBodyFootprints): prowess
	// (#3013); and by the catalog primitive effects.ThisGetsUntilEOT,
	// "this creature gets +N/+M until end of turn" with neither value
	// negative (#7817). N is the power bonus; the check reads neither.
	FootprintPumpSource FootprintKind = "pump_source"
	// FootprintPumpObject: the object the item names in Params.Object,
	// fixed as it triggered by instance ID and object epoch, gets +N/+N
	// until end of turn, a layer-7c record pinned to it, if it is still
	// that object on the battlefield (CR 400.7). Declared for exalted's
	// body (keyedBodyFootprints): "that creature gets +1/+1 until end of
	// turn" for the creature that attacked alone (trig60). The step also
	// reads the item's source, which names the record.
	FootprintPumpObject FootprintKind = "pump_object"
	// FootprintEvolve: CR 702.100a's "if that creature's power is greater
	// than this creature's power and/or that creature's toughness is
	// greater than this creature's toughness, put a +1/+1 counter on this
	// creature" (resolveEvolve, #8648). The intervening "if" (CR 603.4)
	// reads both creatures through the layers as the item resolves: the
	// one that entered (Trigger.Object), live or as it last existed, and
	// the item's source. The counter goes on the source while it is on
	// the battlefield, through the counter window, and EventEvolved
	// follows it (CR 702.100b). Another item that changes either
	// creature, or that a static reading their power and toughness sees,
	// makes the order show; so do two evolve triggers on one creature,
	// each of which changes what the other compares.
	FootprintEvolve FootprintKind = "evolve"
	// FootprintDoubleSourcePower: the item's source gets +X/+0 until end
	// of turn, X its power as the item resolves ("double this creature's
	// power", CR 701.10b; Devilish Valet, #7836), if it is still the
	// object that triggered and still on the battlefield. A pump of the
	// source, as FootprintPumpSource is, that also reads the source's
	// power through the layers.
	FootprintDoubleSourcePower FootprintKind = "double_source_power"
	// FootprintCondition: an intervening "if" re-checked as the item
	// resolves (CR 603.4). It changes nothing and emits nothing; it
	// declares the state its condition (Cond) reads, and the other steps
	// of the footprint are what the item does when the condition holds
	// (#3033). Every step a condition guards is declared as if it runs,
	// the conservative reading of "maybe".
	FootprintCondition FootprintKind = "condition"
	// FootprintAddMana: N mana is added to the item's controller's mana
	// pool (Lotus Cobra's landfall "add one mana of any color", a
	// triggered ability that uses the stack, CR 605.1b, #8463). The mana
	// stays in that pool until the step ends (CR 106.4), and every item
	// of a batch resolves within one step, so the step writes only that
	// player's pool, which no described step reads or spends. Each mana
	// emits EventManaAdded, which the reactor rule reads. ManaPick marks
	// mana whose colour its controller picks as the item resolves: a
	// choice, so an item that shows that player a hidden card (a draw, a
	// mill, an impulse exile) still ties with it, since the pick made
	// after the card is seen can follow it.
	FootprintAddMana FootprintKind = "add_mana"
	// FootprintEventAttackerDamagesController: the creature the item's
	// triggering EventAttack names (Trigger.Event.CardID) deals N damage
	// to its own controller (Vengeful Ancestor's "that creature deals 1
	// damage to its controller", #8461). Read only while that creature is
	// on the battlefield and its controller is in the game: the creature
	// is the damage source, read as FootprintDamageController reads the
	// item's source, and its controller's life goes down.
	FootprintEventAttackerDamagesController FootprintKind = "event_attacker_damages_controller"
	// FootprintExileBottomEachOpponent: the bottom card of each opponent's
	// library is exiled face down, and the item's controller may cast it
	// while it stays exiled (Arvinox, the Mind Flail's end step, #8461).
	// Each opponent's library is touched beyond a draw, as an impulse
	// exile touches its controller's (FootprintImpulseExile), and the
	// step counts as showing its controller a hidden card.
	FootprintExileBottomEachOpponent FootprintKind = "exile_bottom_each_opponent"
	// FootprintDamagedPlayerExilesTop: the top card (the top N, when N is
	// set) of the library of the player the triggering damage was dealt to
	// (the item's Trigger.Event.Target on an EventDealDamage) is exiled, and
	// the item's controller may play it (Gonti, Canny Acquisitor;
	// Dream-Thief's Bandana; #8545, face down. Fallen Shinobi; #8742, face
	// up and two cards). It is FootprintExileBottomEachOpponent
	// for that one player and their top card: their library is touched
	// beyond a draw, so a draw, mill, manifest or another exile of it ties
	// with the step, and the card moves to exile. The card is seen by the
	// item's controller or the whole table, so the step isn't in
	// footprintReveals' list.
	FootprintDamagedPlayerExilesTop FootprintKind = "damaged_player_exiles_top"
	// FootprintNextSpellPromise: the item's controller gets a promise
	// about the next spell they cast this turn (Mycosynthwave's "the next
	// spell you cast this turn has affinity for artifacts", #8581). The
	// promise is a player static read only as that player casts a spell
	// (CR 601.2f), and no described step casts one. It changes no object,
	// life total, hand, library or graveyard, and emits no event; two of
	// them both apply to the next spell, whichever was granted first.
	FootprintNextSpellPromise FootprintKind = "next_spell_promise"
	// FootprintReturnTargetByExperience: the item's chosen card in its
	// controller's graveyard returns to the battlefield if its mana value
	// is at most the controller's experience counters, and to its owner's
	// hand otherwise (Meren of Clan Nel Toth's end step, #8581). Where it
	// goes is read as the item resolves, so the step reads the
	// controller's experience counters: another item that gives a player
	// counters, or proliferates, ties with it. The return to the
	// battlefield is FootprintReturnFromGraveyard's; the return to hand is
	// FootprintReturnToHandTargets' graveyard leg.
	FootprintReturnTargetByExperience FootprintKind = "return_target_by_experience"
)

// FootprintCond names the state an intervening "if" reads (#3033). The
// check reads each one as addConditionReadLocked says, and nothing else:
// a condition joins only with the argument made there for what can
// change it while the batch resolves.
type FootprintCond string

const (
	// FootprintCondLifeGained: the item's controller gained N or more
	// life this turn (The Gaffer). The turn's tally only rises.
	FootprintCondLifeGained FootprintCond = "life_gained"
	// FootprintCondLifeLost: the item's controller lost N or more life
	// this turn (Lunar Convocation's Bat). The tally only rises.
	FootprintCondLifeLost FootprintCond = "life_lost"
	// FootprintCondOpponentLostLife: an opponent of the item's controller
	// lost life this turn (Arrogant Outlaw). Each turn tally only rises.
	FootprintCondOpponentLostLife FootprintCond = "opponent_lost_life"
	// FootprintCondCardsDrawn: the item's controller drew N or more cards
	// this turn (Lake-town Toymaker). The turn's tally only rises.
	FootprintCondCardsDrawn FootprintCond = "cards_drawn"
	// FootprintCondCreatureDied: a creature died under the item's
	// controller's control this turn (Faramir). The tally only rises.
	FootprintCondCreatureDied FootprintCond = "creature_died"
	// FootprintCondAnyCreatureDied: a creature died this turn under any
	// controller (Bulette's and Warlock Class's "if a creature died this
	// turn", S82). The
	// table-wide tally only rises.
	FootprintCondAnyCreatureDied FootprintCond = "any_creature_died"
	// FootprintCondEquipmentOrSpacecraftEntered: an Equipment or
	// Spacecraft entered the battlefield under the item's controller's
	// control this turn (Sulu, Space Swashbuckler). The turn's entry
	// tally only rises.
	FootprintCondEquipmentOrSpacecraftEntered FootprintCond = "equipment_or_spacecraft_entered"
	// FootprintCondPlaneswalkerEntered: a planeswalker entered the
	// battlefield under the item's controller's control this turn (Oath of
	// Liliana). The turn's entry tally only rises.
	FootprintCondPlaneswalkerEntered FootprintCond = "planeswalker_entered"
	// FootprintCondPermanentReturned: a permanent was put into the item's
	// controller's hand from the battlefield this turn (Miles O'Brien,
	// Transporter Ops). The turn's tally only rises.
	FootprintCondPermanentReturned FootprintCond = "permanent_returned"
	// FootprintCondCelebration: N or more nonland permanents entered the
	// battlefield under the item's controller's control this turn
	// (celebration, #5164). The turn's entry tally only rises.
	FootprintCondCelebration FootprintCond = "celebration"
	// FootprintCondArtifactSacrificed: the item's controller sacrificed
	// an artifact this turn (#5224). The turn's sacrifice tally only
	// rises.
	FootprintCondArtifactSacrificed FootprintCond = "artifact_sacrificed"
	// FootprintCondCitysBlessing: the item's controller has the city's
	// blessing, which is never lost once had (CR 702.131c).
	FootprintCondCitysBlessing FootprintCond = "citys_blessing"
	// FootprintCondTriggeringSpell: something of the triggering spell's
	// own, such as "if that spell's mana value is 5 or greater" (#8833),
	// which no described step changes (CastAmount).
	FootprintCondTriggeringSpell FootprintCond = "triggering_spell"
	// FootprintCondEnteredSubtype: a subtype of the object the item's
	// triggering event names, such as Oran-Rief Hydra's "If that land is
	// a Forest" (#8724). A read of that object, as it is (a step that
	// changes or moves it writes it), and a board read while a static on
	// the board can change subtypes.
	FootprintCondEnteredSubtype FootprintCond = "entered_subtype"
	// FootprintCondEnteredPower: the power of the object the item's
	// triggering event names is N or greater, read through the layers as
	// the item resolves, or as it last existed once it has left (Tribute to
	// the World Tree's "draw a card if its power is 3 or greater", #10346).
	// A read of that object and its characteristics (charReads), so a step
	// that changes or moves it conflicts, and so does a change a static on
	// the board could carry to it.
	FootprintCondEnteredPower FootprintCond = "entered_power"
	// FootprintCondNoSpellsCast: the item's controller cast no spells
	// this turn (Edgar). No step in the vocabulary casts a spell.
	FootprintCondNoSpellsCast FootprintCond = "no_spells_cast"
	// FootprintCondSpellsCast: the item's controller has cast N or more
	// spells this turn (Loan Shark's "if you've cast two or more spells
	// this turn"). The turn's cast tally only rises, and no step in the
	// vocabulary casts a spell.
	FootprintCondSpellsCast FootprintCond = "spells_cast"
	// FootprintCondNoSpellsCastFromHand: the item's controller cast no
	// spell from their hand this turn (#5235, Outlaws of Thunder
	// Junction). No step in the vocabulary casts a spell.
	FootprintCondNoSpellsCastFromHand FootprintCond = "no_spells_cast_from_hand"
	// FootprintCondNoCardsPlayedFromExile: the item's controller played
	// no card from exile this turn (#5482, Visions of Phyrexia). The
	// turn's tally only rises, and no step in the vocabulary casts a
	// spell or plays a land.
	FootprintCondNoCardsPlayedFromExile FootprintCond = "no_cards_played_from_exile"
	// FootprintCondCastSpellMV: the item's controller has cast a spell
	// with mana value N or greater this turn (Rhino, Barreling Brute).
	// No step in the vocabulary casts a spell.
	FootprintCondCastSpellMV FootprintCond = "cast_spell_mv"
	// FootprintCondMonarch: the item's controller is the monarch (Ginger).
	FootprintCondMonarch FootprintCond = "monarch"
	// FootprintCondInitiative: the item's controller has the initiative
	// (Passageway Seer, ADR 0203). No step in the vocabulary takes the
	// initiative; only an item with no footprint can, and such an item
	// already conflicts with everything.
	FootprintCondInitiative FootprintCond = "initiative"
	// FootprintCondNotStartingPlayer: the item's controller was not the
	// starting player (Radiant Smite, S82 GAP7 f096). The starting seat is
	// fixed before the first turn and nothing on the stack changes it, so
	// the read conflicts with nothing.
	FootprintCondNotStartingPlayer FootprintCond = "not_starting_player"
	// FootprintCondSource: a fact about the item's source object, such as
	// its counters (Runaway Steam-Kin's "fewer than three").
	FootprintCondSource FootprintCond = "source"
	// FootprintCondSourceSize: whether the item's source is a creature with
	// power or toughness below the item's own Params.Amount (increment, CR
	// 702.191a: the mana spent on the spell, frozen as it was cast), read
	// through the layers (#7455).
	FootprintCondSourceSize FootprintCond = "source_size"
	// FootprintCondBoard: a fact about the permanents on the battlefield,
	// read through the layers (a creature with power 4 or greater, three
	// artifacts, seven land names, thirty counters).
	// Never a life total or a hand: FootprintCondPlayers says those.
	FootprintCondBoard FootprintCond = "board"
	// FootprintCondLands: a fact about the lands the item's controller
	// controls and nothing else on the battlefield (Field of the Dead's
	// seven names, #8572). A narrower FootprintCondBoard.
	FootprintCondLands FootprintCond = "lands"
	// FootprintCondPlayers: a fact about players, a life total or a hand
	// size (Convalescent Care's "if you have 5 or less life"). The step's
	// PlayerReads say which, whose, and which way it has to move to break
	// the condition (#7660).
	FootprintCondPlayers FootprintCond = "players"
	// FootprintCondGraveyard: a fact about the cards in the item's
	// controller's graveyard (Walltop Sentries' "if there's a Lesson card
	// in your graveyard").
	FootprintCondGraveyard FootprintCond = "graveyard"
	// FootprintCondOpponents: how many opponents the item's controller has
	// (Chittering Witch's Rats, #9070). A player leaving the game is all
	// that changes it, so the read is of every other player still in it.
	FootprintCondOpponents FootprintCond = "opponents"
	// FootprintCondOwnResolutions: how many times the item's own row has
	// resolved this turn on its source object, this resolution counted
	// (Tannuk, Memorial Ensign's "if this is the second time this ability
	// has resolved this turn", #8534). Only that row resolving moves the
	// count: another item of the row in the batch is interchangeable with
	// this one (interchangeableItems), and a new one is put on the stack
	// only by an event the row watches, which the reactor rule reads. A
	// step that moves the source makes it a new object with a count of
	// its own (CR 400.7), so the read is of the source.
	FootprintCondOwnResolutions FootprintCond = "own_resolutions"
	// FootprintCondOwnResolutionsAtMost: the item's own row has resolved
	// N or fewer times this turn on its source object, this resolution
	// counted (Rose Room Treasurer's "if this is the first or second time
	// this ability has resolved this turn", #8534). The step's other
	// branch is not described, so the check reads the item only when the
	// count so far plus every item of the row in the batch is still N or
	// less (triggerOrderConflictLocked): then each of them resolves as
	// the guarded steps alone. It reads the source as
	// FootprintCondOwnResolutions does.
	FootprintCondOwnResolutionsAtMost FootprintCond = "own_resolutions_at_most"
	// FootprintCondOnceEachTurn: the item's source's controller has not
	// yet taken the item's once-each-turn action this turn (CR 603.2h's
	// "Do this only once each turn": Nykthos Paragon, #9977). The steps
	// after it are what the item does while the tally is unset; the item
	// writes the tally as it takes them. The tally is the engine's
	// per-object one (Game.InstructionDoneThisTurn), keyed on the object
	// the item came from and its stack label, so only another item of
	// the same row of the same object reads or writes it: two of those in
	// one batch tie (onceEachTurnTieLocked), and one beside other items
	// reads nothing they can change. A tally already set makes the item
	// do nothing in every order, which the described steps overstate.
	FootprintCondOnceEachTurn FootprintCond = "once_each_turn"
	// FootprintCondAttacked: the item's controller declared an attacker
	// this turn (raid: Fire Nation Raider).
	FootprintCondAttacked FootprintCond = "attacked"
	// FootprintCondFaceDownEntered: a permanent entered the battlefield
	// face down under the item's controller this turn (Tunnel Tipster).
	// The tally only rises within a turn.
	FootprintCondFaceDownEntered FootprintCond = "face_down_entered"
	// FootprintCondNoCombatDamageSinceLastTurn: the item's controller
	// has not been dealt combat damage since their last turn (Marchesa,
	// Resolute Monarch, #5652; Player.CombatDamagedSinceLastTurn).
	FootprintCondNoCombatDamageSinceLastTurn FootprintCond = "no_combat_damage_since_last_turn"
	// FootprintCondOpponentPermanentDealtExcessDamage: a creature or
	// planeswalker an opponent of the item's controller controlled was
	// dealt excess damage this turn (Rith, Liberated Primeval, #5663).
	// The tally only rises within a turn.
	FootprintCondOpponentPermanentDealtExcessDamage FootprintCond = "opponent_permanent_dealt_excess_damage"
	// FootprintCondDamagedByGiantWizardOrSpell: the permanent the item's
	// trigger event names was dealt damage this turn by a Giant, a Wizard
	// or a spell the item's controller controlled (Aegar, the Freezing
	// Flame, #5908). The damage record only grows within a turn.
	FootprintCondDamagedByGiantWizardOrSpell FootprintCond = "damaged_by_giant_wizard_or_spell"
	// FootprintCondPlusOneCounterPutOnYourPermanent: a +1/+1 counter was put
	// this turn on a permanent the item's controller controls (Fairgrounds
	// Trumpeter, #5908). The event log only grows within a turn.
	FootprintCondPlusOneCounterPutOnYourPermanent FootprintCond = "plus_one_counter_put_on_your_permanent"
)

// keyedBodyFootprints is the footprint of each engine keyword trigger
// whose item is keyed by its stack body rather than stamped with a
// catalog row (ADR 0018's #3013 amendment, sub-PR 3). The check looks
// an item up here by its Body the way it looks a stamped item's row up
// in the catalog. A body joins only with the argument the amendment
// makes for prowess, and with a case in
// TestKeyedBodyFootprintsDoOnlyWhatTheyDeclare, which resolves the real
// body and fails on anything it changes or emits outside the
// declaration.
var keyedBodyFootprints = map[string][]FootprintStep{
	// CR 702.108a: "this creature gets +1/+1 until end of turn"
	// (resolveProwess). It reads only whether its source is still the
	// object that triggered, writes only a +1/+1 pinned to it, and
	// registering the record emits no event.
	prowessPumpBody.key: {{Kind: FootprintPumpSource, N: 1}},
	// CR 702.83a: "that creature gets +1/+1 until end of turn"
	// (resolveExaltedLocked), for the lone attacker pinned in
	// Params.Object. It reads only whether that attacker is still the
	// same object on the battlefield, writes only a +1/+1 pinned to it,
	// and registering the record emits no event (trig60).
	exaltedPumpBody.key: {{Kind: FootprintPumpObject, N: 1}},
	// CR 702.121a: "it gets +1/+1 until end of turn for each opponent you
	// attacked with a creature this combat" (resolveMeleeLocked), for the
	// melee creature pinned in Params.Object. The count is read from this
	// combat's attack records, which no item on the stack adds to (a
	// creature put onto the battlefield attacking is no record) and which
	// keep a player who has left the game, so like exalted it reads only
	// whether that creature is still the same object on the battlefield
	// and writes only a +N/+N pinned to it (#8683). Melee beside battle
	// cry, or beside another described pump, then asks for no order.
	meleePumpBody.key: {{Kind: FootprintPumpObject, N: 1}},
	// CR 702.147a: decayed's "sacrifice it at end of combat"
	// (scheduleDecayedSacrificeLocked, #8656), keyed by its on-disk name.
	// It schedules the sacrifice even if the creature has already left.
	"decayed/schedule": {{Kind: FootprintScheduleForObject}},
	// CR 702.93a, CR 702.79a: "return it to the battlefield under its
	// owner's control with a +1/+1 [-1/-1] counter on it"
	// (resolveDiesReturn), and Hound of Urabrask's oildying (#8284).
	// Keyed by the bodies' on-disk names, which are never renamed: the
	// body values reach this map through the engine, an initialization
	// cycle. TestDiesReturnFootprintKeysNameTheirBodies pins them.
	"undying/return":  {{Kind: FootprintReturnSourceFromGraveyard, Counter: CounterPlusOne}},
	"persist/return":  {{Kind: FootprintReturnSourceFromGraveyard, Counter: CounterMinusOne}},
	"oildying/return": {{Kind: FootprintReturnSourceFromGraveyard, Counter: counterOilKind}},
	// CR 702.175a: offspring a permanent gave the spell (Zinnia, Valley's
	// Voice, #5428): "create a token that's a copy of it, except it's
	// 1/1" (effects' grantedOffspringTokenBody, an on-disk name pinned
	// by TestGrantedOffspringFootprintKeyNamesItsBody, #8488).
	"offspring/granted-token": {{Kind: FootprintCreateTokenCopyOfSource, N: 1}},
	// CR 702.62a: suspend's "at the beginning of your upkeep, if this card
	// is suspended, remove a time counter from it" (suspendTick), for a
	// card in exile with two or more (#8488).
	"suspend/tick": {{Kind: FootprintRemoveTimeCounterFromSource}},
	// CR 702.100a: evolve's "put a +1/+1 counter on this creature" if the
	// creature that entered is greater (resolveEvolve, #8648). It reads
	// both creatures and writes only a +1/+1 counter on its source.
	evolveGrowKey: {{Kind: FootprintEvolve}},
	// CR 702.74a: evoke's "when this permanent enters, if its evoke cost
	// was paid, its controller sacrifices it" (evokeSacrificeBody, keyed
	// by its on-disk name for the reason undying's is, #9881). The body
	// sacrifices only its own source, and does nothing for one that has
	// left or can't be sacrificed, so the step describes the most it
	// does. Mulldrifter's "draw two cards" beside its own evoke then
	// asks for no order. TestEvokeFootprintKeyNamesItsBody pins the key.
	"evoke/sacrifice": {{Kind: FootprintSacrificeSource}},
}

// KeyedBodyFootprint is the declared footprint of an engine keyword
// trigger's stack body, for tests.
func KeyedBodyFootprint(body string) []FootprintStep {
	return keyedBodyFootprints[body]
}

// KeyedFootprintBodies lists the bodies keyedBodyFootprints declares,
// for the conformance test.
func KeyedFootprintBodies() []string {
	out := make([]string, 0, len(keyedBodyFootprints))
	for k := range keyedBodyFootprints {
		out = append(out, k)
	}
	return out
}

// FootprintStep is one declared step: a kind and its constants. Every
// object and player it touches is relative to the resolving item (its
// controller, its source, its chosen targets), never a constant ID.
type FootprintStep struct {
	Kind FootprintKind
	N    int
	// Counter is the counter kind of a FootprintCounterOnSource or
	// FootprintCounterOnEachSubtype step, and the one each card of a
	// FootprintReturnFromGraveyard step enters with (#10099).
	Counter string
	// Keywords are what a FootprintKeywordsOnYourCreatures step grants.
	// On a FootprintGrantTargets step they mark one that gives its target
	// these keywords until end of turn and nothing else, so no subtype
	// (Spider-Man, Peter Parker's indestructible, #8817).
	Keywords []string
	// OnlyIfCast marks the step of a row that fires only for a permanent
	// whose spell was cast with a cost paid (printed offspring, CR
	// 702.175a): a token copy carries the row and it never fires, because
	// a token was not cast.
	OnlyIfCast bool
	// ByItsController marks a FootprintSacrificeTargets step whose
	// permanent is sacrificed by whoever controls it then, not by the
	// item's controller (Necromancy's and Animate Dead's "that creature's
	// controller sacrifices it", CR 701.21a; #10216). It is described only
	// while each listed permanent on the battlefield is the item's
	// controller's, where it is the plain step; otherwise it is refused.
	ByItsController bool
	// Subtype is the printed creature type a FootprintCounterOnEachSubtype
	// step or an AmountFromBoard step counts, before a text change (#8298),
	// or that narrows a FootprintPumpEachCreature step ("Human creatures
	// you control get +1/+0", #8852),
	// or the one that doubles a FootprintCreateTokenCopyOfTarget step's
	// copies (#9883).
	Subtype string
	// TokenKey is the catalog key of a FootprintCreateToken step's
	// template ("" for one with no entry), and TokenManual whether the
	// template carries printed text the engine leaves to the table. A
	// key, not the template, so the step is plain data.
	TokenKey string
	// TokenName is a token step's template name (#9901), for a condition
	// that compares names. Empty when the template has none.
	TokenName   string
	TokenManual bool
	// TokenKeywords are the template's own keywords. A keyword the
	// engine turns into a trigger (evolve, exalted, prowess…) gives the
	// token an ability no catalog row declares, so the check reads them
	// for what such a trigger watches (#3013).
	TokenKeywords []string
	// AmountFromSubject marks a FootprintGainLife step whose amount is
	// read at resolution off the trigger's subject, the object its
	// event names (CR 608.2h: "gain life equal to its toughness"). The
	// check counts that object as read while it is on the battlefield;
	// once it has left, the amount is its frozen last-known value and
	// nothing another item does can change it (#3013).
	AmountFromSubject bool
	// AmountFromTarget marks a FootprintGainLife step whose amount is the
	// toughness, through the layers as the item resolves, of the card the
	// item targets, read before an earlier step of the item destroys it
	// (Noxious Gearhulk's "If a creature is destroyed this way, you gain
	// life equal to its toughness", #9881). The check reads the target and
	// its characteristics, so a pump or counter on it ties. N is unused.
	AmountFromTarget bool
	// AmountFromSourcePower marks a FootprintDamageEachOpponent step
	// whose amount is the item's source's power through the layers as
	// the item resolves (Giggling Skitterspike: "it deals damage equal
	// to its power to each opponent", #8659). N is unused. The check
	// reads the source and its characteristics, so a pump or counter on
	// it, or a change a power-setting static could see, still asks
	// (footprintSourcePowerLocked). It marks a FootprintDraw step the
	// same way (Gregor, Shrewd Magistrate: "draw cards equal to its
	// power"). On a FootprintReturnFromGraveyard step it is the most
	// mana value a returned card may have (Carmen, Cruel Skymarcher's
	// "with mana value less than or equal to Carmen's power", #10216;
	// targetsUpToSourcePowerLocked).
	AmountFromSourcePower bool
	// AmountFromDepartedSourcePower marks such a step whose amount is the
	// power its source had as it left the battlefield, the triggering
	// object's last-known power (Heartfire Hero's "When this creature
	// dies, it deals damage equal to its power to each opponent", #8684;
	// on a FootprintDamageTargetPlayer and a FootprintGainLife step,
	// Ukkima, Stalking Shadow's "X damage to target player and you gain X
	// life", #9903),
	// and SubjectDealsByPower one whose damage is dealt by the trigger's
	// subject, equal to that creature's power (Champion of the Path's
	// "it deals damage equal to its power to each opponent", #8684).
	// footprintDepartedSourcePowerLocked and footprintSubjectPowerLocked.
	AmountFromDepartedSourcePower bool
	SubjectDealsByPower           bool
	// AmountFromDepartedSubjectPower marks a FootprintCreateToken step
	// whose count is the power, as it last existed (CR 608.2h), of the
	// permanent the triggering exit names: Infested Thrinax's "a number of
	// 1/1 green Saproling creature tokens equal to that creature's power"
	// (#10216). Nothing in the batch can change it. With none above zero
	// the step does nothing (footprintDepartedSubjectPowerLocked).
	AmountFromDepartedSubjectPower bool
	// AmountFromDevotion marks a FootprintDamageEachOpponent or
	// FootprintLoseLifeEachOpponent step whose amount is the item's
	// controller's devotion to this colour letter as it resolves (Fanatic
	// of Mogis: "damage to each opponent equal to your devotion to red",
	// CR 700.5, #10346; Gray Merchant of Asphodel's drain, #9897). N is
	// unused. The check reads
	// what FootprintCondDevotion reads (footprintDevotionLocked).
	AmountFromDevotion string
	// Cond is the state a FootprintCondition step reads, with N its
	// threshold where it has one.
	Cond FootprintCond
	// PlayerReads are the life totals and hand sizes a FootprintCondition
	// step reads: all of it for a FootprintCondPlayers, and besides the
	// battlefield for a FootprintCondBoard (#7660).
	PlayerReads []FootprintPlayerRead
	// AmountFromEvent marks a step whose amount is the triggering event's
	// own Amount, fixed as the trigger was put on the stack ("put that
	// many +1/+1 counters on target creature you control" on a life gain:
	// Cat Café, #8817). N is unused: the check reads Trigger.Event.Amount,
	// and an item with no trigger event, or none to count, is refused.
	AmountFromEvent bool
	// AmountFromItem marks a FootprintLoseLifeEachOpponent,
	// FootprintTargetPlayerLosesLife or FootprintCreateToken step whose
	// amount is the item's own Params.Amount, frozen as the trigger was
	// put on the stack (S82 S8-01, Lurking Spinecrawler: "for each of
	// that spell's colors, each opponent loses 1 life"; #8064, Sanguine
	// Bond: "target opponent loses that much life"; #8298, Elenda, the
	// Dusk Rose: "X tokens, where X is Elenda's power"). It marks a
	// FootprintDraw step the same way (Bladecoil Serpent, #9265). N is
	// unused.
	AmountFromItem bool
	// TokenNonland marks a FootprintCreateToken step whose template is
	// known not to be a land: it has a type line, and land is not on it.
	// The zero value is the conservative one (the token might be a
	// land). A watcher that declares it sees only lands entering
	// (TriggeredAbility.EntryWatch) does not react to such a token
	// (ADR 0018's amendment of 2026-12-11, #3556).
	TokenNonland bool
	// TokenTypeLine is a FootprintCreateToken step's template type line,
	// and TokenChangeling whether the template has changeling. Empty is
	// the conservative value: the token might have any subtype. A watcher
	// that declares the subtypes it sees entering (EntryWatch.Subtypes)
	// does not react to a token with none of them (#8203).
	TokenTypeLine   string
	TokenChangeling bool
	// TokenPower is a FootprintCreateToken step's template printed power,
	// and TokenPowerKnown whether that number is a real one: a typed
	// creature template with a numeric P/T and no counters of its own.
	// False is the conservative value: the token might have any power.
	// A watcher that declares a minimum power (EntryWatch.MinPower) does
	// not react to a token known to be weaker (#8494).
	TokenPower      int
	TokenPowerKnown bool
	// TokenUntapped marks a FootprintCreateToken step whose tokens are
	// known to enter untapped: the template is not tapped and the step
	// enters it as it is. False is the conservative value: the token
	// might enter tapped. A watcher that declares it sees only permanents
	// entering tapped (EntryWatch.Tapped) does not react to such a token
	// (#8538).
	TokenUntapped bool
	// TokenTapped marks a FootprintCreateToken step whose tokens are known
	// to enter tapped: the template is tapped, or the step enters it
	// tapped ("create a tapped Treasure token"). False is the conservative
	// value. A watcher that declares it sees only permanents entering
	// untapped (EntryWatch.Untapped) does not react to such a token
	// (#10018).
	TokenTapped bool
	// TokenNoManaCost marks a FootprintCreateToken step whose template has
	// no mana cost, so its tokens add nothing to a devotion (CR 700.5,
	// #9494). False is the conservative value.
	TokenNoManaCost bool
	// TokenAttacking marks a FootprintCreateToken step whose tokens enter
	// tapped and attacking the player the item's triggering attack is at
	// (CR 506.3c: Soaring Lightbringer's Glimmer, #8537). The check reads
	// the step only from an attack at a player still in the game. The
	// tokens join the attacking creatures, which a set of attackers read
	// as it resolves can count (attackingSetReads).
	TokenAttacking bool
	// TokenForAttacker marks such a step whose tokens are created by the
	// attacking player, the triggering attack's Actor, not the item's
	// controller (Combat Calligrapher's "that attacking player creates",
	// #8537).
	TokenForAttacker bool
	// TokenAttackPick marks a FootprintCreateToken step whose tokens enter
	// tapped and attacking what their creator, the item's controller,
	// chooses as it resolves (CR 508.4: Kari Zev, Skyship Raider's Ragavan,
	// #10099). The choice is read as attackPick, as
	// FootprintCreateTokenCopyOfTarget's is, and the tokens join the
	// attacking creatures.
	TokenAttackPick bool
	// TokenAttackingEachOpponent marks a FootprintCreateToken step that
	// creates N tokens for each opponent of the item's controller still in
	// the game, tapped and attacking that opponent (Ainok Strike Leader's
	// "for each opponent, create a 1/1 red Goblin creature token that's
	// tapped and attacking that player", #9992). The item's controller
	// creates them. How many there are reads who the opponents are
	// (playerReads of each, as FootprintCondOpponents does), so an item
	// that could take one out of the game keeps the batch asking, and the
	// tokens join the attacking creatures. They were not declared as
	// attackers, so no attack trigger sees them (CR 508.4).
	TokenAttackingEachOpponent bool
	// TokenAttackingThatPlayer marks a FootprintCreateTokenCopyOfTarget
	// step whose copy enters tapped and attacking the player the item's
	// triggering attack is at, not what its controller chooses (Echoing
	// Assault's "The token enters tapped and attacking that player",
	// #10406). Read only from an attack at a player still in the game, and
	// never with TokenAttacking. No attack pick is made, and the copy joins
	// the attacking creatures.
	TokenAttackingThatPlayer bool
	// TokenForEachPlayer marks a FootprintCreateToken step in which each
	// player still in the game creates the N tokens, each under their own
	// control (Rendmaw, Creaking Nest's "each player creates a tapped 2/2
	// Bird", #8680). Read by tokenCreatorsLocked
	// (each_player_token_footprint_8680.go).
	TokenForEachPlayer bool
	// TokenNotLegendary marks a token copy made "except it isn't
	// legendary" (FootprintCreateTokenCopyOfEntered, Miirym, Sentinel
	// Wyrm, #9992): a legendary original is described, and its copy enters
	// without the supertype.
	TokenNotLegendary bool
	// Paid is what a FootprintPayEnergy step does once the energy is paid:
	// its "if you do".
	Paid []FootprintStep
	// TokenPlusOneCounters is the number of +1/+1 counters a
	// FootprintCreateToken step then puts on each token it made, and
	// TokenCountersFromSpellMV marks one whose number is the triggering
	// spell's mana value as the item resolves (Deekah, Fractal Theorist's
	// "Put X +1/+1 counters on it", #8673; addTokenCountersLocked).
	TokenPlusOneCounters     int
	TokenCountersFromSpellMV bool
	// Options are the templates of a FootprintCreateOneOfTokens step,
	// one FootprintCreateToken step each.
	Options []FootprintStep
	// CounterAtManaValue, on a one-option FootprintExileGraveyardCardByType
	// step, puts one more +1/+1 counter on the creature reward's token when
	// the exiled card's mana value is at least this (Summoner's Sending,
	// #8461). Zero puts none.
	CounterAtManaValue int
	// WithCounters marks a FootprintReturnExiled step whose cards enter
	// with an additional counter each.
	WithCounters bool
	// CounterOnEach marks a WithCounters return whose counter goes on
	// every returned card, not only on a creature or planeswalker
	// (Otherworldly Journey's "with a +1/+1 counter on it", #8216).
	CounterOnEach bool
	// ManaPick marks a FootprintAddMana step whose colour is picked as
	// the item resolves ("one mana of any color", #8463).
	ManaPick bool
	// PerAttacker marks a FootprintAddMana step that adds its N mana once
	// for each attacking creature, whoever controls it, counted as the
	// item resolves (Tesak, Judith's Hellhound's "add {R} for each
	// attacking creature", #8729). The whole set of attackers is read as
	// FootprintPumpOtherAttackers reads it, the item's source included:
	// a token created attacking, an attacker removed and a player who
	// leaves all change the count.
	PerAttacker bool
	// Attacking narrows a FootprintCounterOnEachCreature step to the
	// attacking creatures the item's controller controls (Drana,
	// Liberator of Malakir, #8461). A permanent put onto the battlefield
	// isn't attacking (CR 506.3), so the set can't grow while the batch
	// resolves; a creature that leaves is an object tie. On a
	// FootprintPumpEachCreature step it makes the set every attacking
	// creature, whoever controls it, the source included ("attacking
	// creatures get +1/+1", Iroh, Firebending Instructor, #8852): there a
	// token created attacking joins it (addAttackerSetReadLocked).
	Attacking bool
	// WithKeyword narrows a FootprintPumpEachCreature step with Attacking
	// to the attackers that have this keyword as it resolves ("attacking
	// creatures with flying get +2/+0", Kangee, Sky Warden; Telim'Tor's
	// flanking attackers, #8852). Every attacker is still declared read
	// and pumped, which can only ask more. The step reads a keyword, so it
	// is no keyword tie (keywordTieSteps): a grant of keywords beside it
	// asks. It is refused while a static could change a keyword
	// (keywordStaticOnBoardLocked).
	WithKeyword string
	// LandCreatures narrows a FootprintPumpEachCreature step to the land
	// creatures the item's controller controls ("land creatures you
	// control get +X/+X", Jyoti, Moag Ancient, #9903): the set that can
	// grow is a land entering (landSetReads), and every land and creature
	// of theirs is read, since an item that animates a land or makes a
	// creature a land writes it.
	LandCreatures bool
	// AmountFromCastCount marks a FootprintCreateToken step whose count
	// is the number of spells the item's controller has cast this turn,
	// read as it resolves (Murmuration, #8461). No described step casts a
	// spell, so no other item of the batch can change it. N is unused.
	AmountFromCastCount bool
	// AmountFromNontokenDeaths marks a FootprintCreateToken step whose
	// count is the number of nontoken creatures that died this turn, read
	// as it resolves (Gadrak, the Crown-Scourge, #8741). N is unused. An
	// item that can take a permanent off the battlefield can change it
	// (triggerAccess.deathCountReads); with none dead yet the step makes
	// nothing unless such an item comes first.
	AmountFromNontokenDeaths bool
	// AmountFromLifeGained marks a FootprintCounterOnTargets step whose
	// count is the life the item's controller gained this turn, read as it
	// resolves (Betor, Ancestor's Voice, #8741). N is unused. Another
	// item that gains that player life changes it (lifeReads).
	AmountFromLifeGained bool
	// AmountFromCast scales N by a number read off the triggering spell or
	// the turn's casts: "you gain 1 life for each spell you've cast this
	// turn" is a FootprintGainLife of N 1 by CastAmountSpellsYouCast
	// (Aetherflux Reservoir, #8833). TokenSizeFromCast is that number as
	// the power and toughness of a FootprintCreateToken step's X/X token
	// (Shark Typhoon). settleCastAmountLocked reads both.
	AmountFromCast    CastAmount
	TokenSizeFromCast CastAmount
	// PlainKeywords marks a keyword grant that adds none of the keywords
	// damage reads off its source (PlainDamageKeywords, #8838).
	PlainKeywords bool
	// AmountFromBoard marks a FootprintDraw, FootprintLoseLife or
	// FootprintLoseLifeEachOpponent step whose amount is a count of the
	// permanents the item's controller controls, read as it resolves
	// (Regal Force, Champion of Dusk, #9070): no more than their
	// creatures, or than their permanents with subtype Subtype when it is
	// set. N is unused. The step reads the board as a FootprintCondBoard
	// does, so any item that could change the count conflicts with it
	// (boardAmountLocked).
	AmountFromBoard bool
	// AmountFromSpeed marks a FootprintCounterOnTargets step whose count
	// is the item's controller's speed, read as it resolves ("where X is
	// your speed": Ghirapur Grand Prix, #8545). N is unused. An item that
	// increases that player's speed changes it (speedReads).
	AmountFromSpeed bool
	// AmountFromDefendersYouControl marks a FootprintCreateToken step
	// whose count is the number of creatures with defender the item's
	// controller controls, read through the layers as it resolves
	// (Wingmantle Chaplain, #8990). N is unused. Each permanent of theirs
	// with defender is read, and another item that can add one to the
	// set, take one away or change what has defender changes it
	// (triggerAccess.defenderCountReads, defenderSetMayChangeLocked).
	AmountFromDefendersYouControl bool
	// ManaCost is the cost of a FootprintMayPayMana step ("{1}{U}",
	// #8508).
	ManaCost string
	// Phases is what a FootprintAddPhases step adds and where, with the
	// delayed trigger bound to its first added combat, as one string
	// (effects.AddPhases' Footprint, #8721). Two such steps commute only
	// when theirs are equal.
	Phases string
	// Subtypes are the printed subtypes of a
	// FootprintCounterOnEachPermanentOfSubtypes step, before a text change
	// (#8817).
	Subtypes []string
	// FullPartyN marks a FootprintCounterOnTargets step that puts this many
	// +1/+1 counters in place of N while the item's controller has a full
	// party as it resolves (The Destined White Mage, #8817).
	FullPartyN int
	// ReflexiveGrowsChosen marks a FootprintReflexiveIfSourceCounters
	// step whose reflexive trigger puts a +1/+1 counter on a creature its
	// controller controls, chosen as the trigger is made, and grants it a
	// keyword until end of turn (Earthbender Ascension, #8576). Without
	// it the reflexive trigger is undescribed and the step is accepted
	// only while it can't be made.
	ReflexiveGrowsChosen bool
	// TokenManaValue is a FootprintCreateToken step's template mana
	// value, and TokenManaValueKnown whether that is the mana value the
	// token enters with: a typed template whose mana cost reads (zero
	// for none, CR 202.3a). False is the conservative value. A watcher
	// that declares a minimum mana value (EntryWatch.MinManaValue) does
	// not react to a token known to be cheaper (#8531).
	TokenManaValue      int
	TokenManaValueKnown bool
}

// FootprintTokenOf describes a token template for a FootprintStep.
func FootprintTokenOf(tmpl Card) (key string, manual bool, keywords []string) {
	return catalogKeyOf(&tmpl), Unimplemented(tmpl), append([]string(nil), tmpl.Keywords...)
}

// FootprintTokenStep is the step of kind (FootprintCreateToken or
// FootprintInvestigate) that creates n tokens from tmpl: its catalog key,
// whether the engine leaves its text to the table, its own keywords, and
// whether it is known not to be a land.
func FootprintTokenStep(kind FootprintKind, n int, tmpl Card) FootprintStep {
	key, manual, keywords := FootprintTokenOf(tmpl)
	mv, mvKnown := templateManaValue(tmpl)
	return FootprintStep{
		Kind: kind, N: n, TokenKey: key, TokenManual: manual, TokenKeywords: keywords,
		TokenNonland:  footprintTemplateNonland(tmpl),
		TokenTypeLine: tmpl.TypeLine, TokenChangeling: templateHasChangeling(tmpl), TokenName: tmpl.Name,
		TokenPower: tmpl.Power, TokenPowerKnown: templatePowerKnown(tmpl),
		TokenUntapped: !tmpl.Tapped, TokenTapped: tmpl.Tapped, TokenNoManaCost: tmpl.ManaCost == "",
		TokenManaValue: mv, TokenManaValueKnown: mvKnown,
	}
}

// templateManaValue is a token template's mana value and whether it is
// known (#8531): a typed template whose mana cost reads, zero when it
// has none (CR 202.3a). A token that is a copy takes its copied object's
// mana cost (CR 707.2), but a template the footprint names is not one.
func templateManaValue(tmpl Card) (int, bool) {
	if tmpl.TypeLine == "" {
		return 0, false
	}
	return tmpl.ParsedManaValue()
}

// templatePowerKnown reports whether a token template's Power is the
// power the token has as it enters, before any static or replacement
// (#8494): a typed creature template whose P/T is numeric (a nonzero
// number, or a 0/0 the template declares printed) and which carries no
// counters of its own. An X/X template the effect sizes, or a `*`, is
// not known.
func templatePowerKnown(tmpl Card) bool {
	if tmpl.TypeLine == "" || !tmpl.IsCreature() || tmpl.VariableToughness || len(tmpl.Counters) > 0 {
		return false
	}
	return tmpl.Power != 0 || tmpl.Toughness != 0 || tmpl.PrintedPTKnown
}

// templateHasChangeling reports whether a token template has changeling
// (CR 702.73a): every creature type, whatever its type line says.
func templateHasChangeling(tmpl Card) bool {
	for _, k := range tmpl.Keywords {
		if equalFoldASCII(k, "changeling") {
			return true
		}
	}
	return false
}

// footprintTemplateNonland reports whether a token template is known not
// to be a land: it names its types, and land is not one of them. It
// reads the template as printed. A static on the board that could give
// the token a type is answered by the check (boardChangesTypesLocked).
func footprintTemplateNonland(tmpl Card) bool {
	return tmpl.TypeLine != "" && !typeLineHas(tmpl.TypeLine, "land")
}

// lifeDirection records which ways a batch item moves one player's life.
type lifeDirection uint8

const (
	lifeDown lifeDirection = 1 << iota
	lifeUp
)

// triggerAccess is one item's footprint resolved against its item and
// the board: what it reads and writes, and which events it causes.
type triggerAccess struct {
	controller uuid.UUID
	// source is the item's source card, for the sentence that says why
	// the prompt was asked (trigger_order_why.go). It never feeds a
	// decision.
	source uuid.UUID
	// Objects (cards and permanents), by instance ID.
	reads, writes map[uuid.UUID]bool
	// pumped are the objects the item pumps (FootprintPumpSource): a
	// layer-7c power and toughness record. markRulesLocked folds them
	// into writes; one the item changes in no other way sets pumpRules
	// rather than rules when it bears rules (#3013).
	pumped map[uuid.UUID]bool
	// keyworded are the objects the item only gives keywords, keywordSet
	// is set for a grant to the creatures its controller controls as it
	// resolves, and keywordStatic for a token copy that brings a static
	// granting them (trigger_keyword_grant.go).
	keyworded                 map[uuid.UUID]bool
	keywordSet, keywordStatic bool
	// keywordOne is set for a grant of combat-only keywords to the one
	// attacker its triggering event names (Rafiq of the Many's double
	// strike, #8693).
	keywordOne bool
	// countersOn are the objects the item puts counters on (#8208).
	countersOn map[uuid.UUID]bool
	// damageDealers are the objects the item's steps have deal damage
	// (footprintDamageSourceLocked, footprintDamagePermanentSourceLocked),
	// for a reactor that sees only damage its own object deals
	// (DamageWatch.BySelf, trig151).
	damageDealers map[uuid.UUID]bool
	// hitMax is the most damage one of the item's steps deals in one
	// event, as far as hitNoted steps say; hitUnknown is set when a step
	// deals damage of an amount it doesn't note (DamageWatch.AtLeast,
	// #10346). hitNoted is set while a step that noted its amount emits.
	hitMax               int
	hitUnknown, hitNoted bool
	// plusCountersOnly is set on an item whose every step puts +1/+1
	// counters on permanents (plusCounterSteps) or counters on a player:
	// the only change it makes to any object is +1/+1 counters
	// (markRulesLocked, #10099).
	plusCountersOnly bool
	// countersOnly is set on an item whose every step puts counters of
	// any kind on permanents (plusCounterSteps, N > 0): it moves nothing
	// and attaches nothing, so a noncreature attachment it puts them on
	// stays where it is, and a threshold anthem stays on or off unless
	// the batch crosses its count (counterWriteInertLocked, #10049).
	countersOnly bool
	// gains lists, by player, the amount of each life gain the item's
	// FootprintGainLife steps make, one per gain event, -1 for an amount
	// read off another object (#8553).
	gains map[uuid.UUID][]int
	// sourceCounters counts, by kind, the counters the item's
	// FootprintCounterOnSource steps put on its source, for a later
	// FootprintReflexiveIfSourceCounters step (#8576).
	sourceCounters map[string]int
	// timeTick is the permanent a vanishing upkeep removal takes a time
	// counter from (addVanishingTickLocked, #10216): its own source, whose
	// statics that step has read as blind to the count.
	timeTick uuid.UUID
	// takenCounters counts, by kind, the counters the item's
	// FootprintRemoveCounterFromSource steps take off its source (#8616).
	takenCounters map[string]int
	// counterThresholds are, by kind, the counts of the item's source's
	// counters at which a FootprintTransformSourceAtCounters step would
	// transform it (#8673): counterThresholdReachedLocked asks when the
	// batch could reach one.
	counterThresholds map[string]int
	// folded are the steps of the "When this enters" rows of a copied
	// spell or creature (#8742), which resolve right after the item
	// (#8616): with steps, what
	// optionalOrderShows reads.
	folded []FootprintStep
	// returned is the card a dies-return puts back, when all it brings
	// with it is its own "enters tapped" and its described entry triggers;
	// entryGain is the most life one of those gains its controller, and
	// entryPick is set when one of them picks a target
	// (dies_return_entry_footprint.go, #8297).
	returned  uuid.UUID
	entryGain int
	entryPick bool
	// Players.
	life     map[uuid.UUID]lifeDirection
	lifeLoss map[uuid.UUID]int
	cards    map[uuid.UUID]bool // library, hand and graveyard order
	// beyondDraw are the players in cards whose library the item does
	// more to than draw from the top: a mill, scry, surveil or impulse
	// exile. Two items
	// that only draw from one library give the same hand and library
	// in either order; anything else that touches it does not.
	beyondDraw map[uuid.UUID]bool
	// buries are the players into whose graveyard the item puts a card
	// from the battlefield, by a step that does nothing else to a card
	// zone (FootprintSacrificeSourceUnlessEscaped, #8572). It ties only
	// with an item that touches a graveyard (footprintSparesGraveyard).
	buries      map[uuid.UUID]bool
	draws       map[uuid.UUID]int
	playerReads map[uuid.UUID]bool // a player target
	// monarch is the one game-wide designation a step writes.
	monarch bool
	// rules is set when the item changes an object whose abilities
	// shape the rules every other item resolves under (a static
	// ability, a replacement effect, an attachment, a record that
	// names it). Everything reads the rules, so it conflicts with all.
	rules bool
	// pumpRules is set when the item pumps an object that bears rules.
	// A pump changes nothing about the object but its power and
	// toughness, so the only way it reaches past the object is a static
	// of the object's that reads them. That can change what another
	// item reads through the layers (charReads, traitReads), and
	// nothing else (#3013). It is set too when the item creates a token
	// that grants abilities no resolution uses (staticGrantsOnlyActivated,
	// #8489): that reaches a target's legality or a condition, through the
	// layers, and nothing else.
	pumpRules bool
	// traitReads is set when the item reads what the layers make of an
	// object other than its toughness: a damage source's lifelink,
	// infect, wither or toxic, or a chosen target's legality (CR
	// 608.2b reads its characteristics).
	traitReads bool
	// subtypeReads are the subtypes, as the source's text names them,
	// of the creatures under the item's controller that a
	// FootprintCounterOnEachSubtype step counts as it resolves (#8298):
	// another item that puts a permanent onto the battlefield under that
	// player can add one.
	subtypeReads []string
	// permanentSubtypeReads are subtypeReads for a set of permanents,
	// creatures or not, and partyReads is set when the item asks whether
	// its controller has a full party (countedTypesConflictLocked, #8817).
	permanentSubtypeReads []string
	partyReads            bool
	// creatureSetReads is set when a FootprintCounterOnEachCreature step
	// counts every creature under the item's controller as it resolves
	// (#8341): subtypeReads with no subtype.
	creatureSetReads bool
	// artifactCreatureSetReads is set when a
	// FootprintSacrificeAnyDrawAndLose step picks among the artifacts and
	// creatures under the item's controller as it resolves (#8746): an
	// artifact or a creature another item puts onto the battlefield under
	// that player joins the set.
	artifactCreatureSetReads bool
	// attackingSetReads is set when a FootprintCounterOnEachCreature step
	// with Attacking counts the attacking creatures under the item's
	// controller as it resolves (#8461): a token another item creates
	// attacking under that player joins the set (#8537).
	attackingSetReads bool
	// landSetReads is set when a FootprintUntapLandsYouControl step
	// untaps every land under the item's controller as it resolves
	// (#8346): a land entering before it is untapped, one after is not.
	landSetReads bool
	// anyLandSetReads is set when a FootprintUntapUpToLands step picks
	// among every land on the battlefield as it resolves (#10049): a land
	// another item puts onto the battlefield, under any player, joins it.
	anyLandSetReads bool
	// opponentNontokenSetReads is set when a
	// FootprintOpponentsSacrificeNontokenOrLose step lets each opponent
	// choose among the nontoken creatures they control as it resolves
	// (#10126): one another item puts under them, or gives them, joins it.
	opponentNontokenSetReads bool
	// spellCountReads is set when the item counts the instant and sorcery
	// cards in its controller's graveyard as it resolves (#10126): an item
	// that can change a graveyard (graveyardMayChange) can change the count.
	spellCountReads bool
	// counteredUntapReads is set when a FootprintUntapCounteredYouControl
	// step untaps every permanent with a counter under the item's
	// controller as it resolves (#8741).
	counteredUntapReads bool
	// nonlandUntapReads is the same for a FootprintUntapNonlandYouControl
	// step (#8833).
	nonlandUntapReads bool
	// permanentDamage is set when the item emits EventDealDamage from any
	// step other than one that damages only players (playerDamageSteps,
	// #9896), unless the step named its recipients (emitDamageTo, #10403).
	// playerDamageStep is set while such a step is read.
	permanentDamage, playerDamageStep bool
	// damagedPermanents are the permanents a step named as the only
	// recipients of its damage (emitDamageTo, #10403). damageNamed is set
	// while such a step emits.
	damagedPermanents []uuid.UUID
	damageNamed       bool
	// suspectedSetReads is set when a FootprintSuspectTargetsGoadSuspected
	// step goads every suspected creature as it resolves, and suspects when
	// the item makes a creature suspected (#8686).
	suspectedSetReads, suspects bool
	// nonlandUntapOf are the other players whose nonland permanents the
	// item untaps the same way: a Curse of Bounty's attacking opponent
	// (FootprintAttackingOpponentUntapsNonland, #8498).
	nonlandUntapOf []uuid.UUID
	// damageTargets are the cards a FootprintDamageTargetPlayer step
	// damages (#8838).
	damageTargets map[uuid.UUID]bool
	// deathCountReads is set when a step counts the nontoken creatures
	// that died this turn as it resolves (AmountFromNontokenDeaths,
	// #8741).
	deathCountReads bool
	// defenderCountReads is set when a step counts the creatures with
	// defender under the item's controller as it resolves
	// (AmountFromDefendersYouControl, #8990).
	defenderCountReads bool
	// handMoves are the hands the item moves a card out of or into by a
	// land it puts onto the battlefield or returns (#8572), by direction.
	// A draw is draws'.
	handMoves map[uuid.UUID]lifeDirection
	// landReads is set when what the item does depends on the lands its
	// controller controls: a checkland it may put onto the battlefield,
	// Field of the Dead's "if", a land it picks to return (#8572).
	landReads bool
	// artifactValueReads is set when what the item does depends on the
	// artifacts its controller controls and their mana values
	// (FootprintCondArtifacts, #9883).
	artifactValueReads bool
	// greatestArtifactReads is set when what the item does depends on
	// whether its controller controls the artifact with the greatest mana
	// value on the battlefield (FootprintCondGreatestArtifact, #10049).
	greatestArtifactReads bool
	// handPick is set when the item's controller picks one of their cards
	// or lands as it resolves (#8572): a card another item adds to that
	// hand, or shows them, can change the pick.
	handPick bool
	// attackPick is set when the item's controller chooses, as it
	// resolves, what a token it makes attacks (CR 508.4, #9067): among the
	// opponents, planeswalkers and battles that can be attacked then. The
	// permanents are in reads; attackPickLearnsFrom and mayAddAttackTarget
	// have the rest.
	attackPick bool
	// landWatches are the event kinds the triggers of a land the item may
	// put onto the battlefield watch. Like tokenWatches, but the land
	// enters after everything its own item does, so only the events of
	// the other items count (#8572). A creature a dies-return puts back
	// adds its own the same way (addReturningWatchRowLocked, #8743).
	landWatches map[EventKind]bool
	// entryLife is the most life a land the item may put onto the
	// battlefield asks for as it enters (a shockland's 2).
	entryLife int
	// grantsTypes is set when the item gives a permanent a subtype
	// (FootprintGrantTargets), which a count of a creature type can see.
	grantsTypes bool
	// islandBounce is set by a FootprintBounceOpponentsCreaturesByIslands
	// step (island_bounce_footprint_8616.go).
	islandBounce bool
	// counterSetReads is set when a FootprintProliferate step chooses
	// among every permanent and player with counters as it resolves
	// (#8464): another item that puts a counter anywhere, puts a
	// permanent onto or off the battlefield, or changes one, can change
	// what it may choose (counterSetSeesLocked).
	counterSetReads bool
	// tokenWatches are the event kinds the keyword triggers of a token
	// the item creates watch. Such a token enters partway through the
	// batch, so it sees the events of the items after it and not of
	// those before (#3013).
	tokenWatches map[EventKind]bool
	// tokenEntryRows are the rows of a token copy the item creates that
	// watch permanents entering through a declared entry filter
	// (EntryWatch, #8708): Scute Swarm's copy sees only a land entering
	// under its controller. They react to the batch only when its entries
	// may match that filter, read as entryWatchSetAsideLocked reads a row
	// in play; their other watched kinds are in tokenWatches.
	tokenEntryRows []TriggeredAbility
	// charReads is set when the item reads a characteristic of an
	// object on the battlefield through the layers (an amount read off
	// the trigger's subject, #3013): a static on the board can change
	// it when another item changes what that static reads.
	charReads bool
	// ownReads is set when the item reads something its own triggering
	// event names, or checks an intervening "if" that may, so another
	// item of the same ability may do something else
	// (interchangeableItems, #7455).
	ownReads bool
	// powerCompared are the two objects a
	// FootprintCondSubjectOutpowersSource condition compares the powers
	// of: the triggering creature and the item's source (#8754). Zero
	// when the item has none.
	powerCompared [2]uuid.UUID
	// ownResolutionsAtMost is a FootprintCondOwnResolutionsAtMost step's
	// N: the item is described only while every item of its row in the
	// batch resolves within the first N this turn (#8534). Zero: none.
	ownResolutionsAtMost int
	// onceEachTurn is set by a FootprintCondOnceEachTurn step: the item
	// reads and writes its row's once-each-turn tally on its source
	// object (#9977).
	onceEachTurn bool
	// boardReads is set when the item's intervening "if" reads the
	// battlefield (FootprintCondBoard): another item that changes a
	// permanent, puts one onto or off the battlefield, or changes what a
	// static on the board reads can change whether the item does
	// anything (#3033).
	boardReads bool
	// devotionReads and artifactReads are set when the item reads its
	// controller's devotion, or counts their artifacts, as it resolves, and
	// ownedSetReads when it acts on each other creature they control
	// (upkeep_row_footprints_9494.go).
	devotionReads, artifactReads, ownedSetReads bool
	// monarchRead is set when the item's intervening "if" asks whether
	// its controller is the monarch (#3033).
	monarchRead bool
	// graveyardReads is set when the item's intervening "if" reads its
	// controller's graveyard (FootprintCondGraveyard): another item that
	// moves a card between zones or changes a permanent (which can put it
	// there) can change whether the item does anything.
	graveyardReads bool
	// graveyardGrowOnly is set when that "if" counts card types there and
	// already holds: only an item that takes a card out can break it
	// (graveyardMayShrinkLocked, #8508).
	graveyardGrowOnly bool
	// allAttackersRead is set when a FootprintPumpOtherAttackers step
	// reads the whole set of attackers as it resolves (#8508).
	allAttackersRead bool
	// lifeReads and handReads are the players whose life total or hand
	// size the item's intervening "if" reads, with the directions a
	// change could break it in (trigger_player_reads.go, #7660).
	lifeReads, handReads map[uuid.UUID]lifeDirection
	// speedReads are the players whose speed a step reads as it resolves,
	// and speedWrites those whose speed it increases (speed_footprint.go,
	// #8545).
	speedReads, speedWrites map[uuid.UUID]bool
	// halvesLifeOf is the player who loses half their life as the item
	// resolves, and takesArtifactsOf the one whose artifacts it takes
	// (combatHitConflictLocked, #8742).
	halvesLifeOf, takesArtifactsOf uuid.UUID
	// condHolds is set while the item's outermost intervening "if" is
	// being added, if it holds now.
	condHolds bool
	emits     map[EventKind]bool
	// entries are the permanents the item's steps put onto the
	// battlefield, as far as the footprint says (#3556). An item that
	// emits EventETB with none recorded is read as putting anything
	// there.
	entries []footprintEntry
	// graveyardFeed is set when the item can put a card into a graveyard
	// from anywhere other than the battlefield: a mill's or a surveil's
	// (#8156). A permanent that dies or is sacrificed leaves the
	// battlefield, which a GraveyardWatch.NotFromBattlefield row excludes.
	graveyardFeed bool
	// shrinks is set when the item removes something a static on the
	// board may count to size a creature, and shrinkCard names the first
	// such static's card (shrinkConflictLocked, #8848).
	shrinks    bool
	shrinkCard string
	// exileOnly is set for a delayed trigger that does nothing but exile
	// permanents it lists: it can raise a creature's toughness only
	// through a static that grows as a permanent leaves
	// (shrinkConflictLocked, #9122).
	exileOnly bool
	// creatureMayLeave is set when the item emits EventLTB from any step
	// but one that says the permanent leaving isn't a creature, which
	// sets leaverNotCreature while it emits (#8617).
	creatureMayLeave, leaverNotCreature bool
	// permanentMayDie is set when the item emits EventLTB from any step
	// but one that exiles what leaves, which sets leaverExiled while it
	// emits (LeaveWatch.DiesOnly, #10346).
	permanentMayDie, leaverExiled bool
	// leaversNamed is set while a step emits EventLTB that names every
	// permanent it can take off the battlefield in stepLeavers (a
	// sacrifice, CR 701.21a). Each such emit adds them to creatureLeavers;
	// an emit without it sets creatureLeaverUnknown (LeaveWatch's
	// OpponentsOnly and Subtype, #10216).
	leaversNamed          bool
	stepLeavers           []uuid.UUID
	creatureLeavers       []uuid.UUID
	creatureLeaverUnknown bool
	// finalityExiled are the permanents with a finality counter a
	// sacrifice step names: CR 122.1h's replacement sends each to exile
	// instead of a graveyard, which the step describes
	// (finality_sacrifice_10216.go).
	finalityExiled []uuid.UUID
	// tokenSacrificeMay is set when the item emits EventSacrifice from any
	// step but one that says each permanent it sacrifices is a creature or
	// a nontoken, which sets sacrificedNotNoncreatureToken while it emits
	// (#9896): a row that sees only noncreature tokens sacrificed
	// (Purpose.SacrificedNoncreatureToken) never matches those.
	tokenSacrificeMay, sacrificedNotNoncreatureToken bool
	// graveyardCDA is set when the item creates a token whose power and
	// toughness are defined by the cards in graveyards
	// (StaticAbility.GraveyardCDA, #8617). The token reads graveyards for
	// as long as it is there, so nothing it is afterwards depends on the
	// order, unless something lowers its toughness: then whether it
	// survives its entry (CR 704.5f) depends on what is in the graveyards
	// by then (graveyardMayChange).
	graveyardCDA bool
	// growingCopy is set when the item creates a token copy of its source
	// that carries a power and toughness static of its own, one that
	// applies to nothing but the copy and grows only with the permanents
	// on the battlefield (SelfOnly and GrowsWithPermanents: Skycat
	// Sovereign's "+1/+1 for each other creature you control with flying"
	// on an offspring copy, #10406). The static reads the battlefield for
	// as long as the copy is there, so what the copy is afterwards doesn't
	// depend on the order. It can while another item reads a
	// characteristic or the board as it resolves, or while a static on the
	// board could lower the copy's toughness as it enters
	// (growingCopyOrderShowsLocked).
	growingCopy bool
	// steps is the footprint the item was described by, and optional is
	// set when it is the "yes" of a CR 603.5 "you may" decided as the
	// item resolves (#7821): optionalOrderShowsLocked reads both.
	steps    []FootprintStep
	optional bool
	// copyReveals is set when a token copy the item makes could show a
	// hidden card as it enters: its "When this enters" draws, say (#8489).
	copyReveals bool
	// picks is set when the choice optional stands for is a card picked as
	// the item resolves, not a "you may" (FootprintDigToHand, #8742), for
	// the sentence. readAs replaces steps when a step does less on this
	// board than it declares (FootprintMayDrawDiscardUnlessEntered).
	picks  bool
	readAs []FootprintStep
	// manaOf are the players whose mana the item may spend as it
	// resolves: a ward's payer (#8342). Another item that spends it, or
	// changes what that player can pay with, can change whether they pay.
	manaOf map[uuid.UUID]bool
	// energyOf are the players whose energy the item may pay as it
	// resolves, and energyChanged those whose energy it gives or removes
	// (#8489). A payment is in both.
	energyOf, energyChanged map[uuid.UUID]bool
	// mayPay is the player who may pay mana as the item resolves (a
	// FootprintMayPayMana step, #8508), and mayPayReadsBoard whether a
	// mana ability of theirs reads the board. Such an item is optional.
	mayPay           uuid.UUID
	mayPayReadsBoard bool
	// chooser is the player who decides an optional item's "you may": its
	// controller, or the player stamped on it as it was built
	// (OptionalTrigger.Chooser, #8298).
	chooser uuid.UUID
	// manaPools are the players whose mana pool a FootprintAddMana step
	// adds to, and manaPick is set when one of them picks the colour as
	// the item resolves (#8463).
	manaPools map[uuid.UUID]bool
	manaPick  bool
	// experienceReads are the players whose experience counters a
	// FootprintReturnTargetByExperience step reads as it resolves
	// (#8581): another item that gives a player counters or
	// proliferates can change where the card goes.
	experienceReads map[uuid.UUID]bool
	// nonTokenZoneMove is set when the item emits EventZoneMove from any
	// step but a token's creation: a card that moves, not a token that
	// comes into the game (#8403). tokenStep is set while a token step
	// emits.
	nonTokenZoneMove, tokenStep bool
	// permanentZoneMove is nonTokenZoneMove less the moves that start in
	// a library: a mill, a surveil's graveyard leg and a library exile
	// (trig199). Only it can move a permanent a fixed P/T static reads
	// (Skullclamp's +1/-1 on its host, #8540).
	permanentZoneMove bool
	// graveyardSideMove is set when the item emits EventZoneMove from any
	// step but a token's creation or a move from a library to exile (an
	// impulse exile, Gonti's face-down exile): one that may put a card
	// into a graveyard or take one out (#9874). libraryExileStep is set
	// while such an exile emits.
	graveyardSideMove, libraryExileStep bool
	// nameReads marks an intervening "if" that compares the name of the
	// creature that entered with its controller's other creatures and
	// the creature cards in their graveyard (Guardian Project, #9901), and
	// nameEntered is that creature as the check found it.
	nameReads   bool
	nameEntered Card
	// diesMoves is what a card's move out of the graveyard it died into
	// touches (dies_move_footprints_8743.go).
	diesMoves diesMoveAccess
	// phases are the FootprintAddPhases steps' Phases (#8721): the
	// additional phases the item adds after this one, and what is bound
	// to them.
	phases []string
}

// minusCountersSpareLocked reports whether n -1/-1 counters put on the
// permanent id leave it alive (#8536): it is not a creature, or its
// toughness is known and stays above the damage marked on it (CR 704.5f,
// 704.5g). A replacement on the battlefield that watches counters being
// put could add more (Doubling Season), so with one there no creature is
// spared.
//
// Caller must hold g.mu.
// plusCountersTakenSpareLocked reports a source that can lose n +1/+1
// counters and live (#10099): one off the battlefield, which loses none,
// or one whose toughness stays above its damage once they are gone, as
// for n -1/-1 counters (minusCountersSpareLocked). A source with fewer
// than n loses what it has, which is less.
//
// Caller must hold g.mu.
func (g *Game) plusCountersTakenSpareLocked(id uuid.UUID, n int) bool {
	if z := g.findCardZoneLocked(id); z == nil || z.Kind != ZoneBattlefield {
		return true
	}
	return g.minusCountersSpareLocked(id, n)
}

func (g *Game) minusCountersSpareLocked(id uuid.UUID, n int) bool {
	c, ok := g.LookupCardForEffect(id)
	if !ok {
		return false
	}
	if !c.IsCreature() {
		return true
	}
	if !c.ToughnessIsKnown() || c.CurrentToughness()-n <= c.DamageMarked {
		return false
	}
	return !g.counterPlacementReplacedLocked()
}

// footprintEntry is one permanent a step puts onto the battlefield: the
// player it enters under and whether it is known not to be a land.
type footprintEntry struct {
	controller uuid.UUID
	nonland    bool
	// typeLine is the entering token's template type line, and
	// changeling whether it has changeling. Empty for a permanent the
	// footprint doesn't type: it might have any subtype (#8203).
	typeLine   string
	changeling bool
	// name is the entering token's template name (#9901). Empty for a
	// card, or a token whose name the footprint doesn't know.
	name string
	// token marks a token entering (#8494): a token step's, or a token
	// adder's. False for a card the footprint returns or puts onto the
	// battlefield, which is never a token.
	token bool
	// power is the entering token's template printed power, and
	// powerKnown whether that is a real number (templatePowerKnown).
	power      int
	powerKnown bool
	// untapped marks a token known to enter untapped (#8538): a token
	// step's that declares TokenUntapped, or a token adder's untapped
	// template.
	untapped bool
	// tapped marks a token known to enter tapped (#10018): a token step's
	// that declares TokenTapped.
	tapped bool
	// attacking marks a token that enters attacking (#8537).
	attacking bool
	// keywordsKnown marks a token whose printed keywords are keywords,
	// the token step's template's (#8990). False is the conservative
	// value: the permanent might have any keyword.
	keywordsKnown bool
	keywords      []string
	// noManaCost marks a token known to have no mana cost (#9494).
	noManaCost bool
	// manaValue is the entering token's template mana value, and
	// manaValueKnown whether that is the mana value the token enters
	// with: a typed template that is not a copy of another object
	// (#8531). False for a card or a token copy.
	manaValue      int
	manaValueKnown bool
	// count is how many objects the entry stands for, before any
	// replacement scales it (#9791): 0 is one, -1 a number the footprint
	// doesn't fix (a token step whose N is counted as it resolves).
	count int
}

// withoutUntapped is b without the entries known to enter untapped, for
// a watcher that sees only permanents entering tapped (#8538).
func (b batchEntries) withoutUntapped() batchEntries {
	out := b
	out.entries = nil
	for _, e := range b.entries {
		if !e.untapped {
			out.entries = append(out.entries, e)
		}
	}
	return out
}

// withoutTapped is b without the entries known to enter tapped, for a
// watcher that sees only permanents entering untapped (#10018).
func (b batchEntries) withoutTapped() batchEntries {
	out := b
	out.entries = nil
	for _, e := range b.entries {
		if !e.tapped {
			out.entries = append(out.entries, e)
		}
	}
	return out
}

// withoutControllers is b without the entries under a player drop
// reports, for a watcher that sees only permanents entering under an
// opponent (#10018).
func (b batchEntries) withoutControllers(drop func(uuid.UUID) bool) batchEntries {
	out := b
	out.entries = nil
	for _, e := range b.entries {
		if !drop(e.controller) {
			out.entries = append(out.entries, e)
		}
	}
	return out
}

// mayHaveSubtype reports whether the entering permanent might have one
// of subtypes. typesChange is whether a static on the board could give
// an entering token a type it was not printed with.
func (e footprintEntry) mayHaveSubtype(subtypes []string, typesChange bool) bool {
	if e.typeLine == "" || e.changeling || typesChange {
		return true
	}
	tmpl := Card{TypeLine: e.typeLine}
	for _, s := range subtypes {
		if tmpl.HasSubtype(s) {
			return true
		}
	}
	return false
}

// mayBeCreature reports whether the entering permanent might be a
// creature (#8340): a token whose template is typed and names no
// creature type is not one, unless a static on the board could give it
// a type (typesChange). An entry the footprint doesn't type might be
// anything.
func (e footprintEntry) mayBeCreature(typesChange bool) bool {
	if e.typeLine == "" || typesChange {
		return true
	}
	return Card{TypeLine: e.typeLine}.IsCreature()
}

// mayBeArtifact is mayBeCreature for an artifact (#8746): a Food, a Clue
// or a Treasure is one.
func (e footprintEntry) mayBeArtifact(typesChange bool) bool {
	if e.typeLine == "" || typesChange {
		return true
	}
	return Card{TypeLine: e.typeLine}.IsArtifact()
}

// mayBeEnchantment is mayBeCreature for an enchantment (#9961): a Role,
// a Shard or a Background token is one, and a Zombie or a Treasure is not.
func (e footprintEntry) mayBeEnchantment(typesChange bool) bool {
	if e.typeLine == "" || typesChange {
		return true
	}
	return Card{TypeLine: e.typeLine}.IsEnchantment()
}

// batchEntries is what a batch's footprints say about the permanents
// they put onto the battlefield, for a watcher that declares an entry
// filter (TriggeredAbility.EntryWatch, #3556), and whether they put a
// card into a graveyard from anywhere other than the battlefield, for one
// that declares a graveyard filter (TriggeredAbility.GraveyardWatch,
// #8156).
type batchEntries struct {
	// unknown is set when an item emits EventETB without saying what
	// enters.
	unknown bool
	entries []footprintEntry
	// graveyard is set when an item can put a card into a graveyard from
	// anywhere other than the battlefield (triggerAccess.graveyardFeed),
	// or when the batch is not read step by step.
	graveyard bool
	// cardMoves is set when an item emits EventZoneMove from a step other
	// than a token's creation (#8403) or a library-to-exile move (#9874):
	// triggerAccess.graveyardSideMove.
	cardMoves bool
	// damageOnlyToPlayers is set when the batch is read step by step and
	// no item deals damage from a step other than one that damages only
	// players (triggerAccess.permanentDamage, #9896), or only the
	// permanents in damagedPermanents (#10403). Unset, damage may reach
	// any permanent.
	damageOnlyToPlayers bool
	damagedPermanents   map[uuid.UUID]bool
	// creatureLeaves is set when an item can make a creature leave the
	// battlefield (triggerAccess.creatureMayLeave, #8617), or when the
	// batch is not read step by step.
	creatureLeaves bool
	// permanentDies is set when an item can put a permanent into a
	// graveyard from the battlefield (triggerAccess.permanentMayDie,
	// #10346), or when the batch is not read step by step.
	permanentDies bool
	// creatureLeaverUnknown is set when an item can make a creature leave
	// that no step names, or when the batch is not read step by step;
	// creatureLeavers are the permanents the steps name
	// (triggerAccess.leaversNamed, #10216).
	creatureLeaverUnknown bool
	creatureLeavers       []uuid.UUID
	// finalityExiled are the finality permanents a sacrifice step names
	// and describes as exiled (triggerAccess.finalityExiled, #10216).
	finalityExiled map[uuid.UUID]bool
	// noncreatureTokenSacrificed is set when an item can sacrifice a
	// noncreature token (triggerAccess.tokenSacrificeMay, #9896), or when
	// the batch is not read step by step.
	noncreatureTokenSacrificed bool
	// written is every object an item of the batch writes, and
	// sparesUntouched is batchSparesUntouched's answer. props is the board
	// staysOnBattlefieldLocked reads, filled in the first time it asks
	// (#8572).
	written         map[uuid.UUID]bool
	sparesUntouched bool
	props           *boardProps
}

// mayLetALandEnter reports whether the batch could put a land onto the
// battlefield, under controller when underOnly is set. typesChange is
// whether a static on the board could give an entering token a type it
// was not printed with: then every entry might be a land.
func (b batchEntries) mayLetALandEnter(controller uuid.UUID, underOnly, typesChange bool) bool {
	return b.mayMatch(controller, EntryWatch{Land: true, YourControl: underOnly}, boardTypeChange{cardTypes: typesChange}, false, false)
}

// mayMatch reports whether the batch could put onto the battlefield a
// permanent that the entry filter w of a row controlled by controller
// sees: under controller when w.YourControl is set, a land when w.Land
// is, and one with a subtype of w.Subtypes when it lists any (#8203), a
// nontoken one when w.Nontoken is, one with power w.MinPower or more
// when it is set (#8494), an artifact when w.Artifact is, one with
// mana value w.MinManaValue or more when it is set (#8531), and an
// enchantment when w.Enchantment is (#9961), and one that may enter face
// down when w.FaceDown is: a token never does. powerChanges
// is whether a static or an entry replacement on the board could change
// an entering token's power: then its printed power is not read.
// manaValueChanges is the same for its mana value.
func (b batchEntries) mayMatch(controller uuid.UUID, w EntryWatch, tc boardTypeChange, powerChanges, manaValueChanges bool) bool {
	if b.unknown {
		return true
	}
	all := tc
	for _, e := range b.entries {
		tc := all.forEntry(e)
		if w.Nontoken && e.token {
			continue
		}
		if w.FaceDown && e.token {
			continue
		}
		if w.MinPower > 0 && e.powerKnown && !powerChanges && e.power < w.MinPower {
			continue
		}
		if w.YourControl && e.controller != controller {
			continue
		}
		if w.Land && e.nonland && !tc.cardTypes {
			continue
		}
		if len(w.Subtypes) > 0 && !e.mayHaveSubtype(w.Subtypes, tc.mayGive(w.Subtypes)) {
			continue
		}
		if w.Creature && !e.mayBeCreature(tc.cardTypes) {
			continue
		}
		if w.Keyword != "" && e.keywordsKnown && !keywordsInclude(e.keywords, w.Keyword) {
			continue
		}
		if w.Artifact && !e.mayBeArtifact(tc.cardTypes) {
			continue
		}
		if w.Enchantment && !e.mayBeEnchantment(tc.cardTypes) {
			continue
		}
		if w.MinManaValue > 0 && e.manaValueKnown && !manaValueChanges && e.manaValue < w.MinManaValue {
			continue
		}
		return true
	}
	return false
}

// entersUnder reports whether the item can put a permanent onto the
// battlefield under player p: an entry it records under p, or one it
// emits without recording what enters (#8298).
func (a *triggerAccess) entersUnder(p uuid.UUID) bool {
	if a.emits[EventETB] && len(a.entries) == 0 {
		return true
	}
	for _, e := range a.entries {
		if e.controller == p {
			return true
		}
	}
	return false
}

// entryJoinsReadSetLocked reports whether a can put onto the
// battlefield, under b's controller, a permanent that one of b's set
// reads counts as it resolves (#8475): a creature with one of
// b.subtypeReads, any creature for b.creatureSetReads, a creature
// entering attacking for b.attackingSetReads (#8537), a land for
// b.landSetReads and b.landReads. An item that emits an entry without recording it, and
// an entry whose type the footprint doesn't know, may be anything; so
// may every entering token while a static on the board could give it a
// type it was not printed with (boardChangesTypesLocked).
//
// Caller must hold g.mu.
func (g *Game) entryJoinsReadSetLocked(a, b *triggerAccess) bool {
	if a.emits[EventETB] && len(a.entries) == 0 {
		return true
	}
	var typesChange *boardTypeChange
	changes := func() boardTypeChange {
		if typesChange == nil {
			v := g.boardTypeChangesLocked()
			typesChange = &v
		}
		return *typesChange
	}
	for _, e := range g.entriesWithAddersLocked(a) {
		if e.controller != b.controller {
			continue
		}
		if (b.landSetReads || b.landReads) && (!e.nonland || changes().cardTypes) {
			return true
		}
		if b.creatureSetReads && e.mayBeCreature(changes().cardTypes) {
			return true
		}
		if b.artifactCreatureSetReads && (e.mayBeCreature(changes().cardTypes) || e.mayBeArtifact(changes().cardTypes)) {
			return true
		}
		if b.artifactValueReads && e.mayBeArtifact(changes().cardTypes) {
			return true
		}
		if b.attackingSetReads && e.attacking && e.mayBeCreature(changes().cardTypes) {
			return true
		}
		if len(b.subtypeReads) > 0 && e.mayBeCreature(changes().cardTypes) && e.mayHaveSubtype(b.subtypeReads, changes().mayGive(b.subtypeReads)) {
			return true
		}
	}
	return false
}

// writesAnything reports whether the item changes any game state a
// static ability's output could depend on.
func (a *triggerAccess) writesAnything() bool {
	return len(a.writes) > 0 || len(a.life) > 0 || len(a.cards) > 0 || a.monarch ||
		a.emits[EventTokenCreated] || a.emits[EventPlayerCounterPlaced] || a.emits[EventZoneMove]
}

// writesOnlyLife reports whether the only state the item changes is
// life totals (a gain, a loss, damage to players).
func (a *triggerAccess) writesOnlyLife() bool {
	return len(a.life) > 0 && len(a.writes) == 0 && len(a.cards) == 0 && !a.monarch &&
		!a.emits[EventTokenCreated] && !a.emits[EventPlayerCounterPlaced] && !a.emits[EventZoneMove]
}

// writesOnlyLifeAndDraws reports whether the only state the item changes
// is life totals and cards drawn from the top of a library into a hand
// (#8127): no object, no mill, scry or surveil, no zone move, token,
// player counter or designation. A draw moves a card between two hidden
// zones, which a static ability reads only when it declares a hand or a
// library (DependsOnHandSize, DependsOnLibraryTop, DependsOnLibrarySize;
// layerVersionBump re-runs the layer pass on a hand-only move only for
// those).
func (a *triggerAccess) writesOnlyLifeAndDraws() bool {
	if len(a.writes) > 0 || a.monarch || a.emits[EventTokenCreated] || a.emits[EventPlayerCounterPlaced] || a.emits[EventZoneMove] {
		return false
	}
	for p := range a.cards {
		if a.beyondDraw[p] || a.draws[p] == 0 {
			return false
		}
	}
	return len(a.life) > 0 || len(a.cards) > 0
}

// layerStatics is what the board's static abilities can do to a
// characteristic an item reads: whether any static can change power or
// toughness at all, and whether any of those reads a life total.
type layerStatics struct {
	pt, life bool
	// cards is set when one of those statics declares that its output
	// reads a hand or a library (DependsOnHandSize, DependsOnLibraryTop,
	// DependsOnLibrarySize): then a draw can change it too (#8127).
	cards bool
	// ptCard and lifeCard name the first card behind each flag, for
	// the sentence that says why the prompt was asked.
	ptCard, lifeCard string
	// ptOpen is set when a static that can change power or toughness
	// does not declare FixedPT, and ptOpenCard names the first card
	// behind it. Without it, every such static adds a fixed amount to
	// the object its source is attached to, and fixedSources are those
	// sources (#8540).
	ptOpen       bool
	ptOpenCard   string
	fixedSources []uuid.UUID
	// ptOpenOther is set when one of the statics behind ptOpen does not
	// declare PerObject either, and ptOpenOtherCard names the first card
	// behind it. Without it, every open static is a PerObject one, and
	// perObjectSources are their sources (#10216).
	ptOpenOther      bool
	ptOpenOtherCard  string
	perObjectSources []uuid.UUID
	// ptTaxOpen is set when a static that can change power or toughness
	// declares neither FixedPT nor ReadsCreaturesOnly: one a tax's
	// payment, draw or countered spell could change (#8540).
	ptTaxOpen bool
	// anyLife and anyCards are set when any static, in any layer, reads
	// a life total, or a hand or the top of a library: what a board
	// condition can see change when another item only moves life or
	// cards (#3033).
	anyLife, anyCards bool
}

// layerStaticsLocked reads the battlefield and the emblems for static
// abilities that can change a creature's power or toughness: layer 7,
// a copy effect (layer 1), or an ability removal that could take away
// a characteristic-defining ability. The layer engine's contract
// (layerVersionBump) is that such a static's output depends on the
// battlefield, counters, taps and the turn, plus a life total or a
// hand only when it declares so; the check leans on the first half to
// stay conservative and on DependsOnLifeTotal to let a batch that only
// moves life totals through, and on DependsOnHandSize,
// DependsOnLibraryTop and DependsOnLibrarySize to let one that only moves
// life totals and draws through (#8127).
//
// Caller must hold g.mu.
func (g *Game) layerStaticsLocked() layerStatics {
	return g.layerStaticsSkippingLocked(nil)
}

// layerStaticsSkippingLocked is layerStaticsLocked without the statics
// skip reports true for, given the card that has them.
//
// Caller must hold g.mu.
func (g *Game) layerStaticsSkippingLocked(skip func(st *StaticAbility, c *Card) bool) layerStatics {
	var out layerStatics
	zones := []*Zone{g.Battlefield}
	for _, p := range g.Seats {
		if p != nil {
			zones = append(zones, p.Emblems)
		}
	}
	for _, z := range zones {
		if z == nil {
			continue
		}
		for i := range z.Cards {
			d := catalogDef(catalogAbilityKeyOf(&z.Cards[i]))
			if d == nil {
				continue
			}
			for _, st := range d.Static {
				if skip != nil && skip(&st, &z.Cards[i]) {
					continue
				}
				out.anyLife = out.anyLife || st.DependsOnLifeTotal
				out.anyCards = out.anyCards || st.DependsOnHandSize || st.DependsOnLibraryTop || st.DependsOnLibrarySize
				if st.Layer == Layer7PT || st.Layer == Layer1Copy || st.RemovesAbilities {
					if !out.pt {
						out.ptCard = whyCardName(z.Cards[i])
					}
					out.pt = true
					fixed := st.FixedPT && st.Layer == Layer7PT && !st.RemovesAbilities
					switch {
					case fixed:
						out.fixedSources = append(out.fixedSources, z.Cards[i].InstanceID)
					case !out.ptOpen:
						out.ptOpen, out.ptOpenCard = true, whyCardName(z.Cards[i])
					}
					switch {
					case fixed:
					case st.PerObject && st.Layer == Layer7PT && !st.RemovesAbilities:
						out.perObjectSources = append(out.perObjectSources, z.Cards[i].InstanceID)
					case !out.ptOpenOther:
						out.ptOpenOther, out.ptOpenOtherCard = true, whyCardName(z.Cards[i])
					}
					if !fixed && !(st.ReadsCreaturesOnly && st.Layer == Layer7PT && !st.RemovesAbilities) {
						out.ptTaxOpen = true
					}
					out.cards = out.cards || st.DependsOnHandSize || st.DependsOnLibraryTop || st.DependsOnLibrarySize
					if st.DependsOnLifeTotal {
						if !out.life {
							out.lifeCard = whyCardName(z.Cards[i])
						}
						out.life = true
					}
				}
			}
		}
	}
	return out
}

func newTriggerAccess(controller uuid.UUID) triggerAccess {
	return triggerAccess{
		controller:   controller,
		reads:        map[uuid.UUID]bool{},
		writes:       map[uuid.UUID]bool{},
		pumped:       map[uuid.UUID]bool{},
		countersOn:   map[uuid.UUID]bool{},
		tokenWatches: map[EventKind]bool{},
		life:         map[uuid.UUID]lifeDirection{},
		lifeLoss:     map[uuid.UUID]int{},
		cards:        map[uuid.UUID]bool{},
		beyondDraw:   map[uuid.UUID]bool{},
		buries:       map[uuid.UUID]bool{},
		handMoves:    map[uuid.UUID]lifeDirection{},
		landWatches:  map[EventKind]bool{},
		draws:        map[uuid.UUID]int{},
		playerReads:  map[uuid.UUID]bool{},
		lifeReads:    map[uuid.UUID]lifeDirection{},
		handReads:    map[uuid.UUID]lifeDirection{},
		emits:        map[EventKind]bool{},
		manaPools:    map[uuid.UUID]bool{},

		energyOf:        map[uuid.UUID]bool{},
		energyChanged:   map[uuid.UUID]bool{},
		experienceReads: map[uuid.UUID]bool{},
	}
}

// emitLibraryExile emits the zone move of a step that exiles cards from a
// library and nothing else: a card move, but one that neither puts a card
// into a graveyard nor takes one out, so a GraveyardWatch.
// GraveyardMovesOnly row does not see it (#9874).
func (a *triggerAccess) emitLibraryExile() {
	a.libraryExileStep = true
	a.emit(EventZoneMove)
	a.libraryExileStep = false
}

// emitDamageTo emits EventDealDamage, plus any other kinds, for a step
// whose damage goes only to the permanents named, and to players if any
// (#10403): a "whenever this creature is dealt damage" row of any other
// permanent can't see it (damageWatchSetAside).
func (a *triggerAccess) emitDamageTo(permanents []uuid.UUID, kinds ...EventKind) {
	a.damagedPermanents = append(a.damagedPermanents, permanents...)
	a.damageNamed = true
	a.emit(append([]EventKind{EventDealDamage}, kinds...)...)
	a.damageNamed = false
}

func (a *triggerAccess) emit(kinds ...EventKind) {
	fromLibrary := a.libraryExileStep
	for _, k := range kinds {
		if k == EventMill || k == EventSurveil {
			fromLibrary = true
		}
	}
	for _, k := range kinds {
		a.emits[k] = true
		if k == EventSacrifice && !a.sacrificedNotNoncreatureToken {
			a.tokenSacrificeMay = true
		}
		if k == EventZoneMove && !a.tokenStep {
			a.nonTokenZoneMove = true
			a.permanentZoneMove = a.permanentZoneMove || !fromLibrary
			a.graveyardSideMove = a.graveyardSideMove || !a.libraryExileStep
		}
		if k == EventDealDamage && !a.hitNoted {
			a.hitUnknown = true
		}
		if k == EventDealDamage && !a.playerDamageStep && !a.damageNamed {
			a.permanentDamage = true
		}
		if k == EventLTB && !a.leaverExiled {
			a.permanentMayDie = true
		}
		if k == EventLTB && !a.leaverNotCreature {
			a.creatureMayLeave = true
			if a.leaversNamed {
				a.creatureLeavers = append(a.creatureLeavers, a.stepLeavers...)
			} else {
				a.creatureLeaverUnknown = true
			}
		}
	}
}

// TriggerOrderReason says why a seat was asked to order its triggers
// (ADR 0018's #3013 amendment, sub-PR 1). It is the first thing the
// skips found that could make the order show, and it is what
// cmdctrl_trigger_order_prompts_total counts by. Every value is in
// TriggerOrderReasons, and metrics' closed label set for the counter
// holds each one (TestTriggerOrderReasonsAreMetricLabels).
type TriggerOrderReason string

const (
	// TriggerOrderReasonAlways: the seat chose Always ask (#1530, #1968).
	TriggerOrderReasonAlways TriggerOrderReason = "always"
	// TriggerOrderReasonUndescribed: an item the check cannot describe:
	// a row with no footprint (a hand-written closure, a "you may", a
	// mode clause, a clause built from the trigger), a Build whose item
	// is not plain, an item with Params, a payload, X or a division of
	// its own, or an item that is not a stamped catalog trigger.
	TriggerOrderReasonUndescribed TriggerOrderReason = "undescribed"
	// TriggerOrderReasonBoardOpaque: triggerOrderBoardOpaqueLocked gave
	// up on the board (a permanent whose text the engine leaves to the
	// table, a rules-bearing slot, a state trigger, a player static, a
	// continuing effect that is more than a characteristic change).
	TriggerOrderReasonBoardOpaque TriggerOrderReason = "board_opaque"
	// TriggerOrderReasonReactor: something in the game watches an event
	// kind the batch causes (somethingReactsLocked).
	TriggerOrderReasonReactor TriggerOrderReason = "reactor"
	// TriggerOrderReasonRipple: an object the batch writes is named by a
	// delayed trigger, a duration or another card's record
	// (writtenObjectsRippleLocked).
	TriggerOrderReasonRipple TriggerOrderReason = "ripple"
	// TriggerOrderReasonElimination: a player the batch could take out
	// of the game is its controller, or is touched by another item.
	TriggerOrderReasonElimination TriggerOrderReason = "elimination"
	// TriggerOrderReasonObjectTie: two items touch one object and at
	// least one of them writes it.
	TriggerOrderReasonObjectTie TriggerOrderReason = "object_tie"
	// TriggerOrderReasonRules: an item writes an object whose abilities
	// shape the rules the other items resolve under.
	TriggerOrderReasonRules TriggerOrderReason = "rules"
	// TriggerOrderReasonLibrary: two items both touch one player's
	// library or graveyard.
	TriggerOrderReasonLibrary TriggerOrderReason = "library"
	// TriggerOrderReasonMonarch: two items both make their controller
	// the monarch.
	TriggerOrderReasonMonarch TriggerOrderReason = "monarch"
	// TriggerOrderReasonCharacteristic: an item reads a characteristic
	// through the layers (an amount equal to the trigger subject's
	// toughness), and another item changes something a static on the
	// board could read to compute it (#3013).
	TriggerOrderReasonCharacteristic TriggerOrderReason = "characteristic"
	// TriggerOrderReasonCondition: an item's intervening "if" reads state
	// another item in the batch can change (#3033).
	TriggerOrderReasonCondition TriggerOrderReason = "condition"
	// TriggerOrderReasonMana: an item may spend a player's mana as it
	// resolves (a ward's payer), and another spends it too or changes
	// what that player can pay with (#8342).
	TriggerOrderReasonMana TriggerOrderReason = "mana"
	// TriggerOrderReasonDecision: a described "you may" is decided as it
	// resolves, and another item could change what its chooser knows by
	// then (#7821's optionalOrderShows). Its sentence used to be the
	// undescribed one, which named a row the check had described (#8342).
	TriggerOrderReasonDecision TriggerOrderReason = "decision"
	// TriggerOrderReasonEnergy: an item may pay energy as it resolves, and
	// another pays it too or changes how much there is (#8489).
	TriggerOrderReasonEnergy TriggerOrderReason = "energy"
)

// TriggerOrderReasons is every TriggerOrderReason, in a fixed order.
func TriggerOrderReasons() []TriggerOrderReason {
	return []TriggerOrderReason{
		TriggerOrderReasonAlways, TriggerOrderReasonUndescribed, TriggerOrderReasonBoardOpaque,
		TriggerOrderReasonReactor, TriggerOrderReasonRipple, TriggerOrderReasonElimination,
		TriggerOrderReasonObjectTie, TriggerOrderReasonRules, TriggerOrderReasonLibrary,
		TriggerOrderReasonMonarch, TriggerOrderReasonCharacteristic, TriggerOrderReasonCondition,
		TriggerOrderReasonMana, TriggerOrderReasonDecision, TriggerOrderReasonEnergy,
	}
}

// seatNeedsTriggerOrderLocked is seatNeedsTriggerOrder with the board
// in hand: in "when it matters" mode (and for a mode this binary does
// not know, which behaves as the default) a batch the pure skips would
// ask about is also skipped when its items are pairwise independent.
//
// Caller must hold g.mu.
func (g *Game) seatNeedsTriggerOrderLocked(items []*StackItem, mode TriggerOrderMode) bool {
	ask, _ := g.triggerOrderAskLocked(items, mode)
	return ask
}

// triggerOrderAskLocked is seatNeedsTriggerOrderLocked with the reason
// it asked. The reason is empty when it does not ask, and it never
// changes whether it asks.
//
// Caller must hold g.mu.
func (g *Game) triggerOrderAskLocked(items []*StackItem, mode TriggerOrderMode) (bool, TriggerOrderReason) {
	ask, why := g.triggerOrderAskWhyLocked(items, mode)
	return ask, why.reason
}

// triggerOrderAskWhyLocked is triggerOrderAskLocked with the facts the
// prompt's sentence names (trigger_order_why.go). Same decision, same
// reason: the extra detail is read off what the check already found.
//
// Caller must hold g.mu.
func (g *Game) triggerOrderAskWhyLocked(items []*StackItem, mode TriggerOrderMode) (bool, triggerOrderWhy) {
	if !seatNeedsTriggerOrder(items, mode) {
		// The one skip the board is asked about again: an identical
		// batch whose items read their triggering subjects (#3021).
		if w, shows := g.identicalBatchOrderShowsLocked(items, mode); shows {
			return true, w
		}
		return false, triggerOrderWhy{}
	}
	if mode == TriggerOrderAlways || mode == TriggerOrderNever {
		return true, triggerOrderWhy{reason: TriggerOrderReasonAlways}
	}
	if w := g.triggerOrderConflictLocked(items); w.reason != "" {
		return true, w
	}
	return false, triggerOrderWhy{}
}

// triggerOrderConflictLocked reports "" when every order of items gives
// the same game: each item is described by its row's footprint, nothing
// on the board reacts to what any of them does, and no two of them
// touch the same thing in a way whose order shows. Otherwise it returns
// the first reason it found that the order could show. (Before #3013
// this was triggersIndependentLocked, a bool.)
//
// Caller must hold g.mu.
func (g *Game) triggerOrderConflictLocked(items []*StackItem) triggerOrderWhy {
	if len(items) < 2 {
		return triggerOrderWhy{reason: TriggerOrderReasonUndescribed}
	}
	// #8574: a legacy "goad — the goad ends" item does nothing wherever
	// it resolves (EndsOnlyExpiredGoads, #7710), so a batch with one
	// other item gives the same game in every order, even when that
	// item is a closure the check can't describe or the board is
	// opaque: whatever the one item does, and whatever reacts to it,
	// the goad items beside it still do nothing.
	if oneItemBesideExpiredGoads(items) {
		return triggerOrderWhy{}
	}
	var stateWatches []stateWatchRef
	if card, opaque := g.triggerOrderBoardOpaqueLocked(&stateWatches); opaque {
		return triggerOrderWhy{reason: TriggerOrderReasonBoardOpaque, card: card}
	}
	// Mana taxes charged to one player share that player's mana, and their
	// order still decides nothing (#7755, trigger_tax_batch.go).
	if why, taxes := g.taxBatchWhyLocked(items); taxes {
		return why
	}
	accs := make([]triggerAccess, len(items))
	for i, t := range items {
		a, ok := g.triggerAccessLocked(t)
		if !ok {
			return triggerOrderWhy{reason: TriggerOrderReasonUndescribed, card: g.whyCardNameLocked(t.SourceCardID)}
		}
		if !g.addSagaSacrificeLocked(&a, t) {
			return triggerOrderWhy{reason: TriggerOrderReasonUndescribed, card: g.whyCardNameLocked(t.SourceCardID)}
		}
		a.source = t.SourceCardID
		accs[i] = a
	}
	if i, past := g.ownResolutionsPastLocked(items, accs); past {
		return triggerOrderWhy{reason: TriggerOrderReasonUndescribed, card: g.whyCardNameLocked(items[i].SourceCardID)}
	}
	if i, tie := onceEachTurnTie(items, accs); tie {
		return triggerOrderWhy{reason: TriggerOrderReasonCondition, card: g.whyCardNameLocked(items[i].SourceCardID), counts: "its once-each-turn use"}
	}
	if id, taken := g.lastCounterTakenLocked(accs); taken {
		return triggerOrderWhy{reason: TriggerOrderReasonRules, card: g.whyCardNameLocked(id)}
	}
	if id, reached := g.counterThresholdReachedLocked(accs); reached {
		return triggerOrderWhy{reason: TriggerOrderReasonRules, card: g.whyCardNameLocked(id)}
	}
	if id, crossed := g.ownCounterThresholdCrossedLocked(accs); crossed {
		return triggerOrderWhy{reason: TriggerOrderReasonRules, card: g.whyCardNameLocked(id)}
	}
	// A state trigger the board check read past (#8153) still makes the
	// batch ask when an item could make its state true: then it triggers
	// partway through the batch, after some items and before others.
	for _, w := range stateWatches {
		for i := range accs {
			if g.stateWatchMadeTrueLocked(w, &accs[i]) {
				return triggerOrderWhy{reason: TriggerOrderReasonBoardOpaque, card: w.card}
			}
		}
	}
	if i, shows := optionalOrderShows(accs); shows {
		return triggerOrderWhy{reason: TriggerOrderReasonDecision, card: g.whyCardNameLocked(items[i].SourceCardID), player: accs[i].chooser, pick: accs[i].picks}
	}
	// A described "whenever a player draws" row on the board adds one
	// item per card the batch draws, above the items still waiting
	// (#8152). Those items are read as more items of the batch, and the
	// row is set aside as a reactor, so its triggers have to commute with
	// every item like any other.
	batch := len(accs)
	printed := len(items)
	// A "When this dies" row of a permanent an item writes adds its item
	// after that death (#9121: blitz's own draw). Read first, so that what
	// it does feeds the draw and gain watchers below.
	deathItems, deathAccs, deathRows := g.inducedOwnDeathItemsLocked(accs)
	if len(deathItems) > 0 {
		items = append(items[:len(items):len(items)], deathItems...)
		accs = append(accs, deathAccs...)
	}
	// A described "whenever a creature you control dies" row adds one
	// item per creature the batch names as leaving that its filter may
	// see (#10346). Read the same way.
	leaveItems, leaveAccs, leaveRows := g.inducedDeathItemsLocked(accs)
	if len(leaveItems) > 0 {
		items = append(items[:len(items):len(items)], leaveItems...)
		accs = append(accs, leaveAccs...)
	}
	for r := range leaveRows {
		if deathRows == nil {
			deathRows = map[inducedRow]bool{}
		}
		deathRows[r] = true
	}
	// A described "whenever a creature enters" row on the board adds one
	// item per permanent the batch puts onto the battlefield that its
	// filter may see, above the items still waiting (#9791). Read the
	// same way as a draw watcher's.
	entryItems, entryAccs, entryRows := g.inducedEntryItemsLocked(accs)
	if len(entryItems) > 0 {
		items = append(items[:len(items):len(items)], entryItems...)
		accs = append(accs, entryAccs...)
	}
	var pre batchDraws
	for i := range accs {
		pre.add(&accs[i])
	}
	inducedItems, inducedAccs, induced := g.inducedDrawItemsLocked(accs, pre)
	for r := range deathRows {
		if induced == nil {
			induced = map[inducedRow]bool{}
		}
		induced[r] = true
	}
	if len(inducedItems) > 0 {
		items = append(items[:len(items):len(items)], inducedItems...)
		accs = append(accs, inducedAccs...)
	}

	// A described "whenever you gain life" row adds one item per gain the
	// batch makes its controller (#8553). Read the same way.
	gainItems, gainAccs, gainRows := g.inducedGainItemsLocked(accs)
	if len(gainItems) > 0 {
		items = append(items[:len(items):len(items)], gainItems...)
		accs = append(accs, gainAccs...)
	}
	for r := range gainRows {
		if induced == nil {
			induced = map[inducedRow]bool{}
		}
		induced[r] = true
	}
	// A described "the first time an opponent loses life during each of
	// their turns" row adds at most one item, after the first loss the
	// batch causes (#8580). Read the same way.
	lossItems, lossAccs, lossRows := g.inducedFirstLossItemsLocked(accs, len(induced) > 0)
	if len(lossItems) > 0 {
		items = append(items[:len(items):len(items)], lossItems...)
		accs = append(accs, lossAccs...)
	}
	for r := range lossRows {
		if induced == nil {
			induced = map[inducedRow]bool{}
		}
		induced[r] = true
	}
	for r := range entryRows {
		if induced == nil {
			induced = map[inducedRow]bool{}
		}
		induced[r] = true
	}
	// A counter one of those added items puts on a permanent can carry its
	// count across a static's threshold too (#8817: Blech's on a creature
	// that gains flying at four).
	if len(accs) > batch {
		if id, crossed := g.ownCounterThresholdCrossedLocked(accs); crossed {
			return triggerOrderWhy{reason: TriggerOrderReasonRules, card: g.whyCardNameLocked(id)}
		}
	}
	emits := map[EventKind]bool{}
	written := map[uuid.UUID]bool{}
	loss := map[uuid.UUID]int{}
	draws := map[uuid.UUID]int{}
	for _, a := range accs {
		for k := range a.emits {
			emits[k] = true
		}
		for id := range a.writes {
			written[id] = true
		}
		for p, n := range a.lifeLoss {
			loss[p] += n
		}
		for p, n := range a.draws {
			draws[p] += n
		}
	}
	// Damage a plain prevention record stops is prevented instead (#8094),
	// which a "whenever damage is prevented" row watches (Selfless Squire).
	if emits[EventDealDamage] && g.plainPreventionInPlayLocked() {
		emits[EventDamagePrevented] = true
	}
	var entries batchEntries
	var lives batchLives
	var drawers batchDraws
	var counters batchCounters
	entries.damageOnlyToPlayers = true
	var dealers batchDealers
	for _, a := range accs {
		entries.damageOnlyToPlayers = entries.damageOnlyToPlayers && !a.permanentDamage
		// A replacement on the board can send damage elsewhere (CR 614.1:
		// Pariah's "dealt to this creature instead"), so a named
		// recipient is read only without one.
		if len(a.damagedPermanents) > 0 && g.damageReplacedOnBoardLocked() {
			entries.damageOnlyToPlayers = false
		}
		for _, id := range a.damagedPermanents {
			if entries.damagedPermanents == nil {
				entries.damagedPermanents = map[uuid.UUID]bool{}
			}
			entries.damagedPermanents[id] = true
		}
		lives.add(&a)
		drawers.add(&a)
		counters.add(&a)
		dealers.add(&a)
		if a.emits[EventETB] && len(a.entries) == 0 {
			entries.unknown = true
		}
		entries.entries = append(entries.entries, a.entries...)
		entries.graveyard = entries.graveyard || a.graveyardFeed
		entries.cardMoves = entries.cardMoves || a.graveyardSideMove
		entries.creatureLeaves = entries.creatureLeaves || a.creatureMayLeave
		entries.permanentDies = entries.permanentDies || a.permanentMayDie
		entries.creatureLeaverUnknown = entries.creatureLeaverUnknown || a.creatureLeaverUnknown
		entries.creatureLeavers = append(entries.creatureLeavers, a.creatureLeavers...)
		for _, id := range a.finalityExiled {
			if entries.finalityExiled == nil {
				entries.finalityExiled = map[uuid.UUID]bool{}
			}
			entries.finalityExiled[id] = true
		}
		entries.noncreatureTokenSacrificed = entries.noncreatureTokenSacrificed || a.tokenSacrificeMay
	}
	// Who might leave the game while the batch resolves (CR 104.3b and
	// 104.3c, state-based losses checked between the resolutions): a player
	// the batch's life loss could bring to 0, or one it could make draw
	// from an empty library.
	eliminable := g.batchEliminableLocked(loss, draws)
	entries.written, entries.sparesUntouched, entries.props = written, batchSparesUntouched(accs, eliminable), &boardProps{}
	// The extra token a token adder makes beside each creation (#8382).
	entries.entries = append(entries.entries, g.tokenAdderEntriesLocked(emits)...)
	// The counters an entry-counter replacement read past as a reactor
	// puts on what enters (#8535).
	if g.entryCountersEmitLocked(emits, entries) {
		emits[EventCounterPlaced] = true
		counters.unknown = true
	}
	if who, kind, reacts := g.reactorLocked(emits, entries, lives, drawers, counters, dealers, induced); reacts {
		return who.why(kind)
	}
	// A token the batch creates with a keyword trigger that watches an
	// event the batch causes (evolve watches entering) reacts to the
	// items after its maker and not to those before it.
	var tokenTypesChange *boardTypeChange
	for _, a := range accs {
		for _, k := range sortedKinds(a.tokenWatches) {
			if emits[k] {
				return triggerOrderWhy{reason: TriggerOrderReasonReactor, event: k, token: true}
			}
		}
		// A token copy's filtered entry row, under its creator's control
		// (CR 111.2) and with no text change (CR 707.2), reacts only to
		// an entry its filter may see (#8708).
		for _, r := range a.tokenEntryRows {
			if emits[EventETB] && !g.entryWatchSetAsideLocked(r, &Card{Controller: a.controller}, emits, entries, &tokenTypesChange) {
				return triggerOrderWhy{reason: TriggerOrderReasonReactor, event: EventETB, token: true}
			}
		}
	}
	// A land one item may put onto the battlefield with a trigger that
	// watches what another item does (#8572).
	for i := range accs {
		for _, k := range sortedKinds(accs[i].landWatches) {
			for j := range accs {
				if i != j && accs[j].emits[k] {
					return triggerOrderWhy{reason: TriggerOrderReasonReactor, event: k}
				}
			}
		}
	}
	if g.writtenObjectsRippleLocked(written) {
		w := triggerOrderWhy{reason: TriggerOrderReasonRipple}
		// Name the first written object the records mention, if one alone does.
		for _, id := range sortedIDs(written) {
			if g.writtenObjectsRippleLocked(map[uuid.UUID]bool{id: true}) {
				w.card = g.whyCardNameLocked(id)
				break
			}
		}
		return w
	}
	// A "can't gain life" or a player's hexproof the board check read past
	// (#8440) still makes the batch ask when it could start or stop partway.
	if card, may := g.ruleStaticConflictLocked(accs, eliminable); may {
		return triggerOrderWhy{reason: TriggerOrderReasonBoardOpaque, card: card}
	}
	// A controller who can leave the game takes the rest of the batch
	// with them (CR 800.4a), so where they leave in it shows.
	for _, a := range accs {
		if eliminable[a.controller] {
			return triggerOrderWhy{reason: TriggerOrderReasonElimination, player: a.controller}
		}
		// A player who has left can't pay a tax (#8736): whether they are
		// still there when it resolves shows.
		for _, p := range sortedIDs(a.manaOf) {
			if eliminable[p] {
				return triggerOrderWhy{reason: TriggerOrderReasonElimination, player: p}
			}
		}
	}
	// At a Star table the first departure that completes a pair ends the
	// game mid-batch (star_trigger_order.go, trig127).
	if w, shows := g.starDepartureOrderLocked(items, accs); shows {
		return w
	}
	if w := g.keywordGrantConflictLocked(items, accs, printed, eliminable); w.reason != "" {
		return w
	}
	if p, low := g.entryGainNearLethalLocked(accs, loss); low {
		return triggerOrderWhy{reason: TriggerOrderReasonElimination, player: p}
	}
	// The board's layer statics, read once and only for a batch with a
	// characteristic read in it.
	var st *layerStatics
	statics := func() layerStatics {
		if st == nil {
			v := g.layerStaticsLocked()
			st = &v
		}
		return *st
	}
	for i := range accs {
		for j := i + 1; j < len(accs); j++ {
			if !accs[i].ownReads && !accs[j].ownReads && interchangeableItems(items[i], items[j]) {
				continue
			}
			// The pairwise form of the #1511 skip: two Commutes items (two
			// exalted pumps of the lone attacker from two sources) leave the
			// same board in either order, so only their places among the
			// other items can show (trig60).
			if commutesForOrdering(items[i]) && commutesForOrdering(items[j]) {
				continue
			}
			if sameTapOfOneTarget(items[i], items[j], &accs[i], &accs[j]) {
				continue
			}
			if sameKeywordOnOneSubject(items[i], items[j], &accs[i], &accs[j]) {
				continue
			}
			if g.plusOneCountersCommuteLocked(&accs[i], &accs[j]) {
				continue
			}
			if w := g.accessesConflictLocked(&accs[i], &accs[j], eliminable, statics); w.reason != "" {
				return w
			}
			if w := g.accessesConflictLocked(&accs[j], &accs[i], eliminable, statics); w.reason != "" {
				return w
			}
		}
	}
	return triggerOrderWhy{}
}

// oneItemBesideExpiredGoads reports a batch in which every item but at
// most one is a legacy "goad — the goad ends" delayed trigger (#8574).
// Those end nothing in this binary, and nothing in a batch can change
// that (EndsOnlyExpiredGoads), so the order of the batch shows nowhere.
func oneItemBesideExpiredGoads(items []*StackItem) bool {
	others := 0
	for _, t := range items {
		if !t.EndsOnlyExpiredGoads() {
			others++
		}
	}
	return others <= 1
}

// sortedKinds lists a set of event kinds in a fixed order.
func sortedKinds(set map[EventKind]bool) []EventKind {
	out := make([]EventKind, 0, len(set))
	for k := range set {
		out = append(out, k)
	}
	sort.Slice(out, func(i, j int) bool { return out[i] < out[j] })
	return out
}

// accessesConflictLocked reports whether a's writes can change what b
// reads or writes, as the reason they conflict (with the facts its
// sentence names), or the zero value when they don't. Called both ways
// round for each pair.
func (g *Game) accessesConflictLocked(a, b *triggerAccess, eliminable map[uuid.UUID]bool, statics func() layerStatics) triggerOrderWhy {
	if a.rules {
		return triggerOrderWhy{reason: TriggerOrderReasonRules, card: g.whyCardNameLocked(a.source)}
	}
	// a's controller picks a mana colour as a resolves, and b can show
	// that player a hidden card first: a library, hand or graveyard b
	// touches, or a step that reveals. Picked after the card is seen,
	// the colour can follow it (#8463).
	if a.manaPick && (b.cards[a.controller] || b.draws[a.controller] > 0 || b.reveals()) {
		return triggerOrderWhy{reason: TriggerOrderReasonUndescribed, card: g.whyCardNameLocked(a.source)}
	}
	// b proliferates (#8464): it chooses among the permanents and players
	// with counters as it resolves, so a counter a puts anywhere, a
	// permanent a puts onto or off the battlefield or changes, can change
	// that set. Its choice is a pick, like a's mana colour above: made
	// after its controller sees a hidden card a shows them, it can follow
	// that card.
	if b.counterSetReads && (g.counterSetSeesLocked(a) || a.cards[b.controller] || a.draws[b.controller] > 0 || a.reveals()) {
		return triggerOrderWhy{reason: TriggerOrderReasonReactor, card: g.whyCardNameLocked(b.source), event: EventCounterPlaced}
	}
	// b makes a token sized by the graveyards, something on the board
	// could lower its toughness, and a can change a graveyard: whether the
	// token dies as it enters can depend on the order (#8617).
	if b.graveyardCDA && graveyardMayChange(a) {
		if card, ok := g.enteringToughnessStaticLocked(); ok {
			return triggerOrderWhy{reason: TriggerOrderReasonCharacteristic, card: card, token: true}
		}
	}
	// b makes a token copy whose size grows with the permanents (#10406).
	if b.growingCopy {
		if why, ok := g.growingCopyOrderShowsLocked(a, b); ok {
			return why
		}
	}
	// b's controller picks a land as b resolves (#8572): from their hand,
	// or one they control. A card a adds to that hand first, or a hidden
	// one it shows, can change the pick.
	if b.handPick && (a.draws[b.controller] > 0 || a.cards[b.controller] || a.reveals()) {
		return triggerOrderWhy{reason: TriggerOrderReasonLibrary}
	}
	if b.attackPick {
		if attackPickLearnsFrom(a, b) {
			return triggerOrderWhy{reason: TriggerOrderReasonDecision, card: g.whyCardNameLocked(b.source), player: b.controller, pick: true}
		}
		if a.mayAddAttackTarget() {
			return triggerOrderWhy{reason: TriggerOrderReasonReactor, card: g.whyCardNameLocked(b.source), event: EventETB}
		}
	}
	// b goads every suspected creature as it resolves, and a suspects one
	// (#8686).
	if suspectedSetConflict(a, b) {
		return triggerOrderWhy{reason: TriggerOrderReasonCondition, card: g.whyCardNameLocked(b.source), counts: "the suspected creatures"}
	}
	// b reads the lands its controller controls, and a changes one.
	if b.landReads && g.changesLandsOfLocked(a, b.controller) {
		return triggerOrderWhy{reason: TriggerOrderReasonCondition, card: g.whyCardNameLocked(b.source)}
	}
	// b reads the artifacts its controller controls, and a changes one
	// (#9883).
	if b.artifactValueReads && g.changesArtifactsOfLocked(a, b.controller, statics) {
		return triggerOrderWhy{reason: TriggerOrderReasonCondition, card: g.whyCardNameLocked(b.source)}
	}
	// b asks whether its controller controls the artifact with the
	// greatest mana value, and a can change an artifact or add one that
	// could top or tie it (#10049).
	if b.greatestArtifactReads && g.changesGreatestArtifactLocked(a, b.controller, statics) {
		return triggerOrderWhy{reason: TriggerOrderReasonCondition, card: g.whyCardNameLocked(b.source)}
	}
	// b counts the creatures of a type as it resolves, and a gives a
	// permanent a type.
	if a.grantsTypes && len(b.subtypeReads) > 0 {
		return triggerOrderWhy{reason: TriggerOrderReasonCondition, card: g.whyCardNameLocked(b.source)}
	}
	// b counts the creatures of a type its controller controls as it
	// resolves (#8298), and a puts a permanent onto the battlefield
	// under that player that b's set could count: one entering before b
	// is counted, one after is not. An entry the footprint does not
	// place is read as anyone's, and one it does not type as anything;
	// a typed token outside b's set (a Clue beside Avenger of Zendikar's
	// Plants) is set aside (#8475).
	if (len(b.subtypeReads) > 0 || b.creatureSetReads || b.artifactCreatureSetReads || b.landSetReads || b.landReads || b.artifactValueReads || b.attackingSetReads) && a.entersUnder(b.controller) && g.entryJoinsReadSetLocked(a, b) {
		return triggerOrderWhy{reason: TriggerOrderReasonReactor, card: g.whyCardNameLocked(b.source), event: EventETB}
	}
	// b picks among every land on the battlefield as it resolves (#10049),
	// and a can put a land onto the battlefield under anyone.
	if b.anyLandSetReads && g.landMayEnterLocked(a) {
		return triggerOrderWhy{reason: TriggerOrderReasonReactor, card: g.whyCardNameLocked(b.source), event: EventETB}
	}
	// b lets each opponent choose a nontoken creature of theirs as it
	// resolves (#10126), and a can give one of them another.
	if b.opponentNontokenSetReads && g.opponentNontokenSetGrowsLocked(a, b) {
		return triggerOrderWhy{reason: TriggerOrderReasonReactor, card: g.whyCardNameLocked(b.source), event: EventETB}
	}
	// b untaps its controller's permanents with counters on them (#8741),
	// and a can add one to them.
	if b.counteredUntapReads && g.counteredSetMayGrowLocked(a, b.controller) || b.nonlandUntapReads && entersTappedUnder(a, b.controller) {
		return triggerOrderWhy{reason: TriggerOrderReasonReactor, card: g.whyCardNameLocked(b.source), event: EventCounterPlaced}
	}
	for _, p := range b.nonlandUntapOf {
		if entersTappedUnder(a, p) {
			return triggerOrderWhy{reason: TriggerOrderReasonReactor, card: g.whyCardNameLocked(b.source), event: EventCounterPlaced}
		}
	}
	// b counts the creatures that died this turn (#8741), and a takes a
	// permanent off the battlefield, or puts a card onto it that a static
	// could give 0 toughness (CR 704.5f). Every step that can kill a
	// permanent already there emits EventLTB, or is refused.
	if b.deathCountReads && (a.emits[EventLTB] || a.mayPutCreatureCard() && statics().pt) {
		return triggerOrderWhy{reason: TriggerOrderReasonReactor, card: g.whyCardNameLocked(b.source), event: EventLTB}
	}
	// b counts its controller's creatures with defender (#8990), and a
	// can change which those are.
	if b.defenderCountReads && g.defenderSetMayChangeLocked(a, b.controller) {
		return triggerOrderWhy{reason: TriggerOrderReasonReactor, card: g.whyCardNameLocked(b.source), event: EventETB}
	}
	if b.allAttackersRead && a.attackersMayGrow() {
		return triggerOrderWhy{reason: TriggerOrderReasonReactor, card: g.whyCardNameLocked(b.source), event: EventETB}
	}
	if w := g.combatHitConflictLocked(a, b); w.reason != "" {
		return w
	}
	if w := g.countedTypesConflictLocked(a, b, eliminable, statics); w.reason != "" {
		return w
	}
	if w := g.diesMoveConflictLocked(a, b); w.reason != "" {
		return w
	}
	if w := g.shrinkConflictLocked(a, b); w.reason != "" {
		return w
	}
	if w := g.speedConflictLocked(a, b); w.reason != "" {
		return w
	}
	if w := g.islandBounceConflictLocked(a, b, eliminable); w.reason != "" {
		return w
	}
	if a.pumpRules && (b.charReads || b.traitReads || b.boardReads) {
		return triggerOrderWhy{reason: TriggerOrderReasonRules, card: g.whyCardNameLocked(a.source)}
	}
	// b reads a characteristic through the layers, and a changes
	// something a static on the board could read to compute it: a life
	// total for a static that declares it reads one, anything else for
	// any static that can change power or toughness (#3013).
	if card, conflict := characteristicReadConflict(a, b, g.staticsReadByLocked(b, statics)); conflict {
		return triggerOrderWhy{reason: TriggerOrderReasonCharacteristic, card: card, life: accessLifeDirection(a)}
	}
	if a.monarch && b.monarch {
		return triggerOrderWhy{reason: TriggerOrderReasonMonarch}
	}
	if phasesConflict(a, b) {
		return triggerOrderWhy{reason: TriggerOrderReasonRules, card: g.whyCardNameLocked(a.source)}
	}
	// b sends its card to the battlefield or to hand by its controller's
	// experience counters, read as it resolves (#8581), and a gives a
	// player counters (the step does not say which kind) or
	// proliferates.
	if len(b.experienceReads) > 0 && a.emits[EventPlayerCounterPlaced] {
		return triggerOrderWhy{reason: TriggerOrderReasonCondition, card: g.whyCardNameLocked(b.source)}
	}
	// b may spend p's mana (a ward's payer, #8342): a spending p's mana
	// too, or changing what p can pay with, can change whether p pays.
	for _, p := range sortedIDs(b.manaOf) {
		if a.manaOf[p] {
			return triggerOrderWhy{reason: TriggerOrderReasonMana, player: p, both: true}
		}
		if a.entersUnder(p) || a.manaPools[p] || (a.landSetReads && a.controller == p) || g.writesObjectsOfLocked(a, p) {
			return triggerOrderWhy{reason: TriggerOrderReasonMana, player: p}
		}
	}
	// b may pay p's energy (#8489): a gives p energy, or pays it too, so
	// whether b's payment can be made (CR 118.3) can depend on the order.
	for _, p := range sortedIDs(b.energyOf) {
		if a.energyChanged[p] {
			return triggerOrderWhy{reason: TriggerOrderReasonEnergy, player: p, both: a.energyOf[p]}
		}
	}
	if w := g.mayPayConflictLocked(a, b); w.reason != "" {
		return w
	}
	// b's intervening "if" reads what a changes (#3033).
	if a.monarch && b.monarchRead {
		return triggerOrderWhy{reason: TriggerOrderReasonCondition, card: g.whyCardNameLocked(b.source)}
	}
	if b.nameReads && nameConditionSees(a, b) {
		return triggerOrderWhy{reason: TriggerOrderReasonCondition, card: g.whyCardNameLocked(b.source)}
	}
	if (b.boardReads && boardConditionSees(a, statics)) || g.upkeepRowConflictLocked(a, b, statics) {
		return triggerOrderWhy{reason: TriggerOrderReasonCondition, card: g.whyCardNameLocked(b.source)}
	}
	if g.powerComparisonSeesLocked(a, b) {
		return triggerOrderWhy{reason: TriggerOrderReasonCondition, card: g.whyCardNameLocked(b.source)}
	}
	if playerConditionSees(a, b) {
		return triggerOrderWhy{reason: TriggerOrderReasonCondition, card: g.whyCardNameLocked(b.source)}
	}
	if (b.graveyardReads && graveyardConditionSees(a)) || (b.spellCountReads && graveyardMayChange(a)) || (b.graveyardGrowOnly && g.graveyardMayShrinkLocked(a, b.controller)) {
		return triggerOrderWhy{reason: TriggerOrderReasonCondition, card: g.whyCardNameLocked(b.source)}
	}
	// A tie on one object asks, whatever the two do to it, unless both
	// only pump it (pumpsCommuteOn), only put +1/+1 counters on it
	// (countersAndGrantsCommuteOn), only add to its power and toughness
	// (ptAddsCommuteOn), one only adds to them and the other deals
	// printed damage from it (ptAddBesideFixedDamageLocked, #8722), or
	// only untap (untapsOnly), or one of them only gives it keywords and
	// the steps of both commute with that on one creature (#8089).
	// The first tie in ID order, found without sorting a.writes: a team
	// counter or pump writes every creature, and this runs for each pair
	// of the batch (trig119).
	if id, tie := firstIDWhere(a.writes, func(id uuid.UUID) bool {
		// A grant that also pumps the creature counts it as written, not
		// keyworded (foldKeyworded), so the grant is asked of the item
		// too (Salvation Colossus beside Aetherstorm Roc's counter, #9903).
		if (a.keyworded[id] || b.keyworded[id] || a.givesKeywords() || b.givesKeywords()) && keywordTieSteps(a.steps) && keywordTieSteps(b.steps) {
			return false
		}
		if !b.writes[id] && !b.reads[id] {
			return false
		}
		return !pumpsCommuteOn(a, b, id) && !countersAndGrantsCommuteOn(a, b, id) && !ptAddsCommuteOn(a, b, id) && !g.ptAddBesideFixedDamageLocked(a, b, id) &&
			!(untapsOnly(a) && untapsOnly(b)) && !damageSourceSpared(a, b, id) && !g.comparisonCommutesOnLocked(a, b, id)
	}); tie {
		return triggerOrderWhy{reason: TriggerOrderReasonObjectTie, card: g.whyCardNameLocked(id), both: b.writes[id]}
	}
	for p, dir := range a.life {
		// At a team table the life total is the team's (CR 810.9a), so
		// a gain to one teammate and a loss to the other meet on it.
		other := b.life[p]
		for _, q := range g.TeammatesLocked(g.playerByIDLocked(p)) {
			other |= b.life[q.ID]
		}
		// Gains commute with gains and losses with losses. A gain
		// and a loss commute too, unless the player could reach 0 in
		// between and lose (CR 704.5a).
		if other != 0 && other != dir && eliminable[p] {
			return triggerOrderWhy{reason: TriggerOrderReasonElimination, player: p}
		}
	}
	// Two draws commute: the same cards reach the hand whichever item
	// takes them. A draw that empties the library is the elimination
	// rule's, and a "whenever you draw" watcher the reactor rule's.
	for p := range a.cards {
		if b.cards[p] && (a.beyondDraw[p] || b.beyondDraw[p]) {
			return triggerOrderWhy{reason: TriggerOrderReasonLibrary}
		}
	}
	for _, p := range sortedIDs(a.buries) {
		if b.cards[p] && !footprintSparesGraveyard(b) {
			return triggerOrderWhy{reason: TriggerOrderReasonLibrary}
		}
	}
	for _, p := range sortedIDs(eliminable) {
		if !g.accessCanEliminateLocked(a, p) {
			continue
		}
		// a can take p out of the game: then whatever b does to p, or
		// to anything p owns or controls, depends on whether b comes
		// first. Another loss of life is the same either way.
		// A player who leaves takes their permanents with them (CR
		// 800.4a), which a board condition sees, and is no longer one
		// of the players a life or hand condition compares.
		if b.life[p]&lifeUp != 0 || b.cards[p] || b.playerReads[p] || b.boardReads || b.nameReads || b.readsOwnedSet() || b.graveyardReads || b.spellCountReads || b.graveyardGrowOnly || b.counterSetReads ||
			b.landReads || b.artifactValueReads || b.greatestArtifactReads || b.attackPick || b.lifeReads[p] != 0 || b.handReads[p] != 0 {
			return triggerOrderWhy{reason: TriggerOrderReasonElimination, player: p}
		}
		if g.touchesObjectsOfLocked(b, p) {
			return triggerOrderWhy{reason: TriggerOrderReasonElimination, player: p}
		}
	}
	return triggerOrderWhy{}
}

// pumpOnlySteps are the steps that do nothing but give a creature a
// positive +N/+N until end of turn (each declares itself only for a pump
// that is not negative): a layer-7c record that emits no event. Doubling
// a power is not one: it reads the power it doubles.
var pumpOnlySteps = map[FootprintKind]bool{
	FootprintPumpSource: true, FootprintPumpObject: true, FootprintPumpOtherAttackers: true, FootprintPumpTargets: true, FootprintPumpEachCreature: true,
}

// pumpOnlyStep reports a pumpOnlySteps step whose amount is a constant. A
// pump sized by its source's power (Jyoti, Moag Ancient, #9903) reads the
// power another pump of the source changes, so it isn't one.
func pumpOnlyStep(s FootprintStep) bool {
	return pumpOnlySteps[s.Kind] && !s.AmountFromSourcePower
}

// pumpOnlyAccess reports an item whose every step is a pumpOnlyStep.
func pumpOnlyAccess(a *triggerAccess) bool {
	if len(a.steps) == 0 || a.rules || len(a.countersOn) > 0 {
		return false
	}
	for _, s := range a.steps {
		if !pumpOnlyStep(s) {
			return false
		}
	}
	return true
}

// pumpsCommuteOn reports two items that both only pump id (#8683): two
// battle cries pumping the same third attacker, battle cry and melee on the
// melee creature, exalted beside a pump of the lone attacker. Each adds a
// +N/+N in layer 7c, which adds the same whichever is applied first (CR
// 613.4c), and neither reads the creature but to find it: a positive pump
// kills nothing between them and registers no event, and a pump of a
// creature whose own abilities shape the rules (pumpRules) or a power read
// elsewhere is handled by the rules above. So the order leaves the same
// creature in either case.
func pumpsCommuteOn(a, b *triggerAccess, id uuid.UUID) bool {
	return a.pumped[id] && b.pumped[id] && pumpOnlyAccess(a) && pumpOnlyAccess(b)
}

// plusCounterSteps are the steps that do nothing but put N +1/+1
// counters on permanents: their source, each creature their controller
// controls, their target, or the creature that dealt the triggering
// damage (#8742). Each emits EventCounterPlaced, which the
// reactor rules read apart.
var plusCounterSteps = map[FootprintKind]bool{
	FootprintCounterOnSource: true, FootprintCounterOnEachCreature: true, FootprintCounterOnTargets: true,
	FootprintCounterOnDamager: true,
	// #8817: on each permanent of several subtypes.
	FootprintCounterOnEachPermanentOfSubtypes: true,
}

// plusCounterOnlyAccess reports an item whose every step is a
// plusCounterSteps step of +1/+1 counters.
func plusCounterOnlyAccess(a *triggerAccess) bool {
	if len(a.steps) == 0 || a.rules {
		return false
	}
	for _, s := range a.steps {
		if s.Kind == FootprintCondition && s.Cond == FootprintCondOnceEachTurn {
			// The turn's tally decides whether the counters go on or
			// nothing happens (#9977); nothing commutes with anything.
			continue
		}
		// An amount from the event was read as at least 1
		// (addFootprintStepLocked) and kept unsettled in steps.
		if !plusCounterSteps[s.Kind] || s.Counter != CounterPlusOne || (s.N <= 0 && !s.AmountFromEvent) {
			return false
		}
	}
	return true
}

// plusCountersCommuteOn reports two items that both only put +1/+1
// counters on permanents, id among them (#8709): Archangel of Thune's
// counter on each creature beside Ajani's Pridemate's on itself, two
// Archangels, Heliod's counter on its target beside the target's own. The
// object ends the batch with the sum of the two in either order, and a
// +1/+1 counter only raises its toughness, so none dies between them. A
// static of the object's that reads its counters makes it rules-bearing
// (rules), unless it turns on at a count, which
// ownCounterThresholdCrossedLocked checks; a trigger on a counter being
// placed is a reactor, read apart. So the order leaves the same object.
func plusCountersCommuteOn(a, b *triggerAccess, id uuid.UUID) bool {
	return a.writes[id] && b.writes[id] && plusCounterOnlyAccess(a) && plusCounterOnlyAccess(b)
}

// boardConditionSees reports whether what a does can change a board
// condition (FootprintCondBoard) another item reads: a permanent it
// changes or pumps, a permanent or token it puts onto or takes off the
// battlefield, a counter it puts on one, the monarch or a player's
// counters (a static could read either without declaring it), and a
// life total, a hand or a library only when a static on the board
// declares that it reads one (#3033). The layer engine's contract
// (layerVersionBump) is that a static's output reads nothing else.
func boardConditionSees(a *triggerAccess, statics func() layerStatics) bool {
	if len(a.writes) > 0 || len(a.pumped) > 0 || a.monarch || a.rules || a.pumpRules {
		return true
	}
	for _, k := range []EventKind{EventTokenCreated, EventETB, EventZoneMove, EventLTB, EventCounterPlaced, EventPlayerCounterPlaced} {
		if a.emits[k] {
			return true
		}
	}
	if len(a.life) > 0 && statics().anyLife {
		return true
	}
	return len(a.cards) > 0 && statics().anyCards
}

// addProliferateLocked adds a FootprintProliferate step (#8464): every
// permanent with a counter is read and may be written, and the set is
// read. It refuses while a counter the step could add does more than
// sit there: poison (CR 704.5c), a -1/-1 counter or another that lowers
// toughness (CR 704.5f, CR 704.5q), lore (CR 714.2b) and charge on a
// Spacecraft (its station, S11-14).
func (g *Game) addProliferateLocked(a *triggerAccess) bool {
	for _, p := range g.Seats {
		if p != nil && !p.Eliminated && p.Counters[CounterPoison] > 0 {
			return false
		}
	}
	for i := range g.Battlefield.Cards {
		c := &g.Battlefield.Cards[i]
		kinds := sortedCounterKinds(c.Counters)
		if len(kinds) == 0 {
			continue
		}
		for _, k := range kinds {
			if _, t, ok := ParsePTCounter(k); ok && t < 0 {
				return false
			}
			if k == CounterMinusOne || k == CounterLore || (k == CounterCharge && c.HasSubtype("Spacecraft")) {
				return false
			}
		}
		a.reads[c.InstanceID] = true
		a.writes[c.InstanceID] = true
		a.countersOn[c.InstanceID] = true
	}
	a.counterSetReads = true
	a.emit(EventCounterPlaced, EventPlayerCounterPlaced, EventProliferate)
	return true
}

// counterSetSeesLocked reports whether what a does can change the set a
// proliferate chooses from, or what is on it (#8464): a counter it puts
// on a permanent or a player, a permanent it puts onto or takes off the
// battlefield, a permanent it changes (which could leave or lose its
// counters), or the rules. A gain, a draw, a mill or an exile from a
// library touches none of them.
func (g *Game) counterSetSeesLocked(a *triggerAccess) bool {
	if a.rules || a.pumpRules || len(a.countersOn) > 0 || len(a.entries) > 0 {
		return true
	}
	for _, k := range []EventKind{EventTokenCreated, EventETB, EventLTB, EventCounterPlaced, EventPlayerCounterPlaced} {
		if a.emits[k] {
			return true
		}
	}
	for id := range a.writes {
		if z := g.findCardZoneLocked(id); z != nil && z.Kind == ZoneBattlefield {
			return true
		}
	}
	return false
}

// graveyardConditionSees reports whether what a does can change a
// graveyard condition (FootprintCondGraveyard) another item reads: a
// card it moves between zones (a mill, a surveil, an exile, a token's
// entry is declared as a zone move too), a permanent it changes or pumps
// (which can die, CR 704.5f), or the rules. A gain, a drain, a draw, a
// scry and energy put nothing into a graveyard and take nothing out.
func graveyardConditionSees(a *triggerAccess) bool {
	if len(a.writes) > 0 || len(a.pumped) > 0 || a.rules || a.pumpRules {
		return true
	}
	return a.emits[EventZoneMove] || a.emits[EventLTB] || a.emits[EventMill]
}

// graveyardMayChange is graveyardConditionSees without a token's own
// entry, which is declared as a zone move and changes no graveyard.
func graveyardMayChange(a *triggerAccess) bool {
	if len(a.writes) > 0 || len(a.pumped) > 0 || a.rules || a.pumpRules {
		return true
	}
	return a.nonTokenZoneMove || a.emits[EventLTB] || a.emits[EventMill]
}

// enteringToughnessStaticLocked names a permanent or emblem with a static
// that could change the toughness of a token as it enters: one in layer
// 7, a copy effect or an ability removal. One that applies only to its
// own source (SelfOnly, GraveyardCDA) or to what its source is attached
// to (FixedPT) never reaches a token that has just entered. A continuing
// effect of a resolved spell or ability locked in its objects before the
// token existed (CR 611.2c).
//
// Caller must hold g.mu.
func (g *Game) enteringToughnessStaticLocked() (card string, ok bool) {
	zones := []*Zone{g.Battlefield}
	for _, p := range g.Seats {
		if p != nil {
			zones = append(zones, p.Emblems)
		}
	}
	for _, z := range zones {
		if z == nil {
			continue
		}
		for i := range z.Cards {
			d := catalogDef(catalogAbilityKeyOf(&z.Cards[i]))
			if d == nil {
				continue
			}
			for j := range d.Static {
				st := &d.Static[j]
				if st.SelfOnly || st.GraveyardCDA || (st.FixedPT && !st.RemovesAbilities) {
					continue
				}
				if st.Layer == Layer7PT || st.Layer == Layer1Copy || st.RemovesAbilities {
					return whyCardName(z.Cards[i]), true
				}
			}
		}
	}
	return "", false
}

// addConditionReadLocked adds what an intervening "if" reads, or reports
// that the check cannot say (#3033). Each condition is argued here:
//
//   - A tally that only rises this turn (life gained, life lost, a
//     creature died, a permanent returned to hand, nonland permanents
//     entered, an artifact sacrificed) and a designation that is never lost (the city's
//     blessing) cannot be made false: once it holds, it holds until the
//     batch has resolved, since a turn cannot end with the batch still on
//     the stack. So a condition that holds now reads nothing the batch
//     can change. One that does not hold yet could be made true by
//     another item, so the step is refused.
//   - "You cast no spells this turn", and "you haven't cast a spell from
//     your hand this turn", can only become false, by a cast, and no
//     step in the vocabulary casts. The same rule applies: it
//     reads nothing while it holds, and is refused once it does not.
//   - "You attacked this turn" (raid) counts attackers declared, a
//     turn-based action (CR 508.1); no item on the stack declares one, so
//     the tally cannot change while the batch is waiting. A creature put
//     onto the battlefield attacking was never declared and is not
//     counted.
//   - "You haven't been dealt combat damage since your last turn" can
//     only become false, by combat damage, which is dealt as a turn-based
//     action (CR 510.2); no item on the stack deals it. It becomes true
//     again only as that player's turn ends, when the stack is empty. It
//     reads nothing while it holds, and is refused once it does not.
//   - The monarch: an item that makes a player the monarch can change it
//     (monarchRead).
//   - The source: a read of the item's source object, as a counter on
//     it is.
//   - A subtype of the object the triggering event names (#8724): a
//     read of that object, so a step that changes or moves it conflicts,
//     and a board read while a static on the board can change subtypes.
//   - The source's size (increment): a read of the source object and of
//     its power, toughness and creature type through the layers
//     (charReads), so a counter or pump on the source conflicts, and so
//     does any change to a permanent while a static on the board could
//     carry it to the source. charReads asks about the statics that set
//     power and toughness; one that sets types makes it a board read. The
//     amount it is compared with is a constant of the item.
//   - The board: boardReads, which boardConditionSees conflicts with.
//   - The lands the controller controls: landReads, which
//     changesLandsOfLocked and entryJoinsReadSetLocked conflict with.
//   - The controller's devotion: devotionReads, which
//     upkeepRowConflictLocked conflicts with (#9494).
//   - The controller's graveyard: graveyardReads, which
//     graveyardConditionSees conflicts with.
//   - How many opponents there are: playerReads of each other player, which
//     conflicts with an item that can take one of them out of the game.
//   - Card types among the cards in the controller's graveyard: while there
//     are enough, only an item that takes a card out can change the answer
//     (graveyardGrowOnly, #8508); while there aren't, graveyardReads.
//   - A life total or a hand size: lifeReads and handReads, by player
//     and direction, which playerConditionSees conflicts with
//     (addPlayerReadsLocked, #7660).
//
// Caller must hold g.mu.
func (g *Game) addConditionReadLocked(a *triggerAccess, t *StackItem, s FootprintStep) bool {
	you := t.Controller
	tally := g.TurnTallyFor(you)
	atLeast := max(s.N, 1)
	if len(s.PlayerReads) > 0 {
		// Only these two conditions say what else they read.
		if s.Cond != FootprintCondPlayers && s.Cond != FootprintCondBoard {
			return false
		}
		if !g.addPlayerReadsLocked(a, t, s.PlayerReads) {
			return false
		}
	}
	switch s.Cond {
	case FootprintCondPlayers:
		return len(s.PlayerReads) > 0
	case FootprintCondLifeGained:
		return tally.LifeGained >= atLeast
	case FootprintCondLifeLost:
		return tally.LifeLost >= atLeast
	case FootprintCondOpponentLostLife:
		for _, seat := range g.Seats {
			if seat != nil && g.IsOpponent(you, seat.ID) && g.TurnTallyFor(seat.ID).LifeLost > 0 {
				return true
			}
		}
		return false
	case FootprintCondAnyPlayerLostLife:
		return g.anyPlayerLostLifeLocked(atLeast)
	case FootprintCondCardsDrawn:
		return tally.CardsDrawn >= atLeast
	case FootprintCondCreatureDied:
		return tally.CreaturesDied > 0
	case FootprintCondAnyCreatureDied:
		return g.TurnTally.CreaturesDied > 0
	case FootprintCondEquipmentOrSpacecraftEntered:
		return g.EnteredWithSubtypeThisTurn(you, "Equipment") > 0 || g.EnteredWithSubtypeThisTurn(you, "Spacecraft") > 0
	case FootprintCondPlaneswalkerEntered:
		return g.EnteredWithCardTypeThisTurn(you, "planeswalker") > 0
	case FootprintCondPermanentReturned:
		return tally.PermanentsReturnedToHand > 0
	case FootprintCondCelebration:
		return tally.NonlandPermanentsEntered >= atLeast
	case FootprintCondArtifactSacrificed:
		return g.SacrificedWithCardTypeThisTurn(you, "artifact") > 0
	case FootprintCondCitysBlessing:
		return g.CitysBlessingForEffect(you)
	case FootprintCondNoSpellsCast:
		return g.CastTallyFor(you).Total == 0
	case FootprintCondNoSpellsCastFromHand:
		return g.CastTallyFor(you).FromHand() == 0
	case FootprintCondNoCardsPlayedFromExile:
		return tally.CardsPlayedFromExile == 0
	case FootprintCondSpellsCast:
		return g.CastTallyFor(you).Total >= atLeast
	case FootprintCondCastSpellMV:
		return g.CastTallyFor(you).MaxManaValue >= s.N
	case FootprintCondAttacked:
		return tally.AttacksDeclared > 0
	case FootprintCondFaceDownEntered:
		return tally.PermanentsEnteredFaceDown > 0
	case FootprintCondNoCombatDamageSinceLastTurn:
		return !g.DealtCombatDamageSinceLastTurnForEffect(you)
	case FootprintCondOpponentPermanentDealtExcessDamage:
		return g.OpponentPermanentDealtExcessDamageThisTurn(you)
	case FootprintCondPlusOneCounterPutOnYourPermanent:
		return g.PlusOneCounterPutOnYourPermanentThisTurnForEffect(you)
	case FootprintCondDamagedByGiantWizardOrSpell:
		return t.Trigger != nil &&
			g.PermanentDealtDamageThisTurnByKindForEffect(t.Trigger.Event.Target, you, true, "Giant", "Wizard")
	case FootprintCondMonarch:
		a.monarchRead = true
	case FootprintCondTriggeringSpell:
		// Nothing a footprinted step does changes a spell that was cast.
	case FootprintCondEnteredSubtype:
		id := uuid.Nil
		if t.Trigger != nil {
			id = t.Trigger.Event.CardID
			if t.Trigger.Object != nil {
				id = t.Trigger.Object.ID
			}
		}
		if id == uuid.Nil {
			return false
		}
		a.reads[id] = true
		a.ownReads = true
		a.boardReads = a.boardReads || g.boardChangesTypesLocked()
	case FootprintCondEnteredPower:
		id := uuid.Nil
		if t.Trigger != nil {
			id = t.Trigger.Event.CardID
			if t.Trigger.Object != nil {
				id = t.Trigger.Object.ID
			}
		}
		if id == uuid.Nil || s.N <= 0 {
			return false
		}
		a.reads[id] = true
		a.ownReads = true
		a.charReads = true
	case FootprintCondInitiative:
		// Nothing a footprinted step does moves the initiative.
	case FootprintCondNotStartingPlayer:
		// The starting seat is fixed before the game's first turn.
	case FootprintCondSource:
		a.reads[t.SourceCardID] = true
	case FootprintCondSourceSize:
		a.reads[t.SourceCardID] = true
		a.charReads = true
		a.boardReads = a.boardReads || g.boardChangesTypesLocked()
	case FootprintCondBoard:
		a.boardReads = true
	case FootprintCondEnteredNameUnshared:
		return g.addEnteredNameReadLocked(a, t)
	case FootprintCondSubjectOutpowersSource:
		return g.addPowerComparisonLocked(a, t)
	case FootprintCondLands:
		a.landReads = true
	case FootprintCondArtifacts:
		g.addArtifactReadLocked(a)
	case FootprintCondGreatestArtifact:
		a.greatestArtifactReads = true // #10049
	case FootprintCondDevotion:
		a.devotionReads = true
	case FootprintCondControlsSubtype:
		return g.addControlsSubtypeConditionLocked(a, t, s) // #9311
	case FootprintCondGraveyard:
		a.graveyardReads = true
	case FootprintCondOpponents:
		for _, p := range g.Seats {
			if p != nil && !p.Eliminated && p.ID != you {
				a.playerReads[p.ID] = true
			}
		}
	case FootprintCondCardTypesInGraveyard:
		return g.addCardTypesConditionLocked(a, you, s.N)
	case FootprintCondOwnResolutions:
		a.reads[t.SourceCardID] = true
	case FootprintCondOwnResolutionsAtMost:
		if s.N <= 0 {
			return false
		}
		a.reads[t.SourceCardID] = true
		a.ownResolutionsAtMost = s.N
	case FootprintCondOnceEachTurn:
		a.onceEachTurn = true
	default:
		return false
	}
	return true
}

// ownResolutionsPastLocked reports the first item whose
// FootprintCondOwnResolutionsAtMost step the batch can take past its N
// (#8534): its row has resolved this turn on its source object, plus the
// items of that row in the batch, more than N times, so one of them
// resolves as the branch the step leaves undescribed.
//
// Caller must hold g.mu.
func (g *Game) ownResolutionsPastLocked(items []*StackItem, accs []triggerAccess) (int, bool) {
	for i := range accs {
		n := accs[i].ownResolutionsAtMost
		if n == 0 {
			continue
		}
		t := items[i]
		k := 0
		for _, o := range items {
			if o.SourceCardID == t.SourceCardID && o.SourceEpoch == t.SourceEpoch && o.Label == t.Label {
				k++
			}
		}
		if g.ResolvedThisTurn(t.SourceCardID, t.Label)+k > n {
			return i, true
		}
	}
	return 0, false
}

// accessLifeDirection is the way an item moves life totals, folded across players.
func accessLifeDirection(a *triggerAccess) lifeDirection {
	var d lifeDirection
	for _, dir := range a.life {
		d |= dir
	}
	return d
}

// staticsReadByLocked is the statics characteristicReadConflict should
// weigh for b. For an item whose only steps are evolve's (#8648), whose
// characteristic reads are exactly the two creatures it compares (both in
// b.reads), a P/T static that declares SelfOnly and whose source is
// neither creature is left out: it changes only its own source's power
// and toughness, which the comparison doesn't read (Zinnia, Valley's
// Voice's +X/+0 beside two evolve triggers). The same holds for "double
// this creature's power" (FootprintDoubleSourcePower, #10406), whose one
// characteristic read is its source's power: Zinnia's bonus beside Devilish
// Valet's doubling. Every other item gets the board's statics.
//
// Caller must hold g.mu.
// ownReadsOnlyCharSteps are the steps whose characteristic reads are
// only of objects the step puts in the item's reads (staticsReadByLocked).
// A step kind that sets charReads for any other object stays off it.
var ownReadsOnlyCharSteps = map[FootprintKind]bool{
	FootprintEvolve: true, FootprintDoubleSourcePower: true, FootprintPumpSource: true,
}

func (g *Game) staticsReadByLocked(b *triggerAccess, statics func() layerStatics) func() layerStatics {
	if !b.charReads || len(b.steps) == 0 {
		return statics
	}
	for _, s := range b.steps {
		if !ownReadsOnlyCharSteps[s.Kind] {
			return statics
		}
	}
	var st *layerStatics
	return func() layerStatics {
		if st == nil {
			v := g.layerStaticsSkippingLocked(func(sa *StaticAbility, c *Card) bool {
				return sa.SelfOnly && sa.Layer == Layer7PT && !sa.RemovesAbilities && !b.reads[c.InstanceID]
			})
			st = &v
		}
		return *st
	}
}

// characteristicReadConflict reports whether b reads a characteristic
// through the layers and a changes something a static on the board
// could read to compute it: a life total for a static that declares it
// reads one, a draw for a static that declares it reads a hand or a
// library (#8127), anything else for any static that can change power or
// toughness (#3013). It is the whole test for TriggerOrderReasonCharacteristic,
// and it names the card behind the static it found.
func characteristicReadConflict(a, b *triggerAccess, statics func() layerStatics) (string, bool) {
	if !b.charReads || !a.writesAnything() {
		return "", false
	}
	st := statics()
	if st.life {
		return st.lifeCard, true
	}
	// A gain, a loss or a draw changes nothing a P/T static reads unless
	// it declares a life total (above) or a hand or library (#8127).
	if st.pt && !a.writesOnlyLife() && (st.cards || !a.writesOnlyLifeAndDraws()) {
		if st.ptOpenOther {
			return st.ptOpenOtherCard, true
		}
		if st.ptOpen && perObjectMayChange(a, b, st.perObjectSources) {
			return st.ptOpenCard, true
		}
		// Every such static adds a fixed amount to its source's host
		// (FixedPT, #8540): only a change to a source or to what one is
		// attached to can change it.
		if a.emits[EventAttach] || a.emits[EventUnattach] || a.permanentZoneMove {
			return st.ptCard, true
		}
		for _, id := range st.fixedSources {
			if a.writes[id] {
				return st.ptCard, true
			}
		}
	}
	return "", false
}

// perObjectMayChange reports whether a could change what a PerObject
// static (#10216) gives an object b reads: by writing that object or a
// static's source, by moving any permanent onto or off the battlefield or
// between attachments, by a change of control, or by changing the rules.
// A write to some other creature (Clavileño making another Vampire a
// Demon) changes nothing such a static gives b's objects.
func perObjectMayChange(a, b *triggerAccess, sources []uuid.UUID) bool {
	if a.rules || a.nonTokenZoneMove || len(a.entries) > 0 {
		return true
	}
	for _, k := range []EventKind{EventETB, EventLTB, EventZoneMove, EventAttach, EventUnattach, EventControlChanged} {
		if a.emits[k] {
			return true
		}
	}
	for _, id := range sources {
		if a.writes[id] {
			return true
		}
	}
	for id := range a.writes {
		if b.reads[id] {
			return true
		}
	}
	return false
}

// identicalBatchOrderShowsLocked is #3021: the sub-PR 8 skip (every
// item has one source and one label) argues the items are
// interchangeable, and that holds only while they read nothing that
// differs between them. An item that reads its triggering subject
// (GainLifeEqualToSubject: Righteous Valkyrie, Trostani) reads a
// DIFFERENT subject in each copy, through the layers, so one copy's
// gain can change what the next reads (Valkyrie's +7 line gives +2/+2).
//
// This reports true only for that case: the mode is "when it matters",
// the batch still has an unanswered item, every item is identical by
// the sub-PR 8 test and is one the footprint check can describe, and
// one copy's writes could change what another reads through a static
// on the board (characteristicReadConflict). Everything else the old
// skip let through (two Bident draws, two counters on one permanent,
// an item the check cannot describe) stays skipped: this adds no
// prompt that the footprint check was not already asked for, and asks
// for no reason but the one that is true.
//
// Caller must hold g.mu.
func (g *Game) identicalBatchOrderShowsLocked(items []*StackItem, mode TriggerOrderMode) (triggerOrderWhy, bool) {
	if len(items) < 2 || mode == TriggerOrderAlways || mode == TriggerOrderNever {
		return triggerOrderWhy{}, false
	}
	anyOpen := false
	for _, t := range items {
		if !t.Ordered {
			anyOpen = true
		}
	}
	if !anyOpen || !identicalItems(items) {
		return triggerOrderWhy{}, false
	}
	accs := make([]triggerAccess, len(items))
	reads := false
	for i, t := range items {
		a, ok := g.triggerAccessLocked(t)
		if !ok {
			return triggerOrderWhy{}, false
		}
		accs[i] = a
		reads = reads || a.charReads
	}
	// #8215: delayed triggers from one source share its label, but each
	// lists the cards it was created about (Kiki-Jiki twice, Sneak Attack
	// twice), so they are not copies of one trigger. When every item's
	// body declares its footprint and they don't all list the same cards,
	// the batch gets the check any other batch gets: Zulaport Cutthroat's
	// token sacrificed before or after the other token is one drain or two.
	if delayedItemsListDifferentCards(items) {
		if w := g.triggerOrderConflictLocked(items); w.reason != "" {
			return w, true
		}
		return triggerOrderWhy{}, false
	}
	if id, differ := thresholdAmountsDiffer(items, accs); differ {
		return triggerOrderWhy{reason: TriggerOrderReasonObjectTie, card: g.whyCardNameLocked(id), both: true}, true
	}
	// Two of one Nykthos Paragon's triggers after gains of different sizes:
	// the first to resolve takes the turn's counters (#9977).
	if i, tie := onceEachTurnTie(items, accs); tie {
		return triggerOrderWhy{reason: TriggerOrderReasonCondition, card: g.whyCardNameLocked(items[i].SourceCardID), counts: "its once-each-turn use"}, true
	}
	// Star (trig127): copies of one trigger aimed at different players.
	if w, shows := g.starDepartureOrderLocked(items, accs); shows {
		return w, true
	}
	if !reads {
		return triggerOrderWhy{}, false
	}
	var st *layerStatics
	statics := func() layerStatics {
		if st == nil {
			v := g.layerStaticsLocked()
			st = &v
		}
		return *st
	}
	for i := range accs {
		for j := range accs {
			if i == j || !accs[i].ownReads && !accs[j].ownReads && interchangeableItems(items[i], items[j]) {
				continue
			}
			// Two of one creature's increments carrying different amounts
			// (two spells cast in one resolution): the smaller first can
			// be two counters, the larger first one. Items with the same
			// Params give one game in either order (#7455).
			if !reflect.DeepEqual(items[i].Params, items[j].Params) {
				if id, tie := firstIDWhere(accs[i].writes, func(id uuid.UUID) bool { return accs[j].reads[id] }); tie {
					return triggerOrderWhy{reason: TriggerOrderReasonObjectTie, card: g.whyCardNameLocked(id), both: accs[j].writes[id]}, true
				}
			}
			if card, conflict := characteristicReadConflict(&accs[i], &accs[j], g.staticsReadByLocked(&accs[j], statics)); conflict {
				return triggerOrderWhy{
					reason: TriggerOrderReasonCharacteristic, card: card, life: accessLifeDirection(&accs[i]), identical: true,
				}, true
			}
		}
	}
	return triggerOrderWhy{}, false
}

// touchesObjectsOfLocked reports whether the access reads or writes an
// object player p owns or controls.
func (g *Game) touchesObjectsOfLocked(a *triggerAccess, p uuid.UUID) bool {
	for _, m := range []map[uuid.UUID]bool{a.reads, a.writes} {
		for id := range m {
			c, ok := g.LookupCardForEffect(id)
			if !ok || c.Owner == p || c.Controller == p {
				return true
			}
		}
	}
	return false
}

// triggerAccessLocked resolves one item's footprint, or reports that
// the item is one the check cannot describe.
func (g *Game) triggerAccessLocked(t *StackItem) (triggerAccess, bool) {
	if t == nil || t.Kind != StackItemTriggered {
		return triggerAccess{}, false
	}
	// #2494: an optional trigger its chooser has a standing "No" for
	// resolves doing nothing (CR 603.5), so it touches nothing whatever
	// its place in the batch. Every other optional item is decided on
	// the board it resolves on: a plain one is described below by its
	// "yes", and optionalOrderShows asks whenever another item could
	// change what its controller knows when deciding (#7821).
	if g.optionalStandingDeclineLocked(t) {
		return newTriggerAccess(t.Controller), true
	}
	// #7710: the legacy "goad — the goad ends" delayed trigger (#7228)
	// ends nothing in this binary: every goad it lists ended as its
	// goader's turn began, and the sweep it runs again ends only goads
	// whose turn has begun, which nothing in a batch can change. So it
	// touches nothing, and a batch of it alone, or beside triggers the
	// check can describe, is not asked about.
	if t.EndsOnlyExpiredGoads() {
		return newTriggerAccess(t.Controller), true
	}
	// A storm trigger with a count of 0 copies nothing (CR 702.40a): the
	// count is the storm spell's index in the turn's cast order, fixed
	// when it was cast, and a spell cast later is appended after it, so
	// nothing in the batch can raise it. Its resolution only announces
	// the count (EventStorm), which the reactor rule reads.
	if g.stormItemCopiesNothingLocked(t) {
		a := newTriggerAccess(t.Controller)
		a.emit(EventStorm)
		return a, true
	}
	if steps, ok := keyedBodyFootprints[t.Body]; ok && t.Body != CatalogTriggeredBodyKey {
		return g.keyedTriggerAccessLocked(t, steps)
	}
	if t.Body == manaRiderDispatchBody.Key() {
		return g.manaRiderTriggerAccessLocked(t)
	}
	if steps, ok := delayedBodyFootprintOf(t.Body); ok {
		return g.delayedTriggerAccessLocked(t, steps)
	}
	if t.Body != CatalogTriggeredBodyKey || t.Params.Ability == nil {
		return triggerAccess{}, false
	}
	row, _, outcome := resolveTriggeredAbilityRef(*t.Params.Ability)
	if outcome != abilityRefMatched {
		return triggerAccess{}, false
	}
	footprint := row.Footprint
	if row.Modes != nil {
		// A modal trigger's bullets were chosen as it was put on the
		// stack (CR 603.3c), and it resolves them in printed order
		// (CR 608.2c): its footprint is theirs, when each chosen one
		// declares one (#8381).
		var ok bool
		if footprint, ok = chosenModesFootprint(row, t); !ok {
			return triggerAccess{}, false
		}
	}
	if len(footprint) == 0 {
		// Ward {N}: described by its declared tax (#8342). Smothering
		// Tithe: by its tax and the Treasure a decline makes (#8736).
		if row.Modes == nil {
			if row.ManaTax.Treasures > 0 || (row.ManaTax.Draws > 0 && row.ManaTax.Mana != "") {
				return g.declinedTaxAccessLocked(t, row)
			}
			return g.wardTaxAccessLocked(t)
		}
		return triggerAccess{}, false
	}
	// Unknown: a mode clause or chosen modes, a clause built from the
	// board, anything recorded on the item for it alone, or a "you
	// may" traded for or asked before the stack. A "you may" is
	// described by its "yes" (#7821), the most it can do; its "No" does
	// nothing. Whether the decision can depend on the order is
	// optionalOrderShows's question. A "may" another player decides is
	// read the same way (#8298): its chooser was read off the triggering
	// event and stamped on the item as it was built (OptionalTrigger), a
	// constant of the item before the batch exists, as an X from its cast
	// is.
	if p := row.OptionalPrompt; p != nil && (p.Trade || p.BeforeStack) {
		return triggerAccess{}, false
	}
	if p := row.OptionalPrompt; p != nil && p.Chooser != nil && t.Optional == nil {
		return triggerAccess{}, false
	}
	// A TargetsFrom clause that reads only its trigger context is fixed
	// before the batch exists, as a printed clause is (#8536); the item's
	// chosen targets are read below.
	if row.TargetsFromReadsBoard || (row.Modes == nil && len(t.Modes) > 0) {
		return triggerAccess{}, false
	}
	// A Build fill-in (owner answer to ADR 0018's #2884 question,
	// 2026-10-09) is accepted only when the item it built is exactly
	// what the footprint describes: the effect is still the row's
	// declared one, and the item carries nothing beyond the fields the
	// engine stamps and the footprint reads.
	plain := t
	if readsItemPayload(footprint) {
		// The Payload a Build froze is what the step reads (#9881).
		cp := *t
		cp.Payload = nil
		plain = &cp
	}
	if row.Build != nil && !builtItemIsPlain(plain, row) {
		return triggerAccess{}, false
	}
	params := t.Params
	params.Ability = nil
	if comparesItemAmount(footprint) || readsItemAmount(footprint) {
		// The amount a FootprintCondSourceSize step compares with, or an
		// AmountFromItem step loses (#8064), is a constant of the item,
		// frozen as it was put on the stack, as an X from its cast is
		// (#7455).
		params.Amount = 0
	}
	// An X the engine stamped from its own cast record (XFromCast) is a
	// constant of the item, fixed before the batch exists (#3033).
	if !reflect.ValueOf(params).IsZero() || len(plain.Payload) > 0 || (t.XValue != 0 && !row.XFromCast) || len(t.Distribution) > 0 {
		return triggerAccess{}, false
	}
	a := newTriggerAccess(t.Controller)
	var targetCards []uuid.UUID
	for _, ref := range t.Targets {
		switch ref.Kind {
		case TargetCard:
			a.reads[ref.ID] = true
			targetCards = append(targetCards, ref.ID)
		case TargetPlayer:
			a.playerReads[ref.ID] = true
		default:
			return triggerAccess{}, false
		}
	}
	if len(targetCards) > 0 || len(a.playerReads) > 0 {
		// CR 608.2b: a target's legality is read through the layers.
		a.traitReads = true
	}
	if row.Targets != nil && len(row.Targets.RelativeToSource) > 0 {
		// A clause described relative to its source ("with power less
		// than Mirko's", #10099) is checked again against the source's
		// effective power and toughness as the item resolves (CR 608.2b),
		// last-known once it has left: the source is read through the
		// layers, so a counter or pump on it ties.
		a.reads[t.SourceCardID] = true
		a.charReads = true
		a.boardReads = a.boardReads || g.boardChangesTypesLocked()
	}
	for i, s := range footprint {
		// The outermost "if" is the row's first step, and the one its
		// declared condition answers for.
		a.condHolds = i == 0 && len(s.PlayerReads) > 0 && g.triggerConditionHoldsLocked(row, t)
		if !g.addFootprintStepLocked(&a, t, s, targetCards) {
			return triggerAccess{}, false
		}
	}
	a.plusCountersOnly = plusCountersOnlyFootprint(footprint)
	a.countersOnly = countersOnlyFootprint(footprint)
	g.markRulesLocked(&a)
	a.steps = append(g.settledCastStepsLocked(t, footprint), a.folded...)
	if a.readAs != nil && len(footprint) == 1 {
		a.steps = a.readAs
	}
	// An energy payment is a "you may" asked as the item resolves (#8489).
	a.optional = a.optional || row.OptionalPrompt != nil || a.mayPay != uuid.Nil || footprintPaysEnergy(footprint)
	a.chooser = optionalChooser(t)
	return a, true
}

// chosenModesFootprint is a modal trigger item's footprint: each chosen
// bullet's declared footprint, in printed order (CR 608.2c), or false when
// one has none or the item chose nothing. The registry declares a
// bullet's footprint only on a row whose own body is an empty Do and only
// for an untargeted bullet (effects.classifyFootprint), so the bullets are
// the whole of what the item does.
func chosenModesFootprint(row TriggeredAbility, t *StackItem) ([]FootprintStep, bool) {
	if row.Modes == nil || len(row.Footprint) > 0 || len(t.Modes) == 0 {
		return nil, false
	}
	var out []FootprintStep
	for _, occ := range PrintedModeOrder(t.Modes) {
		opt := t.Modes[occ]
		if opt < 0 || opt >= len(row.Modes.Options) {
			return nil, false
		}
		fp := row.Modes.Options[opt].Footprint
		if len(fp) == 0 {
			return nil, false
		}
		out = append(out, fp...)
	}
	return out, true
}

// optionalOrderShows reports the first optional item of a batch whose
// "you may" can be decided on different knowledge in different orders
// (#7821, ADR 0018's amendment of 2026-12-24). CR 603.5 makes the choice
// as the item resolves, so it is made after the items below it on the
// stack. That shows when another item reveals what was hidden (a draw, a
// mill, a scry or a surveil) and may resolve before it, or when the
// optional item itself reveals and another item makes a choice as it
// resolves. Public, fixed changes don't: the player can read the board
// they would decide on before any item resolves, in every order, and a
// "No" does nothing, so the outcomes the player can reach are those of
// the footprints, which the rest of the check compares.
//
// The one exception is two optional items one player decides that each
// only have that player draw, the same number: "you may draw a card"
// twice is the same two decisions in either order, the first blind and
// the second after one card (Coastal Piracy beside Reconnaissance
// Mission; two of one player's creatures dying under Fecundity, #8298).
func optionalOrderShows(accs []triggerAccess) (int, bool) {
	for i := range accs {
		if !accs[i].optional {
			continue
		}
		for j := range accs {
			if i == j || sameOptionalDraw(&accs[i], &accs[j]) {
				continue
			}
			if picksAfterAnotherDecides(&accs[i], &accs[j]) || accs[j].reveals() || (accs[i].reveals() && (accs[j].optional || footprintDecides(accs[j].steps))) {
				return i, true
			}
		}
	}
	return 0, false
}

// sameOptionalDraw reports two optional items one player decides whose
// every step is the same draw, and whose only drawer is that player.
func sameOptionalDraw(a, b *triggerAccess) bool {
	if !a.optional || !b.optional || a.chooser != b.chooser || len(a.steps) == 0 || !reflect.DeepEqual(a.steps, b.steps) {
		return false
	}
	for _, s := range a.steps {
		switch s.Kind {
		case FootprintDraw, FootprintLeaverControllerDraws, FootprintDrawStepPlayerDraws, FootprintCasterDraws, FootprintDamagerControllerDraws:
		case FootprintMayPayMana:
			// "You may pay {1}. If you do, draw a card" twice (#8508): the
			// same two decisions. Two that aren't one ability of one
			// object still ask, for the mana (mayPayConflictLocked).
		default:
			return false
		}
	}
	for _, x := range []*triggerAccess{a, b} {
		if len(x.draws) != 1 || x.draws[x.chooser] == 0 {
			return false
		}
	}
	// The same number, counted as each step settled: two "draw that many"
	// steps (AmountFromEvent, #8680) are equal as declared but draw what
	// each one's event dealt, and a blind 1 then a 3 after one card aren't
	// the decisions a blind 3 then a 1 after three are.
	return a.draws[a.chooser] == b.draws[b.chooser]
}

// reveals reports an item that could show a player something hidden: a
// step that does (footprintReveals), or a token copy whose own entry does.
func (a *triggerAccess) reveals() bool {
	return a.copyReveals || footprintReveals(a.steps)
}

// footprintReveals reports a footprint with a step that shows a player
// something hidden: a card drawn, milled, scried or surveilled. A step
// kind this does not list counts as revealing, so a new kind keeps an
// optional item's batch asking until it is classified here.
func footprintReveals(steps []FootprintStep) bool {
	for _, s := range steps {
		if upkeepRowKind(s.Kind) || keywordUpkeepKind(s.Kind) || diesMoveKind(s.Kind) || suspectGoadKind(s.Kind) || islandBounceKind(s.Kind) || s.Kind == FootprintWarpExile {
			// #9494, #9493, #8743, #8616; and a face-up permanent's exile, which shows
			// nothing hidden and leaves nothing to a player (#9122).
			continue
		}
		switch s.Kind {
		case FootprintDamageDrawer, FootprintDrawerLosesLife, FootprintDamageSubjectController:
			// A fixed loss to the player who drew (#8616), or to the
			// entering creature's controller (#9992).
		case FootprintReturnSourceFromGraveyard:
			// A card from a graveyard, which everyone sees (#8297). What
			// its entry triggers do is in the steps as folded.
		case FootprintCounterOnDamager, FootprintDamageOtherOpponents, FootprintDamagedPlayerLosesHalfLife,
			FootprintGainControlOfDamagedPlayersArtifacts, FootprintRemoveCounterFromDamagedPlayersExile:
			// Life totals, permanents and a face-up exiled card (#8742).
		case FootprintCounterOnEachPermanentOfSubtypes, FootprintCountersOnSourceThenUntap:
			// Permanents everyone sees (#8817).
		case FootprintTokenSizedByDamage, FootprintExileGraveyardCardByType, FootprintMayPutGraveyardTargetUnderYou:
			// A token, or a card that was in a graveyard already (#8848).
			// FootprintManifestThatPlayersTop is left out: its controller
			// may look at the card.
		case FootprintCounterOnSubject, FootprintDestroyTargets, FootprintDamageSubject, FootprintUntapSubject, FootprintSacrificeSource, FootprintKeywordsOnYourCreatures:
			// Counters on, damage to or an untap of the entering object
			// (#8439, #8487, #8538), a destroyed target,
			// or the source sacrificed (#8617): it reveals nothing.
		case FootprintSacrificeSourceUnlessEscaped, FootprintGrantTargets, FootprintReturnLandYouControl, FootprintUntapUpToLands,
			FootprintOpponentsSacrificeNontokenOrLose, FootprintTapSubtypePumpAndHitAttacked:
			// All six act on permanents and life totals everyone sees
			// (#8572, #10049, #10126, #10321).
		case FootprintGainLife, FootprintCreateOneOfTokens, FootprintDamageEachOpponent,
			FootprintLoseLifeEachOpponent, FootprintDamageController, FootprintLoseLife,
			FootprintTargetPlayerLosesLife, FootprintDamageAttackedPlayer, FootprintCounterOnSource, FootprintDoubleCountersOnSource,
			FootprintCounterOnEachSubtype, FootprintCounterOnEachCreature, FootprintExileTargets, FootprintCounterOnTargets, FootprintEnergy, FootprintPlayerCounter, FootprintCreateToken,
			FootprintInvestigate, FootprintMonarch, FootprintHeadChef, FootprintPumpSource, FootprintPumpObject,
			FootprintScheduleForEventCard, FootprintScheduleForObject, FootprintKeywordOnSubject, FootprintUntapSource, FootprintRestrictSource, FootprintKeywordOnSource, FootprintTapTargets, FootprintCondition,
			FootprintUntapLandsYouControl, FootprintUntapCounteredYouControl, FootprintUntapNonlandYouControl, FootprintDamageTargetPlayer, FootprintDamageCaster, FootprintCasterLosesLife,
			FootprintPumpTargets, FootprintUntapTargets, FootprintTapOrUntapTargets, FootprintAlterTargets, FootprintGainControlTargets, FootprintReturnSourceToHand, FootprintTapSource, FootprintExileDeadCardWithSource, FootprintExileDiscardedCard, FootprintExileEventAttacker,
			FootprintWardTax, FootprintAddMana, FootprintEventAttackerDamagesController, FootprintProliferate,
			FootprintPayerMayPayTax,
			FootprintPumpOtherAttackers, FootprintPumpEachCreature, FootprintSubjectDamagesTarget,
			FootprintSwitchTargetsPT, FootprintBasePTTargets, FootprintExileDeadCard,
			FootprintRemoveCounterFromSource, FootprintCopyTriggeringSpell, FootprintCreateTokenCopyOfSource, FootprintCreateTokenCopyOfSubject, FootprintAddPhases, FootprintIncreaseSpeed,
			FootprintLeaverOpponentsGainLife:
			// A copied spell or creature is public; what its token's entry
			// does is in the steps as folded.
		case FootprintCreateTokenCopyOfTarget, FootprintCreateTokenCopyOfEntered:
			// What the copy's own entry shows is copyReveals'.
		case FootprintPayEnergy:
			if footprintReveals(s.Paid) {
				return true
			}
		case FootprintNextSpellPromise:
			// A promise about the next spell, public and fixed (#8746).
		case FootprintReflexiveIfSourceCounters:
			// A count of counters on its own source and, past it, a
			// target permanent: nothing hidden (#10346, Earthbender
			// Ascension's quest counter beside Bloodghast's return). The
			// target it picks is footprintDecides'.
		default:
			return true
		}
	}
	return false
}

// footprintPaysEnergy reports a footprint with an energy payment (#8489).
func footprintPaysEnergy(steps []FootprintStep) bool {
	for _, s := range steps {
		if s.Kind == FootprintPayEnergy {
			return true
		}
	}
	return false
}

// footprintDecides reports a footprint with a step whose player makes a
// choice as it resolves: which token (CR 608.2c), or where scried and
// surveilled cards go. As in footprintReveals, a kind this does not list
// counts.
func footprintDecides(steps []FootprintStep) bool {
	for _, s := range steps {
		if upkeepRowKind(s.Kind) || keywordUpkeepKind(s.Kind) || diesMoveKind(s.Kind) || suspectGoadKind(s.Kind) || islandBounceKind(s.Kind) || s.Kind == FootprintWarpExile {
			// #9494, #9493, #8743, #8616; and a face-up permanent's exile, which shows
			// nothing hidden and leaves nothing to a player (#9122).
			continue
		}
		switch s.Kind {
		case FootprintDamageDrawer, FootprintDrawerLosesLife, FootprintDamageSubjectController:
			// A fixed loss to the player who drew (#8616), or to the
			// entering creature's controller (#9992).
		case FootprintReturnSourceFromGraveyard:
			// Nothing is picked (#8297): an entry trigger's target is
			// triggerAccess.entryPick's.
		case FootprintCounterOnDamager, FootprintDamageOtherOpponents, FootprintDamagedPlayerLosesHalfLife,
			FootprintGainControlOfDamagedPlayersArtifacts, FootprintRemoveCounterFromDamagedPlayersExile:
			// The triggering damage says who and how much (#8742).
		case FootprintCounterOnEachPermanentOfSubtypes, FootprintCountersOnSourceThenUntap:
			// The board and the triggering gain say what happens (#8817).
		case FootprintTokenSizedByDamage, FootprintManifestThatPlayersTop, FootprintExileGraveyardCardByType:
			// The triggering event and the chosen target settle it (#8848).
			// FootprintMayPutGraveyardTargetUnderYou's "may" is left out.
		case FootprintCounterOnSubject, FootprintDestroyTargets, FootprintDamageSubject, FootprintUntapSubject, FootprintSacrificeSource, FootprintKeywordsOnYourCreatures:
			// Counters on, damage to or an untap of the entering object
			// (#8439, #8487, #8538), a destroyed target,
			// or the source sacrificed (#8617): it decides nothing.
		case FootprintSacrificeSourceUnlessEscaped, FootprintGrantTargets:
			// The source or the chosen target, and nothing picked (#8572).
		case FootprintGainLife, FootprintDamageEachOpponent, FootprintLoseLifeEachOpponent,
			FootprintDamageController, FootprintLoseLife, FootprintTargetPlayerLosesLife,
			FootprintDamageAttackedPlayer, FootprintCounterOnSource, FootprintDoubleCountersOnSource, FootprintCounterOnEachSubtype, FootprintCounterOnEachCreature, FootprintExileTargets, FootprintCounterOnTargets,
			FootprintDraw, FootprintMill, FootprintMillEachOpponent, FootprintEnergy, FootprintPlayerCounter,
			FootprintCreateToken, FootprintInvestigate, FootprintMonarch, FootprintHeadChef,
			FootprintPumpSource, FootprintPumpObject, FootprintScheduleForEventCard, FootprintScheduleForObject, FootprintKeywordOnSubject,
			FootprintManifest, FootprintImpulseExile, FootprintUntapSource, FootprintRestrictSource, FootprintKeywordOnSource, FootprintTapTargets, FootprintCondition,
			FootprintUntapLandsYouControl, FootprintUntapCounteredYouControl, FootprintUntapNonlandYouControl, FootprintDamageTargetPlayer, FootprintDamageCaster, FootprintCasterLosesLife,
			FootprintPumpTargets, FootprintUntapTargets, FootprintTapOrUntapTargets, FootprintAlterTargets, FootprintGainControlTargets, FootprintReturnSourceToHand, FootprintTapSource, FootprintExileDeadCardWithSource, FootprintExileDiscardedCard, FootprintDamagedPlayerMills, FootprintTargetPlayerMills,
			FootprintExileEventAttacker, FootprintEventAttackerDamagesController, FootprintExileBottomEachOpponent,
			FootprintPumpOtherAttackers, FootprintPumpEachCreature, FootprintSubjectDamagesTarget,
			FootprintSwitchTargetsPT, FootprintBasePTTargets, FootprintExileDeadCard,
			FootprintDrawEachPlayer, FootprintDamagedPlayerExilesTop, FootprintExileTopEachPlayer, FootprintRemoveCounterFromSource, FootprintCopyTriggeringSpell, FootprintCreateTokenCopyOfSource, FootprintCreateTokenCopyOfSubject, FootprintAddPhases,
			FootprintIncreaseSpeed, FootprintLeaverOpponentsDraw, FootprintLeaverOpponentsGainLife, FootprintCreateTokenCopyOfEntered:
		case FootprintNextSpellPromise:
			// Nothing is picked as it resolves (#8746).
		case FootprintAddMana:
			// The colour of "one mana of any color" is picked as it
			// resolves; mana of a fixed colour is no choice (#8463).
			if s.ManaPick {
				return true
			}
		default:
			return true
		}
	}
	return false
}

// readsItemAmount reports a footprint with a step whose amount is the
// item's frozen Params.Amount (FootprintStep.AmountFromItem).
func readsItemAmount(steps []FootprintStep) bool {
	for _, s := range steps {
		if s.AmountFromItem {
			return true
		}
	}
	return false
}

// comparesItemAmount reports a footprint with a step that compares the
// item's frozen Params.Amount with its source (FootprintCondSourceSize).
func comparesItemAmount(steps []FootprintStep) bool {
	for _, s := range steps {
		if s.Kind == FootprintCondition && s.Cond == FootprintCondSourceSize {
			return true
		}
	}
	return false
}

// interchangeableItems reports whether two items of a batch are the same
// ability of the same object, carrying nothing that differs: exchanging
// them gives the same sequence of effects, whatever they do and whatever
// is on the board (#7455: two draws put two of Lorescale Coatl's counter
// on it beside another trigger). It is the per-pair form of the identical
// batch skip (identicalItems), and stricter: the items may differ only in
// their triggering events, so it is no answer for an item whose footprint
// reads its own (triggerAccess.ownReads).
func interchangeableItems(a, b *StackItem) bool {
	return a.SourceCardID == b.SourceCardID && a.SourceEpoch == b.SourceEpoch &&
		a.SourceObject == b.SourceObject && a.Controller == b.Controller &&
		a.Label == b.Label && a.Body == b.Body && a.XValue == b.XValue &&
		reflect.DeepEqual(a.Params, b.Params) &&
		len(a.Targets) == 0 && len(b.Targets) == 0
}

// untapsOnly reports an item whose every step untaps a set of its
// controller's permanents. Two such items on one permanent commute
// (#8741): the first untaps it and the second finds it untapped (CR
// 701.26b), so it untaps once either way. What each set holds is the
// pair's other rules' question.
func untapsOnly(a *triggerAccess) bool {
	if a.optional || len(a.steps) == 0 {
		return false
	}
	for _, s := range a.steps {
		if s.Kind != FootprintUntapLandsYouControl && s.Kind != FootprintUntapCounteredYouControl && s.Kind != FootprintUntapNonlandYouControl &&
			s.Kind != FootprintAttackingOpponentUntapsNonland {
			return false
		}
	}
	return true
}

// attackPickLearnsFrom reports whether b's controller, choosing what b's
// token attacks (CR 508.4, #9067), could know more once a has resolved,
// or another player deciding for a could know the choice: a shows a
// hidden card, or another player decides something as a resolves.
// Everything else a does is public and the same in every order, so the
// player can choose with it in mind.
func attackPickLearnsFrom(a, b *triggerAccess) bool {
	if a.draws[b.controller] > 0 || a.cards[b.controller] || a.reveals() {
		return true
	}
	if a.optional && a.chooser != b.controller {
		return true
	}
	for _, s := range a.steps {
		if s.Kind == FootprintWardTax || s.Kind == FootprintDamagedPlayerDiscards {
			return true
		}
	}
	return false
}

// mayAddAttackTarget reports whether the item could give an attacking
// token one more thing to attack: a planeswalker or battle entering, or a
// permanent becoming one. One already there is in the pick's reads, and a
// player who could leave the game is the elimination rule's.
func (a *triggerAccess) mayAddAttackTarget() bool {
	if a.grantsTypes || a.emits[EventETB] && len(a.entries) == 0 {
		return true
	}
	for _, e := range a.entries {
		if c := (Card{TypeLine: e.typeLine}); e.typeLine == "" || c.IsPlaneswalker() || c.IsBattle() {
			return true
		}
	}
	return false
}

// mayPutCreatureCard reports whether the item can put a card, not a
// token, onto the battlefield that might be a creature.
func (a *triggerAccess) mayPutCreatureCard() bool {
	if a.emits[EventETB] && len(a.entries) == 0 {
		return true
	}
	for _, e := range a.entries {
		if !e.token && e.mayBeCreature(false) {
			return true
		}
	}
	return false
}

// hasAnyCounter reports a permanent with a counter of any kind on it.
func hasAnyCounter(c *Card) bool {
	for _, n := range c.Counters {
		if n > 0 {
			return true
		}
	}
	return false
}

// counteredSetMayGrowLocked reports whether a can add a permanent to the
// ones player p controls that have a counter on them and may be tapped
// (#8741): a counter it puts on one of p's permanents, on a card that is
// not on the battlefield yet, or on something the footprint doesn't name,
// or a permanent it puts onto the battlefield under p that might enter
// tapped with a counter of its own.
//
// Caller must hold g.mu.
func (g *Game) counteredSetMayGrowLocked(a *triggerAccess, p uuid.UUID) bool {
	if a.emits[EventCounterPlaced] && len(a.countersOn) == 0 {
		return true
	}
	for id := range a.countersOn {
		z := g.findCardZoneLocked(id)
		if z == nil || z.Kind != ZoneBattlefield {
			return true
		}
		if c, ok := g.LookupCardForEffect(id); !ok || c.Controller == p {
			return true
		}
	}
	return entersTappedUnder(a, p)
}

// entersTappedUnder reports whether a can put a permanent onto the
// battlefield under p that might be tapped.
func entersTappedUnder(a *triggerAccess, p uuid.UUID) bool {
	if a.emits[EventETB] && len(a.entries) == 0 {
		return true
	}
	for _, e := range a.entries {
		if e.controller == p && !e.untapped {
			return true
		}
	}
	return false
}

// sameTapOfOneTarget reports two items of one ability, under one
// controller, with the same one chosen target, that do nothing but tap it
// and keep it from untapping (FootprintTapTargets): two Junk Winder
// triggers on one permanent (#8578). Only an untapped permanent can be
// tapped (CR 701.26a), and the skipped untap is recorded once however
// often it is put there (Game.SkipNextUntapStepsForEffect), so the first
// of the two to do anything does all of it and the other adds nothing.
// That holds whatever makes a target legal (CR 608.2b): if the first tap
// makes the second item's target illegal, the target is tapped already.
//
// The items may have different sources (two Junk Winders). They must be
// one ability: another ability could tap for a different number of untap
// steps, and its target clause could stop admitting what the first
// tapped. With several targets, a first tap that made one of them
// illegal could move the other item to the next. An "if" or a "you may" is another step or a decision, so
// neither is covered. What another item reads of the target is that
// pair's own conflict.
func sameTapOfOneTarget(a, b *StackItem, aa, ba *triggerAccess) bool {
	return tapsOnly(aa) && tapsOnly(ba) && reflect.DeepEqual(aa.steps, ba.steps) &&
		a.Body == CatalogTriggeredBodyKey && a.Body == b.Body &&
		a.Controller == b.Controller && a.Label == b.Label &&
		len(a.Targets) == 1 && reflect.DeepEqual(a.Targets, b.Targets) &&
		reflect.DeepEqual(a.Params, b.Params)
}

// sameKeywordOnOneSubject reports two items of one ability, under one
// controller, with no targets, that do nothing but give the same object
// the same keywords until end of turn (FootprintKeywordOnSubject): two
// Rapid Augmenters' "it gains haste until end of turn" on one entering
// token (#8674). Each registers the same layer-6 record on that object
// whichever resolves first, so the object ends the batch with the same
// abilities either way. The object is the same entering object (its
// snapshot's ID and epoch) or, on an attack, the same declared attacker.
//
// They must be one ability: two different grants (haste and menace, say)
// still commute, but their labels and records differ, and nothing here
// compares keyword lists. A second step or a "you may" is another write
// or a decision, so neither is covered. What another item reads or writes
// of the object is that pair's own conflict.
func sameKeywordOnOneSubject(a, b *StackItem, aa, ba *triggerAccess) bool {
	return keywordOnSubjectOnly(aa) && keywordOnSubjectOnly(ba) &&
		a.Body == CatalogTriggeredBodyKey && a.Body == b.Body &&
		a.Controller == b.Controller && a.Label == b.Label &&
		len(a.Targets) == 0 && len(b.Targets) == 0 &&
		reflect.DeepEqual(a.Params, b.Params) &&
		sameTriggerSubject(a.Trigger, b.Trigger)
}

// plusOneCountersCommuteLocked reports two items that each do nothing but
// put +1/+1 counters on permanents, with no decision, and so leave every
// permanent they share with the same counters in either order (#9896:
// Yahenni's "put a +1/+1 counter on Yahenni" beside Cordial Vampire's "on
// each Vampire you control"). Adding counters commutes (CR 122.1), and a
// +1/+1 counter only raises power and toughness, so neither item can kill
// what the other counts, or take it off the battlefield. What each reads
// is its source, or the creatures its controller controls of a subtype,
// and a counter changes neither, unless a static on the board can change
// a type line (boardTypeChangesLocked), which this leaves asking. A
// watcher of counters being put (EventCounterPlaced) is the reactor
// rule's, a state trigger's threshold is stateWatchMadeTrueLocked's, and a
// rules-bearing permanent written (rules, pumpRules) stays a conflict.
//
// Caller must hold g.mu.
func (g *Game) plusOneCountersCommuteLocked(a, b *triggerAccess) bool {
	if !plusOneCountersOnly(a) || !plusOneCountersOnly(b) {
		return false
	}
	if (a.traitReads || b.traitReads) && g.boardTypeChangesLocked().any() {
		return false
	}
	return true
}

// plusOneCountersOnly reports an item whose whole footprint puts +1/+1
// counters on its source, on each creature its controller controls, or on
// each of those with a subtype, decided by nobody, that reads nothing of
// its own trigger and writes no permanent that bears rules.
func plusOneCountersOnly(a *triggerAccess) bool {
	if a.optional || a.ownReads || a.rules || a.pumpRules || len(a.steps) == 0 || len(a.draws) > 0 || len(a.cards) > 0 {
		return false
	}
	for _, s := range a.steps {
		switch s.Kind {
		case FootprintCounterOnSource, FootprintCounterOnEachSubtype, FootprintCounterOnEachCreature:
			if s.Counter != CounterPlusOne || s.N <= 0 {
				return false
			}
		default:
			return false
		}
	}
	return true
}

// keywordOnSubjectOnly reports an item whose whole footprint is one
// FootprintKeywordOnSubject step it resolves without a decision.
func keywordOnSubjectOnly(a *triggerAccess) bool {
	return !a.optional && len(a.steps) == 1 && a.steps[0].Kind == FootprintKeywordOnSubject
}

// sameTriggerSubject reports two triggering events that name one object
// the way FootprintKeywordOnSubject reads it: on an attack the declared
// attacker, on an entry the entering object's ID and epoch (CR 400.7).
func sameTriggerSubject(a, b *TriggerContext) bool {
	if a == nil || b == nil || a.Event.Kind != b.Event.Kind {
		return false
	}
	switch a.Event.Kind {
	case EventAttack:
		return a.Event.CardID != uuid.Nil && a.Event.CardID == b.Event.CardID
	case EventETB:
		return a.Object != nil && b.Object != nil &&
			a.Object.ID == b.Object.ID && a.Object.Epoch == b.Object.Epoch
	}
	return false
}

// tapsOnly reports an item whose whole footprint is one
// FootprintTapTargets step it resolves without a decision, or that step
// followed by a fixed number of counters of one kind on the same target
// (Fear of Sleep Paralysis' "tap up to one target creature and put a stun
// counter on it", #9892). Two such items of one ability on one target
// leave it tapped with twice the counters in either order: the second tap
// finds it tapped, and the counters add.
func tapsOnly(a *triggerAccess) bool {
	if a.optional || len(a.steps) == 0 || len(a.steps) > 2 || a.steps[0].Kind != FootprintTapTargets {
		return false
	}
	if len(a.steps) == 1 {
		return true
	}
	c := a.steps[1]
	return c.N > 0 && c.Counter != "" &&
		reflect.DeepEqual(c, FootprintStep{Kind: FootprintCounterOnTargets, N: c.N, Counter: c.Counter})
}

// keyedTriggerAccessLocked resolves an engine keyword trigger's item
// (prowess) against its body's declared footprint. The item must be
// exactly what the keyword's Build makes: no targets, modes, Params,
// payload, X or division, and no field beyond the ones a plain built
// item may set.
func (g *Game) keyedTriggerAccessLocked(t *StackItem, steps []FootprintStep) (triggerAccess, bool) {
	params := t.Params
	if stepsNameObject(steps) {
		// Exalted's attacker (trig60) or the decayed creature (#8656), and
		// nothing else in Params.
		o := params.Object
		if o.ID == uuid.Nil || !reflect.DeepEqual(params, EffectParams{Object: o}) {
			return triggerAccess{}, false
		}
		params = EffectParams{}
	}
	if len(t.Targets) > 0 || len(t.Modes) > 0 || !reflect.ValueOf(params).IsZero() ||
		len(t.Payload) > 0 || t.XValue != 0 || len(t.Distribution) > 0 ||
		!builtItemIsPlain(t, TriggeredAbility{}) {
		return triggerAccess{}, false
	}
	a := newTriggerAccess(t.Controller)
	for _, s := range steps {
		if !g.addFootprintStepLocked(&a, t, s, nil) {
			return triggerAccess{}, false
		}
	}
	g.markRulesLocked(&a)
	a.steps = append(steps[:len(steps):len(steps)], a.folded...)
	return a, true
}

// stepsNameObject reports a footprint with a step about the item's
// Params.Object.
func stepsNameObject(steps []FootprintStep) bool {
	for _, s := range steps {
		if s.Kind == FootprintPumpObject || s.Kind == FootprintScheduleForObject {
			return true
		}
	}
	return false
}

// markRulesLocked sets rules for an item that writes an object whose
// abilities shape the rules the other items resolve under, and
// pumpRules for one whose only change to such an object is a pump. It
// then counts every pumped object as written.
//
// A permanent whose rules can't see a +1/+1 counter (counterBlindLocked) is
// not a rules change for an item that only puts +1/+1 counters on objects
// (#10099: Strong, the Brutish Thespian's own enrage counters).
func (g *Game) markRulesLocked(a *triggerAccess) {
	for id := range a.writes {
		if id != a.returned && !a.diesMoves.returned[id] && !a.onlyTimeTickOn(id) && !g.objectInertLocked(id) && !(a.plusCountersOnly && g.counterBlindLocked(id)) &&
			!(a.countersOnly && g.counterWriteInertLocked(id)) {
			a.rules = true
		}
	}
	for id := range a.pumped {
		if !a.writes[id] && !g.pumpInertLocked(id) {
			a.pumpRules = true
		}
	}
	for id := range a.pumped {
		a.writes[id] = true
	}
	a.foldKeyworded()
}

// builtItemPlainFields are the StackItem fields a built item may set and
// still be read by its footprint alone: the engine's own stamps (identity,
// kind, ordering, the triggering event, the source object, the catalog
// row), the controller and owner the footprint resolves "you" against,
// the label, and the targets of a declared target clause. Params are
// checked separately (only the row stamp may be set). Every other field
// a Build sets makes the item one the check cannot describe.
var builtItemPlainFields = map[string]bool{
	"ID": true, "Kind": true, "Controller": true, "BaseController": true, "Owner": true,
	"SourceCardID": true, "SourceEpoch": true, "SourceObject": true, "Label": true,
	"DoubledBy": true, "DoubledByName": true, "Targets": true, "Trigger": true,
	"Seq": true, "Effect": true, "Body": true, "Params": true, "Ordered": true,
	"TargetsAnnouncePending": true, "targetSpec": true,
	// #1511's ordering mark: it says how a batch may be ordered and
	// changes nothing the item does (#3013, prowess).
	"Commutes": true,
}

// builtItemIsPlain reports whether an item a row's Build made sets only
// builtItemPlainFields, and targets only through the row's declared
// target clause: its Targets, or a TargetsFrom that reads only its trigger
// context (Hideous Taskmaster's one clause per opponent of the caster,
// #9958), which is fixed as the item is put on the stack as a printed
// clause is (#8536).
func builtItemIsPlain(t *StackItem, row TriggeredAbility) bool {
	if len(t.Targets) > 0 && row.Targets == nil && (row.TargetsFrom == nil || row.TargetsFromReadsBoard) {
		return false
	}
	v := reflect.ValueOf(t).Elem()
	ty := v.Type()
	for i := 0; i < v.NumField(); i++ {
		if !builtItemPlainFields[ty.Field(i).Name] && !v.Field(i).IsZero() {
			return false
		}
	}
	return true
}

// addFootprintStepLocked adds one step's reads, writes and events.
func (g *Game) addFootprintStepLocked(a *triggerAccess, t *StackItem, s FootprintStep, targets []uuid.UUID) bool {
	you := t.Controller
	// #9896: a step that damages only players says so to emit, so a
	// "whenever this creature is dealt damage" row isn't read as reacting.
	prevPlayerDamage := a.playerDamageStep
	a.playerDamageStep = playerDamageSteps[s.Kind]
	defer func() { a.playerDamageStep = prevPlayerDamage }()
	if s.TokenSizeFromCast != "" || (s.AmountFromCast != "" && s.AmountFromCast != CastAmountSpellsYouCast) {
		// The amount is the triggering spell's or its caster's.
		a.ownReads = true
	}
	s, nothing, ok := g.settleCastAmountLocked(t, s)
	if !ok || nothing {
		return ok
	}
	if s.AmountFromBoard {
		if s.N, ok = g.boardAmountLocked(a, t, s); !ok {
			return false
		}
	}
	if s.AmountFromEvent {
		// The event's amount was fixed when the trigger was made, so no
		// other item of the batch can change it.
		if t.Trigger == nil || t.Trigger.Event.Amount <= 0 {
			return false
		}
		s.N = t.Trigger.Event.Amount
	}
	if s.AmountFromDepartedSubjectPower {
		n, ok := g.footprintDepartedSubjectPowerLocked(t)
		if !ok || s.Kind != FootprintCreateToken {
			return false
		}
		if n <= 0 {
			return true
		}
		s.N = n
	}
	if upkeepRowKind(s.Kind) {
		return g.addUpkeepRowStepLocked(a, t, s)
	}
	if islandBounceKind(s.Kind) {
		return g.addIslandBounceLocked(a, t)
	}
	if keywordUpkeepKind(s.Kind) {
		return g.addKeywordUpkeepStepLocked(a, t, s)
	}
	if s.Kind == FootprintMayPayLife {
		return g.addMayPayLifeLocked(a, t, s) // #9493
	}
	if diesMoveKind(s.Kind) {
		return g.addDiesMoveStepLocked(a, t, s)
	}
	if suspectGoadKind(s.Kind) {
		return g.addSuspectTargetsGoadSuspectedLocked(a, targets)
	}
	switch s.Kind {
	case FootprintGainLife:
		if s.AmountFromDepartedSourcePower {
			// "and you gain X life", X the departed source's power
			// (Ukkima, Stalking Shadow, #9903): frozen as it left.
			n, ok := g.footprintDepartedSourcePowerLocked(t)
			if !ok {
				return false
			}
			s.N = n
		}
		if s.AmountFromTarget {
			// The toughness is read off the chosen card target (#9881):
			// with none, there is nothing to read and the row is refused.
			if len(targets) == 0 {
				return false
			}
			for _, id := range targets {
				a.reads[id] = true
			}
			a.charReads = true
		}
		if s.AmountFromSubject {
			a.ownReads = true
			if t.Trigger == nil || t.Trigger.Object == nil {
				return false
			}
			subject := t.Trigger.Object.ID
			if z := g.findCardZoneLocked(subject); z != nil && z.Kind == ZoneBattlefield {
				a.reads[subject] = true
				a.charReads = true
			}
		}
		a.life[you] |= lifeUp
		if a.gains == nil {
			a.gains = map[uuid.UUID][]int{}
		}
		if s.AmountFromSubject || s.AmountFromTarget || s.N <= 0 {
			a.gains[you] = append(a.gains[you], -1)
		} else {
			a.gains[you] = append(a.gains[you], s.N)
		}
		a.emit(EventChangeLife)
	case FootprintDamageEachOpponent:
		n := s.N
		dealer := t.SourceCardID
		ok := true
		switch {
		case s.AmountFromSourcePower:
			n, ok = g.footprintSourcePowerLocked(a, t)
		case s.AmountFromDepartedSourcePower:
			n, ok = g.footprintDepartedSourcePowerLocked(t)
		case s.SubjectDealsByPower:
			dealer, n, ok = g.footprintSubjectPowerLocked(a, t)
		case s.AmountFromDevotion != "":
			n, ok = g.footprintDevotionLocked(a, t, s.AmountFromDevotion)
		}
		if !ok || !g.footprintDamageSourceLocked(a, dealer) {
			return false
		}
		// A teammate is counted too, here and in the other each-opponent
		// steps: they aren't touched (CR 102.3), and a step that claims
		// more than it touches only asks for an order that didn't matter.
		for _, p := range g.Seats {
			if p == nil || p.Eliminated || p.ID == you {
				continue
			}
			a.life[p.ID] |= lifeDown
			a.lifeLoss[p.ID] += n
		}
		// A fixed amount, one event to each opponent (DamageWatch.AtLeast,
		// #10346). An amount read off a creature's power or off devotion isn't noted.
		plain := !s.AmountFromSourcePower && !s.AmountFromDepartedSourcePower && !s.SubjectDealsByPower && s.AmountFromDevotion == ""
		a.hitNoted = plain
		if plain && n > a.hitMax {
			a.hitMax = n
		}
		a.emit(EventDealDamage, EventChangeLife)
		a.hitNoted = false
	case FootprintDamageController:
		if !g.footprintDamageSourceLocked(a, t.SourceCardID) {
			return false
		}
		a.life[you] |= lifeDown
		a.lifeLoss[you] += s.N
		a.emit(EventDealDamage, EventChangeLife)
	case FootprintEventAttackerDamagesController:
		// The attacker from the triggering event, still on the
		// battlefield, and its controller still in the game (#8461).
		if s.N <= 0 || t.Trigger == nil || t.Trigger.Event.Kind != EventAttack {
			return false
		}
		attacker := t.Trigger.Event.CardID
		z := g.findCardZoneLocked(attacker)
		if z == nil || z.Kind != ZoneBattlefield {
			return false
		}
		c, ok := g.LookupCardForEffect(attacker)
		if !ok {
			return false
		}
		victim := g.playerByIDLocked(c.Controller)
		if victim == nil || victim.Eliminated {
			return false
		}
		if !g.footprintDamageSourceLocked(a, attacker) {
			return false
		}
		a.ownReads = true
		a.life[victim.ID] |= lifeDown
		a.lifeLoss[victim.ID] += s.N
		a.emit(EventDealDamage, EventChangeLife)
	case FootprintDamageAttackedPlayer:
		// The player the attack is at, from the triggering event. Not a
		// player (a planeswalker or battle), gone, or no event: refused.
		if t.Trigger == nil || t.Trigger.Event.Kind != EventAttack {
			return false
		}
		defender := g.playerByIDLocked(t.Trigger.Event.Target)
		if defender == nil || defender.Eliminated {
			return false
		}
		if !g.footprintDamageSourceLocked(a, t.SourceCardID) {
			return false
		}
		a.life[defender.ID] |= lifeDown
		a.lifeLoss[defender.ID] += s.N
		a.emit(EventDealDamage, EventChangeLife)
	case FootprintDamageDrawer, FootprintDrawerLosesLife, FootprintDamageCaster, FootprintCasterLosesLife:
		// The player who drew, or who cast the spell (#8833), from the
		// triggering event. Another event, or a player who has left the
		// game: refused.
		want := EventDrawCard
		if s.Kind == FootprintDamageCaster || s.Kind == FootprintCasterLosesLife {
			want = EventCast
		}
		if s.AmountFromSourcePower {
			// "Damage equal to its power to that player" (Gleeful
			// Arsonist, #8680): the source's power through the layers as
			// the item resolves, read as FootprintDamageEachOpponent's.
			// Only the damage step reads it; a source that has left or is
			// another object now is refused.
			if s.Kind != FootprintDamageCaster {
				return false
			}
			var ok bool
			if s.N, ok = g.footprintSourcePowerLocked(a, t); !ok {
				return false
			}
		}
		if s.N <= 0 || t.Trigger == nil || t.Trigger.Event.Kind != want {
			return false
		}
		drawer := g.playerByIDLocked(t.Trigger.Event.Actor)
		if drawer == nil || drawer.Eliminated {
			return false
		}
		if s.Kind == FootprintDamageDrawer || s.Kind == FootprintDamageCaster {
			if !g.footprintDamageSourceLocked(a, t.SourceCardID) {
				return false
			}
			a.emit(EventDealDamage)
		}
		a.life[drawer.ID] |= lifeDown
		a.lifeLoss[drawer.ID] += s.N
		a.emit(EventChangeLife)
	case FootprintTargetPlayerLosesLife:
		// The first player target, the one the step acts on. An item
		// with none declares nothing to lose, and is refused rather than
		// read as a no-op.
		var target uuid.UUID
		for _, ref := range t.Targets {
			if ref.Kind == TargetPlayer {
				target = ref.ID
				break
			}
		}
		if target == uuid.Nil {
			return false
		}
		n := s.N
		if s.AmountFromItem {
			n = t.Params.Amount
		}
		a.playerReads[target] = true
		a.life[target] |= lifeDown
		a.lifeLoss[target] += n
		a.emit(EventChangeLife)
	case FootprintLoseLifeEachOpponent:
		// The source is passed on as the loss's attribution and nothing
		// else reads it, so the step reads no object.
		n := s.N
		if s.AmountFromItem {
			n = t.Params.Amount
		}
		if s.AmountFromDevotion != "" {
			// Gray Merchant's drain (#9897): the count Fanatic of Mogis's
			// damage reads, refused where that is.
			var ok bool
			if n, ok = g.footprintDevotionLocked(a, t, s.AmountFromDevotion); !ok {
				return false
			}
		}
		for _, p := range g.Seats {
			if p == nil || p.Eliminated || p.ID == you {
				continue
			}
			a.life[p.ID] |= lifeDown
			a.lifeLoss[p.ID] += n
		}
		a.emit(EventChangeLife)
	case FootprintLoseLife:
		// The controller's own loss: the elimination rule asks when a
		// gain or anything else the player touches could land after it
		// takes them to 0 (CR 704.5a).
		a.life[you] |= lifeDown
		a.lifeLoss[you] += s.N
		a.emit(EventChangeLife)
	case FootprintCounterOnSource, FootprintDoubleCountersOnSource:
		if s.Kind == FootprintDoubleCountersOnSource && s.Counter == "" {
			return false
		}
		a.countersOn[t.SourceCardID] = true
		a.reads[t.SourceCardID] = true
		if z := g.findCardZoneLocked(t.SourceCardID); z != nil && z.Kind == ZoneBattlefield {
			a.writes[t.SourceCardID] = true
			if s.Kind == FootprintCounterOnSource && s.Counter != "" {
				if a.sourceCounters == nil {
					a.sourceCounters = map[string]int{}
				}
				a.sourceCounters[s.Counter] += max(s.N, 1)
			}
		}
		a.emit(EventCounterPlaced)
	case FootprintEvolve:
		// resolveEvolve: the entered creature rides on item.Trigger, read
		// live or as it last existed (CR 608.2h); the source is read live,
		// and nothing happens once it has left (CR 400.7). Both are read
		// through the layers, so a static that sees what another item
		// changes can change the comparison.
		if t.Trigger == nil || t.Trigger.Event.Kind != EventETB || t.Trigger.Object == nil {
			return false
		}
		a.reads[t.Trigger.Object.ID] = true
		a.reads[t.SourceCardID] = true
		a.ownReads = true
		a.charReads = true
		a.countersOn[t.SourceCardID] = true
		if z := g.findCardZoneLocked(t.SourceCardID); z != nil && z.Kind == ZoneBattlefield {
			a.writes[t.SourceCardID] = true
			if a.sourceCounters == nil {
				a.sourceCounters = map[string]int{}
			}
			a.sourceCounters[CounterPlusOne]++
		}
		a.emit(EventCounterPlaced, EventEvolved)
	case FootprintReflexiveIfSourceCounters:
		if s.Counter == "" || s.N <= 0 {
			return false
		}
		a.reads[t.SourceCardID] = true
		a.ownReads = true
		z := g.findCardZoneLocked(t.SourceCardID)
		if z == nil || z.Kind != ZoneBattlefield {
			// Gone: the intervening "if" can't hold (CR 603.4).
			break
		}
		c, ok := g.LookupCardForEffect(t.SourceCardID)
		if !ok {
			return false
		}
		if c.Counters[s.Counter]+a.sourceCounters[s.Counter] < s.N {
			break
		}
		// Charged (#8576): the reflexive trigger is made, goes on the
		// stack above the rest of the batch and resolves right after
		// this item (CR 603.12, CR 603.3b). Its target is chosen then,
		// among the creatures the controller controls at that moment,
		// and it gets a +1/+1 counter and trample (Earthbender
		// Ascension). Any of them may be chosen, so each is read,
		// written and may get the counter, and the set is read: a
		// creature another item makes earlier in the batch could be the
		// target.
		if !s.ReflexiveGrowsChosen {
			return false
		}
		for i := range g.Battlefield.Cards {
			bc := &g.Battlefield.Cards[i]
			if bc.Controller == you && bc.IsCreature() {
				a.reads[bc.InstanceID] = true
				a.writes[bc.InstanceID] = true
				a.countersOn[bc.InstanceID] = true
			}
		}
		a.traitReads = true
		a.creatureSetReads = true
		// The trigger is made and put on the stack, its target becomes
		// a target (a heroic-style watcher of abilities sees it), and it
		// resolves.
		a.emit(EventTrigger, EventBecomesTarget, EventResolve, EventCounterPlaced)
	case FootprintProliferate:
		if !g.addProliferateLocked(a) {
			return false
		}
	case FootprintCounterOnEachSubtype:
		// B17PutCounterOnEachVampireYouControl's read: the creatures
		// the controller controls with the subtype as the source's text
		// names it now (a departed source's last words), through the
		// layers. Each is written; the set itself is read.
		if s.Subtype == "" || s.N <= 0 || s.Counter == "" {
			return false
		}
		word := g.TextReaderForEffect(t).TextSubtype(s.Subtype)
		for i := range g.Battlefield.Cards {
			c := &g.Battlefield.Cards[i]
			if c.Controller == you && c.IsCreature() && c.HasSubtype(word) {
				a.reads[c.InstanceID] = true
				a.writes[c.InstanceID] = true
			}
		}
		a.traitReads = true
		a.subtypeReads = append(a.subtypeReads, word)
		a.emit(EventCounterPlaced)
	case FootprintKeywordsOnYourCreatures:
		if !g.addKeywordsOnYourCreaturesLocked(a, you, s) {
			return false
		}
	case FootprintCounterOnEachCreature:
		// B11PutCountersOnEachCreatureYouControl's read: every creature
		// the controller controls, through the layers. Each is written;
		// the set itself is read.
		if s.N <= 0 || s.Counter == "" {
			return false
		}
		for i := range g.Battlefield.Cards {
			c := &g.Battlefield.Cards[i]
			if c.Controller == you && c.IsCreature() && (!s.Attacking || c.AttackingTarget != uuid.Nil) {
				a.reads[c.InstanceID] = true
				a.writes[c.InstanceID] = true
			}
		}
		a.traitReads = true
		// Only attacking creatures: a permanent put onto the
		// battlefield isn't attacking (CR 506.3), so only a token created
		// attacking joins the set (#8461, #8537).
		a.creatureSetReads = a.creatureSetReads || !s.Attacking
		a.attackingSetReads = a.attackingSetReads || s.Attacking
		a.emit(EventCounterPlaced)
	case FootprintUntapLandsYouControl:
		// UntapAllLandsControlledBy's read: every land the controller
		// controls, through the layers. Each is written; the set itself
		// is read.
		for i := range g.Battlefield.Cards {
			c := &g.Battlefield.Cards[i]
			if c.Controller == you && c.IsLand() {
				a.reads[c.InstanceID] = true
				if c.Tapped {
					a.writes[c.InstanceID] = true
				}
			}
		}
		a.traitReads = true
		a.landSetReads = true
		a.emit(EventUntapCard)
	case FootprintUntapNonlandYouControl:
		// Paradox Engine's set (#8833): what could join it tapped is
		// entersTappedUnder's.
		for i := range g.Battlefield.Cards {
			c := &g.Battlefield.Cards[i]
			if c.Controller != you || c.IsLand() {
				continue
			}
			a.reads[c.InstanceID] = true
			if c.Tapped {
				a.writes[c.InstanceID] = true
				a.emit(EventUntapCard)
			}
		}
		a.traitReads = true
		a.nonlandUntapReads = true
	case FootprintUntapCounteredYouControl:
		for i := range g.Battlefield.Cards {
			c := &g.Battlefield.Cards[i]
			if c.Controller != you || !hasAnyCounter(c) {
				continue
			}
			a.reads[c.InstanceID] = true
			if c.Tapped {
				a.writes[c.InstanceID] = true
				a.emit(EventUntapCard)
			}
		}
		a.counteredUntapReads = true
	case FootprintManifest:
		if s.N <= 0 {
			return false
		}
		a.cards[you] = true
		a.beyondDraw[you] = true
		for i := 0; i < s.N; i++ {
			a.entries = append(a.entries, footprintEntry{controller: you, nonland: true, typeLine: "Creature", power: 2, powerKnown: true, untapped: true})
		}
		a.emit(EventETB, EventZoneMove)
	case FootprintDamagedPlayerDiscards:
		// The player the triggering damage was dealt to. No damage
		// event, a target that isn't a player, or one who has left the
		// game: refused.
		if s.N <= 0 || t.Trigger == nil || t.Trigger.Event.Kind != EventDealDamage {
			return false
		}
		victim := g.playerByIDLocked(t.Trigger.Event.Target)
		if victim == nil || victim.Eliminated || !g.discardPoolInertLocked(victim) {
			return false
		}
		a.cards[victim.ID] = true
		a.beyondDraw[victim.ID] = true
		// The card goes from a hand to a graveyard, so a graveyard
		// watch (#8156) keeps asking.
		a.graveyardFeed = true
		a.emit(EventDiscardCard, EventZoneMove)
	case FootprintDamageTargetPlayer:
		if s.AmountFromDepartedSourcePower {
			// Ukkima, Stalking Shadow's "it deals X damage to target
			// player, where X is its power" (#9903): the power it left
			// with, which nothing in the batch can change.
			n, ok := g.footprintDepartedSourcePowerLocked(t)
			if !ok {
				return false
			}
			s.N = n
		}
		return g.addTargetDamageLocked(a, t, s.N, targets)
	case FootprintPumpTargets, FootprintUntapTargets, FootprintTapOrUntapTargets, FootprintAlterTargets:
		return g.addTargetsLocked(a, s, targets)
	case FootprintGainControlTargets:
		return g.addGainControlTargetsLocked(a, you, targets)
	case FootprintReturnSourceToHand, FootprintTapSource:
		s.Kind = map[FootprintKind]FootprintKind{
			FootprintReturnSourceToHand: FootprintReturnToHandTargets, FootprintTapSource: FootprintTapTargets}[s.Kind]
		a.reads[t.SourceCardID] = true
		return g.addFootprintStepLocked(a, t, s, []uuid.UUID{t.SourceCardID})
	case FootprintLoot:
		return g.addLootLocked(a, t, s)
	case FootprintPayloadExiledToGraveyardDamageEachOpponent:
		return g.addPayloadExiledToGraveyardLocked(a, t)
	case FootprintExileDiscardedCard:
		// The discarded card, from the triggering discard. No discard,
		// or one that names no card: refused. It is exiled only from a
		// graveyard, so it is written only while it is in one.
		if t.Trigger == nil || t.Trigger.Event.Kind != EventDiscardCard || t.Trigger.Event.CardID == uuid.Nil {
			return false
		}
		card := t.Trigger.Event.CardID
		a.reads[card] = true
		a.ownReads = true
		if c, ok := g.LookupCardForEffect(card); ok {
			if z := g.findCardZoneLocked(card); z != nil && z.Kind == ZoneGraveyard {
				a.writes[card] = true
				a.cards[c.Owner] = true
				a.beyondDraw[c.Owner] = true
			}
		}
		// The exile is linked to the source (CR 607.2a).
		src := t.SourceCardID
		a.reads[src] = true
		if z := g.findCardZoneLocked(src); z != nil && z.Kind == ZoneBattlefield {
			a.writes[src] = true
		}
		a.emit(EventZoneMove)
	case FootprintExileDeadCardWithSource:
		// The dead card, from the triggering exit. No exit, or one that
		// names no card: refused. It is exiled only from a graveyard, so
		// it is written only while it is in one.
		if t.Trigger == nil || t.Trigger.Event.Kind != EventLTB || t.Trigger.Event.CardID == uuid.Nil {
			return false
		}
		dead := t.Trigger.Event.CardID
		a.reads[dead] = true
		a.ownReads = true
		if c, ok := g.LookupCardForEffect(dead); ok {
			if z := g.findCardZoneLocked(dead); z != nil && z.Kind == ZoneGraveyard {
				a.writes[dead] = true
				a.cards[c.Owner] = true
				a.beyondDraw[c.Owner] = true
			}
		}
		// The link names the source: two items of one source tie here.
		src := t.SourceCardID
		a.reads[src] = true
		if z := g.findCardZoneLocked(src); z != nil && z.Kind == ZoneBattlefield {
			a.writes[src] = true
		}
		// Every card exiled with the source, whatever object of it
		// exiled it: the most the return can send to a graveyard.
		if g.Exile != nil {
			for i := range g.Exile.Cards {
				c := &g.Exile.Cards[i]
				if c.ExiledWith.ID == src {
					a.writes[c.InstanceID] = true
					a.cards[c.Owner] = true
					a.beyondDraw[c.Owner] = true
				}
			}
		}
		a.graveyardFeed = true
		a.emit(EventZoneMove)
	case FootprintRestrictSource, FootprintKeywordOnSource:
		a.reads[t.SourceCardID] = true
		if z := g.findCardZoneLocked(t.SourceCardID); z != nil && z.Kind == ZoneBattlefield {
			a.writes[t.SourceCardID] = true
		}
	case FootprintGrantTargets:
		for _, id := range targets {
			a.reads[id] = true
			if z := g.findCardZoneLocked(id); z != nil && z.Kind == ZoneBattlefield {
				a.writes[id] = true
				a.grantsTypes = a.grantsTypes || len(s.Keywords) == 0
			}
		}
	case FootprintSacrificeSourceUnlessEscaped:
		// The source, unless it escaped, left, or changed controllers (CR
		// 701.21a): FootprintSacrificeTargets on the source.
		a.reads[t.SourceCardID] = true
		c, ok := g.LookupCardForEffect(t.SourceCardID)
		if z := g.findCardZoneLocked(t.SourceCardID); !ok || c.Escaped() || c.Controller != you || z == nil || z.Kind != ZoneBattlefield {
			break
		}
		a.writes[t.SourceCardID] = true
		if !c.IsToken() {
			a.buries[c.Owner] = true
		}
		a.leaversNamed, a.stepLeavers = true, []uuid.UUID{t.SourceCardID}
		a.emit(EventSacrifice, EventZoneMove, EventLTB, EventUnattach)
		a.leaversNamed, a.stepLeavers = false, nil
	case FootprintPutLandFromHand:
		// "If you don't, draw N cards" (Hakbal, #8838): one of the two
		// happens, and both are declared.
		if s.N > 0 {
			a.cards[you] = true
			a.draws[you] += s.N
			a.emit(EventDrawCard)
		}
		return g.addPutLandFromHandLocked(a, t)
	case FootprintReturnLandYouControl:
		return g.addReturnLandYouControlLocked(a, you)
	case FootprintTapTargets:
		for _, id := range targets {
			a.reads[id] = true
			z := g.findCardZoneLocked(id)
			if z == nil || z.Kind != ZoneBattlefield {
				continue
			}
			if c, ok := g.LookupCardForEffect(id); !ok || c.FaceDown {
				return false
			}
			a.writes[id] = true
		}
		a.emit(EventTapCard)
	case FootprintUntapSource:
		a.reads[t.SourceCardID] = true
		if z := g.findCardZoneLocked(t.SourceCardID); z != nil && z.Kind == ZoneBattlefield {
			a.writes[t.SourceCardID] = true
		}
		a.emit(EventUntapCard)
	case FootprintCounterOnTargets:
		// AddCounter on the chosen target: nothing for a card that has
		// left the battlefield (CR 608.2b), so only one still there is
		// written. Each target is read already (its legality).
		if s.AmountFromSpeed {
			// No speed puts none, and nothing in a batch the check
			// describes gives a player speed from none.
			if s.Counter == "" {
				return false
			}
			a.addSpeedRead(you)
			if g.SpeedOf(you) <= 0 {
				break
			}
		} else if s.AmountFromLifeGained {
			// Only a +1/+1 counter: the count can't be known to spare a
			// creature. No life gained puts none, and an item that gains
			// some first ties on the read.
			if s.Counter != CounterPlusOne {
				return false
			}
			a.lifeReads[you] |= lifeUp
			if g.TurnTallyFor(you).LifeGained <= 0 {
				break
			}
		} else if s.N <= 0 || s.Counter == "" {
			return false
		}
		if s.FullPartyN != 0 {
			if s.FullPartyN < 0 || s.Counter != CounterPlusOne {
				return false
			}
			a.addPartyRead()
		}
		for _, id := range targets {
			a.reads[id] = true
			if z := g.findCardZoneLocked(id); z != nil && z.Kind == ZoneBattlefield {
				// A -1/-1 counter that can kill its creature (CR 704.5f,
				// 704.5g) makes a death the step does not describe,
				// whose triggers land mid-batch (#8536).
				if s.Counter == CounterMinusOne && !g.minusCountersSpareLocked(id, s.N) {
					return false
				}
				a.writes[id] = true
				a.countersOn[id] = true
			}
		}
		a.emit(EventCounterPlaced)
	case FootprintExileTargets:
		return g.addExileTargetsLocked(a, t, targets)
	case FootprintWarpExile:
		return g.addWarpExileLocked(a, targets)
	case FootprintDestroyTargets:
		// The destroy route skips a target that has left (#8487).
		for _, id := range targets {
			c, ok := g.LookupCardForEffect(id)
			if !ok {
				continue
			}
			if z := g.findCardZoneLocked(id); z == nil || z.Kind != ZoneBattlefield {
				continue
			}
			if !g.footprintDestroyableLocked(id) {
				return false
			}
			a.writes[id] = true
			if !c.IsToken() {
				a.cards[c.Owner] = true
			}
			if card, may := g.removalMayShrinkLocked(c); may {
				a.shrinks, a.shrinkCard = true, card
			}
		}
		a.emit(EventZoneMove, EventLTB, EventUnattach)
	case FootprintDamageSubject:
		// FootprintCounterOnSubject's object, refused the same way.
		if s.N <= 0 || t.Trigger == nil || t.Trigger.Event.Kind != EventETB || t.Trigger.Object == nil {
			return false
		}
		subject := t.Trigger.Object
		a.reads[subject.ID] = true
		a.ownReads = true
		a.charReads = true
		c, ok := g.LookupCardForEffect(subject.ID)
		if !ok || c.ObjectEpoch != subject.Epoch {
			break
		}
		if z := g.findCardZoneLocked(subject.ID); z == nil || z.Kind != ZoneBattlefield {
			break
		}
		deathtouch, ok := g.footprintDamagePermanentSourceLocked(a, t.SourceCardID)
		if !ok || !g.footprintDestroyableLocked(subject.ID) {
			return false
		}
		a.writes[subject.ID] = true
		a.emitDamageTo([]uuid.UUID{subject.ID})
		if g.footprintDamageMayKillLocked(subject.ID, s.N, deathtouch) {
			if !c.IsToken() {
				a.cards[c.Owner] = true
			}
			a.emit(EventZoneMove, EventLTB, EventUnattach)
		}
	case FootprintExileEventAttacker:
		// The attacker, from the triggering attack. No attack, or one
		// that names no card: refused. The item reads its own event (two
		// of them name different creatures).
		if t.Trigger == nil || t.Trigger.Event.Kind != EventAttack || t.Trigger.Event.CardID == uuid.Nil {
			return false
		}
		id := t.Trigger.Event.CardID
		a.reads[id] = true
		a.writes[id] = true
		a.ownReads = true
		if z := g.findCardZoneLocked(id); z == nil || z.Kind != ZoneBattlefield {
			c, ok := g.LookupCardForEffect(id)
			if !ok {
				return false
			}
			a.cards[c.Owner] = true
			a.beyondDraw[c.Owner] = true
		}
		a.emit(EventZoneMove, EventLTB, EventUnattach)
	case FootprintSacrificeTargets:
		// CR 701.21a: only a permanent its controller controls can be
		// sacrificed, and the body skips the rest (#8038). Each one it
		// takes leaves for a graveyard: the event kinds of a zone move
		// off the battlefield, the sacrifice itself, and a nontoken
		// card added to its owner's graveyard.
		// Each one a creature, or a nontoken, that no static on the board
		// could make a noncreature says so, for a row that sees only
		// noncreature tokens sacrificed (#9896).
		notNoncreatureToken := true
		var leavers []uuid.UUID
		for _, id := range targets {
			c, ok := g.LookupCardForEffect(id)
			if !ok {
				continue
			}
			if z := g.findCardZoneLocked(id); z == nil || z.Kind != ZoneBattlefield {
				continue
			}
			if c.Controller != you {
				if s.ByItsController {
					// Another player would sacrifice it (#10216).
					return false
				}
				continue
			}
			a.writes[id] = true
			leavers = append(leavers, id)
			if !c.IsToken() && !g.sacrificeExilesForFinalityLocked(a, &c) {
				a.cards[c.Owner] = true
			} else if c.IsToken() && !c.IsCreature() {
				notNoncreatureToken = false
			}
		}
		a.sacrificedNotNoncreatureToken = notNoncreatureToken && !g.boardTypeChangesLocked().cardTypes
		// Only these are sacrificed (#10216).
		a.leaversNamed, a.stepLeavers = true, leavers
		a.leaverExiled = allFinalityExiled(a, leavers)
		a.emit(EventSacrifice, EventZoneMove, EventLTB, EventUnattach)
		a.sacrificedNotNoncreatureToken, a.leaversNamed, a.stepLeavers, a.leaverExiled = false, false, nil, false
	case FootprintSacrificeSource:
		// CR 701.21a: only a permanent its controller controls. Its
		// events are FootprintSacrificeTargets'. A source that is no
		// creature, and that no static on the board could make one, says
		// so, for a row that sees only creatures leave
		// (TriggeredAbility.LeaveWatch).
		a.reads[t.SourceCardID] = true
		c, ok := g.LookupCardForEffect(t.SourceCardID)
		if !ok || c.Controller != you {
			break
		}
		if z := g.findCardZoneLocked(t.SourceCardID); z == nil || z.Kind != ZoneBattlefield {
			break
		}
		a.writes[t.SourceCardID] = true
		if !c.IsToken() && !g.sacrificeExilesForFinalityLocked(a, &c) {
			a.cards[c.Owner] = true
		}
		a.leaverNotCreature = !c.IsCreature() && !g.boardTypeChangesLocked().cardTypes
		a.leaversNamed, a.stepLeavers = true, []uuid.UUID{t.SourceCardID}
		a.leaverExiled = allFinalityExiled(a, a.stepLeavers)
		a.emit(EventSacrifice, EventZoneMove, EventLTB, EventUnattach)
		a.leaverNotCreature, a.leaversNamed, a.stepLeavers, a.leaverExiled = false, false, nil, false
	case FootprintReturnToHandTargets:
		// The bodies skip a card in any other zone, and Zara's skips one
		// that is no longer the same object, so the step may describe
		// more than the body does, never less (#8216).
		for _, id := range targets {
			c, ok := g.LookupCardForEffect(id)
			if !ok {
				continue
			}
			z := g.findCardZoneLocked(id)
			if z == nil || z.Kind != ZoneBattlefield && z.Kind != ZoneGraveyard {
				continue
			}
			a.writes[id] = true
			if !c.IsToken() {
				a.cards[c.Owner] = true
				a.handMoves[c.Owner] |= lifeUp
			}
			if z.Kind == ZoneBattlefield {
				a.emit(EventLTB, EventUnattach)
			}
		}
		a.emit(EventZoneMove)
	case FootprintReturnExiled:
		return g.addReturnExiledStepLocked(a, s, targets)
	case FootprintReturnSourceFromGraveyard:
		return g.addReturnSourceFromGraveyardStepLocked(a, t, s)
	case FootprintReturnFromGraveyard:
		if s.AmountFromSourcePower {
			var ok bool
			if targets, ok = g.targetsUpToSourcePowerLocked(a, t, targets); !ok {
				return false
			}
		}
		return g.addReturnFromGraveyardWithCounterLocked(a, targets, s.Counter)
	case FootprintScheduleForEventCard:
		// The card the triggering exit moved. No exit, or one that names
		// no card: refused. Whether it is still in a graveyard is read as
		// the item resolves, so the card is read here, and the item reads
		// its own event (two of them name different cards).
		if t.Trigger == nil || t.Trigger.Event.Kind != EventLTB || t.Trigger.Event.CardID == uuid.Nil {
			return false
		}
		a.reads[t.Trigger.Event.CardID] = true
		a.ownReads = true
	case FootprintScheduleForObject:
		// It adds a delayed trigger and touches nothing else.
	case FootprintDraw:
		switch {
		case s.AmountFromItem:
			s.N = t.Params.Amount
		case s.AmountFromSourcePower:
			var ok bool
			if s.N, ok = g.footprintSourcePowerLocked(a, t); !ok {
				return false
			}
		}
		a.cards[you] = true
		a.draws[you] += s.N
		a.emit(EventDrawCard)
	case FootprintDrawEachPlayer:
		if !g.addDrawEachPlayerLocked(a, s.N) {
			return false
		}
	case FootprintDrawStepPlayerDraws, FootprintLeaverControllerDraws, FootprintCasterDraws, FootprintDamagerControllerDraws:
		// The player whose draw step it is, who controlled the permanent
		// as it left, who cast the spell, or whose creatures dealt the
		// damage, from the triggering event. No
		// such event, an exit with no controller stamp, or a player who
		// has left the game: refused.
		if t.Trigger == nil {
			return false
		}
		var who uuid.UUID
		switch {
		case s.Kind == FootprintDrawStepPlayerDraws && (t.Trigger.Event.Kind == EventBeginDrawStep || t.Trigger.Event.Kind == EventBeginUpkeep):
			who = t.Trigger.Event.Actor
		case s.Kind == FootprintLeaverControllerDraws:
			who, _ = t.Trigger.Event.LeftUnderControlOf()
		case s.Kind == FootprintCasterDraws && (t.Trigger.Event.Kind == EventCast || t.Trigger.Event.Kind == EventZoneMove && t.Trigger.Event.Played):
			who = t.Trigger.Event.Actor
		case s.Kind == FootprintDamagerControllerDraws && t.Trigger.Event.Kind == EventDealDamage:
			who = t.Trigger.Event.Actor
		}
		drawer := g.playerByIDLocked(who)
		if who == uuid.Nil || drawer == nil || drawer.Eliminated {
			return false
		}
		a.cards[drawer.ID] = true
		a.draws[drawer.ID] += s.N
		a.emit(EventDrawCard)
	case FootprintUpkeepPlayerLosesLife, FootprintBlockedDefenderLosesLife:
		// The player whose upkeep it is, or the defending player of the
		// attacker that became blocked (#8693), from the triggering event.
		// Another event, or a player who has left the game: refused.
		want := EventBeginUpkeep
		if s.Kind == FootprintBlockedDefenderLosesLife {
			want = EventBecomesBlocked
		}
		if s.N <= 0 || t.Trigger == nil || t.Trigger.Event.Kind != want {
			return false
		}
		loser := g.playerByIDLocked(t.Trigger.Event.Actor)
		if loser == nil || loser.Eliminated {
			return false
		}
		a.life[loser.ID] |= lifeDown
		a.lifeLoss[loser.ID] += s.N
		a.emit(EventChangeLife)
	case FootprintLeaverControllerLosesLife:
		// The loser is fixed by the triggering exit before the batch
		// exists, as FootprintLeaverControllerDraws's drawer is; the loss
		// is then FootprintLoseLifeEachOpponent's, for one player.
		if t.Trigger == nil || t.Trigger.Event.Kind != EventLTB {
			return false
		}
		who, stamped := t.Trigger.Event.LeftUnderControlOf()
		loser := g.playerByIDLocked(who)
		if !stamped || who == uuid.Nil || loser == nil || loser.Eliminated {
			return false
		}
		a.life[who] |= lifeDown
		a.lifeLoss[who] += s.N
		a.emit(EventChangeLife)
	case FootprintLeaverOpponentsDraw, FootprintLeaverOpponentsGainLife:
		if !g.addLeaverOpponentsStepLocked(a, t, s) {
			return false
		}
	case FootprintDamageSubjectController:
		if !g.addSubjectControllerDamageLocked(a, t, s) {
			return false
		}
	case FootprintDamagedPlayerMills:
		// FootprintDamagedPlayerDiscards' player: no damage event, a
		// target that isn't a player, or one who has left: refused.
		if s.N <= 0 || t.Trigger == nil || t.Trigger.Event.Kind != EventDealDamage {
			return false
		}
		victim := g.playerByIDLocked(t.Trigger.Event.Target)
		if victim == nil || victim.Eliminated {
			return false
		}
		a.cards[victim.ID] = true
		a.beyondDraw[victim.ID] = true
		a.graveyardFeed = true
		a.emit(EventMill, EventZoneMove)
	case FootprintTargetPlayerMills:
		// FootprintDamagedPlayerMills for the first player target, as
		// FootprintTargetPlayerLosesLife finds it. None, or one who has
		// left the game: refused.
		if s.N <= 0 {
			return false
		}
		var target uuid.UUID
		for _, ref := range t.Targets {
			if ref.Kind == TargetPlayer {
				target = ref.ID
				break
			}
		}
		if p := g.playerByIDLocked(target); p == nil || p.Eliminated {
			return false
		}
		a.cards[target] = true
		a.beyondDraw[target] = true
		a.graveyardFeed = true
		a.emit(EventMill, EventZoneMove)
	case FootprintNextSpellPromise:
		// Nothing to record: see the kind.
	case FootprintSacrificeAnyDrawAndLose:
		return g.addSacrificeAnyDrawAndLoseLocked(a, t)
	case FootprintUntapUpToLands:
		return g.addUntapUpToLandsLocked(a, t)
	case FootprintTapSubtypePumpAndHitAttacked:
		return g.addTapSubtypePumpAndHitLocked(a, t, s)
	case FootprintOpponentsSacrificeNontokenOrLose:
		return g.addOpponentsSacrificeNontokenOrLoseLocked(a, t, s)
	case FootprintReturnTargetByExperience:
		return g.addReturnTargetByExperienceStepLocked(a, you, targets)
	case FootprintDamagedPlayerExilesTop:
		// FootprintDamagedPlayerMills' player, and the face-down exile of
		// FootprintExileBottomEachOpponent (#8545).
		if t.Trigger == nil || t.Trigger.Event.Kind != EventDealDamage {
			return false
		}
		victim := g.playerByIDLocked(t.Trigger.Event.Target)
		if victim == nil || victim.Eliminated {
			return false
		}
		a.cards[victim.ID] = true
		a.beyondDraw[victim.ID] = true
		a.emitLibraryExile()
	case FootprintMill:
		a.cards[you] = true
		a.beyondDraw[you] = true
		a.graveyardFeed = true
		a.emit(EventMill, EventZoneMove)
	case FootprintDigToHand, FootprintDigRevealToHand, FootprintMaySearchToHand, FootprintExileTopEachPlayer, FootprintMayDrawDiscardUnlessEntered, FootprintMillMayTakeToHand:
		return g.addLibraryRowStepLocked(a, t, s)
	case FootprintMaySearchBasicLandTapped:
		return g.addSearchBasicLandTappedLocked(a, t)
	case FootprintImpulseExile:
		// The cards leave the library face up for exile, as a mill's go
		// to the graveyard (#8129).
		a.cards[you] = true
		a.beyondDraw[you] = true
		a.emitLibraryExile()
	case FootprintExileBottomEachOpponent:
		// Each opponent still in the game: the bottom card of their
		// library goes to exile face down (#8461), as an impulse exile's
		// top card does (#8129).
		for _, p := range g.Seats {
			if p == nil || p.Eliminated || p.ID == you {
				continue
			}
			a.cards[p.ID] = true
			a.beyondDraw[p.ID] = true
		}
		a.emitLibraryExile()
	case FootprintMillEachOpponent:
		// Every opponent still in the game, as the item resolves it
		// (EachPlayerInTurn skips one who has left): each library and
		// graveyard is touched beyond a draw, as the controller's is by
		// FootprintMill. A milled card is public, so footprintReveals
		// counts the step.
		for _, p := range g.Seats {
			if p == nil || p.Eliminated || p.ID == you {
				continue
			}
			a.cards[p.ID] = true
			a.beyondDraw[p.ID] = true
		}
		// The milled cards go to their owners' graveyards from the
		// library, so a graveyard watch (#8156) keeps asking.
		a.graveyardFeed = true
		a.emit(EventMill, EventZoneMove)
	case FootprintScry:
		a.cards[you] = true
		a.beyondDraw[you] = true
		a.emit(EventScry)
	case FootprintSurveil:
		a.cards[you] = true
		a.beyondDraw[you] = true
		a.graveyardFeed = true
		// The graveyard leg emits an EventZoneMove per card
		// (ResolveSurveil): a "card put into your graveyard from your
		// library" watcher sees it. It is not a mill (CR 701.25a), so
		// no EventMill since #2809; the conformance test (#3013) holds
		// the declaration to what the step really emits.
		a.emit(EventSurveil, EventZoneMove)
	case FootprintEnergy, FootprintPlayerCounter:
		if s.Kind == FootprintEnergy || s.Counter == CounterEnergy {
			a.energyChanged[you] = true
		}
		a.emit(EventPlayerCounterPlaced)
	case FootprintPayEnergy:
		if s.N <= 0 {
			return false
		}
		a.energyOf[you] = true
		a.energyChanged[you] = true
		// The payment emits the counters' removal (payEnergyLocked).
		a.emit(EventPlayerCounterPlaced)
		for _, p := range s.Paid {
			if p.Kind == FootprintPayEnergy || !g.addFootprintStepLocked(a, t, p, targets) {
				return false
			}
		}
	case FootprintCreateToken, FootprintInvestigate:
		if s.AmountFromDefendersYouControl {
			// CmdrB17DefendersControlled's read: every permanent the
			// controller controls with defender, through the layers. A
			// noncreature one is read too, since a type change could
			// make it count. The set itself is read.
			if s.Kind != FootprintCreateToken {
				return false
			}
			for i := range g.Battlefield.Cards {
				c := &g.Battlefield.Cards[i]
				if c.Controller == you && HasKeyword(c, "defender") {
					a.reads[c.InstanceID] = true
				}
			}
			a.traitReads = true
			a.defenderCountReads = true
		}
		if s.AmountFromNontokenDeaths {
			a.deathCountReads = true
			if g.TurnTally.NontokenCreaturesDied <= 0 {
				// Nothing yet, and an item that could change that
				// conflicts with the read.
				break
			}
		}
		selfDies, graveyardCDA, ok := tokenTemplateInert(s.TokenKey, s.TokenManual)
		if !ok {
			return false
		}
		a.graveyardCDA = a.graveyardCDA || graveyardCDA
		for _, k := range tokenKeywordWatches(s.TokenKey, s.TokenKeywords) {
			a.tokenWatches[k] = true
		}
		for _, k := range selfDies {
			a.tokenWatches[k] = true
		}
		// A token enters under the control of the player who created
		// it (CR 111.2), the item's controller, or the attacking player
		// for a step that declares TokenForAttacker (#8537).
		creator := you
		if s.TokenAttacking || s.TokenForAttacker {
			// From an attack at a player still in the game only: the
			// tokens attack that player (CR 506.3c).
			if t.Trigger == nil || t.Trigger.Event.Kind != EventAttack {
				return false
			}
			if p := g.playerByIDLocked(t.Trigger.Event.Target); p == nil || p.Eliminated {
				return false
			}
			if s.TokenForAttacker {
				p := g.playerByIDLocked(t.Trigger.Event.Actor)
				if p == nil || p.Eliminated {
					return false
				}
				creator = p.ID
			}
		}
		if s.TokenAttackingEachOpponent {
			// Each opponent still in the game, read now: none, or a step
			// that also says another way to attack, is refused.
			if s.TokenAttacking || s.TokenForAttacker || s.TokenAttackPick {
				return false
			}
			opponents := 0
			for _, p := range g.Seats {
				if p != nil && !p.Eliminated && g.IsOpponent(you, p.ID) {
					a.playerReads[p.ID] = true
					opponents++
				}
			}
			if opponents == 0 {
				return false
			}
		}
		if s.TokenAttackPick {
			// What they attack is chosen as the item resolves (#10099), as
			// for FootprintCreateTokenCopyOfTarget (#9067): another item
			// that could add a thing to attack, or show the creator
			// something first, keeps the batch asking.
			if s.TokenAttacking || s.TokenForAttacker {
				return false
			}
			a.attackPick = true
			for _, ref := range g.AttackTargetsForEffect(you) {
				if ref.Kind != AttackTargetPlayer {
					a.reads[ref.ID] = true
				}
			}
		}
		creators, ok := g.tokenCreatorsLocked(a, s, creator)
		if !ok {
			return false
		}
		for _, creator := range creators {
			a.entries = append(a.entries, footprintEntry{controller: creator, nonland: s.TokenNonland, typeLine: s.TokenTypeLine, changeling: s.TokenChangeling, name: s.TokenName,
				token: true, power: s.TokenPower, powerKnown: s.TokenPowerKnown, untapped: s.TokenUntapped, tapped: s.TokenTapped, attacking: s.TokenAttacking || s.TokenAttackPick || s.TokenAttackingEachOpponent, noManaCost: s.TokenNoManaCost,
				keywordsKnown: !s.TokenManual, keywords: s.TokenKeywords, manaValue: s.TokenManaValue, manaValueKnown: s.TokenManaValueKnown, count: tokenStepCount(s)})
		}
		a.tokenStep = true
		a.emit(EventTokenCreated, EventETB, EventZoneMove)
		a.tokenStep = false
		if s.Kind == FootprintInvestigate {
			a.emit(EventInvestigate)
		}
		if (s.TokenPlusOneCounters != 0 || s.TokenCountersFromSpellMV) && (s.Kind != FootprintCreateToken || !g.addTokenCountersLocked(a, t, s)) {
			return false
		}
	case FootprintTransformSourceAtCounters:
		if !g.addTransformAtCountersLocked(a, t, s) {
			return false
		}
	case FootprintRemoveTimeCounterFromSource:
		c, ok := g.LookupCardForEffect(t.SourceCardID)
		if z := g.findCardZoneLocked(t.SourceCardID); ok && z != nil && z.Kind == ZoneBattlefield {
			if !g.addVanishingTickLocked(a, t, c) {
				return false
			}
			break
		}
		if z := g.findCardZoneLocked(t.SourceCardID); !ok || z == nil || z.Kind != ZoneExile || !CardIsSuspended(c) || c.Counters[CounterTime] < 2 {
			return false
		}
		a.reads[t.SourceCardID] = true
		a.writes[t.SourceCardID] = true
		a.countersOn[t.SourceCardID] = true
		a.emit(EventCounterPlaced)
	case FootprintRemoveCounterFromSource:
		if s.N <= 0 || (!inertCounterKind(s.Counter) && s.Counter != CounterMinusOne && s.Counter != CounterPlusOne) {
			return false
		}
		if s.Counter == CounterPlusOne && !g.plusCountersTakenSpareLocked(t.SourceCardID, s.N) {
			return false
		}
		a.reads[t.SourceCardID] = true
		a.countersOn[t.SourceCardID] = true
		if z := g.findCardZoneLocked(t.SourceCardID); z != nil && z.Kind == ZoneBattlefield {
			a.writes[t.SourceCardID] = true
			if a.takenCounters == nil {
				a.takenCounters = map[string]int{}
			}
			a.takenCounters[s.Counter] += s.N
		}
		a.emit(EventCounterPlaced)
	case FootprintCopyTriggeringSpell:
		if !g.addCopyTriggeringSpellLocked(a, t, s) {
			return false
		}
	case FootprintCreateTokenCopyOfSource:
		if !g.addTokenCopyOfLocked(a, t, t.SourceCardID, false) {
			return false
		}
	case FootprintCreateTokenCopyOfSubject:
		if t.Trigger == nil || t.Trigger.Event.Kind != EventETB || t.Trigger.Object == nil {
			return false
		}
		subject := t.Trigger.Object
		a.reads[subject.ID] = true
		c, ok := g.LookupCardForEffect(subject.ID)
		if !ok || c.ObjectEpoch != subject.Epoch || c.Controller != you {
			return false
		}
		if z := g.findCardZoneLocked(subject.ID); z == nil || z.Kind != ZoneBattlefield {
			return false
		}
		if src, ok := g.TokenCopySourceForEffect(subject.ID); !ok || src.IsCreature() && src.Toughness <= 0 {
			return false
		}
		if !g.addTokenCopyOfLocked(a, t, subject.ID, false) {
			return false
		}
	case FootprintCreateTokenCopyOfEntered:
		return g.addTokenCopyOfEnteredLocked(a, t, s)
	case FootprintCreateTokenCopyOfTarget:
		if s.TokenAttackingThatPlayer {
			// From an attack at a player still in the game only (#10406).
			if s.TokenAttacking || s.Subtype != "" || t.Trigger == nil || t.Trigger.Event.Kind != EventAttack {
				return false
			}
			if p := g.playerByIDLocked(t.Trigger.Event.Target); p == nil || p.Eliminated {
				return false
			}
		}
		if len(targets) == 0 {
			break
		}
		a.reads[targets[0]] = true
		if z := g.findCardZoneLocked(targets[0]); z == nil || z.Kind != ZoneBattlefield {
			break
		}
		// A creature copy with toughness 0 or less dies as it enters (CR
		// 704.5f); a noncreature one has no toughness to read (a Blood
		// token Hazel of the Rootbloom copies, #9883).
		if src, ok := g.TokenCopySourceForEffect(targets[0]); !ok || src.IsCreature() && src.Toughness <= 0 {
			return false
		}
		copies := 1
		if s.Subtype != "" {
			// "Two if it's a Squirrel" reads the target's subtypes as the
			// item resolves, as printed or as the source's text names it
			// (CR 612.2, #9883). An attacking copy has no such row.
			if s.TokenAttacking {
				return false
			}
			a.charReads = true
			word := g.TextReaderForEffect(t).TextSubtype(s.Subtype)
			if c := findBattlefieldCard(g, targets[0]); c != nil && (c.HasSubtype(s.Subtype) || c.HasSubtype(word)) {
				copies = 2
			}
		}
		for i := 0; i < copies; i++ {
			if !g.addTokenCopyOfLocked(a, t, targets[0], s.TokenAttacking || s.TokenAttackingThatPlayer) {
				return false
			}
		}
		if !s.TokenAttacking {
			// Octomancer's copy enters under the controller, untapped and
			// attacking nothing (#8498).
			break
		}
		// What it attacks is chosen as it resolves (#9067), and with one
		// thing to attack another item could still add a second.
		a.attackPick = true
		for _, ref := range g.AttackTargetsForEffect(you) {
			if ref.Kind != AttackTargetPlayer {
				a.reads[ref.ID] = true
			}
		}
	case FootprintCreateOneOfTokens:
		// Every option, as if each were made: the union of what any
		// answer can do. An option that is not a plain token step
		// leaves the item undescribed.
		if len(s.Options) == 0 {
			return false
		}
		for _, o := range s.Options {
			if o.Kind != FootprintCreateToken || o.N != 1 || len(o.Options) > 0 {
				return false
			}
			if !g.addFootprintStepLocked(a, t, o, targets) {
				return false
			}
		}
	case FootprintMonarch:
		a.monarch = true
		a.emit(EventMonarchChanged)
	case FootprintAddMana:
		// Only the controller's pool, which keeps the mana until the step
		// ends (CR 106.4): no described step reads or spends a pool, and
		// a "whenever mana is added" watcher is the reactor rule's (#8463).
		if s.N <= 0 || g.effectManaReplacedLocked(you, t.SourceCardID) {
			return false
		}
		if s.PerAttacker && !g.addAttackerSetReadLocked(a, t, false) {
			return false
		}
		a.manaPools[you] = true
		a.manaPick = a.manaPick || s.ManaPick
		a.emit(EventManaAdded)
	case FootprintHeadChef:
		a.monarch = true
		a.emit(EventHeadChefChanged)
	case FootprintCondition:
		// Increment's compares its own source with its own amount, which
		// interchangeableItems compares, and a count of the row's own
		// resolutions reads nothing of the event (#8534); any other may
		// read the event.
		a.ownReads = a.ownReads || (s.Cond != FootprintCondSourceSize && s.Cond != FootprintCondOwnResolutions && s.Cond != FootprintCondOwnResolutionsAtMost && s.Cond != FootprintCondOnceEachTurn)
		return g.addConditionReadLocked(a, t, s)
	case FootprintKeywordOnSubject:
		// The object that entered, from the triggering event. No entry,
		// or one with no object snapshot: refused. Nothing for an object
		// that left, or left and came back as a new one (CR 400.7).
		if t.Trigger != nil && t.Trigger.Event.Kind == EventAttack {
			// The declared attacker the event names (Frontier
			// Warmonger's "those creatures gain menace", #8579): a
			// write of it while it is on the battlefield, and the item
			// reads its own event (two name different attackers).
			id := t.Trigger.Event.CardID
			if id == uuid.Nil {
				return false
			}
			a.reads[id] = true
			a.ownReads = true
			if z := g.findCardZoneLocked(id); z != nil && z.Kind == ZoneBattlefield {
				// Combat-only keywords alone (#8693): a keyword grant of
				// the one attacker, read as #8089's team grants are, so a
				// pump or a +1/+1 counter of it commutes with it.
				if combatOnlyKeywords(s.Keywords) {
					if a.keyworded == nil {
						a.keyworded = map[uuid.UUID]bool{}
					}
					a.keyworded[id] = true
					a.keywordOne = true
				} else {
					a.writes[id] = true
				}
			}
			break
		}
		if t.Trigger == nil || t.Trigger.Event.Kind != EventETB || t.Trigger.Object == nil {
			return false
		}
		subject := t.Trigger.Object
		a.reads[subject.ID] = true
		a.ownReads = true
		if c, ok := g.LookupCardForEffect(subject.ID); ok && c.ObjectEpoch == subject.Epoch {
			if z := g.findCardZoneLocked(subject.ID); z != nil && z.Kind == ZoneBattlefield {
				a.writes[subject.ID] = true
			}
		}
	case FootprintUntapSubject:
		// FootprintKeywordOnSubject's object, refused the same way; the
		// untap is FootprintUntapSource's.
		if t.Trigger == nil || t.Trigger.Event.Kind != EventETB || t.Trigger.Object == nil {
			return false
		}
		subject := t.Trigger.Object
		a.reads[subject.ID] = true
		a.ownReads = true
		if c, ok := g.LookupCardForEffect(subject.ID); ok && c.ObjectEpoch == subject.Epoch {
			if z := g.findCardZoneLocked(subject.ID); z != nil && z.Kind == ZoneBattlefield {
				a.writes[subject.ID] = true
			}
		}
		a.emit(EventUntapCard)
	case FootprintCounterOnSubject:
		// FootprintKeywordOnSubject's object, refused the same way; the
		// counters are FootprintCounterOnSource's. A counters-on-self
		// watcher on the subject sees them, so the subject is in
		// countersOn whether or not it is still there.
		if s.N <= 0 || s.Counter == "" || t.Trigger == nil || t.Trigger.Object == nil {
			return false
		}
		switch t.Trigger.Event.Kind {
		case EventETB:
		case EventTurnedFaceUp:
			a.traitReads = true
			a.boardReads = a.boardReads || g.boardChangesTypesLocked()
		default:
			return false
		}
		subject := t.Trigger.Object
		a.reads[subject.ID] = true
		a.ownReads = true
		a.countersOn[subject.ID] = true
		if c, ok := g.LookupCardForEffect(subject.ID); ok && c.ObjectEpoch == subject.Epoch {
			if z := g.findCardZoneLocked(subject.ID); z != nil && z.Kind == ZoneBattlefield {
				a.writes[subject.ID] = true
			}
		}
		a.emit(EventCounterPlaced)
	case FootprintPumpObject:
		// resolveExaltedLocked: nothing for an attacker that left, or
		// left and came back as a new object (CR 400.7); otherwise a
		// layer-7c record pinned to it. The source names the record.
		o := t.Params.Object
		if o.ID == uuid.Nil {
			return false
		}
		a.reads[t.SourceCardID] = true
		a.reads[o.ID] = true
		if c, ok := g.LookupCardForEffect(o.ID); ok && c.ObjectEpoch == o.Epoch {
			if z := g.findCardZoneLocked(o.ID); z != nil && z.Kind == ZoneBattlefield {
				a.pumped[o.ID] = true
			}
		}
	case FootprintMayPayMana:
		return g.addMayPayManaLocked(a, t, s)
	case FootprintPumpOtherAttackers:
		return g.addPumpOtherAttackersLocked(a, t)
	case FootprintPumpEachCreature:
		return g.addPumpEachCreatureLocked(a, t, s)
	case FootprintSubjectDamagesTarget:
		return g.addSubjectDamagesTargetLocked(a, t)
	case FootprintCounterOnDamager, FootprintDamageOtherOpponents, FootprintDamagedPlayerLosesHalfLife,
		FootprintGainControlOfDamagedPlayersArtifacts, FootprintRemoveCounterFromDamagedPlayersExile:
		return g.addCombatHitStepLocked(a, t, s)
	case FootprintCounterOnEachPermanentOfSubtypes:
		return g.addCounterOnEachPermanentOfSubtypesLocked(a, t, s)
	case FootprintCountersOnSourceThenUntap:
		return g.addCountersOnSourceThenUntapLocked(a, t, s)
	case FootprintTokenSizedByDamage, FootprintManifestThatPlayersTop, FootprintExileGraveyardCardByType, FootprintMayPutGraveyardTargetUnderYou:
		return g.addDamageRewardStepLocked(a, t, s, targets)
	case FootprintIncreaseSpeed:
		return g.addIncreaseSpeedLocked(a, you)
	case FootprintAttackingOpponentDraws, FootprintAttackingOpponentGainsLife, FootprintAttackingOpponentUntapsNonland:
		return g.addAttackingOpponentStepLocked(a, t, s)
	case FootprintSwitchTargetsPT, FootprintBasePTTargets:
		return g.addTargetPTLocked(a, s, targets)
	case FootprintExileDeadCard:
		return g.addExileDeadCardLocked(a, t)
	case FootprintAddPhases:
		return addPhasesStep(a, s)
	case FootprintPumpSource, FootprintDoubleSourcePower:
		// resolveProwess: nothing for a source that left, or left and
		// came back as a new object (CR 400.7); otherwise a layer-7c
		// record pinned to it. Registering a record emits no event.
		a.reads[t.SourceCardID] = true
		if z := g.findCardZoneLocked(t.SourceCardID); z != nil && z.Kind == ZoneBattlefield {
			a.pumped[t.SourceCardID] = true
			if s.Kind == FootprintDoubleSourcePower {
				// The amount is the source's power through the layers
				// as the item resolves: another item that writes the
				// source, or changes what a static reading it sees,
				// changes it (#7836).
				a.charReads = true
			}
		}
	default:
		return false
	}
	return true
}

// footprintDamageSourceLocked is the read a damage step makes of its
// source, the item's source card, or false when the check cannot say
// what that damage does. It asks the damage tail the step will build
// (effectDamageTailLocked, as dealDamageToPlayerLocked does), so the two
// cannot disagree about the source's traits: the permanent's while it is
// on the battlefield, its last-known record once it has left (CR 608.2h),
// and none once the card has moved on and no record matches. The last
// two are the aristocrats case: Syr Konrad dies in the wipe whose deaths
// he triggers on, and as a commander goes on to the command zone. A
// departed source's traits cannot change, but another item that moves
// the card again (back to the battlefield) changes which object deals the
// damage, so the source is a read either way. Damage that does more than
// cost life — infect, wither, toxic — is not on the list. Lifelink's gain
// (CR 702.15b) is, declared by footprintLifelinkLocked (#8726).
//
// Caller must hold g.mu.
func (g *Game) footprintDamageSourceLocked(a *triggerAccess, source uuid.UUID) bool {
	tail := g.effectDamageTailLocked(damageTailPlayer, source, nil)
	if tail.result != (DamageResultSource{}) {
		return false
	}
	a.reads[source] = true
	a.dealsDamageFrom(source)
	a.traitReads = true
	g.footprintLifelinkLocked(a, tail.lifelinkTo)
	return true
}

// footprintLifelinkLocked declares the life a lifelink source's damage
// gains its controller (CR 702.15b): a gain of an amount the check does not
// know, since prevention can make it less than the step's N. A watcher of
// that gain is the reactor rule's, as for any FootprintGainLife step
// (Sanguinary Priest beside Ajani's Pridemate still asks, #8726).
//
// Caller must hold g.mu.
func (g *Game) footprintLifelinkLocked(a *triggerAccess, to uuid.UUID) {
	if to == uuid.Nil {
		return
	}
	a.life[to] |= lifeUp
	if a.gains == nil {
		a.gains = map[uuid.UUID][]int{}
	}
	a.gains[to] = append(a.gains[to], -1)
	a.emit(EventChangeLife)
}

// footprintDamagePermanentSourceLocked is footprintDamageSourceLocked
// for damage to a permanent (#8487): the source's traits as the damage
// tail to a permanent reads them. Deathtouch only destroys, which the
// step declares; lifelink gains life, declared as footprintLifelinkLocked
// declares it; infect or wither puts -1/-1 counters, which the step does
// not declare, so those are refused.
//
// Caller must hold g.mu.
func (g *Game) footprintDamagePermanentSourceLocked(a *triggerAccess, source uuid.UUID) (deathtouch, ok bool) {
	tail := g.effectDamageTailLocked(damageTailPermanent, source, nil)
	if tail.result.Infect || tail.result.Wither {
		return false, false
	}
	a.reads[source] = true
	a.dealsDamageFrom(source)
	a.traitReads = true
	g.footprintLifelinkLocked(a, tail.lifelinkTo)
	return tail.deathtouch, true
}

// footprintDamageMayKillLocked reports whether n damage to the permanent
// id can destroy it as state-based actions follow (CR 704.5g, CR
// 704.5h): from a deathtouch source, or n with the damage already marked
// reaching its toughness through the layers. A toughness the engine
// doesn't know counts as lethal. The step that asks reads the
// permanent's characteristics (charReads), so another item that changes
// its toughness, or a static that reads it, ties with that step: the
// answer holds in every order of the batch (#8487).
//
// Caller must hold g.mu.
func (g *Game) footprintDamageMayKillLocked(id uuid.UUID, n int, deathtouch bool) bool {
	c := findBattlefieldCard(g, id)
	if c == nil {
		return false
	}
	if deathtouch || !c.ToughnessIsKnown() {
		return true
	}
	return c.DamageMarked+n >= c.CurrentToughness()
}

// footprintDestroyableLocked reports a permanent whose destruction is
// only a move to its owner's graveyard: no regeneration shield, which
// would tap it and remove it from combat instead (CR 701.19a), and no
// Aura on it with umbra armor, own or granted, which would destroy the
// Aura instead (CR 702.89a, UmbraArmorAurasForEffect). Every described
// step that destroys asks it, so the reactor rule reads past umbra armor
// for a batch that is read step by step (#9896: Snake Umbra beside a
// token copy and its Thopter).
//
// Caller must hold g.mu.
func (g *Game) footprintDestroyableLocked(id uuid.UUID) bool {
	c := findBattlefieldCard(g, id)
	return c == nil || (c.RegenerationShields == 0 && g.UmbraArmorAurasForEffect(id) == 0)
}

// effectManaReplacedLocked reports a replacement on the board that would
// apply to mana an effect of source adds to player's pool (CR 106.12b,
// replaceProducedManaLocked with fromTap false). The add-mana step
// describes the mana as printed; a replacement may read the board as it
// applies, which the step does not declare, so the step is refused
// while one applies (#8463). Mana Reflection, Damping Sphere and the
// like apply only to tapping for mana and stay out of it.
func (g *Game) effectManaReplacedLocked(player, source uuid.UUID) bool {
	return g.effectManaOfReplacedLocked(player, source, "G")
}

// effectManaOfReplacedLocked is effectManaReplacedLocked for one mana of the
// given colour, or "C" for colorless.
//
// Caller must hold g.mu.
func (g *Game) effectManaOfReplacedLocked(player, source uuid.UUID, color string) bool {
	ev := &ReplacementEvent{
		Kind: RepEventProduceMana, Actor: player, Source: source,
		ManaPlayer: player, ManaSource: source, ManaColors: []string{color},
		// Only gathered, never applied; set as the real window sets it.
		mustSettleNow: true,
	}
	return len(g.gatherActiveReplacementsReadOnlyLocked(ev)) > 0
}

// FootprintDeclaration is what the independence check makes of one
// FootprintStep resolved against an item and the board: the objects it
// reads and writes, the players whose life it moves up or down, whose
// library, hand or graveyard it touches, whether it makes its controller
// the monarch, and the event kinds it causes. It exists for the
// conformance test (cards/effects/footprint_conformance_test.go), which
// resolves each primitive and checks that it changes and emits nothing
// outside this.
type FootprintDeclaration struct {
	Reads, Writes    map[uuid.UUID]bool
	LifeUp, LifeDown map[uuid.UUID]bool
	Cards            map[uuid.UUID]bool
	Monarch          bool
	Emits            map[EventKind]bool
	// Entries are the permanents the step puts onto the battlefield, as
	// far as it says: the player each enters under, and whether it is
	// known not to be a land.
	Entries []FootprintEntryDeclaration
	// ManaPools are the players whose mana pool the step adds to (#8463).
	ManaPools map[uuid.UUID]bool
	// Speeds are the players whose speed the step increases (#8545).
	Speeds map[uuid.UUID]bool
}

// FootprintEntryDeclaration is one footprintEntry, for the conformance
// test.
type FootprintEntryDeclaration struct {
	Controller uuid.UUID
	Nonland    bool
}

// FootprintDeclarationForTest describes one step the way
// addFootprintStepLocked does for the check, with the item's card
// targets as its targets. False when the check refuses the step on this
// board.
//
// Caller must hold g.mu.
func (g *Game) FootprintDeclarationForTest(item *StackItem, s FootprintStep) (FootprintDeclaration, bool) {
	a := newTriggerAccess(item.Controller)
	var targets []uuid.UUID
	for _, ref := range item.Targets {
		if ref.Kind == TargetCard {
			a.reads[ref.ID] = true
			targets = append(targets, ref.ID)
		}
	}
	if !g.addFootprintStepLocked(&a, item, s, targets) {
		return FootprintDeclaration{}, false
	}
	for id := range a.pumped {
		a.writes[id] = true
	}
	a.foldKeyworded()
	for p := range a.buries {
		a.cards[p] = true
	}
	d := FootprintDeclaration{
		Reads: a.reads, Writes: a.writes, Cards: a.cards, Monarch: a.monarch, Emits: a.emits,
		LifeUp: map[uuid.UUID]bool{}, LifeDown: map[uuid.UUID]bool{}, ManaPools: a.manaPools,
		Speeds: a.speedWrites,
	}
	for _, e := range a.entries {
		d.Entries = append(d.Entries, FootprintEntryDeclaration{Controller: e.controller, Nonland: e.nonland})
	}
	for p, dir := range a.life {
		if dir&lifeUp != 0 {
			d.LifeUp[p] = true
		}
		if dir&lifeDown != 0 {
			d.LifeDown[p] = true
		}
	}
	return d, true
}

// tokenKeywordWatches is every event kind the keyword triggers a token
// made from the template would have watch: its own keywords and its
// catalog entry's printed ones, through the walk the harvester uses
// (keywordTriggersFor).
func tokenKeywordWatches(key string, keywords []string) []EventKind {
	probe := Card{TokenKey: key, Keywords: keywords}
	var out []EventKind
	for _, t := range keywordTriggersFor(&probe) {
		out = append(out, t.Watches...)
	}
	return out
}

// tokenTemplateInert reports whether a token made from tmpl brings
// nothing onto the battlefield that reads or changes the game: no
// triggered ability (its own "when this enters" would react to its own
// entry), no static, replacement or rules-bearing slot, and no printed
// text the engine leaves to the table.
//
// The one triggered ability it allows is the token's own "when this
// token dies" (TriggeredAbility.Dies on a row that watches only leaving
// the battlefield: the Pest's "you gain 1 life", Mitotic Slime's
// Oozes, #8409). Entering can't fire it, so the token is inert as it
// enters; it fires only if the token leaves, which an item after its
// maker could cause. Those rows' event kinds are returned, and the
// caller adds them to the item's tokenWatches, as it does a keyword
// trigger's (#3013): the batch then asks if another item makes a
// permanent leave. It also allows a row that watches nothing but attack
// declarations (tokenRowOnlyAttacks, #8657), which can't fire while the
// batch resolves.
//
// The one static it allows is the token's own characteristic-defining
// ability declared as StaticAbility.GraveyardCDA (Disa the Restless'
// Tarmogoyf, #8617): it affects no object but the token (CR 604.3a).
// graveyardCDA reports it, for the caller to record on the item.
func tokenTemplateInert(key string, manual bool) (selfDies []EventKind, graveyardCDA, ok bool) {
	if manual {
		return nil, false, false
	}
	d := catalogDef(key)
	if d == nil {
		return nil, false, true
	}
	if len(d.Static) > 0 && allGraveyardCDA(d.Static) {
		rest := *d
		rest.Static = nil
		d = &rest
		graveyardCDA = true
	}
	for i := range d.Triggered {
		if tokenRowOnlyAttacks(&d.Triggered[i]) {
			continue
		}
		if !tokenRowOnlyOwnDeath(&d.Triggered[i]) {
			return nil, false, false
		}
		selfDies = append(selfDies, d.Triggered[i].Watches...)
	}
	global, own := defBearsRules(d)
	return selfDies, graveyardCDA, !global && !own
}

// tokenRowOnlyAttacks reports a token row that watches attack
// declarations and nothing else, and is no state trigger: Gwaihir,
// Greatest of the Eagles' Bird's "Whenever this creature attacks"
// (#8657). EventAttack is emitted only as attackers are declared, a
// turn-based action, never while an item resolves, and a creature put
// onto the battlefield attacking was never declared (CR 508.3a, 508.4).
// So the row can't trigger while the batch resolves, and nothing it does
// later depends on the order. The one thing that triggers such a row
// without a declaration is The Vast Scrier's resolution
// (TriggerOwnAttackTriggersForEffect), an undescribed item that makes
// its batch ask anyway, and it puts a card from a hand, not a token.
func tokenRowOnlyAttacks(r *TriggeredAbility) bool {
	if len(r.Watches) == 0 || r.State != "" {
		return false
	}
	for _, k := range r.Watches {
		if k != EventAttack {
			return false
		}
	}
	return true
}

// allGraveyardCDA reports statics that are each their own object's
// characteristic-defining ability read off the graveyards
// (StaticAbility.GraveyardCDA, #8617).
func allGraveyardCDA(sts []StaticAbility) bool {
	for i := range sts {
		if !sts[i].GraveyardCDA {
			return false
		}
	}
	return true
}

// tokenRowOnlyOwnDeath reports a token row that fires only on its own
// object's death: effects.WhenThisDies's Dies mark on a row that watches
// leaving the battlefield and nothing else (WhenThisEntersOrDies, also
// marked, watches entering too) and is no state trigger.
func tokenRowOnlyOwnDeath(r *TriggeredAbility) bool {
	return r.Dies && len(r.Watches) == 1 && r.Watches[0] == EventLTB && r.State == ""
}

// objectInertLocked reports whether changing the object (its zone or
// its counters) changes nothing but the object itself: its text is the
// engine's, it has no static, replacement or rules-bearing slot, it is
// attached to nothing and nothing that bears rules is attached to it (a
// fixed pump of it, rulesAttachedToLocked, doesn't). A replacement that
// applies only to its own object's entry (EntryOnly, "enters with N
// +1/+1 counters") doesn't count on a permanent in play, for the reason
// reactorLocked sets it aside: the object has made that entry, and no
// described step puts it onto the battlefield again (#7836).
func (g *Game) objectInertLocked(id uuid.UUID) bool {
	return g.objectInertSkippingLocked(id, nil)
}

// plusCountersOnlyFootprint reports a footprint whose every step puts
// +1/+1 counters on permanents (plusCounterSteps) or counters on its
// controller (FootprintPlayerCounter, never poison): the only change it
// makes to an object is +1/+1 counters.
func plusCountersOnlyFootprint(steps []FootprintStep) bool {
	for _, s := range steps {
		switch {
		case plusCounterSteps[s.Kind] && s.Counter == CounterPlusOne && s.N > 0:
		case s.Kind == FootprintPlayerCounter && s.Counter != CounterPoison:
		default:
			return false
		}
	}
	return len(steps) > 0
}

// counterBlindLocked reports a permanent that objectInertLocked would call
// inert once its replacements that read only their source's controller
// (ReplacementEffect.ReadsOnlySourceController, #10099) are set aside:
// none of its rules can see a +1/+1 counter put on it. Its triggers are
// reactors, read apart (a counter being put is EventCounterPlaced).
//
// Caller must hold g.mu.
func (g *Game) counterBlindLocked(id uuid.UUID) bool {
	return g.objectInertSkippingLocked(id, func(r *ReplacementEffect) bool { return r.ReadsOnlySourceController })
}

// CounterBlindForTest reports counterBlindLocked for a test outside the
// package.
func (g *Game) CounterBlindForTest(id uuid.UUID) bool {
	var out bool
	g.WithWriteLock(func() { out = g.counterBlindLocked(id) })
	return out
}

// objectInertSkippingLocked is objectInertLocked with the replacements
// skip names set aside while the object is on the battlefield.
//
// Caller must hold g.mu.
func (g *Game) objectInertSkippingLocked(id uuid.UUID, skip func(*ReplacementEffect) bool) bool {
	return g.objectInertCoreLocked(id, skip, false)
}

// countersOnlyFootprint reports a footprint whose every step puts N > 0
// counters, of any kind, on permanents (plusCounterSteps).
func countersOnlyFootprint(steps []FootprintStep) bool {
	for _, s := range steps {
		if !plusCounterSteps[s.Kind] || s.N <= 0 {
			return false
		}
	}
	return len(steps) > 0
}

// counterWriteInertLocked reports a permanent that objectInertLocked would
// call inert for an item that only puts counters on it (countersOnly) but
// for two things such an item can't change (#10049):
//   - It is a noncreature attached to another (an Equipment or Aura).
//     objectInertLocked refuses an attached object because a zone change
//     would unattach it, which changes its host. A counter changes neither
//     its zone nor what it is attached to, and a noncreature's counters
//     change no power or toughness (Lost Jitte's charge counter beside
//     Sword of Fire and Ice).
//   - Its statics that switch only at a count of its own counters
//     (StaticAbility.AnthemWhileOwnCounter): adding counters leaves such a
//     static as it was unless the batch carries the count across, which
//     ownCounterThresholdCrossedLocked keeps asking for (Beastmaster
//     Ascension's quest counters far from seven).
//
// Whatever reads the counters (proliferate) still conflicts through the
// write.
//
// Caller must hold g.mu.
func (g *Game) counterWriteInertLocked(id uuid.UUID) bool {
	c, ok := g.LookupCardForEffect(id)
	if !ok || (c.AttachedTo.ID != uuid.Nil && c.IsCreature()) {
		return false
	}
	return g.objectInertCoreLocked(id, nil, true)
}

// objectInertCoreLocked is objectInertSkippingLocked, and with
// counterWrite it is read for an item that only puts counters on the
// object (counterWriteInertLocked): it doesn't refuse an object for being
// attached, and it sets aside the object's AnthemWhileOwnCounter statics.
//
// Caller must hold g.mu.
func (g *Game) objectInertCoreLocked(id uuid.UUID, skip func(*ReplacementEffect) bool, counterWrite bool) bool {
	c, ok := g.LookupCardForEffect(id)
	if !ok || Unimplemented(c) || (c.AttachedTo.ID != uuid.Nil && !counterWrite) {
		return false
	}
	if g.rulesAttachedToLocked(id) {
		return false
	}
	d := catalogDef(catalogAbilityKeyOf(&c))
	if d == nil {
		return true
	}
	if g.Battlefield != nil && g.Battlefield.Contains(id) && len(d.Replacements) > 0 && allEntryOnlyOr(d.Replacements, skip) {
		rest := *d
		rest.Replacements = nil
		d = &rest
	}
	if z := g.findCardZoneLocked(id); z != nil && z.Kind == ZoneGraveyard {
		d = graveyardFunctioningDef(d)
	}
	if counterWrite && len(d.Static) > 0 {
		d = withoutThresholdAnthems(d)
	}
	if len(d.Static) > 0 && allReachOnlyTheirSource(d.Static) {
		rest := *d
		rest.Static = nil
		d = &rest
	}
	global, own := defBearsRules(d)
	return !global && !own
}

// withoutThresholdAnthems is d without its AnthemWhileOwnCounter statics.
func withoutThresholdAnthems(d *CardDef) *CardDef {
	rest := *d
	rest.Static = nil
	for _, st := range d.Static {
		if st.AnthemWhileOwnCounter == "" || st.AnthemWhileOwnCounterAtLeast < 1 {
			rest.Static = append(rest.Static, st)
		}
	}
	return &rest
}

// graveyardFunctioningDef is d as it stands for a card in a graveyard: a
// static, triggered or replacement ability functions only from the
// battlefield unless it says otherwise (CR 113.6), so only the ones that
// declare the graveyard are kept (StaticZones, TriggerZones,
// ReplacementEffect.FromGraveyard). Moving such a card out of the graveyard
// (Eye of Nidhogg's "return it to its owner's hand", #10063) changes no
// rule the others resolve under. Every other field is kept as it is.
func graveyardFunctioningDef(d *CardDef) *CardDef {
	rest := *d
	rest.Static = nil
	for _, st := range d.Static {
		if StaticFunctionsFromZone(st, ZoneGraveyard) {
			rest.Static = append(rest.Static, st)
		}
	}
	rest.Triggered = nil
	for _, t := range d.Triggered {
		if TriggerWatchesFromZone(t, ZoneGraveyard) {
			rest.Triggered = append(rest.Triggered, t)
		}
	}
	rest.Replacements = nil
	for _, r := range d.Replacements {
		if r.FromGraveyard {
			rest.Replacements = append(rest.Replacements, r)
		}
	}
	return &rest
}

// pumpInertLocked reports an object a pump can't reach past: one
// objectInertLocked calls inert, or one whose only own-rules slot is
// trigger doublers that each read no power or toughness
// (TriggerDoubler.ReadsNoPowerToughness, #8671). A pump changes only
// power and toughness and emits no event, so such a doubler doubles the
// same triggers before it as after it. Every other change to the object
// still goes through objectInertLocked: once a destroy or a bounce takes
// the doubler away, it doubles nothing.
//
// Caller must hold g.mu.
func (g *Game) pumpInertLocked(id uuid.UUID) bool {
	if g.objectInertLocked(id) {
		return true
	}
	c, ok := g.LookupCardForEffect(id)
	if !ok || Unimplemented(c) || c.AttachedTo.ID != uuid.Nil || len(c.GrantedAbilities) > 0 {
		return false
	}
	if g.rulesAttachedToLocked(id) {
		return false
	}
	d := catalogDef(catalogAbilityKeyOf(&c))
	if d == nil || len(d.TriggerDoublers) == 0 {
		return false
	}
	for i := range d.TriggerDoublers {
		if !d.TriggerDoublers[i].ReadsNoPowerToughness {
			return false
		}
	}
	rest := *d
	rest.TriggerDoublers = nil
	if g.Battlefield != nil && g.Battlefield.Contains(id) && len(rest.Replacements) > 0 && allEntryOnly(rest.Replacements) {
		rest.Replacements = nil
	}
	if len(rest.Static) > 0 && allReachOnlyTheirSource(rest.Static) {
		rest.Static = nil
	}
	global, own := defBearsRules(&rest)
	return !global && !own
}

// allReachOnlyTheirSource reports statics that each only let their own
// source attack as though it didn't have defender
// (StaticAbility.OwnAttackPermission, #8493), or change only their own
// source, and only by whether it has a counter of one kind
// (StaticAbility.WhileOwnCounter, #8616).
func allReachOnlyTheirSource(sts []StaticAbility) bool {
	for i := range sts {
		if !sts[i].OwnAttackPermission && sts[i].WhileOwnCounter == "" {
			return false
		}
	}
	return true
}

// allEntryOnly reports replacements that each apply only to their own
// object's entry (ReplacementEffect.EntryOnly).
func allEntryOnly(rs []ReplacementEffect) bool {
	for i := range rs {
		if !rs[i].EntryOnly {
			return false
		}
	}
	return true
}

// allEntryOnlyOr is allEntryOnly that also lets through each replacement
// skip names (nil names none).
func allEntryOnlyOr(rs []ReplacementEffect, skip func(*ReplacementEffect) bool) bool {
	if skip == nil {
		return allEntryOnly(rs)
	}
	for i := range rs {
		if !skip(&rs[i]) && !allEntryOnly(rs[i:i+1]) {
			return false
		}
	}
	return true
}

// triggerOrderBoardOpaqueLocked reports a board the check cannot read
// at all: a permanent or emblem with a rules-bearing slot (a "damage
// can't be prevented", a player's shroud; "can't gain life" and a player's
// hexproof are ruleStaticConflictLocked's, #8440), a
// permanent whose text the engine leaves to the table, a state trigger
// (CR 603.8: it reads the game state itself), a player static other
// than a cast-timing, activation-timing or can't-attack statement
// (playerStaticReadable, #8023), or a continuing effect that is more
// than a fixed change to the characteristics of the objects it locked
// in (CR 611.2c). A scoped record made only of attack and block rules
// is read (combatDeclarationModKinds, #8000). A state trigger on the
// battlefield that declares what it reads (TriggeredAbility.StateWatch,
// #8153), and whose state doesn't hold now, is appended to watches
// instead, when watches is not nil, for stateWatchMadeTrueLocked to hold
// each item of the batch to.
//
// Caller must hold g.mu.
func (g *Game) triggerOrderBoardOpaqueLocked(watches *[]stateWatchRef) (card string, opaque bool) {
	zones := []*Zone{g.Battlefield}
	for _, p := range g.Seats {
		if p == nil {
			continue
		}
		for i := range p.Statics {
			if !playerStaticReadable(p.Statics[i]) {
				return g.opaqueRecordNameLocked(p.Statics[i].Source, "", p.Statics[i].Label), true
			}
		}
		zones = append(zones, p.Emblems)
	}
	for _, z := range zones {
		if z == nil {
			continue
		}
		for i := range z.Cards {
			c := &z.Cards[i]
			if Unimplemented(*c) {
				return whyCardName(*c), true
			}
			if d := catalogDef(catalogAbilityKeyOf(c)); d != nil {
				if global, _ := defBearsRules(readsPastRuleStatics(d, c, z)); global {
					return whyCardName(*c), true
				}
			}
			for _, t := range triggersOf(c) {
				if t.State == "" {
					continue
				}
				if w, ok := g.readableStateWatchLocked(t, c, z); ok {
					if watches != nil {
						*watches = append(*watches, w)
					}
					continue
				}
				return whyCardName(*c), true
			}
		}
	}
	for i := range g.ScopedEffects {
		se := &g.ScopedEffects[i]
		if plainPreventionRecord(se) {
			continue
		}
		if se.Scope != ScopeNone {
			if !allCombatDeclarationMods(se.Mods) {
				return g.opaqueRecordNameLocked(se.Source.ID, se.SourceName, se.Label), true
			}
			continue
		}
		if pinnedExileInsteadRecord(se) {
			continue
		}
		for _, m := range se.Mods {
			if !characteristicModKinds[m.Kind] {
				return g.opaqueRecordNameLocked(se.Source.ID, se.SourceName, se.Label), true
			}
		}
	}
	return "", false
}

// opaqueRecordNameLocked names the source of a player static or a
// continuing effect that makes the board opaque, for the prompt's
// sentence (#10406): the card, as whyCardName names it, when the check
// can find it; else the record's source name, or its label up to the
// first " — ". "" when it has none, and the sentence says "Something in
// play".
//
// Caller must hold g.mu.
func (g *Game) opaqueRecordNameLocked(source uuid.UUID, sourceName, label string) string {
	if source != uuid.Nil {
		if c, ok := g.LookupCardForEffect(source); ok && c.Name != "" {
			return whyCardName(c)
		}
	}
	if sourceName != "" {
		return sourceName
	}
	name, _, _ := strings.Cut(label, " — ")
	return strings.TrimSpace(name)
}

// wardTaxAccessLocked describes an item of a row with no footprint whose
// declared ManaTax is ward's (#8342, ADR 0018's fifty-ninth amendment):
// "counter that spell or ability unless its controller pays {N}", a fixed
// generic cost and nothing on a payment. TestDeclaredManaTaxesDoOnlyWhatTheyDeclare
// holds every such row to doing only that, paid and declined. The item
// writes the targeting spell or ability, spends the payer's mana, and on a
// decline counters it (CR 701.6a), which puts a spell into its owner's
// graveyard. A payer with a mana ability that costs more than a tap (a
// Treasure, Mana Confluence), one who has left the game, or a targeting
// item that is no longer on the stack keeps the item undescribed.
//
// Caller must hold g.mu.
func (g *Game) wardTaxAccessLocked(t *StackItem) (triggerAccess, bool) {
	tax, payer, ok := manaTaxOf(t)
	if !ok || !tax.Counters || tax.Mana == "" || tax.SourcePower || tax.Draws > 0 || tax.MayDraw {
		return triggerAccess{}, false
	}
	spell := t.Trigger.Event.StackItemID
	if p := g.playerByIDLocked(payer); p == nil || p.Eliminated || spell == uuid.Nil || g.StackMeta[spell] == nil {
		return triggerAccess{}, false
	}
	if g.payerManaCostsMoreThanTappingLocked(payer) {
		return triggerAccess{}, false
	}
	a := newTriggerAccess(t.Controller)
	a.writes[spell] = true
	a.manaOf = map[uuid.UUID]bool{payer: true}
	a.emit(manaPaymentEvents...)
	a.emit(EventCounterSpell, EventZoneMove)
	a.graveyardFeed = true
	g.markRulesLocked(&a)
	a.steps = []FootprintStep{{Kind: FootprintWardTax}}
	return a, true
}

// declinedTaxAccessLocked describes an item of a row with no footprint
// whose declared ManaTax is "that player may pay {N}; if they don't, you
// create a Treasure" (Smothering Tithe, #8736, ADR 0018's amendment of
// 2026-12-27). The payer is the player the triggering event names, and
// another player than the item's controller. The item spends the payer's
// mana (manaOf), so another item that spends it, adds to it, untaps or
// otherwise changes the payer's permanents, or puts one under them, asks
// (accessesConflictLocked); a payer the batch could take out of the game
// asks too. The Treasure is read as the registry's declared step
// (ManaTaxDecline), the most a decline does, so an item that reads it, or a
// permanent that reacts to it being made, asks as for any token maker. The
// payer's decision is the item's "you may", with the payer as its chooser:
// an item that shows them something hidden first asks (optionalOrderShows).
// TestDeclaredManaTaxesDoOnlyWhatTheyDeclare holds every such row to
// doing only that, paid and declined.
//
// A row whose decline is "you [may] draw N cards" and nothing else (Rhystic
// Study, Mystic Remora, #9881) is read the same way, its decline as the
// FootprintDraw step for the item's controller. Its draw reveals a card, so
// beside an item that shows anyone something hidden, or that decides
// anything, the batch still asks (optionalOrderShows): that covers the
// controller's own "you may draw" as well as the payer's decision. A draw
// the batch counts toward an empty library asks too, though the controller
// could decline it.
//
// Caller must hold g.mu.
func (g *Game) declinedTaxAccessLocked(t *StackItem, row TriggeredAbility) (triggerAccess, bool) {
	tax, payer, ok := manaTaxOf(t)
	if !ok || tax.Mana == "" || tax.SourcePower || tax.Counters {
		return triggerAccess{}, false
	}
	decline := row.ManaTaxDecline
	switch {
	case tax.Treasures > 0 && tax.Draws == 0 && !tax.MayDraw && len(decline) > 0:
	case tax.Draws > 0 && tax.Treasures == 0 && len(decline) == 0:
		decline = []FootprintStep{{Kind: FootprintDraw, N: tax.Draws}}
	default:
		return triggerAccess{}, false
	}
	if cost, err := ParseCost(tax.Mana); err != nil || !fixedManaOnly(cost) {
		return triggerAccess{}, false
	}
	if p := g.playerByIDLocked(payer); p == nil || p.Eliminated || payer == t.Controller {
		return triggerAccess{}, false
	}
	if len(g.paysLifeForColorsLocked(payer)) > 0 || g.payerManaCostsMoreThanTappingLocked(payer) {
		return triggerAccess{}, false
	}
	if g.Battlefield != nil {
		for i := range g.Battlefield.Cards {
			// A triggered mana ability (CR 605.1b) does what the check
			// doesn't read.
			if len(manaTriggersOf(&g.Battlefield.Cards[i])) > 0 {
				return triggerAccess{}, false
			}
		}
	}
	a := newTriggerAccess(t.Controller)
	a.manaOf = map[uuid.UUID]bool{payer: true}
	a.emit(manaPaymentEvents...)
	for _, s := range decline {
		if !g.addFootprintStepLocked(&a, t, s, nil) {
			return triggerAccess{}, false
		}
	}
	g.markRulesLocked(&a)
	a.steps = append([]FootprintStep{{Kind: FootprintPayerMayPayTax, ManaCost: tax.Mana}}, decline...)
	a.steps = append(a.steps, a.folded...)
	a.optional, a.chooser = true, payer
	return a, true
}

// writesObjectsOfLocked reports whether item a writes an object player p
// owns or controls, or one the check can't find.
//
// Caller must hold g.mu.
func (g *Game) writesObjectsOfLocked(a *triggerAccess, p uuid.UUID) bool {
	for id := range a.writes {
		c, ok := g.LookupCardForEffect(id)
		if !ok || c.Owner == p || c.Controller == p {
			return true
		}
	}
	return false
}

// inducedRow names one draw-watching row of one permanent whose triggers
// the check reads as items of the batch (#8152).
type inducedRow struct {
	source uuid.UUID
	key    string
}

// inducedDrawItemsLocked finds the "whenever a player draws a card" rows
// on the battlefield that the check can read as more items of the batch
// (#8152, ADR 0018's fifty-eighth amendment): a row that watches only
// EventDrawCard, has no "you may", no target and no intervening "if", and
// whose item, built for each player the batch makes draw, declares a
// footprint that draws nothing. Such a row triggers once per card drawn,
// and its items go on the stack above the batch items still waiting, so
// where they land depends on the order. Read as items of the batch, they
// are held to the same test as every other item: they must commute with
// all of them, and their life loss counts toward who could leave the game.
// A row that sees only its controller's draws (DrawWatch.YouDraw,
// trig161) is read for its controller's draws only.
// An item emits EventDrawCard without naming the drawer (drawers.unknown),
// or a row that can't be read, keeps the reactor rule's prompt.
//
// It returns the items, one per card drawn, their accesses, and the rows
// the reactor rule sets aside.
//
// Caller must hold g.mu.
func (g *Game) inducedDrawItemsLocked(accs []triggerAccess, drawers batchDraws) ([]*StackItem, []triggerAccess, map[inducedRow]bool) {
	if drawers.unknown || len(drawers.drawers) == 0 {
		return nil, nil, nil
	}
	count := map[uuid.UUID]int{}
	for i := range accs {
		for p, n := range accs[i].draws {
			count[p] += n
		}
	}
	var items []*StackItem
	var out []triggerAccess
	var rows map[inducedRow]bool
	for i := range g.Battlefield.Cards {
		c := &g.Battlefield.Cards[i]
		for _, t := range triggersOf(c) {
			if len(t.Watches) != 1 || t.Watches[0] != EventDrawCard || t.State != "" || t.OptionalPrompt != nil || t.Targets != nil ||
				t.TargetsFrom != nil || t.TargetsFromReadsBoard || t.Modes != nil || t.Build != nil || len(t.Footprint) == 0 {
				continue
			}
			plain := true
			for _, s := range t.Footprint {
				if s.Kind == FootprintCondition || s.Kind == FootprintMayPayMana || s.Kind == FootprintPayEnergy {
					plain = false
				}
			}
			ref := triggeredAbilityRefFor(t)
			if !plain || ref == nil {
				continue
			}
			var its []*StackItem
			var as []triggerAccess
			ok := true
			for _, p := range sortedIDs(drawers.drawers) {
				// A row that sees only its controller's draws
				// (DrawWatch.YouDraw, trig161) triggers on no other
				// player's: an opponent's On the Trail is no item of
				// Skullclamp's draw.
				if t.DrawWatch.YouDraw && p != c.Controller {
					continue
				}
				// The item the harvester would build (buildTriggerItemBodyLocked).
				item := NewTriggeredItem(c, t.Key)
				item.Body, item.Params.Ability = CatalogTriggeredBodyKey, ref
				item.Trigger = &TriggerContext{Event: Event{Kind: EventDrawCard, Actor: p}}
				if t.XFromCast {
					item.XValue = c.CastX()
				}
				item.GrantedBy = triggerGrantor(t, c)
				a, described := g.triggerAccessLocked(item)
				if !described || a.optional || a.emits[EventDrawCard] || len(a.draws) > 0 {
					ok = false
					break
				}
				a.source = c.InstanceID
				for n := 0; n < count[p]; n++ {
					its = append(its, item)
					as = append(as, a)
				}
			}
			if !ok {
				continue
			}
			items = append(items, its...)
			out = append(out, as...)
			if rows == nil {
				rows = map[inducedRow]bool{}
			}
			rows[inducedRow{c.InstanceID, t.Key}] = true
		}
	}
	return items, out, rows
}

// inducedGainItemsLocked finds the "whenever you gain life" rows on the
// battlefield (LifeWatch.YouGain) that the check can read as more items
// of the batch (#8553, beside #8152's draws): Vito, Thorn of the Dusk
// Rose's and Sanguine Bond's "target opponent loses that much life",
// Marauding Blight-Priest's "each opponent loses 1 life". Each gain event
// of the row's controller triggers it once, and its item goes on the
// stack above the batch items still waiting, so where it lands depends on
// the order. Read as items of the batch, they must commute with all of
// them, and their losses count toward who could leave the game.
//
//   - The row has no "you may", no mode, no TargetsFrom and no
//     intervening "if", and declares a footprint. A row with a Build
//     is built from the gain, as the harvester builds it, and must be
//     plain (builtItemIsPlain, read by triggerAccessLocked).
//   - A target is a player (Mode "player"). Its item is read once for
//     every player its PlayerOK allows: the loss can fall on any of
//     them, so each is a possible loser. That is a superset of what
//     the item does, the conservative reading of a choice.
//   - It is read as triggering on every gain, even a row that also asks
//     "the first time each turn": more items than it makes can only make
//     the batch ask more.
//   - Every gain must have a known amount, and no item read may gain
//     life or draw: those would trigger it, or a draw watcher, again.
//
// Anything else keeps the reactor rule's prompt.
//
// Caller must hold g.mu.
func (g *Game) inducedGainItemsLocked(accs []triggerAccess) ([]*StackItem, []triggerAccess, map[inducedRow]bool) {
	gains := map[uuid.UUID][]int{}
	for i := range accs {
		for p, ns := range accs[i].gains {
			gains[p] = append(gains[p], ns...)
		}
	}
	if len(gains) == 0 || g.Battlefield == nil {
		return nil, nil, nil
	}
	var items []*StackItem
	var out []triggerAccess
	var rows map[inducedRow]bool
	for i := range g.Battlefield.Cards {
		c := &g.Battlefield.Cards[i]
		gs := gains[c.Controller]
		if len(gs) == 0 {
			continue
		}
		for _, t := range triggersOf(c) {
			if !t.LifeWatch.YouGain || t.State != "" || t.OptionalPrompt != nil || t.TargetsFrom != nil || t.TargetsFromReadsBoard ||
				t.Modes != nil || len(t.Footprint) == 0 {
				continue
			}
			if len(t.Watches) != 1 || t.Watches[0] != EventChangeLife {
				continue
			}
			plain := true
			for _, s := range t.Footprint {
				if s.Kind == FootprintCondition || s.Kind == FootprintMayPayMana || s.Kind == FootprintPayEnergy {
					plain = false
				}
			}
			if !plain || triggeredAbilityRefFor(t) == nil {
				continue
			}
			var targets [][]TargetRef
			if spec := t.Targets; spec != nil {
				if spec.Mode != "player" || !spec.Players || len(spec.Zones) > 0 {
					continue
				}
				for _, p := range g.Seats {
					if p == nil || p.Eliminated || (spec.PlayerOK != nil && !spec.PlayerOK(g, c.Controller, p)) {
						continue
					}
					targets = append(targets, []TargetRef{{Kind: TargetPlayer, ID: p.ID}})
				}
				if len(targets) == 0 {
					continue
				}
			} else {
				targets = [][]TargetRef{nil}
			}
			var its []*StackItem
			var as []triggerAccess
			ok := true
			for _, n := range gs {
				if n <= 0 {
					ok = false
					break
				}
				ev := Event{Kind: EventChangeLife, Target: c.Controller, Actor: c.Controller, Amount: n}
				for _, tg := range targets {
					// The item the harvester would build (buildTriggerItemBodyLocked).
					item := g.buildTriggerItemBodyLocked(t, ev, *c, c.Effective())
					if item == nil {
						ok = false
						break
					}
					item.Trigger = &TriggerContext{Event: ev}
					item.Targets = tg
					a, described := g.triggerAccessLocked(item)
					if !described || a.optional || a.emits[EventDrawCard] || len(a.draws) > 0 || len(a.gains) > 0 {
						ok = false
						break
					}
					for _, dir := range a.life {
						if dir&lifeUp != 0 {
							ok = false
						}
					}
					a.source = c.InstanceID
					its = append(its, item)
					as = append(as, a)
				}
				if !ok {
					break
				}
			}
			if !ok {
				continue
			}
			items = append(items, its...)
			out = append(out, as...)
			if rows == nil {
				rows = map[inducedRow]bool{}
			}
			rows[inducedRow{c.InstanceID, t.Key}] = true
		}
	}
	return items, out, rows
}

// inducedFirstLossItemsLocked finds the rows on the battlefield that
// declare LifeWatch.OpponentFirstLossOnTheirTurn (Valgavoth, Harrower of
// Souls, #8580) and reads what each does beside the batch. Such a row
// triggers only on the active player's first loss of life this turn, and
// only if that player is an opponent of its controller. So:
//
//   - when every item says whose life it changes and none lowers the
//     life of anyone but one player, and that player is not an opponent
//     of the row's controller, is not the active player, or has already
//     lost life this turn, the row can't trigger: it is set aside with
//     no item;
//   - when that one player is the active player, an opponent, and has
//     lost no life this turn, the row triggers exactly once whatever the
//     order, after whichever item makes the first loss, and its item
//     goes on the stack above the items still waiting. Like #8152's
//     draw items, that item is read as one more item of the batch and
//     must commute with all of them. Its row must have no "you may", no
//     target, no mode, no Build and no intervening "if", and its item
//     must declare a footprint that changes no life total. If it draws
//     while a draw watcher's items are already being read as part of the
//     batch (drawRowsInduced), it is refused: those were counted without
//     its draw;
//   - whatever the batch does, the row can't trigger when the active
//     player isn't an opponent of its controller or has already lost life
//     this turn, nor when every item says whose life it changes and none
//     lowers the active player's (#9953): it is set aside with no item;
//   - otherwise a batch that lowers the life of two or more players, or
//     of a player it doesn't name, keeps the reactor rule's prompt.
//
// It returns the items, their accesses, and the rows the reactor rule
// sets aside.
//
// Caller must hold g.mu.
func (g *Game) inducedFirstLossItemsLocked(accs []triggerAccess, drawRowsInduced bool) ([]*StackItem, []triggerAccess, map[inducedRow]bool) {
	if g.Battlefield == nil {
		return nil, nil, nil
	}
	var active uuid.UUID
	if s := g.Turn.ActiveSeat; s >= 0 && s < len(g.Seats) && g.Seats[s] != nil {
		active = g.Seats[s].ID
	}
	// opaque: an item changes a life total without saying whose. many:
	// the batch lowers the life of two or more players. activeLoses: one
	// of them is the active player (#9953).
	var loser uuid.UUID
	opaque, many, activeLoses := false, false, false
	for i := range accs {
		a := &accs[i]
		if a.emits[EventChangeLife] && len(a.life) == 0 {
			opaque = true
		}
		for p, dir := range a.life {
			if dir&lifeDown == 0 {
				continue
			}
			if p == active {
				activeLoses = true
			}
			if loser != uuid.Nil && loser != p {
				many = true
			}
			loser = p
		}
	}
	var items []*StackItem
	var out []triggerAccess
	var rows map[inducedRow]bool
	for i := range g.Battlefield.Cards {
		c := &g.Battlefield.Cards[i]
		for _, t := range triggersOf(c) {
			if !t.LifeWatch.OpponentFirstLossOnTheirTurn {
				continue
			}
			row := inducedRow{c.InstanceID, t.Key}
			// The row sees only the active player's first loss this turn,
			// and only if that player is its controller's opponent. When
			// that can't happen, whatever the batch does, or when every
			// loss the batch says it causes falls on someone else, the row
			// can't trigger (#9953: Valgavoth on its controller's own turn).
			cannot := active == uuid.Nil || !g.IsOpponent(c.Controller, active) || g.TurnTallyFor(active).LifeLost > 0
			if cannot || (!opaque && !activeLoses) {
				if rows == nil {
					rows = map[inducedRow]bool{}
				}
				rows[row] = true
				continue
			}
			// The active opponent loses life beside another loss, or an
			// item doesn't say whose life it changes: where the row's item
			// lands can depend on the order, so the reactor rule asks.
			if opaque || many {
				continue
			}
			if t.State != "" || t.OptionalPrompt != nil || t.Targets != nil || t.TargetsFrom != nil || t.TargetsFromReadsBoard ||
				t.Modes != nil || t.Build != nil || len(t.Footprint) == 0 {
				continue
			}
			plain := true
			for _, s := range t.Footprint {
				if s.Kind == FootprintCondition || s.Kind == FootprintMayPayMana || s.Kind == FootprintPayEnergy {
					plain = false
				}
			}
			ref := triggeredAbilityRefFor(t)
			if !plain || ref == nil {
				continue
			}
			// The item the harvester would build (buildTriggerItemBodyLocked).
			item := NewTriggeredItem(c, t.Key)
			item.Body, item.Params.Ability = CatalogTriggeredBodyKey, ref
			item.Trigger = &TriggerContext{Event: Event{Kind: EventChangeLife, Target: loser, Actor: loser, Amount: -1}}
			item.GrantedBy = triggerGrantor(t, c)
			a, described := g.triggerAccessLocked(item)
			if !described || a.optional || a.emits[EventChangeLife] || a.emits[EventDealDamage] || len(a.life) > 0 ||
				(drawRowsInduced && (a.emits[EventDrawCard] || len(a.draws) > 0)) {
				continue
			}
			a.source = c.InstanceID
			items = append(items, item)
			out = append(out, a)
			if rows == nil {
				rows = map[inducedRow]bool{}
			}
			rows[row] = true
		}
	}
	return items, out, rows
}

// stateWatchRef is a state trigger on the battlefield that declares what
// its condition reads (TriggeredAbility.StateWatch, #8153): the permanent
// with the ability, its controller, and the declaration.
type stateWatchRef struct {
	card       string
	source     uuid.UUID
	controller uuid.UUID
	watch      StateWatch
}

// readableStateWatchLocked reports a state trigger row of c, a permanent
// in zone z, that the trigger-order check can read past: it declares a
// StateWatch, c is on the battlefield with a controller, and its state
// doesn't hold now. A state that holds now has triggered or is latched
// (CR 603.8), and what the batch does to that item is not read here, so
// such a row keeps the board opaque.
//
// Caller must hold g.mu.
func (g *Game) readableStateWatchLocked(t TriggeredAbility, c *Card, z *Zone) (stateWatchRef, bool) {
	if t.StateWatch == nil || z != g.Battlefield || c.Controller == uuid.Nil {
		return stateWatchRef{}, false
	}
	e, ok := stateConditionEntryFor(t.State)
	if !ok || e.whole == nil || e.whole(g, c, c.Controller) {
		return stateWatchRef{}, false
	}
	return stateWatchRef{card: whyCardName(*c), source: c.InstanceID, controller: c.Controller, watch: *t.StateWatch}, true
}

// stateWatchMadeTrueLocked reports whether item a could make w's state
// true while the batch resolves: "its controller controls no <query>"
// becomes true only when one of that player's permanents leaves the
// battlefield, changes controller or changes characteristics. So the item
// can when it changes the rules (or pumps an object that bears them), writes an object that player owns or
// controls (or one the check can't find), makes any permanent leave the
// battlefield, or is a sacrifice. A permanent it puts onto the
// battlefield, a draw, a life total or another player's permanent can't.
//
// Caller must hold g.mu.
func (g *Game) stateWatchMadeTrueLocked(w stateWatchRef, a *triggerAccess) bool {
	if a.rules || a.pumpRules || a.emits[EventLTB] || a.emits[EventSacrifice] || a.emits[EventControlChanged] {
		return true
	}
	for _, m := range []map[uuid.UUID]bool{a.writes, a.pumped, a.countersOn} {
		for id := range m {
			c, ok := g.LookupCardForEffect(id)
			if !ok || c.Owner == w.controller || c.Controller == w.controller {
				return true
			}
		}
	}
	return false
}

// pinnedExileInsteadRecord reports a locked record that only sends the
// objects it names to exile instead of wherever else they would go from
// the battlefield: unearth's and Whip of Erebos's "if it would leave the
// battlefield, exile it instead" (ModExileInsteadOfLeaving), and Lava
// Coil's "if that creature would die this turn, exile it instead" pinned
// to its one creature (ModExileIfWouldDie), each mod with nothing on it
// but its kind. ADR 0018's amendment of 2026-12-25 (#8093) reads past
// it. Its objects are fixed and its effect is a fixed redirection of
// their exit, so it changes the same exits in either order: a step that
// sacrifices, bounces or exiles one is declared as a move to a
// graveyard, a hand or exile, a superset of what happens, and a watcher
// of the death it prevents still counts as a reactor. When the object
// leaves, the record ends with it (CR 400.7), which no step reads, so
// its duration's pin is not a ripple either (writtenObjectsRippleLocked).
// A live-set record (Scope set: Flaying Tendrils, Cosmic Intervention),
// one that exiles a linked card too, or one with any other mod is not
// this.
func pinnedExileInsteadRecord(se *ScopedEffect) bool {
	if se.Scope != ScopeNone || len(se.Mods) == 0 || len(se.Affected) == 0 {
		return false
	}
	for _, m := range se.Mods {
		if m.Kind != ModExileInsteadOfLeaving && m.Kind != ModExileIfWouldDie {
			return false
		}
		rest := m
		rest.Kind = ""
		if !reflect.ValueOf(rest).IsZero() {
			return false
		}
	}
	return true
}

// selfPinnedWhileOnBattlefieldRecord reports a record that changes only
// one permanent and lasts for as long as that permanent remains on the
// battlefield (#9098): dash's and blitz's haste (and blitz's granted
// draw), pinned to the creature as it entered. Its duration names the
// creature, but the record follows nothing else: whatever a step does to
// the creature, the record goes on changing only it until it leaves, and
// then it ends with it (CR 400.7, 611.2b), when there is nothing left for
// it to change. So in either order it changes the same object the same
// way, and its duration's mention is no ripple. What the record grants
// the creature (a keyword, a triggered ability) is read off the board like
// any printed ability, so a reactor it grants still asks. A record whose
// affected set names anything else, uses a live set, or whose duration
// carries anything but its source and that source's entry is not this.
func selfPinnedWhileOnBattlefieldRecord(se *ScopedEffect) bool {
	d := se.Duration
	if d.Kind != ForAsLongAs || d.Condition != WhileSourceOnBattlefield || d.Source == uuid.Nil {
		return false
	}
	if !reflect.DeepEqual(d, Duration{Kind: ForAsLongAs, Condition: WhileSourceOnBattlefield, Source: d.Source, SourceEnteredAt: d.SourceEnteredAt}) {
		return false
	}
	if se.Scope != ScopeNone || len(se.Affected) == 0 {
		return false
	}
	for _, a := range se.Affected {
		if a != PinObject(d.Source, d.SourceEnteredAt) {
			return false
		}
	}
	return true
}

// plainPreventionRecord reports a damage-prevention record that only
// prevents all damage to fixed recipients (#8094): "prevent all damage
// that would be dealt to you" (Morningtide's Light, ModPreventFromSource
// naming one player, or none for all damage), "prevent all combat damage that would be dealt
// this turn" (Fog, ModPreventCombatDamage, with or without its player),
// or either pinned to the permanents it names. ADR 0018's amendment of
// 2026-12-25 (twentieth) reads past it. Its recipients are fixed (a
// player, or objects pinned as they are, CR 400.7), it reads nothing a
// step can change (no source, property or recipient filter rechecked
// as the damage would be dealt, CR 615.9), and it neither spends itself
// nor does anything with the damage it prevents, so it prevents the
// same damage in either order. A step's declared damage to a protected
// recipient is then an overestimate: the life it loses is the most it
// can lose, which keeps the elimination rule asking, and a damage
// watcher still counts as a reactor. A pinned record's duration is the
// ripple rule's, as for any record. A charge (ModPreventDamage, or an
// Amount), a "next damage from a source" shield, a follow-up (Then, To),
// a random amount, "dealt to and dealt by", a redirection and any field
// added later still make the board opaque.
func plainPreventionRecord(se *ScopedEffect) bool {
	if len(se.Mods) == 0 {
		return false
	}
	switch se.Scope {
	case ScopeGame:
	case ScopeNone:
		if len(se.Affected) == 0 {
			return false
		}
	default:
		return false
	}
	for _, m := range se.Mods {
		rest := m
		switch m.Kind {
		case ModPreventCombatDamage:
		case ModPreventFromSource:
			// A pinned record protects its objects and names no player.
			if se.Scope == ScopeNone && m.Player != uuid.Nil {
				return false
			}
		default:
			return false
		}
		rest.Kind, rest.Player, rest.CombatOnly = "", uuid.Nil, false
		if !reflect.ValueOf(rest).IsZero() {
			return false
		}
	}
	return true
}

// plainPreventionInPlayLocked reports a plainPreventionRecord in the
// game's records.
//
// Caller must hold g.mu.
func (g *Game) plainPreventionInPlayLocked() bool {
	for i := range g.ScopedEffects {
		if plainPreventionRecord(&g.ScopedEffects[i]) {
			return true
		}
	}
	return false
}

// combatDeclarationModKinds are the mods read only as attackers or
// blockers are declared (CR 508.1, CR 509.1): who may or must attack or
// block, whom, and by what. ADR 0018's amendment of 2026-12-24 (#8000)
// lets a scoped record made only of these leave the board readable. A
// scoped record reaches objects that enter mid-batch, which a locked
// one doesn't, but nothing a batch resolves declares attackers or
// blockers, so the record reads and changes nothing a step does in
// either order. A kind that also changes damage, keywords or what can
// be activated (ModAddRestrictions' "can't activate", the
// as-though-unblocked assignments) is not one of them.
var combatDeclarationModKinds = map[ModKind]bool{
	ModAddAttackRequirement: true, ModAttackPlayerIfAble: true, ModAttackPermanentIfAble: true, ModGoad: true,
	ModAddBlockRequirement: true, ModAddBlockCapacity: true, ModBlockAnyNumber: true,
	ModCantAttackUnlessDefenderControls: true, ModCantAttackPlayer: true, ModCantAttackOwner: true, ModWaiveDefender: true,
	ModCantBeBlockedExceptBy: true, ModLimitBlockersPerDefender: true, ModCantBeBlockedByPlayer: true,
	ModCantBlockPlayersCreatures: true, ModCantBeBlockedByPower: true, ModCantBeBlockedByPowerAtLeast: true,
	ModCantBeBlockedByTokens: true, ModCantBeBlockedByColor: true, ModCantBeBlockedBySubtypes: true,
	ModCantBlockSubtypes: true, ModCantBeBlockedByObject: true, ModCantBeBlockedByMoreThan: true,
	// #10406: a tax on attacking or blocking (Summon: Yojimbo, War Tax,
	// Sivitri, War Cadence) is priced only as attackers or blockers are
	// declared (CR 508.1h, 509.1d), as a permanent's own
	// tax is (defFieldInert's AttackTaxes and BlockTaxes).
	ModAttackTax: true, ModAttackTaxLife: true, ModBlockTaxThisTurn: true,
}

// allCombatDeclarationMods reports a non-empty set of mods that are each
// a combatDeclarationModKinds kind.
func allCombatDeclarationMods(mods []Mod) bool {
	if len(mods) == 0 {
		return false
	}
	for _, m := range mods {
		if !combatDeclarationModKinds[m.Kind] {
			return false
		}
	}
	return true
}

// playerStaticReadable reports a player static the trigger-order check
// can read past (#8023): one whose only statement is when its player may
// cast spells (Teferi, Time Raveler's +1), when they may activate
// abilities, whom creatures can't attack, or a promise about the next
// spell they cast (Panoptic Projektor's "the next face-down creature
// spell you cast this turn costs {3} less to cast", #8579). Each is read
// only as a player casts a spell (CR 601), activates an ability
// (CR 602.5) or declares attackers (CR 508.1), and nothing a batch
// resolves does any of those: an item that casts a spell as it resolves
// has no footprint. So the static changes no step in either order. A static
// with any other statement (a hexproof, a life lock, a cast ban, a
// counter shield, a mana ability) keeps the board opaque, and so does
// a field added later, until someone argues it here.
func playerStaticReadable(s PlayerStatic) bool {
	if s.Timing.Timing == TimingNormal && s.ActivationTiming.Timing == TimingNormal && s.CantAttack.Protected == uuid.Nil && !s.NextSpell.Active {
		return false
	}
	rest := s
	rest.Timing, rest.ActivationTiming, rest.CantAttack = CastTimingRule{}, ActivationTimingGrant{}, CantAttackGrant{}
	rest.NextSpell = NextSpellPromise{}
	rest.Source, rest.Label, rest.Duration = uuid.Nil, "", Duration{}
	return reflect.ValueOf(rest).IsZero()
}

// characteristicModKinds are the continuing-effect mods that only change
// the characteristics or the combat rules of the objects a record locked
// in (layers 1 to 7, and the layer-6 attack and block rules). Whatever
// they do to an object, they do it in every order. Every other mod (a
// prevention or replacement, a "can't", a doubling) changes what an
// event does, and makes the board opaque to the check.
var characteristicModKinds = map[ModKind]bool{
	ModSetController: true, ModAddTypes: true, ModRemoveTypes: true,
	ModAddSubtypes: true, ModAllCreatureTypes: true, ModSetColors: true, ModAddColors: true,
	ModAddKeywords: true, ModRemoveKeywords: true, ModRemoveKeywordPrefixes: true, ModLoseAllAbilities: true, ModLoseAllAbilitiesExceptMana: true,
	ModLoseOwnAbility: true, ModAddRestrictions: true, ModSetBasePower: true,
	ModSetBaseToughness: true, ModModifyPT: true, ModSwitchPT: true, ModLockPT: true, ModAddAttackRequirement: true, ModAttackPlayerIfAble: true, ModAttackPermanentIfAble: true, ModGoad: true,
	ModAddBlockRequirement: true, ModAddBlockCapacity: true, ModBlockAnyNumber: true,
	ModGrantAbilities: true, ModBorrowAbilities: true, ModCantAttackUnlessDefenderControls: true, ModCantAttackPlayer: true, ModCantAttackOwner: true, ModWaiveDefender: true, ModDamageByToughness: true,
	ModSetBasicLandTypes: true, ModLoseLandTypes: true, ModCantHaveKeywords: true,
	ModSetTypes: true, ModAddSupertypes: true, ModRemoveSupertypes: true,
	ModBecomeCopy: true, ModExchangeText: true, ModChangeText: true, ModCantBeBlockedExceptBy: true,
	ModLimitBlockersPerDefender: true, ModCantBeBlockedByPlayer: true, ModCantBlockPlayersCreatures: true,
	ModCantBeBlockedByPower: true, ModCantBeBlockedByColor: true, ModSetCreatureTypes: true, ModLoseSubtypes: true,
	ModLoseAllCreatureTypes: true, ModCantBeBlockedBySubtypes: true, ModCantBlockSubtypes: true, ModCantBeBlockedByObject: true, ModCantBeBlockedByPowerAtLeast: true, ModCantBeBlockedByTokens: true,
	ModCantBeBlockedByMoreThan: true, ModAssignsAsThoughUnblocked: true, ModMustAssignAsThoughUnblocked: true,
}

// knownBuiltinReplacementLabels are the engine's own replacement effects
// the check sets aside, each for a reason that needs no board read:
// CR 903.9's commander move asks the commander's owner whatever the
// order; a regeneration shield replaces destruction, and the two steps
// that destroy (FootprintDestroyTargets, and FootprintDamageSubject's
// lethal damage) refuse a permanent that has one (#8487); protection's damage prevention and a locked life total need a
// player with protection or a lock, which is a player static or a
// rules-bearing slot and makes the board opaque already.
var knownBuiltinReplacementLabels = map[string]bool{
	commanderZoneReplacement.Label:      true,
	regenerationShieldReplacement.Label: true,
	// #5631: the counter-rider shield, for the plain shield's reason.
	regenerationCounterShieldReplacement.Label: true,
	protectionPreventsDamageReplacement.Label:  true,
	lifeTotalCantChangeReplacement.Label:       true,
	// CR 717.6 moves a card with the Astrotorium back to the command
	// zone, never into a graveyard, hand or library a step could read.
	astrotoriumJunkyardReplacement.Label: true,
	// The scrapheap does the same for a Contraption card.
	contraptionScrapheapReplacement.Label: true,
	// ADR 0249: a signature spell goes to the command zone, never into
	// a graveyard, hand or library a step could read; and only at an
	// Oathbreaker table.
	signatureSpellZoneReplacement.Label: true,
	// The entry-counters grant exists only while a player static does,
	// and any player static makes the board opaque already.
	playerEntryCountersReplacement.Label: true,
}

// reactorLocked reports whether anything in the game watches
// one of the event kinds the batch causes: a triggered ability on a
// permanent or an emblem (whatever its condition — the check does not
// guess whether it would fire), one that functions from another zone, a
// delayed trigger or an "until" return, a replacement effect, or speed's
// inherent trigger. Its result would go on the stack between the
// batch's items, so where it lands depends on the order.
//
// The conditions it reads are the ones a row declares as data:
//   - an entry filter (TriggeredAbility.EntryWatch, ADR 0018's amendment
//     of 2026-12-11, #3556): a landfall row whose only watched event the
//     batch causes is a permanent entering does not react when the
//     batch's footprints say no land can enter under the filter's player;
//   - "When this enters" (TriggeredAbility.Enters, #7813): such a row on
//     a permanent in play does not react to another object entering
//     (ownEntrySetAside);
//   - a life filter (TriggeredAbility.LifeWatch, #7820): a "whenever you
//     gain life" row does not react to a batch that raises no life total
//     of its controller's (lifeWatchSetAside).
//   - a graveyard filter (TriggeredAbility.GraveyardWatch, #8156): a row
//     that sees only cards put into a graveyard from anywhere other than
//     the battlefield does not react to a batch whose footprints put none
//     there (graveyardWatchSetAside).
//   - a graveyard-moves filter (GraveyardWatch.GraveyardMovesOnly,
//     #8403): a row that sees only cards put into or leaving a graveyard
//     does not react to a batch whose only zone moves are tokens being
//     created or cards exiled from a library (#9874,
//     graveyardMovesSetAside).
//   - a leaving filter (TriggeredAbility.LeaveWatch, #8617): a row that
//     sees only creatures leaving the battlefield does not react to a
//     batch that takes none off it (leaveWatchSetAside).
//   - a sacrifice filter (Purpose.SacrificedNoncreatureToken, #9896): a
//     row that sees only noncreature tokens sacrificed does not react to
//     a batch that sacrifices only creatures and nontokens
//     (sacrificeWatchSetAside).
//   - a land-play filter (TriggeredAbility.ZoneMoveWatch, trig154): a row
//     that sees only lands being played does not react to a batch's zone
//     moves, which no described step makes a land play
//     (landPlayWatchSetAside). A row that sees only its own entry and
//     lands played is read with both filters at once (#8680,
//     ownEntryAndLandPlaysSetAside).
//   - a damage filter (TriggeredAbility.DamageWatch, #8177): a row that
//     sees only combat damage does not react to the damage a batch's
//     items deal, which is never combat damage (damageWatchSetAside).
//     A row that sees only damage dealt to its own object does not react
//     to a batch whose items damage only players (#9896).
//     A row that sees only damage its own object deals
//     (DamageWatch.BySelf, trig151) does not react to a batch whose
//     items name every object they have deal damage, none of them it
//     (damageBySelfSetAside).
//   - a drawer filter (TriggeredAbility.DrawWatch.YouDraw, trig161): a
//     row that sees only its controller's draws does not react to a batch
//     whose items make only other players draw (yourDrawSetAside).
//   - a miracle trigger, printed on a card in hand or granted by a
//     permanent (#10037): it sees only its player's first card drawn
//     each turn, so it does not react to a batch whose draws are all
//     other players' or come after its player's first draw this turn
//     (miracleDrawsSetAsideLocked).
//
// Caller must hold g.mu.
func (g *Game) reactorLocked(emits map[EventKind]bool, entries batchEntries, lives batchLives, drawers batchDraws, counters batchCounters, dealers batchDealers, induced map[inducedRow]bool) (who reactorName, kind EventKind, reacts bool) {
	watches := func(kinds []EventKind) (EventKind, bool) {
		for _, k := range kinds {
			if emits[k] {
				return k, true
			}
		}
		return "", false
	}
	// Whether a static could give an entering token a type, read once
	// and only for a batch with an entry filter to answer.
	var typesChange *boardTypeChange
	zones := []*Zone{g.Battlefield}
	for _, p := range g.Seats {
		if p != nil {
			zones = append(zones, p.Emblems)
		}
	}
	for _, z := range zones {
		if z == nil {
			continue
		}
		for i := range z.Cards {
			c := &z.Cards[i]
			for _, t := range triggersOf(c) {
				// A row that declared another zone doesn't fire from the
				// battlefield (#925), as the harvest reads it: a miracle
				// on a Metamorphosis Fanatic in play (#10037).
				if z == g.Battlefield && !TriggerWatchesFromZone(t, ZoneBattlefield) {
					continue
				}
				if k, ok := watches(t.Watches); ok {
					if g.entryWatchSetAsideLocked(t, c, emits, entries, &typesChange) {
						continue
					}
					// A draw watcher whose triggers were read as items of
					// the batch (#8152), or a first-loss watcher read the
					// same way or found unable to trigger (#8580).
					if z == g.Battlefield && induced[inducedRow{c.InstanceID, t.Key}] {
						continue
					}
					// A "When this enters" row of a permanent already in
					// play (#7813): it has made its entry, and no described
					// step puts that object onto the battlefield again.
					if z == g.Battlefield && ownEntrySetAside(t, emits, entries) {
						continue
					}
					// A "When this dies" row of a permanent that nothing
					// in the batch can take off the battlefield (#8572).
					if z == g.Battlefield && g.ownDeathSetAsideLocked(t, c, emits, entries) {
						continue
					}
					if lifeWatchSetAside(t, c.Controller, emits, lives) {
						continue
					}
					if graveyardWatchSetAside(t, emits, entries) {
						continue
					}
					if graveyardMovesSetAside(t, emits, entries) {
						continue
					}
					if leaveWatchSetAside(t, emits, entries) || g.leaversSetAsideLocked(t, c, emits, entries) {
						continue
					}
					if landPlayWatchSetAside(t, emits) {
						continue
					}
					if z == g.Battlefield && ownEntryAndLandPlaysSetAside(t, emits, entries) {
						continue
					}
					self := uuid.Nil
					if z == g.Battlefield {
						self = c.InstanceID
					}
					if damageWatchSetAside(t, self, emits, entries) {
						continue
					}
					if z == g.Battlefield && damageBySelfSetAside(t, c.InstanceID, emits, dealers) {
						continue
					}
					if g.damageAmountSetAsideLocked(t, emits, dealers) {
						continue
					}
					if opponentDrawSetAside(t, c.Controller, emits, drawers) {
						continue
					}
					if yourDrawSetAside(t, c.Controller, emits, drawers) {
						continue
					}
					// A granted miracle (Aminatou, Veil Piercer) sees only
					// the first card its controller draws each turn (#10037).
					if z == g.Battlefield && t.Key == GrantedMiracleTriggerLabel && g.miracleDrawsSetAsideLocked(t.Watches, c.Controller, emits, drawers) {
						continue
					}
					if z == g.Battlefield && countersOnSelfSetAside(t, c.InstanceID, emits, counters) {
						continue
					}
					if z == g.Battlefield && lastCounterRemovedSetAside(t, c, emits, counters) {
						continue
					}
					if sacrificeWatchSetAside(t, emits, entries) {
						continue
					}
					if z == g.Battlefield && tapSelfWatchSetAside(t, c.InstanceID, emits, entries) {
						continue
					}
					return reactorName{card: whyCardName(*c)}, k, true
				}
			}
			if CatalogReplacements == nil {
				continue
			}
			for _, r := range CatalogReplacements(catalogAbilityKeyOf(c)) {
				// An entry-only replacement ("This land enters tapped")
				// changes only its own object's entry, which a permanent
				// already in play has made. No described step puts that
				// object onto the battlefield again, so it reacts to
				// nothing the batch does. Every tapland on the board
				// made each token or zone-moving batch ask until
				// 2026-10-14.
				if r.EntryOnly && z == g.Battlefield {
					continue
				}
				// Umbra armor replaces only a destruction of its Aura's
				// host (CR 702.89a), and Umbra Mystic's grant only hands
				// it out. Every described step that destroys refuses a
				// permanent with umbra armor (footprintDestroyableLocked),
				// so a batch read step by step destroys none (#9896).
				if (r.UmbraArmor || r.GrantsUmbraArmor) && z == g.Battlefield && !entries.unknown {
					continue
				}
				// A replacement that sees only a permanent dying does
				// nothing to a batch that can put none into a graveyard
				// from the battlefield (#10346: Liesa, Forgotten
				// Archangel beside draws and token makers).
				if z == g.Battlefield && r.DiesOnly && !entries.permanentDies {
					continue
				}
				// A replacement that only scales the amount of each
				// event it applies to, deciding from that event alone,
				// applies the same way in every order (#8095).
				if z == g.Battlefield && scalingReplacementSetAside(&r) {
					continue
				}
				// A replacement whose designation gate is off doesn't
				// exist (ADR 0071), and nothing the batch does can switch
				// it on (#10026).
				if z == g.Battlefield && inactiveReplacementSetAside(&r, c, entries, counters) {
					continue
				}
				// A replacement that sees only tokens created under its
				// controller does nothing to a batch that creates none
				// there (#10130: an opponent's Chatterfang beside a
				// Treasure maker and a drain).
				if z == g.Battlefield && tokenReplacementSetAside(&r, c.Controller, entries) {
					continue
				}
				// A replacement that sees only lands entering does
				// nothing to a batch that puts no land onto the
				// battlefield (#9896: Horizon Explorer beside three
				// Lamentation destroys).
				if z == g.Battlefield && landEntryReplacementSetAside(&r, entries, func() bool {
					if typesChange == nil {
						tc := g.boardTypeChangesLocked()
						typesChange = &tc
					}
					return typesChange.cardTypes
				}) {
					continue
				}
				// A replacement that sees only creatures entering on one
				// side of its controller does nothing to a batch that puts
				// no such creature onto the battlefield (#9896: Kinjalli's
				// Sunwing beside a Treasure maker, Curator Beastie beside
				// an opponent's token).
				if z == g.Battlefield && creatureEntryReplacementSetAside(&r, c.Controller, entries, func() bool {
					if typesChange == nil {
						tc := g.boardTypeChangesLocked()
						typesChange = &tc
					}
					return typesChange.cardTypes
				}) {
					continue
				}
				k, ok := watches(r.Watches)
				if len(r.Watches) == 0 || ok {
					return reactorName{card: whyCardName(*c)}, k, true
				}
			}
		}
	}
	for k := range emits {
		for _, zk := range triggerZones.zonesFor(k) {
			for _, z := range g.triggerZonesOfKindLocked(zk) {
				for i := range z.Cards {
					if triggerZones.declares(CatalogKey(z.Cards[i])) && declaredZoneRowWatches(z.Cards[i], zk, k, counters) &&
						!g.zoneEntryWatchSetAsideLocked(z.Cards[i], zk, k, emits, entries, &typesChange) &&
						!g.miracleInHandSetAsideLocked(z.Cards[i], zk, k, emits, drawers) {
						return reactorName{card: whyCardName(z.Cards[i])}, k, true
					}
				}
			}
		}
	}
	for _, p := range g.Seats {
		if p == nil || p.Graveyard == nil || CatalogReplacements == nil {
			continue
		}
		for i := range p.Graveyard.Cards {
			for _, r := range CatalogReplacements(catalogAbilityKeyOf(&p.Graveyard.Cards[i])) {
				k, ok := watches(r.Watches)
				if r.FromGraveyard && (len(r.Watches) == 0 || ok) {
					return reactorName{card: whyCardName(p.Graveyard.Cards[i])}, k, true
				}
			}
		}
	}
	for _, dt := range g.DelayedTriggers {
		if dt == nil {
			continue
		}
		if k, ok := watches(dt.On); ok {
			return reactorName{card: g.whyCardNameLocked(dt.SourceCardID), delayed: true}, k, true
		}
	}
	for i := range g.BuiltinReplacements {
		r := &g.BuiltinReplacements[i]
		k, ok := watches(r.Watches)
		if r.Label == shieldCounterLabel {
			// CR 122.1c's effects apply only to a permanent with a
			// shield counter on it (#2000, ADR 0173): set aside on a
			// board with none.
			if c := g.firstShieldCounterLocked(); ok && c != nil {
				return reactorName{card: whyCardName(*c), counter: CounterShield}, k, true
			}
			continue
		}
		if r.Label == finalityCounterLabel {
			// CR 122.1h's effect applies only to a permanent with a
			// finality counter on it (#4575): set aside on a board
			// with none, and for a batch that can move none of them
			// (#8508).
			if c := g.finalityCounterAtRiskLocked(entries); ok && c != nil {
				return reactorName{card: whyCardName(*c), counter: CounterFinality}, k, true
			}
			continue
		}
		if !knownBuiltinReplacementLabels[r.Label] && (len(r.Watches) == 0 || ok) {
			return reactorName{}, k, true
		}
	}
	// CR 702.179d: the active player's speed goes up when an opponent
	// loses life during their turn — an inherent trigger with no card.
	if emits[EventChangeLife] || emits[EventDealDamage] {
		if a := g.Turn.ActiveSeat; a >= 0 && a < len(g.Seats) && g.Seats[a] != nil && g.Seats[a].Speed > 0 {
			if emits[EventChangeLife] {
				return reactorName{}, EventChangeLife, true
			}
			return reactorName{}, EventDealDamage, true
		}
	}
	return reactorName{}, "", false
}

// zoneEntryWatchSetAsideLocked reports whether every row of the card c,
// sitting in a zone of kind zk, that watches EventETB from there can be
// set aside for its declared entry filter (entryWatchSetAsideLocked), so
// the entries the batch makes are none it sees (#8645). Bloodghast's
// landfall watches from the graveyard, and a battlefield row's filter was
// read already: without this, Wurmcoil Engine's Wurms read as a land
// entering under Bloodghast's owner. A card is read as declaredZoneRowWatches
// reads it, its "you" its owner (CR 108.4), and one the check can't read
// is never set aside.
//
// Caller must hold g.mu.
func (g *Game) zoneEntryWatchSetAsideLocked(c Card, zk ZoneKind, k EventKind, emits map[EventKind]bool, entries batchEntries, typesChange **boardTypeChange) bool {
	if k != EventETB || CatalogTriggers == nil || c.SuspendGranted || c.ExileCountdown.Active() {
		return false
	}
	c.Controller = c.Owner
	triggers := append(TriggersForCard(c), zoneGrantedTriggersOf(&c)...)
	watching := 0
	for _, t := range triggers {
		if !TriggerWatchesFromZone(t, zk) || !triggerWatches(t.Watches, k) {
			continue
		}
		watching++
		if !g.entryWatchSetAsideLocked(t, &c, emits, entries, typesChange) {
			return false
		}
	}
	return watching > 0
}

// declaredZoneRowWatches reports whether the card c, sitting in a zone
// of kind zk, has a triggered ability that watches events of kind k from
// that zone, as harvestFromDeclaredZone would fire it (#8032). The index
// says only that some card watches k from zk and that c declares some
// zone: Edgar Markov's eminence row watches spells cast from the command
// zone, so it doesn't react to a token entering. Its zone-granted rows
// count too, and a card the check can't read (no rows, a suspend or
// exile countdown) counts as watching.
func declaredZoneRowWatches(c Card, zk ZoneKind, k EventKind, counters batchCounters) bool {
	if CatalogTriggers == nil {
		return true
	}
	// A counter batch whose footprints say where every counter goes, none
	// of them on this card, reaches no row of it that sees only its own
	// counters (CounterWatch.OnSelf, #8477): suspend's last-counter row,
	// an exile countdown's, Watcher of Hours' surveil. Their upkeep rows
	// watch the upkeep, which no item causes.
	if k == EventCounterPlaced && !counters.unknown && !counters.on[c.InstanceID] {
		c.Controller = c.Owner
		triggers := append(TriggersForCard(c), zoneGrantedTriggersOf(&c)...)
		if len(triggers) == 0 {
			return true
		}
		for _, t := range triggers {
			if TriggerWatchesFromZone(t, zk) && triggerWatches(t.Watches, k) && !t.CounterWatch.OnSelf {
				return true
			}
		}
		return false
	}
	if c.SuspendGranted || c.ExileCountdown.Active() {
		return true
	}
	c.Controller = c.Owner
	triggers := append(TriggersForCard(c), zoneGrantedTriggersOf(&c)...)
	if len(triggers) == 0 {
		return true
	}
	for _, t := range triggers {
		if TriggerWatchesFromZone(t, zk) && triggerWatches(t.Watches, k) {
			if zk == ZoneExile && k == EventCounterPlaced && suspendLastCounterSetAside(t, c, counters) {
				continue
			}
			return true
		}
	}
	return false
}

// suspendLastCounterSetAside reports whether suspend's "when the last time
// counter is removed from this card" (SuspendLastCounterTrigger) on the
// suspended card c in exile can be set aside for a batch that puts or
// touches c's counters (#8488): it fires only on c's own time counters
// reaching zero. Every item that touches counters says on what, and c
// holds two or more time counters, so the one tick of an upkeep
// (FootprintRemoveTimeCounterFromSource, which no batch holds twice for
// one card) can't take the last one. A batch that touches no counter of
// c is answered above, for every row that sees only its own counters.
func suspendLastCounterSetAside(t TriggeredAbility, c Card, counters batchCounters) bool {
	if t.Key != SuspendFreeCastLabel || counters.unknown {
		return false
	}
	return !counters.on[c.InstanceID] || c.Counters[CounterTime] >= 2
}

// entryWatchSetAsideLocked reports whether the trigger row t of the
// object c, which watches an event kind the batch causes, can be set
// aside for its declared entry filter (#3556): it declares that it sees
// only lands entering (EntryWatch.Land) or only permanents with one of
// its subtypes (EntryWatch.Subtypes, #8203), every kind it watches that
// the batch causes is EventETB, and the batch's footprints put no such
// permanent onto the battlefield, under c's controller when the filter
// says "you control". A subtype filter is not read through a text
// change. typesChange caches boardChangesTypesLocked.
//
// Caller must hold g.mu.
func (g *Game) entryWatchSetAsideLocked(t TriggeredAbility, c *Card, emits map[EventKind]bool, entries batchEntries, typesChange **boardTypeChange) bool {
	if !t.EntryWatch.Land && len(t.EntryWatch.Subtypes) == 0 && !t.EntryWatch.Creature && !t.EntryWatch.Nontoken && t.EntryWatch.MinPower == 0 &&
		!t.EntryWatch.Tapped && t.EntryWatch.Keyword == "" && !t.EntryWatch.Artifact && t.EntryWatch.MinManaValue == 0 && !t.EntryWatch.Enchantment &&
		!t.EntryWatch.Untapped && !t.EntryWatch.Opponent && !t.EntryWatch.FaceDown {
		return false
	}
	// A subtype filter reads the row's words, which a text change can
	// swap (Artificial Evolution): its filter is no longer the declared one.
	if len(t.EntryWatch.Subtypes) > 0 && c.TextWords != nil {
		return false
	}
	for _, k := range t.Watches {
		if emits[k] && k != EventETB {
			return false
		}
	}
	if *typesChange == nil {
		v := g.boardTypeChangesLocked()
		*typesChange = &v
	}
	powerChanges := false
	if t.EntryWatch.MinPower > 0 {
		powerChanges = g.boardChangesEntryPowerLocked()
	}
	if t.EntryWatch.Tapped && !g.boardMayTapEntriesLocked() {
		entries = entries.withoutUntapped()
	}
	if t.EntryWatch.Untapped && !g.boardMayUntapEntriesLocked() {
		entries = entries.withoutTapped()
	}
	if t.EntryWatch.Opponent {
		entries = entries.withoutControllers(func(p uuid.UUID) bool { return !g.IsOpponent(c.Controller, p) })
	}
	manaValueChanges := false
	if t.EntryWatch.MinManaValue > 0 {
		manaValueChanges = (**typesChange).cardTypes || g.boardHasUndeclaredReplacementLocked()
	}
	w := t.EntryWatch
	// A keyword filter is read off a token's template only while no
	// static on the board could give it that keyword (#8990).
	if w.Keyword != "" {
		if g.keywordStaticInPlayLocked(w.Keyword) {
			w.Keyword = ""
		}
	}
	return !entries.mayMatch(c.Controller, w, **typesChange, powerChanges, manaValueChanges)
}

// boardHasUndeclaredReplacementLocked reports whether a permanent on the
// battlefield has a replacement effect that declares no
// ReplacementModification (#8531). Only such an effect could make a token
// enter as a copy of something else (Essence of the Wild, CR 707.2): no
// declared modification copies. A static copy effect is a Layer1Copy
// static, which boardTypeChangesLocked already answers (cardTypes).
//
// Caller must hold g.mu.
func (g *Game) boardHasUndeclaredReplacementLocked() bool {
	if g.Battlefield == nil || CatalogReplacements == nil {
		return false
	}
	for i := range g.Battlefield.Cards {
		for _, r := range CatalogReplacements(catalogAbilityKeyOf(&g.Battlefield.Cards[i])) {
			if !r.Modification.Declared() {
				return true
			}
		}
	}
	return false
}

// boardMayTapEntriesLocked reports whether a replacement on the
// battlefield could make an entering permanent enter tapped (#8538): one
// that is undeclared or declares an enters-tapped modification, other
// than an entry-only one, which changes only its own object's entry.
// Blunt on purpose: Blind Obedience's opponents-only filter still counts.
//
// Caller must hold g.mu.
func (g *Game) boardMayTapEntriesLocked() bool {
	if g.Battlefield == nil || CatalogReplacements == nil {
		return false
	}
	for i := range g.Battlefield.Cards {
		for _, r := range CatalogReplacements(catalogAbilityKeyOf(&g.Battlefield.Cards[i])) {
			if r.EntryOnly {
				continue
			}
			if !r.Modification.Declared() || r.Modification.entersTapped() {
				return true
			}
		}
	}
	return false
}

// boardMayUntapEntriesLocked reports whether a replacement on the
// battlefield could make a permanent the batch creates tapped enter
// untapped (#10018): one that declares no modification, other than an
// entry-only one, which changes only its own object's entry (a tapland's
// "This land enters tapped"). No declared modification untaps an entry.
//
// Caller must hold g.mu.
func (g *Game) boardMayUntapEntriesLocked() bool {
	if g.Battlefield == nil || CatalogReplacements == nil {
		return false
	}
	for i := range g.Battlefield.Cards {
		for _, r := range CatalogReplacements(catalogAbilityKeyOf(&g.Battlefield.Cards[i])) {
			if !r.EntryOnly && !r.Modification.Declared() {
				return true
			}
		}
	}
	return false
}

// boardChangesEntryPowerLocked reports whether something on the board
// could give a token a power other than its template's as it enters
// (#8494): a static that changes power or toughness, copies, or removes
// abilities (layerStaticsLocked's pt), or a replacement on a permanent
// that is undeclared or makes a permanent enter with counters. Blunt on
// purpose: an anthem over another player's creatures still counts.
//
// Caller must hold g.mu.
func (g *Game) boardChangesEntryPowerLocked() bool {
	if g.layerStaticsLocked().pt {
		return true
	}
	if g.Battlefield == nil || CatalogReplacements == nil {
		return false
	}
	for i := range g.Battlefield.Cards {
		for _, r := range CatalogReplacements(catalogAbilityKeyOf(&g.Battlefield.Cards[i])) {
			if !r.Modification.Declared() || r.Modification.entersWithCounters() {
				return true
			}
		}
	}
	return false
}

// ownEntrySetAside reports whether the trigger row t of a permanent on
// the battlefield, which watches an event kind the batch causes, can be
// set aside because it triggers only as its own object enters
// (TriggeredAbility.Enters, #7813; owner decision of 2026-12-24): every
// kind it watches that the batch causes is EventETB, and every item that
// emits EventETB recorded what it puts onto the battlefield. Those are
// new tokens, never the permanent the row is on.
func ownEntrySetAside(t TriggeredAbility, emits map[EventKind]bool, entries batchEntries) bool {
	if !(t.Enters || t.OwnEntry) || entries.unknown {
		return false
	}
	for _, k := range t.Watches {
		if emits[k] && k != EventETB {
			return false
		}
	}
	return true
}

// batchLives is whose life totals a batch raises, as its footprints
// describe it.
type batchLives struct {
	// unknown is set when an item emits EventChangeLife without saying
	// whose life changes.
	unknown bool
	raised  map[uuid.UUID]bool
}

// add records what one item does to life totals.
func (b *batchLives) add(a *triggerAccess) {
	if a.emits[EventChangeLife] && len(a.life) == 0 {
		b.unknown = true
	}
	for p, dir := range a.life {
		if dir&lifeUp != 0 {
			if b.raised == nil {
				b.raised = map[uuid.UUID]bool{}
			}
			b.raised[p] = true
		}
	}
}

// lifeWatchSetAside reports whether the trigger row t of an object
// controlled by controller, which watches an event kind the batch causes,
// can be set aside because its life filter excludes everything the batch
// does (TriggeredAbility.LifeWatch, #7820; owner decision of 2026-12-24):
// a life total changing is the only kind it watches that the batch
// causes, every item says whose life it changes, and none raises
// controller's. A replacement effect that would turn a loss, damage or a
// draw into a gain watches an event the batch causes itself, so
// reactorLocked finds it.
func lifeWatchSetAside(t TriggeredAbility, controller uuid.UUID, emits map[EventKind]bool, lives batchLives) bool {
	if !t.LifeWatch.YouGain || lives.unknown || lives.raised[controller] {
		return false
	}
	for _, k := range t.Watches {
		if emits[k] && k != EventChangeLife {
			return false
		}
	}
	return true
}

// landPlayWatchSetAside reports whether the trigger row t, which watches
// an event kind the batch causes, can be set aside because its zone-move
// filter excludes everything the batch does (TriggeredAbility.
// ZoneMoveWatch, trig154): it sees only lands being played, and a zone
// move is the only kind it watches that the batch causes. No footprint
// step plays a land. A land played as an item resolves (hideaway,
// PlayLandDuringResolutionForEffect) is written as a closure, which
// leaves the item undescribed and the batch asking before this check
// runs. An impulse exile's "you may play it this turn" plays the card
// later, as a special action of its own, not while the item resolves.
func landPlayWatchSetAside(t TriggeredAbility, emits map[EventKind]bool) bool {
	if !t.ZoneMoveWatch.LandPlaysOnly {
		return false
	}
	for _, k := range t.Watches {
		if emits[k] && k != EventZoneMove {
			return false
		}
	}
	return true
}

// graveyardWatchSetAside reports whether the trigger row t, which watches
// an event kind the batch causes, can be set aside because its graveyard
// filter excludes everything the batch does (TriggeredAbility.
// GraveyardWatch, #8156): it sees only a card put into a graveyard from
// anywhere other than the battlefield, every kind it watches that the
// batch causes is a zone move, a mill or a discard, and no item can put
// a card into a graveyard except from the battlefield. A token's entry,
// an exile and a permanent's death are zone moves it never matches.
func graveyardWatchSetAside(t TriggeredAbility, emits map[EventKind]bool, entries batchEntries) bool {
	if !t.GraveyardWatch.NotFromBattlefield || entries.graveyard {
		return false
	}
	for _, k := range t.Watches {
		if emits[k] && k != EventZoneMove && k != EventMill && k != EventDiscardCard {
			return false
		}
	}
	return true
}

// leaveWatchSetAside reports whether the trigger row t, which watches an
// event kind the batch causes, can be set aside because its filter
// excludes everything the batch does (TriggeredAbility.LeaveWatch, #8617):
// leaving the battlefield is the only kind it watches that the batch
// causes, and every permanent the batch's items can take off the
// battlefield is known not to be a creature.
//
// #10346: or it sees only a permanent dying (LeaveWatch.DiesOnly), and
// every leave the batch's items make is an exile.
func leaveWatchSetAside(t TriggeredAbility, emits map[EventKind]bool, entries batchEntries) bool {
	if (!t.LeaveWatch.Creature || entries.creatureLeaves) && (!t.LeaveWatch.DiesOnly || entries.permanentDies) {
		return false
	}
	for _, k := range t.Watches {
		if emits[k] && k != EventLTB {
			return false
		}
	}
	return true
}

// leaversSetAsideLocked reports whether the trigger row t of the permanent
// c, which watches an event kind the batch causes, can be set aside because
// its leave filter excludes every creature the batch's items can take off
// the battlefield (#10216). Leaving the battlefield is the only kind it
// watches that the batch causes, every such creature is one a step names
// (batchEntries.creatureLeavers), and each is excluded:
//   - LeaveWatch.OpponentsOnly: it is controlled by a player who is not an
//     opponent of c's controller (Overseer of the Damned);
//   - LeaveWatch.YourControlOnly: it is controlled by another player than
//     c's controller (Bastion of Remembrance, #10346);
//   - LeaveWatch.Subtype: it doesn't have that creature type, with no
//     static on the board that could change types, and the row's word not
//     changed by a text change (Plague Belcher's "another Zombie").
//
// A leaver is read as it is now, before the batch resolves. An item that
// changes it, or its controller, writes it, which is an object tie.
//
// Caller must hold g.mu.
func (g *Game) leaversSetAsideLocked(t TriggeredAbility, c *Card, emits map[EventKind]bool, entries batchEntries) bool {
	w := t.LeaveWatch
	if !w.Creature || !w.OpponentsOnly && !w.YourControlOnly && w.Subtype == "" || entries.creatureLeaverUnknown {
		return false
	}
	for _, k := range t.Watches {
		if emits[k] && k != EventLTB {
			return false
		}
	}
	if w.Subtype != "" && (c.TextSubtype(w.Subtype) != w.Subtype || g.boardTypeChangesLocked().any()) {
		return false
	}
	for _, id := range entries.creatureLeavers {
		l, ok := g.LookupCardForEffect(id)
		if !ok {
			return false
		}
		excluded := w.OpponentsOnly && !g.IsOpponent(c.Controller, l.Controller) ||
			w.YourControlOnly && l.Controller != c.Controller ||
			w.Subtype != "" && !l.HasSubtype(w.Subtype)
		if !excluded {
			return false
		}
	}
	return true
}

// sacrificeWatchSetAside reports whether the trigger row t, which watches
// an event kind the batch causes, can be set aside because its sacrifice
// filter excludes everything the batch does (#9896): it sees only a
// noncreature token being sacrificed (Purpose.SacrificedNoncreatureToken,
// Bloodroot Apothecary), a sacrifice is the only kind it watches that the
// batch causes, and every permanent the batch's items can sacrifice is
// known to be a creature or a nontoken. Two Echoing Assault "sacrifice the
// token" items each sacrifice a creature token, whatever the order.
func sacrificeWatchSetAside(t TriggeredAbility, emits map[EventKind]bool, entries batchEntries) bool {
	if !t.Purpose.SacrificedNoncreatureToken || entries.noncreatureTokenSacrificed {
		return false
	}
	for _, k := range t.Watches {
		if emits[k] && k != EventSacrifice {
			return false
		}
	}
	return true
}

// graveyardMovesSetAside reports whether the trigger row t, which
// watches an event kind the batch causes, can be set aside because its
// graveyard filter excludes everything the batch does (TriggeredAbility.
// GraveyardWatch.GraveyardMovesOnly, #8403): a zone move is the only kind
// it watches that the batch causes, and every zone move the batch's items
// make is a token coming into the game or a card exiled from a library
// (#9874), neither of which is a card put into a graveyard or one leaving
// it.
func graveyardMovesSetAside(t TriggeredAbility, emits map[EventKind]bool, entries batchEntries) bool {
	if !t.GraveyardWatch.GraveyardMovesOnly || entries.cardMoves {
		return false
	}
	for _, k := range t.Watches {
		if emits[k] && k != EventZoneMove {
			return false
		}
	}
	return true
}

// playerDamageSteps are the footprint steps whose damage is dealt only to
// a player (#9896): each opponent, the item's controller, the player
// attacked, the player who drew or cast, a target the step reads only
// while it is a player, and an attacker's controller. Each refuses an
// item whose recipient isn't a player still in the game.
var playerDamageSteps = map[FootprintKind]bool{
	FootprintDamageEachOpponent: true, FootprintDamageController: true, FootprintDamageAttackedPlayer: true,
	FootprintDamageDrawer: true, FootprintDamageCaster: true, FootprintDamageTargetPlayer: true,
	FootprintEventAttackerDamagesController: true, FootprintDamageSubjectController: true,
	FootprintPayloadExiledToGraveyardDamageEachOpponent: true,
}

// damageWatchSetAside reports whether the trigger row t, which watches
// an event kind the batch causes, can be set aside because its damage
// filter excludes everything the batch does (TriggeredAbility.
// DamageWatch, #8177): it sees only combat damage, and damage being
// dealt is the only kind it watches that the batch causes. Combat damage
// is dealt only as a combat damage step's turn-based action (CR 510.2);
// a batch item resolving deals noncombat damage, whatever it is.
//
// #9896: or it sees only damage dealt to its own object
// (DamageWatch.DealtToSelfOnly), and every item of the batch deals its
// damage only to players (batchEntries.damageOnlyToPlayers).
//
// #10403: or only to players and named permanents, none of which is the
// row's object self (uuid.Nil for a row not on the battlefield). Marauding
// Raptor's 2 damage to the creature that entered can't reach Ranging
// Raptors or Hornet Nest: a damaged permanent is one object, and an entering
// one is new (CR 400.7). Damage to each creature, or to a target that is
// the watcher, still asks.
func damageWatchSetAside(t TriggeredAbility, self uuid.UUID, emits map[EventKind]bool, entries batchEntries) bool {
	toSelf := entries.damagedPermanents[self] || (self == uuid.Nil && len(entries.damagedPermanents) > 0)
	if !t.DamageWatch.CombatOnly && !(t.DamageWatch.DealtToSelfOnly && entries.damageOnlyToPlayers && !toSelf) {
		return false
	}
	for _, k := range t.Watches {
		if emits[k] && k != EventDealDamage {
			return false
		}
	}
	return true
}

// batchDealers is which objects a batch's items have deal damage, as
// their footprints describe it (trig151).
type batchDealers struct {
	// unknown is set when an item emits EventDealDamage without naming
	// the object that deals it.
	unknown bool
	by      map[uuid.UUID]bool
	// hitMax and hitUnknown are the items' triggerAccess.hitMax and
	// hitUnknown taken together (#10346).
	hitMax     int
	hitUnknown bool
}

// dealsDamageFrom records that one of the item's steps has source deal
// damage.
func (a *triggerAccess) dealsDamageFrom(source uuid.UUID) {
	if a.damageDealers == nil {
		a.damageDealers = map[uuid.UUID]bool{}
	}
	a.damageDealers[source] = true
}

// add records which objects one item has deal damage.
func (b *batchDealers) add(a *triggerAccess) {
	if a.emits[EventDealDamage] && len(a.damageDealers) == 0 {
		b.unknown = true
	}
	b.hitUnknown = b.hitUnknown || a.hitUnknown
	b.hitMax = max(b.hitMax, a.hitMax)
	for id := range a.damageDealers {
		if b.by == nil {
			b.by = map[uuid.UUID]bool{}
		}
		b.by[id] = true
	}
}

// damageBySelfSetAside reports whether the trigger row t of the permanent
// self, which watches an event kind the batch causes, can be set aside
// because it sees only damage self deals (DamageWatch.BySelf: Exalted
// Angel's "whenever this creature deals damage, you gain that much
// life"; trig151): damage is the only kind it watches that the batch
// causes, every item that deals damage names the objects that deal it,
// and none of them is self. The batch then deals no damage the row sees,
// in any order.
func damageBySelfSetAside(t TriggeredAbility, self uuid.UUID, emits map[EventKind]bool, dealers batchDealers) bool {
	if !t.DamageWatch.BySelf || dealers.unknown || dealers.by[self] {
		return false
	}
	for _, k := range t.Watches {
		if emits[k] && k != EventDealDamage {
			return false
		}
	}
	return true
}

// batchDraws is who a batch makes draw, as its footprints describe it
// (#8206).
type batchDraws struct {
	// unknown is set when an item emits EventDrawCard without saying who
	// draws.
	unknown bool
	drawers map[uuid.UUID]bool
}

// add records who one item makes draw.
func (b *batchDraws) add(a *triggerAccess) {
	n := 0
	for p, k := range a.draws {
		if k <= 0 {
			continue
		}
		n++
		if b.drawers == nil {
			b.drawers = map[uuid.UUID]bool{}
		}
		b.drawers[p] = true
	}
	if a.emits[EventDrawCard] && n == 0 {
		b.unknown = true
	}
}

// opponentDrawSetAside reports whether the trigger row t of an object
// controlled by controller, which watches an event kind the batch causes,
// can be set aside because it sees only an opponent of its controller
// drawing (Purpose.Fires is FiresOpponentDraw and not DrawerAnyPlayer:
// Underworld Dreams, Smothering Tithe, Scrawling Crawler; #8206). Spiteful
// Visions' "a player draws" declares DrawerAnyPlayer. A card being drawn is the
// only kind it watches that the batch causes, every item that draws says
// who draws, and nobody but controller does. A replacement effect on
// draws watches the draw itself, so reactorLocked finds it.
// TestOpponentDrawRowsMatchOnlyTheirFilter holds every such row to it.
func opponentDrawSetAside(t TriggeredAbility, controller uuid.UUID, emits map[EventKind]bool, drawers batchDraws) bool {
	if t.Purpose.Fires != FiresOpponentDraw || t.Purpose.DrawerAnyPlayer || drawers.unknown {
		return false
	}
	for _, k := range t.Watches {
		if emits[k] && k != EventDrawCard {
			return false
		}
	}
	for p := range drawers.drawers {
		if p != controller {
			return false
		}
	}
	return true
}

// yourDrawSetAside reports whether the trigger row t, which watches an
// event kind the batch causes, can be set aside because it sees only its
// controller's draws (TriggeredAbility.DrawWatch.YouDraw, trig161): a card
// being drawn is the only kind it watches that the batch causes, every
// item says who draws, and none of them is its controller. Detective of
// the Month's "whenever you draw your second card each turn" doesn't see
// an opponent's Skullclamp draw.
func yourDrawSetAside(t TriggeredAbility, controller uuid.UUID, emits map[EventKind]bool, drawers batchDraws) bool {
	if !t.DrawWatch.YouDraw || drawers.unknown {
		return false
	}
	for _, k := range t.Watches {
		if emits[k] && k != EventDrawCard {
			return false
		}
	}
	return !drawers.drawers[controller]
}

// miracleDrawsSetAsideLocked reports whether a miracle trigger that
// watches the kinds `watches` for `player`'s draws can be set aside for
// a batch (#10037). Miracle triggers only on the first card a player
// draws in a turn (CR 702.94a: "the first card you drew this turn"), so
// a batch whose only watched event is a card being drawn, every item of
// which says who draws, makes it trigger in no order when nobody draws
// but players other than `player` and players who have already drawn
// this turn. Spiteful Visions' extra draw on a draw step comes after the
// step's own draw (CR 504.1), so it is never anyone's first.
//
// Caller must hold g.mu.
func (g *Game) miracleDrawsSetAsideLocked(watches []EventKind, player uuid.UUID, emits map[EventKind]bool, drawers batchDraws) bool {
	if drawers.unknown {
		return false
	}
	for _, k := range watches {
		if emits[k] && k != EventDrawCard {
			return false
		}
	}
	for p := range drawers.drawers {
		if p == player && g.firstCardDrawnThisTurnLocked(p) == uuid.Nil {
			return false
		}
	}
	return true
}

// miracleInHandSetAsideLocked is miracleDrawsSetAsideLocked for a card in
// a hand (Metamorphosis Fanatic's printed miracle, #10037): the hand row
// that watches draws is only its miracle trigger, which is the owner's
// (CR 108.4), so a batch whose draws none can be the owner's first card
// this turn reaches no row of it. Any other hand row that watches draws
// keeps the card a reactor.
//
// Caller must hold g.mu.
func (g *Game) miracleInHandSetAsideLocked(c Card, zk ZoneKind, k EventKind, emits map[EventKind]bool, drawers batchDraws) bool {
	if zk != ZoneHand || k != EventDrawCard {
		return false
	}
	c.Controller = c.Owner
	found := false
	for _, t := range append(TriggersForCard(c), zoneGrantedTriggersOf(&c)...) {
		if !TriggerWatchesFromZone(t, zk) {
			continue
		}
		for _, w := range t.Watches {
			if !emits[w] {
				continue
			}
			if t.Key != MiracleTriggerLabel || !g.miracleDrawsSetAsideLocked(t.Watches, c.Owner, emits, drawers) {
				return false
			}
			found = true
		}
	}
	return found
}

// batchCounters is which objects a batch puts counters on, as its
// footprints describe it (#8208).
type batchCounters struct {
	// unknown is set when an item emits EventCounterPlaced without saying
	// what it puts counters on.
	unknown bool
	on      map[uuid.UUID]bool
	// ticks counts, by object, the items whose whole footprint is one
	// FootprintRemoveTimeCounterFromSource on that object, their own
	// source (vanishing's upkeep, #10216); others are the objects whose
	// counters any other item touches.
	ticks  map[uuid.UUID]int
	others map[uuid.UUID]bool
}

// add records what one item puts counters on.
func (b *batchCounters) add(a *triggerAccess) {
	if a.emits[EventCounterPlaced] && len(a.countersOn) == 0 {
		b.unknown = true
	}
	tick := len(a.steps) == 1 && a.steps[0].Kind == FootprintRemoveTimeCounterFromSource
	for id := range a.countersOn {
		if b.on == nil {
			b.on = map[uuid.UUID]bool{}
			b.ticks = map[uuid.UUID]int{}
			b.others = map[uuid.UUID]bool{}
		}
		b.on[id] = true
		if tick && id == a.source {
			b.ticks[id]++
		} else {
			b.others[id] = true
		}
	}
}

// inactiveReplacementSetAside reports whether the replacement r of the
// permanent c can be set aside because its designation gate
// (ReplacementEffect.ActiveWhen, ADR 0071) is off and no item in the batch
// can switch it on (#10026): an unsolved Case's "Solved —" replacement.
// Every gate this reads is a fact about c itself, so an item that leaves
// c unwritten leaves the gate as it is: no described step solves a Case,
// unlocks a door, levels a Class or makes a permanent monstrous, renowned,
// saddled or harnessed, and an item that does one of those (a Case's own
// to-solve trigger) is undescribed, which the check answers before this.
// A charge-counter gate also needs every counter the batch puts on c
// known, and a Ring-tempted gate is never set aside: the Ring tempts a
// player, not c. entries.written is nil for a batch that names no
// written objects (a trigger tax), which sets nothing aside.
func inactiveReplacementSetAside(r *ReplacementEffect, c *Card, entries batchEntries, counters batchCounters) bool {
	gate := r.ActiveWhen
	if gate.Kind == DesignationAlways || gate.Kind == DesignationRingTempted || gate.Active(*c) {
		return false
	}
	if entries.written == nil || entries.written[c.InstanceID] {
		return false
	}
	if gate.Kind == DesignationChargeCounters && (counters.unknown || counters.on[c.InstanceID]) {
		return false
	}
	return true
}

// countersOnSelfSetAside reports whether the trigger row t of the
// permanent self, which watches an event kind the batch causes, can be
// set aside because it sees only counters put on self (Purpose.Fires is
// tapSelfWatchSetAside is trig199: a row that declares TapSelfDamage
// (City of Brass) watches only its own permanent becoming tapped. A
// described step taps only the targets it writes (FootprintTapTargets,
// FootprintTapOrUntapTargets), or taps sources for mana as it pays
// (manaPaymentEvents, which always carry EventManaSpent). So a batch that
// writes nothing of that permanent and spends no mana can't tap it, and
// the row reacts to none of it.
func tapSelfWatchSetAside(t TriggeredAbility, self uuid.UUID, emits map[EventKind]bool, entries batchEntries) bool {
	if t.TapSelfDamage <= 0 || len(t.Watches) != 1 || t.Watches[0] != EventTapCard {
		return false
	}
	if emits[EventManaSpent] || emits[EventManaAbilityActivated] || emits[EventManaAdded] {
		return false
	}
	return !entries.written[self]
}

// FiresCountersOnSelf: Exemplar of Light's "whenever you put one or more
// +1/+1 counters on this creature"; #8208): a counter being put is the
// only kind it watches that the batch causes, every item that puts
// counters says on what, and none is self. A row that declares
// CounterWatch.OnSelf (#8477) is read the same way.
// TestCountersOnSelfRowsMatchOnlyTheirFilter and
// TestCounterWatchRowsMatchOnlyTheirOwnObject hold every such row to it.
func countersOnSelfSetAside(t TriggeredAbility, self uuid.UUID, emits map[EventKind]bool, counters batchCounters) bool {
	if (t.Purpose.Fires != FiresCountersOnSelf && !t.CounterWatch.OnSelf) || counters.unknown || counters.on[self] {
		return false
	}
	for _, k := range t.Watches {
		if emits[k] && k != EventCounterPlaced {
			return false
		}
	}
	return true
}

// lastCounterRemovedSetAside reports whether the trigger row t of the
// permanent c, which watches an event kind the batch causes, can be set
// aside because it sees only the last time counter removed from c
// (CounterWatch.LastRemoved, vanishing's sacrifice, #10216): a counter
// event is the only kind it watches that the batch causes, every item
// that touches counters says on what, the only items touching c's are
// vanishing's upkeep removals, and c holds more time counters than they
// take between them.
func lastCounterRemovedSetAside(t TriggeredAbility, c *Card, emits map[EventKind]bool, counters batchCounters) bool {
	if !t.CounterWatch.OnSelf || t.CounterWatch.LastRemoved != CounterTime || counters.unknown || counters.others[c.InstanceID] {
		return false
	}
	if c.Counters[CounterTime] <= counters.ticks[c.InstanceID] {
		return false
	}
	for _, k := range t.Watches {
		if emits[k] && k != EventCounterPlaced {
			return false
		}
	}
	return true
}

// boardChangesTypesLocked reports whether a static ability on the
// battlefield or an emblem could give a token entering the battlefield
// a card type it was not printed with: a layer-4 type change (CR
// 613.1d; Life and Limb makes every Saproling a Forest land) or a
// layer-1 copy effect (CR 613.1a). A static declaring SelfOnly is read
// past: it applies to no object but its own source (#8383).
// A continuing effect locks in the objects it applies to before the
// token exists (CR 611.2c), and one that does not is a scoped effect
// that makes the board opaque already.
//
// Caller must hold g.mu.
func (g *Game) boardChangesTypesLocked() bool {
	return g.boardTypeChangesLocked().any()
}

// boardTypeChange is what the statics on the board could do to the type
// line of a token entering the battlefield (boardTypeChangesLocked):
// give it a card type or supertype it was not printed with, or only a
// subtype (StaticAbility.SubtypesOnly, #8530). A token that gains only a
// subtype is still the land, creature or neither it was printed as.
type boardTypeChange struct {
	cardTypes, subtypes bool
	// openSubtypes is set when a static that could give a subtype doesn't
	// say which (SubtypesOnly); adds is what the AddsSubtypes statics
	// list, when every subtype-giving static on the board declares one
	// (#10321).
	openSubtypes bool
	adds         []string
	// zeroManaValue is the same reading without the statics that reach
	// only objects of a mana value above 0 (StaticAbility.MinManaValue,
	// #10321), for an entering token known to have no mana cost. Nil when
	// the board has none.
	zeroManaValue *boardTypeChange
}

// forEntry is tc for the entering permanent e: without the statics that
// can't reach it when it is known to have no mana cost (#10321).
func (tc boardTypeChange) forEntry(e footprintEntry) boardTypeChange {
	if e.noManaCost && e.token && tc.zeroManaValue != nil {
		return *tc.zeroManaValue
	}
	return tc
}

// any reports whether the token's type line could change at all.
func (tc boardTypeChange) any() bool { return tc.cardTypes || tc.subtypes }

// mayGive reports whether a static on the board could give an entering
// token one of these subtypes: any static that changes card types, or
// one that adds subtypes without naming them, could; an AddsSubtypes
// static only gives the ones it lists (#10321). Gourmand's Talent's Food
// is no Rat for Sword of the Squeak.
func (tc boardTypeChange) mayGive(subtypes []string) bool {
	if tc.cardTypes || tc.openSubtypes {
		return true
	}
	for _, s := range tc.adds {
		for _, w := range subtypes {
			if strings.EqualFold(s, w) {
				return true
			}
		}
	}
	return false
}

// boardTypeChangesLocked is boardChangesTypesLocked split by what the
// statics change: a SubtypesOnly static (Dryad of the Ilysian Grove's
// basic land types, #8530) or an AddsSubtypes one (Gourmand's Talent's
// Foods, #10321) sets subtypes and never cardTypes.
//
// Caller must hold g.mu.
func (g *Game) boardTypeChangesLocked() boardTypeChange {
	tc, skipped := g.boardTypeChangesSkippingLocked(false)
	if skipped {
		zero, _ := g.boardTypeChangesSkippingLocked(true)
		tc.zeroManaValue = &zero
	}
	return tc
}

// boardTypeChangesSkippingLocked is boardTypeChangesLocked's reading, with
// zeroManaValue leaving out the statics that declare a MinManaValue. It
// reports whether the board has any such static that changes types.
//
// Caller must hold g.mu.
func (g *Game) boardTypeChangesSkippingLocked(zeroManaValue bool) (boardTypeChange, bool) {
	var tc boardTypeChange
	skipped := false
	zones := []*Zone{g.Battlefield}
	for _, p := range g.Seats {
		if p != nil {
			zones = append(zones, p.Emblems)
		}
	}
	for _, z := range zones {
		if z == nil {
			continue
		}
		for i := range z.Cards {
			key := catalogAbilityKeyOf(&z.Cards[i])
			d := catalogDef(key)
			// The Ring makes its owner's Ring-bearer legendary (CR
			// 701.54c). A permanent that enters is a new object, and no
			// player chose it (CR 400.7), so it is never the Ring-bearer.
			if d == nil || key == RingEmblemKey {
				continue
			}
			for _, st := range d.Static {
				// A static that applies only to its own source (a
				// God's own type removal, #8383) never reaches a token
				// that enters: that token is a new object.
				if st.SelfOnly {
					continue
				}
				// One that needs a counter the entering object can't
				// carry never reaches it either (#10321).
				if st.OnlyWithCounter != "" && !g.boardMayAddEntryCounterLocked(st.OnlyWithCounter) {
					continue
				}
				if st.MinManaValue > 0 && (st.Layer == Layer4Type || st.Layer == Layer1Copy) {
					// It reaches no object of mana value 0 (#10321).
					skipped = true
					if zeroManaValue {
						continue
					}
				}
				switch {
				case st.Layer == Layer4Type && st.SubtypesOnly:
					tc.subtypes, tc.openSubtypes = true, true
				case st.Layer == Layer4Type && len(st.AddsSubtypes) > 0:
					tc.subtypes = true
					tc.adds = append(tc.adds, st.AddsSubtypes...)
				case st.Layer == Layer4Type || st.Layer == Layer1Copy:
					tc.cardTypes = true
					if skipped || zeroManaValue {
						// Keep reading: a MinManaValue static seen
						// later still has to be reported.
						continue
					}
					return tc, skipped
				}
			}
		}
	}
	return tc, skipped
}

// boardMayAddEntryCounterLocked reports whether a replacement on the
// battlefield could make a permanent enter with a counter of this kind
// (CR 614.1c, #10321): one that declares no modification, or one that
// makes an entry enter with that kind of counter, other than an
// entry-only one, which changes only its own object's entry.
//
// Caller must hold g.mu.
func (g *Game) boardMayAddEntryCounterLocked(kind string) bool {
	if g.Battlefield == nil || CatalogReplacements == nil {
		return false
	}
	for i := range g.Battlefield.Cards {
		for _, r := range CatalogReplacements(catalogAbilityKeyOf(&g.Battlefield.Cards[i])) {
			if r.EntryOnly {
				continue
			}
			if !r.Modification.Declared() || (r.Modification.entersWithCounters() && r.Modification.counter == kind) {
				return true
			}
		}
	}
	return false
}

// writtenObjectsRippleLocked reports whether changing one of the
// written objects reaches past it: a delayed trigger, an "until"
// return or a continuing effect's duration that names it, or another
// card that records it (exiled with it, paired with it, attached to
// it). Read by walking those records for the object's ID, which is
// blunt on purpose: a record the check has never heard of still counts.
//
// Caller must hold g.mu.
func (g *Game) writtenObjectsRippleLocked(written map[uuid.UUID]bool) bool {
	if len(written) == 0 {
		return false
	}
	seen := map[uintptr]bool{}
	for _, dt := range g.DelayedTriggers {
		if dt != nil && dt.Body.Key() == GoadEndsBody {
			// It does nothing to the creatures it lists
			// (EndsOnlyExpiredGoads), so it follows none of them (#8489).
			continue
		}
		if dt != nil && mentionsAnyID(reflect.ValueOf(dt), written, seen) {
			return true
		}
	}
	for i := range g.ScopedEffects {
		if pinnedExileInsteadRecord(&g.ScopedEffects[i]) || selfPinnedWhileOnBattlefieldRecord(&g.ScopedEffects[i]) {
			continue
		}
		if mentionsAnyID(reflect.ValueOf(g.ScopedEffects[i].Duration), written, seen) {
			return true
		}
	}
	zones := []*Zone{g.Battlefield, g.Exile}
	for _, p := range g.Seats {
		if p != nil {
			zones = append(zones, p.Graveyard, p.Command)
		}
	}
	for _, z := range zones {
		if z == nil {
			continue
		}
		for i := range z.Cards {
			c := &z.Cards[i]
			if written[c.InstanceID] {
				continue
			}
			if cardMentionsAnyID(c, written, seen, fixedPumpAttachmentLocked(c)) {
				return true
			}
		}
	}
	return false
}

// recordOnlyCardFields are the Card fields that only record damage
// already dealt: whom the card has dealt damage to, and which sources
// dealt the damage marked on it. Such a record names an object without
// following it: changing the object, or moving it, neither changes the
// record nor lets the record change anything (what reads one is an effect
// the check cannot describe, or a rules slot that makes the board opaque).
// So it is no ripple. Before #7455 a creature that had once attacked Ral,
// Crackling Wit made every later loyalty counter on him ask.
//
// A block assignment is the same (#8683): BlockingTarget and AlsoBlocking
// name the attackers a creature blocks, and pumping one of them, putting a
// counter on it or even moving it changes nothing the assignment does
// between two resolutions. Whatever reads who blocks whom (rampage's
// count, Gang of Elk's) declares that read itself. Before this, every batch of two
// different items that touched a blocked attacker asked, because the
// creature blocking it named it: two bushido triggers of attackers, or a
// "whenever this becomes blocked" pump beside another trigger.
var recordOnlyCardFields = map[string]bool{"DealtDamageThisGame": true, "MarkedBySource": true,
	"BlockingTarget": true, "AlsoBlocking": true}

// cardMentionsAnyID is mentionsAnyID over a card's fields, less
// recordOnlyCardFields, and less AttachedTo when skipAttached is set.
func cardMentionsAnyID(c *Card, ids map[uuid.UUID]bool, seen map[uintptr]bool, skipAttached bool) bool {
	v := reflect.ValueOf(c).Elem()
	ty := v.Type()
	for i := 0; i < v.NumField(); i++ {
		name := ty.Field(i).Name
		if recordOnlyCardFields[name] || skipAttached && name == "AttachedTo" {
			continue
		}
		if mentionsAnyID(v.Field(i), ids, seen) {
			return true
		}
	}
	return false
}

// rulesAttachedToLocked reports whether something attached to the object
// bears rules: any attachment but a fixedPumpAttachmentLocked one, whose
// fixed pump of its host is all it does to it (#8498).
//
// Caller must hold g.mu.
func (g *Game) rulesAttachedToLocked(id uuid.UUID) bool {
	if g.Battlefield == nil {
		return false
	}
	for i := range g.Battlefield.Cards {
		if c := &g.Battlefield.Cards[i]; c.AttachedTo.ID == id && !fixedPumpAttachmentLocked(c) {
			return true
		}
	}
	return false
}

// fixedPumpAttachmentLocked reports an attachment whose link to its host
// is no ripple (#8498): every static of its own is a fixed pump of that
// host (FixedPT: Bloodforged Battle-Axe's "equipped creature gets +2/+0",
// whose output a counter, a pump or a tap of the host doesn't change),
// and nothing else of its definition bears rules. Its triggers watch
// events, which the reactor rule reads, and its activated abilities are
// no item's. A granted or borrowed ability, or text the engine leaves to
// the table, keeps the link a ripple.
//
// Caller must hold g.mu.
func fixedPumpAttachmentLocked(c *Card) bool {
	if c.AttachedTo.ID == uuid.Nil || len(c.GrantedAbilities) > 0 || len(layeredGrants(c)) > 0 || len(layeredBorrows(c)) > 0 || Unimplemented(*c) {
		return false
	}
	d := catalogDef(catalogAbilityKeyOf(c))
	if d == nil {
		return false
	}
	for i := range d.Static {
		if st := &d.Static[i]; !st.FixedPT || st.RemovesAbilities || st.Layer != Layer7PT {
			return false
		}
	}
	rest := *d
	rest.Static, rest.Triggered = nil, nil
	global, own := defBearsRules(&rest)
	return !global && !own
}

var independenceUUIDType = reflect.TypeOf(uuid.UUID{})

// mentionsAnyID walks v for a uuid.UUID in ids. Functions and channels
// are not walked; each pointer is walked once.
func mentionsAnyID(v reflect.Value, ids map[uuid.UUID]bool, seen map[uintptr]bool) bool {
	switch v.Kind() {
	case reflect.Pointer:
		if v.IsNil() {
			return false
		}
		if p := v.Pointer(); seen[p] {
			return false
		} else {
			seen[p] = true
		}
		return mentionsAnyID(v.Elem(), ids, seen)
	case reflect.Interface:
		if v.IsNil() {
			return false
		}
		return mentionsAnyID(v.Elem(), ids, seen)
	case reflect.Struct:
		for i := 0; i < v.NumField(); i++ {
			if mentionsAnyID(v.Field(i), ids, seen) {
				return true
			}
		}
	case reflect.Array:
		if v.Type() == independenceUUIDType {
			var id uuid.UUID
			for i := range id {
				id[i] = byte(v.Index(i).Uint())
			}
			return ids[id]
		}
		if v.Type().Elem().Kind() == reflect.Uint8 {
			return false
		}
		for i := 0; i < v.Len(); i++ {
			if mentionsAnyID(v.Index(i), ids, seen) {
				return true
			}
		}
	case reflect.Slice:
		if v.Type().Elem().Kind() == reflect.Uint8 {
			return false
		}
		for i := 0; i < v.Len(); i++ {
			if mentionsAnyID(v.Index(i), ids, seen) {
				return true
			}
		}
	case reflect.Map:
		it := v.MapRange()
		for it.Next() {
			if mentionsAnyID(it.Key(), ids, seen) || mentionsAnyID(it.Value(), ids, seen) {
				return true
			}
		}
	}
	return false
}

// defFieldClass is how one CardDef slot bears on the independence
// check.
type defFieldClass uint8

const (
	// defFieldInert: the slot cannot change what a footprint step does
	// as it resolves (casting, costs, combat, mana, the untap step).
	defFieldInert defFieldClass = iota + 1
	// defFieldReactor: read by somethingReactsLocked (triggers,
	// replacement effects) rather than here.
	defFieldReactor
	// defFieldOwnRules: the slot changes the game while its permanent
	// is there (a static ability, a trigger doubler), so changing that
	// permanent changes the rules the other items resolve under.
	defFieldOwnRules
	// defFieldRules: a rule a footprint step obeys as it resolves
	// ("can't gain life", "damage can't be prevented", a player's
	// hexproof, "can't lose"). Its presence anywhere makes the board
	// opaque: its own condition could read what an item writes.
	defFieldRules
)

// cardDefFieldClass classifies every CardDef slot. A slot missing from
// the map counts as defFieldRules, and
// TestEveryCardDefSlotHasAnIndependenceClass fails until it is added.
var cardDefFieldClass = map[string]defFieldClass{
	"Resolve": defFieldInert, "ResumeResolve": defFieldInert, "AsEnters": defFieldInert, "AsEntersOthers": defFieldInert, "AsAnotherEnters": defFieldInert, "AsTransformsInto": defFieldInert, "AsAttached": defFieldInert,
	// HiddenAgenda (ADR 0227) is read once, as a conspiracy goes into the command zone.
	// StartingPlayer (Power Play) is read once, as the deal begins.
	"StartingLoyalty": defFieldInert, "BattleDefense": defFieldInert, "HiddenAgenda": defFieldInert, "StartingPlayer": defFieldInert,
	// StartInOpeningHand (S7-06, Rift) is read once, as the deal begins.
	"StartInOpeningHand": defFieldInert,
	// VanguardRequirement (S7-20) is read once, as the vanguards are dealt.
	"VanguardRequirement": defFieldInert,
	// HasIntensity / StartingIntensity (S7-14) are numbers an effect reads.
	"HasIntensity": defFieldInert, "StartingIntensity": defFieldInert,
	// Pregame (ADR 0227's 2026-11-30 amendment) is read as the deal begins,
	// and so is BeginInGraveyard (S7-12, Buried Ogre).
	// DamageCountsAsYourCommanderDamage (S10-20) changes what damage the
	// permanent deals does to a commander tally while it is there.
	"DamageCountsAsYourCommanderDamage": defFieldOwnRules,
	"Pregame":                           defFieldInert, "Rank": defFieldInert, "BeginInGraveyard": defFieldInert,
	// DraftPregameExile (#6102) is read once, as the deal begins.
	"DraftPregameExile": defFieldInert,
	"TargetMode":        defFieldInert, "Targets": defFieldInert, "ReturnedAura": defFieldInert, "Modes": defFieldInert,
	"Purpose": defFieldInert, "ManaAbilities": defFieldInert, "Activated": defFieldInert,
	"EntersWithCountersFromCast": defFieldInert, "PrintedKeywords": defFieldInert,
	"ManaTriggers": defFieldInert, "AdditionalCost": defFieldInert,
	"OptionalCosts": defFieldInert, "AlternativeCosts": defFieldInert,
	"TapCost": defFieldInert, "Delve": defFieldInert, "CantSpendMana": defFieldInert, "Splice": defFieldInert, "SpendOnly": defFieldInert,
	"SpendOnlySources": defFieldInert, "VariableTargetCounts": defFieldInert, "SpellsYouCastHaveDelve": defFieldInert, "FirstSpellHasAssist": defFieldInert, "JumpStartSpellsArentExiled": defFieldInert, "CastableFromLibraryTop": defFieldInert, "AsYouCascadePutALand": defFieldInert, "SplitSecondGrants": defFieldInert, "SplitSecondIfKicked": defFieldInert, "ActivatesOpponentsArtifacts": defFieldInert, "PlayersCantCommitCrimes": defFieldInert, "CantAttackWithOddNumber": defFieldInert, "GrantedOptionalCosts": defFieldInert, "GrantedTapCosts": defFieldInert,
	"CostModifiers": defFieldInert, "SelfCostModifiers": defFieldInert, "SelfAlternativeCosts": defFieldInert, "SelfOptionalCosts": defFieldInert,
	"ExhaustPermissions": defFieldInert, "BoastLimits": defFieldInert, "PowerUpExtras": defFieldInert,
	"AttackTaxes": defFieldInert, "BlockTaxes": defFieldInert, "EquipCostAlternatives": defFieldInert, "CyclingCostAlternatives": defFieldInert, "UnearthCostAlternatives": defFieldInert, "TargetTaxes": defFieldInert, "ImposedSacrifices": defFieldInert, "LifePerTarget": defFieldInert, "BlockRules": defFieldInert, "AttackLimits": defFieldInert,
	"ExertOnAttack": defFieldInert, "CastableZones": defFieldInert, "CastableZonesIf": defFieldInert, "CastWhileSearchingLibrary": defFieldInert, "SearchAdmitsSelf": defFieldInert, "CastsOnlyFromGraveyard": defFieldInert, "LandPlayPaysManaCost": defFieldInert, "LandCommander": defFieldInert, "CantSpendManaToCast": defFieldInert, "CantBecomeNight": defFieldInert,
	// BedtimeStory moves a Saga's lore counter to a turn-based action at the end step.
	"BedtimeStory":   defFieldInert,
	"SpecialActions": defFieldInert, "SpecialActionGrants": defFieldInert, "ChooseOneOrMoreModes": defFieldInert,
	"UntapStep": defFieldInert, "UntapStepRestrictions": defFieldInert, "ForetellOnAnyTurn": defFieldInert, "UntapCounterRemovals": defFieldInert,
	"CounterRemovalLocks": defFieldInert, "UntapCaps": defFieldInert,
	"UntapOptOuts": defFieldInert, "UntapTypeChoices": defFieldInert, "TurnSkipOffers": defFieldInert, "DrawStep": defFieldInert,
	"CastCondition": defFieldInert, "CastConditionLabel": defFieldInert,
	"CastRestrictions": defFieldInert, "LandPlayRestrictions": defFieldInert, "IgnorableEffect": defFieldInert,
	"TurnFaceUpRestrictions": defFieldInert,
	"EntryRestrictions":      defFieldInert,
	"ActivationRestrictions": defFieldInert, "ActivationTimings": defFieldInert,
	"CantBeCountered": defFieldInert, "CantBeCounteredIf": defFieldInert, "CantBeCopied": defFieldInert,
	"FlashWithCleanupSacrifice": defFieldInert, "FlashIf": defFieldInert, "CastTimeValues": defFieldInert, "ChoosesCreatureTypeAsCast": defFieldInert,
	"SpellDamageCantBePrevented": defFieldInert, "SpellsCantBeCountered": defFieldInert,
	"HandSize": defFieldInert, "ManaPool": defFieldInert, "PoisonTolerance": defFieldInert, "SpeedUncapped": defFieldInert,
	"CreaturesKeepDamageThroughCleanup": defFieldInert, "OpponentsCreaturesKeepDamageThroughCleanup": defFieldInert, "DamageStaysThroughCleanup": defFieldInert, "AnyColorSpend": defFieldInert, "CastAs": defFieldInert, "TokenTreatments": defFieldInert, "LoyaltyTwiceEachTurn": defFieldInert, "YourPlaneswalkersLoyaltyTwiceEachTurn": defFieldInert, "YourPlaneswalkersLoyaltyTwiceWhileEnteredThisTurn": defFieldInert, "YouAssignAttackersDamage": defFieldInert, "UnblockedAssignsToACreature": defFieldInert, "DividesAmongDefender": defFieldInert, "ActivateAsThoughHaste": defFieldInert, "ActivateAsThoughHasteOthers": defFieldInert,
	// #6233: the permanent's whole text follows its controller's graveyard, which an item can write.
	"FullTextOfTopGraveyardCreature": defFieldOwnRules,
	// S9-10: the enchanted permanent's whole copiable values follow the Aura.
	"EnchantedIsCopyOf": defFieldOwnRules,
	// ADR 0146: an extra vote changes how a vote resolves while its
	// permanent is there.
	"ExtraVote": defFieldOwnRules,
	// #3140: CR 701.55c, the count a villainous choice is faced.
	"OpponentsFaceVillainousChoicesAgain": defFieldOwnRules,
	// S11-15: The Fact Checker turns its controller's guesses into a
	// choice of outcome while its permanent is there.
	"ChoosesGuessOutcome": defFieldOwnRules,
	// S11-15: B.F.M.'s two-card cast is read as the card is cast and as
	// it would enter, never by an item's resolution.
	"CastsTogetherWith": defFieldInert, "CastsTogetherTypeLine": defFieldInert,
	// #3998: Opposition Agent controls an opponent's search and exiles
	// what it finds while its permanent is there.
	"ControlsOpponentsSearches": defFieldOwnRules,
	// #6090: Aven Mindcensor narrows an opponent's search to the top of
	// the library while its permanent is there.
	"OpponentsSearchTopN": defFieldOwnRules,
	// S82 older sets (#5462): Stranglehold stops an opponent's library
	// searches while its permanent is there.
	"OpponentsCantSearchLibraries": defFieldOwnRules,
	// #6247: Leonin Arbiter's, the same rule for every player.
	"PlayersCantSearchLibraries": defFieldOwnRules,
	// S82 older sets (#5462): Invasion Plans hands the block declaration
	// to the attacking player while its permanent is there.
	"AttackingPlayerChoosesBlocks": defFieldOwnRules,
	// Ashiok, Dream Render: an opponent's spell or ability can't make
	// its controller search their library while its permanent is there.
	"OpponentsCantCauseSearch": defFieldOwnRules,
	// #6089: River Song changes which card its controller's draws take
	// while its permanent is there.
	"DrawsFromBottom": defFieldOwnRules,
	// S82 (#6479): Heart of a Duelist lets its controller pick which card
	// of their library each draw takes while its permanent is there.
	"DrawsFromAnywhere": defFieldOwnRules,
	// #5846: an Equipment's "can be attached only to …" (Konda's Banner)
	// decides what another item's attach step does and when CR 704.5n
	// unattaches it, while its permanent is there.
	"AttachOnlyTo": defFieldOwnRules,
	"LifeForMana":  defFieldInert, "Emblem": defFieldInert, "TokenText": defFieldInert, "PrintedAbilityRows": defFieldInert,
	"GrantedReplacements": defFieldInert, // a grant bundle's own slot: merged into the composite's Replacements (copy_grants.go)
	"GrantText":           defFieldInert, "MergedComponent": defFieldInert, "AugmentTrigger": defFieldInert, "AugmentActivated": defFieldInert, "AugmentText": defFieldInert, "MadnessLife": defFieldInert, "LoyaltyCostAdd": defFieldInert, "LoyaltyCostAddSubtype": defFieldInert, "PromotesCommanderPartner": defFieldInert, "SetInMotionChoosesOpponent": defFieldInert, "CommanderTaxInLife": defFieldInert, "OpponentCommanderDamageMultiplier": defFieldInert, "OldCompanion": defFieldInert, "SecretCommanders": defFieldInert, "ChosenPlayerCommanderLimit": defFieldInert, "XMatters": defFieldInert, "XCeiling": defFieldInert, "XFloor": defFieldInert, "DefinedX": defFieldInert,
	"WantsDistinctColors": defFieldInert, "WantsManaFrom": defFieldInert, "WantsColors": defFieldInert, "WantsColorCount": defFieldInert, "ReadsManaSpent": defFieldInert,
	"AdditionalLandPlays": defFieldInert, "ConditionalLandPlays": defFieldInert, "CastPermissions": defFieldInert,
	"GatedCastPermissions": defFieldInert, "CastTimings": defFieldInert,
	"GrantedAlternativeCosts": defFieldInert, "OpeningHand": defFieldInert, "ChoosesCommanderColor": defFieldInert, "MulliganExileHand": defFieldInert, "MulliganRevealLookTop": defFieldInert, "ReverseMiracleCost": defFieldInert, "ScrycastCost": defFieldInert,
	"LibraryTopVisible": defFieldInert, "LibraryTopVisibleWhen": defFieldInert, "LibraryTopVisibleIf": defFieldInert, "HandsRevealed": defFieldInert, "RevealsChosenPlayersDraws": defFieldInert, "RevealsEveryPlayersDraws": defFieldInert, "AttackOnlyNearestOpponentInChosenDirection": defFieldInert, "LooksAtFaceDownCreatures": defFieldInert, "InvertsUntilEndOfTurnPumps": defFieldInert, "PowerPerShorterCreature": defFieldInert, "OpponentsCantRemovePoisonCounters": defFieldInert, "DiscardByOpponent": defFieldInert, "DiscardByOpponentForHand": defFieldInert,
	// PrintedColorless (Ghostfire) is a colour CDA read into the printed baseline.
	"PrintedColorless": defFieldInert,
	// TeachCost is read as the spell resolves and by the taught creature's grant (teach.go).
	"TeachCost": defFieldInert,
	// GraveyardManaValue (Irrefutable Evidence, S82 S9-20) is a mana value
	// read of a card in a graveyard; it triggers nothing.
	"GraveyardManaValue": defFieldInert,
	// EntryForms (Primal Clay) is read as the as-enters answer lands.
	"EntryForms": defFieldInert,

	"Triggered": defFieldReactor, "Replacements": defFieldOwnRules,

	"Static": defFieldOwnRules, "TriggerDoublers": defFieldOwnRules,
	"TriggerSuppressors": defFieldOwnRules,

	"HexproofBypasses": defFieldRules, "WardSuppressions": defFieldRules,
	"TargetingRestrictions": defFieldRules, "PlayerKeywords": defFieldRules,
	"PlayerKeywordsIf":      defFieldRules,
	"PlayerLifeTotalLocked": defFieldRules, "DamageCantBePrevented": defFieldRules,
	"CantGainLife": defFieldRules, "PlayersCantBecomeMonarch": defFieldRules, "DrawLimits": defFieldRules, "VentureLimits": defFieldRules, "DamageAsThough": defFieldRules,
	"LegendRuleExemptions": defFieldRules, "ZeroLoyaltyExemptions": defFieldRules, "DamageLastLoyalty": defFieldRules,
	"OpponentEffectProtections": defFieldRules, "TriggerTokenProtections": defFieldRules, "GameEndGates": defFieldRules, "CoinFlipRules": defFieldRules,
	"DealtDamageCantBeRegenerated": defFieldRules, "SingleSourceLethalOnly": defFieldRules, "PlayerLifeFloorOne": defFieldRules, "PlayerLifeFloorOneIfCreature": defFieldRules,
	"GameActionReplacements": defFieldRules, "DiceModifiers": defFieldRules,
}

// combatDamageOnly reports "can't be prevented" statics that each cover
// only combat damage (Frenzied Baloth; Questing Beast's, for creatures
// its controller controls). Combat damage is dealt only in the combat
// damage step, by attacking and blocking creatures; the damage a
// resolving trigger deals is noncombat damage. So such a static changes
// nothing an item of a trigger batch does, and the check reads past it
// (#8682).
func combatDamageOnly(sts []UnpreventableDamageStatic) bool {
	for i := range sts {
		if sts[i].Scope != UnpreventableCombat && sts[i].Scope != UnpreventableCombatByYourCreatures {
			return false
		}
	}
	return len(sts) > 0
}

// defBearsRules reports whether a definition has a rules slot set
// (global: the board is opaque) or an own-rules slot set (own: changing
// this permanent changes the rules).
func defBearsRules(d *CardDef) (global, own bool) {
	v := reflect.ValueOf(d).Elem()
	ty := v.Type()
	for i := 0; i < v.NumField(); i++ {
		f := ty.Field(i)
		if !f.IsExported() || v.Field(i).IsZero() {
			continue
		}
		if f.Name == "DamageCantBePrevented" && combatDamageOnly(d.DamageCantBePrevented) {
			continue
		}
		switch class, ok := cardDefFieldClass[f.Name]; {
		case !ok || class == defFieldRules:
			global = true
		case class == defFieldOwnRules:
			own = true
		}
	}
	return global, own
}

// addTokenCopyOfLocked reads a FootprintCreateTokenCopyOfSource or
// FootprintCreateTokenCopyOfTarget step into a: the token copy of the
// permanent of that t makes (offspring's of t's source, #8488; Satya's of
// t's target, tapped and attacking, #8489). The copy is read off the
// original's copiable values as the item would read them now
// (TokenCopySourceForEffect). It refuses an original the check can't
// see the copy of: one gone, face down, a transforming card, one whose
// copiable values carry a granted or removed ability, one whose text the
// engine leaves to the table, and one whose definition holds anything
// but what FootprintCreateTokenCopyOfSource allows. A legendary one is
// refused too: the legend rule then puts one of the two into a graveyard,
// its controller's choice (CR 704.5j), right after the token enters.
//
// Caller must hold g.mu.
func (g *Game) addTokenCopyOfLocked(a *triggerAccess, t *StackItem, of uuid.UUID, tappedAttacking bool) bool {
	return g.addTokenCopyOfExceptLocked(a, t, of, tappedAttacking, false)
}

// addTokenCopyOfExceptLocked is addTokenCopyOfLocked for a copy that may be
// made "except it isn't legendary" (Miirym, Sentinel Wyrm, #9992): with
// notLegendary a legendary original is read as its copy without the
// supertype, so no legend rule choice follows the token's entry.
//
// Caller must hold g.mu.
func (g *Game) addTokenCopyOfExceptLocked(a *triggerAccess, t *StackItem, of uuid.UUID, tappedAttacking, notLegendary bool) bool {
	src, ok := g.TokenCopySourceForEffect(of)
	if !ok || src.IsLegendary() && !notLegendary || src.FaceDown || src.Layout == LayoutTransform || len(src.GrantedAbilities) > 0 || len(src.CopyLostAbilities) > 0 {
		return false
	}
	// The copy's copiable values come from the original.
	a.reads[of] = true
	typeLine := src.TypeLine
	if notLegendary {
		typeLine = typeLineWithoutLegendary(typeLine)
	}
	entry := footprintEntry{controller: t.Controller, nonland: footprintTemplateNonland(src), typeLine: typeLine,
		changeling: templateHasChangeling(Card{Keywords: src.Keywords}), token: true, attacking: tappedAttacking}
	folded, ok := g.addTokenCopyLocked(a, t, src, entry, of == t.SourceCardID)
	a.folded = append(a.folded, folded...)
	if d := catalogDef(catalogKeyOf(&src)); footprintReveals(folded) || (d != nil && d.AsEnters != nil) {
		a.copyReveals = true
	}
	return ok
}

// addTokenCopyLocked reads a token that is a copy of src, whose entry is
// entry, into a, and returns the steps of its "When this enters" rows it
// folded in. It refuses a copy whose text the engine leaves to the table,
// and one whose definition holds anything but what
// FootprintCreateTokenCopyOfSource allows.
//
// tokenOfSource is set for a token created as a copy of the item's source
// permanent. Only such a token may bring keyword statics
// (arrivingKeywordStatics) or an OnlyIfCast row, which it never fires. A
// copy of a spell (addCopyTriggeringSpellLocked) copies the costs paid for
// it, so that row can fire there, and the static has not been shown safe
// for it: both are refused.
//
// Caller must hold g.mu.
func (g *Game) addTokenCopyLocked(a *triggerAccess, t *StackItem, src Card, entry footprintEntry, tokenOfSource bool) ([]FootprintStep, bool) {
	tmpl := Card{OracleID: src.OracleID, TokenKey: src.TokenKey, Name: src.Name, TypeLine: src.TypeLine}
	if Unimplemented(tmpl) {
		return nil, false
	}
	key := catalogKeyOf(&tmpl)
	var folded []FootprintStep
	if d := catalogDef(key); d != nil {
		rest := *d
		rest.Triggered = nil
		if len(rest.Replacements) > 0 && allEntryOnly(rest.Replacements) {
			// Its own entry's replacement ("enters with N counters")
			// applies to that entry alone, as objectInertLocked reads it.
			rest.Replacements = nil
		}
		rest.Static = staticsBesidesUnattachedPumps(src, rest.Static)
		if tokenOfSource && arrivingKeywordStatics(rest.Static) {
			rest.Static = nil
			a.keywordStatic = true
		}
		if len(rest.Static) > 0 && allStaticsGrantOnlyActivated(rest.Static) {
			rest.Static = nil
			a.pumpRules = true
		}
		if tokenOfSource && len(rest.Static) > 0 && allSelfGrowingWithPermanents(rest.Static) {
			rest.Static = nil
			a.growingCopy = true
		}
		if global, own := defBearsRules(&rest); global || own {
			return nil, false
		}
		for i := range d.Triggered {
			r := &d.Triggered[i]
			switch {
			case r.Enters && len(r.Footprint) == 1 && r.Footprint[0].OnlyIfCast:
				if !tokenOfSource {
					return nil, false
				}
				// Printed offspring: the token was not cast.
			case commandZoneOnlyRow(r):
				// It triggers only from the command zone, where a token
				// never is (token_copy_command_rows.go, #8616).
			case tokenRowOnlyOwnDeath(r):
				for _, k := range r.Watches {
					a.tokenWatches[k] = true
				}
			case r.Enters && r.State == "" && r.Build == nil && r.Targets == nil && r.Modes == nil && r.OptionalPrompt == nil && len(r.Footprint) > 0:
				for _, s := range r.Footprint {
					if !foldableTokenEntryStep(s) {
						return nil, false
					}
				}
				folded = append(folded, r.Footprint...)
			case r.State == "" && len(r.Watches) > 0 && battlefieldRow(r):
				// Any other row of the copy's watches its events from the
				// battlefield: read as a token keyword trigger is, it
				// reacts to the batch only through an event it watches.
				// An entry it watches through a declared filter is read
				// against what the batch puts onto the battlefield (#8708).
				filtered := r.EntryWatch.Declared()
				if filtered {
					a.tokenEntryRows = append(a.tokenEntryRows, *r)
				}
				// A row that sees only combat damage sees none of the
				// batch's (damageWatchSetAside, #8742).
				for _, k := range r.Watches {
					if filtered && k == EventETB || k == EventDealDamage && r.DamageWatch.CombatOnly {
						continue
					}
					a.tokenWatches[k] = true
				}
			default:
				return nil, false
			}
		}
	}
	for _, k := range tokenKeywordWatches(key, src.Keywords) {
		a.tokenWatches[k] = true
	}
	// A token enters under its creator's control (CR 111.2).
	a.entries = append(a.entries, entry)
	a.tokenStep = true
	a.emit(EventTokenCreated, EventETB, EventZoneMove)
	a.tokenStep = false
	for _, s := range folded {
		if !g.addFootprintStepLocked(a, t, s, nil) {
			return nil, false
		}
	}
	return folded, true
}

// allStaticsGrantOnlyActivated reports statics that each do nothing but
// give permanents mana or activated abilities: Goldspan Dragon's
// "Treasures you control have '{T}, Sacrifice this artifact: Add two mana
// of any one color'" (#8489). Such an ability is used by a player with
// priority, never by an item resolving, so a token that brings one changes
// nothing a described step does. Any other declaration on the static, and
// any other slot of the bundle it grants, answers false.
func allStaticsGrantOnlyActivated(sts []StaticAbility) bool {
	for i := range sts {
		st := sts[i]
		if st.Layer != Layer6Ability || len(st.GrantAbilities) == 0 {
			return false
		}
		for _, key := range st.GrantAbilities {
			d := catalogDef(GrantKey(key))
			if d == nil {
				return false
			}
			bundle := *d
			bundle.ManaAbilities, bundle.Activated, bundle.GrantText = nil, nil, ""
			if !reflect.ValueOf(bundle).IsZero() {
				return false
			}
		}
		st.Layer, st.AppliesTo, st.GrantAbilities, st.Label = 0, nil, nil, ""
		if !reflect.ValueOf(st).IsZero() {
			return false
		}
	}
	return true
}

// battlefieldRow reports a row that triggers only while its object is on
// the battlefield, the one zone a token exists in.
func battlefieldRow(r *TriggeredAbility) bool {
	for _, z := range r.Zones {
		if z != ZoneBattlefield {
			return false
		}
	}
	return true
}

// staticsBesidesUnattachedPumps is statics without the fixed pumps of the
// creature an Equipment is attached to (FixedPT, effects.PumpAttached),
// when src, the copied object, is an Equipment and not an Aura: its token
// copy enters attached to nothing, since nothing in the copy effect
// attaches it, so such a pump gives nothing until an equip ability, which
// no batch item activates, moves it (Bloodforged Battle-Axe, #8498). Any
// other static stays, and an Aura's copy may enter attached.
func staticsBesidesUnattachedPumps(src Card, statics []StaticAbility) []StaticAbility {
	tl := strings.ToLower(src.TypeLine)
	if !strings.Contains(tl, "equipment") || strings.Contains(tl, "aura") {
		return statics
	}
	var out []StaticAbility
	for _, st := range statics {
		if st.FixedPT && !st.RemovesAbilities && st.Layer == Layer7PT {
			continue
		}
		out = append(out, st)
	}
	return out
}

// foldableTokenEntryStep reports a step of a token copy's "When this
// enters" row that FootprintCreateTokenCopyOfSource folds into the item
// that makes the token (#8488). The row's own item has the token for its
// source and no target, so only a step that reads neither its source,
// its targets, its triggering event nor its own frozen amount means the
// same thing resolved against the maker's item: one about its controller
// alone.
func foldableTokenEntryStep(s FootprintStep) bool {
	if s.AmountFromItem || s.AmountFromEvent || s.AmountFromSubject || s.AmountFromTarget || s.AmountFromDefendersYouControl || s.AmountFromBoard || s.AmountFromSourcePower || s.AmountFromDepartedSourcePower || s.AmountFromDepartedSubjectPower || s.AmountFromDevotion != "" || s.AmountFromCast != "" || s.TokenSizeFromCast != "" || len(s.Options) > 0 {
		return false
	}
	switch s.Kind {
	case FootprintCreateToken, FootprintInvestigate, FootprintDraw, FootprintGainLife,
		FootprintScry, FootprintSurveil, FootprintMill, FootprintEnergy, FootprintPlayerCounter,
		FootprintBounceOpponentsCreaturesByIslands:
		return true
	}
	return false
}

// batchEliminableLocked is every player the batch could take out of the
// game while it resolves (CR 104.3b and 104.3c, state-based losses
// checked between the resolutions): one whose life the batch's loss
// could bring to 0, or one it could make draw from an empty library.
// loss and draws are the batch's totals per player.
//
// At a team table (ADR 0248) the life total is the team's (CR 810.9a),
// and the loss dealt to each member is applied to it (CR 810.9), so a
// team's members' losses are added up against it. A player who leaves
// takes their team with them (CR 810.8a), so each teammate of a player
// who could leave could leave too.
//
// Caller must hold g.mu.
func (g *Game) batchEliminableLocked(loss, draws map[uuid.UUID]int) map[uuid.UUID]bool {
	eliminable := map[uuid.UUID]bool{}
	for _, p := range g.Seats {
		if p == nil || p.Eliminated {
			continue
		}
		n := loss[p.ID]
		for _, q := range g.TeammatesLocked(p) {
			n += loss[q.ID]
		}
		if n > 0 && p.Life-n <= 0 {
			eliminable[p.ID] = true
		}
		if d := draws[p.ID]; d > 0 && (p.Library == nil || d > len(p.Library.Cards)) {
			eliminable[p.ID] = true
		}
	}
	for _, p := range g.Seats {
		if p == nil || p.Eliminated || !eliminable[p.ID] {
			continue
		}
		for _, q := range g.TeammatesLocked(p) {
			if !q.Eliminated {
				eliminable[q.ID] = true
			}
		}
	}
	return eliminable
}

// accessCanEliminateLocked reports whether a, by itself, can take p out
// of the game: it makes p lose life or draw. At a team table a loss of
// life or a draw for any of p's teammates can too, since the team shares
// one life total and leaves together (CR 810.9a, 810.8a).
//
// Caller must hold g.mu.
func (g *Game) accessCanEliminateLocked(a *triggerAccess, p uuid.UUID) bool {
	if a.life[p]&lifeDown != 0 || a.draws[p] != 0 {
		return true
	}
	for _, q := range g.TeammatesLocked(g.playerByIDLocked(p)) {
		if a.life[q.ID]&lifeDown != 0 || a.draws[q.ID] != 0 {
			return true
		}
	}
	return false
}
