package game

// counter_types.go is the canonical registry of MTG counter names
// used by the engine. Counter strings are free-form (Card.Counters
// and Player.Counters are both string-keyed) so unknown / homebrew
// names round-trip without validation, but the named constants here
// give the SBA loop and the wire view stable identifiers and let
// the client mirror this list for iconography + colour.
//
// The full canonical taxonomy from the MTG comprehensive rules has
// ~80 entries. The constants below cover the ones the S13.x engine
// references directly (loyalty, defense, +1/+1, -1/-1, poison,
// energy, experience, rad). The client's iconography list
// (client/src/lib/counterTypes.ts) carries a slightly larger
// pinned set; everything else renders as text-only pips.

// Card-level counter type identifiers.
const (
	// CounterPlusOne is the +1/+1 counter. Stacks with other
	// +1/+1 counters (cf. CR 122.1a) and cancels 1-for-1 against
	// CounterMinusOne via the SBA in CR 704.5q.
	CounterPlusOne = "+1/+1"
	// CounterMinusOne is the -1/-1 counter; same shape as
	// CounterPlusOne but with negative effect on P/T.
	CounterMinusOne = "-1/-1"
	// CounterLoyalty is the planeswalker loyalty counter (CR 606).
	// SBA: a planeswalker with 0 loyalty counters → graveyard
	// (CR 704.5i).
	CounterLoyalty = "loyalty"
	// CounterDefense is the battle defense counter (post-MoM).
	// SBA: a battle with 0 defense counters → graveyard
	// (CR 704.5v/w).
	CounterDefense = "defense"
	// CounterCharge is a generic resource counter (Aether Vial,
	// Coalition Relic, etc.). No SBA.
	CounterCharge = "charge"
	// CounterStorage is the storage counter (Mage-Ring Network,
	// Crucible of the Spirit Dragon, the Mirrodin storage lands). A
	// generic resource counter like CounterCharge, distinct because
	// the cards that bank them spend them by the handful and print
	// "storage counter" in the cost. No SBA. Added with #789's
	// variable counter cost.
	CounterStorage = "storage"
	// CounterStun is the stun counter (post-NEO). A would-be untap
	// removes one instead; untapPermanentLocked enforces it for every
	// untap, not as a state-based action.
	CounterStun = "stun"
	// CounterShield is the shield counter (post-MOM).
	CounterShield = "shield"
	// CounterAge is the age counter (CR 122.1 — no lettered subrule of
	// its own), placed by cumulative
	// upkeep (CR 702.24a) and by nothing else in the catalog. No SBA:
	// its whole job is to be COUNTED, once a turn, by the keyword's
	// own upkeep trigger, which then charges its cost that many
	// times. See cards/effects/cumulative_upkeep.go (#567).
	CounterAge = "age"
	// CounterLore is the saga lore counter (CR 714). SBA: a saga
	// whose final-chapter lore counter is set is sacrificed by
	// its controller (CR 704.5s). The advance-chapter trigger
	// lands in S14+ with the effect catalog.
	CounterLore = "lore"
	// CounterTime is the time counter (CR 122.1 — no lettered subrule
	// of its own), placed by suspend
	// (CR 702.62a) and removed one per upkeep by the suspended card's
	// own exile trigger. No SBA: it is a countdown that one trigger
	// reads, and having any at all is what "suspended" MEANS
	// (CR 702.62b) — which is why suspend needs no per-card flag
	// beside it. MoveCard clears counters on the way out of exile
	// (CR 400.7), so a suspended creature never enters the
	// battlefield carrying them.
	CounterTime = "time"
	// CounterDream is the dream counter (Goliath Daydreamer): put on a
	// spell's card as it is exiled instead of going to the graveyard.
	// It marks the card as one Goliath Daydreamer may cast from exile.
	// MoveCard clears counters on the way out of exile (CR 400.7).
	CounterDream = "dream"
	// CounterFinality is the finality counter (CR 122.1h). One or more
	// of them on a permanent create a single replacement effect: "If
	// this permanent would be put into a graveyard from the battlefield,
	// exile it instead." The rule is an engine-owned replacement
	// (finality_counters.go), so a counter that any card puts on any
	// permanent works, not only the ones on the cards that print it.
	CounterFinality = "finality"
	// CounterLevel is the level counter (CR 702.87a: "Level up [cost]"
	// means "[Cost]: Put a level counter on this permanent. Activate
	// only as a sorcery."). No SBA: a leveler card's level symbols count
	// them (CR 711.2), in cards/effects/leveler.go. A Class's level is a
	// designation, not this counter (CR 702.87c).
	CounterLevel = "level"
	// CounterFade is the fade counter (CR 122.1 — no lettered subrule of
	// its own), placed by fading (CR 702.32a) and removed one per upkeep
	// by the keyword's own trigger, which sacrifices the permanent once
	// there is none left to remove. No SBA. Several fading cards also
	// spend them as a cost ("Remove a fade counter from this creature:
	// …") or count them (Rusting Golem). See cards/effects/fading.go
	// (#5802).
	CounterFade = "fade"
	// CounterMemory is the memory counter (CR 122.1, no lettered subrule
	// of its own; #6124). It goes on cards in exile, not permanents: The
	// Animus and Altaïr Ibn-La'Ahad exile a creature card "with a memory
	// counter on it" and later copy a creature card in exile that has one.
	// No rule of its own; it stays on the card until the card leaves exile
	// (CR 122.2). See cards/effects/exile_with_counter_on_it.go.
	CounterMemory = "memory"
)

// Player-level counter type identifiers.
const (
	// CounterPoison is the poison counter (CR 122.1f — 122.1d is the
	// stun counter in the pinned Aug 2026 CR, and this line said
	// 122.1d until ADR 0056 checked it). 10 poison
	// counters lose the game (CR 704.5c). Player.Poison stays as
	// a duplicate int field for backwards-compat with the S10
	// SetPoison action — both fields are kept in sync.
	CounterPoison = "poison"
	// CounterEnergy is the energy counter (Kaladesh resource
	// counter; CR 107.14). No game-loss condition. Player.Energy
	// stays as a duplicate int field for backwards-compat.
	CounterEnergy = "energy"
	// CounterExperience is the experience counter (Commander
	// 2015; CR 122.1 — no lettered subrule of its own).
	CounterExperience = "experience"
	// CounterRad is the rad counter (Fallout / Warhammer 40K
	// crossover; CR 122.1i / CR 728). The inherent triggered ability
	// fires at the beginning of that player's precombat main phase:
	// they mill a number of cards equal to their rad counters, then
	// lose 1 life and remove one rad counter for each NONLAND card
	// milled that way — not a draw-based trigger. The trigger is
	// rad_counters.go (#2042).
	CounterRad = "rad"
	// CounterTicket is the ticket counter (CR 107.17: "The ticket symbol
	// is {TK}. It represents one ticket counter."). "You get {TK}" puts
	// one on the player; a sticker's ticket cost removes them (CR
	// 107.17a, 123.3c). No game-loss condition. See sticker.go and ADR
	// 0208.
	CounterTicket = "ticket"
	// CounterContract is the contract counter (#6123, Miss Highwater: "they
	// may discard their hand. If they do, they draw seven cards and get a
	// contract counter. For as long as they have a contract counter, when
	// they lose the game, …"). A player counter with no rule of its own (CR
	// 122.1): the card's delayed trigger reads it as the player leaves.
	CounterContract = "contract"
)

// PoisonLethal is the poison-counter total at which a player loses
// the game (CR 704.5c). Codified as a constant so the SBA threshold
// is easy to find.
const PoisonLethal = 10

// KnownCardCounters is the slice form of the card-level counter
// constants for iteration. The wire surface ships this on demand
// (counter_types endpoint, when added) so clients can stay in sync
// without round-tripping through the action protocol.
var KnownCardCounters = []string{
	CounterPlusOne,
	CounterMinusOne,
	CounterLoyalty,
	CounterDefense,
	CounterCharge,
	CounterStorage,
	CounterStun,
	CounterShield,
	CounterLore,
	CounterAge,
	CounterTime,
	CounterDream,
	CounterHone,
	CounterFinality,
	CounterLevel,
	CounterFade,
	CounterMemory,
	CounterPrimeval,
}

// KnownPlayerCounters is the slice form of the player-level counter
// constants. Same role as KnownCardCounters for the player axis.
var KnownPlayerCounters = []string{
	CounterPoison,
	CounterEnergy,
	CounterExperience,
	CounterRad,
	CounterTicket,
	CounterContract,
}
