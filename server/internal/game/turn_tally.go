package game

import (
	"maps"
	"slices"
	"strconv"
	"strings"

	"github.com/google/uuid"
)

// turn_tally.go — what has happened this turn, counted once as it
// happens (#586, Discussion #559 item 1).
//
// Before this, "you gained life this turn", "a creature died this
// turn", "this ability already resolved this turn" and their
// relatives were each answered by walking g.Events backwards to the
// last EventBeginUpkeep and counting: about thirty near-identical
// helpers in the catalog, each O(events this turn) per evaluation and
// each blind to anything that happened in the untap step, which is
// before the upkeep event. The engine already kept three real
// per-turn tallies (SpellsCastThisTurn, LandsPlayedThisTurn,
// LoyaltyActivatedThisTurn); this is the rest of them, in one place.
//
// Two dimensions the counters cannot carry are recorded AS THE EVENT
// HAPPENS rather than counted: EnteredSubtypes / SacrificedSubtypes /
// CombatDamagedPlayers read the permanent while it is still there to
// read, because "a Faerie you control dealt combat damage to that
// player this turn" is asked after the Faerie has traded and, if it
// was a token, ceased to exist (CR 704.5d). Entered is the third: a
// per-OBJECT cell for "did this permanent enter this turn".
//
// One built-in listener (turnTallyListener) bumps the counters from
// the same events every other consumer reads, and onTurnBeganLocked
// resets the whole thing where the other three reset. Nothing at an
// emit site changes. For the filtered long tail ("you sacrificed a
// FOOD this turn") EventsThisTurn returns the bounded slice of this
// turn's events, so a card-side scan is short and starts at the real
// turn boundary rather than at the upkeep.

// PlayerTurnTally is what one player has done, or had done to them,
// this turn.
type PlayerTurnTally struct {
	// WayBehind is whether, at any point during this turn, an opponent
	// had 10 or more life than this player, controlled at least three
	// more creatures, or had at least three more cards in hand (S82 GAP6,
	// Knight of Lost Causes). A latch, set by noteWayBehindLocked after
	// every event and as the turn begins. Additive.
	WayBehind bool `json:"wayBehind,omitempty"`
	// OtherRankActivations is how many times this player may still
	// activate another player's rank ability this turn (First Officer
	// (Rank)'s "Second in Command", S82 seam S10-04, other_rank_activation.go).
	// Additive.
	OtherRankActivations int `json:"otherRankActivations,omitempty"`
	// TappedLandForMana is whether this player tapped a land for mana
	// this turn (CR 106.12: activated a mana ability of a land with {T}
	// in its cost; #6217, Desolation). Additive.
	TappedLandForMana bool `json:"tappedLandForMana,omitempty"`
	// LifeGained is the sum of positive life changes.
	LifeGained int `json:"lifeGained,omitempty"`
	// LifeGainCount is how many times this player gained life: one for each
	// positive life change, however much (Rocco, Snack Supplier's "the
	// number of times players have gained life this turn", #6479).
	LifeGainCount int `json:"lifeGainCount,omitempty"`
	// NonlandTapped counts the nonland permanents this player tapped: the
	// player is the event's Actor (a cost or an attack), else the player
	// whose effect instructed it (Event.TappedBy), else the permanent's
	// controller (Burning Cinder Fury of Crimson Chaos Fire's "didn't tap
	// any nonland permanents", #6479).
	NonlandTapped int `json:"nonlandTapped,omitempty"`
	// LifeLost is the sum of negative life changes plus the life that
	// damage dealt to the player cost them (CR 119.2, CR 120.3a):
	// damage from a source with infect, or to a player whose life
	// total can't change, is dealt but loses no life and is not
	// counted (#2105, Event.DamageLifeLoss).
	LifeLost int `json:"lifeLost,omitempty"`
	// CardsDrawn counts draws (one event per card).
	CardsDrawn int `json:"cardsDrawn,omitempty"`
	// CreaturesDied counts creatures this player controlled that went
	// from the battlefield to a graveyard (CR 700.4).
	CreaturesDied int `json:"creaturesDied,omitempty"`
	// ModifiedCreaturesDied counts the creatures among CreaturesDied that
	// were modified as they last existed on the battlefield (CR 700.9):
	// Intermediate Chirography's "if a modified creature died under your
	// control this turn" (#4834). See modified_died.go.
	ModifiedCreaturesDied int `json:"modifiedCreaturesDied,omitempty"`
	// TokensCreated counts tokens created under this player's control.
	TokensCreated int `json:"tokensCreated,omitempty"`
	// PermanentsSacrificed counts permanents this player sacrificed.
	PermanentsSacrificed int `json:"permanentsSacrificed,omitempty"`
	// LandsEntered counts lands that entered under this player's
	// control — landfall's "this turn" tally.
	LandsEntered int `json:"landsEntered,omitempty"`
	// AttacksDeclared counts creatures this player declared as
	// attackers.
	AttacksDeclared int `json:"attacksDeclared,omitempty"`
	// CombatDamageToPlayers is the combat damage this player's
	// creatures dealt to players.
	CombatDamageToPlayers int `json:"combatDamageToPlayers,omitempty"`
	// CombatDamageTaken is the combat damage dealt TO this player this
	// turn, from any source (the recipient's side of CombatDamageToPlayers):
	// damage actually dealt, so prevented damage is not counted, and infect
	// damage still is (it is dealt, it just loses no life). Sidequest: Play
	// Blitzball's "if a player was dealt 6 or more combat damage this turn"
	// reads it through Game.CombatDamageTakenThisTurn. Additive.
	// It ends with the turn: "since your last turn" is
	// Player.CombatDamagedSinceLastTurn (#5652, since_last_turn.go).
	CombatDamageTaken int `json:"combatDamageTaken,omitempty"`
	// DamageTaken is all the damage dealt TO this player this turn, combat
	// or not, from any source (S82, Boarded Window's "if you were dealt 4 or
	// more damage this turn"): damage actually dealt, so prevented damage is
	// not counted, and infect damage still is. Read through
	// Game.DamageTakenThisTurn. Additive within the snapshot schema.
	DamageTaken int `json:"damageTaken,omitempty"`
	// CardsDiscarded counts cards this player discarded (one event
	// per card, CR 701.9a), whatever the discard's cause or eventual
	// destination — a madness card exiled instead of binned, or one
	// redirected to the top of the library, still counts (#1112,
	// Change of Fortune's "for each card you've discarded this
	// turn").
	CardsDiscarded int `json:"cardsDiscarded,omitempty"`
	// LibrarySearches counts the searches this player made of their own
	// library this turn (S82, Archive Trap's "if an opponent searched
	// their library this turn"). A plain shuffle (Label "shuffle") is not
	// a search, and a search of another player's library is not counted
	// for either seat. Additive within the snapshot schema: a file
	// without it restores zero (weaker, never stronger).
	LibrarySearches int `json:"librarySearches,omitempty"`
	// CardsPlayedFromExile counts the cards this player played from exile
	// this turn: spells cast from exile (the cast event's old zone) and
	// lands played from exile (CR 305.1, the play flag on the land's
	// own entry). Visions of Phyrexia's "if you didn't play a card from
	// exile this turn" (#5482). It only rises within a turn. Additive
	// within the snapshot version.
	CardsPlayedFromExile int `json:"cardsPlayedFromExile,omitempty"`
	// EquipActivations counts the equip abilities (CR 702.6) this player
	// activated this turn, written at the announce whether or not the
	// ability resolves: Kíli the Resourceful's "the first equip ability
	// you activate each turn" (#4475, equip_cost_alternative.go).
	// Additive within schema v9.
	EquipActivations int `json:"equipActivations,omitempty"`
	// UnearthActivations counts the unearth abilities (CR 702.84a) this
	// player activated this turn, written at the announce whether or not
	// the ability resolves: Highway Reaver's "the first unearth ability you
	// activate each turn" (S82 GAP11 seam S11-03, equip_cost_alternative.go).
	// Additive within the snapshot version.
	UnearthActivations int `json:"unearthActivations,omitempty"`
	// PowerUpActivations counts the power-up abilities (CR 702.193)
	// this player activated this turn, written at the announce whether
	// or not the ability resolves: Advancing the Spirit's "the first
	// power-up ability you activate during each of your turns" (#4527,
	// power_up.go). Additive within schema v9.
	PowerUpActivations int `json:"powerUpActivations,omitempty"`
	// ArtifactsOrCreaturesSacrificed counts the artifacts and creatures
	// this player sacrificed (ADR 0100 §3) — Dargo, the Shipwrecker's
	// "{2} less to cast for each other artifact or creature you've
	// sacrificed this turn". Read off the permanent as it is sacrificed,
	// while it is still on the battlefield (EventSacrifice fires then),
	// so an artifact creature counts once.
	ArtifactsOrCreaturesSacrificed int `json:"artifactsOrCreaturesSacrificed,omitempty"`
	// PermanentsLeft counts the permanents this player controlled that
	// left the battlefield, by any route and to any zone (revolt,
	// CR 207.2c; #2148): a sacrifice, a bounce, an exile, a death, a
	// token that ceased to exist, a permanent that left and came back.
	// "As it left" is the controller the exit stamped on the event
	// (CR 603.10a), not the card's field afterwards. Read through
	// Game.PermanentLeftThisTurn.
	PermanentsLeft int `json:"permanentsLeft,omitempty"`
	// PermanentsReturnedToHand counts the permanents that were put into
	// this player's hand from the battlefield, by any player's spell or
	// ability, a cost, or the sandbox (Miles O'Brien, Transporter Ops'
	// "if a permanent was returned to your hand from the battlefield
	// this turn", #4973). Keyed on the card's OWNER, whose hand it goes
	// to (CR 400.3), not on the controller it left from; a token
	// bounced to its owner's hand counts before it ceases to exist
	// (CR 111.8). Read through Game.PermanentReturnedToHandThisTurn.
	// Additive within the schema version.
	PermanentsReturnedToHand int `json:"permanentsReturnedToHand,omitempty"`
	// LandsToGraveyard counts the lands this player controlled that
	// were put into a graveyard from the battlefield (#2664, ADR 0049's
	// 2026-10-08 amendment): destroyed, sacrificed, or put there by any
	// other route. A land that was bounced or exiled does not count. The
	// permanent is read as it last existed (CR 608.2h), so an animated
	// land that dies counts. The Lady of Otaria's end-step "if" reads it
	// through Game.LandToGraveyardThisTurn. Additive within schema v7.
	LandsToGraveyard int `json:"landsToGraveyard,omitempty"`
	// EnchantmentsToGraveyard counts the enchantments put into this
	// player's graveyard from the battlefield this turn (#5493, Kami of
	// Transience's "an enchantment was put into your graveyard from the
	// battlefield this turn"): destroyed, sacrificed, or put there by any
	// other route, including an Aura that fell off. The graveyard is the
	// OWNER's (CR 404.1), whoever controlled the permanent; an enchantment
	// that was bounced or exiled does not count. The permanent is read as
	// it last existed (CR 608.2h). Read through
	// Game.EnchantmentToGraveyardThisTurn. Additive within the schema version.
	EnchantmentsToGraveyard int `json:"enchantmentsToGraveyard,omitempty"`
	// CreaturesToGraveyard counts the creatures put into this player's
	// graveyard from the battlefield this turn (S82 OLD b805, Asmira, Holy
	// Avenger's "for each creature put into your graveyard from the
	// battlefield this turn"). The graveyard is the OWNER's (CR 404.1),
	// whoever controlled the creature, and a token counts as it is put
	// there (CR 111.7). The creature is read as it last existed (CR
	// 608.2h). Additive within the schema version.
	CreaturesToGraveyard int `json:"creaturesToGraveyard,omitempty"`
	// CardsToGraveyardFromHandOrLibrary counts the cards put into this
	// player's graveyard from their hand or their library this turn:
	// discarded, milled, or put there by any other route (Welcome the
	// Dead's "cards that were put into your graveyard from your hand or
	// library this turn"). Keyed on the card's OWNER, whose graveyard it
	// lands in (CR 400.3). A card that goes somewhere else instead, or
	// that comes from the battlefield, the stack or another zone, does
	// not count. Read through Game.CardsToGraveyardFromHandOrLibraryThisTurn.
	// Additive within the schema version.
	CardsToGraveyardFromHandOrLibrary int `json:"cardsToGraveyardFromHandOrLibrary,omitempty"`
	// CardsToGraveyard counts the cards put into this player's graveyard
	// from anywhere this turn (Fraying Sanity's "the number of cards put into
	// their graveyard from anywhere this turn", #5929): discarded, milled,
	// destroyed, countered, resolved, or put there by any other route. Keyed
	// on the card's OWNER, whose graveyard it lands in (CR 400.3). A token
	// is not a card and never counts. Read through
	// Game.CardsToGraveyardThisTurn. Additive within the schema version.
	CardsToGraveyard int `json:"cardsToGraveyard,omitempty"`
	// CreatureCardsToGraveyard counts the creature cards among
	// CardsToGraveyard (Case of the Gorgon's Kiss, Cloakwood Hermit): each
	// card is judged as it arrives, by its types in the graveyard, whatever
	// it was before and whatever becomes of it afterwards. Read through
	// Game.CreatureCardsToGraveyardThisTurn. Additive within the schema
	// version.
	CreatureCardsToGraveyard int `json:"creatureCardsToGraveyard,omitempty"`
	// LifeLow / LifeLowSet are this player's lowest life total this
	// turn, and PoisonHigh their highest poison count: the CR 732 loop
	// breaker's progress marks (#2450, ADR 0055's 2026-10-07 amendment,
	// option B). A new low or a new high restarts the loop runs, because
	// it can happen only so many times before CR 704.5a or CR 122.1f
	// takes the player out. Written by noteLoopLifeLowLocked and
	// noteLoopPoisonHighLocked and read by nothing else.
	LifeLow    int  `json:"lifeLow,omitempty"`
	LifeLowSet bool `json:"lifeLowSet,omitempty"`
	PoisonHigh int  `json:"poisonHigh,omitempty"`
	// EnergyPaidOrLost is the energy this player has paid or lost this
	// turn (ADR 0129 §6): the sum of every negative energy delta that
	// landed on them, whether it was paid (payEnergyLocked, CR 107.14)
	// or removed by an effect (Final Act). Read off
	// EventPlayerCounterPlaced, so a sandbox stepper that takes energy
	// off the seat counts too, as a sandbox life change counts toward
	// LifeLost. Izzet Generatorium's "Activate only if you've paid or
	// lost four or more {E} this turn" and Blaster Hulk's "{1} less for
	// each {E} you've paid or lost this turn" read it through
	// Game.EnergyPaidOrLostThisTurn. Additive within schema v7.
	EnergyPaidOrLost int `json:"energyPaidOrLost,omitempty"`
	// SpeedTriggered is CR 702.179d's "this ability triggers only once
	// each turn": set as this player's inherent speed trigger is
	// queued (speedTriggerLocked). ADR 0138. Additive within schema v7.
	SpeedTriggered bool `json:"speedTriggered,omitempty"`
	// TokensAttacked and CommandersAttacked count the creatures this
	// player declared as attackers this turn that were a token / a
	// commander AS THEY ATTACKED (#3192): the answer to "during any turn
	// you attacked with a token" outlives the attacker, which a token
	// that traded in combat does not (CR 704.5d). Read by the conditional
	// cast permissions (cast_permission_condition.go). Additive within
	// schema v8.
	TokensAttacked     int `json:"tokensAttacked,omitempty"`
	CommandersAttacked int `json:"commandersAttacked,omitempty"`
	// NontokenPermanentsPut counts the nontoken permanents this player
	// PUT onto the battlefield this turn (#1997, last_turn_actions.go):
	// a land played, a permanent spell of theirs resolving, a put by a
	// spell or ability they control, or one an instruction told them to
	// make. Who it entered under does not decide it, and a permanent
	// that has since left still counts. Arboria reads it, a turn later,
	// through Player.LastTurnCastOrPut. Additive within schema v9.
	NontokenPermanentsPut int `json:"nontokenPermanentsPut,omitempty"`
	// NontokenCreaturesEntered counts the nontoken creatures that
	// entered the battlefield under this player's control this turn,
	// judged as each entered (after the layers, EnteredSubtypes'
	// reading), so one that has since left, stopped being a creature or
	// changed controller still counts (Gyome, Master Chef's ruling,
	// #4834). Additive.
	NontokenCreaturesEntered int `json:"nontokenCreaturesEntered,omitempty"`
	// NonlandPermanentsEntered counts the nonland permanents that
	// entered the battlefield under this player's control this turn
	// (celebration, CR 207.2c; #5164): each entry once, whatever card
	// types the permanent has, so an artifact creature is one; tokens
	// count; a land, a land creature included, does not. Judged as each
	// entered, after the layers (EnteredSubtypes' reading), so one that
	// has since left the battlefield or changed controller still counts.
	// Read through Game.NonlandPermanentsEnteredThisTurn. Additive
	// within schema v9.
	NonlandPermanentsEntered int `json:"nonlandPermanentsEntered,omitempty"`
	// CreaturesLeft counts the creatures this player controlled that left
	// the battlefield, by any route and to any zone: PermanentsLeft
	// narrowed to a permanent that was a creature as it last existed on
	// the battlefield (CR 608.2h), under the controller it left from
	// (CR 603.10a). Tale of Momo's and That's Rough Buddy's "if a
	// creature left the battlefield under your control this turn" read it
	// through Game.CreatureLeftThisTurn. Additive.
	CreaturesLeft int `json:"creaturesLeft,omitempty"`
	// CreaturesExiled counts the creatures this player controlled that
	// were exiled from the battlefield this turn, by any route:
	// CreaturesLeft narrowed to a move to exile (Vren, the Relentless's
	// "the number of creatures that were exiled under your opponents'
	// control this turn"). A token counts: it is exiled before it
	// ceases to exist (CR 111.7). Judged as a creature as it last existed
	// on the battlefield, under the controller it left from. Additive.
	CreaturesExiled int `json:"creaturesExiled,omitempty"`
	// PermanentsEnteredFaceDown counts the permanents that entered the
	// battlefield face down under this player's control this turn
	// (Oblivious Bookworm, #5241): a face-down spell resolving, a
	// manifest, a cloak (CR 708.3). Judged as each entered, so one
	// that has since been turned face up or left still counts. A
	// permanent turned face down where it already was (CR 708.2a) did
	// not enter and is not counted. Read through
	// Game.PermanentEnteredFaceDownThisTurn. Additive within schema v9.
	PermanentsEnteredFaceDown int `json:"permanentsEnteredFaceDown,omitempty"`
	// PermanentsTurnedFaceUp counts the permanents this player turned
	// face up this turn (Oblivious Bookworm, #5241), by the special
	// action (CR 116.2b) or by an effect of theirs (CR 708.8): the Actor
	// of EventTurnedFaceUp, whoever controls the permanent. Read through
	// Game.TurnedPermanentFaceUpThisTurn. Additive within schema v9.
	PermanentsTurnedFaceUp int `json:"permanentsTurnedFaceUp,omitempty"`
	// Waterbends, Earthbends, Firebends and Airbends count the times this
	// player performed each bending action this turn (#5276): one per
	// EventWaterbend, EventEarthbend, EventFirebend and EventAirbend whose
	// Actor they are (bending.go). Avatar Aang's "if you've done all four
	// this turn" reads them through Game.AllFourBendsThisTurn. Additive
	// within schema v9.
	Waterbends int `json:"waterbends,omitempty"`
	Earthbends int `json:"earthbends,omitempty"`
	Firebends  int `json:"firebends,omitempty"`
	Airbends   int `json:"airbends,omitempty"`
	// Investigates counts the times this player investigated this turn
	// (CR 701.16a, #5425): one per EventInvestigate whose Actor they are.
	// Erdwal Illuminator's "for the first time each turn". Read through
	// Game.InvestigatedThisTurn. Additive within schema v9.
	Investigates int `json:"investigates,omitempty"`
}

// EnteredCreatureRecord is one entry of TurnTally.EnteredCreatures: a creature
// that entered the battlefield, and the player it entered under.
type EnteredCreatureRecord struct {
	Controller uuid.UUID `json:"controller"`
	Card       uuid.UUID `json:"card"`
}

// EnteredFlierRecord is one entry of TurnTally.EnteredFliers.
type EnteredFlierRecord struct {
	// Controller is the player the creature entered under.
	Controller uuid.UUID `json:"controller"`
	// Card is the instance the entry produced.
	Card uuid.UUID `json:"card"`
}

// TurnTally is the per-turn record on Game. Reset on turn advance.
type TurnTally struct {
	// LastSpellCast is the spell most recently cast this turn, by anyone
	// (#6217, Mana Maze's "spells that share a color with the spell most
	// recently cast this turn"): its colours as it was cast. Nil before
	// the turn's first spell. Additive.
	LastSpellCast *LastSpellCastRecord `json:"lastSpellCast,omitempty"`
	// SpellNames are the names of the spells cast this turn, by caster, in
	// cast order, each as the spell had it on the stack (#6217, Grim
	// Reminder's "each opponent who cast a spell this turn with the same
	// name as that card"). See turn_records.go. Additive.
	SpellNames []CastNameRecord `json:"spellNames,omitempty"`
	// SpellColors are the colours of each spell cast this turn, by caster
	// and spell, in cast order (S82 old sets batch 526, Dream Thief's
	// "if you've cast another blue spell this turn"). See turn_records.go.
	// Additive.
	SpellColors []CastColorRecord `json:"spellColors,omitempty"`
	// SpellManaValues are the mana values of each spell cast this turn, by
	// caster, in cast order, each as the spell had it as it became cast
	// (CR 202.3, 601.2i; an X spell counts its X): Friarball's coststorm,
	// "each different mana value among other spells and lands you've
	// played this turn" (S82 #6479, coststorm.go). Additive.
	SpellManaValues []CastManaValueRecord `json:"spellManaValues,omitempty"`
	// GraveyardBecomes are the turn's one-shot type-changing effects on
	// graveyard cards (Microscope, S82 #6479, graveyard_becomes.go). They
	// end at cleanup (CR 514.2). Additive.
	GraveyardBecomes []GraveyardBecomesRecord `json:"graveyardBecomes,omitempty"`
	// PlayerNameEdits is one entry per "delete the first letter of target
	// player's name until end of turn" this turn (Stet, Draconic
	// Proofreader, S82 seam S10-20, player_name_edit.go), naming the
	// player. They end at cleanup (CR 514.2). Additive.
	PlayerNameEdits []uuid.UUID `json:"playerNameEdits,omitempty"`
	// TappedToPay records each permanent tapped to pay a cost of an
	// activated ability this turn, with the ability's source (#6217,
	// Vodalian War Machine's "destroy all Merfolk tapped this turn to pay
	// for its abilities"). Additive.
	TappedToPay []TappedToPayRecord `json:"tappedToPay,omitempty"`
	// Players holds each player's tally; a player with nothing
	// counted has no entry. Read through Game.TurnTallyFor.
	Players map[uuid.UUID]PlayerTurnTally `json:"players,omitempty"`
	// CreaturesDied is the table-wide count, any controller.
	CreaturesDied int `json:"creaturesDied,omitempty"`
	// NontokenCreaturesDied is the table-wide count of the creatures among
	// CreaturesDied that were cards, not tokens (Gadrak, the Crown-Scourge's
	// "a Treasure for each nontoken creature that died this turn", #5368).
	// Additive within the current schema: a file without it restores zero
	// (weaker, never stronger).
	NontokenCreaturesDied int `json:"nontokenCreaturesDied,omitempty"`
	// DiedNames counts the creatures that died this turn by the name they
	// had as they died, any controller (Ebondeath, Dracolich's "a creature
	// not named Ebondeath, Dracolich died this turn", S82). A face-down
	// creature has no name and is counted under "". Additive within the
	// current schema: a file without it restores empty (weaker, never
	// stronger).
	DiedNames map[string]int `json:"diedNames,omitempty"`
	// NonlandPermanentsLeft is the table-wide count of nonland
	// permanents that left the battlefield this turn, by any route, to
	// any zone, whoever controlled them (void, CR 207.2c; #2128): a
	// death, a sacrifice, a bounce, an exile, a token that ceased to
	// exist. The permanent is read as it last existed on the
	// battlefield (CR 608.2h), so an animated land is a land and a
	// manifested land card is the nonland permanent it was. Half of
	// Game.VoidThisTurn.
	NonlandPermanentsLeft int `json:"nonlandPermanentsLeft,omitempty"`
	// SpellsWarped is the table-wide count of spells cast for their
	// warp cost this turn (CR 702.185c), from any zone and by any
	// player, whether or not the spell later resolved. The other half
	// of Game.VoidThisTurn.
	SpellsWarped int `json:"spellsWarped,omitempty"`
	// Resolved counts stack items that resolved this turn, keyed by
	// ObjectTallyKey(source, epoch, label) — the "once per turn" gate
	// for an ability that must not fire twice. PER OBJECT (#936,
	// CR 400.7): a permanent that left the battlefield and came back
	// is a new object and starts its own count, because the epoch in
	// the key changed with it. Read through Game.ResolvedThisTurn,
	// which takes the epoch of whichever object the source names now.
	Resolved map[string]int `json:"resolved,omitempty"`
	// Triggered counts triggered abilities announced onto
	// PendingTriggers this turn, keyed the same way and per object
	// for the same reason.
	Triggered map[string]int `json:"triggered,omitempty"`
	// Harvested counts the times each ability triggered this turn,
	// keyed the same way under the ability's own key, from the moment
	// its event happened: a trigger still waiting for its target, or
	// removed for having none (CR 603.3d), has triggered but never
	// reaches Triggered. TriggeredThisTurn reads the two together.
	Harvested map[string]int `json:"harvested,omitempty"`
	// EnteredSubtypes counts the permanents that entered the
	// battlefield this turn, per the player they entered under and per
	// subtype they had as they entered, keyed by subtypeTallyKey. A
	// permanent with every creature type (changeling, CR 702.73a) is
	// counted once under enteredAllCreatureTypes instead of once per
	// creature type. Read through Game.EnteredWithSubtypeThisTurn.
	// Recorded at the entry because the question is about the object
	// as it entered: one that has since died, or since gained or lost
	// a type, answers as it was then (#743, Lilypad Village).
	EnteredSubtypes map[string]int `json:"enteredSubtypes,omitempty"`
	// EnteredCardTypes is EnteredSubtypes one word over (#2709): the
	// permanents that entered under each player this turn, per card
	// type they had as they entered, keyed by subtypeTallyKey with the
	// lowercase card type. Read through EnteredWithCardTypeThisTurn —
	// Master's Manufactory's "if this artifact or another artifact
	// entered the battlefield under your control this turn", whose
	// ruling says the artifact may since have left, stopped being an
	// artifact or changed controller.
	EnteredCardTypes map[string]int `json:"enteredCardTypes,omitempty"`
	// EnteredCreatureColors counts the CREATURES that entered the battlefield
	// under each player this turn, per colour they had as they entered
	// (S82 OLD b488, Permafrost Trap's "an opponent had a green creature
	// enter the battlefield under their control this turn"), keyed by
	// subtypeTallyKey with the colour letter in lowercase ("g"). Judged after
	// the layers, as EnteredFliers is, so a creature that has since died,
	// changed colour or changed hands still answers; each entry bumps each of
	// its colours once and a colourless creature bumps none. Read through
	// Game.EnteredCreatureOfColorThisTurn. Additive: a file without it
	// restores no entries.
	EnteredCreatureColors map[string]int `json:"enteredCreatureColors,omitempty"`
	// Entered counts the battlefield entries each permanent made this
	// turn, keyed by the instance ID the entry produced. Read through
	// Game.EnteredThisTurn.
	//
	// The OBJECT dimension EnteredSubtypes does not have, and the
	// reason both exist: "each green creature that entered this turn"
	// (Oran-Rief) and "another Human entered this turn" (Éowyn, which
	// has to know whether the source is one of the entries
	// EnteredSubtypes counted) are questions about a named permanent,
	// not about a type.
	//
	// The boundary is the REAL turn boundary (#1009). resetTurnTallyLocked
	// runs from onTurnBeganLocked, before the untap step, so a permanent
	// that entered during the untap step — an untap-step choice or an
	// untap-step trigger putting one onto the battlefield (ADR 0059
	// Decision 7, ADR 0070) — is counted. The event-log walk this
	// replaces stopped at EventBeginUpkeep and answered "no" for it.
	//
	// Counted per ENTRY, not per object: a permanent blinked twice in
	// one turn has two. Nothing reads the count today; it is an int
	// because every other cell of the tally is, and because "how many
	// times" is the question the next card asks.
	Entered map[uuid.UUID]int `json:"entered,omitempty"`
	// EnteredFliers lists the creatures that entered the battlefield this
	// turn WITH FLYING (#4707, Flying Drone's "another creature with flying
	// entered the battlefield under your control this turn"), one record per
	// entry, in order, each naming the controller it entered under and the
	// instance it entered as. Judged as the creature entered, after the
	// layers (EnteredSubtypes' reading), so one that has since died, lost
	// flying or changed hands still answers. The object dimension is what
	// "another" needs: the source's own entry is skipped by instance id.
	// Read through Game.EnteredFlierUnderThisTurn. Additive.
	EnteredFliers []EnteredFlierRecord `json:"enteredFliers,omitempty"`
	// EnteredCreatures lists the creatures that entered the battlefield this
	// turn, as they entered, with the player each entered under (Ephara, God
	// of the Polis's "another creature entered under your control last
	// turn"). PrevEnteredCreatures is the previous turn's list, stamped in
	// resetTurnTallyLocked. Additive within the snapshot schema: a file
	// without them restores empty lists (weaker, never stronger). Read through
	// Game.EnteredCreatureLastTurnForEffect.
	EnteredCreatures     []EnteredCreatureRecord `json:"enteredCreatures,omitempty"`
	PrevEnteredCreatures []EnteredCreatureRecord `json:"prevEnteredCreatures,omitempty"`
	// LibrarySearchesBarred is "players can't search libraries this turn"
	// (Shadow of Doubt): set by an effect as it resolves, it ends with the
	// turn because the tally is replaced as the next turn begins. Read by
	// the search primitive (SearchLibraryThenForEffect). Additive within the
	// snapshot schema: a file without it restores false, meaning searches
	// are allowed (weaker, never stronger).
	LibrarySearchesBarred bool `json:"librarySearchesBarred,omitempty"`
	// AttackedSubtypes is the subtype tally of the creatures each player
	// declared as attackers this turn, per subtype they had as they
	// attacked (#3192): Robber of the Rich's "during any turn you attacked
	// with a Rogue". Same keys and changeling rule as EnteredSubtypes;
	// read through Game.AttackedWithSubtypeThisTurn. Additive.
	AttackedSubtypes map[string]int `json:"attackedSubtypes,omitempty"`
	// LoreCounterPut lists the Saga objects a lore counter was put on this
	// turn (#3192, CR 714.2b): Summon: Brynhildr's "during any turn you put
	// a lore counter on this Saga". One entry per placement, carrying the
	// epoch so a Saga that left and returned is a new object. Read through
	// Game.LoreCounterPutOnThisTurn. Additive.
	LoreCounterPut []PermissionCardRef `json:"loreCounterPut,omitempty"`
	// SacrificedSubtypes is the same tally for the other end of a
	// permanent's life: the permanents each player SACRIFICED this
	// turn, per subtype they had as they were sacrificed. Read
	// through Game.SacrificedWithSubtypeThisTurn.
	//
	// Recorded at the sacrifice for the same reason (#596): the
	// object is read while it is still on the battlefield, because by
	// the time anything asks, it may not be anywhere. "You sacrificed
	// a Food this turn" used to be answered by walking the event log
	// and looking the sacrificed card up wherever it had landed, and
	// a Food is a TOKEN — CR 704.5d removes it from the graveyard at
	// the next state-based check, so the lookup found nothing and the
	// condition silently stopped being true for the commonest case
	// the card was printed for.
	SacrificedSubtypes map[string]int `json:"sacrificedSubtypes,omitempty"`
	// SacrificedCardTypes is SacrificedSubtypes one word over (#5224), as
	// EnteredCardTypes is EnteredSubtypes': the permanents each player
	// sacrificed this turn, per card type they had as they were
	// sacrificed, keyed by subtypeTallyKey with the lowercase card type.
	// Each sacrifice bumps each of its card types once, so an artifact
	// creature is one artifact (and, separately, one creature); a token
	// counts. Read through Game.SacrificedWithCardTypeThisTurn — "if
	// you've sacrificed an artifact this turn" (Detective's Satchel,
	// Furtive Courier). Recorded at the sacrifice for #596's reason.
	// Additive within schema v9: a file without it restores no
	// sacrifices (weaker, never stronger).
	SacrificedCardTypes map[string]int `json:"sacrificedCardTypes,omitempty"`
	// DiedPowerBySubtype is the table-wide total POWER of the creatures
	// that died this turn (went from the battlefield to a graveyard),
	// per creature type they had as they died, keyed by the lower-cased
	// subtype; a creature with every creature type is counted once under
	// enteredAllCreatureTypes (#3143, Genesis of the Daleks' "the total
	// power of Daleks that died this turn"). Read through
	// Game.DiedPowerWithSubtypeThisTurn.
	//
	// Power and types are the permanent as it last existed on the
	// battlefield (CR 608.2h, CR 603.10a): the exit's departure record
	// carries the power with counters and layers applied, the event
	// carries the post-layer subtypes. A tally rather than a graveyard
	// walk because a token that died is gone from the graveyard by the
	// time anything asks (CR 704.5d), and a card there has none of the
	// power or types it died with. Additive within the current schema.
	DiedPowerBySubtype map[string]int `json:"diedPowerBySubtype,omitempty"`
	// DiedSubtypes counts the creatures that died this turn (went from
	// the battlefield to a graveyard), per the player they died UNDER and
	// per creature type they had as they died, keyed by subtypeTallyKey
	// (#3592): Brimaz, Blight of Oreskos's "if a Phyrexian died under
	// your control this turn". A creature with every creature type is
	// counted once under enteredAllCreatureTypes. Read through
	// Game.DiedWithSubtypeThisTurn.
	//
	// "Under your control" is the controller the exit stamped on the
	// event (CR 603.10a), exactly as PlayerTurnTally.CreaturesDied reads
	// it, and the types are the event's last-known ones, so a token that
	// died, and a creature that has since been exiled from the graveyard,
	// still answer. Recorded as the creature dies for DiedPowerBySubtype's
	// reason (CR 704.5d). Additive within the current schema.
	DiedSubtypes map[string]int `json:"diedSubtypes,omitempty"`
	// CombatDamagedPlayers records which players were dealt combat
	// damage this turn and by WHAT, keyed by combatDamageTallyKey:
	// one cell per (the dealing creature's controller, an identity it
	// had as it dealt the damage, the damaged player). The identity is
	// the creature's NAME (Trygon Predator's "that player") or one of
	// its SUBTYPES (Alela's "one or more Faeries you control"), tagged
	// apart so a name and a subtype that spell the same cannot
	// collide. Read through PlayersDealtCombatDamageThisTurnByName and
	// PlayersDealtCombatDamageThisTurnBySubtype.
	//
	// Recorded at the damage for SacrificedSubtypes' reason (#596),
	// and combat is where that reason bites hardest: combat damage
	// kills the creature that dealt it at the very next state-based
	// check, and CR 704.5d then takes a TOKEN out of the graveyard
	// altogether. The walk this replaces looked the dealer up wherever
	// it had landed, so a Faerie token that traded in combat silently
	// dropped the player it hit out of the set — the set that a
	// trigger's target predicate reads, because a target predicate is
	// not handed the trigger's event.
	CombatDamagedPlayers map[string]int `json:"combatDamagedPlayers,omitempty"`
	// DamageDealers records WHICH creature objects dealt damage to
	// which player this turn (#2149): one entry per (object, victim,
	// combat or not), in the order the damage was dealt. Read through
	// CreaturesThatDealtCombatDamageToThisTurn and its any-damage
	// sibling.
	//
	// The OBJECT dimension CombatDamagedPlayers does not have, and the
	// reason both exist: "each opponent sacrifices a creature that
	// dealt combat damage to you this turn" (Witch-king of Angmar) and
	// "destroy target creature that dealt damage to you this turn"
	// (Spear of Heliod) are questions about named permanents, and the
	// name/subtype cells cannot say which Goblin it was.
	//
	// Each entry carries the creature's ObjectEpoch as it dealt the
	// damage, so a creature that has since been flickered is a NEW
	// object (CR 400.7) and reads as one that did not
	// (ObjectDealtCombatDamageToPlayerThisTurn compares the epoch to
	// the object's current one). Recorded at the damage, like its
	// siblings (#596): combat damage kills the dealer at the next
	// state-based check, and the list outlives it. Additive: omitted
	// when empty, so an older snapshot reads back as no records.
	DamageDealers []DamageDealtRecord `json:"damageDealers,omitempty"`
	// CombatDamageByPhase records each creature object that dealt combat
	// damage to a player, with the combat phase it was dealt in
	// (Turn.PhaseID, unique within the turn): "a creature you control
	// that dealt combat damage to a player this combat" (Glen Elendra,
	// seam S8-08). One entry per (object, victim, phase). DamageDealers
	// keeps one per (object, victim) for the turn, so its readers never
	// count a creature twice; this list is read only through
	// PlayersDealtCombatDamageThisCombatForEffect. Additive: omitted when
	// empty.
	CombatDamageByPhase []CombatDamagePhaseRecord `json:"combatDamageByPhase,omitempty"`
	// NoncombatDamage records every amount of noncombat damage dealt
	// this turn, to any player or permanent, with the source's colours
	// and controller as they were when it dealt the damage (#2662,
	// CR 608.2h): "red sources you controlled dealt 4 or more
	// noncombat damage this turn" (Temple of Power). One entry per
	// damage event, in the order the damage was dealt. Read through
	// NoncombatDamageThisTurnForEffect. Additive: omitted when empty,
	// so an older snapshot reads back as no damage.
	NoncombatDamage []NoncombatDamageRecord `json:"noncombatDamage,omitempty"`
	// DamageSources lists the distinct source OBJECTS that dealt damage
	// this turn, each with the controller it had as it dealt it (CR 400.7,
	// 608.2h): "three or more sources you controlled dealt damage this
	// turn" (Case of the Burning Masks). Read through
	// DamageSourcesDealtThisTurnForEffect; see damage_sources_tally.go.
	// Additive: omitted when empty.
	DamageSources []DamageSourceRecord `json:"damageSources,omitempty"`
	// ExcessDamaged lists the controllers whose creature or planeswalker
	// was dealt excess damage this turn (CR 120.10, #5663), each as of
	// the damage: "if a creature or planeswalker an opponent controlled
	// was dealt excess damage this turn" (Rith, Liberated Primeval). Read
	// through OpponentPermanentDealtExcessDamageThisTurn; see
	// excess_damage_tally.go. Additive: omitted when empty, so an older
	// snapshot reads back as no excess damage.
	ExcessDamaged []ExcessDamageRecord `json:"excessDamaged,omitempty"`
	// DamagedObjects records which permanent OBJECTS each source dealt
	// damage to this turn (#1946): one entry per damage event to a
	// permanent, in the order the damage was dealt, each side named by
	// instance ID and ObjectEpoch (CR 400.7). Read through
	// ObjectDealtDamageToObjectThisTurn and its siblings
	// (dealt_damage_by.go): "creatures dealt damage by this creature this
	// turn" (Bone Shaman, Runesword, Kumano). Never deduplicated, so an
	// index into it is a moment in the turn (Mod.DamageSince). Additive:
	// omitted when empty, so an older snapshot reads back as no records.
	DamagedObjects []ObjectDamageRecord `json:"damagedObjects,omitempty"`
	// DamagedPlayers records how much damage each source OBJECT dealt to
	// each player this turn (#5674): one entry per damage event to a
	// player, combat or not, in the order the damage was dealt, the
	// source named by instance ID and ObjectEpoch (CR 400.7). Read through
	// DamageDealtToPlayerThisTurnByObjectForEffect
	// (damage_to_player_by.go): "if it has dealt 10 or more damage to
	// that player this turn" (Vessel of the All-Consuming). Additive:
	// omitted when empty, so an older snapshot reads back as no records.
	DamagedPlayers []PlayerDamageRecord `json:"damagedPlayers,omitempty"`
	// LoopRun is Resolved restarted at every player decision: the
	// CR 732 loop breaker's count of how many times one ability has
	// resolved with nobody casting, activating, answering a prompt
	// or declaring a creature in between. Reset to nil by
	// notePlayerDecisionLocked; read by loopSuspectedLocked and
	// nothing else. See loop_breaker.go (#628).
	//
	// Keyed by TallyKey — the CARD, not the object (#936). A blink
	// loop is a loop however many objects it mints on the way round,
	// and this is the count that must NOT restart when the permanent
	// leaves and re-enters.
	LoopRun map[string]int `json:"loopRun,omitempty"`
	// LoopAllowance is the CR 732 shortcut the loop's controller
	// agreed to, keyed like LoopRun (per CARD): how many more resolutions of
	// that ability the table runs before the breaker asks again.
	// Written by ResolveLoopShortcut, decremented by
	// noteResolutionForLoopLocked, cleared by
	// notePlayerDecisionLocked with everything else. Nil is the
	// ordinary state: nobody has taken a shortcut this turn.
	//
	// It is the ONLY counter #804 adds. The detector is still
	// loopSuspectedLocked over LoopRun; this says whether the answer
	// it gives is news. See loop_breaker.go (#804).
	LoopAllowance map[string]int `json:"loopAllowance,omitempty"`
	// LoopLow and LoopLowSet are the lowest count of work left on the
	// stack (StackMeta plus PendingTriggers) seen as a TRIGGERED
	// ability began to resolve, since the last player decision (#2450,
	// ADR 0055's 2026-10-07 amendment, option A). A resolution that
	// finds the count strictly below the low is a batch draining, not a
	// loop, and restarts the runs (noteLoopProgressLocked). Cleared by
	// notePlayerDecisionLocked with everything else.
	LoopLow    int  `json:"loopLow,omitempty"`
	LoopLowSet bool `json:"loopLowSet,omitempty"`
	// LoopActLow and LoopActLowSet are LoopLow for ACTIVATED
	// resolutions (#7354): a batch of one activated ability stacked
	// before a decision and draining after it makes new lows here and
	// restarts the runs. Kept apart from LoopLow so an activation that
	// empties the stack cannot hide the trigger batch it causes.
	// Cleared by notePlayerDecisionLocked. Additive: an older snapshot
	// reads back as no low yet.
	LoopActLow    int  `json:"loopActLow,omitempty"`
	LoopActLowSet bool `json:"loopActLowSet,omitempty"`
	// LoopActivated is the key of the activated ability the last
	// decision activated (#810's notePlayerActivationLocked), whose run
	// a draining batch does NOT restart: an activation loop is fed one
	// activation at a time, and the triggers each activation causes may
	// well drain between activations. Empty when the last decision was
	// not an activation.
	LoopActivated string `json:"loopActivated,omitempty"`
	// LoopProgressed marks a new lowest life total or a new highest
	// poison count since the last triggered resolution (#2450, option
	// B). noteLoopWorkLocked applies it as the next triggered ability
	// begins to resolve, and clears it.
	LoopProgressed bool `json:"loopProgressed,omitempty"`
	// LoopRepeat is, per loop key (TallyKey, like LoopRun), the
	// position of the game the last time that triggered ability began
	// to resolve, as a fingerprint (loopPositionLocked). Taken only
	// once the key's run is one short of the threshold, so an ordinary
	// turn never pays for it. Two equal fingerprints in a row mean one
	// whole iteration of the loop changed nothing at all, which is
	// what makes a mandatory loop CR 732.4's draw (#2506, ADR 0055's
	// 2026-10-15 amendment). Cleared with the runs.
	LoopRepeat map[string]string `json:"loopRepeat,omitempty"`
	// LoopBeats is the loop cycle detector's history this turn (ADR
	// 0253, #10139): a beat per resolution and per player decision, the
	// last few dozen only. Not cleared by a decision: a decision is a
	// beat of an optional loop. Additive: an older snapshot reads back
	// as no history.
	LoopBeats []LoopBeat `json:"loopBeats,omitempty"`
	// Casts is every spell cast this turn, TABLE-WIDE, in cast order:
	// the instance ID of each spell as it went on the stack. Read
	// through Game.SpellsCastBeforeThisTurn.
	//
	// The one cell of this struct that is a LIST rather than a count,
	// because the question it answers is about an object's POSITION.
	// Storm (CR 702.40a) copies a spell "for each other spell that was
	// cast before it this turn", and no total can say which casts came
	// before a named one. See ADR 0086.
	//
	// Three properties, each of them a thing a count or a log scan
	// gets wrong (ADR 0086 Decision 1):
	//
	//   - Table-wide. CR 702.40a says "each other spell", not "each
	//     other spell you cast". Game.SpellsCastThisTurn is the
	//     per-player tally and stays exactly what it was.
	//   - Recorded AT THE CAST, like EnteredSubtypes and
	//     SacrificedSubtypes above and for the same reason (#596): a
	//     spell that was cast and then COUNTERED was still cast, and
	//     by the time storm asks, the card may be in a graveyard, in
	//     exile or (a token copy) nowhere at all. An ID recorded here
	//     is immune to every one of those.
	//   - Spells only. Playing a land is a special action (CR 116.2a)
	//     and emits no EventCast, so the land branch of CastSpell
	//     never reaches this list; a spell COPY is created and not
	//     cast (CR 707.10) and emits no EventCast either, so a storm
	//     chain counts only the real casts, as printed.
	Casts []uuid.UUID `json:"casts,omitempty"`
	// FirstEvent is the index into Game.Events at which this turn
	// began; EventsThisTurn slices from it.
	FirstEvent int `json:"firstEvent,omitempty"`
	// MonarchAtStart is who was the monarch as this turn began (#1722)
	// — Knights of the Black Rose's "if you were the monarch as the
	// turn began". Read through Game.MonarchAsTurnBegan. A stamp taken
	// in resetTurnTallyLocked rather than a walk back through the event
	// log, so it clones, snapshots and undoes with the rest of the
	// turn's record. uuid.Nil when nobody was.
	MonarchAtStart uuid.UUID `json:"monarchAtStart,omitempty"`
	// PrevNoncombatVictims are the players who were dealt noncombat
	// damage during the PREVIOUS turn (#3172, Command the Stage's "if an
	// opponent was dealt noncombat damage last turn"). A stamp taken in
	// resetTurnTallyLocked from the turn that is ending, so it clones,
	// snapshots and undoes with the rest of the tally. Read through
	// Game.WasDealtNoncombatDamageLastTurn.
	PrevNoncombatVictims []uuid.UUID `json:"prevNoncombatVictims,omitempty"`
	// PermanentDamagers are the permanents that dealt damage to a player
	// this turn, by name and victim, and PrevPermanentDamagers the previous
	// turn's list, stamped in resetTurnTallyLocked (Herald of Vengeance's
	// "a permanent that dealt damage to you last turn", S8-30,
	// damaged_by_name_last_turn.go). Additive: a file without them restores
	// empty lists (weaker, never stronger).
	PermanentDamagers     []PermanentDamagerRecord `json:"permanentDamagers,omitempty"`
	PrevPermanentDamagers []PermanentDamagerRecord `json:"prevPermanentDamagers,omitempty"`
	// StackSourcesHigh is the greatest number of spells and abilities from
	// different sources on the stack at once this turn (Geometric Weird,
	// S8-30, stack_sources_tally.go). Additive: a file without it restores
	// zero, the mark rebuilt by the next put.
	StackSourcesHigh int `json:"stackSourcesHigh,omitempty"`
	// PrevLifeLosers are the players who lost life during the PREVIOUS
	// turn (Feast on the Fallen's "if an opponent lost life last turn").
	// Stamped in resetTurnTallyLocked from the turn that is ending, like
	// PrevNoncombatVictims. Read through Game.LostLifeLastTurnForEffect.
	PrevLifeLosers []uuid.UUID `json:"prevLifeLosers,omitempty"`
	// ModesChosen is "choose one that hasn't been chosen this turn"
	// (ADR 0097, #1749): the option indexes each modal ability has
	// chosen this turn, ascending, keyed by ObjectTallyKey(source,
	// epoch, label) — PER OBJECT for #936's reason, so a permanent
	// that left and came back chooses afresh, and never per
	// controller, so a change of control keeps it (the Demonic Pact
	// ruling). Written when the mode is CHOSEN, not at resolution,
	// and flushed with the rest of the tally when the turn begins.
	// Read through Game.modesChosenLocked. See mode_memory.go.
	ModesChosen map[string][]int `json:"modesChosen,omitempty"`
	// GrantedAltCostsClaimed is the once-each-turn granted alternative
	// costs claimed this turn (#3174: Warped Space, Access Maze), keyed
	// by ObjectTallyKey(source, epoch, offer key): PER OBJECT, so two
	// such permanents give two claims and one that left and came back
	// has a fresh one (CR 400.7). Written as the spell becomes cast;
	// read by GrantedAlternativeCost.gatedOn. Additive within schema v9.
	GrantedAltCostsClaimed map[string]int `json:"grantedAltCostsClaimed,omitempty"`
	// ReplacementsApplied is the "first time each turn" replacements
	// already applied this turn (Reed Richards, Smartest Man), keyed by
	// ObjectTallyKey(source, epoch, label): PER OBJECT (CR 614.5, 400.7).
	// Written by the replacement's Replace, read by its AppliesTo; see
	// replacement_turn_mark.go. Additive within schema v9.
	ReplacementsApplied map[string]int `json:"replacementsApplied,omitempty"`
	// Attacks is every attack declared this turn, in declaration order
	// (ADR 0059 Decision 8): one record per attacking creature per
	// declaration, so a creature that attacks in two combats has two.
	// Read through TimesAttackedThisTurn and its siblings — "untap all
	// creatures that attacked this turn" (Relentless Assault), "attacks
	// for the first time each turn" (Aurelia, the Warleader).
	Attacks []AttackRecord `json:"attacks,omitempty"`
	// CombatBlocks is every pair "this creature blocked that attacker"
	// made this turn (#6193): by the block declaration, by a creature put
	// onto the battlefield blocking, or by an effect (BlockAttackersForEffect),
	// each under the combat phase it was made in. "Creatures it was
	// blocking that hadn't become blocked by another creature this combat
	// become unblocked" (Balduvian Warlord) reads it after the other
	// blocker has left combat, which the live blocking fields cannot say.
	// Additive: an older snapshot reads none.
	CombatBlocks []CombatBlockRecord `json:"combatBlocks,omitempty"`
	// CouldAttack is every creature OBJECT that could have been declared
	// as an attacker in a declare attackers step this turn (#6211, CR
	// 508.1a, 508.1c): Season of the Witch's "except for creatures that
	// couldn't attack". Written as each attack declaration passes its
	// checkpoint (recordCouldAttackLocked); one entry per object, in
	// order. Additive: an older snapshot reads none.
	CouldAttack []ObjectRef `json:"couldAttack,omitempty"`
	// BecameTapped counts, per OBJECT, how many times each permanent
	// became tapped this turn (#4576, CR 701.26a): Captain America,
	// Living Legend's "if it's the first time that creature has become
	// tapped this turn". Keyed by ObjectTallyKey(id, epoch, "tapped"),
	// so a permanent that left and came back is a new object with no
	// taps of its own (CR 400.7) and a change of control keeps the
	// count. Written by the tally listener from the two ways a creature
	// becomes tapped: an EventTapCard (a cost, an effect, a mana
	// ability, the sandbox), and an EventAttack whose attacker is
	// tapped as the declaration is announced, because the engine taps
	// an attacker without an EventTapCard (a vigilance attacker is not
	// tapped, so it counts nothing). A permanent that ENTERS tapped
	// never became tapped, so it counts nothing either. Read through
	// TimesBecameTappedThisTurn. Additive within the snapshot schema:
	// omitted when empty, flushed with the rest of the tally when the
	// turn begins.
	BecameTapped map[string]int `json:"becameTapped,omitempty"`
	// Blocked counts, per OBJECT, how many attackers each creature was
	// declared to block this turn (Gideon's Triumph's "a creature that
	// attacked or blocked this turn"): one per EventBlock, keyed by
	// ObjectTallyKey(id, epoch, "blocked"), so a creature that left and came
	// back is a new object (CR 400.7). Read through BlockedThisTurn.
	// Additive within the snapshot schema: omitted when empty, flushed with
	// the rest of the tally when the turn begins.
	Blocked map[string]int `json:"blocked,omitempty"`
	// CountersPut counts, per OBJECT, how many times counters were put on
	// each permanent this turn (Stalwart Successor's "if it's the first
	// time counters have been put on that creature this turn"): one per
	// EventCounterPlaced that raised a kind's count, so two kinds placed at
	// once count twice, and a removal counts nothing. Keyed by
	// ObjectTallyKey(id, epoch, "counters"), so a permanent that left and
	// came back is a new object (CR 400.7). Read through
	// TimesCountersPutThisTurn. Additive within the snapshot schema:
	// omitted when empty, flushed with the rest of the tally.
	CountersPut map[string]int `json:"countersPut,omitempty"`
	// PlusOneCountersPut is CountersPut for +1/+1 counters alone
	// (Axgard Artisan's and Botanical Brawler's "for the first time each
	// turn" / "if it's the first time +1/+1 counters have been put on that
	// permanent this turn"): one per EventCounterPlaced that raised the
	// +1/+1 count, keyed by ObjectTallyKey(id, epoch, "plusOneCounters").
	// Read through TimesPlusOneCountersPutThisTurn. Additive within the
	// snapshot schema: omitted when empty, flushed with the rest of the
	// tally.
	PlusOneCountersPut map[string]int `json:"plusOneCountersPut,omitempty"`
	// Exerts is every exert this turn, in order (ADR 0130 §1, CR
	// 701.43): one record per exert, so a creature exerted in two
	// combats has two. Written only by exertLocked; read through
	// ExertedThisTurn (Combat Celebrant's "if this creature hasn't
	// been exerted this turn"). Additive within v7: omitted when empty.
	Exerts []ExertRecord `json:"exerts,omitempty"`
	// Crews is every creature tapped to pay a crew or saddle cost this
	// turn, in payment order (ADR 0186 §1, CR 702.122b-c, CR 702.171c):
	// one record per creature per payment, naming the Vehicle or Mount
	// and the creature as the OBJECTS they were when the cost was paid.
	// Written only by recordCrewLocked, at payment and not at resolution,
	// so a crew ability that was countered still left its records. It
	// outlives both objects, which is why "creatures that saddled it"
	// survives the Mount leaving (Fortune, Loyal Steed's ruling). Read
	// through CrewRecordsForEffect and the two creature readers built on
	// it. Additive within v8: omitted when empty.
	Crews []CrewRecord `json:"crews,omitempty"`
	// BecameCrewed is every Vehicle whose crew ability resolved this
	// turn, one entry per resolution, as the OBJECT it was (CR 702.122e,
	// #5671). Written only by noteCrewAbilityResolvedLocked; it is what
	// EventBecameCrewed's Amount counts, so "becomes crewed for the
	// first time each turn" (Mindlink Mech) holds whether or not the
	// first trigger found a target. Additive within v9: omitted when
	// empty.
	BecameCrewed []ObjectRef `json:"becameCrewed,omitempty"`
	// StepsBegun and PhasesBegun count the steps and phase families
	// that have begun this turn; PhaseStarted is the PhaseID of the
	// phase the last count opened. They are what Turn.StepOrdinal and
	// Turn.PhaseOrdinal are read from (turn_plan.go).
	StepsBegun   map[Step]int      `json:"stepsBegun,omitempty"`
	PhasesBegun  map[PhaseKind]int `json:"phasesBegun,omitempty"`
	PhaseStarted int               `json:"phaseStarted,omitempty"`
	// PermissionTypes is the per-type budget a STANDING permission has
	// spent this turn (#2167, ADR 0066's 2026-10-09 amendment):
	// Muldrotha, the Gravetide's "a land and a permanent spell of each
	// permanent type", one cell per (holder, granting object, card
	// type), keyed by permissionTypeTallyKey. Per OBJECT, for #936's
	// reason, so a new Muldrotha this turn grants a fresh set (ruling
	// 2020-11-10), and per HOLDER, so a Muldrotha that changes control
	// opens its new controller's own set. A stored permission keeps its
	// spent types on itself (CastPermission.PerTypeUsed); a derived one
	// has nowhere to keep them, so they are here and the derivation
	// reads them back. Additive within v7: omitted when empty.
	PermissionTypes map[string]int `json:"permissionTypes,omitempty"`
}

// AttackRecord is one creature declared as an attacker (CR 508.1).
// Epoch is the attacker's Card.ObjectEpoch at the declaration, so a
// creature that left the battlefield and came back is a new object
// with no attacks of its own (CR 400.7). PhaseID is the combat phase
// it attacked in.
//
// PlaneswalkerController is, when Defender is a planeswalker, the
// player who controlled it as the attack was declared (#2719): "each
// opponent who attacked you or a planeswalker you control this turn"
// (Sandswirl Wanderglyph) is asked later in the turn, when that
// planeswalker may have died or changed hands. uuid.Nil for an attack
// on a player or a battle (a battle you protect is not a planeswalker
// you control, the card's ruling).
//
// Battle is true when Defender was a battle as the attack was declared
// (#5649): "as long as it attacked a battle this turn" (War Historian)
// is asked after combat, when that battle may have been defeated, and
// Defender alone is then an id that names nothing. Frozen at the
// declaration, so a reselect later in the combat changes nothing: the
// creature is "still considered to have attacked the player or
// permanent chosen as it was declared as an attacker" (CR 508.7a).
// Additive within the snapshot schema: omitted when false.
type AttackRecord struct {
	Attacker               uuid.UUID `json:"attacker"`
	Epoch                  int       `json:"epoch,omitempty"`
	Defender               uuid.UUID `json:"defender,omitempty"`
	PhaseID                int       `json:"phaseId,omitempty"`
	PlaneswalkerController uuid.UUID `json:"planeswalkerController,omitempty"`
	Battle                 bool      `json:"battle,omitempty"`
	// Controller and Subtypes are the attacker as it was declared
	// (S82, Ramses, Assassin Lord): "attacked this turn by an Assassin
	// you controlled" is asked after the Assassin may have died or
	// changed hands, so who controlled it and what it was are frozen at
	// the declaration. AllTypes marks a changeling (CR 702.73a). Read
	// through AttackedByCreatureTypeThisTurn. Additive within the
	// snapshot schema: omitted when empty.
	Controller uuid.UUID `json:"controller,omitempty"`
	Subtypes   []string  `json:"subtypes,omitempty"`
	AllTypes   bool      `json:"allTypes,omitempty"`
	// Enchantment and FaceDown are two more facts about the attacker as
	// it was declared (S82 GAP6, Creepy Crawler's "afraid of you": an
	// enchantment or face-down creature you control attacked them). Read
	// through AfraidOf. Additive within the snapshot schema.
	Enchantment bool `json:"enchantment,omitempty"`
	FaceDown    bool `json:"faceDown,omitempty"`
}

// attackIsPlayersLocked reports whether `a`, an attack of the turn in
// progress, was made by a creature `player` controlled as it was
// declared. Under shared team turns both active players attack in one
// declaration (CR 805.10b) and each attack stays its controller's (#8703).
// A record written before attack records named their controller (S82) is
// the active seat's.
//
// Caller must hold g.mu.
func (g *Game) attackIsPlayersLocked(a AttackRecord, player uuid.UUID) bool {
	if a.Controller == uuid.Nil {
		return player != uuid.Nil && player == g.activeSeatIDLocked()
	}
	return a.Controller == player
}

// AttackIsPlayersForEffect is attackIsPlayersLocked for a card's own
// count of "the players you attacked".
//
// Caller must hold g.mu.
func (g *Game) AttackIsPlayersForEffect(a AttackRecord, player uuid.UUID) bool {
	return g.attackIsPlayersLocked(a, player)
}

// DeclaredAsAttackerThisCombat reports whether the OBJECT `c` is now
// was declared as an attacker during the combat phase in progress
// (#6190): Hollow Warrior's "not declared as an attacking ... creature
// this combat", which stays true for a creature since removed from
// combat, because the declaration is history (CR 508.1).
//
// Caller must hold g.mu.
func (g *Game) DeclaredAsAttackerThisCombat(c *Card) bool {
	if c == nil {
		return false
	}
	for _, a := range g.TurnTally.Attacks {
		if a.Attacker == c.InstanceID && a.Epoch == c.ObjectEpoch && a.PhaseID == g.Turn.PhaseID {
			return true
		}
	}
	return false
}

// DeclaredAsBlockerThisCombat is DeclaredAsAttackerThisCombat's block
// half (#6190), off the per-pair block record the turn already keeps
// (TurnTally.CombatBlocks, #6193): the blocks this object made in the
// combat phase in progress, however they were made — the declaration, a
// creature put onto the battlefield blocking, or an effect. It stays
// true for a creature since removed from combat, because the record is
// history.
//
// Caller must hold g.mu.
func (g *Game) DeclaredAsBlockerThisCombat(c *Card) bool {
	if c == nil {
		return false
	}
	for _, b := range g.TurnTally.CombatBlocks {
		if b.Blocker.ID == c.InstanceID && b.Blocker.Epoch == c.ObjectEpoch && b.PhaseID == g.Turn.PhaseID {
			return true
		}
	}
	return false
}

// AttackedYouOrYourPlaneswalkerThisTurn reports whether `player`
// attacked `you`, or a planeswalker `you` controlled as the attack was
// declared, this turn: Sandswirl Wanderglyph's "each opponent who
// attacked you or a planeswalker you control this turn" (#2719).
//
// Only an active player declares attackers (CR 508.1), so `player` must
// be one to have any; under shared team turns a teammate's attacks are
// theirs (attackIsPlayersLocked). An attack on a battle is neither.
//
// Caller must hold g.mu.
func (g *Game) AttackedYouOrYourPlaneswalkerThisTurn(player, you uuid.UUID) bool {
	if player == uuid.Nil || you == uuid.Nil || player == you || !g.IsActiveTeamPlayerLocked(player) {
		return false
	}
	for _, a := range g.TurnTally.Attacks {
		if (a.Defender == you || a.PlaneswalkerController == you) && g.attackIsPlayersLocked(a, player) {
			return true
		}
	}
	return false
}

// TimesAttackedThisTurn is how many times the OBJECT `cardID` names
// now has been declared as an attacker this turn — "whenever ~ attacks
// for the first time each turn" is this reading 1 as the trigger
// fires (the tally listener runs ahead of the trigger harvester).
//
// Caller must hold g.mu.
func (g *Game) TimesAttackedThisTurn(cardID uuid.UUID) int {
	if cardID == uuid.Nil || len(g.TurnTally.Attacks) == 0 {
		return 0
	}
	epoch := g.objectEpochLocked(cardID)
	n := 0
	for _, a := range g.TurnTally.Attacks {
		if a.Attacker == cardID && a.Epoch == epoch {
			n++
		}
	}
	return n
}

// CreaturesAttackedThisTurn is how many distinct creatures were declared
// as attackers this turn, whoever controls them: The Mary Janes' "costs
// {1} less to cast for each creature that attacked this turn". A creature
// that attacked in two combats counts once; one that left and came back is
// a new object (CR 400.7) and counts again. Creatures that have since left
// the battlefield still count (they attacked).
//
// Caller must hold g.mu.
func (g *Game) CreaturesAttackedThisTurn() int {
	type obj struct {
		id    uuid.UUID
		epoch int
	}
	seen := map[obj]bool{}
	for _, a := range g.TurnTally.Attacks {
		seen[obj{a.Attacker, a.Epoch}] = true
	}
	return len(seen)
}

// noteBecameTappedLocked counts one tap of the object `cardID` names.
// A fresh map every time, never a write into shared storage: the undo
// clone holds the old one (#1238's reason).
//
// Caller must hold g.mu.
func (g *Game) noteBecameTappedLocked(cardID uuid.UUID) {
	if cardID == uuid.Nil {
		return
	}
	key := g.objectTallyKeyLocked(cardID, "tapped")
	next := make(map[string]int, len(g.TurnTally.BecameTapped))
	maps.Copy(next, g.TurnTally.BecameTapped)
	next[key]++
	g.TurnTally.BecameTapped = next
}

// noteBlockedLocked counts one block declared by the object `cardID` names.
// A fresh map every time, as noteBecameTappedLocked does.
//
// Caller must hold g.mu.
func (g *Game) noteBlockedLocked(cardID uuid.UUID) {
	if cardID == uuid.Nil {
		return
	}
	key := g.objectTallyKeyLocked(cardID, "blocked")
	next := make(map[string]int, len(g.TurnTally.Blocked))
	maps.Copy(next, g.TurnTally.Blocked)
	next[key]++
	g.TurnTally.Blocked = next
}

// BlockedThisTurn reports whether the object `cardID` names was declared as
// a blocker this turn: "creatures that blocked this turn". It reads the
// object as it is now, so a creature that left and came back is a new
// object that has blocked nothing (CR 400.7).
//
// Caller must hold g.mu.
func (g *Game) BlockedThisTurn(cardID uuid.UUID) bool {
	if cardID == uuid.Nil || len(g.TurnTally.Blocked) == 0 {
		return false
	}
	return g.TurnTally.Blocked[g.objectTallyKeyLocked(cardID, "blocked")] > 0
}

// noteCountersPutLocked counts one placement of counters on the object
// `cardID` names. Caller must hold g.mu.
func (g *Game) noteCountersPutLocked(cardID uuid.UUID) {
	key := g.objectTallyKeyLocked(cardID, "counters")
	next := make(map[string]int, len(g.TurnTally.CountersPut))
	maps.Copy(next, g.TurnTally.CountersPut)
	next[key]++
	g.TurnTally.CountersPut = next
}

// notePlusOneCountersPutLocked counts one placement of +1/+1 counters on
// the object `cardID` names. Caller must hold g.mu.
func (g *Game) notePlusOneCountersPutLocked(cardID uuid.UUID) {
	key := g.objectTallyKeyLocked(cardID, "plusOneCounters")
	next := make(map[string]int, len(g.TurnTally.PlusOneCountersPut))
	maps.Copy(next, g.TurnTally.PlusOneCountersPut)
	next[key]++
	g.TurnTally.PlusOneCountersPut = next
}

// TimesPlusOneCountersPutThisTurn is how many times +1/+1 counters have
// been put on the OBJECT `cardID` names this turn: "the first time +1/+1
// counters have been put on it this turn" is this reading 1 as the
// trigger fires (the tally listener runs ahead of the trigger harvester).
//
// Caller must hold g.mu.
func (g *Game) TimesPlusOneCountersPutThisTurn(cardID uuid.UUID) int {
	if cardID == uuid.Nil || len(g.TurnTally.PlusOneCountersPut) == 0 {
		return 0
	}
	return g.TurnTally.PlusOneCountersPut[g.objectTallyKeyLocked(cardID, "plusOneCounters")]
}

// TimesCountersPutThisTurn is how many times counters have been put on
// the OBJECT `cardID` names this turn. "If it's the first time counters
// have been put on that creature this turn" is this reading 1 as the
// trigger fires (the tally listener runs ahead of the trigger harvester).
//
// Caller must hold g.mu.
func (g *Game) TimesCountersPutThisTurn(cardID uuid.UUID) int {
	if cardID == uuid.Nil || len(g.TurnTally.CountersPut) == 0 {
		return 0
	}
	return g.TurnTally.CountersPut[g.objectTallyKeyLocked(cardID, "counters")]
}

// TimesBecameTappedThisTurn is how many times the OBJECT `cardID`
// names now has become tapped this turn (#4576). "If it's the first
// time that creature has become tapped this turn" is this reading 1
// as the trigger fires (the tally listener runs ahead of the trigger
// harvester). A permanent that came back from another zone this turn
// is a new object and reads 0 until it taps (CR 400.7).
//
// Caller must hold g.mu.
func (g *Game) TimesBecameTappedThisTurn(cardID uuid.UUID) int {
	if cardID == uuid.Nil || len(g.TurnTally.BecameTapped) == 0 {
		return 0
	}
	return g.TurnTally.BecameTapped[g.objectTallyKeyLocked(cardID, "tapped")]
}

// AttackedThisTurn reports whether the object `cardID` names attacked
// this turn: "creatures that attacked this turn".
//
// Caller must hold g.mu.
func (g *Game) AttackedThisTurn(cardID uuid.UUID) bool {
	return g.TimesAttackedThisTurn(cardID) > 0
}

// AttackedBattleThisTurn reports whether the object `cardID` names was
// declared as an attacker attacking a battle this turn (#5649): War
// Historian's "as long as it attacked a battle this turn". It reads
// what each attack was aimed at as it was declared (CR 508.1b), so it
// stays true once the battle is defeated or the combat is over, a
// creature whose attack was reselected onto a battle did not attack one
// (CR 508.7a), and neither did one put onto the battlefield attacking a
// battle (CR 508.4). A creature that left and came back is a new object
// with no attacks of its own (CR 400.7).
//
// Caller must hold g.mu.
func (g *Game) AttackedBattleThisTurn(cardID uuid.UUID) bool {
	if cardID == uuid.Nil || len(g.TurnTally.Attacks) == 0 {
		return false
	}
	epoch := g.objectEpochLocked(cardID)
	for _, a := range g.TurnTally.Attacks {
		if a.Battle && a.Attacker == cardID && a.Epoch == epoch {
			return true
		}
	}
	return false
}

// ObjectAttackedThisTurn is AttackedThisTurn for an object named by
// its ref rather than by where its card is now — an intervening "if ~
// attacked this turn" rechecked as the ability resolves (CR 603.4),
// which reads the source's last known information once it has left the
// battlefield (CR 608.2h). Taigam, Ojutai Master.
//
// Caller must hold g.mu.
func (g *Game) ObjectAttackedThisTurn(ref ObjectRef) bool {
	if ref.ID == uuid.Nil {
		return false
	}
	for _, a := range g.TurnTally.Attacks {
		if a.Attacker == ref.ID && a.Epoch == ref.Epoch {
			return true
		}
	}
	return false
}

// AttackersThisCombatForEffect is every object declared as an attacker
// in the combat phase in progress, each once, first declared first:
// "if Kytheon and at least two other creatures attacked this combat"
// (#2567). It reads this turn's attack records for the current
// Turn.PhaseID, so an additional combat phase is a combat of its own,
// a creature that attacked and has since left the battlefield still
// counts, and one put onto the battlefield attacking never does (it was
// never declared, CR 508.4; the Kytheon ruling). Empty outside a combat
// phase's records.
//
// Caller must hold g.mu.
func (g *Game) AttackersThisCombatForEffect() []ObjectRef {
	var out []ObjectRef
	seen := map[ObjectRef]bool{}
	for _, a := range g.TurnTally.Attacks {
		ref := ObjectRef{ID: a.Attacker, Epoch: a.Epoch}
		if a.PhaseID != g.Turn.PhaseID || seen[ref] {
			continue
		}
		seen[ref] = true
		out = append(out, ref)
	}
	return out
}

// AttackedPlayersThisTurn is the players the object `cardID` names has
// attacked this turn, first attack first and each once. An attack on a
// planeswalker or a battle is not an attack on a player.
//
// Caller must hold g.mu.
func (g *Game) AttackedPlayersThisTurn(cardID uuid.UUID) []uuid.UUID {
	if cardID == uuid.Nil {
		return nil
	}
	epoch := g.objectEpochLocked(cardID)
	var out []uuid.UUID
	seen := map[uuid.UUID]bool{}
	for _, a := range g.TurnTally.Attacks {
		if a.Attacker != cardID || a.Epoch != epoch || seen[a.Defender] {
			continue
		}
		if g.playerByIDLocked(a.Defender) == nil {
			continue
		}
		seen[a.Defender] = true
		out = append(out, a.Defender)
	}
	return out
}

// TallyKey names one printed ability of one CARD: the source's
// instance ID and the stack label it announces with.
//
// This is the CARD-LEVEL projection of the key, and since #936 it has
// exactly two readers left — TurnTally.LoopRun and
// TurnTally.LoopAllowance, the CR 732 loop breaker's pair
// (loop_breaker.go) — plus oncePerBatchFired, which compares its
// entries against the live event batch and so cannot read a stale
// one (event_batch.go).
//
// The breaker wants this projection and not the per-object one: a
// blink loop leaves and re-enters the battlefield on every iteration,
// and a loop is a loop whichever object is running it. Keyed per
// object, its run would reset every iteration and the threshold would
// never be reached — the escape hatch would be created by exactly the
// loops the breaker exists for.
func TallyKey(source uuid.UUID, label string) string {
	return source.String() + "|" + label
}

// ObjectTallyKey names one printed ability of one OBJECT: the
// card-level key plus the epoch that changes when the card changes
// zones (CR 400.7, Card.ObjectEpoch).
//
// This is the projection the CARD-FACING "only once each turn" gates
// read — TurnTally.Resolved and TurnTally.Triggered, through
// ResolvedThisTurn / TriggeredThisTurn — because CR 400.7 makes a
// permanent that leaves and returns a new object, and "whenever …, if
// this is the first time this has happened this turn" is a question
// about the object. A Conclave Mentor blinked in response to its own
// trigger may trigger again; the entries the old object wrote are
// still in the map and are simply unreachable, which is what "no
// memory of its previous existence" means for a map that is flushed
// when the turn ends.
//
// One key with two projections, not two keys: they are the same
// (source, label) pair, and the epoch is the one dimension that says
// which of the two questions is being asked. Which reader uses which
// is the doc comment on each map.
func ObjectTallyKey(source uuid.UUID, epoch int, label string) string {
	return objectTallyPrefix(source, epoch) + label
}

// objectTallyPrefix is ObjectTallyKey with no label — what a
// label-less sum scans for. The epoch sits BEFORE the label
// separator so that prefix is per (object), not per (card).
func objectTallyPrefix(source uuid.UUID, epoch int) string {
	return source.String() + "#" + strconv.Itoa(epoch) + "|"
}

// objectTallyKeyLocked is ObjectTallyKey for the object `source`
// names right now: the epoch is read off the card wherever it
// currently is. A source the engine can no longer find (a token that
// has ceased to exist, CR 111.7) reads as epoch zero, which is a key
// nothing else writes.
//
// Caller must hold g.mu.
func (g *Game) objectTallyKeyLocked(source uuid.UUID, label string) string {
	return ObjectTallyKey(source, g.objectEpochLocked(source), label)
}

// objectEpochLocked returns the current object epoch of the card
// `source` names, or zero when it is nowhere findable. Caller must
// hold g.mu.
func (g *Game) objectEpochLocked(source uuid.UUID) int {
	if c := g.findCardByIDLocked(source); c != nil {
		return c.ObjectEpoch
	}
	return 0
}

// EnergyPaidOrLostThisTurn is how much energy playerID has paid or
// lost this turn (ADR 0129 §6, PlayerTurnTally.EnergyPaidOrLost).
// Caller must hold g.mu.
func (g *Game) EnergyPaidOrLostThisTurn(playerID uuid.UUID) int {
	return g.TurnTally.Players[playerID].EnergyPaidOrLost
}

// CombatDamageTakenThisTurn is the combat damage dealt to playerID this turn
// by any source (PlayerTurnTally.CombatDamageTaken). Caller must hold g.mu.
func (g *Game) CombatDamageTakenThisTurn(playerID uuid.UUID) int {
	return g.TurnTally.Players[playerID].CombatDamageTaken
}

// DamageTakenThisTurn is all the damage, combat or not, dealt to playerID
// this turn by any source (PlayerTurnTally.DamageTaken). Caller must hold
// g.mu.
func (g *Game) DamageTakenThisTurn(playerID uuid.UUID) int {
	return g.TurnTally.Players[playerID].DamageTaken
}

// TurnTallyFor returns playerID's tally for the current turn (the
// zero value when nothing has been counted). Caller must hold g.mu.
func (g *Game) TurnTallyFor(playerID uuid.UUID) PlayerTurnTally {
	return g.TurnTally.Players[playerID]
}

// ResolvedThisTurn reports how many times the ability labelled
// `label` from `source` has resolved this turn. An empty label sums
// every ability of the source.
//
// Per OBJECT (#936, CR 400.7): the count belongs to the permanent
// that resolved it, so a source that has left the battlefield and
// come back this turn answers zero. Caller must hold g.mu.
func (g *Game) ResolvedThisTurn(source uuid.UUID, label string) int {
	return sumTally(g.TurnTally.Resolved, g.objectTallyPrefixLocked(source), label)
}

// discardedThisTurnLabel is the TurnTally.Resolved label under which
// the turn tally records that a card was discarded into a graveyard
// (#4628). Reserved: no card file writes it with NoteDoneThisTurn.
const discardedThisTurnLabel = "discarded"

// DiscardedThisTurn reports whether the card object `cardID` names was
// discarded this turn and is the object that landed in the graveyard
// (CR 702.187b, mayhem). Per OBJECT (CR 400.7): a card that was
// discarded, left the graveyard and came back is a new object, and a
// card put into the graveyard some other way (a mill, a destroyed
// permanent) was never discarded. Flushed with the rest of the turn
// tally, so "this turn" ends with the turn. Caller must hold g.mu.
func (g *Game) DiscardedThisTurn(cardID uuid.UUID) bool {
	return cardID != uuid.Nil && g.ResolvedThisTurn(cardID, discardedThisTurnLabel) > 0
}

// NoteDoneThisTurn records that the instruction the ability labelled
// `label` from `source` carries out ("Do this only once each turn")
// has been performed, for ResolvedThisTurn to read under that same
// label. Use a label of its own, distinct from the stack label: the
// ability's resolution is counted under the stack label whether or not
// the instruction was carried out. Per OBJECT, like the tally it
// writes. Caller must hold g.mu.
func (g *Game) NoteDoneThisTurn(source uuid.UUID, label string) {
	if g.TurnTally.Resolved == nil {
		g.TurnTally.Resolved = map[string]int{}
	}
	g.TurnTally.Resolved[g.objectTallyKeyLocked(source, label)]++
}

// TriggeredThisTurn reports how many times the ability labelled
// `label` from `source` has triggered this turn, "This ability triggers
// only once each turn"'s question. An empty label sums every ability of
// the source that has reached the stack. Per OBJECT, like its sibling
// above. Caller must hold g.mu.
//
// A source leaving the battlefield together with the objects its ability
// watches still sees all of them go (CR 603.10a) as the one permanent it
// was, so while such an exit is under way the question is about that
// permanent, whether or not its own card has moved yet.
func (g *Game) TriggeredThisTurn(source uuid.UUID, label string) int {
	prefix := g.objectTallyPrefixLocked(source)
	if c, leaving := g.simultaneousExitCardLocked(source); leaving {
		prefix = objectTallyPrefix(source, c.ObjectEpoch)
	}
	n := sumTally(g.TurnTally.Triggered, prefix, label)
	if label != "" {
		n = max(n, g.TurnTally.Harvested[prefix+label])
	}
	return n
}

// noteHarvestedLocked records that the ability `key` of `source`, as the
// harvest holds it, has triggered (TurnTally.Harvested). Caller must hold
// g.mu.
func (g *Game) noteHarvestedLocked(source *Card, key string) {
	if source.InstanceID == uuid.Nil || key == "" {
		return
	}
	if g.TurnTally.Harvested == nil {
		g.TurnTally.Harvested = map[string]int{}
	}
	g.TurnTally.Harvested[ObjectTallyKey(source.InstanceID, source.ObjectEpoch, key)]++
}

// objectTallyPrefixLocked is the per-object key prefix for whichever
// object `source` names right now. Caller must hold g.mu.
func (g *Game) objectTallyPrefixLocked(source uuid.UUID) string {
	return objectTallyPrefix(source, g.objectEpochLocked(source))
}

// sumTally reads one cell of a keyed tally, or sums every cell under
// `prefix` when the caller named no label. The prefix carries the
// whole identity of the thing being asked about — a card for
// TallyKey, an object for ObjectTallyKey — so this function does not
// need to know which projection it is walking.
func sumTally(m map[string]int, prefix, label string) int {
	if label != "" {
		return m[prefix+label]
	}
	n := 0
	for k, v := range m {
		if strings.HasPrefix(k, prefix) {
			n += v
		}
	}
	return n
}

// enteredAllCreatureTypes is the EnteredSubtypes key suffix for a
// permanent that entered with every creature type. Not a subtype
// anyone can print, so it never collides with a real one.
const enteredAllCreatureTypes = "*"

// subtypeTallyKey names one (player, subtype) cell of
// TurnTally.EnteredSubtypes or TurnTally.SacrificedSubtypes. Subtypes
// are compared case-insensitively, as everywhere else in the engine.
func subtypeTallyKey(player uuid.UUID, subtype string) string {
	return player.String() + "|" + strings.ToLower(subtype)
}

// EnteredWithSubtypeThisTurn reports how many permanents entered the
// battlefield under playerID's control this turn having `subtype` as
// they entered — "if a Bird, Frog, Otter, or Rat entered the
// battlefield under your control this turn" (Lilypad Village), "for
// each Goblin that entered under your control this turn". A permanent
// that had every creature type counts for any creature type.
//
// "As they entered" is the characteristics the permanent carried at
// its EventETB with the layer pass applied (#2940): its printed values,
// a copy effect it entered under (CR 707.2), the face it entered on, and
// every continuous effect already in force — a Soldier that enters
// under Maskwood Nexus counts as every creature type. The pass is a dry
// run (enteredWithLayersLocked); the opposite case, a static that
// REMOVES a subtype from a permanent as it enters, is read the same way.
//
// Caller must hold g.mu.
func (g *Game) EnteredWithSubtypeThisTurn(playerID uuid.UUID, subtype string) int {
	if playerID == uuid.Nil || subtype == "" {
		return 0
	}
	return subtypeTallyCount(g.TurnTally.EnteredSubtypes, playerID, subtype) +
		g.treatedTallyCountLocked(g.TurnTally.EnteredSubtypes, playerID, subtype)
}

// SacrificedWithSubtypeThisTurn reports how many permanents playerID
// sacrificed this turn having `subtype` as they were sacrificed — "if
// you sacrificed a Food this turn" (Elanor Gardner), "for each
// Treasure you sacrificed this turn". A permanent that had every
// creature type counts for any creature type.
//
// "As they were sacrificed" is the reading its EnteredSubtypes twin
// documents, and the reason this is a tally rather than an event-log
// walk is #596: a sacrificed TOKEN — which is what most of the cards
// asking this question sacrifice — does not survive in the graveyard
// for a later lookup to read.
//
// Caller must hold g.mu.
func (g *Game) SacrificedWithSubtypeThisTurn(playerID uuid.UUID, subtype string) int {
	if playerID == uuid.Nil || subtype == "" {
		return 0
	}
	return subtypeTallyCount(g.TurnTally.SacrificedSubtypes, playerID, subtype) +
		g.treatedTallyCountLocked(g.TurnTally.SacrificedSubtypes, playerID, subtype)
}

// SacrificedNontokenKey is the pseudo card type under which
// TurnTally.SacrificedCardTypes counts the nontoken permanents a player
// sacrificed this turn: SacrificedWithCardTypeThisTurn(p, SacrificedNontokenKey).
const SacrificedNontokenKey = "nontoken"

// SacrificedWithCardTypeThisTurn reports how many permanents playerID
// sacrificed this turn having card type `cardType` (any case) as they
// were sacrificed — SacrificedWithSubtypeThisTurn's reading, for a card
// type (#5224): "if you've sacrificed an artifact this turn". An
// artifact creature counts once for "artifact"; a token counts.
//
// Caller must hold g.mu.
func (g *Game) SacrificedWithCardTypeThisTurn(playerID uuid.UUID, cardType string) int {
	if playerID == uuid.Nil || cardType == "" {
		return 0
	}
	return g.TurnTally.SacrificedCardTypes[subtypeTallyKey(playerID, cardType)]
}

// EnteredThisTurn reports whether the permanent `cardID` names
// entered the battlefield this turn — Oran-Rief's "each green
// creature that entered this turn".
//
// A tally of ENTRY EVENTS and not a walk of the log (#1009): the
// walk it replaces stopped at EventBeginUpkeep, so a permanent that
// entered during the untap step, before that event, answered "no".
// This answers from the turn boundary the tally is reset at, which
// is the real one.
//
// It is also not summoning sickness: a creature that entered during
// an opponent's turn still carries Card.SummonedThisTurn on yours
// (CR 302.6), and it did not enter this turn.
//
// Caller must hold g.mu.
func (g *Game) EnteredThisTurn(cardID uuid.UUID) bool {
	return cardID != uuid.Nil && g.TurnTally.Entered[cardID] > 0
}

// PlayersDealtCombatDamageThisTurnByName is the set of players a
// creature NAMED `name` under `controller`'s control dealt combat
// damage to this turn — Trygon Predator's "target artifact or
// enchantment THAT PLAYER controls", read by a target predicate that
// is not handed the trigger's event.
//
// Caller must hold g.mu.
func (g *Game) PlayersDealtCombatDamageThisTurnByName(controller uuid.UUID, name string) map[uuid.UUID]bool {
	if name == "" {
		return map[uuid.UUID]bool{}
	}
	return g.combatDamagedPlayersLocked(controller, combatDamageNameKey(name), false)
}

// PlayersDealtCombatDamageThisTurnBySubtype is the same set for a
// SUBTYPE — Alela, Cunning Conqueror's "whenever one or more Faeries
// you control deal combat damage to a player, goad target creature
// that player controls". A creature that had every creature type as
// it dealt the damage (changeling, CR 702.73a) counts for any
// creature type.
//
// Caller must hold g.mu.
func (g *Game) PlayersDealtCombatDamageThisTurnBySubtype(controller uuid.UUID, subtype string) map[uuid.UUID]bool {
	if subtype == "" {
		return map[uuid.UUID]bool{}
	}
	return g.combatDamagedPlayersLocked(controller, combatDamageSubtypeKey(subtype), IsCreatureType(subtype))
}

// PlayersDealtCombatDamageThisTurnByAnySubtype is the set of players
// dealt combat damage this turn by a creature of `subtype` under ANY
// controller — Estinien Varlineau's "dealt combat damage by Estinien
// Varlineau or a Dragon", where the Dragon is whoever's it is. It is
// PlayersDealtCombatDamageThisTurnBySubtype's cell walked once per
// seat as the dealer's controller and unioned, because the tally is
// keyed by that controller and "a Dragon you control" is the other,
// narrower question (#3786). A creature that had every creature type
// as it dealt the damage counts for any creature type (CR 702.73a).
//
// Caller must hold g.mu.
func (g *Game) PlayersDealtCombatDamageThisTurnByAnySubtype(subtype string) map[uuid.UUID]bool {
	out := map[uuid.UUID]bool{}
	if subtype == "" {
		return out
	}
	for _, p := range g.Seats {
		if p == nil {
			continue
		}
		for victim := range g.PlayersDealtCombatDamageThisTurnBySubtype(p.ID, subtype) {
			out[victim] = true
		}
	}
	return out
}

// PlayersDealtCombatDamageThisTurnByCommander is the same set for a
// COMMANDER: a creature that was a commander (Card.IsCommander, whoever
// owns it) and was under `controller`'s control as it dealt the damage
// — freerunning's "with an Assassin or commander" (CR 702.173a,
// #3172).
//
// Caller must hold g.mu.
func (g *Game) PlayersDealtCombatDamageThisTurnByCommander(controller uuid.UUID) map[uuid.UUID]bool {
	return g.combatDamagedPlayersLocked(controller, combatDamageCommanderKey, false)
}

// combatDamagedPlayersLocked collects the seated players with a
// non-empty cell under one identity, folding in the changeling
// bucket when the caller asked about a creature type. Seats are
// walked rather than the map parsed: the map's key is three fields
// glued together and the set of players is short and already to hand.
func (g *Game) combatDamagedPlayersLocked(controller uuid.UUID, identity string, foldChangeling bool) map[uuid.UUID]bool {
	out := map[uuid.UUID]bool{}
	if controller == uuid.Nil || len(g.TurnTally.CombatDamagedPlayers) == 0 {
		return out
	}
	for _, p := range g.Seats {
		if p == nil {
			continue
		}
		n := g.TurnTally.CombatDamagedPlayers[combatDamageTallyKey(controller, identity, p.ID)]
		if foldChangeling {
			n += g.TurnTally.CombatDamagedPlayers[combatDamageTallyKey(controller, combatDamageSubtypeKey(enteredAllCreatureTypes), p.ID)]
		}
		if n > 0 {
			out[p.ID] = true
		}
	}
	return out
}

// DamageDealtRecord is one creature object having dealt damage to one
// player (#2149). Epoch is the dealer's Card.ObjectEpoch when it dealt
// the damage (CR 400.7). Combat marks combat damage (CR 510); a
// creature that dealt both kinds this turn has two records.
type DamageDealtRecord struct {
	Source uuid.UUID `json:"source"`
	Epoch  int       `json:"epoch,omitempty"`
	Victim uuid.UUID `json:"victim"`
	Combat bool      `json:"combat,omitempty"`
	// Types is the dealer's creature types as it dealt the damage
	// (CR 608.2h, last known information), lower case and fenced by "|"
	// ("|human|pirate|"; "|*|" for every creature type, CR 702.73a), so
	// "dealt combat damage by three or more Pirates" can be counted after
	// the dealers have died or, for tokens, ceased to exist. Additive:
	// omitted on a record taken before it existed.
	Types string `json:"types,omitempty"`
	// Controller and ManaCost are the dealer's controller and mana cost
	// as it dealt the damage (CR 608.2h; S9-15, #6479): "for each
	// creature you controlled at the time it dealt combat damage to a
	// player this turn, copy a random card with the same mana cost as
	// that creature" (Maelstrom Archangel Avatar). Additive: omitted on a
	// record taken before they existed.
	Controller uuid.UUID `json:"controller,omitempty"`
	ManaCost   string    `json:"manaCost,omitempty"`
}

// CombatDamagePhaseRecord is one creature object that dealt combat damage
// to a player in one combat phase of the turn (Turn.PhaseID), seam S8-08.
type CombatDamagePhaseRecord struct {
	Source uuid.UUID `json:"source"`
	Epoch  int       `json:"epoch,omitempty"`
	Victim uuid.UUID `json:"victim"`
	Phase  int       `json:"phase"`
}

// PlayersDealtCombatDamageThisCombatForEffect is the players the creature
// `cardID` names right now dealt combat damage to in the combat phase in
// progress: "that dealt combat damage to a player this combat" and "that
// player" (Glen Elendra). Nil outside a combat phase, and for a creature
// that left and came back since (a new object, CR 400.7).
//
// Caller must hold g.mu.
func (g *Game) PlayersDealtCombatDamageThisCombatForEffect(cardID uuid.UUID) []uuid.UUID {
	if PhaseOf(g.Turn.Step) != PhaseCombat {
		return nil
	}
	c := findBattlefieldCard(g, cardID)
	if c == nil {
		return nil
	}
	var out []uuid.UUID
	for _, r := range g.TurnTally.CombatDamageByPhase {
		if r.Source == cardID && r.Epoch == c.ObjectEpoch && r.Phase == g.Turn.PhaseID && !slices.Contains(out, r.Victim) {
			out = append(out, r.Victim)
		}
	}
	return out
}

// NoncombatDamageRecord is one amount of noncombat damage dealt
// (#2662). Controller and Colors are the source's as it dealt the
// damage — the damage event's snapshot of it, so a burn spell is read
// as it stood on the stack and a creature that has left as it last
// existed on the battlefield.
type NoncombatDamageRecord struct {
	Source     uuid.UUID `json:"source"`
	Controller uuid.UUID `json:"controller"`
	Colors     []string  `json:"colors,omitempty"`
	Amount     int       `json:"amount"`
	// Victim is the player the damage was dealt to, or uuid.Nil when it
	// was dealt to a permanent (#3172).
	Victim uuid.UUID `json:"victim,omitempty"`
	// Object and ObjectEpoch name the permanent the damage was dealt to
	// (zero when it went to a player), as the object it was then: a
	// permanent that left and came back is a new object (CR 400.7) and was
	// not dealt this damage (Grisly Sigil). Additive (S82).
	Object      uuid.UUID `json:"object,omitempty"`
	ObjectEpoch int       `json:"objectEpoch,omitempty"`
	// SpellTypes are the source's card types as it dealt the damage, set
	// only when the source was a spell on the stack (CR 608.2h last known
	// information): "the last red instant or sorcery spell that dealt damage
	// to you this turn" (Suffocation) reads it after the spell has left the
	// stack. Empty for damage from a permanent or an ability. Additive (S82).
	SpellTypes []string `json:"spellTypes,omitempty"`
}

// recordNoncombatDamageLocked notes `amount` of noncombat damage dealt
// by the damage event's source. A source the engine cannot read is not
// recorded, which errs weaker: no condition can count it. Caller must
// hold g.mu.
func (g *Game) recordNoncombatDamageLocked(ev *ReplacementEvent, amount int) {
	if ev == nil || amount <= 0 {
		return
	}
	src := ev.SourceLKI
	if src == nil {
		src = g.damageSourceLKILocked(ev.DamageSource)
	}
	if src == nil {
		return
	}
	var victim, object uuid.UUID
	var epoch int
	if g.playerByIDLocked(ev.DamageTarget) != nil {
		victim = ev.DamageTarget
	} else if ev.DamageTarget != uuid.Nil {
		object = ev.DamageTarget
		epoch = g.cardObjectEpochLocked(object)
	}
	var spellTypes []string
	if src.SourceIsSpell {
		spellTypes = append(spellTypes, src.Types...)
	}
	g.TurnTally.NoncombatDamage = append(g.TurnTally.NoncombatDamage, NoncombatDamageRecord{
		Source:      ev.DamageSource,
		Controller:  src.Controller,
		Colors:      append([]string(nil), src.Colors...),
		Amount:      amount,
		Victim:      victim,
		Object:      object,
		ObjectEpoch: epoch,
		SpellTypes:  spellTypes,
	})
}

// PermanentWasDealtNoncombatDamageThisTurn reports whether the permanent
// `id`, as the object it is now, was dealt noncombat damage this turn
// (Grisly Sigil). Caller must hold g.mu.
func (g *Game) PermanentWasDealtNoncombatDamageThisTurn(id uuid.UUID) bool {
	epoch := g.cardObjectEpochLocked(id)
	for _, r := range g.TurnTally.NoncombatDamage {
		if r.Object == id && r.ObjectEpoch == epoch {
			return true
		}
	}
	return false
}

// WasDealtNoncombatDamageLastTurn reports whether `player` was dealt
// noncombat damage during the previous turn (#3172): the whole previous
// turn, whoever's it was. False on the first turn of the game. Caller
// must hold g.mu.
func (g *Game) WasDealtNoncombatDamageLastTurn(player uuid.UUID) bool {
	return slices.Contains(g.TurnTally.PrevNoncombatVictims, player)
}

// WasDealtNoncombatDamageThisTurn is WasDealtNoncombatDamageLastTurn for
// the turn in progress (Whiplash Wordsmith's "an opponent was dealt
// noncombat damage this turn"). Caller must hold g.mu.
func (g *Game) WasDealtNoncombatDamageThisTurn(player uuid.UUID) bool {
	for _, r := range g.TurnTally.NoncombatDamage {
		if r.Victim == player {
			return true
		}
	}
	return false
}

// NoncombatDamageThisTurnForEffect is how much noncombat damage sources
// `controller` controlled dealt this turn, counting only sources that
// were `color` ("R") as they dealt it; an empty color counts every
// source. Caller must hold g.mu.
func (g *Game) NoncombatDamageThisTurnForEffect(controller uuid.UUID, color string) int {
	n := 0
	for _, r := range g.TurnTally.NoncombatDamage {
		if r.Controller != controller {
			continue
		}
		if color != "" && !slices.Contains(r.Colors, color) {
			continue
		}
		n += r.Amount
	}
	return n
}

// LastSpellDamageToPlayerThisTurnForEffect is "the last <color> <types> spell
// that dealt damage to you this turn" (Suffocation): the controller of the
// most recent noncombat damage dealt to `victim` this turn by a spell that was
// `color` ("R") and had one of `types` ("Instant", "Sorcery") as it dealt it
// (CR 608.2h). ok is false when no such spell dealt damage to victim.
// Caller must hold g.mu.
func (g *Game) LastSpellDamageToPlayerThisTurnForEffect(victim uuid.UUID, color string, types ...string) (controller uuid.UUID, ok bool) {
	for i := len(g.TurnTally.NoncombatDamage) - 1; i >= 0; i-- {
		r := g.TurnTally.NoncombatDamage[i]
		if r.Victim != victim || len(r.SpellTypes) == 0 {
			continue
		}
		if color != "" && !slices.Contains(r.Colors, color) {
			continue
		}
		for _, t := range types {
			if slices.ContainsFunc(r.SpellTypes, func(have string) bool { return strings.EqualFold(have, t) }) {
				return r.Controller, true
			}
		}
	}
	return uuid.Nil, false
}

// recordDamageDealerLocked notes that the creature `dealer` dealt
// damage to `victim`, once per (object, victim, kind). Only a
// creature is recorded: "a creature that dealt damage to you" is not
// answered by a burn spell or a planeswalker's ability. Caller must
// hold g.mu.
func (g *Game) recordDamageDealerLocked(dealer *Card, victim uuid.UUID, combat bool) {
	if dealer == nil || victim == uuid.Nil || !dealer.IsCreature() {
		return
	}
	if combat && g.playerByIDLocked(victim) != nil {
		ph := CombatDamagePhaseRecord{Source: dealer.InstanceID, Epoch: dealer.ObjectEpoch, Victim: victim, Phase: g.Turn.PhaseID}
		if !slices.Contains(g.TurnTally.CombatDamageByPhase, ph) {
			g.TurnTally.CombatDamageByPhase = append(g.TurnTally.CombatDamageByPhase, ph)
		}
	}
	rec := DamageDealtRecord{Source: dealer.InstanceID, Epoch: dealer.ObjectEpoch, Victim: victim, Combat: combat,
		Types: damageDealerTypesKey(dealer), Controller: dealer.Controller, ManaCost: damageDealerManaCost(dealer)}
	for _, r := range g.TurnTally.DamageDealers {
		if r == rec {
			return
		}
	}
	g.TurnTally.DamageDealers = append(g.TurnTally.DamageDealers, rec)
}

// damageDealerManaCost is DamageDealtRecord.ManaCost: the dealer's mana
// cost now, none for a face-down permanent (CR 708.2a).
func damageDealerManaCost(dealer *Card) string {
	if dealer.FaceDown {
		return ""
	}
	return dealer.CurrentManaCost()
}

// CombatDamageToPlayersByCreaturesYouControlledForEffect lists the
// creature objects that dealt combat damage to a player this turn while
// `controller` controlled them, once per object, each with its mana cost as
// it dealt the damage (Maelstrom Archangel Avatar's "for each creature you
// controlled at the time it dealt combat damage to a player this turn";
// S9-15, #6479). Caller must hold g.mu.
func (g *Game) CombatDamageToPlayersByCreaturesYouControlledForEffect(controller uuid.UUID) []DamageDealtRecord {
	var out []DamageDealtRecord
	for _, r := range g.TurnTally.DamageDealers {
		if !r.Combat || r.Controller != controller || g.playerByIDLocked(r.Victim) == nil {
			continue
		}
		if slices.ContainsFunc(out, func(o DamageDealtRecord) bool { return o.Source == r.Source && o.Epoch == r.Epoch }) {
			continue
		}
		out = append(out, r)
	}
	return out
}

// damageDealerTypesKey is DamageDealtRecord.Types for `dealer`: its
// effective subtypes now, or "|*|" with every creature type.
func damageDealerTypesKey(dealer *Card) string {
	if HasAllCreatureTypes(dealer) {
		return "|*|"
	}
	subs := dealer.Effective().Subtypes
	if len(subs) == 0 {
		return ""
	}
	var b strings.Builder
	b.WriteByte('|')
	for _, st := range subs {
		b.WriteString(strings.ToLower(st))
		b.WriteByte('|')
	}
	return b.String()
}

// CountCreaturesOfTypeThatDealtCombatDamageToThisTurn is how many
// different creature objects of creature type `subtype`, whoever
// controlled them, dealt combat damage to `victim` this turn, each read
// as the type it had as it dealt the damage — Admiral Beckett Brass's
// "dealt combat damage by three or more Pirates this turn". One object
// that dealt damage twice (first strike, then regular) counts once; a
// creature with every creature type counts for any type (CR 702.73a).
//
// Caller must hold g.mu.
func (g *Game) CountCreaturesOfTypeThatDealtCombatDamageToThisTurn(victim uuid.UUID, subtype string) int {
	if victim == uuid.Nil || subtype == "" {
		return 0
	}
	want := "|" + strings.ToLower(subtype) + "|"
	allTypes := IsCreatureType(subtype)
	seen := map[ObjectRef]bool{}
	for _, r := range g.TurnTally.DamageDealers {
		if r.Victim != victim || !r.Combat {
			continue
		}
		if !strings.Contains(r.Types, want) && !(allTypes && r.Types == "|*|") {
			continue
		}
		seen[ObjectRef{ID: r.Source, Epoch: r.Epoch}] = true
	}
	return len(seen)
}

// creaturesThatDealtDamageToLocked is the objects recorded against
// `victim`, first to deal damage first and each once; combatOnly
// narrows to combat damage. Caller must hold g.mu.
func (g *Game) creaturesThatDealtDamageToLocked(victim uuid.UUID, combatOnly bool) []ObjectRef {
	if victim == uuid.Nil {
		return nil
	}
	var out []ObjectRef
	for _, r := range g.TurnTally.DamageDealers {
		if r.Victim != victim || (combatOnly && !r.Combat) {
			continue
		}
		ref := ObjectRef{ID: r.Source, Epoch: r.Epoch}
		dup := false
		for _, o := range out {
			if o == ref {
				dup = true
				break
			}
		}
		if !dup {
			out = append(out, ref)
		}
	}
	return out
}

// CreaturesThatDealtCombatDamageToThisTurn is the creature objects
// that dealt combat damage to `victim` this turn, as they were when
// they dealt it (#2149) — Witch-king of Angmar's "a creature that
// dealt combat damage to you this turn". The refs outlive the
// creatures: one that died, or a token that ceased to exist, is still
// listed, so a reader that wants only the ones still in play checks
// the object is there (ObjectDealtCombatDamageToPlayerThisTurn).
//
// Caller must hold g.mu.
func (g *Game) CreaturesThatDealtCombatDamageToThisTurn(victim uuid.UUID) []ObjectRef {
	return g.creaturesThatDealtDamageToLocked(victim, true)
}

// CreaturesThatDealtDamageToThisTurn is the same list for damage of
// any kind (combat or not): "destroy target creature that dealt
// damage to you this turn" (Spear of Heliod, Retaliate).
//
// Caller must hold g.mu.
func (g *Game) CreaturesThatDealtDamageToThisTurn(victim uuid.UUID) []ObjectRef {
	return g.creaturesThatDealtDamageToLocked(victim, false)
}

// ObjectDealtCombatDamageToPlayerThisTurn reports whether the object
// the card `cardID` names RIGHT NOW is one that dealt combat damage to
// `victim` this turn. A creature that left and came back is a new
// object (CR 400.7) and answers false, because its epoch is not the
// recorded one. A card that is nowhere answers false.
//
// Caller must hold g.mu.
func (g *Game) ObjectDealtCombatDamageToPlayerThisTurn(cardID, victim uuid.UUID) bool {
	return g.objectDealtDamageToPlayerLocked(cardID, victim, true)
}

// ObjectRefDealtCombatDamageToPlayerThisTurn is the same question for
// an object named by its stamped ref rather than by whatever the card
// is right now: "dealt combat damage by Estinien Varlineau" as that
// ability resolves, where Estinien may have died or been exiled in
// response and the ability still counts the damage the OBJECT dealt
// (CR 608.2h, last known information). A ref whose epoch is not the
// recorded one answers false, so a creature that left and came back is
// a stranger (CR 400.7). The card does not have to exist anywhere.
//
// Caller must hold g.mu.
func (g *Game) ObjectRefDealtCombatDamageToPlayerThisTurn(ref ObjectRef, victim uuid.UUID) bool {
	if ref.ID == uuid.Nil || victim == uuid.Nil {
		return false
	}
	for _, r := range g.TurnTally.DamageDealers {
		if r.Source == ref.ID && r.Epoch == ref.Epoch && r.Victim == victim && r.Combat {
			return true
		}
	}
	return false
}

// ObjectRefDealtDamageToPlayerThisTurn is ObjectRefDealtCombatDamageToPlayerThisTurn
// for damage of any kind (combat or not): "target player dealt damage by this
// creature this turn" (Wicked Akuba).
//
// Caller must hold g.mu.
func (g *Game) ObjectRefDealtDamageToPlayerThisTurn(ref ObjectRef, victim uuid.UUID) bool {
	if ref.ID == uuid.Nil || victim == uuid.Nil {
		return false
	}
	for _, r := range g.TurnTally.DamageDealers {
		if r.Source == ref.ID && r.Epoch == ref.Epoch && r.Victim == victim {
			return true
		}
	}
	return false
}

// ObjectDealtDamageToPlayerThisTurn is the any-damage sibling of
// ObjectDealtCombatDamageToPlayerThisTurn.
//
// Caller must hold g.mu.
func (g *Game) ObjectDealtDamageToPlayerThisTurn(cardID, victim uuid.UUID) bool {
	return g.objectDealtDamageToPlayerLocked(cardID, victim, false)
}

func (g *Game) objectDealtDamageToPlayerLocked(cardID, victim uuid.UUID, combatOnly bool) bool {
	if cardID == uuid.Nil || victim == uuid.Nil || len(g.TurnTally.DamageDealers) == 0 {
		return false
	}
	c := g.findCardByIDLocked(cardID)
	if c == nil {
		return false
	}
	for _, r := range g.TurnTally.DamageDealers {
		if r.Source == cardID && r.Epoch == c.ObjectEpoch && r.Victim == victim && (!combatOnly || r.Combat) {
			return true
		}
	}
	return false
}

// combatDamageTallyKey names one (dealer's controller, dealer
// identity, damaged player) cell of TurnTally.CombatDamagedPlayers.
func combatDamageTallyKey(controller uuid.UUID, identity string, victim uuid.UUID) string {
	return controller.String() + "|" + identity + "|" + victim.String()
}

// combatDamageNameKey and combatDamageSubtypeKey are the two tagged
// identities a dealing creature is recorded under. The tag is what
// keeps a card named "Faerie Mastermind" and the subtype "Faerie" in
// different cells. Folded to lower case, as every name and subtype
// comparison in the engine is.
func combatDamageNameKey(name string) string { return "n:" + strings.ToLower(name) }

func combatDamageSubtypeKey(subtype string) string { return "s:" + strings.ToLower(subtype) }

// combatDamageCommanderKey is the third identity: the dealer was a
// commander as it dealt the damage (freerunning, CR 702.173a). Its tag
// cannot collide with a card name ("n:") or a subtype ("s:").
const combatDamageCommanderKey = "c:commander"

// recordCombatDamageToPlayerLocked records one creature's combat
// damage to one player under every identity a reader may ask for: its
// name, and each subtype it has right now. A creature with every
// creature type is recorded once under enteredAllCreatureTypes
// instead of once per creature type, exactly as recordSubtypeTally
// does for entries.
func (g *Game) recordCombatDamageToPlayerLocked(controller uuid.UUID, dealer *Card, victim uuid.UUID) {
	if controller == uuid.Nil || dealer == nil || victim == uuid.Nil {
		return
	}
	bump := func(identity string) {
		if g.TurnTally.CombatDamagedPlayers == nil {
			g.TurnTally.CombatDamagedPlayers = map[string]int{}
		}
		g.TurnTally.CombatDamagedPlayers[combatDamageTallyKey(controller, identity, victim)]++
	}
	if dealer.Name != "" {
		bump(combatDamageNameKey(dealer.Name))
	}
	if dealer.IsCommander {
		bump(combatDamageCommanderKey)
	}
	all := HasAllCreatureTypes(dealer)
	for _, s := range dealer.Effective().Subtypes {
		if all && IsCreatureType(s) {
			continue
		}
		bump(combatDamageSubtypeKey(s))
	}
	if all {
		bump(combatDamageSubtypeKey(enteredAllCreatureTypes))
	}
}

// subtypeTallyCount reads one (player, subtype) cell, folding in the
// changeling bucket for a creature type.
func subtypeTallyCount(m map[string]int, playerID uuid.UUID, subtype string) int {
	n := m[subtypeTallyKey(playerID, subtype)]
	if IsCreatureType(subtype) {
		n += m[subtypeTallyKey(playerID, enteredAllCreatureTypes)]
	}
	return n
}

// DiedPowerWithSubtypeThisTurn is the total power of the creatures with
// creature type `subtype` that died this turn, whoever controlled them
// — Genesis of the Daleks' "the total power of Daleks that died this
// turn". A creature with every creature type (a changeling) counts for
// any creature type. Each creature's power is the one it last had on
// the battlefield, +1/+1 counters and layers included, so a token that
// has already ceased to exist still counts. The total is floored at
// zero: "loses life equal to" a negative number loses none.
//
// Caller must hold g.mu.
func (g *Game) DiedPowerWithSubtypeThisTurn(subtype string) int {
	if subtype == "" {
		return 0
	}
	n := g.TurnTally.DiedPowerBySubtype[strings.ToLower(subtype)]
	if IsCreatureType(subtype) {
		n += g.TurnTally.DiedPowerBySubtype[enteredAllCreatureTypes]
	}
	if n < 0 {
		return 0
	}
	return n
}

// diedSubtypesLocked is the creature types a creature had as it died
// and whether it had every one of them (CR 603.10a): the event's own
// last-known types, or the battlefield snapshot's for an event that
// carries none (a hand-built fixture moving a card by hand). Shared by
// the two per-type death tallies so they cannot disagree.
//
// Caller must hold g.mu.
func (g *Game) diedSubtypesLocked(ev Event) (subtypes []string, all bool) {
	if lki, ok := g.lastKnownBattlefield[ev.CardID]; ok {
		subtypes, all = lki.Subtypes, lki.AllCreatureTypes
	}
	if ev.LastKnownTypes != nil {
		subtypes, all = ev.LastKnownSubtypes, ev.LastKnownAllCreatureTypes
	}
	return subtypes, all
}

// recordDiedSubtypesLocked adds the creature an EventLTB to the
// graveyard names to TurnTally.DiedSubtypes under `controller`, once
// per creature type it had as it died. The caller has already decided
// it was a creature and who it died under.
//
// Caller must hold g.mu.
func (g *Game) recordDiedSubtypesLocked(ev Event, controller uuid.UUID) {
	if controller == uuid.Nil {
		return
	}
	subtypes, all := g.diedSubtypesLocked(ev)
	bump := func(subtype string) {
		if g.TurnTally.DiedSubtypes == nil {
			g.TurnTally.DiedSubtypes = map[string]int{}
		}
		g.TurnTally.DiedSubtypes[subtypeTallyKey(controller, subtype)]++
	}
	for _, s := range subtypes {
		if all && IsCreatureType(s) {
			continue
		}
		bump(s)
	}
	if all {
		bump(enteredAllCreatureTypes)
	}
}

// recordDiedNameLocked files the creature an EventLTB to the graveyard
// names under the name it had as it died (CR 608.2h).
//
// Caller must hold g.mu.
func (g *Game) recordDiedNameLocked(ev Event, c *Card) {
	name := c.Name
	if lki, ok := g.lastKnownBattlefield[ev.CardID]; ok {
		name = lki.Name
		// S11-14: a creature that had all card names as it died is
		// filed under a key no card name can be, and every name
		// reader below counts it for each card name.
		if lki.AllCardNames {
			name = diedAllCardNamesKey
		}
	}
	if g.TurnTally.DiedNames == nil {
		g.TurnTally.DiedNames = map[string]int{}
	}
	g.TurnTally.DiedNames[name]++
}

// DiedNamedThisTurn reports how many creatures died this turn, under any
// controller, with exactly the name `name`.
//
// Caller must hold g.mu.
func (g *Game) DiedNamedThisTurn(name string) int {
	return g.TurnTally.DiedNames[name] + g.diedWithAllCardNamesFor(name)
}

// diedAllCardNamesKey is the DiedNames key of a creature that had all card
// names as it died (S11-14): no card name starts with a NUL.
const diedAllCardNamesKey = "\x00all card names"

// diedWithAllCardNamesFor is the creatures that died this turn with all
// card names, when `name` is a card name (CR 201.2a), else zero.
func (g *Game) diedWithAllCardNamesFor(name string) int {
	if n := g.TurnTally.DiedNames[diedAllCardNamesKey]; n > 0 && isCardNameInReference(name) {
		return n
	}
	return 0
}

// DiedNotNamedThisTurn reports how many creatures died this turn, under
// any controller, whose name was not `name`.
//
// Caller must hold g.mu.
func (g *Game) DiedNotNamedThisTurn(name string) int {
	return g.TurnTally.CreaturesDied - g.TurnTally.DiedNames[name] - g.diedWithAllCardNamesFor(name)
}

// DiedWithSubtypeThisTurn reports how many creatures died under
// playerID's control this turn having creature type `subtype` as they
// died — "if a Phyrexian died under your control this turn" (Brimaz,
// Blight of Oreskos). A creature with every creature type counts for any
// creature type. Tokens count: the tally was taken as they died, before
// CR 704.5d removed them.
//
// Caller must hold g.mu.
func (g *Game) DiedWithSubtypeThisTurn(playerID uuid.UUID, subtype string) int {
	if playerID == uuid.Nil || subtype == "" {
		return 0
	}
	return subtypeTallyCount(g.TurnTally.DiedSubtypes, playerID, subtype)
}

// recordDiedPowerLocked adds the creature an EventLTB to the graveyard
// names to TurnTally.DiedPowerBySubtype, once per creature type it
// had, with the power it last had on the battlefield. The caller has
// already decided it was a creature.
//
// The departure record is the normal source of the power. An exit that
// left none (a hand-built fixture moving a card by hand) falls back to
// the CR 603.10 snapshot's power, the same number whenever no counter
// is involved, and the subtypes come from the event, or from that
// snapshot for an event that carries none.
//
// Caller must hold g.mu.
func (g *Game) recordDiedPowerLocked(ev Event) {
	subtypes, all := g.diedSubtypesLocked(ev)
	power := 0
	if lki, ok := g.lastKnownBattlefield[ev.CardID]; ok {
		power = lki.Power
	}
	if info, ok := g.LastKnownPermanentForEffect(ev.CardID); ok {
		power = info.Power
	}
	bump := func(key string) {
		if g.TurnTally.DiedPowerBySubtype == nil {
			g.TurnTally.DiedPowerBySubtype = map[string]int{}
		}
		g.TurnTally.DiedPowerBySubtype[key] += power
	}
	for _, s := range subtypes {
		if all && IsCreatureType(s) {
			continue
		}
		bump(strings.ToLower(s))
	}
	if all {
		bump(enteredAllCreatureTypes)
	}
}

// EnteredWithCardTypeThisTurn reports how many permanents entered the
// battlefield under playerID's control this turn having card type
// `cardType` (any case) as they entered — EnteredWithSubtypeThisTurn's
// reading, for a card type (#2709, Master's Manufactory).
//
// Caller must hold g.mu.
func (g *Game) EnteredWithCardTypeThisTurn(playerID uuid.UUID, cardType string) int {
	if playerID == uuid.Nil || cardType == "" {
		return 0
	}
	return g.TurnTally.EnteredCardTypes[subtypeTallyKey(playerID, cardType)]
}

// recordEnteredCardTypesLocked adds one entering permanent to
// TurnTally.EnteredCardTypes under `controller`, once per card type it
// has as it enters.
func (g *Game) recordEnteredCardTypesLocked(controller uuid.UUID, c *Card) {
	recordCardTypeTally(&g.TurnTally.EnteredCardTypes, controller, c)
}

// recordCardTypeTally bumps one cell per card type the permanent has
// right now, allocating the map on first use: recordSubtypeTally for
// card types (TurnTally.EnteredCardTypes, TurnTally.SacrificedCardTypes).
func recordCardTypeTally(m *map[string]int, playerID uuid.UUID, c *Card) {
	if playerID == uuid.Nil || c == nil {
		return
	}
	for _, t := range cardTypesOf(c) {
		if *m == nil {
			*m = map[string]int{}
		}
		(*m)[subtypeTallyKey(playerID, t)]++
	}
}

// recordEnteredFlierLocked records an entering creature that has flying as
// it enters under `controller` (TurnTally.EnteredFliers).
func (g *Game) recordEnteredFlierLocked(controller uuid.UUID, c *Card) {
	if controller == uuid.Nil || c == nil || !c.IsCreature() || !HasKeyword(c, "flying") {
		return
	}
	g.TurnTally.EnteredFliers = append(g.TurnTally.EnteredFliers, EnteredFlierRecord{Controller: controller, Card: c.InstanceID})
}

// recordEnteredCreatureColorsLocked bumps TurnTally.EnteredCreatureColors once
// per colour of an entering creature, as it entered (after the layers).
func (g *Game) recordEnteredCreatureColorsLocked(controller uuid.UUID, c *Card) {
	if controller == uuid.Nil || c == nil || !c.IsCreature() {
		return
	}
	for _, col := range c.EffectiveColors() {
		if g.TurnTally.EnteredCreatureColors == nil {
			g.TurnTally.EnteredCreatureColors = map[string]int{}
		}
		g.TurnTally.EnteredCreatureColors[subtypeTallyKey(controller, col)]++
	}
}

// EnteredCreatureOfColorThisTurn reports how many creatures of the colour
// `letter` ("G") entered the battlefield under playerID's control this turn,
// judged as each entered (TurnTally.EnteredCreatureColors): a token counts, a
// creature that has since left or changed colour still counts.
//
// Caller must hold g.mu.
func (g *Game) EnteredCreatureOfColorThisTurn(playerID uuid.UUID, letter string) int {
	if playerID == uuid.Nil || letter == "" {
		return 0
	}
	return g.TurnTally.EnteredCreatureColors[subtypeTallyKey(playerID, letter)]
}

// recordEnteredCreatureLocked notes a creature entering under `controller`
// (TurnTally.EnteredCreatures).
func (g *Game) recordEnteredCreatureLocked(controller uuid.UUID, c *Card) {
	if controller == uuid.Nil || c == nil || !c.IsCreature() {
		return
	}
	g.TurnTally.EnteredCreatures = append(g.TurnTally.EnteredCreatures, EnteredCreatureRecord{Controller: controller, Card: c.InstanceID})
}

// EnteredCreatureLastTurnForEffect reports whether a creature other than
// `except` (uuid.Nil for any) entered the battlefield under playerID's control
// during the previous turn, whoever's it was. False on the first turn of the
// game. Caller must hold g.mu.
func (g *Game) EnteredCreatureLastTurnForEffect(playerID, except uuid.UUID) bool {
	if playerID == uuid.Nil {
		return false
	}
	for _, r := range g.TurnTally.PrevEnteredCreatures {
		if r.Controller == playerID && r.Card != except {
			return true
		}
	}
	return false
}

// EnteredFlierUnderThisTurn reports whether a creature other than
// `except` (uuid.Nil for any) entered the battlefield under playerID's
// control this turn having flying as it entered (#4707, Flying Drone).
//
// Caller must hold g.mu.
func (g *Game) EnteredFlierUnderThisTurn(playerID, except uuid.UUID) bool {
	if playerID == uuid.Nil {
		return false
	}
	for _, r := range g.TurnTally.EnteredFliers {
		if r.Controller == playerID && r.Card != except {
			return true
		}
	}
	return false
}

// recordEnteredSubtypesLocked adds one entering permanent to
// TurnTally.EnteredSubtypes under `controller`.
func (g *Game) recordEnteredSubtypesLocked(controller uuid.UUID, c *Card) {
	recordSubtypeTally(&g.TurnTally.EnteredSubtypes, controller, c)
}

// enteredWithLayersLocked is the entering permanent with the layer pass
// applied to it (#2940). The tally listener runs ahead of
// layerVersionBump, so at EventETB the permanent's layer cache is still
// empty or stale and Effective() would read its printed values — a
// Soldier entering under Maskwood Nexus would count as a Soldier only.
// The pass runs over a COPY of the battlefield slice (the same dry-run
// idiom as entryCharacteristicsLocked), so no real card's cache, no
// timestamp and no event is touched; the entry stamp the real listener
// has not yet given the card is borrowed from lookAheadEntryStampLocked
// so it sorts after every permanent already there (CR 613.7d). A card
// that is not on the battlefield (a hand-written event in a test) is
// returned as is.
//
// Caller must hold g.mu (write).
func (g *Game) enteredWithLayersLocked(c *Card) *Card {
	if c == nil || g.Battlefield == nil {
		return c
	}
	idx := -1
	for i := range g.Battlefield.Cards {
		if g.Battlefield.Cards[i].InstanceID == c.InstanceID {
			idx = i
			break
		}
	}
	if idx < 0 {
		return c
	}
	orig := g.Battlefield.Cards
	dry := make([]Card, len(orig))
	copy(dry, orig)
	dry[idx].effective = nil
	if dry[idx].EnteredBattlefieldAt == 0 {
		dry[idx].EnteredBattlefieldAt = g.lookAheadEntryStampLocked()
	}
	g.Battlefield.Cards = dry
	defer func() { g.Battlefield.Cards = orig }()
	g.layerPassLocked()
	out := dry[idx]
	if out.effective == nil {
		return c
	}
	return &out
}

// recordSacrificedSubtypesLocked adds one sacrificed permanent to
// TurnTally.SacrificedSubtypes under `actor`, the player who
// sacrificed it.
func (g *Game) recordSacrificedSubtypesLocked(actor uuid.UUID, c *Card) {
	recordSubtypeTally(&g.TurnTally.SacrificedSubtypes, actor, c)
}

// recordSubtypeTally bumps one cell per subtype the permanent has
// right now, allocating the map on first use. A permanent with every
// creature type (changeling, CR 702.73a) is counted once under
// enteredAllCreatureTypes instead of once per creature type.
func recordSubtypeTally(m *map[string]int, playerID uuid.UUID, c *Card) {
	if playerID == uuid.Nil || c == nil {
		return
	}
	all := HasAllCreatureTypes(c)
	bump := func(subtype string) {
		if *m == nil {
			*m = map[string]int{}
		}
		(*m)[subtypeTallyKey(playerID, subtype)]++
	}
	for _, s := range c.Effective().Subtypes {
		if all && IsCreatureType(s) {
			continue
		}
		bump(s)
	}
	if all {
		bump(enteredAllCreatureTypes)
	}
	// S82 GAP12: a token that a treatment could read as another kind
	// (token_treatment.go).
	recordTreatableTally(bump, c)
}

// EventsThisTurn returns the events emitted since the turn began, in
// order. The slice aliases Game.Events: read it, do not keep it
// across a mutation. Caller must hold g.mu.
func (g *Game) EventsThisTurn() []Event {
	start := g.TurnTally.FirstEvent
	if start > len(g.Events) {
		start = len(g.Events)
	}
	if start < 0 {
		start = 0
	}
	return g.Events[start:]
}

// SpellsCastBeforeThisTurn reports how many spells were cast this
// turn, by any player, BEFORE the spell `spellID` was cast — storm's
// count (CR 702.40a, "copy it for each other spell that was cast
// before it this turn"). See ADR 0086.
//
// It reads TurnTally.Casts, which is append-only within a turn, so a
// spell's index is frozen by its own cast and the answer does not
// move under a caller. A spell cast in RESPONSE to the storm trigger
// is appended AFTER the storm spell and leaves that index alone,
// which is the rule and the reason storm can read this at resolution
// (CR 608.2h) instead of capturing a number at announce.
//
// "Other" is free: the spell's own entry is at the index this
// returns, so it is never counted.
//
// The MOST RECENT cast of that ID, which matters for exactly one
// shape: a spell countered or bounced back to its owner's hand
// (Remand) and cast again the same turn is two casts of one card, and
// a card keeps its instance ID across the round trip — so the list
// holds the ID twice. The question is always about the later one. The
// earlier cast's own trigger cannot still be waiting for an answer:
// CR 603.3 puts it on the stack ABOVE its spell, so it resolves
// before anything can bounce that spell. Taking the first index
// instead would undercount every recast, which is the case that
// actually happens at a table.
//
// A spell this turn's casts do not name answers zero. That is the
// honest answer for the two ways it happens — a spell cast on an
// earlier turn, and a COPY, which was created and not cast
// (CR 707.10) — and it is what a storm trigger on a copy would want:
// a copy has no storm trigger, because nothing was cast.
//
// Caller must hold g.mu.
func (g *Game) SpellsCastBeforeThisTurn(spellID uuid.UUID) int {
	for i := len(g.TurnTally.Casts) - 1; i >= 0; i-- {
		if g.TurnTally.Casts[i] == spellID {
			return i
		}
	}
	return 0
}

// resetTurnTallyLocked starts a fresh tally at the current end of the
// event log. Caller must hold g.mu.
func (g *Game) resetTurnTallyLocked() {
	var prevVictims []uuid.UUID
	for _, r := range g.TurnTally.NoncombatDamage {
		if r.Victim != uuid.Nil && !slices.Contains(prevVictims, r.Victim) {
			prevVictims = append(prevVictims, r.Victim)
		}
	}
	g.TurnTally = TurnTally{FirstEvent: len(g.Events), MonarchAtStart: g.Monarch, PrevNoncombatVictims: prevVictims,
		PrevLifeLosers: g.lifeLosersThisTurnLocked(g.TurnTally), PrevEnteredCreatures: g.TurnTally.EnteredCreatures,
		PrevPermanentDamagers: g.TurnTally.PermanentDamagers}
	// S82 GAP6: a new turn's "way behind" starts from the table as it is.
	g.noteWayBehindLocked()
	// #628: the loop notice is a claim about THIS turn's resolutions,
	// so it dies with the counts it was derived from. A table that
	// stepped its way past a loop by hand starts the next turn with
	// automatic passing live again.
	g.LoopNotice = nil
}

// cloneTurnTally deep-copies the maps; the counters are plain values.
func cloneTurnTally(t TurnTally) TurnTally {
	out := TurnTally{LibrarySearchesBarred: t.LibrarySearchesBarred, CreaturesDied: t.CreaturesDied, NontokenCreaturesDied: t.NontokenCreaturesDied, NonlandPermanentsLeft: t.NonlandPermanentsLeft, SpellsWarped: t.SpellsWarped, FirstEvent: t.FirstEvent, MonarchAtStart: t.MonarchAtStart, StackSourcesHigh: t.StackSourcesHigh}
	if len(t.Players) > 0 {
		out.Players = make(map[uuid.UUID]PlayerTurnTally, len(t.Players))
		for k, v := range t.Players {
			out.Players[k] = v
		}
	}
	out.Resolved = copyStringIntMap(t.Resolved)
	if t.LastSpellCast != nil {
		last := LastSpellCastRecord{Colors: append([]string(nil), t.LastSpellCast.Colors...)}
		out.LastSpellCast = &last
	}
	out.TappedToPay = append([]TappedToPayRecord(nil), t.TappedToPay...)
	out.SpellNames = append([]CastNameRecord(nil), t.SpellNames...)
	out.SpellColors = append([]CastColorRecord(nil), t.SpellColors...)
	out.SpellManaValues = append([]CastManaValueRecord(nil), t.SpellManaValues...)
	if len(t.GraveyardBecomes) > 0 {
		out.GraveyardBecomes = make([]GraveyardBecomesRecord, len(t.GraveyardBecomes))
		for i, r := range t.GraveyardBecomes {
			r.AddTypes = append([]string(nil), r.AddTypes...)
			r.AddSubtypes = append([]string(nil), r.AddSubtypes...)
			r.AddColors = append([]string(nil), r.AddColors...)
			out.GraveyardBecomes[i] = r
		}
	}
	out.PlayerNameEdits = append([]uuid.UUID(nil), t.PlayerNameEdits...)
	out.PrevNoncombatVictims = append([]uuid.UUID(nil), t.PrevNoncombatVictims...)
	out.PrevLifeLosers = append([]uuid.UUID(nil), t.PrevLifeLosers...)
	out.PermanentDamagers = append([]PermanentDamagerRecord(nil), t.PermanentDamagers...)
	out.PrevPermanentDamagers = append([]PermanentDamagerRecord(nil), t.PrevPermanentDamagers...)
	out.EnteredSubtypes = copyStringIntMap(t.EnteredSubtypes)
	out.EnteredCardTypes = copyStringIntMap(t.EnteredCardTypes)
	out.EnteredCreatureColors = copyStringIntMap(t.EnteredCreatureColors)
	out.Entered = copyUUIDIntMap(t.Entered)
	out.EnteredFliers = append([]EnteredFlierRecord(nil), t.EnteredFliers...)
	out.EnteredCreatures = append([]EnteredCreatureRecord(nil), t.EnteredCreatures...)
	out.PrevEnteredCreatures = append([]EnteredCreatureRecord(nil), t.PrevEnteredCreatures...)
	out.SacrificedSubtypes = copyStringIntMap(t.SacrificedSubtypes)
	out.SacrificedCardTypes = copyStringIntMap(t.SacrificedCardTypes)
	out.DiedSubtypes = copyStringIntMap(t.DiedSubtypes)
	out.DiedNames = copyStringIntMap(t.DiedNames)
	out.AttackedSubtypes = copyStringIntMap(t.AttackedSubtypes)
	if len(t.CombatBlocks) > 0 {
		out.CombatBlocks = append([]CombatBlockRecord(nil), t.CombatBlocks...)
	}
	if len(t.CouldAttack) > 0 {
		out.CouldAttack = append([]ObjectRef(nil), t.CouldAttack...)
	}
	if len(t.LoreCounterPut) > 0 {
		out.LoreCounterPut = append([]PermissionCardRef(nil), t.LoreCounterPut...)
	}
	out.DiedPowerBySubtype = copyStringIntMap(t.DiedPowerBySubtype)
	out.CombatDamagedPlayers = copyStringIntMap(t.CombatDamagedPlayers)
	if len(t.DamageDealers) > 0 {
		out.DamageDealers = append([]DamageDealtRecord(nil), t.DamageDealers...)
	}
	if len(t.CombatDamageByPhase) > 0 {
		out.CombatDamageByPhase = append([]CombatDamagePhaseRecord(nil), t.CombatDamageByPhase...)
	}
	if len(t.DamagedObjects) > 0 {
		out.DamagedObjects = append([]ObjectDamageRecord(nil), t.DamagedObjects...)
	}
	if len(t.DamagedPlayers) > 0 {
		out.DamagedPlayers = append([]PlayerDamageRecord(nil), t.DamagedPlayers...)
	}
	if len(t.NoncombatDamage) > 0 {
		out.NoncombatDamage = make([]NoncombatDamageRecord, len(t.NoncombatDamage))
		for i, r := range t.NoncombatDamage {
			r.Colors = append([]string(nil), r.Colors...)
			out.NoncombatDamage[i] = r
		}
	}
	if len(t.DamageSources) > 0 {
		out.DamageSources = append([]DamageSourceRecord(nil), t.DamageSources...)
	}
	if len(t.ExcessDamaged) > 0 {
		out.ExcessDamaged = append([]ExcessDamageRecord(nil), t.ExcessDamaged...)
	}
	out.Triggered = copyStringIntMap(t.Triggered)
	out.Harvested = copyStringIntMap(t.Harvested)
	out.LoopRun = copyStringIntMap(t.LoopRun)
	out.LoopAllowance = copyStringIntMap(t.LoopAllowance)
	out.LoopLow, out.LoopLowSet, out.LoopActivated = t.LoopLow, t.LoopLowSet, t.LoopActivated
	out.LoopActLow, out.LoopActLowSet = t.LoopActLow, t.LoopActLowSet
	out.LoopProgressed = t.LoopProgressed
	out.LoopRepeat = maps.Clone(t.LoopRepeat)
	out.LoopBeats = cloneLoopBeats(t.LoopBeats)
	out.ModesChosen = copyModesChosen(t.ModesChosen)
	out.GrantedAltCostsClaimed = copyStringIntMap(t.GrantedAltCostsClaimed)
	out.ReplacementsApplied = copyStringIntMap(t.ReplacementsApplied)
	out.BecameTapped = copyStringIntMap(t.BecameTapped)
	out.Blocked = copyStringIntMap(t.Blocked)
	out.CountersPut = copyStringIntMap(t.CountersPut)
	out.PlusOneCountersPut = copyStringIntMap(t.PlusOneCountersPut)
	if len(t.Attacks) > 0 {
		out.Attacks = append([]AttackRecord(nil), t.Attacks...)
	}
	if len(t.Exerts) > 0 {
		out.Exerts = append([]ExertRecord(nil), t.Exerts...)
	}
	if len(t.Crews) > 0 {
		out.Crews = append([]CrewRecord(nil), t.Crews...)
	}
	if len(t.BecameCrewed) > 0 {
		out.BecameCrewed = append([]ObjectRef(nil), t.BecameCrewed...)
	}
	if len(t.StepsBegun) > 0 {
		out.StepsBegun = make(map[Step]int, len(t.StepsBegun))
		for k, v := range t.StepsBegun {
			out.StepsBegun[k] = v
		}
	}
	if len(t.PhasesBegun) > 0 {
		out.PhasesBegun = make(map[PhaseKind]int, len(t.PhasesBegun))
		for k, v := range t.PhasesBegun {
			out.PhasesBegun[k] = v
		}
	}
	out.PhaseStarted = t.PhaseStarted
	out.PermissionTypes = copyStringIntMap(t.PermissionTypes)
	// #1238: a fresh backing array, not the same slice header. The
	// clone is an undo restore point and the live game keeps
	// appending to its own list; sharing the array would let a cast
	// made after the snapshot reach the snapshot's view of the turn.
	if len(t.Casts) > 0 {
		out.Casts = append([]uuid.UUID(nil), t.Casts...)
	}
	return out
}

// turnTallyListener is the built-in Listener that keeps TurnTally
// current. Registered in NewGame ahead of the layer listener and the
// trigger harvester, so it reads the last-known battlefield
// characteristics of a dying creature before harvestLTB drops them,
// and so an AppliesTo that asks "has this already happened this turn"
// during the SAME event sees the count as it stood before that event
// — which is what the log scans it replaces saw.
type turnTallyListener struct{}

func (turnTallyListener) OnEvent(g *Game, ev Event) {
	// S82 GAP6: "way behind" is a fact about any point of the turn, so it
	// is looked at after every event, whatever the event was.
	defer g.noteWayBehindLocked()
	switch ev.Kind {
	case EventActivateAbility, EventSpellCopied:
		// S8-30: something was put onto the stack (Geometric Weird).
		g.noteStackSourcesLocked()
	case EventChangeLife:
		if ev.Target == uuid.Nil {
			return
		}
		if ev.Amount > 0 {
			if pl := g.playerByIDLocked(ev.Target); pl != nil {
				pl.LifeGainedThisGame += ev.Amount
			}
		}
		g.bumpPlayerTally(ev.Target, func(p *PlayerTurnTally) {
			if ev.Amount > 0 {
				p.LifeGained += ev.Amount
				p.LifeGainCount++
			} else {
				p.LifeLost -= ev.Amount
			}
		})
		if ev.Amount < 0 {
			// #7943: and the memory that outlives the turn.
			g.noteLifeLostSinceLastTurnLocked(ev.Target, -ev.Amount)
		}
	case EventDealDamage:
		if ev.Amount <= 0 {
			return
		}
		g.recordDamageSourceLocked(ev)
		// S82: the game-long record on the dealing object (The Fallen).
		g.recordDealtDamageThisGameLocked(ev)
		if g.playerByIDLocked(ev.Target) == nil {
			// #1946: damage to a permanent, for "creatures dealt damage
			// by this creature this turn".
			g.recordDamagedObjectLocked(ev)
			return
		}
		// #5674: how much this source object has dealt to this player,
		// for "if it has dealt 10 or more damage to that player this turn".
		g.recordDamagedPlayerLocked(ev)
		// S8-30: the permanent's name, for "a permanent that dealt
		// damage to you last turn" (Herald of Vengeance).
		g.recordPermanentDamagerLocked(ev)
		// #2105: the life the damage COST, not the damage — infect
		// damage and damage to a locked life total lose no life.
		if lost := ev.DamageLifeLoss(); lost > 0 {
			g.bumpPlayerTally(ev.Target, func(p *PlayerTurnTally) { p.LifeLost += lost })
			g.noteLifeLostSinceLastTurnLocked(ev.Target, lost)
		}
		g.bumpPlayerTally(ev.Target, func(p *PlayerTurnTally) { p.DamageTaken += ev.Amount })
		if ev.Combat {
			g.bumpPlayerTally(ev.Target, func(p *PlayerTurnTally) { p.CombatDamageTaken += ev.Amount })
			// #5652: and the memory that outlives the turn.
			g.noteCombatDamagedSinceLastTurnLocked(ev.Target)
		}
		// #2149: which creature OBJECT it was, for "a creature that
		// dealt (combat) damage to you this turn".
		g.recordDamageDealerLocked(g.findCardByIDLocked(ev.Source), ev.Target, ev.Combat)
		if ev.Combat && ev.Actor != uuid.Nil {
			g.bumpPlayerTally(ev.Actor, func(p *PlayerTurnTally) { p.CombatDamageToPlayers += ev.Amount })
			// #596, and the reason EventSacrifice records below: WHAT
			// dealt the damage is readable here and nowhere later.
			// Combat damage kills the creature that dealt it at the
			// next state-based check, and a token is gone from every
			// zone one check after that — so "which players did my
			// Faeries hit this turn", asked at the trigger's target
			// prompt, has to be answered from a record taken now.
			if src := g.findCardByIDLocked(ev.Source); src != nil {
				g.recordCombatDamageToPlayerLocked(ev.Actor, src, ev.Target)
			}
		}
	case EventPlayerCounterPlaced:
		// ADR 0129 §6: energy paid or lost. The event carries the
		// delta that landed, so a removal from fewer counters than it
		// named counts only what came off.
		if ev.Label == CounterEnergy && ev.Amount < 0 && g.playerByIDLocked(ev.Target) != nil {
			g.bumpPlayerTally(ev.Target, func(p *PlayerTurnTally) { p.EnergyPaidOrLost -= ev.Amount })
		}
	case EventSearchLibrary:
		if ev.Label != "shuffle" && ev.Actor == ev.Target {
			g.bumpPlayerTally(ev.Actor, func(p *PlayerTurnTally) { p.LibrarySearches++ })
		}
	case EventDrawCard:
		g.bumpPlayerTally(ev.Actor, func(p *PlayerTurnTally) { p.CardsDrawn++ })
	case EventDiscardCard:
		g.noteHandOrLibraryToGraveyardLocked(ev)
		g.noteAnyToGraveyardLocked(ev)
		g.bumpPlayerTally(ev.Actor, func(p *PlayerTurnTally) { p.CardsDiscarded++ })
		// #4628, CR 702.187b: mayhem's "you discarded this card this
		// turn". Written for the card that landed in a graveyard, under
		// the epoch the move gave it (zone.go bumps it before the event
		// fires), so it names the OBJECT in the graveyard and nothing
		// that leaves and returns later. A discard replaced to another
		// zone leaves a card mayhem cannot cast from there anyway.
		if ev.NewZone == ZoneGraveyard && ev.CardID != uuid.Nil {
			g.NoteDoneThisTurn(ev.CardID, discardedThisTurnLabel)
		}
	case EventZoneMove, EventMill:
		// Welcome the Dead: a card put into its owner's graveyard from a
		// hand or a library, whatever moved it. A routed move emits one of
		// EventZoneMove, EventMill or EventDiscardCard, never two.
		g.noteHandOrLibraryToGraveyardLocked(ev)
		g.noteAnyToGraveyardLocked(ev)
		// #5482: a land played from exile is a card played from exile
		// (the play flag is a land drop's, never a put, CR 305.1).
		if ev.Kind == EventZoneMove && ev.Played && ev.NewZone == ZoneBattlefield && ev.OldZone == ZoneExile {
			g.bumpPlayerTally(ev.Actor, func(p *PlayerTurnTally) { p.CardsPlayedFromExile++ })
		}
	case EventTokenCreated:
		g.bumpPlayerTally(ev.Actor, func(p *PlayerTurnTally) { p.TokensCreated++ })
	case EventSacrifice:
		g.bumpPlayerTally(ev.Actor, func(p *PlayerTurnTally) { p.PermanentsSacrificed++ })
		// #596: EventSacrifice fires while the permanent is still on
		// the battlefield (sacrifice.go), which is the only moment a
		// sacrificed TOKEN can be read — CR 704.5d takes it out of
		// the graveyard at the next state-based check. Record what it
		// was now; "you sacrificed a Food this turn" is asked later.
		if ev.CardID != uuid.Nil && ev.Actor != uuid.Nil {
			if c := g.findCardByIDLocked(ev.CardID); c != nil {
				g.recordSacrificedSubtypesLocked(ev.Actor, c)
				recordCardTypeTally(&g.TurnTally.SacrificedCardTypes, ev.Actor, c)
				// "Sacrificed a nontoken permanent this turn" (Evendo
				// Brushrazer): the same map, under a key no card type uses.
				if !c.IsToken() {
					if g.TurnTally.SacrificedCardTypes == nil {
						g.TurnTally.SacrificedCardTypes = map[string]int{}
					}
					g.TurnTally.SacrificedCardTypes[subtypeTallyKey(ev.Actor, SacrificedNontokenKey)]++
				}
				if c.IsArtifact() || c.IsCreature() {
					g.bumpPlayerTally(ev.Actor, func(p *PlayerTurnTally) { p.ArtifactsOrCreaturesSacrificed++ })
				}
			}
		}
	case EventCounterPlaced:
		if ev.Target != uuid.Nil && ev.Amount > g.counterCountBeforeLocked(ev) {
			g.noteCountersPutLocked(ev.Target)
			if ev.Label == CounterPlusOne {
				g.notePlusOneCountersPutLocked(ev.Target)
			}
		}
	case EventTapCard:
		// #4576: a permanent became tapped. Every EventTapCard emitter
		// has already refused a permanent that was tapped (CR 701.26a:
		// tapping a tapped permanent does nothing), so each one is a
		// real change of state.
		g.noteBecameTappedLocked(ev.CardID)
		who := ev.Actor
		if who == uuid.Nil {
			who = ev.TappedBy
		}
		if c := findBattlefieldCard(g, ev.CardID); c != nil && !c.IsLand() {
			if who == uuid.Nil {
				who = c.Controller
			}
			g.bumpPlayerTally(who, func(p *PlayerTurnTally) { p.NonlandTapped++ })
		}
	case EventStepBegan:
		// #5368: a new combat phase of the active player's turn.
		if ev.Step == StepBeginCombat {
			g.rotateCombatAttacksLocked()
		}
	case EventAttack:
		g.bumpPlayerTally(ev.Actor, func(p *PlayerTurnTally) { p.AttacksDeclared++ })
		// #4576: declaring an attacker taps it unless it has vigilance
		// (CR 508.1f), and the engine does that without an
		// EventTapCard, so the attack is where the tap is counted.
		if c := g.findCardByIDLocked(ev.CardID); c != nil && c.Tapped {
			g.noteBecameTappedLocked(ev.CardID)
			if !c.IsLand() {
				g.bumpPlayerTally(ev.Actor, func(p *PlayerTurnTally) { p.NonlandTapped++ })
			}
		}
		// #3192: what the attacker was as it was declared, for the
		// conditional cast permissions ("during any turn you attacked with
		// a token / a commander / a Rogue"). The creature is on the
		// battlefield now and may not be by the time anyone asks.
		if c := g.findCardByIDLocked(ev.CardID); c != nil && ev.Actor != uuid.Nil {
			token, commander := IsTokenPtr(c), c.IsCommander
			g.bumpPlayerTally(ev.Actor, func(p *PlayerTurnTally) {
				if token {
					p.TokensAttacked++
				}
				if commander {
					p.CommandersAttacked++
				}
			})
			recordSubtypeTally(&g.TurnTally.AttackedSubtypes, ev.Actor, c)
		}
		// ADR 0059 Decision 8: the per-object attack history. A fresh
		// slice every time, never an append into shared capacity: the
		// undo clone holds this backing array too (#1238's reason).
		if ev.CardID != uuid.Nil {
			rec := AttackRecord{
				Attacker: ev.CardID,
				Epoch:    g.objectEpochLocked(ev.CardID),
				Defender: ev.Target,
				PhaseID:  g.Turn.PhaseID,
			}
			// S82: what the attacker was as it was declared.
			if c := g.findCardByIDLocked(ev.CardID); c != nil {
				rec.Controller = ev.Actor
				rec.AllTypes = HasAllCreatureTypes(c)
				rec.Subtypes = append([]string(nil), c.Effective().Subtypes...)
				rec.Enchantment = c.IsEnchantment()
				rec.FaceDown = c.FaceDownIsPermanent()
			}
			// #2719: who controlled an attacked planeswalker, frozen
			// now, for a question asked later in the turn.
			if pw := findBattlefieldCard(g, ev.Target); pw != nil && pw.IsPlaneswalker() {
				rec.PlaneswalkerController = pw.Controller
			}
			// #5649: that the attack was on a battle, frozen now for
			// the same reason.
			rec.Battle = g.classifyAttackTargetLocked(ev.Target) == AttackTargetBattle
			attacks := make([]AttackRecord, len(g.TurnTally.Attacks))
			copy(attacks, g.TurnTally.Attacks)
			g.TurnTally.Attacks = append(attacks, rec)
			// The game-long count of this object's attacks.
			if i := findCardOnBattlefield(g, ev.CardID); i >= 0 {
				g.Battlefield.Cards[i].TimesAttacked++
			}
			// #5368: and under the combat phase in progress.
			g.recordCombatAttackLocked(rec)
		}
		g.notePlayerDecisionLocked()
	case EventCast, EventBlock:
		if ev.Kind == EventCast {
			// S8-30: a spell was put onto the stack (Geometric Weird).
			g.noteStackSourcesLocked()
		}
		// #1238 / CR 702.40a: the turn's cast ORDER, table-wide. Taken
		// here rather than in CastSpell so it is one record off one
		// event, beside the rest of the tally, and so an engine-driven
		// cast (a cascade hit, a "you may cast it" grant) is counted
		// exactly like a hand cast — both emit this event and both are
		// spells that were cast. The listener is registered ahead of
		// the trigger harvester (see NewGame), so a spell's own entry
		// is already here when its storm trigger is built.
		//
		// The CardID guard is not defensive: EventBlock shares this
		// arm, and a hand-written EventCast in a test may carry only
		// an Actor.
		if ev.Kind == EventBlock {
			g.noteBlockedLocked(ev.CardID)
		}
		if ev.Kind == EventCast && ev.CardID != uuid.Nil {
			g.TurnTally.Casts = append(g.TurnTally.Casts, ev.CardID)
		}
		// #5482: a spell cast from exile is a card played from exile.
		if ev.Kind == EventCast && ev.OldZone == ZoneExile {
			g.bumpPlayerTally(ev.Actor, func(p *PlayerTurnTally) { p.CardsPlayedFromExile++ })
		}
		// #628: the OTHER reason these two share an arm, and until
		// #1238 the only one — they are decision events for the CR 732
		// loop breaker. Casting a spell and declaring a blocker are
		// both "a player did something other than pass", which
		// restarts the loop run.
		// Activations and answered prompts have no event of their own
		// and notch notePlayerDecisionLocked directly; see
		// loop_breaker.go.
		//
		// An EventCast the ENGINE produced (a trigger that casts a
		// card) restarts the run too, which is over-clearing. That is
		// the safe direction: the cost is a loop that takes longer to
		// notice, never a breaker that fires on a real turn.
		g.notePlayerDecisionLocked()
	case EventETB:
		if ev.CardID == uuid.Nil {
			return
		}
		// #1009: the per-object "entered this turn" cell. Bumped off
		// the EVENT and before the lookup, so an entry whose object
		// the engine can no longer find is still an entry.
		if g.TurnTally.Entered == nil {
			g.TurnTally.Entered = map[uuid.UUID]int{}
		}
		g.TurnTally.Entered[ev.CardID]++
		c := g.findCardByIDLocked(ev.CardID)
		if c == nil {
			return
		}
		if c.IsLand() {
			g.bumpPlayerTally(c.Controller, func(p *PlayerTurnTally) { p.LandsEntered++ })
		}
		controller := c.Controller
		if controller == uuid.Nil {
			controller = ev.Actor
		}
		entered := g.enteredWithLayersLocked(c)
		g.recordEnteredSubtypesLocked(controller, entered)
		g.recordEnteredCardTypesLocked(controller, entered)
		g.recordEnteredFlierLocked(controller, entered)
		g.recordEnteredCreatureColorsLocked(controller, entered)
		g.recordEnteredCreatureLocked(controller, entered)
		if controller != uuid.Nil && entered.IsCreature() && !entered.IsToken() {
			g.bumpPlayerTally(controller, func(p *PlayerTurnTally) { p.NontokenCreaturesEntered++ })
		}
		if controller != uuid.Nil && !entered.IsLand() {
			// #5164: celebration. One per entry, not one per card type.
			g.bumpPlayerTally(controller, func(p *PlayerTurnTally) { p.NonlandPermanentsEntered++ })
		}
		if controller != uuid.Nil && c.FaceDownIsPermanent() {
			// #5241: entered face down. The landing stamps the state
			// before the entry is announced, so it is read here.
			g.bumpPlayerTally(controller, func(p *PlayerTurnTally) { p.PermanentsEnteredFaceDown++ })
		}
	case EventTurnedFaceUp:
		// #5241: the player who turned it, not its controller.
		g.bumpPlayerTally(ev.Actor, func(p *PlayerTurnTally) { p.PermanentsTurnedFaceUp++ })
	case EventWaterbend, EventEarthbend, EventFirebend, EventAirbend:
		// #5276: the bending player's count of each action this turn.
		g.recordBendLocked(ev)
	case EventInvestigate:
		// #5425: the investigating player's count this turn.
		g.bumpPlayerTally(ev.Actor, func(p *PlayerTurnTally) { p.Investigates++ })
	case EventLTB:
		if ev.CardID == uuid.Nil {
			return
		}
		// #2148: revolt. Every battlefield exit, whatever the
		// destination, recorded under the controller it left from.
		g.recordPermanentLeftLocked(ev)
		// #2128: void. The table-wide nonland sibling.
		g.recordNonlandPermanentLeftLocked(ev)
		if ev.NewZone == ZoneHand {
			// #4973: returned to its owner's hand from the battlefield.
			if c := g.findCardByIDLocked(ev.CardID); c != nil {
				g.bumpPlayerTally(c.Owner, func(p *PlayerTurnTally) { p.PermanentsReturnedToHand++ })
			}
		}
		if ev.NewZone != ZoneGraveyard {
			return
		}
		c := g.findCardByIDLocked(ev.CardID)
		if c == nil {
			return
		}
		wasCreature := c.IsCreature()
		wasLand := c.IsLand()
		wasEnchantment := c.IsEnchantment()
		if lki, ok := g.lastKnownBattlefield[ev.CardID]; ok {
			wasCreature = hasTypeFold(lki.Types, "creature")
			wasLand = hasTypeFold(lki.Types, "land")
			wasEnchantment = hasTypeFold(lki.Types, "enchantment")
		}
		if wasEnchantment {
			// #5493: an enchantment put into its owner's graveyard from the battlefield.
			owner := c.Owner
			g.bumpPlayerTally(owner, func(p *PlayerTurnTally) { p.EnchantmentsToGraveyard++ })
		}
		if wasLand {
			// #2664: a land put into a graveyard from the battlefield,
			// under the controller it had as it left (CR 603.10a).
			controller, known := ev.LeftUnderControlOf()
			if !known {
				controller = c.Controller
			}
			if controller == uuid.Nil {
				controller = c.Owner
			}
			g.bumpPlayerTally(controller, func(p *PlayerTurnTally) { p.LandsToGraveyard++ })
		}
		if !wasCreature {
			return
		}
		g.bumpPlayerTally(c.Owner, func(p *PlayerTurnTally) { p.CreaturesToGraveyard++ })
		g.TurnTally.CreaturesDied++
		if !c.IsToken() {
			g.TurnTally.NontokenCreaturesDied++
		}
		g.recordDiedNameLocked(ev, c)
		g.recordDiedPowerLocked(ev)
		// #1682 / CR 603.10a: "died under your control" is the
		// controller the permanent had as it left, which the exit
		// stamped on the event — not the graveyard card's field, which
		// CR 108.4 says names no one.
		controller, known := ev.LeftUnderControlOf()
		if !known {
			controller = c.Controller
		}
		if controller == uuid.Nil {
			controller = c.Owner
		}
		g.bumpPlayerTally(controller, func(p *PlayerTurnTally) { p.CreaturesDied++ })
		if g.departedWasModifiedLocked(ev.CardID) {
			g.bumpPlayerTally(controller, func(p *PlayerTurnTally) { p.ModifiedCreaturesDied++ })
		}
		g.recordDiedSubtypesLocked(ev, controller)
	case EventResolve:
		if ev.Source == uuid.Nil {
			return
		}
		if g.TurnTally.Resolved == nil {
			g.TurnTally.Resolved = map[string]int{}
		}
		// #936: the card-facing gate is per OBJECT (CR 400.7) and the
		// loop breaker is per CARD. Two projections of one key, both
		// taken here, so the two questions cannot drift apart.
		g.TurnTally.Resolved[g.objectTallyKeyLocked(ev.Source, ev.Label)]++
		// #628: the same count, restarted at each player decision, is
		// the CR 732 loop breaker's input. See loop_breaker.go.
		g.noteResolutionForLoopLocked(ev, TallyKey(ev.Source, ev.Label))
	case EventTrigger:
		if ev.Source == uuid.Nil {
			return
		}
		if g.TurnTally.Triggered == nil {
			g.TurnTally.Triggered = map[string]int{}
		}
		g.TurnTally.Triggered[g.objectTallyKeyLocked(ev.Source, ev.Label)]++
	}
}

// bumpPlayerTally applies fn to playerID's tally, creating the entry
// on first touch. A nil player ID (an actor-less admin or SBA event)
// is not a player and is not counted.
func (g *Game) bumpPlayerTally(playerID uuid.UUID, fn func(*PlayerTurnTally)) {
	if playerID == uuid.Nil {
		return
	}
	if g.TurnTally.Players == nil {
		g.TurnTally.Players = map[uuid.UUID]PlayerTurnTally{}
	}
	p := g.TurnTally.Players[playerID]
	fn(&p)
	g.TurnTally.Players[playerID] = p
}

// copyUUIDIntMap is copyStringIntMap for a map keyed by instance ID
// (TurnTally.Entered). Same contract: an empty map copies to nil, so
// a cloned tally with nothing counted is the zero value.
func copyUUIDIntMap(in map[uuid.UUID]int) map[uuid.UUID]int {
	if len(in) == 0 {
		return nil
	}
	out := make(map[uuid.UUID]int, len(in))
	for k, v := range in {
		out[k] = v
	}
	return out
}

func hasTypeFold(types []string, want string) bool {
	for _, t := range types {
		if strings.EqualFold(t, want) {
			return true
		}
	}
	return false
}

// recordPermanentLeftLocked bumps PermanentsLeft for the controller the
// leaving permanent had as it left (CR 603.10a), falling back to the
// card's controller and then its owner for an unstamped event.
func (g *Game) recordPermanentLeftLocked(ev Event) {
	controller, known := ev.LeftUnderControlOf()
	if !known {
		if c := g.findCardByIDLocked(ev.CardID); c != nil {
			controller = c.Controller
			if controller == uuid.Nil {
				controller = c.Owner
			}
		}
	}
	if controller == uuid.Nil {
		controller = ev.Actor
	}
	g.bumpPlayerTally(controller, func(p *PlayerTurnTally) { p.PermanentsLeft++ })
	if g.leftAsACreatureLocked(ev) {
		g.bumpPlayerTally(controller, func(p *PlayerTurnTally) { p.CreaturesLeft++ })
		if ev.NewZone == ZoneExile {
			g.bumpPlayerTally(controller, func(p *PlayerTurnTally) { p.CreaturesExiled++ })
		}
	}
}

// leftAsACreatureLocked reports whether the permanent an EventLTB names
// was a creature as it last existed on the battlefield (CR 608.2h): the
// exit's own last-known types first, then the CR 603.10 snapshot, then
// the card as it now sits. recordNonlandPermanentLeftLocked's order.
func (g *Game) leftAsACreatureLocked(ev Event) bool {
	if was, known := ev.WasType("creature"); known {
		return was
	}
	if lki, ok := g.lastKnownBattlefield[ev.CardID]; ok {
		return hasTypeFold(lki.Types, "creature")
	}
	if c := g.findCardByIDLocked(ev.CardID); c != nil {
		return c.IsCreature()
	}
	return false
}

// recordNonlandPermanentLeftLocked bumps NonlandPermanentsLeft when the
// permanent an EventLTB names was not a land as it last existed on the
// battlefield (CR 608.2h). The exit's own last-known types answer first,
// then the CR 603.10 snapshot, then the card as it now sits; a permanent
// none of them can type is not counted, which is the weaker reading.
func (g *Game) recordNonlandPermanentLeftLocked(ev Event) {
	if was, known := ev.WasType("land"); known {
		if !was {
			g.TurnTally.NonlandPermanentsLeft++
		}
		return
	}
	if lki, ok := g.lastKnownBattlefield[ev.CardID]; ok {
		if !hasTypeFold(lki.Types, "land") {
			g.TurnTally.NonlandPermanentsLeft++
		}
		return
	}
	if c := g.findCardByIDLocked(ev.CardID); c != nil && !c.IsLand() {
		g.TurnTally.NonlandPermanentsLeft++
	}
}

// noteSpellWarpedLocked records a cast for the warp cost (CR 702.185c).
// `alt` is the alternative cost the caster chose, nil for an ordinary
// cast. Warp is told apart by the exile clause every warp offer carries
// (effects.Warp sets WarpExile; a granted warp keeps it), so a cast for
// any other alternative cost, or for the printed cost, does not count.
func (g *Game) noteSpellWarpedLocked(alt *AlternativeCost) {
	if alt != nil && alt.WarpExile {
		g.TurnTally.SpellsWarped++
	}
}

// VoidThisTurn reports void (CR 207.2c; #2128): whether a nonland
// permanent left the battlefield this turn or a spell was warped this
// turn. A fact about the whole table's turn, not about any one player,
// so it takes no seat. It is read where each card's text asks: at the
// announcement for a cost, as a trigger fires and again as it resolves
// for an intervening "if", and as a spell resolves for "instead".
//
// Caller must hold g.mu.
func (g *Game) VoidThisTurn() bool {
	return g.TurnTally.NonlandPermanentsLeft > 0 || g.TurnTally.SpellsWarped > 0
}

// PermanentLeftThisTurn reports revolt (CR 207.2c): whether a
// permanent `playerID` controlled left the battlefield this turn.
//
// Caller must hold g.mu.
func (g *Game) PermanentLeftThisTurn(playerID uuid.UUID) bool {
	return g.TurnTallyFor(playerID).PermanentsLeft > 0
}

// NonlandPermanentsEnteredThisTurn reports how many nonland permanents
// entered the battlefield under `playerID`'s control this turn
// (celebration, CR 207.2c; #5164). Each entry counts once, tokens
// included, and one that has since left still counts.
//
// Caller must hold g.mu.
func (g *Game) NonlandPermanentsEnteredThisTurn(playerID uuid.UUID) int {
	return g.TurnTallyFor(playerID).NonlandPermanentsEntered
}

// PermanentEnteredFaceDownThisTurn reports whether a permanent entered
// the battlefield face down under `playerID`'s control this turn
// (Oblivious Bookworm, #5241).
//
// Caller must hold g.mu.
func (g *Game) PermanentEnteredFaceDownThisTurn(playerID uuid.UUID) bool {
	return g.TurnTallyFor(playerID).PermanentsEnteredFaceDown > 0
}

// TurnedPermanentFaceUpThisTurn reports whether `playerID` turned a
// permanent face up this turn (Oblivious Bookworm, #5241).
//
// Caller must hold g.mu.
func (g *Game) TurnedPermanentFaceUpThisTurn(playerID uuid.UUID) bool {
	return g.TurnTallyFor(playerID).PermanentsTurnedFaceUp > 0
}

// CreatureLeftThisTurn reports whether a creature `playerID` controlled
// left the battlefield this turn (Tale of Momo, That's Rough Buddy).
//
// Caller must hold g.mu.
func (g *Game) CreatureLeftThisTurn(playerID uuid.UUID) bool {
	return g.TurnTallyFor(playerID).CreaturesLeft > 0
}

// PermanentReturnedToHandThisTurn reports whether a permanent was
// returned to `playerID`'s hand from the battlefield this turn (#4973,
// Miles O'Brien, Transporter Ops' intervening "if", CR 603.4).
//
// Caller must hold g.mu.
func (g *Game) PermanentReturnedToHandThisTurn(playerID uuid.UUID) bool {
	return g.TurnTallyFor(playerID).PermanentsReturnedToHand > 0
}

// LandToGraveyardThisTurn reports whether a land `playerID` controlled
// was put into a graveyard from the battlefield this turn (#2664, The
// Lady of Otaria's intervening "if", CR 603.4).
//
// Caller must hold g.mu.
func (g *Game) LandToGraveyardThisTurn(playerID uuid.UUID) bool {
	return g.TurnTallyFor(playerID).LandsToGraveyard > 0
}

// EnchantmentToGraveyardThisTurn reports whether an enchantment was put
// into `playerID`'s graveyard from the battlefield this turn (#5493, Kami
// of Transience's end-step "if", CR 603.4).
//
// Caller must hold g.mu.
func (g *Game) EnchantmentToGraveyardThisTurn(playerID uuid.UUID) bool {
	return g.TurnTallyFor(playerID).EnchantmentsToGraveyard > 0
}

// CreaturesToGraveyardThisTurn is how many creatures were put into
// playerID's graveyard from the battlefield this turn (Asmira, Holy Avenger).
//
// Caller must hold g.mu.
func (g *Game) CreaturesToGraveyardThisTurn(playerID uuid.UUID) int {
	return g.TurnTallyFor(playerID).CreaturesToGraveyard
}

// CardsToGraveyardFromHandOrLibraryThisTurn is how many cards were put into
// playerID's graveyard from their hand or library this turn (Welcome the
// Dead). Caller must hold g.mu.
func (g *Game) CardsToGraveyardFromHandOrLibraryThisTurn(playerID uuid.UUID) int {
	return g.TurnTallyFor(playerID).CardsToGraveyardFromHandOrLibrary
}

// CardsToGraveyardThisTurn is how many cards were put into playerID's
// graveyard from anywhere this turn (Fraying Sanity). Caller must hold g.mu.
func (g *Game) CardsToGraveyardThisTurn(playerID uuid.UUID) int {
	return g.TurnTallyFor(playerID).CardsToGraveyard
}

// CreatureCardsToGraveyardThisTurn is how many creature cards were put into
// playerID's graveyard from anywhere this turn (Cloakwood Hermit). Caller
// must hold g.mu.
func (g *Game) CreatureCardsToGraveyardThisTurn(playerID uuid.UUID) int {
	return g.TurnTallyFor(playerID).CreatureCardsToGraveyard
}

// noteAnyToGraveyardLocked counts one card put into its owner's graveyard
// from any zone (CardsToGraveyard). A token is not a card (CR 111.1).
// Caller must hold g.mu.
func (g *Game) noteAnyToGraveyardLocked(ev Event) {
	if ev.NewZone != ZoneGraveyard || ev.CardID == uuid.Nil {
		return
	}
	if c := g.findCardByIDLocked(ev.CardID); c != nil && c.Owner != uuid.Nil && !c.IsToken() {
		creature := c.IsCreature() && ev.OldZone != ZoneGraveyard
		g.bumpPlayerTally(c.Owner, func(p *PlayerTurnTally) {
			p.CardsToGraveyard++
			if creature {
				p.CreatureCardsToGraveyard++
			}
		})
	}
}

// noteHandOrLibraryToGraveyardLocked counts one card put into its owner's
// graveyard from a hand or a library (CardsToGraveyardFromHandOrLibrary).
// Caller must hold g.mu.
func (g *Game) noteHandOrLibraryToGraveyardLocked(ev Event) {
	if ev.NewZone != ZoneGraveyard || ev.CardID == uuid.Nil || (ev.OldZone != ZoneHand && ev.OldZone != ZoneLibrary) {
		return
	}
	if c := g.findCardByIDLocked(ev.CardID); c != nil && c.Owner != uuid.Nil {
		g.bumpPlayerTally(c.Owner, func(p *PlayerTurnTally) { p.CardsToGraveyardFromHandOrLibrary++ })
	}
}
