package game

import "cmp"

// purpose.go — ADR 0126 §6: a declared purpose for what a spell or an
// ability does.
//
// The heuristic bot reads the seat's filtered view and nothing else
// (ADR 0033 §3). Wrath of God and Divination are both untargeted
// sorceries with a mana value, and a spell's effect is an OnResolve
// closure, so nothing on the wire told them apart. A Purpose is the
// catalog's answer: printed amounts, declared by hand on the card file
// like Completeness, never derived at run time.
//
// The engine never reads it. It is catalog data projected into the
// view (`purpose` on a card, a mode, an alternative cost, an activated
// row and an ability row), so it is not game state: nothing captures
// it and SnapshotSchemaVersion does not move for it.
//
// One type for every place it is declared. ADR 0106 §1 decision 8
// introduced it as ActivationPurpose, for "Any player may activate
// this ability" rows; ADR 0126 widened it. The fields that make no
// sense in a slot are refused there by effects.Register (see
// effects/purpose.go), so a declaration that nothing would read fails
// at boot rather than being silently ignored.

// EdictPlayer names the one player a triggered edict takes from, by where
// the triggering event carries them (#7595). It is catalog data, never
// written to a snapshot.
type EdictPlayer string

const (
	// EdictEventActor is the event's Actor: the player whose step began,
	// who cast the spell, or who searched their library.
	EdictEventActor EdictPlayer = "event_actor"
	// EdictEventTarget is the event's Target: the player dealt the damage.
	EdictEventTarget EdictPlayer = "event_target"
	// EdictOpponents is every opponent of the row's controller and never
	// the controller (#7858): Grave Pact's "each other player sacrifices",
	// Dictate of Erebos's "each opponent sacrifices", Thraximundar's
	// "defending player sacrifices". The seat's own such trigger takes
	// nothing of the seat's.
	EdictOpponents EdictPlayer = "opponents"
)

// Purpose is what a spell, a mode, an alternative cost or an ability
// does, as printed amounts. The zero value is "no declared purpose".
//
// Every amount is the PRINTED number: Night's Whisper draws 2, Harrow
// puts 2 lands onto the battlefield. A card whose amount is X, or is
// counted at resolution ("draw a card for each creature you control"),
// does not declare it, because no number here would be true.
type Purpose struct {
	// EntryCounters describes reliable fixed and X own-entry clauses from
	// catalog constructors. It excludes conditional/board-dependent amounts.
	EntryCounters *EntryCounterAmounts
	// EntersTriggerXCounters is declared on the card slot of a creature
	// whose own enters trigger puts X +1/+1 counters on it, X being the
	// value announced for it (CR 107.3m): Wan Shi Tong, Librarian, The
	// Master of Keys (#8455). Those counters are a trigger's, not an
	// "enters with" clause (CR 614.1c), so no Replacement or
	// EntersWithCountersFromCast projects them; CardPurposeOfPtr projects
	// this one onto EntryCounters as an X amount, so the reader sees the
	// body the cast's X buys.
	EntersTriggerXCounters bool

	// LandEntry is projected from a land's own catalog replacements:
	// "tapped" for an unconditional self-tap, "untapped" for no entry
	// replacements, "pay_life" when its only own replacement is "you may
	// pay N life; if you don't, it enters tapped" (#6625), empty for
	// other unknown/conditional entry (#4317).
	// It is not a prediction of other permanents' replacement effects.
	LandEntry string
	// LandEntryOtherLandsAtMost is projected from a land's own
	// "enters tapped unless you control N or fewer other lands" (the
	// fastlands, #6654): N, with LandEntry left empty, since whether it
	// enters tapped depends on the board. The reader counts its
	// controller's other lands: at most N, it enters untapped.
	LandEntryOtherLandsAtMost int
	// LandEntryUnlessLandTypes is projected from a land's own "enters
	// tapped unless you control a <type> or a <type>" (the checklands
	// and the Castles): the land types, space-separated ("Island
	// Swamp"), with LandEntry left empty. The reader looks at its
	// controller's lands: one of those types, and it enters untapped.
	LandEntryUnlessLandTypes string
	// LandEntryOtherLandsAtLeast is projected from a land's own "enters
	// tapped unless you control N or more other lands" (the slowlands):
	// N, with LandEntry left empty. The reader counts its controller's
	// other lands: at least N, it enters untapped.
	LandEntryOtherLandsAtLeast int
	// LandEntryBasicsAtLeast is projected from a land's own "enters
	// tapped unless you control N or more basic lands" (the battle
	// lands): N, with LandEntry left empty. The reader counts its
	// controller's basic lands: at least N, it enters untapped.
	LandEntryBasicsAtLeast int
	// LandEntryRevealsLandTypes is projected from a land's own "you may
	// reveal an A or B card from your hand; if you don't, it enters
	// tapped" (the reveal lands, #7612): the land types it names ("Swamp
	// Mountain"), with LandEntry left empty. The reader looks at its
	// controller's hand.
	LandEntryRevealsLandTypes string
	// LandEntryOpponentsAtLeast is projected from a land's own "enters
	// tapped unless you have N or more opponents" (the bond lands,
	// #8246): N, with LandEntry left empty. The reader counts its
	// controller's opponents still in the game (CR 800.4a).
	LandEntryOpponentsAtLeast int
	// FetchesLands is projected from a land's own activated row that
	// sacrifices the land and declares Lands (a fetch land, #7224): how
	// many lands the row puts onto the battlefield. FetchLife is the
	// life that row costs. A search's options carry no ability rows, so
	// this is how a searcher sees that a land is a fetch.
	FetchesLands int
	FetchLife    int
	// CreatureAtDevotion is projected from a God's own devotion gate
	// (#6659): "as long as your devotion to <colours> is less than N,
	// this isn't a creature". Nil for every other card. The reader
	// counts its controller's devotion: below N, the God is an
	// enchantment, not a creature.
	CreatureAtDevotion *DevotionGate
	// AffinityFor is projected from the card's own affinity (CR 702.41a,
	// #7614): the type word of the permanents that make this spell {1}
	// cheaper each ("Artifact"). Empty for every other card.
	AffinityFor string
	// TopOfLibraryPlay is projected from the card's own standing
	// permission to play or cast cards from the top of its controller's
	// library (CR 401.5, #8393): Mystic Forge, Future Sight, Courser of
	// Kruphix. Nil for every other card, and never declared.
	TopOfLibraryPlay *TopOfLibraryPlay
	// GraveyardCount is projected from the card's own static that reads
	// its controller's graveyard (#9163): delirium's card types,
	// threshold's cards, and the P/T it adds once met. Nil for every
	// other card, and never declared on a purpose.
	GraveyardCount *GraveyardCount
	// EquipCost is projected from the card's own equip ability (CR 702.6a,
	// #7736): its mana cost ("{1}" on Swiftfoot Boots), so a reader can
	// price casting and equipping an Equipment still in hand. Empty for
	// every other card, and never declared.
	EquipCost string
	// ReturnsLandOnEntry declares the printed mandatory return of a
	// land its controller controls, on a bounce land's card purpose.
	ReturnsLandOnEntry bool

	// Draws is how many cards its controller draws ("you draw a
	// card", CR 109.5: "you" is the player who cast or activated it).
	// On an any-player row that is the activator (ADR 0106).
	Draws int
	// DrawsIsX is set when its controller draws the spell's X ("draw X
	// cards": Pull from Tomorrow) (#6593). Draws is then zero, and a
	// reader takes the X the move names, as Sweep.AmountIsX does.
	// Declared on the card, a spell's mode or an activated row whose X
	// is announced with the activation (#8946: Sphinx of the
	// Revelation's "Pay X {E}: Draw X cards.").
	DrawsIsX bool
	// DrawsCounted is set when the cards its controller draws are a
	// count taken at resolution, and names what is counted (#6593):
	// DrawCountCreatures for "draw a card for each creature you control"
	// (Shamanic Revelation), DrawCountGreatestPowerNonHuman for "draw
	// cards equal to the greatest power among non-Human creatures you
	// control" (Return of the Wildspeaker). Draws is then zero, since no
	// printed number would be true; the reader counts from the view, as
	// it does for TokensPerControlled. Declared on the card, a spell's
	// mode or an activated row (#6790: Garruk, Primal Hunter's −3,
	// DrawCountGreatestPower).
	DrawsCounted DrawCount
	// DrawCountSubtype is the subtype DrawCountSubtypeYouControl counts
	// ("Vampire", #8385). Empty for every other count.
	DrawCountSubtype string
	// DrawLosesLife is set beside a declared draw whose controller also
	// loses 1 life for each card it draws, from the same count (#8385):
	// Champion of Dusk's "you draw X cards and you lose X life". The life
	// is an effect, not a cost (CR 118.1), so nothing else declares it.
	DrawLosesLife bool
	// EachPlayerDrawsX is set when each player, its controller among
	// them, draws the announced X (#6714): Folio of Fancies' "{X}{X},
	// {T}: Each player draws X cards". Draws is then zero. A reader
	// prices its controller's X as its own draw and each opponent's X as
	// a gift. Declared on the card, a spell's mode or an activated row.
	EachPlayerDrawsX bool
	// EachPlayerReanimates is how many creature cards each player, its
	// controller among them, puts from their own graveyard onto the
	// battlefield, each choosing their own with no target (#7579): Exhume
	// 1, Crypt Champion's enters trigger 1. A reader prices the
	// controller's return as its own gain and each opponent's as a gift.
	// Declared on the card only.
	EachPlayerReanimates int
	// EachPlayerReanimatesMaxMV is the greatest mana value a card
	// EachPlayerReanimates returns may have (#7579): Crypt Champion 3.
	// Zero is no limit. Refused without EachPlayerReanimates.
	EachPlayerReanimatesMaxMV int
	// EachPlayerDraws is how many cards each player, its controller among
	// them, draws when the number is printed (#7764): Temple Bell's "{T}:
	// Each player draws a card" 1, Vision Skeins 2. Draws is then zero,
	// and a reader prices it as it prices EachPlayerDrawsX's X. Declared
	// where EachPlayerDrawsX may be.
	EachPlayerDraws int
	// PileSplit is how many cards it reveals for an opponent to separate
	// into two piles, one of which its controller puts into their hand
	// (#6593): Fact or Fiction 5. Not a draw (CR 121.1): the cards go to
	// the hand from a pile its controller picks. Declared on the card or
	// a spell's mode only.
	PileSplit int
	// ControllerLosesLife is how much life the SOURCE'S CONTROLLER
	// loses ("Xantcha's controller loses 2 life"). Only on an
	// any-player activated row, where the activator and the
	// controller differ (ADR 0106 §1 decision 8), on an activated row
	// of the controller's own, the life one activation loses it
	// (#10344: Professor Onyx's "+1: You lose 1 life"), or on a
	// your_first_main, your_upkeep or you_attack_player trigger, what
	// one firing costs (#7654, #8168, #10396: Demonic Covenant's 1 for
	// each player its Demons attack).
	ControllerLosesLife int
	// UntapsLands is set on an activated row that untaps every land its
	// controller controls (#6713): Beledros Witherbloom's "Pay 10 life:
	// Untap all lands you control". What it buys is the mana those lands
	// make again this turn, so a reader prices it by what that mana casts.
	UntapsLands bool
	// UntapsTargets is set on an activated row whose whole effect untaps
	// its targets (#7627): Tezzeret the Seeker's "+1: Untap up to two
	// target artifacts", Tyvar, Jubilant Brawler's "+1: Untap up to one
	// target creature". A pick that is already untapped gains nothing
	// from it, so a reader prices only the tapped ones.
	UntapsTargets bool
	// UntapGrowsArtifactCreature is set beside UntapsTargets on a row
	// that also puts a +1/+1 counter on a pick that is an artifact
	// creature (#7627): Tezzeret, Cruel Captain's "0: Untap target
	// artifact or creature. If it's an artifact creature, put a +1/+1
	// counter on it." Such a pick gains the counter even when it is
	// already untapped; any other untapped pick gains nothing.
	UntapGrowsArtifactCreature bool
	// SelfMills is set on an activated row whose effect mills its
	// controller's own library (#7175): Skola Grovedancer's "{2}{G}: Mill a
	// card." 1. Not a payoff, but cards the library loses, which a nearly
	// empty library cannot spare. A mill paid as a cost is MoveCost.Mill.
	// An enters trigger that mills its controller declares it too (#8375):
	// Deadbridge Chant's "When this enchantment enters, mill ten cards." 10,
	// which a cast sets off. So does a recurring trigger that mills its
	// controller each turn (#10127): Demonic Covenant's "at the beginning
	// of your end step, create a 5/5 black Demon ..., then mill two
	// cards." 2, with Fires your_end_step.
	SelfMills int
	// SelfMillsCounted is set when the cards a triggered row mills its
	// controller are a count taken as it resolves, and names what is
	// counted (#8706): "source_power" on The Sabertooth Wizard's "whenever
	// this creature attacks, mill cards equal to its power". SelfMills is
	// then zero. Allowed only on a self_attacks row, or as
	// "twice_cast_x" on an enters row (#10208): The Master of Keys' "when
	// The Master of Keys enters, ... mill twice X cards", X being the
	// value the spell was cast with.
	SelfMillsCounted MillCount
	// DeclineEmptiesLibrary is set on a cumulative upkeep row whose
	// source also prints "When a player doesn't pay this permanent's
	// cumulative upkeep, that player exiles all cards from their library"
	// (#9312): Thought Lash. A decline puts that trigger on the stack above
	// the rest of its controller's upkeep batch, so a draw that resolves
	// after it finds an empty library (CR 704.5b). Allowed only on a
	// triggered row of the cumulative upkeep keyword.
	DeclineEmptiesLibrary bool
	// ShieldsController is set on a flash permanent that keeps combat
	// damage from killing its controller the turn it enters (#7116):
	// Selfless Squire's "prevent all damage that would be dealt to you
	// this turn", Haze Frog's Fog. `prevent` alone does not say so: most
	// flash creatures that declare it prevent damage to something else, or
	// only a few points of it. #7169: also on a spell that does the same
	// and declares something beside its defensive answers, so a reader
	// still knows it for a fog: Take the Bait (`combat_grant`), Druid's
	// Deliverance (`makes_blocker`), Comeuppance (`remove`), Peel Out (a
	// token).
	ShieldsController bool
	// GrowsFromPreventedDamage is set beside ShieldsController on a
	// creature that puts a +1/+1 counter on itself for each point of
	// damage to its controller a prevention stops (#10373): Selfless
	// Squire's "Whenever damage that would be dealt to you is prevented,
	// put that many +1/+1 counters on this creature." So its shield,
	// cast after blocks, makes the body as big as the hit it stops.
	// Declared on the card alone.
	GrowsFromPreventedDamage bool
	// EdictPlayer says whose permanents a triggered edict (AnswerRemove on
	// a triggered row) takes when it is one player the triggering event
	// names (#7595): Braids, Cabal Minion's "at the beginning of each
	// player's upkeep, that player sacrifices ..." reaches only the player
	// whose upkeep it is. EdictOpponents says it takes only from its
	// controller's opponents (#7858). The zero value names nobody, and the
	// edict is read as reaching every player. Only beside AnswerRemove on a triggered row;
	// internal/legal reads it (abilityReaches).
	EdictPlayer EdictPlayer
	// PreventsCombatDamageOnly is set when every prevention it declares
	// (its `prevent` answer) is of combat damage alone (#7251): Fog's
	// "prevent all combat damage that would be dealt this turn", Spore
	// Frog's, Arachnogenesis's "by non-Spider creatures". Combat damage
	// is dealt only in the combat damage step (CR 510.1), so such a
	// prevention answers no wipe, removal, edict or burn on the stack;
	// internal/legal matches its `prevent` only where a combat makes
	// `prevent` match (answer_window.go). A row that also prevents
	// non-combat damage (Selfless Squire, a Circle of Protection) does
	// not declare it. Only beside AnswerPrevent.
	PreventsCombatDamageOnly bool
	// BlockersFromCombat is set when every creature token its
	// `makes_blocker` answer makes is counted by a combat (#8052):
	// Arachnogenesis's "X, where X is the number of creatures attacking
	// you", Galadhrim Ambush's and Flurry of Wings' attacking creatures,
	// Inkshield's Inkling for each combat damage it prevents, Right of
	// Vengeance's token when a creature deals you combat damage. Outside
	// a combat it makes none, so internal/legal does not match it at an
	// opponent's empty end step, the window #6860 keeps for a flash
	// creature or an instant-speed token maker (answer_window.go). A row
	// whose token comes anyway (Druid's Deliverance's populate, Stone
	// Idol Trap's Construct) does not declare it. Only beside
	// AnswerMakesBlocker. Catalog data, not on the wire.
	BlockersFromCombat bool
	// ManaOnly is set on a spell whose whole effect is mana for its
	// controller this turn (#7417): Dark Ritual, Battle Hymn, High Tide's
	// extra {U}, Rain of Filth's grant to lands. Unspent mana empties as
	// the step ends (CR 106.4), so with nothing on the stack outside its
	// controller's main phases internal/legal reads the cast as no play
	// (answer_window.go). Only on the card, beside exactly AnswerValue. A
	// spell that does anything else (Manamorphose draws, Spoils of Evil
	// gains life) does not declare it.
	ManaOnly bool
	// CountsFightCreatures is set on a value spell, or a mode of one, whose
	// amount counts creatures that a fight can remove or untap (#7816):
	// attacking creatures (Keep Watch), tapped ones (Crash the Party) or its
	// controller's (Folk Medicine). It can give less after combat, so
	// internal/legal keeps its class in the seat's own combat
	// (own_combat_value.go). Only beside exactly AnswerValue.
	CountsFightCreatures bool
	// ManaCounted is set on a ManaOnly spell that adds mana for each of
	// something counted as it resolves, and names what is counted (#7242),
	// as DrawsCounted does for a draw: Battle Hymn's creatures, Brightstone
	// Ritual's Goblins. With none, the spell does nothing. The bot reads
	// it to give up such a card; it prices no cast by it.
	ManaCounted ManaCount
	// ManaCountSubtype is the creature type ManaCountCreaturesOfSubtype
	// counts ("Goblin"). Empty for every other count.
	ManaCountSubtype string
	// NeedsExiledCard is set on an activated row that only moves cards
	// exiled with its source (Card.ExiledWith, CR 607.2a) and so does
	// nothing while none is (#7459): Currency Converter's "{T}: Put a card
	// exiled with this artifact into its owner's graveyard", Synod
	// Sanctum's return. Only for a row that reads the stamp: the bot reads
	// the same link off the view (`exiled_with`), which a card exiled face
	// down hides from a seat that may not look at it, so a row over those
	// does not declare it.
	NeedsExiledCard bool
	// ExiledCardForToken is set beside NeedsExiledCard on a row that puts
	// one such card into its owner's graveyard and makes a token for it: a
	// Treasure for a land card, a 2/2 creature for any other (#6665:
	// Currency Converter). It is what the row pays, as the
	// ChooseGraveyardForToken prompt it asks says of each card.
	ExiledCardForToken bool
	// PreventsOnlyDamageToYou is set on a row or spell whose every
	// prevention is of damage that would be dealt to its controller
	// (#7313): Thought Lash's "Prevent the next 1 damage that would be
	// dealt to you this turn", Riot Control, the Circles of Protection.
	// It saves no creature or other permanent, so an opponent's item that
	// targets only a permanent, or a fight of blocked and blocking
	// creatures, is nothing it prevents. Server-side only: smart auto-pass
	// reads it (internal/legal, you_prevent.go), and the bot reads it off
	// the wire (#10231). Only beside AnswerPrevent.
	PreventsOnlyDamageToYou bool
	// DamagesUntargetedPlayer is set on a spell, mode or ability that
	// has a target and also deals damage, or can, to a player it doesn't
	// target (#7313): the controller or owner of what it targets (Smash to
	// Smithereens), each player (Devastate) or each
	// opponent (Extended Absence). A damage behind a kicker, an "unless" or
	// a condition counts. The targets alone don't show that player is
	// threatened, so smart auto-pass reads this for a move that only
	// prevents damage to its controller (PreventsOnlyDamageToYou).
	// DamagesController is the caster's own damage, not this. Server-side
	// only, not on the wire. TestDamageToAnUntargetedPlayerIsDeclared
	// (internal/cards/coverage) finds a card that prints it and declares
	// nothing.
	DamagesUntargetedPlayer bool
	// TapsCreature is set on an activated row whose whole effect is to
	// tap the creature it targets (#8258): Ballynock Trapper's "{T}: Tap
	// target creature.", Drowner of Hope's Scion sacrifice. It keeps one
	// creature out of one combat, so internal/legal matches such a move
	// only at an opponent's beginning of combat, while the target could
	// still be declared as an attacker, and in its controller's own
	// declare attackers step, while the target could still be declared as
	// a blocker (the owner's decision of 2026-12-27,
	// answer_window_tap_creature.go). A row that does more (a stun
	// counter, "doesn't untap", tap or untap) or that can tap another
	// kind of permanent does not declare it. Beside AnswerRestrict, which
	// five such rows and two that tap several creatures declared before,
	// this decides the window and the kind is only what the bot reads; no
	// other kind goes beside it. Server-side only, not on the wire: the
	// bot prices the tap as before.
	TapsCreature bool
	// HitsUntargetedPermanents is set on a spell, mode or ability that has
	// a target and also destroys, damages, exiles or returns permanents it
	// doesn't target, where no Sweep says so (#8243): Cleansing Beam's
	// "target creature and each other creature that shares a color with
	// it", Chandra Nalaar's "target player or planeswalker and each
	// creature that player [...] controls". Aimed at one permanent of
	// yours, it can still take another, so smart auto-pass reads a save
	// against it as against a sweep. Permanents with the target's own name
	// (Maelstrom Pulse) and what is attached to it need no declaration:
	// the window compares those itself. Server-side only, not on the wire.
	// TestHitsOnUntargetedPermanentsAreDeclared (internal/cards/coverage)
	// finds a card that prints it and declares nothing.
	HitsUntargetedPermanents bool
	// SelfReturn is set on a triggered or activated row that returns its
	// own card from the graveyard (#7242), so a holder knows that
	// discarding the card costs little: Bloodghast's landfall, Master of
	// Death's upkeep, Reassembling Skeleton's "{1}{B}:". Declared, by the
	// owner's decision of 2026-12-24, never read from the label or the
	// row's zone. Only for a return its owner can count on: one that needs
	// nothing but a land drop, an upkeep, or the price it names. A row that
	// also wants a sacrifice, a discard, an exile, a die roll or a board
	// condition does not declare it, nor does a dies trigger.
	// ReturnsSource also marks a free return to the battlefield, for the
	// price of the card's death (#7637); Bloodghast declares both.
	SelfReturn *SelfReturn
	// NeedsAttackers is set on an activated row whose effect reads only
	// the creatures attacking as it resolves, and does nothing while none
	// is (#7573): Tidal Flats' "For each attacking creature without
	// flying, its controller may pay {1}". A reader holds it outside
	// combat; the row's Answers say what it does under an attack.
	NeedsAttackers bool
	// RemovesAttacker is set on an activated row whose whole effect
	// removes its target attacking creature from combat (CR 506.4):
	// Labyrinth of Skophos's "Remove target attacking or blocking creature
	// from combat" (#8302). The damage it stops is whatever that attacker
	// was aimed at, so the reader asks whom. Refused off an activated row.
	RemovesAttacker bool
	// EmptyWhen names a board on which an activated row does nothing for
	// its controller, so its cost buys nothing (#7613). On the card it is
	// EmptyWithoutTargets alone (#8414).
	EmptyWhen EmptyCase
	// TargetMills is set on an activated row whose whole effect is that
	// its target player mills that many cards (#7613): Nephalia
	// Drownyard's 3. A counted or X mill, and a row that does more, declare
	// nothing here. A mill of its own controller is SelfMills.
	TargetMills int
	// EachOpponentMills is the cards each opponent of its controller mills,
	// a printed number (#7655), on a card (what the spell or its enters
	// trigger does: Fractured Sanity 14, Sphinx Mindbreaker 10) or an
	// activated row. An "each player mills" is not this.
	EachOpponentMills int
	// EachOpponentMillsCounted is set when that number is a count taken as
	// it resolves, and names what is counted (#7655). EachOpponentMills is
	// then zero.
	EachOpponentMillsCounted MillCount
	// MillPlan is set on a card that wants cards put into an opponent's
	// graveyard from their library (#7613): it mills an opponent in bulk
	// or turn after turn (Bruvac, Sphinx's Tutelage), or it is paid or
	// sized by the cards there (Consuming Aberration). A bot that holds one
	// mills opponents on purpose. Declared on the card only.
	MillPlan bool
	// StripsProtection is set on an activated row that takes hexproof,
	// indestructible or shroud from the permanents its controller's
	// opponents control until end of turn (#7112): Shadowspear's "{1}:
	// Permanents your opponents control lose hexproof and
	// indestructible". It answers nothing by itself, only opens the way
	// for a removal spell or damage that follows, so such a row declares
	// `value` and a reader holds it until something follows it.
	StripsProtection bool
	// YesSpellTax is set on an optional triggered row whose "yes" makes
	// every spell its chooser casts this turn cost this much more generic
	// mana (#7574): Academy Loremaster's "that player may draw an
	// additional card. If they do, spells they cast this turn cost {2}
	// more to cast." A reader weighs the yes against what that costs the
	// turn's casts.
	YesSpellTax int
	// LosesLifeTargetManaValue is set on a spell whose controller loses
	// life equal to its target's mana value on resolution (#6713): Feed
	// the Swarm. The life is not a cost (CR 118.1), so a reader takes it
	// from the target the move names. A triggered row that returns its
	// target declares it too (#6699): Phyrexian Delver.
	LosesLifeTargetManaValue bool
	// DamagesController is set on a spell that deals this much damage
	// to its controller, or makes them lose this much life, on
	// resolution (#7056): Ashes to Ashes 5, Notion Rain 2, Sarkhan's
	// Rage 2 (when its controller has no Dragon). Like
	// LosesLifeTargetManaValue it is not a cost (CR 118.1), so a reader
	// charges it to the cast.
	DamagesController int
	// EntersRemovesCreature is set on a creature card whose enters
	// trigger destroys or exiles a target creature an opponent controls,
	// and on a graveyard row that returns it (encore, unearth): how many
	// creatures one entering removes (#7040, Ravenous Chupacabra 1). The
	// trigger is not the cast's own effect, so a reader prices it by the
	// best opposing creatures it would remove.
	EntersRemovesCreature int
	// EntersDestroys is set on a permanent card whose "When this enters"
	// trigger does nothing but destroy one target artifact or enchantment
	// (#7716), or one target permanent or nonland permanent (#8050, Spine
	// of Ish Sah): the card types the target may be, comma-separated and
	// lower case ("artifact", "enchantment", "artifact,enchantment", a
	// permanent "artifact,battle,creature,enchantment,land,planeswalker",
	// a nonland permanent the same without "land"). A clause
	// with a condition (kicked, tribute, a count of Mountains) or more
	// effects declares nothing. Like EntersRemovesCreature the trigger is
	// not the cast's own effect, so a reader prices it by the best
	// opposing permanent it could destroy.
	EntersDestroys string
	// EntersSteals is set on a permanent card whose "When this enters"
	// trigger gives its controller control of one target permanent, for
	// good or for as long as they control this one (#7654): the card types
	// the target may be, as EntersDestroys lists them (Master Thief
	// "artifact", Dragonlord Silumgar "creature,planeswalker"). A trigger
	// that hangs on a kicker declares it on Kicked. A steal until end of
	// turn, or of a target narrower than its types, declares nothing.
	EntersSteals string
	// EntersStealsUpToX narrows EntersSteals to a target with mana value X
	// or less, X the cast's announced X (#7654): Thieving Skydiver's
	// Kicked. Refused without EntersSteals.
	EntersStealsUpToX bool
	// EntersExilesEachOpponent is set on a permanent card whose "When
	// this enters" trigger exiles, for each opponent, up to one target
	// nonland permanent that player controls until it leaves (#7986,
	// Grasp of Fate, Bronzebeak Foragers). Like EntersRemovesCreature the
	// trigger is not the cast's own effect, so a reader prices it by the
	// best nonland permanent each opponent controls.
	EntersExilesEachOpponent bool
	// EntersDamagesCreature is set on a permanent card whose "When this
	// enters" (or "enters or attacks") trigger does nothing but deal this
	// much damage to one target creature (or creature or planeswalker) an
	// opponent controls (#8051, Skysovereign, Consul Flagship 3). A
	// trigger whose target may be its controller's own creature (Flametongue
	// Kavu's "target creature") declares nothing: with no opposing
	// creature it must hit one of theirs. Like EntersRemovesCreature the
	// trigger is not the cast's own effect, so a reader prices it by the
	// best opposing creature the damage kills.
	EntersDamagesCreature int
	// EntersReturnsToHand is set on a permanent card whose "When this
	// enters" trigger does nothing but return target cards from its
	// controller's graveyard to their hand (#6655): the card types it can
	// return, comma-separated and lower case ("creature",
	// "instant,sorcery"), "permanent" for any permanent card or "card"
	// for any card. A clause narrower than its types (a mana value, a
	// subtype, a kicker) declares nothing. The trigger is not the cast's
	// own effect, and is removed with no target (CR 603.3d).
	EntersReturnsToHand string
	// EntersDrawsWith is set on a permanent card whose "When this enters,
	// if you control <something>, draw a card" trigger draws only with
	// that permanent on its controller's side (#6655), and names it:
	// EntersDrawsWithPower4 (Garruk's Uprising) or
	// EntersDrawsWithArtifact (Scholar of Stars). Any other condition
	// declares nothing. The condition is an intervening if (CR 603.4), so
	// without it nothing triggers. Declared on the card only.
	EntersDrawsWith string
	// EntersTreasuresPer is set on a permanent card whose "When this
	// enters" trigger creates a Treasure for each permanent of a kind its
	// controller's opponents control (#6655), and names the kind:
	// EntersTreasuresPerArtifactOrEnchantment (Dockside Extortionist) or
	// EntersTreasuresPerArtifact (Smaug, Wicked Worm). Tokens stays 0,
	// since no printed number would be true; the reader counts from the
	// view. Declared on the card only.
	EntersTreasuresPer string
	// SearchesLibrary is set on an instant or sorcery whose own printed
	// instruction is "Search your library ..." (#6696): Harrow, Demonic
	// Tutor, Entomb. Lands and Tutors do not say it: a land may come off
	// the top of the library, and a Tutors card may be one looked at
	// (Dig Through Time) or sought. A search only one mode, a condition or
	// an activated ability of the card makes, a "library and/or graveyard"
	// search, and another player's search declare nothing. The bot reads it
	// off a spell on the stack, for its own "whenever an opponent searches
	// their library" triggers. Not an amount.
	SearchesLibrary bool
	// SearchesForX is set on a spell with {X} in its cost whose own
	// instruction searches for a card "with mana value X or less" (#8076):
	// Green Sun's Zenith, Finale of Devastation (which searches the library
	// and/or the graveyard, so declares no SearchesLibrary), Chord of
	// Calling. Its find grows with X, so the bot weighs this turn's X
	// against next turn's. Declared on the card only. Not an amount.
	SearchesForX bool
	// MoreAtX is N on a spell with {X} in its cost that does more once X
	// is N or more: "If X is 10 or more, copy each of those spells twice"
	// (Finale of Promise, #9783). The bot prices an X past what the
	// spell's targets need as wasted below N, and not from N up. Declared
	// on the card only. Not an amount.
	MoreAtX int
	// EntersReanimates is set on a creature card whose "When this
	// enters" trigger returns one target card from its controller's
	// graveyard to the battlefield (#7900): the card types it can return,
	// as EntersReturnsToHand names them ("creature"). A clause narrower
	// than its types (a mana value, a subtype, an opponent's graveyard)
	// declares nothing. The trigger is not the cast's own effect, so a
	// reader prices it by the best card of those types in the bot's own
	// graveyard.
	EntersReanimates string
	// EntersReanimatesLosesLife is set beside EntersReanimates when the
	// trigger's controller then loses life equal to the returned card's
	// mana value (#7900, Phyrexian Delver). Not a cost (CR 118.1): a
	// reader charges it to the return it prices.
	EntersReanimatesLosesLife bool
	// EntersReanimatesAnyGraveyard is set beside EntersReanimates when
	// the trigger's target is a card in any graveyard, not only its
	// controller's (#8238): Necromancy's "Put target creature card from a
	// graveyard onto the battlefield under your control". A reader prices
	// the return by the best such card in every graveyard. Declared on
	// the card only.
	EntersReanimatesAnyGraveyard bool
	// UpkeepDamageEachPlayerGrows is set on a permanent that, at the
	// beginning of its controller's upkeep, puts this many counters on
	// itself and then deals damage equal to its counters to each player,
	// its controller among them (#6793): Descent into Avernus 2. The
	// damage grows each upkeep and hits every player alike, so whoever
	// has the least life dies to it first. Declared on the card only.
	UpkeepDamageEachPlayerGrows int

	// UpkeepSacrificesSelfWithoutCreature is set on a permanent whose
	// upkeep trigger reads "sacrifice a creature. If you can't, sacrifice
	// this" (#7963, Eldrazi Monument): with no creature on its
	// controller's side but itself, the trigger on the stack sacrifices
	// it. A reader prices removal at it as already spent.
	UpkeepSacrificesSelfWithoutCreature bool

	// PowerCountsCreatures is set on a creature whose power is the number
	// of creatures its controller controls (#6723): Adeline, Resplendent
	// Cathar. The tokens its controller makes as it attacks add to the
	// damage it deals. Declared on the card only.
	PowerCountsCreatures bool
	// DamageSacrificesPermanents is set on a creature whose controller
	// sacrifices that many permanents instead of it being dealt damage
	// (#7727): Dralnu, Lich Lord. Damage never kills it, and each point a
	// block deals it costs its controller a permanent. Declared on the
	// card only.
	DamageSacrificesPermanents bool
	// SizeCounts is set on a creature whose power and toughness are each
	// the number of permanents of one kind its controller controls
	// (#6699): SizeCountsLands (Lumra, Bellow of the Woods) or
	// SizeCountsArtifacts (Master of Etherium), or the creature cards in
	// its controller's graveyard (SizeCountsGraveyardCreatures, #7730:
	// Old Stickfingers) or in all graveyards
	// (SizeCountsAllGraveyardCreatures: Mortivore, and Lhurgoyf, whose
	// toughness is one more), or the cards in its controller's hand
	// (SizeCountsHand, #7617: Psychosis Crawler), or its controller's lands
	// and the land cards in its graveyard (SizeCountsLandsAndGraveyardLands,
	// #8292: Multani, Yavimaya's Avatar). A creature with a printed
	// toughness counts only its power (#8451: Necrogoyf, Nightstalker
	// Engine). Off the battlefield the
	// view shows such a `*` as 0 (CR 208.2a says otherwise), so a reader
	// that prices the card coming back counts them itself. Declared on
	// the card only.
	SizeCounts string
	// NeedsLandTypes is set on a spell that does nothing unless its
	// controller controls a land with one of these land types as it
	// resolves (#7442), space separated as LandEntryUnlessLandTypes is:
	// every nonbasic type for March from Velis Vel, "Swamp" for Corrupt.
	// A reader counts its controller's lands. Declared on the card only,
	// and only when nothing at all is left without such a land.
	NeedsLandTypes string
	// LandsBecomeCopies is set on a spell whose controller's lands of a land
	// type chosen as it resolves each become a copy of its target (#9174:
	// March from Velis Vel). A reader that knows the target is legendary
	// knows the legend rule keeps one of them. Refused off the card, and not
	// declared on a copy "except it isn't legendary".
	LandsBecomeCopies bool
	// TargetsSpell reports that every target clause of the spell picks
	// something on the stack (#6699): a counterspell, a redirect. A reader
	// that prices a cast of it now knows there may be nothing to aim it
	// at. Read off the card's target statement by CardPurposeOf, never
	// declared.
	TargetsSpell bool
	// Storm is how many storm triggers the spell has (CR 702.40a; two
	// are two separate counts, CR 702.40b): each copies it once for every
	// other spell cast before it this turn (#8330). A reader that orders
	// a turn's casts now knows to cast it after the rest. Read off the
	// card's triggered rows by CardPurposeOf, never declared.
	Storm int
	// RemovesByExile is set on a spell whose removal of its target
	// permanent exiles it (#6789): Deadly Rollick, Swords to Plowshares.
	// Indestructible and regeneration do not answer it, so a reader does
	// not pay for them against it. Since #6850 it is also set on removal
	// that takes its target away without it dying in some other way, for
	// the same two reasons (no death triggers, no indestructible save):
	// Chaos Warp's shuffle into a library, and Vraska, Betrayal's Sting's
	// −2 row turning a creature into a Treasure. Declared on the card, or
	// on an activated row's purpose.
	RemovesByExile bool
	// DestroysTarget is set on a loyalty ability that destroys its single
	// target permanent (#6715): Ob Nixilis Reignited's −3. A loyalty row
	// declares no Answers (ADR 0142), so this is how a reader pricing the
	// walker's cast knows what it could remove on landing. One that exiles
	// declares RemovesByExile, one that deals damage its target's Damage.
	// Since #9574 any other activated row that destroys its targets declares
	// it beside AnswerRemove (Seal of Doom), as one that exiles them declares
	// RemovesByExile (Soul Snare): `remove` alone also covers damage, a
	// bounce, a tap and a removal from combat. Not one that only may ("unless
	// its controller pays") or that waits for end of combat.
	// Declared on an activated row only.
	DestroysTarget bool
	// StunsTarget is set on an activated row whose whole effect taps its
	// single target and puts that many stun counters on it (#7620): Kaito,
	// Bane of Nightmares' −2, 2. The target misses that many untaps and is
	// not removed. A row that stuns X times, or does more, declares none.
	StunsTarget int
	// Steals is set on an instant or sorcery that gives its controller
	// control of its target permanent for good (#7022): Entrancing Melody,
	// Blatant Thievery. The permanent leaves the game with its owner
	// (CR 800.4a). Register sets it on an Aura that takes control of what
	// it enchants. A steal until end of turn declares TargetPurpose.Threatens
	// instead. Declared on the card, or on a self_dies triggered row whose
	// death takes a creature for good (#7810, Keiga, the Tide Star).
	Steals bool
	// ExilesHost is set on an activated row of an Aura that exiles the
	// creature it enchants without targeting it (#7081): Redemption Arc's
	// "{1}{W}: Exile enchanted creature." What it is worth is that
	// creature. Declared on an activated row only.
	ExilesHost bool
	// FreeCastTop is set on a row that looks at the top cards of the
	// library, one for each permanent its controller controls of the
	// subtype it names, and lets them cast one of them free, at a mana
	// value of FreeCastMaxManaValue or less (#7041): Perception Bobblehead
	// is "Bobblehead" and 3.
	FreeCastTop          string
	FreeCastMaxManaValue int
	// FreeCastTopCount is set instead of FreeCastTop on a row that looks at
	// a fixed number of the library's top cards and lets its controller
	// cast one of them free (#7941): Aetherworks Marvel's 6. With it,
	// FreeCastMaxManaValue is the cap or 0 for none (Marvel has none).
	FreeCastTopCount int
	// FreeCastFromHandMaxMV is the greatest mana value of the one spell
	// its controller may cast free from their hand as it resolves
	// (#7974): Rishkar's Expertise 5, Yahenni's Expertise 3. Only a
	// printed cap on "a spell" with no other condition is declared.
	// Declared on the card only.
	FreeCastFromHandMaxMV int
	// FreeWithCommander is set on a spell its controller may cast without
	// paying its mana cost while they control a commander (#7974):
	// Flawless Maneuver, Fierce Guardianship. The offer itself is on the
	// wire only while the condition holds, so this says it before then.
	// Declared on the card only.
	FreeWithCommander bool
	// DrawStepDraws is how many additional cards a triggered row has each
	// player draw at the beginning of their own draw step (#7974):
	// Howling Mine 1, Font of Mythos 2. Not declared for a draw the
	// player may decline or one only some players get. Refused off a
	// triggered row.
	DrawStepDraws int
	// RevealsTopDrains is set on a triggered row that reveals the top card
	// of its controller's library, puts it into their hand, and makes each
	// opponent lose life equal to its mana value (#7953): Yuriko, the
	// Tiger's Shadow. The bot reads it when it chooses what to leave on
	// top of its own library.
	RevealsTopDrains bool
	// FreePlayExiled is set on an activated row (or its mode) that lets
	// its controller play one exiled card free (#6665). It says which:
	// FreePlayFromSource for the cards exiled with the row's own source
	// (Lobelia, Defender of Bag End), else the counter on an opponent's
	// exiled card (Dauthi Voidwalker's "void").
	FreePlayExiled string
	// PutsCreatureFromHandOrTop is set on an activated row that puts a
	// creature card from its controller's hand or the top of their library
	// onto the battlefield (#6665): Eladamri, Korvecdal.
	PutsCreatureFromHandOrTop bool
	// SurviveNeedsGift is set on a spell whose `survive` answer holds only
	// when its gift was promised (#6789): Dawn's Truce's "if the gift was
	// promised, permanents you control also gain indestructible". A
	// reader prices the survive only on a cast that promises the gift.
	// Declared on the card only.
	SurviveNeedsGift bool
	// SurviveBlinksSelf is set on an activated row whose `survive` answer
	// exiles its own source and returns it to the battlefield at once
	// (#8241): Aethergeode Miner's "Pay {E}{E}: Exile this creature, then
	// return it to the battlefield under its owner's control". It comes
	// back as a new object (CR 400.7), so an item that targets the
	// creature no longer finds it, but the creature is back before an
	// untargeted sweep resolves and dies to it. A reader prices the
	// survive against a targeted item only. Declared on the row only.
	SurviveBlinksSelf bool
	// SurvivePhasesOut is set on a spell whose `survive` answer phases its
	// controller's permanents out (#8453): Teferi's Protection's "all
	// permanents you control phase out". A phased-out permanent is treated
	// as though it doesn't exist (CR 702.26b), so a sweep that exiles,
	// bounces or gives −N/−N misses it, where indestructible, the other
	// `survive` a shield beside `protect` declares (Heroic Intervention),
	// answers a destroy alone. Declared on the card only.
	SurvivePhasesOut bool
	// RemovesByBounce is set on a spell whose removal of its target
	// permanent returns it to its owner's hand (#7088): Into the Roil,
	// Repulse. Indestructible does not answer it either (CR 702.12b
	// names only destroy and lethal damage), but the card is not lost,
	// so it is kept apart from RemovesByExile: a reader that sacrifices
	// its own target in response to an exile must not do so against a
	// bounce. Declared on the statement that prints the return: the
	// card's spell, a modal spell's bounce mode (Cryptic Command's
	// "Return target permanent", #7088), or the activated or triggered
	// row (Jace, the Mind Sculptor's −1, Man-o'-War, #9477). It says how a
	// pick leaves and nothing about how much the statement is worth.
	// TestBouncesDeclareRemovesByBounce (cards/coverage) holds the
	// catalog to it.
	RemovesByBounce bool
	// ExilesUntilLeaves is set on a triggered or activated row that exiles
	// its targets "until this <permanent> leaves the battlefield" (#9449):
	// Banisher Priest, Grasp of Fate. Once its source has left, the row
	// exiles nothing, so removing the source in response saves its
	// targets. Not for a card printed with two triggers, whose exile
	// happens anyway (Oblivion Ring), nor for an "until" about another
	// object (Calix, Destiny's Hand). It says nothing about how much the
	// row is worth. TestUntilExilesDeclareIt (cards/coverage) holds the
	// catalog to it.
	ExilesUntilLeaves bool
	// Discards is how many cards its controller discards on
	// resolution: a loot's 1, Faithless Looting's 2. A discard that is
	// a COST is not here; it is the additional cost's own field.
	Discards int
	// DrawsIfDiscards is set when Draws happen only if its controller
	// discards the Discards, which it may decline (#8026): Thrilling
	// Discovery's "you may discard two cards. If you do, draw three
	// cards" is Draws 3, Discards 2 and DrawsIfDiscards. With fewer
	// cards than that in hand nothing is discarded and nothing is drawn.
	// Declared on the card only.
	DrawsIfDiscards bool
	// DiscardsHand is set on a spell whose controller always discards
	// their whole hand as it resolves (#7634): Windfall, Wheel of
	// Fortune, Dangerous Wager. Discards is then zero, since no printed
	// number would be true. A hand that is only sometimes discarded (a
	// "may", a vote, a flashback) or shuffled away is not declared, nor
	// is a spell that pays for the size of the hand it discards
	// (Fateful Showdown, Awaken the Erstwhile): a reader casts the rest
	// of the hand first. Declared on the card or a spell's mode only.
	DiscardsHand bool
	// EachPlayerLosesHand is set on a spell whose resolution always takes
	// every player's whole hand away, its controller's among them, by a
	// shuffle into the library or a discard, before anyone draws again
	// (#10247): Timetwister, Memory, Windfall, Wheel of Fortune. A card
	// held in any hand with it on the stack is not in that hand once it
	// resolves, so a reader does not hold an instant through it. A "may",
	// a vote, a hand only one player loses, or a count of what was
	// discarded that the controller pays for is not declared. Declared on
	// the card or a spell's mode only.
	EachPlayerLosesHand bool
	// Lands is how many land cards it puts onto the battlefield under
	// its controller's control: Rampant Growth 1, Harrow 2. A land put
	// into the hand (Cultivate's second) is a Tutor, not a Land.
	Lands int
	// LandsUntapped is how many of those Lands enter UNTAPPED, so their
	// mana can be spent the turn the spell resolves (ADR 0136 §2, owner
	// answer 4): Harrow 2, Nature's Lore 1, Three Visits 1; Rampant
	// Growth's "onto the battlefield tapped" is 0. Never more than
	// Lands; effects.Register refuses one that is. A land's OWN
	// enters-tapped replacement is not counted against it: the printed
	// spell puts the land onto the battlefield untapped, and a tapland
	// it fetches still enters tapped, which the reader cannot know
	// before the search.
	LandsUntapped int
	// LandsUntappedAtLands is the land count at which the Lands that
	// enter tapped are untapped after all: Fabled Passage's "then if you
	// control four or more lands, untap that land" is 4, with the found
	// land counted and the sacrificed Passage not (#8482). Zero when no
	// such clause; the reader compares it with the board.
	LandsUntappedAtLands int
	// RefundsLands is the N of "untap up to N lands", the free-spell
	// cycle's clause (#6767): Frantic Search 3, Snap 2, or a permanent's
	// enters trigger, Peregrine Drake 5. The turn plan counts the lands'
	// mana back once it resolves; nothing prices it.
	RefundsLands int
	// LandsFromHand says those Lands are put from its controller's own
	// hand ("you may put a land card from your hand onto the
	// battlefield", #7081): Growth Spiral. It is worth nothing to a hand
	// with no land to spare. Refused without Lands.
	LandsFromHand bool
	// Tutors is how many cards it searches out to its controller's
	// hand or to the top of their library: Demonic Tutor 1, Vampiric
	// Tutor 1, Cultivate's land to hand 1.
	Tutors int
	// TutorsOntoBattlefield is how many of those Tutors it puts onto
	// the battlefield rather than into the hand (#6665): Kuldotha
	// Forgemaster's "Search your library for an artifact card, put it
	// onto the battlefield" 1. Never more than Tutors.
	TutorsOntoBattlefield int
	// TutorsLandToHand is how many of those Tutors can find nothing but
	// a land card, which goes to its controller's hand as this resolves
	// (#7632): Sylvan Scrying 1, Cultivate's second land 1, a landcycling
	// row 1. Zero for a search that can also find another kind of card
	// ("a creature or land card"), that puts the land on top of the
	// library or onto the battlefield, or that the cast itself may not
	// make (Elfhame Sanctuary's upkeep). With TutorsOntoBattlefield,
	// never more than Tutors.
	TutorsLandToHand int
	// TutorsAnyCard is how many of those Tutors can find any card ("Search
	// your library for a card"), into the hand or onto the top of the
	// library (#8588): Demonic Tutor 1, Vampiric Tutor 1. Zero for a search
	// with a card type or a quality in it (Mystical Tutor's "instant or
	// sorcery", Worldly Tutor's creature), for one whose card goes
	// elsewhere (Beseech the Mirror's exile), and for one that may not
	// happen (Rhystic Tutor) or may lose the card (Gamble). With
	// TutorsOntoBattlefield and TutorsLandToHand, never more than Tutors.
	TutorsAnyCard int
	// RevealsLandsToHand is how many cards from the top of its
	// controller's library it reveals, putting every land card among them
	// into the hand (#8056): Mulch 4. Not a search: it may find no land,
	// and the lands it finds are not chosen. Zero for a reveal whose
	// lands go elsewhere or that takes another kind of card.
	RevealsLandsToHand int
	// SelfMillTutor is how many cards it searches out into its
	// controller's graveyard: Entomb 1, Buried Alive 3.
	SelfMillTutor int
	// Tokens is how many tokens it creates for its controller: Big
	// Score's 2 Treasures. Tokens it gives to another player (Generous
	// Gift's Elephant) are not counted here; a removal's gift to its
	// target's controller is that entry's TargetPurpose.Returns.
	Tokens int
	// CreatureTokens is how many of Tokens are creature tokens: Dragon
	// Fodder's 2 Goblins, not Big Score's 2 Treasures. A creature
	// entering is what a CreatureEnterPayoff pays on, so the heuristic
	// prices only these by it (#3165). Never more than Tokens.
	CreatureTokens int
	// CreatureTokenPower and CreatureTokenToughness are each creature
	// token's printed power and toughness, when every one of them is the
	// same and the row declares it (#6851: Autarch Mammoth's 3/3
	// Elephant). Zero when undeclared; the bot then prices a token at its
	// flat token weight. Not an amount.
	CreatureTokenPower     int
	CreatureTokenToughness int
	// CreatureTokenKeywords is each such token's keyword abilities, comma
	// separated and lowercase ("flying"), when the row declares its body
	// (#7011: Migratory Route's Birds). Not an amount.
	CreatureTokenKeywords string
	// CreatureTokenSizeX makes the row's one creature token X/X, X the
	// X its activation was announced with (#8705): Shark Typhoon's
	// cycled "create an X/X blue Shark creature token with flying".
	// Tokens, CreatureTokens and the token's size stay 0, since at X=0
	// the 0/0 Shark is no token at all; CreatureTokenKeywords may give
	// its keywords. Allowed only on a CycledPayoff row.
	CreatureTokenSizeX bool
	// CycledPayoff is set on a cycling row (effects.Cycling) whose card
	// has a "when you cycle this card" trigger on itself (CR 702.29c,
	// #8705): beside the cycling's own Draws, the row declares what that
	// trigger does, which every activation of the row sets off. Shark
	// Typhoon's X/X Shark, Decree of Pain's -2/-2 to every creature,
	// Valor's Flagship's X Pilots. The trigger's own row is left as it
	// is; the bot prices the payoff as the cycle's.
	CycledPayoff bool
	// FaceDown is how many face-down 2/2 creatures it puts onto the
	// battlefield under its controller's control (#7916): Mastery of
	// the Unseen's and Scroll of Fate's manifest 1. They are not
	// tokens, so Tokens and CreatureTokens do not count them; a
	// removal's face-down 2/2 for its target's controller is
	// TargetReturn.FaceDown.
	FaceDown int
	// FaceDownFromHand says those FaceDown cards are cards its controller
	// picks from their own hand (#7916): Scroll of Fate. Each costs the
	// hand a card, and one with fewer cards puts down fewer. It is no
	// discard, so Discards does not count them. Refused without FaceDown.
	FaceDownFromHand bool
	// TokensPerControlled makes the creature tokens an amount counted at
	// resolution: the lowercase creature subtype whose count under its
	// controller's control is how many it creates ("goblin" on Krenko,
	// Mob Boss: X Goblins, X the Goblins you control). Tokens stays 0,
	// since no printed number would be true; the reader counts from the
	// view (#3165). Refused off a triggered or activated row.
	TokensPerControlled string
	// TokensCounted makes the creature tokens an amount its source's own
	// state counts (#6917, #6665): "source_plus_one_counters" (Hangarback
	// Walker's Thopter for each +1/+1 counter on it), "source_counters"
	// (Twitching Doll's Spider for each counter of any kind) or
	// "source_power" (Elenda, the Dusk Rose's Vampire for each point of
	// her power). Each token is CreatureTokenPower/CreatureTokenToughness,
	// which it requires; Tokens and CreatureTokens stay 0, since no
	// printed number would be true. Allowed on a triggered row that fires
	// on its source's death (self_dies), its attack (self_attacks) or its
	// controller's upkeep (your_upkeep: Mycoloth, #7618), and on an
	// activated row of its controller's own. The count "x", the X its
	// spell was cast with, is allowed only on the card itself (#8015);
	// "lands_you_control" on an activated row or on the card itself, a
	// permanent's enters effect (Avenger of Zendikar's Plants, #8079).
	TokensCounted TokenCount
	// Energy is how many energy counters it gives its controller ("you
	// get {E}{E}" is 2; ADR 0129 §7). An amount counted at resolution
	// ("you get {E} for each creature you control") is not declared.
	Energy int
	// BecomesMonarch is set on a row that makes its controller the
	// monarch (CR 725): "When this enters, you become the monarch" on the
	// Courts, Regal Behemoth and Palace Jailer (#8104). The monarch draws
	// a card at the beginning of their end step until combat damage takes
	// the crown. effects.WhenThisEntersYouBecomeTheMonarch declares it.
	BecomesMonarch bool
	// CantLoseAtLife is set on a spell whose fateful hour stops its
	// controller losing the game this turn: N when "if you have N or less
	// life, you can't lose life this turn, you can't lose the game this
	// turn, and your opponents can't win the game this turn" (Courageous
	// Resolve 5, #8286). The condition is read on resolution, so above N
	// the clause does nothing. Declared on the card only; the engine never
	// reads it. The bot casts the spell at N or less life while an
	// opponent can still make it lose life this turn.
	CantLoseAtLife int
	// TakesInitiative is set on a row that makes its controller take the
	// initiative (CR 726): "When this enters, you take the initiative" on
	// Undermountain Adventurer, Seasoned Dungeoneer and the rest
	// (#8332). Taking it ventures into Undercity, even for a player who
	// already has it (CR 726.5), and its holder ventures again at each of
	// their upkeeps until combat damage takes it.
	// effects.WhenThisEntersYouTakeTheInitiative declares it.
	TakesInitiative bool
	// Sweep marks a board wipe and says which permanents it removes
	// (ADR 0126 §4). The zero Sweep is "not a wipe".
	Sweep Sweep
	// PickedRemoval marks a spell that removes ONE permanent of a class
	// that nobody targets: it is chosen as the spell resolves, by a vote
	// or by its controller (#6921). Council's Judgment exiles the
	// nonland permanent its caster doesn't control with the most votes.
	// The zero value is "none". Declared on the card only.
	PickedRemoval PickedRemoval
	// DeathPayoff is set on a TRIGGERED row that pays out whenever a
	// creature its controller controls dies: Blood Artist, Zulaport
	// Cutthroat (ADR 0126 §7). Refused on every other slot.
	DeathPayoff bool
	// DeathPayoffAnyCreature: a DeathPayoff row that also fires when a
	// creature another player controls dies, "whenever [this or]
	// another creature dies" (#6595): Blood Artist, Falkenrath Noble.
	// Its amounts are still what one death does. Refused without
	// DeathPayoff.
	DeathPayoffAnyCreature bool
	// DeathPayoffOthersOnly: a DeathPayoff row that does not fire on
	// its own source's death, "whenever another creature dies" (#6918):
	// Syr Konrad, the Grim, Pitiless Plunderer. Refused without
	// DeathPayoff.
	DeathPayoffOthersOnly bool
	// DeathPayoffCreatureCards: a DeathPayoff row that also fires when a
	// creature card is put into a graveyard from anywhere other than the
	// battlefield (#7566): Syr Konrad, the Grim. A search that puts a
	// creature card into its controller's graveyard (Entomb) pays it.
	// Refused without DeathPayoff.
	DeathPayoffCreatureCards bool
	// DeathPayoffTokensOnly: a DeathPayoff row that only a token's
	// death or leaving pays (#9480): Nadier's Nightblade's "whenever a
	// token you control leaves the battlefield", Mirkwood Bats'
	// "whenever you create or sacrifice a token". A nontoken creature's
	// death does not fire it. Refused without DeathPayoff.
	DeathPayoffTokensOnly bool
	// TokenDeathLoseLifeEachOpponent is the life each opponent loses on
	// one firing of a DeathPayoff row that only a token pays (#10411):
	// Nadier's Nightblade's "whenever a token you control leaves the
	// battlefield, each opponent loses 1 life", Mirkwood Bats' "whenever
	// you create or sacrifice a token". It is not LoseLifeEachOpponent,
	// which a reader counts for every creature's death: a nontoken's
	// death pays such a row nothing. Refused without DeathPayoff.
	TokenDeathLoseLifeEachOpponent int
	// GraveyardLeavePayoff is set on a TRIGGERED row that hurts each
	// opponent whenever cards leave its controller's graveyard (#6767):
	// Syr Konrad, the Grim's "or a creature card leaves your graveyard",
	// Soul Enervation. A Syr Konrad row declares it beside DeathPayoff,
	// each naming what its own event does. A row that works only at some
	// level or on some turn doesn't declare it. Refused off a triggered row.
	GraveyardLeavePayoff *GraveyardLeavePayoff
	// ExilesTargetGraveyard is set on a triggered row or an activated row
	// of its controller's own that exiles the whole graveyard of the
	// player it targets (#6767): Bojuka Bog, Tormod's Crypt. Refused
	// elsewhere, and on a row with no target.
	ExilesTargetGraveyard bool
	// ReturnsGraveyardCreatures: the spell then puts every creature card
	// each player exiled from their graveyard onto the battlefield under
	// its owner's control (#6923: Living Death). It sits beside a Sweep
	// that sacrifices every creature, which says what leaves. Refused
	// off the card, or without that Sweep.
	ReturnsGraveyardCreatures bool
	// ReturnsOwnGraveyard: the spell returns every card of this class
	// from its controller's graveyard to the battlefield (#7709: Redress
	// Fate's artifacts and enchantments), so it does nothing when that
	// graveyard holds none. On the card only.
	ReturnsOwnGraveyard SweepMatch

	// ReturnedPower, ReturnedToughness and ReturnedKeywords say what
	// each creature card ReturnsOwnGraveyard returns is as it enters
	// (#8012: Storm of Souls' "Each of them is a 1/1 Spirit with flying
	// in addition to its other types": 1, 1, "flying"), its own
	// abilities kept. Zero when it enters as printed. ReturnedKeywords
	// is lowercase and comma separated. Refused without
	// ReturnsOwnGraveyard "creatures", or without ReturnedToughness.
	ReturnedPower     int
	ReturnedToughness int
	ReturnedKeywords  string
	// SurveilsThenReturnsCreature: the spell surveils, then returns a
	// creature card its controller picks from their own graveyard to the
	// battlefield (#7331: Charnel Serenade, Concoct). What the surveil
	// bins is among the cards it can return. Refused off the card.
	SurveilsThenReturnsCreature bool
	// ReturnsTopCreatureForTurn: the spell returns the top creature card
	// of its controller's graveyard (the last one put there, CR 404.2) to
	// the battlefield, the creature gains haste until end of turn, and it
	// is exiled at the beginning of the next end step (#8541: Corpse
	// Dance, Shallow Grave). The card is found as the spell resolves, so
	// with no creature card in that graveyard the spell does nothing.
	// Refused off the card.
	ReturnsTopCreatureForTurn bool
	// DiscardPayoff is set on a TRIGGERED row that pays out whenever
	// its controller discards a card it matches: Mary Read and Anne
	// Bonny's Treasure for an Island, Pirate or Vehicle card, Marauding
	// Mako's +1/+1 counter for any card (ADR 0126's amendment of
	// 2026-10-06). Nil is "not a discard payoff". Refused on every
	// other slot. A pointer so Purpose stays comparable.
	DiscardPayoff *DiscardPayoff
	// SacrificePayoff is set on a TRIGGERED row that asks "you may
	// sacrifice <a permanent>" as it resolves and pays out when one goes
	// ("When you do, ...", "If you do, ...") (#6984): Ziatora's damage
	// equal to the creature's power and three Treasures, Skyfisher
	// Spider's "destroy target nonland permanent", Chitterspitter's acorn
	// counter, Promise of Aclazotz's populate. The heuristic prices each
	// answer to that prompt as the payoff less the permanent given up.
	// It is also set on an ACTIVATED row whose effect asks "you may
	// sacrifice a creature" the same way (#7081: Grist, the Hunger Tide's
	// −2), and the heuristic then prices the activation too, at the best
	// creature to give up. Nil is "not a sacrifice payoff". Refused on
	// every other slot. A pointer so Purpose stays comparable.
	SacrificePayoff *SacrificePayoff
	// OnOpponentDiscard is set on a TRIGGERED row of a card that pays
	// out when an opponent's spell or ability makes its controller
	// discard THAT card ("if a spell or ability an opponent controls
	// causes you to discard this card, create four Gnome tokens"), in
	// DiscardPayoff's units and per printed amount (ADR 0153 §5). The
	// heuristic prices that discard of the card in hand that much
	// cheaper, and only when an opponent caused it. Any is set, because
	// the card is the discarded card. A row that sits on the battlefield
	// never pays out for other discards by it, which is why this is not
	// DiscardPayoff. Nil is "declares nothing". Refused on every other
	// slot. A pointer so Purpose stays comparable.
	OnOpponentDiscard *DiscardPayoff
	// LandfallPayoff is set on a TRIGGERED row that pays out whenever a
	// land enters under its controller's control ("Landfall — Whenever a
	// land you control enters"), and says what it pays for EACH land:
	// Tatyova's card and life, Lotus Cobra's mana, Tireless Tracker's
	// Clue (#3072). Nil is "not a landfall payoff". Refused on every
	// other slot. A pointer so Purpose stays comparable.
	LandfallPayoff *LandfallPayoff
	// CreatureEnterPayoff is set on a TRIGGERED row that pays out
	// whenever a creature enters under its controller's control
	// (Purphoros, God of the Forge's 2 damage; Impact Tremors' 1), and
	// says what it pays for EACH creature (#3165). Nil is "not a
	// creature-enter payoff". Refused on every other slot. A pointer so
	// Purpose stays comparable.
	CreatureEnterPayoff *CreatureEnterPayoff
	// LifeGainPayoff is set on a TRIGGERED row that pays out whenever
	// its controller gains life ("whenever you gain life": Heliod,
	// Sun-Crowned's +1/+1 counter, Ajani's Pridemate's), and says what
	// it pays for EACH life-gain event, not each point of life
	// (CR 119.9; two lifelink sources dealing damage at once are two
	// events, CR 702.15e) (#4979). Nil is "not a lifegain payoff".
	// Refused on every other slot, and one that itself gains life.
	// A pointer so Purpose stays comparable.
	LifeGainPayoff *LifeGainPayoff
	// TargetPunish is set on a TRIGGERED row that takes life from a player
	// when a permanent becomes the target of a spell or ability
	// (Bonecrusher Giant, Thunderbreak Regent, #9045), and says who loses
	// what, and which targetings fire it. It is its own trigger event, so
	// it stands beside Fires on a row that also fires on another one
	// (Giggling Skitterspike's attack). Nil is "targeting costs nobody
	// life". Ward is not one: its cost is read off the row's label.
	// Refused on every other slot. A pointer so Purpose stays comparable.
	TargetPunish *TargetPunish
	// CountersManaValue is set on a TRIGGERED row that counters each spell
	// cast, by any player, whose mana value is a number read off the source
	// (#9047): Chalice of the Void, "source_charge_counters". Refused on
	// every other slot and on a row that counters no spell.
	CountersManaValue SpellCountedMV
	// CastPayoff is set on a TRIGGERED row that pays out whenever its
	// controller casts a spell of a kind ("whenever you cast a
	// noncreature spell": Kessig Flamebreather's and Firebrand Archer's
	// 1 damage to each opponent, Guttersnipe's 2 for an instant or
	// sorcery), and says what it pays for EACH such cast (#6610). Nil
	// is "not a cast payoff". Refused on every other slot, and one that
	// pays nothing. A pointer so Purpose stays comparable.
	CastPayoff *CastPayoff
	// Fires is how often a TRIGGERED row fires, on a row whose other
	// amounts say what ONE firing does (#6595): Thopter Spy Network's
	// upkeep Thopter is {Fires: your_upkeep, Tokens: 1, CreatureTokens:
	// 1}, Smothering Tithe's Treasure {Fires: opponent_draw, Tokens: 1}.
	// The heuristic prices the permanent's cast as what one firing does
	// times the firings it expects over its next turns, as it prices a
	// landfall payoff by the lands it expects to put down. Empty is "not
	// declared". Refused off a triggered row, beside a payoff that
	// already says when it pays (DeathPayoff, DiscardPayoff,
	// LandfallPayoff, CreatureEnterPayoff, LifeGainPayoff), and on a row
	// that declares nothing one firing does.
	Fires TriggerFrequency
	// AttackersAtLeast is the creatures a player must attack with to
	// fire a FiresPlayerAttacks row (#6922): Aurelia, the Law Above's 3
	// and 5. Refused off such a row, and such a row needs it.
	AttackersAtLeast int
	// AttackerMinPower is the power at least one attacking creature must
	// have to fire a FiresYouAttack or FiresYouAttackPlayer row (#7638):
	// Bitter Work's and Jolene, Plundering Pugilist's 4. On a
	// FiresYouAttackPlayer row it is asked of the creatures attacking
	// that player. Refused on any other row.
	AttackerMinPower int
	// FiresIf is the printed condition a firing also needs (#8338): Zombie
	// Ogre's "if a creature died this turn" at your end step, Intrepid
	// Outlander's pack tactics as it attacks. A row without it whose text
	// has a condition would be read as paying every time. Refused without
	// Fires, and beside anything but Ventures: only that reader counts it.
	FiresIf TriggerCondition
	// PerOpponent: one firing does its amounts once for each opponent
	// of its controller (#6659): Adeline, Resplendent Cathar's attack
	// trigger is {Fires: you_attack, Tokens: 1, CreatureTokens: 1,
	// PerOpponent: true}, a Human for each opponent. Refused without
	// Fires.
	PerOpponent bool
	// OncePerTurn: the row fires at most once each turn, on the first
	// event of the turn (#7080): Gourmand's Talent's "Whenever you gain
	// life for the first time each turn". Refused without Fires.
	OncePerTurn bool
	// EnteringCounters is the +1/+1 counters a creature_enters row puts
	// on the creature whose entering fired it (#6595): Tribute to the
	// World Tree 2. Refused unless Fires is creature_enters.
	EnteringCounters int
	// EnteringDamage is the damage a creature_enters row's source deals
	// to the creature whose entering fired it (#7183): Marauding Raptor
	// 2. A creature token of that toughness or less dies on entry.
	// Refused unless Fires is creature_enters.
	EnteringDamage int
	// EntryPowerDamage is a trigger on a creature its controller controls
	// entering that deals that creature's power in damage to any target
	// (#7381): Terror of the Peaks, Warstorm Surge, Pyrogoyf. It names
	// which creatures fire it. Refused off a triggered row.
	EntryPowerDamage *EntryPowerDamage
	// CopiesCreature is a self_attacks trigger that creates a token copy of
	// another creature its controller controls (#7381): Satya, Aetherflux
	// Genius. It names which creatures it can copy. A trigger that copies
	// only an attacking creature (Flamerush Rider) does not declare it.
	// Refused unless Fires is self_attacks.
	CopiesCreature *CopiesCreature
	// DrawsAtPower splits a creature_enters row into two branches by the
	// entering creature's power (#6595): its Draws are drawn for a
	// creature with at least this power, and its EnteringCounters are
	// put on any other. Tribute to the World Tree 3 ("draw a card if its
	// power is 3 or greater. Otherwise, put two +1/+1 counters on it").
	// Refused unless Fires is creature_enters and both Draws and
	// EnteringCounters are declared.
	DrawsAtPower int
	// UnlocksAtPower: a triggered row that puts a +1/+1 counter on its
	// target and then checks whether its controller controls a creature
	// with at least this power (#7380): Fight Rigging 7, whose check
	// lets its controller play the hidden card free. A reader picks the
	// creature the counter takes to that power. Not an amount.
	UnlocksAtPower int
	// LoseLifeThatMuch: on a life_gain row, the opponent it targets
	// loses as much life as its controller gained (#6595): Sanguine
	// Bond. No printed number would be true. Refused unless Fires is
	// life_gain.
	LoseLifeThatMuch bool
	// DrawerLosesLife: on an opponent_draw row, the opponent whose draw
	// fired it loses this much life (#6626): Sheoldred, the Apocalypse 2.
	// Refused unless Fires is opponent_draw.
	DrawerLosesLife int
	// GainLifeThatMuch: on an opponent_loses_life row, its controller
	// gains as much life as the opponent lost (#8011): Exquisite Blood,
	// Bloodthirsty Conqueror. Beside a life_gain row's LoseLifeThatMuch
	// on the same seat it is the two-card loop that drains every
	// opponent. No printed number would be true. Refused unless Fires is
	// opponent_loses_life.
	GainLifeThatMuch bool
	// DrawerAnyPlayer: an opponent_draw row that fires on every player's
	// draw, its controller's too, and takes the DrawerLosesLife from
	// whoever drew (#6610): Spiteful Visions. Refused without
	// DrawerLosesLife.
	DrawerAnyPlayer bool
	// EntererLosesLife: on an opponent_creature_enters row, the opponent
	// whose creature entered loses this much life, or is dealt this much
	// damage (#9415): Blood Seeker 1. A "you may have that player lose" is
	// declared too, since its controller takes it when it matters. Refused
	// unless Fires is opponent_creature_enters. Not an amount for its
	// controller, so a reader's proxy price stands.
	EntererLosesLife int
	// EntererAnyPlayer: an opponent_creature_enters row that fires on every
	// other creature, its controller's too, and takes the EntererLosesLife
	// from whoever controls it (#9415): Poisonbelly Ogre. Refused without
	// EntererLosesLife.
	EntererAnyPlayer bool
	// CasterLosesLife: on an opponent_cast row, the opponent whose cast
	// fired it loses this much life, or is dealt this much damage
	// (#10362): Kambal, Consul of Allocation 2, Cindervines 1. Refused
	// unless Fires is opponent_cast. Not an amount for its controller, so
	// a reader's proxy price stands.
	CasterLosesLife int
	// CasterHitAtPower: on an opponent_cast row, its source deals the
	// opponent whose cast fired it damage equal to its power (#10362):
	// Gleeful Arsonist. No printed number would be true, so a reader takes
	// the source's power. Refused unless Fires is opponent_cast.
	CasterHitAtPower bool
	// ActivatorLosesLife: on an opponent_activates row, the player who
	// activated a non-mana ability is dealt this much damage, or loses this
	// much life (#10397): Harsh Mentor 2, Immolation Shaman 1. Refused
	// unless Fires is opponent_activates. Not an amount for its controller,
	// so a reader's proxy price stands.
	ActivatorLosesLife int
	// ActivatorSourceTypes: the card types, lower case and comma-separated,
	// of the permanent whose ability fires that row ("artifact,creature,land"
	// for Harsh Mentor). Empty: an ability of anything (Flamescroll
	// Celebrant). Refused without ActivatorLosesLife.
	ActivatorSourceTypes string
	// ActivatorAnyPlayer: that row fires on every player's activation, its
	// controller's too (#10397): Burning-Tree Shaman. Refused without
	// ActivatorLosesLife.
	ActivatorAnyPlayer bool
	// ReflectsDamageOf: a triggered row that has each creature of this
	// subtype its controller controls deal the damage it is dealt to any
	// target, except one of that subtype (#6610): Wrathful Raptors
	// "Dinosaur". Every such creature, whatever it is dealt damage by;
	// a row for its own source alone declares nothing here. Lowercase.
	// Refused off a triggered row.
	ReflectsDamageOf string
	// SparesDrawStepDraw: on an opponent_draw row, the first card each
	// opponent draws in each of their own draw steps does not fire it
	// (#7747): Orcish Bowmasters. A reader that asks whether the row
	// fires on a player's draw-step draw reads it. Refused unless Fires
	// is opponent_draw.
	SparesDrawStepDraw bool
	// PlayerSacrifices is the kind of permanent the player whose upkeep
	// fired the row sacrifices, one of their choice (#7617): "creature"
	// (SacrificesCreature) for Sheoldred, Whispering One's "that player
	// sacrifices a creature". Refused unless Fires is opponent_upkeep or
	// each_upkeep, and for a narrower class ("a non-Elf creature").
	PlayerSacrifices string
	// EachPlayerSacrificesX is the kind of permanent of which each player,
	// its controller among them, sacrifices the X its source was cast for,
	// each of their own choice (#8951): "creature" (SacrificesCreature) for
	// Gluttonous Hellkite's "when you cast this spell, each player
	// sacrifices X creatures". The source is still on the stack, so it is
	// never among them. Declared on a triggered row with AnswerRemove.
	EachPlayerSacrificesX string
	// CountersPerSacrificed is how many +1/+1 counters the row's source
	// enters with for each permanent EachPlayerSacrificesX takes, whoever
	// sacrificed it (#8951): Gluttonous Hellkite 2. Refused without it.
	CountersPerSacrificed int
	// SacrificedWithout is set on a "when you control no <permanents>,
	// sacrifice this" state trigger (#7617): the words the type line of
	// one other permanent its controller controls must hold to keep the
	// source, space separated and lowercase: "artifact" (Covetous Dragon),
	// "island" (Dandân), "snow land" (Ronom Serpent). It is no frequency
	// and needs no Fires. Refused off a triggered row.
	SacrificedWithout string
	// OwnReturnDraws is what an optional return of its controller's own
	// pays (#7952): one firing lets its controller return one nonland
	// permanent they own to their hand, and they draw this many cards only
	// if they do. Phenomenon Investigators' Doubt 1. Never in Draws, which
	// a reader counts as drawn for nothing. Refused off a triggered row and
	// without Fires.
	OwnReturnDraws int
	// SacrificerPoison: on an opponent_sacrifice row, the opponent whose
	// sacrifice fired it gets this many poison counters (#7023): Bloodroot
	// Apothecary 2. Refused unless Fires is opponent_sacrifice.
	SacrificerPoison int
	// SacrificedNoncreatureToken: an opponent_sacrifice row fires only
	// for a noncreature token (#7023: Bloodroot Apothecary's "an opponent
	// sacrifices a noncreature token"). False is any permanent. Refused
	// unless Fires is opponent_sacrifice.
	SacrificedNoncreatureToken bool
	// CastSpells narrows a you_cast row to the spells it fires on
	// (#7080): CastPayoffInstantOrSorcery (Stormchaser's Talent 3,
	// Sorcerer Class 3), CastPayoffNoncreature, CastSpellsLegendary (Bard
	// Class 3), CastSpellsArtifact (Vedalken Archmage), CastSpellsCreature
	// (Beast Whisperer), CastSpellsEnchantment (Argothian Enchantress),
	// CastSpellsHistoric (Jhoira, Weatherlight Captain), or "" for any
	// spell (Leader's Talent 3). Refused unless Fires is you_cast. CastSpellsTreasurePaid
	// (Alchemist's Talent 3) is any spell that mana from a Treasure was
	// spent to cast. CastSpellsColorlessCreature (#7331) is Ugin's Mastery's.
	// On an opponent_cast row that declares CasterLosesLife or
	// CasterHitAtPower (#10362) it narrows the opponent's spells it fires
	// on, CastPayoffNoncreature (Gleeful Arsonist) or CastSpellsCreature
	// (Aether Sting) only.
	CastSpells string
	// FiresSubtype narrows a you_cast row to spells of a subtype, a
	// creature type or Kor Spiritdancer's Aura, and a creature_attacks row
	// to attacking creatures of it (#8385): Deeproot Waters' "whenever you
	// cast a Merfolk spell" is "Merfolk", Sanctum Seeker's "whenever a
	// Vampire you control attacks" is "Vampire". On a DeathPayoff row it is
	// the creatures whose death fires it (#9281): Rampage of the Valkyries
	// "Angel". On a you_attack_player row, the attackers that fire it
	// (#10396): Demonic Covenant's "Demon". Refused on any other row but
	// your_card_binned (#8698).
	FiresSubtype string
	// Manifests is the cards one firing manifests from the top of its
	// controller's library (#7331, CR 701.40a): Ugin's Mastery 1. Each is
	// a face-down 2/2 creature and no token, so Tokens and CreatureTokens
	// don't count it. Refused without Fires.
	Manifests int
	// DamageEachOpponentCastMV: on a you_cast row, one firing deals each
	// opponent damage equal to the mana value of the spell whose cast
	// fired it (#7080): Alchemist's Talent 3. No printed number would be
	// true, so a reader takes the spell's. Refused on any other row.
	DamageEachOpponentCastMV bool
	// TargetCounters is the +1/+1 counters one firing puts on one target
	// creature its controller controls (#7080): Wizard Class 3, Ranger
	// Class 2. Refused below 0 and without Fires.
	TargetCounters int
	// GraveyardReturn is the cards a becomes_level row returns from its
	// controller's own graveyard as it resolves (#7080): Cleric Class 3's
	// creature to the battlefield, Does Machines 2's two artifacts to the
	// hand. Also on a self_leaves row (Reveillark, #7737) and a self_dies
	// one (Undead Butler's "return target creature card from your
	// graveyard to your hand", #7615), the dying card itself left out.
	// Refused on any other row. A pointer so Purpose stays comparable.
	GraveyardReturn *GraveyardReturn
	// CopiesToken: a becomes_level row makes a token that is a copy of a
	// token its controller controls (#7080): Caretaker's Talent 2. Refused
	// on any other row.
	CopiesToken bool
	// TreasureExtraMana is the additional mana each Treasure its
	// controller controls makes (#7080): Alchemist's Talent 2's "add two
	// mana of any one color" is 1. Declared only as what a Class's level
	// turns on (ActivatedAbility.LevelStatic).
	TreasureExtraMana int

	// The fields below were added for exert (ADR 0130 §9 and its
	// amendment of 2026-10-07). The heuristic reads them on a row the
	// catalog stamps as an exert row (TriggeredAbility.Exert); they are
	// printed amounts like the rest, and true wherever they are declared.

	// Pump is what the row gives its own source until end of turn:
	// "this creature gets +2/+0 and gains trample until end of turn".
	// Nil is "no pump". Refused off a triggered or activated row, except
	// as the inner purpose of FaceUp (a turn-face-up trigger's pump:
	// Unstable Hulk, #3776). A pointer so Purpose stays comparable.
	Pump *Pump
	// AttackerPump is what a host_attacks trigger gives the equipped
	// creature that attacked, until end of turn (#10293, ADR 0126's
	// amendment of 2026-12-30): an Equipment's "whenever equipped creature
	// attacks, it gets +N/+N". Pump is what a row gives its own source;
	// this is the attacker. Nil is "no pump". Only on a triggered row whose
	// Fires is host_attacks. A pointer so Purpose stays comparable.
	AttackerPump *Pump
	// AttackerPumpPerEnergy adds its controller's energy, counted as the
	// trigger resolves after the row's own Energy, to AttackerPump's power
	// and toughness (#10293): Razorfield Ripper's "you get {E}, then it
	// gets +X/+X, where X is the amount of {E} you have" is AttackerPump
	// {} with this and Energy 1. Only beside an AttackerPump.
	AttackerPumpPerEnergy bool
	// ExtraCombat is the additional combat phases it adds ("after this
	// phase, there is an additional combat phase"): Combat Celebrant 1.
	ExtraCombat int
	// ExtraCombatAttackers says which of its controller's creatures can
	// attack in those phases (#8287): the creatures that attacked this
	// turn, which it untaps (Overpowering Attack, Fury of the Horde), or
	// the creatures untapped as it resolves, which it gives vigilance
	// (Resurgence), or every creature its controller controls, which it
	// untaps (#8300: Aggravated Assault's row), or the attackers untapped
	// at each combat this turn (#8300: Full Throttle), or the creatures
	// attacking as a free attack trigger resolves, which it untaps (#8300:
	// Karlach, Fury of Avernus). Empty says nothing, and a
	// bot does not price the combat from it.
	ExtraCombatAttackers ExtraCombatAttackers
	// ExtraTurns is the extra turns its controller takes after this one
	// (CR 500.7): Capture of Jingzhou 1, Magosi's fourth ability 1. The
	// CASTER's own turns, as Draws is the caster's own cards; "target
	// player takes an extra turn" (Time Warp) is a TargetPurpose entry,
	// because who takes it is whoever the move aims it at. Left off a
	// card that makes its controller lose the game in that turn (Final
	// Fortune, Last Chance, Warrior's Oath): the turn is the price, and a
	// bot that priced it as a gain would cast them. Refused on an
	// any-player activated row, where the activator is not the
	// controller. ADR 0188 Decision 10, #3566.
	ExtraTurns int
	// LosesAtExtraTurnEnd is set on a card that gives its controller an
	// extra turn and makes it lose the game at the beginning of that
	// turn's end step (Final Fortune, Last Chance, Warrior's Oath, Chance
	// for Glory). ExtraTurns stays off those cards;
	// this declares their price, so a bot declines the cast unless the
	// extra turn can win it the game (#9676).
	LosesAtExtraTurnEnd bool
	// SkipsTurns is the next turns its controller skips (CR 614.10):
	// Magosi's third ability 1, Eater of Days 2. The caster's own turns,
	// like ExtraTurns. Priced negatively (Weights.Turn). Refused on an
	// any-player activated row: Lethal Vapors' skip falls on whoever
	// activates it, a bot never activates another player's copy, and a
	// declared cost would only hide that rule (ADR 0106 decision 2,
	// ADR 0188 Decision 10, #3566).
	SkipsTurns int
	// PreventCombatDamageToSelf is set when it prevents all combat
	// damage that would be dealt to its source this turn: Oketra's
	// Avenger. Refused off a triggered or activated row.
	PreventCombatDamageToSelf bool
	// ShieldsAttacker is set when it untaps its target attacking creature
	// and prevents all combat damage dealt to and by it this turn: Maze of
	// Ith (#8255). The damage it stops is whatever that attacker was aimed
	// at, so the reader asks whom. Only beside AnswerPrevent.
	ShieldsAttacker bool
	// DamageToCreature is the damage it deals to one target creature:
	// Glorybringer's 4.
	DamageToCreature int
	// DamageEachOpponent is the damage it deals to each opponent:
	// Resolute Survivors' 1. (DiscardPayoff.DamageEachOpponent is the
	// same amount PER discarded card, on a discard payoff.)
	DamageEachOpponent int
	// DamageEachOpponentPower: a self_dies row deals each opponent
	// damage equal to its source's power as it died (#7141; Flaming
	// Tyrannosaurus). The amount is the source's, so it is a flag the
	// reader counts from the view. A self_attacks row deals its source's
	// power as it resolves (#7638; Giggling Skitterspike). Refused on any
	// other row.
	DamageEachOpponentPower bool
	// DamageEachOpponentPerType is a counted amount (#7638): the
	// lowercase subtype whose permanents under its controller's
	// control are the damage a self_attacks row deals to each opponent:
	// Dáin of the Ancient Halls "dwarf", Eivor, Battle-Ready
	// "equipment". Refused on any other row.
	DamageEachOpponentPerType string
	// DamageDefenderPerType is a counted amount (#8234): the lowercase
	// type whose permanents under the DEFENDING player's control are the
	// damage a self_attacks row deals that player: Generous Plunderer's
	// "damage to defending player equal to the number of artifacts they
	// control" is "artifact". Refused on any other row, and beside a
	// damage to each opponent.
	DamageDefenderPerType string
	// DamageAnyTargetPerType is a counted amount (#10156): the lowercase
	// subtype whose permanents under its controller's control are the
	// damage a self_attacks row deals to any one target, counted as the
	// row resolves: Rolling Hamsphere's "hamster". The creature tokens the
	// same row makes first (CreatureTokens) are of that subtype, so a
	// reader counts them too. Refused on any other row, and beside a
	// printed or another counted attack damage.
	DamageAnyTargetPerType string
	// DamageDefender is the damage one firing of a creature_attacks row
	// deals the player or planeswalker the attacking creature attacks
	// (#6724): Hellrider's 1. Refused on any other row.
	DamageDefender int
	// CounterAnthem is what one firing of a creature_attacks row builds
	// toward (#6724): each firing puts one Kind counter on the row's
	// source, and with Threshold or more on it every creature its
	// controller controls gets Pump. Beastmaster Ascension's quest
	// counters, seven for +5/+5. Refused on any other row. A reader
	// counts the source's counters from the view.
	CounterAnthem *CounterAnthem
	// StandingGrant is what a permanent's static abilities give its
	// controller's creatures for as long as it stays, with no condition
	// (#6724): Echoing Assault's "Creature tokens you control have
	// menace", Archetype of Imagination's flying. A static with a
	// condition, a count or another subset of creatures declares nothing.
	// Declared on the card only.
	StandingGrant *StandingGrant
	// OwnTurnAnimates is what a permanent's static abilities make of its
	// controller's other noncreature permanents during that controller's
	// own turn (#10156): Bello, Bard of the Brambles's non-Equipment
	// artifacts and non-Aura enchantments of mana value 4 or greater, 4/4
	// Elemental creatures with indestructible and haste. They are not
	// creatures on any other turn, so a reader that asks what the
	// controller attacks with on its next turn counts them from the view.
	// Declared on the card only. A pointer so Purpose stays comparable.
	OwnTurnAnimates *OwnTurnAnimation
	// CommanderGrant is what a Background gives each commander creature
	// its controller owns (#8402, ADR 0251): Noble Heritage's counters
	// each upkeep, Tavern Brawler's impulse, Inspiring Leader's anthem.
	// Declared on the card, never on a row, because nothing it says is
	// true of the Background alone: a reader counts it only for a
	// commander creature it reaches. A pointer so Purpose stays
	// comparable.
	CommanderGrant *CommanderGrant
	// HalvesLife: on a combat_damage_to_player row, the player the
	// source hits loses half their life, rounded up (#6791): Shredder,
	// Shadow Master's. Refused on any other row.
	HalvesLife bool
	// AttackerCounters: on a combat_damage_to_player row, the +1/+1
	// counters one firing puts on each attacking creature its controller
	// controls (#6724): Drana, Liberator of Malakir's 1. With first
	// strike they land before the regular damage step (CR 510.4). Refused
	// on any other row.
	AttackerCounters int
	// LoseLifeEachOpponentCounted: on a combat_damage_to_player row, the
	// life each opponent loses when it is counted as the row resolves, and
	// what is counted (#7631), as DrawsCounted does for a draw: Black Widow,
	// Daring Operative's creature cards in her controller's graveyard.
	// LoseLifeEachOpponent is then zero, and a reader counts from the view.
	// Refused on any other row.
	LoseLifeEachOpponentCounted LifeLossCount
	// LifeGain is the life its controller gains: Resolute Survivors' 1.
	LifeGain int
	// LoseLifeEachOpponent is the life each opponent loses, on a
	// TRIGGERED row that says what one firing does: a DeathPayoff row's
	// one death (Zulaport Cutthroat, Bastion of Remembrance 1) or a
	// Fires row's one firing (#6610). A target player's loss (Blood
	// Artist) is that row's Targets entry instead. Refused on every
	// other slot, and on a triggered row that declares neither.
	LoseLifeEachOpponent int
	// LoseLifeEachOpponentX is set on a spell whose each opponent loses
	// X life, X the announced X (#6594): Exsanguinate. The amount is no
	// printed number, so it is a flag the reader multiplies by the cast's
	// X. Refused off the card.
	LoseLifeEachOpponentX bool
	// GainLifeX is set on a spell whose controller gains X life, X the
	// announced X (#7087): Sphinx's Revelation, Overrule. A flag the
	// reader multiplies by the cast's X, as LoseLifeEachOpponentX is.
	// Refused off the card.
	GainLifeX bool
	// HalvesX is set beside DrawsIsX or GainLifeX when the amount is half
	// the announced X, rounded down (#7138): Hydroid Krasis's "you gain
	// half X life and draw half X cards. Round down each time." A reader
	// takes X/2 where it would take X. Refused without one of them, and
	// off the card.
	HalvesX bool
	// Ventures is how many times it ventures into the dungeon (CR
	// 701.49) as it resolves (#8338): a spell's effect (Bar the Gate's
	// 1), a permanent's enters effect (Veteran Dungeoneer's 1), or what
	// an activated row of the controller's own does (Dungeon Map's 1),
	// or what one firing of a triggered row does, beside a Fires
	// effects.CheckPurpose lists, such as self_attacks,
	// combat_damage_to_player or self_dies (Triumphant
	// Adventurer's, Yuan-Ti Malison's, Clattering Skeletons' 1).
	// A reader prices each at the room it would enter, from the
	// controller's dungeon on the board. Refused below zero and on
	// every other slot.
	Ventures int
	// DevotionDrain is set on a permanent whose enters
	// effect makes each opponent lose X life, X its controller's
	// devotion (CR 700.5) to these colour letters, counted with the
	// permanent itself on the battlefield (#6724), and gives its
	// controller the life lost that way (#6699): Gray Merchant of
	// Asphodel "B". The amount is no printed number, so it names what
	// the reader counts. Refused off the card and on a letter outside
	// WUBRG.
	DevotionDrain string
	// SubtypeDrain is set on a permanent whose enters effect makes each
	// opponent lose X life, X the permanents of this subtype its
	// controller controls, the permanent itself among them, and gives its
	// controller the life lost that way (#8385): Malakir Bloodwitch
	// "Vampire". Like DevotionDrain it names what the reader counts.
	// Refused off the card and beside DevotionDrain or
	// LoseLifeEachOpponentX.
	SubtypeDrain string
	// EachPlayerLosesLifeShare is set on a permanent whose enters effect
	// makes each player, its controller among them, lose 1/N of their
	// life, rounded up, N this number (#8333): Dire Fleet Ravager's 3.
	// The amounts are read off every life total before any is lost (CR
	// 608.2c), so a reader counts each seat's from its own total.
	// Refused off the card and below 2.
	EachPlayerLosesLifeShare int
	// DamageEachPlayer is the damage the source deals each player, its
	// controller among them, on a turned-face-up trigger (#10078):
	// Ashcloud Phoenix's "When this creature is turned face up, it deals
	// 2 damage to each player". The heuristic charges the bot's own share
	// against the flip and credits each opponent's. Declared inside
	// FaceUp only; refused on every other slot and below 0.
	DamageEachPlayer int
	// DoublesTurnedFaceUpTriggers is set on a permanent whose static
	// makes each triggered ability of its controller's permanents that a
	// turn face up triggers trigger an additional time (#10078): Panoptic
	// Projektor. A reader counts a turned-face-up trigger once more for
	// each. Refused off the card.
	DoublesTurnedFaceUpTriggers bool
	// WinsGame is set on a card that wins its controller the game when
	// a condition holds (CR 104.2b, #8277): Felidar Sovereign's 40 life,
	// Simic Ascendancy's 20 growth counters, Thassa's Oracle's devotion
	// against the library. It names what the condition counts, not when
	// it is checked; the card's own trigger or replacement does the win.
	// A reader counts how near it is from what it sees. Refused off the
	// card, on an unknown kind, and without the number or name its kind
	// needs.
	WinsGame *WinCondition
	// DamageBonus is set on a permanent that makes the damage its
	// controller's sources deal to opponents bigger while it is on the
	// battlefield (#6638): Torbran, Thane of Red Fell's "plus 2" for a
	// red source, Fiery Emancipation's triple. The engine's replacement
	// does the damage; this only says what it adds, so a reader can
	// price the amplifier by the sources it adds to. Refused off the
	// card.
	DamageBonus *DamageBonus
	// OpponentsCreaturesShrink is the toughness a permanent's static
	// ability takes from every creature its controller's opponents control
	// while it is on the battlefield (#7150): Elesh Norn, Grand Cenobite's
	// "Creatures your opponents control get -2/-2" is 2. A creature of that
	// toughness or less dies as it enters. A Sweep that is a minus says the
	// same of a one-shot shrink (Massacre Wurm's enters effect), so it can't
	// be read for this. A static that reaches only some of those creatures
	// (Smog Elemental's fliers) does not declare it. The engine's static
	// does the shrinking; this only says so. Refused off the card and on a
	// card with no Static.
	OpponentsCreaturesShrink int
	// OpponentsCantBlock is set on a spell after which no creature its
	// controller's opponents control can block this turn (#6610): Taunt
	// from the Rampart's "those creatures can't block". The engine's
	// restriction does it; this only says so, so a reader can count the
	// attack it opens. Refused off the card.
	OpponentsCantBlock bool
	// ForcesOpponentsAttack is set on an activated row after which the
	// creatures its controller's opponents control attack this turn if
	// able (#7041, CR 508.1d): Bident of Thassa's "{1}{U}, {T}". Only
	// the turn's active player's creatures can attack, so a reader
	// counts that player's creatures, and the requirement does nothing
	// on its controller's own turn. The engine's requirement does it;
	// this only says so.
	ForcesOpponentsAttack bool
	// CastBan is set beside AnswerRestrict when the row's restriction is a
	// ban on players casting spells and nothing else (#10011, ADR 0009's
	// restrict row): Silence, Orim's Chant, Ranger-Captain of Eos's
	// sacrifice. A ban stops only spells cast after it resolves (CR
	// 601.3), so smart auto-pass matches such a move at an opponent's
	// upkeep and under a spell an opponent casts on their own turn, where
	// it can stop the rest of that turn, and not under a spell cast on
	// another player's turn. The engine's restriction does it; this only
	// says so. Server-side only, not on the wire. Refused without
	// AnswerRestrict.
	CastBan bool
	// GoadsOpponents is set on a spell that goads every creature its
	// controller's opponents control as it resolves (#7154, CR 701.15):
	// Disrupt Decorum's "goad all creatures you don't control". Until
	// its controller's next turn each of them attacks each combat if
	// able, and a player other than the caster if able. The engine's goad
	// does it; this only says so, so a reader can price the attacks it
	// turns away. Refused off the card. A creature card whose enter
	// trigger makes the same two requirements of every opposing creature
	// until its controller's next turn declares it too (#8291: Kardur,
	// Doomscourge), since casting it does the same.
	GoadsOpponents bool
	// ReturnsGoadedToOpponent is set on a spell that returns a creature
	// card from an opponent's graveyard to the battlefield under that
	// opponent's control, goaded and unable to attack its caster
	// (#7939): Immortal Obligation. Its creature attacks another player
	// or nobody, so a reader prices it by who is left. The engine does
	// it; this only says so. Refused off the card.
	ReturnsGoadedToOpponent bool
	// CounterRefundsMana is set on a counterspell whose controller later
	// adds mana equal to the countered spell's mana value (#6657): Mana
	// Drain's "At the beginning of your next main phase, add an amount
	// of {C} equal to that spell's mana value." The amount is the
	// target's, so it is a flag the reader multiplies by that spell's
	// mana value. Refused off the card.
	CounterRefundsMana bool
	// CounterUnlessPays is N on a counterspell that counters its target
	// unless that spell's controller pays {N} (#6717): Spell Pierce's 2,
	// Mana Leak's 3. It is a hard counter only while the caster cannot
	// pay, so the heuristic spends it then rather than keeping it for a
	// later spell its caster will have the mana to save. Declared on the
	// card, or on a modal spell's counter mode (#9119: Mystic Confluence's
	// "counter target spell unless its controller pays {3}"); refused
	// anywhere else, and below zero.
	CounterUnlessPays int

	// AwakenLand is the N of "Awaken N—[cost]" (CR 702.113a, ADR 0135
	// §3, owner decision 6): the +1/+1 counters the cast puts on a land
	// its controller controls as it makes it a 0/0 Elemental creature
	// with haste. Declared only on an awaken offer, by effects.Awaken;
	// the heuristic prices it as a hasty N/N body that is also a land,
	// beside the spell's own purpose, which awaken leaves alone.
	AwakenLand int

	// ExtraLandDrops is the additional lands its controller may play
	// (#2678, CR 305.2): on a permanent, "you may play an additional
	// land on each of your turns" (Oracle of Mul Daya, Exploration 1,
	// Azusa 2); on an instant or sorcery, "you may play an additional
	// land this turn" (Explore 1). Declared on the card slot only. On a
	// permanent it must agree with the Spec's AdditionalLandPlays, the
	// engine's own field for the static, and effects.Register refuses
	// one that does not.
	ExtraLandDrops int

	// LandfallExtraTriggers is how many additional times a triggered
	// ability of a permanent its controller controls triggers when a
	// land entering causes it to trigger (#3146): Ancient Greenwarden
	// 1, Elesh Norn, Mother of Machines 1 (its doubler covers every
	// permanent, lands among them). Declared on the card slot only, of
	// a card whose Spec has a TriggerDoubler, which is the engine's own
	// field for the static; the heuristic multiplies the bot's landfall
	// payoffs by it.
	LandfallExtraTriggers int

	// UntapsTappedEntries names what its controller would have enter
	// tapped that is untapped at once instead, so its mana can be spent
	// that turn (#7631). "permanents" on a triggered row that untaps each
	// one as it enters (Amulet of Vigor); "lands" on the card of a
	// permanent whose replacement has them enter untapped (Horizon
	// Explorer). Not declared where it depends on a choice or a state:
	// Tiller Engine's mode, Archelos's own tapped state, Spelunking's
	// CR 616.1 order.
	UntapsTappedEntries TappedEntries

	// InstantSorceryExtraTriggers is how many additional times a
	// triggered ability of a permanent its controller controls triggers
	// when casting an instant or sorcery causes it to trigger (#6610):
	// Veyran, Voice of Duality 1. Declared on the card slot only, of a
	// card whose Spec has a TriggerDoubler, as LandfallExtraTriggers;
	// the heuristic multiplies the bot's cast payoffs by it.
	InstantSorceryExtraTriggers int
	// WizardExtraTriggers is how many additional times a triggered
	// ability of a Shaman or of another Wizard its controller controls
	// triggers (#10226): Harmonic Prodigy 1. Declared on the card slot
	// only, of a card whose Spec has a TriggerDoubler, as
	// InstantSorceryExtraTriggers; the heuristic counts the draws of its
	// controller's Wizards' cast triggers by it.
	WizardExtraTriggers int

	// DeathExtraTriggers is how many additional times a triggered
	// ability of a permanent its controller controls triggers when a
	// creature dying causes it to trigger (#6610): Teysa Karlov 1.
	// Declared on the card slot only, of a card whose Spec has a
	// TriggerDoubler, as InstantSorceryExtraTriggers; the heuristic
	// multiplies the bot's death payoffs by it.
	DeathExtraTriggers int
	// ControlPassesEachUpkeep: the permanent's control passes to the
	// player whose upkeep begins, every upkeep (#6924: Alexios, Deimos of
	// Kosmos), so whoever holds it now holds it for one turn. Refused off
	// the card.
	ControlPassesEachUpkeep bool
	// CopiesOwnAbilities: the triggered row, as it resolves, copies the
	// other activated abilities its controller controls on the stack
	// (CR 707.10; #6999: Ulalek, Fused Atrocity, which copies "all other
	// activated and triggered abilities you control"). Smart auto-pass
	// reads it: with the row's trigger on top of the seat's own stack, an
	// activation made in response is a move the trigger changes, and the
	// seat is given the window (legal.ownTriggerVerdict, ADR 0009's
	// amendment of 2026-12-19). Refused off a triggered row.
	CopiesOwnAbilities bool

	// DoublesPlusOneCounters: whenever one or more +1/+1 counters would
	// be put on a creature its controller controls, twice that many are
	// put on it instead (#6595): Branching Evolution, Doubling Season.
	// Declared on the card slot only, of a card whose Spec has a
	// Replacement, which is the engine's own field for the effect; the
	// heuristic prices the card by the counters the bot expects to put.
	DoublesPlusOneCounters bool
	// DoublesTokens: whenever one or more tokens would be created under
	// its controller's control, twice that many are created instead
	// (#7654): Parallel Lives, Anointed Procession, Doubling Season.
	// Declared on the card slot only, of a card whose Spec has a
	// Replacement. A card that doubles every player's tokens (Primal
	// Vigor) declares none.
	DoublesTokens bool
	// DoublesDamageToChosen: a source's damage to the player chosen as
	// this permanent entered, or to a permanent that player controls, is
	// doubled (#8217): Sawhorn Nemesis. The player is the card's
	// CardView.chosen_player_id. Declared on the card slot only, of a card
	// whose Spec has a Replacement, as DoublesTokens.
	DoublesDamageToChosen bool
	// ExtraPlusOneCounters: whenever one or more +1/+1 counters would be
	// put on a permanent its controller controls, that many plus this
	// many are put on it instead (#7736): Kami of Whispered Hopes' 1.
	// Declared on the card slot only, of a card whose Spec has a
	// Replacement, as DoublesPlusOneCounters is.
	ExtraPlusOneCounters int
	// DoublesTeamCounters: the row doubles the +1/+1 counters on each
	// creature its controller controls, once, as it resolves (#6595):
	// Bristly Bill, Spine Sower's "{3}{G}{G}: Double the number of
	// +1/+1 counters on each creature you control." The amount is the
	// board's, so it is a flag the reader counts from the view. Refused
	// off an activated row of its controller's own, or a triggered row
	// that fires on its source's attack (Kalonian Hydra, #6921).
	DoublesTeamCounters bool
	// TeamCounters is the +1/+1 counters an activated row puts on each
	// creature its controller controls, to stay, as it resolves (#6665):
	// Leyline of Abundance's "{6}{G}{G}: Put a +1/+1 counter on each
	// creature you control." 1. The creatures are the board's, so the
	// reader counts them from the view, as it does DoublesTeamCounters'.
	// A triggered DeathPayoff row may declare it too, as what one death
	// puts (#6899): Cordial Vampire's 1 on each Vampire. Refused on
	// every other slot.
	TeamCounters int
	// TeamSubtype narrows TeamCounters to its controller's creatures of
	// this subtype ("Vampire"); empty is every creature (#6899). Refused
	// without TeamCounters.
	TeamSubtype string
	// TeamCountersSourcePower: the row puts +1/+1 counters equal to its
	// source's power on each creature its controller controls, its source
	// among them (#7692): Ouroboroid's "put X +1/+1 counters on each
	// creature you control, where X is this creature's power".
	// TeamCounters is then zero, since no printed number would be true;
	// the reader takes the power from the view. Refused off a your_combat
	// row and beside TeamCounters.
	TeamCountersSourcePower bool
	// LandsFromGraveyard: an activated row puts every land card in its
	// controller's graveyard onto the battlefield (#6809): Aftermath
	// Analyst's "{3}{G}, Sacrifice this creature: Return all land cards
	// from your graveyard to the battlefield tapped." The amount is the
	// graveyard's, so it is a flag the reader counts from the view, as
	// Lands with none entering untapped. Refused off an activated row of
	// its controller's own.
	LandsFromGraveyard bool
	// ReturnsLandsToHand is set on a spell that returns up to this many
	// land cards from its controller's graveyard to their hand (#6764):
	// Life from the Loam 3. How many it finds is the graveyard's, so a
	// reader counts them from the view. Declared on the card only.
	ReturnsLandsToHand int
	// ReturnsSource: an activated row of a card in its controller's
	// graveyard puts that card, or token copies of it, onto the
	// battlefield (#7009). One of ReturnsSourceBattlefield (Skeleton
	// Crew, for good), ReturnsSourceUnearth (with haste, exiled at the
	// next end step) or ReturnsSourceEncore (a hasty token copy per
	// opponent, sacrificed at the next end step). Not an amount.
	//
	// On a self_dies trigger (#7141) it is what the source's own death
	// brings back: ReturnsSourceNoncreature, the card itself as a
	// noncreature permanent (Enduring Curiosity's "return it to the
	// battlefield. It's an enchantment").
	// "battlefield" also on a triggered graveyard row that returns its
	// card for no cost on an event its controller meets most turns
	// (#7637): Bloodghast's landfall. Not on one that waits for more
	// (Vengevine, Nether Spirit).
	ReturnsSource string
	// ReturnsDying is set on a triggered row of a permanent that returns
	// its controller's creatures to the battlefield as they die (#8176):
	// ReturnsDyingNonflying, each nontoken creature they control without
	// flying (Luminous Broodmoth). A reader treats the kill of such a
	// creature as no card gone while the permanent stays. Not an amount.
	ReturnsDying string
	// GraveyardTeamWith: the land type its controller must control for
	// this card, while it is in their graveyard, to give creatures they
	// control a keyword (#7141): Brawn's "Forest", in lower case. The
	// body's death turns the clause on. Declared on the card; refused
	// off it.
	GraveyardTeamWith string
	// GraveyardTeamKeyword is the keyword that clause gives (#8057):
	// Brawn's "trample", Anger's "haste", in lower case. Only beside
	// GraveyardTeamWith.
	GraveyardTeamKeyword string
	// DiscardsUnlessNonbasic is how many cards an activated row has its
	// controller discard unless the land returned for its cost had a
	// nonbasic land type (#8057): Wonderscape Sage 1. Not in Discards,
	// which is a discard the row always makes.
	DiscardsUnlessNonbasic int
	// ExilesDiscard: a triggered row exiles each card its controller
	// discards from their graveyard (#7242), so the card is no use there:
	// ExilesDiscardMay or ExilesDiscardAlways. Refused off a triggered
	// row.
	ExilesDiscard string
	// EachOpponentDiscards is how many cards each opponent of its
	// controller discards, with no target (#6665): Tinybones, Bauble
	// Burglar's "{3}{B}, {T}: Each opponent discards a card." 1. A
	// target player's discard is that row's Targets entry instead.
	// Refused off an activated row of its controller's own.
	EachOpponentDiscards int
	// NextSpellForLife: the row lets its controller pay life equal to
	// the mana value of the next spell they cast this turn rather than
	// its mana cost (#6665): Marshland Bloodcaster's "{1}{B}, {T}:
	// Rather than pay the mana cost of the next spell you cast this
	// turn, you may pay life equal to that spell's mana value." Refused
	// off an activated row of its controller's own.
	NextSpellForLife bool
	// NextSpellReduces is the generic mana the row takes off the next
	// spell its controller casts this turn (#7896), and
	// NextSpellReducesPer a subtype: one more for each permanent of that
	// subtype its controller controls as the row resolves.
	// NextSpellReducesInstantSorcery: only an instant or sorcery spell.
	// Kaza, Roil Chaser's "{T}: The next instant or sorcery spell you
	// cast this turn costs {X} less to cast, where X is the number of
	// Wizards you control" is Per "Wizard" with InstantSorcery. Refused
	// off an activated row of its controller's own, and Per or
	// InstantSorcery without a reduction.
	NextSpellReduces               int
	NextSpellReducesPer            string
	NextSpellReducesInstantSorcery bool
	// TeamBaseX: the row sets each creature its controller controls to
	// base power and toughness X/X until end of turn, X the activation's
	// announced X (#6693): Mirror Entity's "{X}: Until end of turn,
	// creatures you control have base power and toughness X/X". It is no
	// TeamPump, which adds printed amounts: X/X shrinks a creature bigger
	// than X, and the reader prices each creature by X less its power.
	// Refused off an activated row of its controller's own.
	TeamBaseX bool
	// TeamBaseXHand: a TeamBaseX row's X is the number of cards in its
	// controller's hand as it resolves, not an announced X (#6665):
	// Jolrael, Mwonvuli Recluse's "{4}{G}{G}: Until end of turn,
	// creatures you control have base power and toughness X/X, where X
	// is the number of cards in your hand". Refused without TeamBaseX.
	TeamBaseXHand bool
	// CreatureEntryCounters is the +1/+1 counters each nontoken creature
	// its controller casts can enter with because of this permanent
	// (#6595): Rhythm of the Wild's riot 1 (the creature may take haste
	// instead, which the heuristic does not price), and Grumgully, the
	// Generous's additional counter on each other non-Human creature
	// (#6655; a Human cast is the one it overstates). Declared on the
	// card slot only, of a card whose Spec has a Static or a Replacement.
	CreatureEntryCounters int

	// ExtraLoyaltyActivations is how many more times this turn each
	// planeswalker its controller controls may activate a loyalty
	// ability (#4191): The Chain Veil's "{4}, {T}: For each planeswalker
	// you control, you may activate one of its loyalty abilities once
	// this turn as though none of its loyalty abilities have been
	// activated this turn" 1. The engine's own record is
	// Game.LoyaltyExtraActivationsThisTurn; the heuristic activates such
	// a row only in its own main phase, with planeswalkers to use it.
	ExtraLoyaltyActivations int

	// Impulse is how many cards it exiles from the top of its
	// controller's library that its controller may play this turn
	// (#2480): Professional Face-Breaker's "Exile the top card of your
	// library. You may play that card this turn." 1. Not a draw (CR
	// 121.1): the card is lost unless it is played before the turn
	// ends, so a reader prices it by whether it can be.
	Impulse int

	// SourceCounters is how many +1/+1 counters an activated row puts on
	// its own source, to stay (#5083): Hangarback Walker's "{1}, {T}: Put
	// a +1/+1 counter on this creature." 1. A counter put on a target is
	// not here, and neither is a pump that ends with the turn (Pump).
	// On a DeathPayoff trigger it is the counters one death puts on the
	// row's own source (#7141): Elenda, the Dusk Rose's "Whenever another
	// creature dies, put a +1/+1 counter on Elenda." 1. On a
	// FiresOpponentCreatureDies trigger it is what one such death puts
	// there (#7477): Yahenni, Undying Partisan 1. On any other trigger it
	// is what one resolution puts there (judged58): Valgavoth, Harrower
	// of Souls 1, read on the stack by what a sweep below it leaves.
	// Refused off an activated row of its controller's own or a triggered
	// row: an any-player row grows whoever controls the source, not the
	// activator.
	SourceCounters int

	// Adapt is the N of an activated row's "Adapt N" (CR 701.46a: if the
	// source has no +1/+1 counters on it, put N on it), declared where the
	// row's label goes on after the keyword (#8001): Pteramander's and
	// Etherium Pteramander's "Adapt 4. This ability costs {1} less…" 4. A
	// reader prices the row as nothing once the source has a counter.
	Adapt int

	// TeamPump is what an activated row gives each creature its
	// controller controls until end of turn, with no target (#4320):
	// Purphoros, God of the Forge's "{2}{R}: Creatures you control get
	// +1/+0 until end of turn." is {Power: 1}. Only a benefit, and only
	// the printed amounts of a row whose whole effect it is: a row that
	// pumps a subtype ("Dragons you control"), counts its amount at
	// resolution (+X/+X) or does something else besides does not declare
	// it. Pump is what a row gives its own source; this is what it gives
	// the team. Refused off an activated row of its controller's own: an
	// any-player row pumps whoever controls the source.
	//
	// #6594: also on the card, for a spell whose whole effect it is
	// (Overrun's +3/+3 and trample) or a permanent's enters effect
	// (Craterhoof Behemoth's, with TeamPumpPerCreature).
	TeamPump *Pump
	// TeamPumpPerCreature makes TeamPump's power and toughness amounts
	// PER creature its controller controls as it resolves (#6594):
	// Craterhoof Behemoth's "+X/+X, where X is the number of creatures
	// you control" is TeamPump {Power: 1, Toughness: 1, Keywords:
	// [trample]} with this set. The reader counts from the view, as it
	// does TokensPerControlled's. Refused without a TeamPump.
	TeamPumpPerCreature bool
	// TeamPumpMinPower limits TeamPump to the creatures its controller
	// controls with at least this power as it resolves (#6608, CR
	// 611.2c): Goreclaw, Terror of Qal Sisma's "each creature you
	// control with power 4 or greater gets +1/+1 and gains trample" is
	// TeamPump {Power: 1, Toughness: 1, Keywords: [trample]} with 4.
	// Zero is every creature. Refused without a TeamPump.
	TeamPumpMinPower int
	// TeamPumpSubtype limits TeamPump to the creatures its controller
	// controls with this creature subtype (#6723): Edgar Markov's "put a
	// +1/+1 counter on each Vampire you control" as it attacks is
	// TeamPump {Power: 1, Toughness: 1} with "Vampire". The counters
	// stay, but the bot reads them for the swing they join. Empty is
	// every creature.
	TeamPumpSubtype string
	// TeamPumpExceptSubtype limits TeamPump to the creatures its
	// controller controls WITHOUT this creature subtype (#7155): Return
	// of the Wildspeaker's "Non-Human creatures you control get +3/+3
	// until end of turn" is TeamPump {Power: 3, Toughness: 3} with
	// "Human". Empty is every creature. Refused without a TeamPump, and
	// beside a TeamPumpSubtype.
	TeamPumpExceptSubtype string
	// TeamPumpOthers leaves the row's own source out of TeamPump (#8217):
	// Salvation Colossus's "whenever you attack, other creatures you
	// control get +2/+2 and gain indestructible" is TeamPump {Power: 2,
	// Toughness: 2, Keywords: [indestructible]} with this set. Refused
	// without a TeamPump.
	TeamPumpOthers bool
	// ResolutionMana is the mana an activated row of its controller's
	// own adds on one numbered resolution of it in a turn (#4980):
	// Soulbright Seeker's "If this is the third time this ability has
	// resolved this turn, add {R}{R}{R}{R}" is {Resolution: 3, Mana:
	// "{R}{R}{R}{R}"}. The count is the engine's Game.ResolvedThisTurn
	// for the row's label on its source, per object (CR 400.7), which is
	// what the card's own effect reads; the view stamps it on the row as
	// `resolved_this_turn`. Refused off an activated row of its
	// controller's own. Nil is "declares none". A pointer so Purpose
	// stays comparable.
	ResolutionMana *ResolutionMana

	// The riders below are keyword actions a spell or an ability does
	// for its controller beside its main effect (#4978, ADR 0126's
	// amendment of 2026-11-05): Preordain's scry 2 before its draw,
	// Claim the Precious's "the Ring tempts you" after its removal. Each
	// is the PRINTED number, like every amount here; "scry X" and
	// "discover X, where X is ..." are counted at resolution and are not
	// declared. A rider the text gates on a condition ("if this spell
	// was bargained, ... you scry 1") is not declared either.

	// Scry is the cards its controller scries (CR 701.22a): Opt 1,
	// Preordain 2. Two scries in one statement add.
	Scry int
	// Learn is how many times its controller learns (CR 701.48a):
	// Field Trip 1.
	Learn int
	// Discover is the N of the discover it does (CR 701.57a): Daring
	// Discovery 4, Trumpeting Carnosaur's enters effect 5. A statement
	// that discovers more than once declares none. On a triggered row it is
	// declared only by one that fires at its controller's end step (#8388)
	// or on its source's death (self_dies, #8831).
	Discover int
	// DiscoverCounted is set when the N of the discover a self_dies row
	// does is read off the source as it last existed (#8831):
	// "source_toughness", Dinosaur Egg's "you may discover X, where X is
	// its toughness". Discover is then zero.
	DiscoverCounted DiscoverCount
	// Amass is the N of "amass [subtype] N" (CR 701.47a), the +1/+1
	// counters put on its controller's Army: Orcish Medicine 1, Eternal
	// Skylord's enters effect 2.
	Amass int
	// RingTempts is how many times the Ring tempts its controller (CR
	// 701.54a): Claim the Precious 1.
	RingTempts int
	// Populate is how many times it populates (CR 701.36a): a copy of a
	// creature token its controller controls. Cayth, Famed Mechanist's
	// populate bullet 1 (#7041), Trostani, Selesnya's Voice's row 1 (#7150).
	Populate int
	// Proliferate is how many times it proliferates (CR 701.34a): one
	// more counter of each kind on any of the permanents and players
	// its controller chooses. Cayth's proliferate bullet 1 (#7041).
	Proliferate int
	// Surveil is the cards its controller surveils (CR 701.25a): Mission
	// Briefing 2. Declared on an untargeted instant that always surveils,
	// for the FiresYouSurveil rows it sets off (#7150), and on an activated
	// row that does (Tocasia's Dig Site's 1, #6699).
	Surveil int

	// Targets is what happens TO each target the statement names, one
	// entry per target clause (ADR 0126's amendment of 2026-10-08, owner
	// answer 1). Every amount above is its controller's; an entry's are
	// the target's. "Target player draws two cards" is {Slot: 0, Draws:
	// 2} here, never Draws 2 above, because who draws is whoever the
	// move aims it at. The statement is the one the purpose is declared
	// on: the card's own clause list, a mode's, an alternative cost's or
	// an ability row's, and Slot indexes it as TargetRef.Slot does.
	//
	// Nil is "no target entries"; effects.Register refuses an empty
	// list. A pointer so Purpose stays comparable.
	Targets *TargetPurposes

	// Answers is what this ability can do in response: the reasons a
	// player would hold priority for it (ADR 0142). Declared by hand,
	// like every Purpose field. The zero value is "not declared", which
	// the reader (internal/legal's untargetedFlags) counts as
	// interacting (ADR 0142 owner answer 3), and every catalog row it
	// reads declares. AnswerValue declares "answers nothing".
	// Declared on an activated row, and since #2877 (ADR 0142's
	// amendment of 2026-10-30) on a spell, a spell's mode and an
	// alternative cost, where internal/legal's castAnswersOf reads it
	// for a cast's value_only. On a triggered row only AnswerRemove (an
	// edict, ADR 0009 #3882). effects.Register refuses it elsewhere.
	Answers Answers

	// Saves says which of its controller's permanents a `survive` or
	// `protect` row covers, when it covers more than its own source
	// (#2939 gap 3): Selfless Spirit's "creatures you control gain
	// indestructible". Nil is "its own source only", which every other
	// survive and protect row is. A pointer so Purpose stays comparable.
	// Refused off an activated row, and on one that declares neither
	// answer.
	Saves *Saves
	// SurvivesSourceOnly is set on an activated `survive` or `protect` row
	// whose body saves its own source and nothing else (#8243): Mondrak,
	// Glory Dominus's "Put an indestructible counter on Mondrak.",
	// Morphling's "This creature gains shroud", Blinking Spirit's return to
	// hand. A nil Saves promises the same, but many catalog rows cover more
	// without declaring Saves, so smart auto-pass narrows only the rows
	// that say so: under an opponent's item aimed at another permanent of
	// yours, neither `survive` nor `protect` matches. A sweep, an edict or
	// a combat that involves the seat still matches, as for Saves (#7396),
	// and so does an item aimed at the source, or one that could take the
	// source with its target. A row that also covers its host, what is
	// attached to it, a class or a chosen permanent must not set it:
	// TestSourceOnlySavesDeclareSurvivesSourceOnly (internal/decks)
	// resolves each row and says which do. Server-side only: internal/legal
	// reads it; it is not on the wire. Only beside AnswerSurvive or
	// AnswerProtect, without Saves.
	SurvivesSourceOnly bool

	// Aura says which way an Aura cuts for the permanent it enchants
	// (#3309): a buff helps its host (Rancor), a curse hurts it
	// (Pacifism). Nothing on the wire tells the two apart, so the bot
	// priced every Aura's host as a target to hit. Declared on the card
	// of an Aura only; the zero value is "not declared" and keeps that
	// price. effects.Register refuses it off the card.
	Aura AuraPurpose

	// AuraRestricts is what a harm Aura whose every static only restricts
	// its host stops that host doing (#9336): Pacifism's CantAttackOrBlock,
	// Arrest's activations too. Derived by CardPurposeOf from
	// StaticAbility.AttachedRestricts, never declared on a card. Zero for
	// an Aura with any other static (a -X/-X, a control change).
	AuraRestricts Restriction

	// EnchantedPlayerDraws is how many cards an Aura on a player gives that
	// player on each of their turns, its controller drawing as many (#9072):
	// Tenuous Truce's "at the beginning of enchanted opponent's end step,
	// you and that player each draw a card" 1. A reader prices the
	// controller's as a gain and the enchanted player's as a gift to that
	// seat. Beside AuraBenefit only the enchanted player draws (#9157):
	// the draw step of Shadow of the Second Sun's added beginning phase 1.
	// Declared on the card, beside Aura.
	EnchantedPlayerDraws int
	// EnchantedPlayerUpkeeps is how many more upkeep steps an Aura on a
	// player gives that player each turn of theirs (#9157): Paradox Haze
	// and Shadow of the Second Sun 1. A reader prices one by what that
	// player's upkeep triggers do. Declared on the card, beside
	// AuraBenefit.
	EnchantedPlayerUpkeeps int

	// EdictSacrifices is set on a triggered row whose effect is only
	// "each player sacrifices" or "each other player sacrifices"
	// (#7915): Grave Pact, Butcher of Malakir, Fleshbag Marauder. It is
	// the registry's to set (effects.classifyEdictSacrifices reads the
	// row's primitives), never a card file's, and is catalog data never
	// written to a snapshot or the wire. A sacrifice is not destruction
	// (CR 701.21a), so indestructible and regeneration do nothing against
	// it; internal/legal reads it beside an edict's AnswerRemove as #7704
	// reads a sweep whose How is a sacrifice (abilitySweeps).
	EdictSacrifices bool

	// FlashCleanupSacrifice is set on the wire for a card that prints
	// the Visions-era "you may cast this as though it had flash; cast at
	// a time a sorcery couldn't be, it is sacrificed at the next cleanup
	// step" rider (#3712). It is read off Spec.FlashWithCleanupSacrifice
	// by CardPurposeOfPtr, never declared on a Purpose by hand: the bot
	// holds an instant-speed cast of such a card unless it matters before
	// cleanup.
	FlashCleanupSacrifice bool

	// Kicked is what the card does ONLY when its kicker is paid (ADR
	// 0126's amendment of 2026-10-15, #3762): Waterspout Elemental's
	// "if it was kicked, return all other creatures to their owners'
	// hands and you skip your next turn". The fields above are what the
	// card does however it is cast; these are added to them on a cast
	// that pays the kicker, and only then, so an unkicked Elemental is
	// priced as a Merfolk body and not as a mass bounce. Declared on the
	// card slot only, of a card with exactly one optional cost, which is
	// a kicker; effects.Register refuses it elsewhere. The inner purpose
	// may not itself declare Kicked or FaceUp, nor Targets (its clauses
	// would index a statement the cast announces without them). A
	// pointer so Purpose stays comparable.
	Kicked *Purpose
	// KickedEach (#7823) says Kicked is what EACH kick does, on a card
	// whose one optional cost is a multikicker: Wolfbriar Elemental's
	// "create a 2/2 green Wolf creature token for each time it was
	// kicked" declares one Wolf, and a cast kicked three times does it
	// three times. Set only beside Kicked; effects.Register refuses it
	// elsewhere.
	KickedEach bool
	// FaceUp is what turning the permanent face up does (CR 708.8): the
	// triggered ability of a morph, megamorph or disguise creature
	// ("When this creature is turned face up, ... You skip your next
	// turn" is Unstable Hulk). A face-down permanent has no text (CR
	// 708.2a), so nothing else on the wire says what is under it; the
	// view projects this, and only this, for its controller (see
	// CardPurposeOfPtr), and the heuristic prices the turn-face-up
	// special action by it. Declared on the card slot only, of a card
	// with a face-down cast offer. Same restrictions as Kicked. A pointer
	// so Purpose stays comparable. Its EntryCounters are never declared:
	// CardPurposeOfPtr projects them from FaceDownCast.AsTurnedFaceUp
	// (faceUpPurpose, #7635).
	FaceUp *Purpose
}

// DeclaresSweep reports whether the purpose declares a board wipe in
// any condition it is read under: its own, or the one it adds when
// kicked or turned face up. The registry audit asks this, because a
// card that wipes the board only when kicked still wipes it (ADR 0126's
// amendment of 2026-10-15).
func (p Purpose) DeclaresSweep() bool {
	if !p.Sweep.IsZero() {
		return true
	}
	return (p.Kicked != nil && p.Kicked.DeclaresSweep()) || (p.FaceUp != nil && p.FaceUp.DeclaresSweep())
}

// EmptyCase is Purpose.EmptyWhen: the board on which an activated row
// does nothing (#7613).
type EmptyCase string

const (
	// EmptyWithoutCombat: the row only makes its own source a creature
	// until end of turn (Cactus Preserve, Mutavault), so it does nothing
	// when that creature can neither attack nor block this turn, or is a
	// creature already.
	EmptyWithoutCombat EmptyCase = "without_combat"
	// EmptyUnderOwnCopy: the row makes its own source a copy of something
	// (Lazav, the Multifarious), so it does nothing while an earlier
	// activation of such a row of the same source waits on the stack: that
	// one resolves later and its copy takes over (CR 613.7).
	EmptyUnderOwnCopy EmptyCase = "under_own_copy"
	// EmptyOnNoncreature: the row only puts +1/+1 counters on its target,
	// which may be a noncreature permanent (Ozolith, the Shattered Spire),
	// where they do nothing.
	EmptyOnNoncreature EmptyCase = "on_noncreature"
	// EmptyWithoutHand: the row only draws cards, then discards as many
	// (Geier Reach Sanitarium), so with no other card in hand its
	// controller keeps nothing.
	EmptyWithoutHand EmptyCase = "without_hand"
	// EmptyWithoutTargets: declared on a spell card, whose every target
	// clause is "up to" and whose whole effect is on what they pick
	// (Finale of Promise's "up to one target instant card and/or up to one
	// target sorcery card from your graveyard"), so cast with no target it
	// does nothing (#8414).
	EmptyWithoutTargets EmptyCase = "without_targets"
)

// Known reports whether e is one of the declared cases.
func (e EmptyCase) Known() bool {
	switch e {
	case EmptyWithoutCombat, EmptyUnderOwnCopy, EmptyOnNoncreature, EmptyWithoutHand, EmptyWithoutTargets:
		return true
	}
	return false
}

// DrawCount is Purpose.DrawsCounted: what a counted draw counts
// (#6593).
// TriggerFrequency is Purpose.Fires: the event a triggered row fires
// on, once per event (#6595).
type TriggerFrequency string

const (
	// FiresYourUpkeep: once at the beginning of each of its
	// controller's upkeeps (Thopter Spy Network's Thopter). Such a row
	// may declare ControllerLosesLife, what one firing costs (#8168;
	// Phyrexian Arena).
	FiresYourUpkeep TriggerFrequency = "your_upkeep"
	// FiresYourFirstMain: once at the beginning of each of its
	// controller's first main phases (#7654; Black Market Connections).
	// A permanent cast in that phase first fires on the next turn. Such a
	// row may declare ControllerLosesLife, what one firing costs.
	FiresYourFirstMain TriggerFrequency = "your_first_main"
	// FiresOpponentUpkeep: once at the beginning of each upkeep of each
	// opponent of its controller (#7617; Sheoldred, Whispering One's
	// edict).
	FiresOpponentUpkeep TriggerFrequency = "opponent_upkeep"
	// FiresEachUpkeep: once at the beginning of every player's upkeep,
	// its controller's too (#7617; Woebringer Demon).
	FiresEachUpkeep TriggerFrequency = "each_upkeep"
	// FiresOpponentDraw: once for each card an opponent of its
	// controller draws (Smothering Tithe).
	FiresOpponentDraw TriggerFrequency = "opponent_draw"
	// FiresOpponentSecondDraw: once each turn for each opponent of its
	// controller who draws their second card of that turn (#7974; Faerie
	// Mastermind).
	FiresOpponentSecondDraw TriggerFrequency = "opponent_second_draw"
	// FiresCombatDamageToPlayer: once for each player its controller's
	// creatures deal combat damage to (Thopter Spy Network's card).
	FiresCombatDamageToPlayer TriggerFrequency = "combat_damage_to_player"
	// FiresCreatureEnters: once for each creature that enters under its
	// controller's control (Tribute to the World Tree).
	FiresCreatureEnters TriggerFrequency = "creature_enters"
	// FiresCreatureEmerges: once for each creature that enters under its
	// controller's control, if it emerged (#9597; Xeketh, Revenist
	// Faithful's loot). A frequency of its own, not FiresIf beside
	// creature_enters, so a reader that prices every creature entering
	// doesn't price this as a loot on each of them.
	FiresCreatureEmerges TriggerFrequency = "creature_emerges"
	// FiresOpponentCreatureEnters: once for each creature that enters
	// under the control of an opponent of its controller (#9415; Blood
	// Seeker's "whenever a creature an opponent controls enters"). The
	// row's EntererLosesLife is what one firing takes from that opponent.
	FiresOpponentCreatureEnters TriggerFrequency = "opponent_creature_enters"
	// FiresLifeGain: once for each life-gain event of its controller's
	// (CR 119.9; Sanguine Bond).
	FiresLifeGain TriggerFrequency = "life_gain"
	// FiresSelfAttacks: once each time its source attacks (#6608;
	// Goreclaw, Terror of Qal Sisma's "whenever Goreclaw attacks").
	// The row's TeamPump is what its controller's attackers get, and
	// the bot reads an opponent's into the attack it expects back.
	FiresSelfAttacks TriggerFrequency = "self_attacks"
	// FiresYouAttack: once each combat its controller attacks with any
	// creature (#6659; Adeline, Resplendent Cathar's "whenever you
	// attack", CR 508.1).
	FiresYouAttack TriggerFrequency = "you_attack"
	// FiresYouAttackPlayer: once each combat for each player its
	// controller attacks with one or more creatures (#7638; Horizon
	// Explorer's "whenever you attack a player"). An attack at a
	// planeswalker fires nothing. AttackerMinPower narrows it to the
	// players a creature that big attacks (Bitter Work).
	FiresYouAttackPlayer TriggerFrequency = "you_attack_player"
	// FiresSelfDies: once, when its source dies (#6712; Kokusho, the
	// Evening Star's "When Kokusho dies, each opponent loses 5 life").
	// The row's amounts are what that one death does; the bot charges
	// an opponent's into a sweep that kills the source.
	FiresSelfDies TriggerFrequency = "self_dies"
	// FiresSelfLeaves: once, when its source leaves the battlefield by
	// any way, a death among them (#7737; Reveillark's "When this
	// creature leaves the battlefield, return up to two target creature
	// cards with power 2 or less"). The row's amounts are what that one
	// exit does; the bot counts a sacrifice's.
	FiresSelfLeaves TriggerFrequency = "self_leaves"
	// FiresCreatureAttacks: once for each creature its controller
	// attacks with (#6724; Hellrider's "whenever a creature you control
	// attacks"). The row's DamageDefender is what one firing deals the
	// player that creature attacks.
	FiresCreatureAttacks TriggerFrequency = "creature_attacks"
	// FiresPlayerAttacks: once each combat ANY player attacks with at
	// least AttackersAtLeast creatures (#6922; Aurelia, the Law Above's
	// "whenever a player attacks with five or more creatures"). The
	// row's amounts are what one firing does for its controller, and
	// its DamageEachOpponent goes to its controller's opponents, the
	// attacker among them, whoever attacked.
	FiresPlayerAttacks TriggerFrequency = "player_attacks"
	// FiresSaddledAttacks: once each time its source attacks while
	// saddled (#6851; Autarch Mammoth's "whenever it attacks while
	// saddled, create a 3/3 green Elephant"). The row's amounts are what
	// saddling the Mount buys each attack; the bot prices a saddle by it.
	FiresSaddledAttacks TriggerFrequency = "saddled_attacks"
	// FiresYourCombat: once at the beginning of combat on its
	// controller's turn (#6809; Hakbal of the Surging Soul's "each
	// Merfolk creature you control explores"). The row's TeamCounters
	// are what one firing puts on its controller's creatures of
	// TeamSubtype (or its TeamCountersSourcePower, #7692); the bot prices
	// a copy of the trigger by them, and counts them in an opponent's next
	// swing.
	FiresYourCombat TriggerFrequency = "your_combat"
	// FiresYourEndStep: once at the beginning of each of its controller's
	// end steps (#7331; Mirko, Obsessive Theorist's return). A creature
	// card a surveil bins is what the next firing can return.
	FiresYourEndStep TriggerFrequency = "your_end_step"
	// FiresOpponentSacrifice: once for each permanent an opponent of its
	// controller sacrifices (#7023; Bloodroot Apothecary's "whenever an
	// opponent sacrifices a noncreature token, that player gets two
	// poison counters"). The row's SacrificerPoison is what one firing
	// gives the opponent who sacrificed; the bot charges an opponent's
	// into each sacrifice its own moves make. Its LifeGain is what one
	// firing gains its controller (#6724; Carmen, Cruel Skymarcher, which
	// fires on any player's sacrifice); a drain kill counts it back.
	FiresOpponentSacrifice TriggerFrequency = "opponent_sacrifice"
	// FiresOpponentCast: once for each spell an opponent of its
	// controller casts (#6719; Rhystic Study's "whenever an opponent
	// casts a spell"). The row's amounts are what one firing gives its
	// controller when the caster does not pay. A row may declare only a
	// target that takes the cast spell's mana value (#8273; Kaervek the
	// Merciless's TargetPurpose.DamageIsCastMV), which the caster reads
	// as damage its cast may take.
	FiresOpponentCast TriggerFrequency = "opponent_cast"
	// FiresOpponentActivates: once for each non-mana ability an opponent
	// of its controller activates (#10397; Harsh Mentor's "whenever an
	// opponent activates an ability of an artifact, creature, or land").
	// The row's ActivatorLosesLife is what one firing takes from that
	// opponent.
	FiresOpponentActivates TriggerFrequency = "opponent_activates"
	// FiresBecomesLevel: once, when its Class becomes the level that
	// gates it (#7080; Wizard Class's "When this Class becomes level 2,
	// draw two cards"). The row's amounts are what that one firing
	// does; the view stamps it on the Class's level-up row (level_adds)
	// and the bot prices the level-up by it.
	FiresBecomesLevel TriggerFrequency = "becomes_level"
	// FiresYouCast: once for each spell its controller casts of the
	// kind CastSpells names (#7080; Stormchaser's Talent's level 3,
	// "Whenever you cast an instant or sorcery spell, create a 1/1
	// Otter"). The row's amounts are what one firing does.
	FiresYouCast TriggerFrequency = "you_cast"
	// FiresYouDraw: once for each card its controller draws (#7080;
	// Wizard Class's level 3; #7617: Psychosis Crawler).
	FiresYouDraw TriggerFrequency = "you_draw"
	// FiresOpponentArtifactDies: once for each artifact an opponent of
	// its controller controls that is put into a graveyard from the
	// battlefield (#7080; Party Dude's level 2).
	FiresOpponentArtifactDies TriggerFrequency = "opponent_artifact_dies"
	// FiresOpponentCreatureDies: once for each creature an opponent of
	// its controller controls that dies (#7477; Yahenni, Undying
	// Partisan's "whenever a creature an opponent controls dies, put a
	// +1/+1 counter on Yahenni"). Not a DeathPayoff, which its
	// controller's own creatures fire. The row's SourceCounters are what
	// one death puts on its source; the bot counts an attacker's from
	// the first-strike damage step before regular damage. Its LifeGain is
	// what its controller gains for one (#7692; Sangromancer 3), a
	// life-gain event a block's price counts.
	FiresOpponentCreatureDies TriggerFrequency = "opponent_creature_dies"
	// FiresOpponentSearch: once each time an opponent of its controller
	// searches their own library (#6696; Archivist of Oghma's "Whenever
	// an opponent searches their library, you gain 1 life and draw a
	// card"). The row's amounts are what one firing gives its controller.
	FiresOpponentSearch TriggerFrequency = "opponent_search"
	// FiresCountersOnSelf: once each time one or more +1/+1 counters are
	// put on its source (#7618; Herd Baloth's "whenever one or more +1/+1
	// counters are put on this creature"). The row's amounts are what one
	// firing does; the bot adds them to a counter it places there.
	FiresCountersOnSelf TriggerFrequency = "counters_on_self"
	// FiresYourNontokenCreatureDies: once for each nontoken creature its
	// controller controls that dies, its source included (#7952; Phenomenon
	// Investigators' Believe). Not a DeathPayoff, which a token's death
	// fires too: every reader of one would count the tokens. The row's
	// amounts are what one firing does.
	FiresYourNontokenCreatureDies TriggerFrequency = "your_nontoken_creature_dies"
	// FiresOpponentNontokenCreatureDies: once for each nontoken creature an
	// opponent of its controller controls that dies (#8305; Overseer of the
	// Damned's "whenever a nontoken creature an opponent controls dies,
	// create a tapped 2/2 black Zombie"). FiresOpponentCreatureDies with the
	// tokens left out, so a reader never counts a token's death. The row's
	// amounts are what one firing does.
	FiresOpponentNontokenCreatureDies TriggerFrequency = "opponent_nontoken_creature_dies"
	// FiresNontokenCreatureDies: once for each nontoken creature that
	// dies, whoever controls it (#8441; Life Insurance's "whenever a
	// nontoken creature dies, you lose 1 life and create a Treasure
	// token"). Such a row may declare ControllerLosesLife, what one firing
	// costs its controller, so a sweep is charged the deaths it sets off.
	FiresNontokenCreatureDies TriggerFrequency = "nontoken_creature_dies"
	// FiresOpponentLosesLife: once for each life-loss event of an
	// opponent of its controller, damage included (#8011; Exquisite
	// Blood's "whenever an opponent loses life, you gain that much
	// life"). The row's GainLifeThatMuch says its controller gains the
	// amount lost.
	FiresOpponentLosesLife TriggerFrequency = "opponent_loses_life"
	// FiresYouSurveil: once each time its controller surveils (#7150;
	// Dimir Spybug's "whenever you surveil, put a +1/+1 counter on this
	// creature", CR 701.25). The row's SourceCounters are what one
	// surveil puts on its source, however many cards it looks at.
	FiresYouSurveil TriggerFrequency = "you_surveil"
	// FiresHostAttacks: once each time the creature its source is attached
	// to attacks (#8338; Delver's Torch).
	FiresHostAttacks TriggerFrequency = "host_attacks"
	// FiresSelfDamaged: once each time its source is dealt damage, however
	// many sources deal it at once (#8338; Zalto, Fire Giant Duke).
	FiresSelfDamaged TriggerFrequency = "self_damaged"
	// FiresSelfUntaps: once each time its source becomes untapped (#8338;
	// Immovable Rod).
	FiresSelfUntaps TriggerFrequency = "self_untaps"
	// FiresYourCreatureCardBinned: once for each creature card, no token,
	// put into its controller's graveyard from anywhere (#8338; Sefris of
	// the Hidden Ways, once a turn).
	FiresYourCreatureCardBinned TriggerFrequency = "your_creature_card_binned"
	// FiresYouSacrificeClue: once for each Clue its controller sacrifices
	// (#8338; Thorough Investigation).
	FiresYouSacrificeClue TriggerFrequency = "you_sacrifice_clue"
	// FiresYouSacrifice: once for each permanent its controller
	// sacrifices, whatever it is and however it goes: a cost, a casualty,
	// an optional "sacrifice another?" answer, a Treasure cracked for mana
	// (#10253; Korvold, Fae-Cursed King's counter and draw).
	FiresYouSacrifice TriggerFrequency = "you_sacrifice"
	// FiresYourCardBinned: once for each card of FiresSubtype, no token,
	// put into its controller's graveyard from anywhere (#8698; Yuma,
	// Proud Protector's "whenever a Desert card is put into your graveyard
	// from anywhere"). The row's amounts are what one firing does; the bot
	// adds them to a permanent of its own it gives up.
	FiresYourCardBinned TriggerFrequency = "your_card_binned"
)

// TriggerCondition is Purpose.FiresIf: what must also be true for a firing
// to do anything. The empty value is no condition.
type TriggerCondition string

const (
	// FiresIfCreatureDied: a creature died this turn (Zombie Ogre).
	FiresIfCreatureDied TriggerCondition = "creature_died"
	// FiresIfLandEntered: its controller had a land enter the battlefield
	// under their control this turn (Wandering Troubadour).
	FiresIfLandEntered TriggerCondition = "land_entered"
	// FiresIfPackTactics: its controller attacked with creatures of total
	// power 6 or greater this combat (Intrepid Outlander).
	FiresIfPackTactics TriggerCondition = "pack_tactics"
)

// Known reports whether c is one of the declared conditions.
func (c TriggerCondition) Known() bool {
	return c == FiresIfCreatureDied || c == FiresIfLandEntered || c == FiresIfPackTactics
}

// Known reports whether f is one of the declared frequencies.
func (f TriggerFrequency) Known() bool {
	switch f {
	case FiresYourUpkeep, FiresOpponentUpkeep, FiresEachUpkeep, FiresYourFirstMain, FiresOpponentDraw, FiresCombatDamageToPlayer, FiresCreatureEnters, FiresLifeGain, FiresSelfAttacks, FiresYouSurveil, FiresYouAttack, FiresYouAttackPlayer, FiresSelfDies, FiresSelfLeaves, FiresCreatureAttacks, FiresPlayerAttacks, FiresSaddledAttacks, FiresYourCombat, FiresYourEndStep, FiresOpponentSacrifice, FiresOpponentCast, FiresBecomesLevel, FiresYouCast, FiresYouDraw, FiresOpponentArtifactDies, FiresOpponentCreatureDies, FiresOpponentSearch, FiresCountersOnSelf, FiresOpponentLosesLife, FiresOpponentSecondDraw, FiresYourNontokenCreatureDies, FiresOpponentNontokenCreatureDies, FiresNontokenCreatureDies,
		FiresOpponentCreatureEnters, FiresHostAttacks, FiresSelfDamaged, FiresSelfUntaps, FiresYourCreatureCardBinned, FiresYouSacrificeClue, FiresYourCardBinned, FiresCreatureEmerges, FiresYouSacrifice, FiresOpponentActivates:
		return true
	}
	return false
}

// SacrificesCreature is Purpose.PlayerSacrifices' "a creature" (#7617).
const SacrificesCreature = "creature"

// DiscoverCount is Purpose.DiscoverCounted: what of its source counts the
// N of a row's discover (#8831).
type DiscoverCount string

// DiscoverCountSourceToughness is its source's toughness (Dinosaur Egg).
const DiscoverCountSourceToughness DiscoverCount = "source_toughness"

// TokenCount is Purpose.TokensCounted: what of its source counts the
// creature tokens a row makes (#6917).
type TokenCount string

const (
	// TokenCountSourcePlusOneCounters is the +1/+1 counters on its
	// source.
	TokenCountSourcePlusOneCounters TokenCount = "source_plus_one_counters"
	// TokenCountSourceCounters is every counter on its source, of any
	// kind.
	TokenCountSourceCounters TokenCount = "source_counters"
	// TokenCountSourcePower is its source's power.
	TokenCountSourcePower TokenCount = "source_power"
	// TokenCountLandsYouControl is the lands its source's controller
	// controls as it resolves (#7912): Garruk, Primal Hunter's −6, a 6/6
	// Wurm for each land you control. On an activated row, or on the
	// card itself as a permanent's enters effect (Avenger of Zendikar's
	// 0/1 Plant for each land you control, #8079).
	TokenCountLandsYouControl TokenCount = "lands_you_control"
	// TokenCountX is the X its spell was cast with (#8015): Secure the
	// Wastes' "Create X 1/1 white Warrior creature tokens", March of the
	// Canonized's enters "create X 1/1 white Vampire creature tokens with
	// lifelink". Only on the card itself.
	TokenCountX TokenCount = "x"
	// TokenCountPaidX is the X its controller pays as it resolves, "you may
	// pay {X}. If you do, create X tokens" (#8753): Decree of Justice's
	// cycle trigger. Only on a CycledPayoff row.
	TokenCountPaidX TokenCount = "paid_x"
	// TokenCountTargetOpponentsCreatures is the creatures the spell's
	// target opponents control as it resolves (#10117): Call the
	// Coppercoats' "create X 1/1 white Human Soldier creature tokens,
	// where X is the number of creatures those opponents control". Only
	// on the card itself.
	TokenCountTargetOpponentsCreatures TokenCount = "target_opponents_creatures"
)

// Known reports whether c is one of the declared token counts.
func (c TokenCount) Known() bool {
	switch c {
	case TokenCountSourcePlusOneCounters, TokenCountSourceCounters, TokenCountSourcePower, TokenCountLandsYouControl, TokenCountX, TokenCountPaidX, TokenCountTargetOpponentsCreatures:
		return true
	}
	return false
}

// The values of Purpose.EntersDrawsWith and Purpose.EntersTreasuresPer.
const (
	EntersDrawsWithPower4                   = "creature_power_4"
	EntersDrawsWithArtifact                 = "artifact"
	EntersTreasuresPerArtifactOrEnchantment = "artifact,enchantment"
	EntersTreasuresPerArtifact              = "artifact"
)

type DrawCount string

const (
	// DrawCountCreatures counts the creatures its controller controls.
	DrawCountCreatures DrawCount = "creatures"
	// DrawCountGreatestPowerNonHuman is the greatest power among the
	// non-Human creatures its controller controls.
	DrawCountGreatestPowerNonHuman DrawCount = "greatest_power_non_human"
	// DrawCountGreatestPower is the greatest power among the creatures
	// its controller controls (#6790: Garruk, Primal Hunter's −3).
	DrawCountGreatestPower DrawCount = "greatest_power"
	// DrawCountSacrificedPower is the power of the creature its cost
	// sacrifices (#6790: Greater Good). Only an activated row whose cost
	// sacrifices a creature declares it; a reader counts it from the
	// move's sacrifice pick.
	DrawCountSacrificedPower DrawCount = "sacrificed_power"
	// DrawCountCreaturesWithPlusOneCounter counts the creatures its
	// controller controls with a +1/+1 counter on them (#6655:
	// Armorcraft Judge's "draw a card for each creature you control with
	// a +1/+1 counter on it").
	DrawCountCreaturesWithPlusOneCounter DrawCount = "creatures_with_plus_one_counter"
	// DrawCountOpponentsLostLife counts its controller's opponents who
	// lost life this turn (#7620: Kaito, Bane of Nightmares' 0).
	DrawCountOpponentsLostLife DrawCount = "opponents_lost_life"
	// DrawCountSubtypeYouControl counts the permanents its controller
	// controls with Purpose.DrawCountSubtype (#8385: Champion of Dusk's
	// "where X is the number of Vampires you control", itself among them
	// once it has entered).
	DrawCountSubtypeYouControl DrawCount = "subtype_you_control"
	// DrawCountOneAndOtherInstantsSorceries is one card plus one for each
	// other instant and sorcery spell its controller has cast this turn
	// (#10226: Lock and Load). A reader counts the casts as the spell
	// resolves, so one still on the stack grows with every later cast.
	DrawCountOneAndOtherInstantsSorceries DrawCount = "one_and_other_instants_sorceries"
)

// MillCount is Purpose.EachOpponentMillsCounted: what a counted mill of
// each opponent counts (#7655).
type MillCount string

const (
	// MillCountTheirHand counts the cards in the milled opponent's own
	// hand: Folio of Fancies.
	MillCountTheirHand MillCount = "cards_in_their_hand"
	// MillCountYourHand counts the cards in its controller's hand: The
	// Water Crystal.
	MillCountYourHand MillCount = "cards_in_your_hand"
	// MillCountSourcePower counts its source's power: The Sabertooth
	// Wizard's self-mill on attacking (Purpose.SelfMillsCounted, #8706).
	MillCountSourcePower MillCount = "source_power"
	// MillCountTwiceCastX counts twice the X its source was cast with:
	// The Master of Keys' self-mill on entering (Purpose.SelfMillsCounted,
	// #10208). A copy or a put onto the battlefield has X = 0.
	MillCountTwiceCastX MillCount = "twice_cast_x"
)

// ManaCount is Purpose.ManaCounted: what a counted ritual counts (#7242).
type ManaCount string

const (
	// ManaCountCreatures counts the creatures its controller controls.
	ManaCountCreatures ManaCount = "creatures"
	// ManaCountCreatureCardsInYourGraveyard counts the creature cards in
	// its controller's graveyard (Songs of the Damned).
	ManaCountCreatureCardsInYourGraveyard ManaCount = "creature_cards_in_your_graveyard"
	// ManaCountCreaturesOfSubtype counts the creatures of
	// ManaCountSubtype on the battlefield, whoever controls them.
	ManaCountCreaturesOfSubtype ManaCount = "creatures_of_subtype"
)

// TappedEntries is Purpose.UntapsTappedEntries: which of its controller's
// permanents entering tapped are untapped at once (#7631).
type TappedEntries string

const (
	// TappedEntriesPermanents is every permanent (Amulet of Vigor).
	TappedEntriesPermanents TappedEntries = "permanents"
	// TappedEntriesLands is lands only (Horizon Explorer).
	TappedEntriesLands TappedEntries = "lands"
)

// LifeLossCount is Purpose.LoseLifeEachOpponentCounted: what a counted
// life loss counts (#7631).
type LifeLossCount string

const (
	// LifeLossCountCreatureCardsInYourGraveyard counts the creature cards
	// in its controller's graveyard (Black Widow, Daring Operative).
	LifeLossCountCreatureCardsInYourGraveyard LifeLossCount = "creature_cards_in_your_graveyard"
)

// Known reports whether c is one of the declared counts.
func (c LifeLossCount) Known() bool { return c == LifeLossCountCreatureCardsInYourGraveyard }

// AuraPurpose is Purpose.Aura: what an Aura does to what it enchants.
type AuraPurpose string

const (
	// AuraBenefit helps its host: a pump, a keyword, protection. A bot
	// enchants its own permanent with it.
	AuraBenefit AuraPurpose = "benefit"
	// AuraHarm hurts its host: Pacifism, Arrest. A bot enchants an
	// opponent's permanent with it.
	AuraHarm AuraPurpose = "harm"
)

// TargetPurposes is a statement's target entries (Purpose.Targets), at
// most one per clause.
type TargetPurposes []TargetPurpose

// TapEffect is what a clause that only taps does to its picked permanent
// (TargetPurpose.Taps). The empty value is none.
type TapEffect string

const (
	// TapEffectTap taps it: "Tap target creature."
	TapEffectTap TapEffect = "tap"
	// TapEffectTapOrUntap taps or untaps it, as its controller chooses:
	// "You may tap or untap target permanent."
	TapEffectTapOrUntap TapEffect = "tap_or_untap"
)

// TargetPurpose is what a spell or an ability does to the target chosen
// for one of its clauses, as printed amounts. A player amount (draws,
// discards, tokens, life gained or lost) is that player's; Damage is
// dealt to whatever the clause's pick is, player or permanent.
type TargetPurpose struct {
	// Slot is the target clause's index in its statement (CR 601.2c:
	// one clause per instance of the word "target"), the slot a move's
	// target names.
	Slot int
	// Draws is the cards the target player draws: Sign in Blood 2.
	Draws int
	// DrawsIsX is set when the target player draws the spell's or
	// ability's X (#7959: Blue Sun's Zenith's "target player draws X
	// cards"). Draws is then zero, and a reader takes the X the move
	// names, as DamageIsX does.
	DrawsIsX bool
	// ExtraTurns is the extra turns the target player takes after this
	// one (CR 500.7): Time Warp 1, Time Stretch 2. Whoever the move
	// aims it at takes them, so a bot aims it at itself (ADR 0188
	// Decision 10, #3566).
	ExtraTurns int
	// Discards is the cards the target player discards on resolution:
	// Prismari Command's loot 2.
	Discards int
	// Tokens is the tokens the target player creates: Prismari
	// Command's Treasure 1.
	Tokens int
	// LifeGain is the life the target player gains.
	LifeGain int
	// LifeGainPerX is the life the target player gains for each point of
	// the spell's or ability's X (#9157): Stream of Life's "target player
	// gains X life" 1, Heliod's Intervention's "twice X life" 2. LifeGain
	// is then zero, and a reader takes the X the move names.
	LifeGainPerX int
	// LifeGainPerCreature is the life the target player gains for each
	// creature on the battlefield, whoever controls it, counted at
	// resolution (#9157): Congregate 2. LifeGain is then zero, and a
	// reader counts from the view.
	LifeGainPerCreature int
	// UntapsBasics is set when the target player untaps all basic lands
	// they control (#9157: Early Harvest). It is worth the mana those
	// lands make again.
	UntapsBasics bool
	// LifeLoss is the life the target player loses: Sign in Blood 2.
	// Damage is not here; it is Damage.
	LifeLoss int
	// LifeLossPerControlled makes the life the target player loses an
	// amount counted at resolution (#7584): 1 for each permanent of this
	// lowercase subtype its controller controls ("spider" on Ishkanah,
	// Grafwidow). LifeLoss is then zero, and a reader counts from the view,
	// as it does for Purpose.TokensPerControlled.
	LifeLossPerControlled string
	// Damage is the damage dealt to the target: Lightning Bolt 3.
	Damage int
	// DamageIsX is set when the damage dealt to the target is the
	// spell's or ability's X (#1944: Chandra, Awakened Inferno's −X).
	// Damage is then zero, and a reader takes the X the move names, as
	// Sweep.AmountIsX does.
	DamageIsX bool
	// DamageDividedEvenly is set beside DamageIsX when the X is divided
	// evenly, rounded down, among every target the move names (#7960:
	// Fireball's "X damage divided evenly, rounded down, among any number
	// of targets"). Each target then takes X divided by the number of
	// targets, and nothing at all when there are more targets than X.
	DamageDividedEvenly bool
	// DamagePerTapped is the damage dealt to the target for each
	// permanent the spell's "tap any number of untapped creatures" cost
	// tapped (#3961): Burn at the Stake's "three times the number of
	// creatures tapped this way" is 3. Damage is then zero, and a reader
	// multiplies by the count the move names on teamwork_ids, as it
	// reads DamageIsX's X.
	DamagePerTapped int
	// DamageIsCastMV is set when the damage dealt to the target is the
	// mana value of the spell whose cast triggered the ability (#7213:
	// Kaervek the Merciless's "damage equal to that spell's mana
	// value"). Damage is then zero, and a reader takes the mana value of
	// the spell on the stack the trigger answers.
	DamageIsCastMV bool
	// DamageKicked is the damage dealt to the target instead of Damage
	// when the spell's kicker is paid (#7780): Burst Lightning's "it
	// deals 4 damage instead" is Damage 2, DamageKicked 4. Declared on
	// the card slot of a card with exactly one optional cost, a kicker,
	// beside a smaller Damage; a reader takes it on a cast that names
	// the kicker, and Damage on any other.
	DamageKicked int
	// DamageIsEnteredPower is set when the damage dealt to the target is
	// the power of the creature whose entering triggered the ability
	// (#6719: Pyrogoyf, Warstorm Surge). Damage is then zero.
	DamageIsEnteredPower bool
	// DamageIsEventAmount is set when the damage dealt to the target is
	// the amount of the event that triggered the ability (#9418): Boros
	// Reckoner's "whenever this creature is dealt damage, it deals that
	// much damage to any target". Only the prompt knows the number, so its
	// view carries it (PickTargetDamageForEffect). Declared only on a
	// triggered row, and with no other damage on the slot.
	DamageIsEventAmount bool
	// Returns is what the target's CONTROLLER is given when the spell
	// or ability removes the target (#2679): Rapid Hybridization's 3/3
	// Frog Lizard, Swords to Plowshares' life, Path to Exile's basic
	// land. Declared on a clause that targets a permanent; the zero
	// value is "nothing comes back".
	Returns TargetReturn
	// Reanimates is set when the spell puts the picked graveyard card
	// onto the battlefield under the caster's control, whoever owns the
	// graveyard (#3161): Reanimate, Animate Dead, Zombify. The bot prices
	// the pick as the permanent it becomes, not as a card it would cast.
	Reanimates bool
	// LesserPower is set beside Reanimates when the picked creature card's
	// power must be less than the row's source's (#7331): Mirko, Obsessive
	// Theorist.
	LesserPower bool
	// ReanimatesForTurn is set beside Reanimates when the returned card
	// gains haste and is exiled at the beginning of the next end step
	// (#7901): Whip of Erebos's activation. The bot prices the pick as the
	// creature it is for one turn (its attack and its enters effect), as
	// unearth is priced, not as a permanent it keeps.
	ReanimatesForTurn bool
	// ReturnTerms is set beside Reanimates when the return comes with a
	// condition or a charge the plain flag does not say (#8543):
	// Victimize's sacrifice, Footsteps of the Goryo's end step. Nil is an
	// unconditional return the caster keeps. A reader that does not know
	// the terms must not count the return.
	ReturnTerms *ReturnTerms
	// Exiles is set when the spell or ability exiles the picked card from
	// its graveyard (#4559): Lion Sash and Scavenging Ooze. The bot prices
	// the pick by what the exile takes away, not as a card it could use:
	// a card of its own is one its graveyard plans lose, an opponent's is
	// one their recursion loses.
	Exiles bool
	// ExileGrows is the card type an exiled pick must have for the effect
	// to put a +1/+1 counter on its source: "permanent" (Lion Sash) or
	// "creature" (Scavenging Ooze). Declared only beside Exiles; empty
	// when the exile grows nothing.
	ExileGrows string
	// ExileCounterAt is the mana value an exiled pick must reach for the
	// effect to put a +1/+1 counter on the token it makes (#6763):
	// Summoner's Sending's Spirit, 4. Declared only beside Exiles; zero
	// when the pick's mana value changes nothing.
	ExileCounterAt int
	// ExileLends is set when the exiled pick's activated abilities are lent
	// to permanents of the controller's for as long as it stays exiled
	// (ADR 0155, #7588): Hazel's Brewmaster's Foods, Myr Welder itself. It
	// says which picks lend and which permanents gain, so a reader can see
	// that an exiled Walking Ballista gives every Food its abilities. The
	// engine's borrow does the lending; this only says so. Declared only
	// beside Exiles, on a card with a borrowing Static. A pointer so
	// TargetPurpose stays comparable.
	ExileLends *ExileLends
	// UntilEndOfTurn says which way a change the clause makes to the
	// target PERMANENT cuts for that permanent's controller, when the
	// whole change ends with the turn (#4302). "Another target creature
	// gains lifelink until end of turn" (Heliod, Sun-Crowned) and "target
	// creature gets +2/+2 until end of turn" are TargetBenefit; "target
	// creature gets -2/-2 until end of turn" is TargetHarm. Nothing else
	// on the wire tells the two apart, so the bot priced every opposing
	// pick as removal and gave an opponent's creature lifelink. The zero
	// value is "not declared", which keeps that price.
	//
	// A spell declares it too (#4312): Giant Growth's +3/+3, Dismember's
	// -5/-5. A lasting part that helps the same target as well (Beast
	// Mode's teamwork counter, Monstrous Rage's Role) does not stop a
	// benefit being declared; it is left unpriced, so the price is a
	// floor. A change that is partly a harm and partly a benefit, or
	// whose direction is chosen at resolution, declares nothing, except
	// a printed +N/-M, which is a harm whose point is the toughness it
	// takes (#7086: Eldrazi Confluence's +3/-3).
	UntilEndOfTurn TargetEffect
	// Pump is what the change is, when it is printed in amounts: the
	// power and toughness it adds (negative for a harm's -N/-N), the
	// keywords a benefit grants, lowercase as the wire's `abilities`
	// spells them ("protection" for protection from a quality chosen at
	// resolution), and "can't be blocked this turn" (#4312). A harm's
	// "can't block this turn" is Pump.CantBlock (#4977). Nil for an
	// amount counted at resolution (+X/+X) with nothing else printed.
	// Declared only beside UntilEndOfTurn, or beside a Lasting benefit for
	// the +1/+1 and keyword counters it puts on the pick (#8250, Gift of
	// the Viper). A pointer so TargetPurpose stays comparable.
	Pump *Pump
	// PumpPowerIsX and PumpToughnessIsX are set when the power, or the
	// toughness, a benefit until end of turn adds is the spell's or
	// ability's announced X (#4976): Tyvar's Stand's "+X/+X" sets both,
	// Hatred's "+X/+0" the power alone. Pump then prints no amount on
	// that side, and a reader adds the X the move names, as it reads
	// DamageIsX. An X counted at resolution ("where X is the number of
	// Elves") is not this, and declares nothing. Declared only beside a
	// TargetBenefit.
	PumpPowerIsX     bool
	PumpToughnessIsX bool
	// PumpToughnessIsMinusX is set when the toughness a benefit until end
	// of turn changes by is minus the announced X (#10157): Chatterfang,
	// Squirrel General's "target creature gets +X/-X" sets it beside
	// PumpPowerIsX. Pump then prints no toughness. The entry stays a
	// benefit, as its +X side is; a reader that sees the -X kill an
	// opposing pick reads that pick as a harm. Declared only beside a
	// TargetBenefit, and never beside PumpToughnessIsX.
	PumpToughnessIsMinusX bool
	// Lasting is which way a change to the picked permanent that does
	// not end with the turn cuts for its controller (#6757): a counter
	// that helps (Omo, Queen of Vesuva's everything counter, a +1/+1
	// counter), a type or an ability it keeps. TargetBenefit tells a bot
	// that an opponent's item aimed at its creature is not removal, which
	// nothing else on the wire says of a trigger that declares no damage.
	// The zero value is "not declared". A change that also removes,
	// damages or exiles the target declares nothing here.
	Lasting TargetEffect
	// CountersPerControlled makes the +1/+1 counters a Lasting benefit
	// puts on the pick an amount counted at resolution (#8447): one for
	// each permanent of this lowercase type or subtype the spell's or
	// ability's controller controls ("land" on Will of the Sultai's "Put X
	// +1/+1 counters on target creature, where X is the number of lands
	// you control"). A reader counts from the view, as it does for
	// LifeLossPerControlled. Declared only beside a Lasting benefit.
	CountersPerControlled string
	// Bites is set when the picked creature deals damage equal to its
	// power to the move's picks in the other slots (#6700): Bite Down's
	// "target creature you control deals damage equal to its power to
	// target creature or planeswalker you don't control". The creature
	// is the damage's source, so its protection, deathtouch
	// and power decide what the other pick takes, and a recipient with
	// protection from creatures takes nothing (CR 702.16e). Declared on
	// the biter's slot; the biter itself is not harmed.
	Bites bool
	// BiterCounters is how many +1/+1 counters the biter gets before it
	// bites (#8308): Archdruid's Charm's and Felling Blow's "put a +1/+1
	// counter on target creature you control. It deals damage equal to its
	// power to target creature you don't control" is 1, so the bite reads
	// the grown power. Only beside Bites.
	BiterCounters int
	// PhasesOut is set when the clause phases its picked permanent out
	// (CR 702.26): Teferi, Master of Time's "−3: Target creature you don't
	// control phases out." The permanent is treated as though it does not
	// exist until it phases in during its controller's next untap step
	// (CR 702.26a, 702.26b), so a reader prices the pick by the turns it
	// is gone, not as removal (#6788). Declared only on a clause that can
	// pick a permanent, and on no other change to the same pick.
	PhasesOut bool
	// Flickers is set when the clause exiles its picked permanent and
	// returns it to the battlefield (#7086): Eldrazi Confluence's "Exile
	// target nonland permanent, then return it to the battlefield tapped
	// under its owner's control". It comes back as a new object
	// (CR 400.7), so only a token, which can't come back (CR 111.7), is
	// removed; a reader prices any other pick as the permanent kept.
	// Declared only on a clause that can pick a permanent, and on no
	// other change to the same pick.
	Flickers bool
	// MakesTokenCopy is set when the clause creates a token for the row's
	// controller that is a copy of its picked permanent and nothing else
	// (CR 707.2, #7575): Stolen Identity. The copy is legendary when the
	// permanent is, so a reader can see that the legend rule (CR 704.5j)
	// takes it from a player who already has one. The red "copy with
	// haste" spells (Heat Shimmer, Electroduplicate, Twinflame, #8072)
	// declare it too: their exception only adds haste, an end-step
	// sacrifice or exile, or the artifact type, and the legend rule takes
	// the copy at once. So does Aggressive Biomancy, whose copies only gain
	// an ability. Any other exception ("except it isn't legendary",
	// "except it's a 1/1 green Frog") does not declare it. Declared only on a
	// clause that can pick a permanent, and on no other change to the same
	// pick.
	MakesTokenCopy bool
	// FlickersLater is set when the clause exiles its picked permanent
	// and returns it to the battlefield at a later step, not at once
	// (#7877): The Eternal Wanderer's "+1: Exile up to one target
	// artifact or creature. Return that card to the battlefield under its
	// owner's control at the beginning of that player's next end step."
	// Until it returns the permanent can't attack or block and its
	// abilities are off; a token never comes back (CR 111.7). A reader
	// prices the pick by the turns it is gone, and a token as removal.
	// Declared only on a clause that can pick a permanent, and on no
	// other change to the same pick (Flickers included).
	FlickersLater bool
	// Taps is set when all the clause does to its picked permanent is tap
	// it, or tap or untap it (#7627): Gustcloak Cavalier's "you may tap
	// target creature", Merrow Reejerey's "you may tap or untap target
	// permanent". The permanent untaps in its controller's next untap
	// step (CR 502.3), so a reader prices the pick by what the tap stops
	// until then, not as removal. What the effect does besides, to its
	// source or to a player, is not part of it. Declared only on a clause
	// that can pick a permanent, and on no other change to the same pick.
	Taps TapEffect
	// Sacrifices is set when the clause's picked player sacrifices one
	// permanent of their choice of this kind (#7629): Archon of Cruelty's
	// "target opponent sacrifices a creature or planeswalker of their
	// choice" is "creature or planeswalker". A reader prices the player by
	// the permanent that costs them least. The other amounts of the entry
	// (Discards, LifeLoss) are given to the same player. Declared only on
	// a clause that can pick a player.
	Sacrifices string
	// Copies is set when the clause copies the picked spell or ability on
	// the stack for the row's controller (CR 707.10): Stella Lee's "Copy
	// target instant or sorcery spell you control", Twincast, Strionic
	// Resonator's "Copy target triggered ability you control". A reader
	// prices the pick by what the copy does, not as a counter of it
	// (#6758, #6667). Declared only on a clause that picks from the stack.
	Copies bool
	// Animates is set when the clause makes the picked permanent a
	// creature until end of turn with Pump's power and toughness as its
	// own and Pump's keywords (#6665): Llanowar Loamspeaker's "target
	// land you control becomes a 3/3 Elemental creature with haste".
	// Pump then carries the new creature's size, not an addition to one.
	// Declared only beside UntilEndOfTurn "benefit" and a Pump with a
	// size, on a clause that picks a permanent.
	Animates bool
	// Redirects is set when the clause changes the targets of the picked
	// spell or ability (CR 115.7): Deflecting Swat's "you may choose new
	// targets for target spell or ability". A reader prices the pick by
	// what moving its targets is worth, not as a counter of it: nothing
	// for an item with no targets (#6764). Declared only on a clause that
	// picks from the stack.
	Redirects bool
	// Counters is set when the clause counters the picked spell or
	// ability (CR 701.6a) and does nothing else to it: Counterspell's
	// "counter target spell", Mana Leak's "counter target spell unless
	// its controller pays {3}". A rider that is not done to the pick
	// (Arcane Denial's draws, Dissolve's scry) does not stop it. Unset on
	// a clause that returns, exiles, copies or redirects its pick (Unsubstantiate,
	// Mindbreak Trap): that still does something to a spell that can't be
	// countered. Smart auto-pass reads it (#7787): a counter whose every
	// pick can't be countered answers nothing. Declared only on a clause
	// that picks from the stack.
	Counters bool
	// Threatens is set when the clause gives the row's controller control
	// of the picked permanent until end of turn, untaps it and gives it
	// haste (#7025, #7118): Act of Treason, Coercive Recruiter. A reader
	// prices the pick by what it does for that player this turn, not as
	// removal. Declared only on a clause that picks a permanent.
	Threatens bool
	// Goads is set when the clause's whole effect on the picked creature is
	// to goad it, suspect it, or both (CR 701.15, 701.60; #9789): Nelly
	// Borca's "suspect target creature, then goad all suspected
	// creatures". The creature stays, under its controller: a reader does
	// not count the pick as removal. Declared only on a clause that picks a
	// creature.
	Goads bool
	// ToHand is set when the clause puts the picked graveyard card, or a
	// duplicate of it, into the row's controller's hand (#7071): Bind to
	// Secrecy's second mode. A reader
	// prices the pick by what the card is worth in that player's hand,
	// whoever owns the graveyard. Declared only on a clause that picks a
	// card in a graveyard.
	ToHand bool
	// ReturnsWithinExperience is set when the clause puts the picked
	// graveyard card onto the battlefield if its mana value is at most the
	// number of experience counters the row's controller has, and into
	// their hand otherwise (#6699): Meren of Clan Nel Toth. Declared only
	// on a clause that picks a card in a graveyard.
	ReturnsWithinExperience bool
	// CastsFree is set when the row's controller may cast the picked
	// graveyard card as the ability resolves, without paying its mana
	// cost (#6699): Diluvian Primordial. Declared only on a clause that
	// picks a card in a graveyard.
	CastsFree bool
	// CastsThisTurn is set when the row's controller may cast the picked
	// graveyard card this turn, paying for it (#6699): Dire Fleet
	// Daredevil. Declared only on a clause that picks a card in a
	// graveyard.
	CastsThisTurn bool
}

// ReturnTerms is TargetPurpose.ReturnTerms (#8543): what a declared
// reanimation asks for, or takes back, beside putting the picked card
// onto the battlefield. Each field is the printed clause; the zero value
// of a field is "the card does not say so".
type ReturnTerms struct {
	// Cards is the exact number of cards the clause names, when that is
	// more than one: Victimize's "choose two target creature cards" is 2,
	// and it can't be cast with fewer (CR 601.2c). An "up to" clause
	// leaves it out.
	Cards int
	// SacrificesCreature: the return happens only if its controller
	// sacrifices a creature as the spell resolves (Victimize). It is not a
	// cost: the spell can be cast with no creature and then does nothing.
	SacrificesCreature bool
	// Tapped: the returned cards enter tapped (Victimize).
	Tapped bool
	// SacrificedAtEndStep: the returned creature is sacrificed at the
	// beginning of the next end step and gains no haste (Footsteps of the
	// Goryo). ReanimatesForTurn is the other one-turn return, with haste
	// and an exile.
	SacrificedAtEndStep bool
	// OffMainBlight: outside its controller's own main phase the spell
	// then blights this much (CR 701.68a), the returned creature among the
	// choices (Dose of Dawnglow 2).
	OffMainBlight int
	// MaxManaValue is the greatest mana value a card the clause names may
	// have (Proclamation of Rebirth 1). Zero is no limit.
	MaxManaValue int
	// KickedGainsLife is set beside Purpose.LosesLifeTargetManaValue when a
	// cast that pays the card's one kicker gains its controller that much
	// life instead (Sheoldred's Restoration).
	KickedGainsLife bool
	// SpentColor is the colour letter ("B") whose mana must be spent to
	// cast the spell for the return to happen (#8937): Torrent of
	// Souls' "if {B} was spent to cast this spell", which a hybrid
	// {B/R} paid with red does not meet. Empty is no such condition.
	SpentColor string
}

// What Purpose.SizeCounts names (#6699): the permanents of a kind its
// controller controls, or the creature cards in its controller's
// graveyard (#7730) or in every player's.
const (
	SizeCountsLands                 = "land"
	SizeCountsArtifacts             = "artifact"
	SizeCountsGraveyardCreatures    = "graveyard_creature"
	SizeCountsAllGraveyardCreatures = "all_graveyards_creature"
	// SizeCountsHand is the cards in its controller's hand (#7617).
	SizeCountsHand = "hand"
	// SizeCountsLandsAndGraveyardLands is the lands its controller
	// controls plus the land cards in its controller's graveyard (#8292:
	// Multani, Yavimaya's Avatar).
	SizeCountsLandsAndGraveyardLands = "land_and_graveyard_land"
)

// MovesGraveyardCard reports whether the entry says where a picked
// graveyard card goes: the battlefield, a hand, or a cast.
func (t TargetPurpose) MovesGraveyardCard() bool {
	return t.Reanimates || t.ToHand || t.ReturnsWithinExperience || t.CastsFree || t.CastsThisTurn
}

// FreePlayFromSource is Purpose.FreePlayExiled for the cards exiled with
// the row's own source.
const FreePlayFromSource = "source"

// TargetEffect is TargetPurpose.UntilEndOfTurn and TargetPurpose.Lasting:
// which way a change cuts for the target's controller (#4302, #6757).
type TargetEffect string

const (
	// TargetBenefit helps the target: a pump, a keyword, protection,
	// "can't be blocked". A bot aims it at its own permanent.
	TargetBenefit TargetEffect = "benefit"
	// TargetHarm hurts the target: -N/-N, "can't block", "loses all
	// abilities". A bot aims it at an opponent's permanent.
	TargetHarm TargetEffect = "harm"
)

// The card types TargetPurpose.ExileGrows names (#4559).
const (
	// ExileGrowsPermanent: an artifact, battle, creature, enchantment,
	// land or planeswalker card (CR 110.4, as Card.IsPermanent reads it).
	// Lion Sash.
	ExileGrowsPermanent = "permanent"
	// ExileGrowsCreature: a creature card. Scavenging Ooze.
	ExileGrowsCreature = "creature"
)

// ExileLends is TargetPurpose.ExileLends (#7588): whose abilities an exile
// from a graveyard lends, and to what.
type ExileLends struct {
	// Cards is the card type a pick must have to lend ("creature", "land"),
	// or "" when every card the clause picks lends (Myr Welder).
	Cards string
	// To is which permanents gain the abilities, an ExileLendsTo value.
	To string
	// New is how many more such permanents the same effect makes: the Food
	// Hazel's Brewmaster creates, the creature Agatha's Soul Cauldron puts
	// its counter on.
	New int
}

// The permanents ExileLends.To names, all of them the controller's.
const (
	// ExileLendsToSource: the exiling permanent itself. Myr Welder.
	ExileLendsToSource = "source"
	// ExileLendsToFoods: Hazel's Brewmaster.
	ExileLendsToFoods = "foods"
	// ExileLendsToCreatures: Steward of the Harvest.
	ExileLendsToCreatures = "creatures"
	// ExileLendsToCountered: creatures with a +1/+1 counter. Agatha's Soul
	// Cauldron.
	ExileLendsToCountered = "countered_creatures"
)

// TargetReturn is what a removal spell hands the controller of the
// permanent it removes, as printed amounts (#2679). A removal that
// gives back a creature token, life or a land is worth less than the
// same removal without it, and the bot cannot read which is which
// without it: the gift is a closure in the card file.
type TargetReturn struct {
	// CreatureTokens is the creature tokens the target's controller
	// creates: Rapid Hybridization, Pongify, Beast Within and Generous
	// Gift 1, Stroke of Midnight 1.
	CreatureTokens int
	// TokenPower and TokenToughness are each such token's printed
	// power and toughness: 3/3 for the four above, 1/1 for Stroke of
	// Midnight.
	TokenPower     int
	TokenToughness int
	// LifeEqualToPower is set when the target's controller gains life
	// equal to the target's power: Swords to Plowshares. The amount is
	// counted at resolution, so it is a flag rather than a number; the
	// reader takes the power the target shows.
	LifeEqualToPower bool
	// Lands is the land cards the target's controller may put onto the
	// battlefield: Path to Exile and Assassin's Trophy 1.
	Lands int
	// LandsUntapped is how many of those Lands enter untapped:
	// Assassin's Trophy 1, Path to Exile 0. Never more than Lands.
	LandsUntapped int
	// FaceDown is the face-down 2/2 creatures the target's controller
	// puts onto the battlefield: Reality Shift's manifest and Unwanted
	// Remake's manifest dread 1 (#6724). Not tokens, so CreatureTokens
	// does not count them.
	FaceDown int
	// Draws is the cards the target's controller draws for it: Arcane
	// Denial's two, at the next upkeep, for the spell it counters
	// (#7977), as a sweep's SweepReturn.Draws.
	Draws int
	// Treasures is the Treasure tokens the target's controller creates:
	// An Offer You Can't Refuse's two for the spell it counters (#7977).
	Treasures int
}

// IsZero reports whether nothing comes back.
func (r TargetReturn) IsZero() bool { return r == TargetReturn{} }

// IsZero reports whether the entry says nothing about its target.
func (t TargetPurpose) IsZero() bool {
	return !t.HasPlayerAmount() && t.Damage == 0 && !t.DamageIsX && t.DamagePerTapped == 0 && !t.DamageIsCastMV && !t.DamageIsEnteredPower && !t.DamageIsEventAmount && t.Returns.IsZero() && !t.Reanimates &&
		!t.Exiles && t.ExileGrows == "" && t.ExileCounterAt == 0 && t.ExileLends == nil && t.UntilEndOfTurn == "" && t.Pump == nil &&
		!t.PumpPowerIsX && !t.PumpToughnessIsX && !t.PumpToughnessIsMinusX && t.Lasting == "" && t.CountersPerControlled == "" && !t.Bites && t.BiterCounters == 0 && !t.PhasesOut && !t.Flickers && !t.FlickersLater && !t.MakesTokenCopy && t.Taps == "" && t.Sacrifices == "" && !t.Copies && !t.Animates && !t.Redirects && !t.Counters && !t.Threatens && !t.Goads && !t.MovesGraveyardCard()
}

// HasPlayerAmount reports whether the entry names an amount only a
// player can be given: a draw, a discard, a token or a life change.
func (t TargetPurpose) HasPlayerAmount() bool {
	return t.Draws != 0 || t.DrawsIsX || t.Discards != 0 || t.Tokens != 0 || t.LifeGain != 0 || t.LifeGainPerX != 0 || t.LifeGainPerCreature != 0 || t.UntapsBasics || t.LifeLoss != 0 || t.LifeLossPerControlled != "" || t.ExtraTurns != 0
}

// ForTargets is the Purpose.Targets of these entries, nil for none.
// The card files' constructor:
//
//	Purpose: game.Purpose{Targets: game.ForTargets(
//		game.TargetPurpose{Slot: 0, Draws: 2, LifeLoss: 2})}
func ForTargets(ts ...TargetPurpose) *TargetPurposes {
	if len(ts) == 0 {
		return nil
	}
	out := TargetPurposes(append([]TargetPurpose(nil), ts...))
	return &out
}

// List is the entries, nil-safe.
func (tp *TargetPurposes) List() []TargetPurpose {
	if tp == nil {
		return nil
	}
	return *tp
}

// Pump is a self pump until end of turn (Purpose.Pump): the power and
// toughness it adds and the keywords it grants, lowercase as the wire's
// `abilities` spells them.
type Pump struct {
	Power     int
	Toughness int
	Keywords  []string
	// CantBeBlocked is "can't be blocked this turn" (#4312): Rogue's
	// Passage, Artful Dodge. Not a keyword, so not in Keywords; the bot
	// reads it as the `cant_be_blocked` restriction the creature will
	// have.
	CantBeBlocked bool
	// CantBlock is "can't block this turn" on a harm's target entry
	// (#4977): Daring Discovery, Untimely Malfunction's third mode. Not
	// removal, so a reader may price it by the attack it opens before
	// the defender's blocks, as the bot's opt-in PriceCantBlock does,
	// reading it as the `cant_block` restriction the creature will have.
	// Refused on a benefit and on a row's pump of its own source.
	CantBlock bool
	// OneOf is "gains your choice of reach, trample, or haste" (#7554,
	// Shifting Ceratops): beside the rest, the creature gains ONE of
	// these keywords, picked as the effect resolves (CR 608.2d). The
	// question then names each option's keyword (ChoiceOption.Grants).
	// Refused with fewer than two, on a harm and on a TeamPump.
	OneOf []string
}

// Saves is the permanents a `survive` or `protect` row covers besides, or
// instead of, its own source (Purpose.Saves). It names a class the way a
// Sweep does, so a reader asks the same question of a sweep and of the
// answer to it: is this permanent in the class?
type Saves struct {
	// Matches is the class of its controller's permanents the row covers
	// ("creatures" for Selfless Spirit). It is one of SweepMatches.
	Matches SweepMatch
	// Partial is set when the row covers only some of the Matches class
	// by a condition this type does not name: creature tokens, creatures
	// with counters, nontoken Vampires. Matches is then an upper bound.
	Partial bool
}

// DiscardPayoff says which discarded cards a triggered row pays on, and
// what it pays for EACH one, as printed amounts. The heuristic prices a
// discard of a matching card that much cheaper.
type DiscardPayoff struct {
	// Any is set when every card its controller discards pays ("a
	// card", "one or more cards").
	Any bool
	// Types, when Any is not set, are the card types and subtypes it
	// pays on, lowercase, as printed: Mary Read's "island", "pirate",
	// "vehicle". A card with any one of them on its type line matches.
	Types []string
	// Tokens is the tokens it creates for its controller per card:
	// Mary Read's tapped Treasure.
	Tokens int
	// Counters is the +1/+1 counters it puts on its source per card:
	// Marauding Mako's "that many".
	Counters int
	// DamageEachOpponent is the damage its source deals to each
	// opponent per card: Glint-Horn Buccaneer's 1.
	DamageEachOpponent int
	// Draws is the cards an activated row that makes its controller
	// discard draws on top of its own Draws when a matching card is
	// among the discarded, once however many match (#7242): Lord
	// Windgrace's "If a land card is discarded this way, draw an
	// additional card." 1. Refused off such a row, where it is the only
	// amount.
	Draws int
}

// What a triggered row does with a card its controller discards
// (Purpose.ExilesDiscard, #7242).
const (
	// ExilesDiscardMay: "you may exile that card from your graveyard"
	// (Currency Converter).
	ExilesDiscardMay = "may"
	// ExilesDiscardAlways: the card is exiled (Bag of Holding).
	ExilesDiscardAlways = "always"
)

// SacrificePayoff is what one optional sacrifice of a triggered row
// buys (#6984), as printed amounts: the reflexive "when you do" or the
// "if you do" that follows the permanent that really went.
type SacrificePayoff struct {
	// DamageAtPower: its source deals damage equal to the sacrificed
	// creature's power to any target (Ziatora, the Incinerator).
	DamageAtPower bool
	// DestroysNonland: destroy target nonland permanent (Skyfisher
	// Spider).
	DestroysNonland bool
	// DestroysCreatureOrPlaneswalker: destroy target creature or
	// planeswalker (#7081: Grist, the Hunger Tide's −2).
	DestroysCreatureOrPlaneswalker bool
	// Tokens is the tokens it creates for its controller (Ziatora's
	// three Treasures).
	Tokens int
	// TokenPower and TokenToughness are each token's printed power and
	// toughness, when every token is a creature with that one body, and
	// TokenKeywords its keyword abilities, comma separated and lowercase
	// (#9900: Angelic Aberration's 4/4 "flying,vigilance" Angel). Absent,
	// the tokens have no declared body. Set only with Tokens.
	TokenPower     int
	TokenToughness int
	TokenKeywords  string
	// Each: the row asks for any number of permanents and pays the payoff
	// once for each one sacrificed (#9900: Angelic Aberration's "sacrifice
	// any number of creatures … Create that many" Angels). Without it the
	// row asks for at most one.
	Each bool
	// Populate is how many times it populates (Promise of Aclazotz 1):
	// a copy of a creature token its controller controls.
	Populate int
	// Draws is the cards its controller draws.
	Draws int
	// SubtypeAnthemCounters is the counters it puts on its source when
	// the source gives creatures of AnthemSubtype +1/+1 for each one
	// (Chitterspitter's acorn counter, Squirrels).
	SubtypeAnthemCounters int
	// AnthemSubtype is the lowercase creature subtype that anthem
	// reaches. Set with SubtypeAnthemCounters, and only then.
	AnthemSubtype string
	// ReturnsTarget: the row's own target, a permanent card in its
	// controller's graveyard, returns to the battlefield (Spirit-Sister's
	// Call, data50).
	ReturnsTarget bool
	// Damage is the fixed damage its source deals (#7668: Cornered Crook
	// 3). Never set with DamageAtPower.
	Damage int
	// DamageTo narrows what Damage or DamageAtPower may be dealt to. Empty
	// is "any target".
	DamageTo SacrificeDamageTo
	// DestroysCreature: destroy target creature an opponent controls
	// (#7668: Cavalier of Night). Undercity Eliminator's exile declares
	// it too, which understates it: an exile also takes an
	// indestructible creature.
	DestroysCreature bool
	// Counters is the +1/+1 counters it puts on its source (#7668:
	// Harvester Troll 2). None when the source is what was sacrificed.
	Counters int
	// DrawsAtPower: its controller draws cards equal to the sacrificed
	// creature's power (#7804: Altar of the Wretched).
	DrawsAtPower bool
	// MillsAtPower: its controller mills cards equal to the sacrificed
	// creature's power (#7804: Altar of the Wretched, after its draw).
	MillsAtPower bool
	// Of is the class of permanent the row asks its controller to give up
	// (#8698: Yuma, Proud Protector's land). Required on a row that
	// declares Fires, whose event the bot prices before the prompt that
	// names the candidates exists. The source itself is never counted, so
	// "another creature" and "a creature" declare the same class.
	Of SacrificeClass
}

// SacrificeClass is what a SacrificePayoff's sacrifice takes (#8698).
type SacrificeClass string

const (
	// SacrificeOfLand is "a land": Yuma, Proud Protector.
	SacrificeOfLand SacrificeClass = "land"
	// SacrificeOfCreature is "another creature": Vampire Gourmand.
	SacrificeOfCreature SacrificeClass = "creature"
	// SacrificeOfArtifact is "an artifact": Benthic Criminologists.
	SacrificeOfArtifact SacrificeClass = "artifact"
	// SacrificeOfCreatureOrArtifact is "another creature or artifact":
	// Beetle-Headed Merchants.
	SacrificeOfCreatureOrArtifact SacrificeClass = "creature_or_artifact"
)

// Known reports whether c is one of the declared classes.
func (c SacrificeClass) Known() bool {
	switch c {
	case SacrificeOfLand, SacrificeOfCreature, SacrificeOfArtifact, SacrificeOfCreatureOrArtifact:
		return true
	}
	return false
}

// SacrificeDamageTo is what a SacrificePayoff's damage may be dealt to,
// when the card prints less than "any target" (#7668).
type SacrificeDamageTo string

const (
	// SacrificeDamageToCreature is "target creature": Bolg of the North.
	SacrificeDamageToCreature SacrificeDamageTo = "creature"
	// SacrificeDamageToOpponentOrPlaneswalker is "target opponent or
	// planeswalker": Fireblade Artist.
	SacrificeDamageToOpponentOrPlaneswalker SacrificeDamageTo = "opponent_or_planeswalker"
)

// LandfallPayoff is what a landfall row pays its controller for each
// land that enters under their control, as printed amounts (#3072). The
// heuristic prices a land the bot puts onto the battlefield that much
// higher. An amount counted at resolution ("a +1/+1 counter on each
// Plant you control") or one the land's own name or count decides
// ("if you control seven or more differently named lands") is not
// declared, as everywhere in Purpose.
type LandfallPayoff struct {
	// Draws is the cards its controller draws: Tatyova 1.
	Draws int
	// LifeGain is the life its controller gains: Tatyova and Courser of
	// Kruphix 1, Primeval Bounty 3.
	LifeGain int
	// Tokens is the tokens it creates for its controller: Tireless
	// Tracker's Clue, Tireless Provisioner's Treasure or Food,
	// Sporemound's Saproling, Rampaging Baloths' Beast 1.
	Tokens int
	// Mana is the mana it adds: Lotus Cobra 1, Omnath, Locus of the
	// Void 2. It empties at the end of the step (CR 106.4).
	Mana int
	// Counters is the +1/+1 counters it puts on its source: Undergrowth
	// Champion 1.
	Counters int
	// Energy is the energy counters its controller gets: Architect of
	// the Untamed 1, Nissa, Worldsoul Speaker 2 (ADR 0129).
	Energy int
	// DamageEachOpponent is the damage its source deals to each
	// opponent: Sabotender 1.
	DamageEachOpponent int
	// Mills is the cards its controller mills (#6696): Icetill Explorer
	// 1. Valakut Exploration's exile of its top card declares it too
	// (#6790): not a mill, but a card the library loses. Not a payoff the bot prices, but cards the library loses, which
	// a nearly empty library cannot spare.
	Mills int
	// MillsPlayable: the cards Mills counts are exiled and its controller
	// may play them (#7367): Valakut Exploration, whose card not played
	// is damage to each opponent at the end step. The library loses them,
	// but the bot keeps them as it keeps a card it draws.
	MillsPlayable bool
	// MillsOthers is the cards it mills from a player other than, or not
	// always, its controller (#7614): Hedron Crab's target player and
	// Ruin Crab's each opponent, 3. A payoff the bot gives no price, but
	// one a land played before the source loses.
	MillsOthers int
	// TeamCounters is the +1/+1 counters it puts on each creature its
	// controller controls of TeamSubtype, or on each creature it controls
	// when TeamSubtype is empty (#6658): Avenger of Zendikar 1 on each
	// Plant. The board it grows a land at a time is what a wipe or a
	// removal of the source denies.
	TeamCounters int
	// TeamSubtype is the creature subtype TeamCounters reaches ("Plant").
	TeamSubtype string
	// DoublesCounters: it doubles the +1/+1 counters on its source
	// (#7135): Mossborn Hydra. What one land pays is the counters its
	// source has then, which no printed amount says.
	DoublesCounters bool
	// Cost is the generic mana its controller may pay for each payout,
	// "you may pay {2}. If you do" (#7135): Seer's Sundial 2. The payout
	// is had only when the mana is there; declining costs nothing.
	Cost int
	// LandSubtype is the land subtype a land must have to trigger the
	// row, "whenever a Forest you control enters" (#7135): Titania,
	// Nature's Force "Forest". Empty for any land. Landfall rows only.
	LandSubtype string
	// CreatureSubtype is the creature subtype an entering creature must
	// have to trigger the row, "whenever another Pirate you control
	// enters" (#7317): Coercive Recruiter "Pirate". Empty for any
	// creature. Creature-enter rows only.
	CreatureSubtype string
	// TokenPower and TokenToughness are each token's printed power and
	// toughness, when every token it creates is a creature with that one
	// body (#7684): Omnath, Locus of Rage 5/5. Zero when the token is not
	// a creature (Tireless Tracker's Clue) or the board decides which one
	// it is (Scute Swarm, The Necrobloom); the bot then prices a token at
	// its flat token weight. Not an amount.
	TokenPower     int
	TokenToughness int
	// TokenKeywords is each such token's keyword abilities, comma
	// separated and lowercase ("flying": Emeria Angel's Bird).
	TokenKeywords string
	// TargetCounters is the +1/+1 counters it puts on one target
	// creature (#7724): Bristly Bill, Spine Sower 1. Counters is the
	// ones on its own source.
	TargetCounters int
	// QuestCounters is the quest counters it puts on its own source
	// (#8005): Earthbender Ascension 1. Each builds toward QuestThreshold.
	QuestCounters int
	// QuestThreshold is the quest counters its source needs for the
	// firing to put a +1/+1 counter on a target creature its controller
	// controls (#8005): Earthbender Ascension 4. Set with QuestCounters
	// only. A reader counts the source's counters from the view.
	QuestThreshold int
	// Proliferate is the times it proliferates (CR 701.34a): Evolution
	// Sage 1 (#9587). What one proliferate gives is the counters already
	// on the board, which no printed amount says.
	Proliferate int
}

// CreatureEnterPayoff is what a row pays its controller for each
// creature that enters under their control, in LandfallPayoff's units
// and with the same rules (#3165): printed amounts only, none counted at
// resolution. One that says no amount beside the row's own Targets pays
// what those entries declare: Coercive Recruiter's is {CreatureSubtype:
// "Pirate"} beside a target it Threatens (#7317).
type CreatureEnterPayoff LandfallPayoff

// CounterAnthem is Purpose.CounterAnthem (#6724): the counter kind one
// firing puts on the row's source, the count that switches the anthem
// on, and what the anthem gives each creature its controller controls.
// Printed amounts.
type CounterAnthem struct {
	Kind      string
	Threshold int
	Pump      Pump
}

// StandingGrant is Purpose.StandingGrant (#6724): what the permanent gives
// each creature its controller controls, the permanent itself included when
// it is a creature. Printed amounts.
type StandingGrant struct {
	Pump Pump
	// TokensOnly limits it to creature tokens (Echoing Assault).
	TokensOnly bool
	// OpponentsLoseFlying: the opponents' creatures lose flying and can't
	// have it (Archetype of Imagination).
	OpponentsLoseFlying bool
}

// OwnTurnAnimation is Purpose.OwnTurnAnimates (#10156): during its
// controller's turn, each non-Equipment artifact and non-Aura enchantment
// that controller controls with mana value MinManaValue or greater is a
// Power/Toughness creature with Keywords. Printed amounts; the base power
// and toughness are set in layer 7b, so a pump on the permanent still
// adds to them.
type OwnTurnAnimation struct {
	MinManaValue     int
	Power, Toughness int
	Keywords         []string
}

// CommanderGrant is Purpose.CommanderGrant (#8402, ADR 0251): what
// "Commander creatures you own have ..." gives each creature it reaches.
// Printed amounts. The granted ability is the creature's own, so "you" in
// it is whoever controls the creature.
type CommanderGrant struct {
	// Pump is what the creature itself gets for as long as the grant
	// stays: Criminal Past's menace.
	Pump Pump
	// Team is what the granted ability gives each creature the
	// commander's controller controls: Inspiring Leader's +2/+2 on
	// creature tokens.
	Team *StandingGrant
	// Does is what one firing of the granted trigger does, with Fires
	// saying how often: Tavern Brawler's {Fires: your_upkeep, Impulse: 1}.
	// Fires is empty only beside AsItEnters.
	Does *Purpose
	// AsItEnters: Does also fires, or only fires when Does has no Fires,
	// as the creature enters (Noble Heritage; Candlekeep Sage).
	AsItEnters bool
}

// SelfReturn is Purpose.SelfReturn (#7242): the zone a card returns itself
// to from its owner's graveyard (ZoneHand or ZoneBattlefield), and the
// whole price of one return: mana as a cost string, and life. Both are
// empty for a free one. An activated row repeats its mana cost here,
// because the view of a hand card carries no activation costs.
type SelfReturn struct {
	To   ZoneKind
	Mana string
	Life int
}

// DevotionGate is Purpose.CreatureAtDevotion (#6659): the colour letters
// of the devotion a God counts ("W", "BR") and the printed threshold.
type DevotionGate struct {
	Colors    string
	Threshold int
}

// ResolutionMana is Purpose.ResolutionMana: the mana a row adds on one
// numbered resolution of it this turn (#4980). Printed amounts, like
// every amount in a Purpose.
type ResolutionMana struct {
	// Resolution is which of the row's resolutions this turn adds it,
	// counting the one resolving: Soulbright Seeker's "the third time"
	// is 3.
	Resolution int
	// Mana is the mana it adds, as printed symbols: "{R}{R}{R}{R}". It
	// empties at the end of the step (CR 106.4).
	Mana string
}

// CastPayoff is what a row pays its controller for each spell of a kind
// its controller casts (#6610), as printed amounts.
type CastPayoff struct {
	// Spells is the kind of spell it pays on: CastPayoffNoncreature,
	// CastPayoffInstantOrSorcery, or "" for any spell.
	Spells string
	// MinManaValue is the least mana value a spell must have to pay:
	// Y'shtola, Night's Blessed's 3. Zero for any.
	MinManaValue int
	// DamageEachOpponent is the damage its source deals to each
	// opponent per cast: Kessig Flamebreather 1, Guttersnipe 2.
	DamageEachOpponent int
	// LoseLifeEachOpponent is the life each opponent loses per cast.
	LoseLifeEachOpponent int
	// FreeCast: each such cast may cast another spell without paying its
	// mana cost (#7622): Sunbird's Invocation.
	FreeCast bool
	// FromHand: it pays only on a spell cast from its controller's hand.
	FromHand bool
	// FirstEachTurn: it pays only on the first such spell its controller
	// casts each turn (#7895): Arcane Bombardment.
	FirstEachTurn bool
	// GraveyardCopy: each such cast exiles an instant or sorcery card at
	// random from its controller's graveyard, and its controller may
	// cast a copy of it without paying its mana cost (#7895): Arcane
	// Bombardment, which copies each card exiled with it so far.
	GraveyardCopy bool
	// Copies is how many copies of the cast spell one firing makes
	// (#9665): Swarm Intelligence 1, Double Vision 1 (with
	// FirstEachTurn). A copy is created, not cast (CR 707.10), so it pays
	// no other cast payoff.
	Copies int
	// CopiesEarlierCasts: one firing copies the spell once for each other
	// spell of its kind its controller cast before it this turn (#9665):
	// Thousand-Year Storm, the way storm copies (CR 702.40a).
	CopiesEarlierCasts bool
}

// The kinds of spell a CastPayoff pays on.
const (
	CastPayoffNoncreature      = "noncreature"
	CastPayoffInstantOrSorcery = "instant_or_sorcery"
	// CastSpellsLegendary is a you_cast row's legendary spells (#7080:
	// Bard Class 3). Purpose.CastSpells only; no CastPayoff pays on it.
	CastSpellsLegendary = "legendary"
	// CastSpellsTreasurePaid is a you_cast row's spells that mana from a
	// Treasure was spent to cast (#7080: Alchemist's Talent 3).
	// Purpose.CastSpells only; no CastPayoff pays on it.
	CastSpellsTreasurePaid = "treasure_paid"
)

// GraveyardReturn is Purpose.GraveyardReturn (#7080): up to Cards cards
// of Kind go from its controller's graveyard to the battlefield, or to
// the hand when ToHand is set. MaxPower, when above zero, is the most
// power a returned creature card may have (#7737: Reveillark's "power 2
// or less").
type GraveyardReturn struct {
	Kind     string
	Cards    int
	ToHand   bool
	MaxPower int
}

// The kinds of card a GraveyardReturn takes.
const (
	ReturnsCreature             = "creature"
	ReturnsArtifact             = "artifact"
	ReturnsInstantOrSorcery     = "instant_or_sorcery"
	ReturnsNoncreaturePermanent = "noncreature_nonland_permanent"
	// ReturnsAnyCard is any card (#7975: Den Protector's "return target
	// card from your graveyard to your hand" as it is turned face up).
	// Purpose.FaceUp only, to hand only.
	ReturnsAnyCard = "card"
	// The other kinds a you_cast row names (#6696). Purpose.CastSpells
	// only; no CastPayoff pays on them.
	CastSpellsArtifact    = "artifact"
	CastSpellsCreature    = "creature"
	CastSpellsEnchantment = "enchantment"
	// CastSpellsHistoric is an artifact, a legendary or a Saga (CR 700.6).
	CastSpellsHistoric = "historic"
	// CastSpellsColorlessCreature is a creature spell with no colour
	// (#7331): an artifact creature, an Eldrazi, or any card cast face
	// down (CR 708.2a).
	CastSpellsColorlessCreature = "colorless_creature"
)

// EntryPowerDamage is Purpose.EntryPowerDamage (#7381): the entering
// creatures that fire the row. The row's own source counts, unless Others.
type EntryPowerDamage struct {
	// Subtype is the creature type an entering creature needs, one
	// lowercase word ("lhurgoyf"); empty is any. The source itself fires
	// the row whatever its type ("this creature or another Lhurgoyf").
	Subtype string
	// Others: only another creature fires it (Terror of the Peaks).
	Others bool
}

// CopiesCreature is Purpose.CopiesCreature (#7381): the other creatures of
// its controller's the row can copy.
type CopiesCreature struct {
	// Nontoken: a nontoken creature only (Satya).
	Nontoken bool
	// Subtype is the creature type it needs, one lowercase word
	// ("villain", Loki, the Deceiver); empty is any.
	Subtype string
}

// GraveyardLeavePayoff is what a row does to each opponent when cards
// leave its controller's graveyard (#6767), as printed amounts.
type GraveyardLeavePayoff struct {
	// CreatureCards: only creature cards count, "a creature card leaves
	// your graveyard". Off, any card does.
	CreatureCards bool
	// OncePerBatch: "one or more cards leave", so cards leaving together
	// are one trigger (CR 603.2c). Off, each card is its own.
	OncePerBatch bool
	// DamageEachOpponent is the damage its source deals to each opponent
	// per trigger, LoseLifeEachOpponent the life each opponent loses.
	DamageEachOpponent   int
	LoseLifeEachOpponent int
}

// LifeGainPayoff is what a row pays its controller for each life-gain
// event of theirs, in LandfallPayoff's units and with the same rules
// (#4979): printed amounts only. Its LifeGain is always zero: a row that
// gained life whenever its controller gained life would trigger itself.
type LifeGainPayoff LandfallPayoff

// TargetPunish is what a "becomes the target of a spell or ability"
// trigger takes from a player (Purpose.TargetPunish, #9045). One of
// Damage, DamageSourcePower and LifeLoss is set.
type TargetPunish struct {
	// Damage is a printed amount of damage, DamageSourcePower damage equal
	// to the source's power as the trigger resolves (Giggling
	// Skitterspike), LifeLoss a printed life loss (Forsaken Wastes).
	Damage            int
	DamageSourcePower bool
	LifeLoss          int
	// Hits is who takes it.
	Hits TargetPunishHits
	// Watches is whose becoming a target fires it; the zero value is the
	// source itself.
	Watches TargetPunishWatch
	// SpellsOnly: "becomes the target of a spell". An ability that targets
	// it doesn't fire the row.
	SpellsOnly bool
	// OpponentsOnly: "of a spell or ability an opponent controls". The
	// row's controller targeting its own permanent doesn't fire it.
	OpponentsOnly bool
}

// TargetPunishHits is TargetPunish.Hits.
type TargetPunishHits string

const (
	// PunishTargeter is the controller of the spell or ability that did the
	// targeting (Bonecrusher Giant).
	PunishTargeter TargetPunishHits = "targeter"
	// PunishEachOpponent is each opponent of the row's controller, whoever
	// did the targeting (Giggling Skitterspike).
	PunishEachOpponent TargetPunishHits = "each_opponent"
	// PunishAnyTarget is any target the row's controller picks (Livewire
	// Lash).
	PunishAnyTarget TargetPunishHits = "any_target"
	// PunishController is the row's own controller (Tethered Skirge).
	PunishController TargetPunishHits = "controller"
)

// TargetPunishWatch is TargetPunish.Watches.
type TargetPunishWatch string

const (
	// PunishWatchesDragons is each Dragon the row's controller controls,
	// once per target (Thunderbreak Regent).
	PunishWatchesDragons TargetPunishWatch = "your_dragons"
	// PunishWatchesYours is the row's controller and each permanent they
	// control, once per spell or ability however many of them it targets
	// (Leyline of Combustion).
	PunishWatchesYours TargetPunishWatch = "you_or_your_permanents"
)

// SpellCountedMV is Purpose.CountersManaValue: where the mana value a row
// counters is read (#9047).
type SpellCountedMV string

// CountersMVChargeCounters is the charge counters on the source (Chalice of
// the Void).
const CountersMVChargeCounters SpellCountedMV = "source_charge_counters"

// IsZero reports whether nothing is declared.
func (p Purpose) IsZero() bool {
	return p == Purpose{}
}

// PickedRemoval is a removal spell's untargeted pick (#6921): the class
// it picks from (a SweepMatch), how it removes the pick (a SweepHow that
// takes no amount), who picks, and whether only a permanent its
// controller doesn't control can be picked.
type PickedRemoval struct {
	Matches SweepMatch
	How     SweepHow
	// By is PickedByVote (each player votes, CR 701.38) or
	// PickedByController.
	By PickedBy
	// NotYours: "a permanent you don't control".
	NotYours bool
}

// IsZero reports whether no picked removal is declared.
func (r PickedRemoval) IsZero() bool { return r == PickedRemoval{} }

// PickedBy is who chooses a PickedRemoval's permanent.
type PickedBy string

const (
	// PickedByVote: each player votes for one (CR 701.38).
	PickedByVote PickedBy = "vote"
	// PickedByController: the spell's controller chooses one.
	PickedByController PickedBy = "controller"
)

// PickedBys is every PickedBy, for validation.
var PickedBys = []PickedBy{PickedByVote, PickedByController}

// Sweep describes a board wipe: which permanents it matches, how it
// removes them, and for damage or -N/-N, how much.
type Sweep struct {
	// Matches is the class of permanents it removes.
	Matches SweepMatch
	// How is how it removes them.
	How SweepHow
	// Amount is the damage dealt or the N of -N/-N, for SweepDamage and
	// SweepMinus. Zero with AmountIsX.
	Amount int
	// AmountIsX is set when the amount is the spell's or ability's X
	// (Earthquake, Toxic Deluge, Crypt Rats). Amount is then zero, and
	// a reader takes the X the move names.
	AmountIsX bool
	// AmountCounted is set when the amount is a count taken as it
	// resolves, and names what is counted (#6703), as Purpose.DrawsCounted
	// does for a draw: SweepCountSubtypeYouControl for "where X is the
	// number of Vampires you control" (Olivia's Wrath) or "for each Swamp
	// you control" (Mutilate), SweepCountTargetPower for "it deals damage
	// equal to its power to each other creature" (Showstopping Surprise),
	// SweepCountArtifactCreaturesYouControl (Battle of Wolf 359) and
	// SweepCountDomain (Planar Despair). Amount is then what is added to
	// the count ("1 plus the number of basic land types", Drag to the
	// Bottom), usually zero, and AmountIsX is false: no X is announced.
	AmountCounted SweepCount
	// CountSubtype is the subtype SweepCountSubtypeYouControl counts
	// ("Vampire", "Swamp"), or several joined by commas, a permanent with
	// any of them counted once (Swarmyard Massacre's "Insect,Rat,Spider,
	// Squirrel", #7974). Empty for every other count.
	CountSubtype string
	// SparesSubtype names a subtype the sweep spares: Olivia's Wrath's
	// "each non-Vampire creature" spares "Vampire" (#6703), or several
	// joined by commas (Whelming Wave, #7974). A sweep that spares
	// nothing else then needs no Partial.
	SparesSubtype string
	// SparesChosenType is set when the sweep spares the creatures of the
	// creature type its controller chooses as it resolves: Kindred
	// Dominance's "destroy all creatures that aren't of the chosen type"
	// (#7756). Declared with Partial, which a reader that does not know
	// it still prices as an upper bound; one that does answers the
	// choose_creature_type prompt by what the type keeps.
	SparesChosenType bool
	// ByVote is set when the votes of a player vote decide whose
	// permanents are hit, one strike of Amount for each vote an opponent
	// of its controller received, to that player and to each permanent of
	// the class they control: Mob Verdict's "for each vote an opponent
	// received, Mob Verdict deals 2 damage to that player and each
	// creature that player controls" (#7777). Declared with OpponentsOnly
	// and Partial, which a reader that does not know it still prices as
	// an upper bound.
	ByVote bool
	// CombatOnly is set when the sweep hits only attacking or blocking
	// creatures: Brigid, Hero of Kinsbaile's "each attacking or blocking
	// creature target player controls". Declared with Partial. Smart
	// auto-pass reads it on a {T} row whose every target is a player
	// (#7758): the row answers only while another player's creature is in
	// combat.
	CombatOnly bool
	// SparesTarget is set when the sweep spares the creature it targets:
	// Showstopping Surprise's target "deals damage equal to its power to
	// each other creature" (#6703).
	SparesTarget bool
	// DamagesOpponents is set on a damage sweep that deals the same amount
	// to each opponent of its controller too (#7655): Chandra's Ignition's
	// "to each other creature and each opponent". Only for an amount that
	// is X or counted: a printed one is Purpose.DamageEachOpponent. A sweep
	// that hits each player, its controller included, doesn't set it.
	DamagesOpponents bool
	// DefendingPlayer is set on a self_attacks row's sweep that reaches
	// only what the defending player of that attack controls (Swathcutter
	// Giant, #7499). OpponentsOnly is set beside it. With it, the class
	// and SparesKeyword are the whole printed set, whatever Partial says:
	// Partial stays for a reader that knows neither.
	DefendingPlayer bool
	// SparesKeyword is a keyword whose holders the sweep spares: Scalding
	// Salamander's DefendingPlayer "each creature without flying" (#7499),
	// and since #8191 any sweep's, such as Earthquake's. Declared with
	// Partial, which a reader that does not know it still prices as an
	// upper bound; with it, Matches less the keyword's holders is the
	// whole printed set.
	SparesKeyword string
	// OnlyKeyword is a keyword the sweep's class must also have: it
	// removes only the permanents of Matches with it. Whiptongue
	// Hydra's and Whirlwind's "destroy all creatures with flying" are
	// creatures, OnlyKeyword "flying" (#8100). Declared with Partial,
	// which a reader that does not know it still prices as an upper
	// bound; with it, Matches and OnlyKeyword are the whole printed set.
	OnlyKeyword string
	// SparesCounter is a counter kind whose holders the sweep spares:
	// Oblivion Stone's "each nonland permanent without a fate counter on
	// it" is fate (#8368). Declared with Partial, which a reader that does
	// not know it still prices as an upper bound; with it, Matches less
	// the permanents with at least one such counter is the whole printed
	// set.
	SparesCounter string
	// OpponentsOnly is set when only permanents its controller's
	// opponents control are removed: "creatures your opponents
	// control", "you don't control", and "target player controls",
	// which is cast at an opponent.
	OpponentsOnly bool
	// MinX is the smallest announced X at which the sweep happens at all
	// (#8025): Martial Coup's and White Sun's Twilight's "If X is 5 or
	// more, destroy all other creatures" is MinX 5. Below it the spell
	// resolves without the sweep. Zero for a sweep with no such floor.
	MinX int
	// Partial is set when the printed sweep spares some permanents of
	// the Matches class by a condition this type does not name:
	// nonwhite, nontoken, without flying, power 4 or greater, with no
	// counters, of a chosen type. Matches is then an upper bound.
	Partial bool
	// KeepsOneOfEachType is set when each affected player chooses a
	// permanent they control of each permanent type and sacrifices the
	// rest (#3615 judged37: Liliana, Dreadhorde General's −9). It is
	// declared with How sacrifice, Matches all_permanents and Partial:
	// a reader that does not know it prices an upper bound, and one
	// that does keeps each player's best permanent of each type they
	// control (CR 110.4: artifact, battle, creature, enchantment, land,
	// planeswalker).
	KeepsOneOfEachType bool
	// OfChosenType is set when the sweep removes only the creatures of a
	// creature type its controller chooses as it resolves (#7757):
	// Extinction, Witch's Vengeance. Declared with Partial. legal offers
	// such a prompt the types on the opponents' battlefields, ranked by
	// what naming each removes from them less what it removes from the
	// chooser, where a prompt from any other source offers the chooser's
	// own tribe.
	OfChosenType bool
	// Returns is what the sweep gives the players whose permanents it
	// takes, its controller among them (#7682): Oversimplify's Fractals,
	// Rampage of the Clans' Centaurs. The zero value is "nothing comes
	// back".
	Returns SweepReturn
}

// SweepReturn is what a sweep hands the controllers of the permanents it
// removes, as printed (#7682): a sweep's TargetReturn. Each amount is given
// once for EACH permanent the sweep removes, to the player who controlled
// it, unless PerPlayer. A gift that counts anything else (only the lands a
// wider sweep took, or players who control a kind of permanent the class
// does not name) is not declared.
type SweepReturn struct {
	// CreatureTokens is the creature tokens that player creates: March of
	// Souls, Rampage of the Clans and The Phasing of Zhalfir 1, Mogg
	// Infestation 2.
	CreatureTokens int
	// TokenPower and TokenToughness are each such token's printed size.
	// Both zero with TotalPowerCounters.
	TokenPower     int
	TokenToughness int
	// TokenKeywords is each such token's keywords, written as
	// Purpose.CreatureTokenKeywords: March of Souls' "flying".
	TokenKeywords string
	// Draws is the cards that player draws: Martyr's Cry 1.
	Draws int
	// Lands is the basic land cards that player may put onto the
	// battlefield from their library: Settle the Wreckage 1, an
	// overloaded Winds of Abandon 1.
	Lands int
	// PerPlayer is set when each player who controls a permanent of the
	// sweep's class is given the amounts once, however many they lose:
	// Fade from History's Bear, Oversimplify's Fractal.
	PerPlayer bool
	// TotalPowerCounters is set when the token is a 0/0 that gets +1/+1
	// counters equal to the total power of the creatures its controller
	// lost to the sweep: Oversimplify. Declared with PerPlayer and one
	// CreatureTokens.
	TotalPowerCounters bool
}

// IsZero reports whether the sweep gives nothing back.
func (r SweepReturn) IsZero() bool { return r == SweepReturn{} }

// IsZero reports whether the sweep is unset ("not a wipe").
func (s Sweep) IsZero() bool { return s == Sweep{} }

// SweepMatch is the class of permanents a sweep removes. ADR 0126 §4
// names six, and a value is added only when a curated card needs one.
//
// A card declares the smallest listed class that holds everything it
// removes, leaving out the kinds no class names (planeswalkers,
// battles, lands, which no sweep the bot prices is about), with Partial
// set when that class holds permanents the card spares. So Nevinyrral's
// Disk ("artifacts, creatures, and enchantments") is
// nonland_permanents, partial; In Garruk's Wake ("creatures you don't
// control and planeswalkers you don't control") is creatures; and a
// bullet that destroys only planeswalkers declares no sweep.
type SweepMatch string

const (
	SweepCreatures                SweepMatch = "creatures"
	SweepNonlandPermanents        SweepMatch = "nonland_permanents"
	SweepArtifacts                SweepMatch = "artifacts"
	SweepEnchantments             SweepMatch = "enchantments"
	SweepArtifactsAndEnchantments SweepMatch = "artifacts_and_enchantments"
	SweepAllPermanents            SweepMatch = "all_permanents"
	// Austere Command's last two modes (and Ritual of Soot): a
	// creature sweep split by mana value. Added for the curated
	// esper-control deck.
	SweepCreaturesManaValue3OrLess SweepMatch = "creatures_mana_value_3_or_less"
	SweepCreaturesManaValue4OrMore SweepMatch = "creatures_mana_value_4_or_greater"
	// Elspeth, Sun's Champion's −3 and Retribution of the Meek: the
	// creatures with power 4 or greater as it resolves. Added for the
	// wide superfriends and tokens decks (#3615 round 11); before it
	// they declared every creature, partial.
	SweepCreaturesPower4OrMore SweepMatch = "creatures_power_4_or_greater"
	// Aetherize: the creatures attacking as it resolves, whoever
	// controls them. Attacking is combat state (Card.AttackingTarget),
	// not a characteristic, so outside combat the class is empty.
	// Added for the curated esper-control, izzet-spellslinger and
	// mono-blue-artifacts decks (#3615).
	SweepAttackingCreatures SweepMatch = "attacking_creatures"
	// Ugin, the Spirit Dragon's −X: each permanent that's one or more
	// colors with mana value X or less, X the activation's (#7789,
	// judged55). The class reads the X the move names; a reader with no
	// X takes every colored permanent, an upper bound.
	SweepColoredManaValueXOrLess SweepMatch = "colored_mana_value_x_or_less"
)

// SweepCount is Sweep.AmountCounted: what a counted sweep's amount
// counts (#6703).
type SweepCount string

const (
	// SweepCountSubtypeYouControl counts the permanents its controller
	// controls with Sweep.CountSubtype.
	SweepCountSubtypeYouControl SweepCount = "subtype_you_control"
	// SweepCountTargetPower is the power of the creature it targets.
	SweepCountTargetPower SweepCount = "target_power"
	// SweepCountArtifactCreaturesYouControl counts the artifact
	// creatures its controller controls.
	SweepCountArtifactCreaturesYouControl SweepCount = "artifact_creatures_you_control"
	// SweepCountDomain counts the basic land types among the lands its
	// controller controls (CR 207.2c, domain).
	SweepCountDomain SweepCount = "domain"
	// SweepCountCardTypesInYourGraveyard counts the card types among the
	// cards in its controller's graveyard (Deluge of Doom, round 11 of
	// #3615).
	SweepCountCardTypesInYourGraveyard SweepCount = "card_types_in_your_graveyard"
	// SweepCountPermanentCardsInYourGraveyard counts the permanent cards
	// in its controller's graveyard (Terror Tide's fathomless descent).
	SweepCountPermanentCardsInYourGraveyard SweepCount = "permanent_cards_in_your_graveyard"
	// SweepCountCountersOnSource counts the counters on the ability's
	// source as it resolves: Mount Keralia's "damage equal to the number
	// of pressure counters on it" (#8082). The kind isn't named; a reader
	// that can't see the source takes it as unknown.
	SweepCountCountersOnSource SweepCount = "counters_on_source"
	// SweepCountCreaturesOnBattlefield counts every creature on the
	// battlefield, each player's, as it resolves: Chain Reaction's
	// "where X is the number of creatures on the battlefield" (#9934).
	SweepCountCreaturesOnBattlefield SweepCount = "creatures_on_battlefield"
)

// SweepCounts lists every SweepCount. The registration guard reads it.
var SweepCounts = []SweepCount{
	SweepCountSubtypeYouControl, SweepCountTargetPower,
	SweepCountArtifactCreaturesYouControl, SweepCountDomain,
	SweepCountCardTypesInYourGraveyard, SweepCountPermanentCardsInYourGraveyard,
	SweepCountCountersOnSource, SweepCountCreaturesOnBattlefield,
}

// SweepMatches lists every SweepMatch, in declaration order. The
// registration guard and the wire documentation read it.
var SweepMatches = []SweepMatch{
	SweepCreatures, SweepNonlandPermanents, SweepArtifacts, SweepEnchantments,
	SweepArtifactsAndEnchantments, SweepAllPermanents,
	SweepCreaturesManaValue3OrLess, SweepCreaturesManaValue4OrMore,
	SweepAttackingCreatures, SweepCreaturesPower4OrMore,
	SweepColoredManaValueXOrLess,
}

// SweepHow is how a sweep removes what it matches.
type SweepHow string

const (
	SweepDestroy SweepHow = "destroy"
	SweepExile   SweepHow = "exile"
	// SweepBounce returns the permanents to their owners' hands.
	SweepBounce SweepHow = "bounce"
	// SweepDamage deals Amount damage to each matched creature (or
	// planeswalker); one whose toughness is above it survives.
	SweepDamage SweepHow = "damage"
	// SweepMinus gives each matched creature -Amount/-Amount.
	SweepMinus SweepHow = "minus"
	// SweepSacrifice makes each affected player sacrifice what it
	// matches. Indestructible does not save a sacrificed permanent.
	// Added for the curated mono-black deck's Living Death.
	SweepSacrifice SweepHow = "sacrifice"
)

// SweepHows lists every SweepHow, in declaration order.
var SweepHows = []SweepHow{SweepDestroy, SweepExile, SweepBounce, SweepDamage, SweepMinus, SweepSacrifice}

// CardPurposeOf is the purpose the catalog declares for the card
// itself: what the spell does on resolution, or a permanent's
// enters-the-battlefield effect. Zero for an uncatalogued card, a card
// that declares none, and a face-down object (CR 708.2a: it has no
// text, and catalogKeyOf already answers the empty key for it).
//
// The card's OWN key, not CatalogAbilityKey's merged one: a layer-6
// grant gives a permanent abilities, not a different resolution.
func CardPurposeOf(c Card) Purpose { return CardPurposeOfPtr(&c) }

// picksOnlyTheStack reports whether ts has a target clause and every one
// of its clauses picks from the stack alone (Purpose.TargetsSpell).
func picksOnlyTheStack(ts *TargetSpec) bool {
	if ts == nil {
		return false
	}
	for i := 0; i < ts.ClauseCount(); i++ {
		c := ts.Clause(i)
		if c.Players || len(c.Zones) != 1 || c.Zones[0] != ZoneStack {
			return false
		}
	}
	return ts.ClauseCount() > 0
}

// stormRowsOf counts d's storm triggers (Purpose.Storm): the rows
// effects.Storm builds, which fire from the stack as the spell is cast.
func stormRowsOf(d *CardDef) int {
	n := 0
	for i := range d.Triggered {
		if d.Triggered[i].Key == stormRowKey && d.Triggered[i].FromStack {
			n++
		}
	}
	return n
}

// declaredPurpose is the definition's own Purpose, zero when it declares
// none.
func (d *CardDef) declaredPurpose() Purpose {
	if d.Purpose == nil {
		return Purpose{}
	}
	return *d.Purpose
}

// faceUpPurpose is the declared Purpose.FaceUp with the printed, fixed
// "as this creature is turned face up, put N +1/+1 counters on it"
// (FaceDownCast.AsTurnedFaceUp) projected onto its EntryCounters (#7635):
// Hooded Hydra's five, Bubble Smuggler's four. A count computed as the
// permanent turns up (Crowd-Control Warden) is not projected, because no
// number here would be true. Nil when the card says neither.
func (d *CardDef) faceUpPurpose() *Purpose {
	declared := d.declaredPurpose().FaceUp
	for i := range d.AlternativeCosts {
		fd := d.AlternativeCosts[i].FaceDown
		if fd == nil || fd.AsTurnedFaceUp == nil || fd.AsTurnedFaceUp.Count != nil || fd.AsTurnedFaceUp.N <= 0 {
			continue
		}
		var out Purpose
		if declared != nil {
			out = *declared
		}
		out.EntryCounters = &EntryCounterAmounts{{Kind: CounterPlusOne, Amount: fd.AsTurnedFaceUp.N}}
		return &out
	}
	return declared
}

// CardPurposeOfPtr is CardPurposeOf without the receiver copy (#2113).
func CardPurposeOfPtr(c *Card) Purpose {
	d := catalogDef(catalogKeyOf(c))
	if d == nil {
		// CR 708.2a: a face-down permanent has no text, so no purpose
		// of its own. What turning it face up does is not text it has;
		// it is the card underneath's, which only the viewer allowed to
		// look at it is sent (redactCardForViewer clears Purpose
		// otherwise). Nothing else of the card's purpose crosses.
		if c.faceDownPermanent() {
			if fd := catalogDef(underlyingTextKeyOf(c)); fd != nil {
				return Purpose{FaceUp: fd.faceUpPurpose()}
			}
		}
		return Purpose{}
	}
	p := d.declaredPurpose()
	p.FaceUp = d.faceUpPurpose()
	p.FlashCleanupSacrifice = d.FlashWithCleanupSacrifice
	p.TargetsSpell = picksOnlyTheStack(d.Targets)
	p.Storm = stormRowsOf(d)
	if p.OpponentsCreaturesShrink != 0 && c.HasLostAllAbilities() {
		// #7150: a permanent that lost its abilities (CR 613.1f) shrinks
		// nothing, and lists no static row either.
		p.OpponentsCreaturesShrink = 0
	}
	var counters EntryCounterAmounts
	for _, r := range d.Replacements {
		if r.SelfEntryCounters != nil && r.ActiveWhen == (Designation{}) && r.SelfEntryCounters.Amount > 0 {
			counters = append(counters, *r.SelfEntryCounters)
		}
	}
	for _, r := range d.EntersWithCountersFromCast {
		if r.CountIsX {
			counters = append(counters, EntryCounterAmount{Kind: r.Kind, AmountIsX: true})
		}
		// #7811: Everflowing Chalice's charge counter per kick.
		if r.PerKick > 0 {
			counters = append(counters, EntryCounterAmount{Kind: r.Kind, PerKick: r.PerKick})
		}
	}
	if p.EntersTriggerXCounters {
		// #8455: the enters trigger's X counters.
		counters = append(counters, EntryCounterAmount{Kind: CounterPlusOne, AmountIsX: true})
	}
	if len(counters) > 0 {
		p.EntryCounters = &counters
	}
	for i := range d.Static {
		if s := &d.Static[i]; s.DevotionGateThreshold > 0 {
			p.CreatureAtDevotion = &DevotionGate{Colors: s.DevotionGateColors, Threshold: s.DevotionGateThreshold}
		}
	}
	p.TopOfLibraryPlay = topOfLibraryPlayOf(d)
	p.GraveyardCount = graveyardCountOf(d)
	if p.Aura == AuraHarm {
		p.AuraRestricts = auraRestrictsOf(d)
	}
	for i := range d.Activated {
		if a := &d.Activated[i]; a.Equip && p.EquipCost == "" {
			p.EquipCost = a.Cost.Mana
		}
	}
	for i := range d.SelfCostModifiers {
		if a := d.SelfCostModifiers[i].AffinityFor; a != "" {
			p.AffinityFor = a
		}
	}
	if c.PrintedIsLand() {
		if len(d.Replacements) == 0 {
			p.LandEntry = "untapped"
		}
		payLife := len(d.Replacements) > 0
		if len(d.Replacements) == 1 && d.Replacements[0].ActiveWhen == (Designation{}) {
			// #6654: a fastland's only replacement.
			p.LandEntryOtherLandsAtMost = d.Replacements[0].SelfUntappedWithOtherLandsAtMost
			// A checkland's or a Castle's only replacement.
			p.LandEntryUnlessLandTypes = d.Replacements[0].SelfUntappedWithLandTypes
			// A slowland's only replacement.
			p.LandEntryOtherLandsAtLeast = d.Replacements[0].SelfUntappedWithOtherLandsAtLeast
			// A battle land's only replacement.
			p.LandEntryBasicsAtLeast = d.Replacements[0].SelfUntappedWithBasicsAtLeast
			// A reveal land's only replacement.
			p.LandEntryRevealsLandTypes = d.Replacements[0].SelfUntappedRevealingLandTypes
			// #8246: a bond land's only replacement.
			p.LandEntryOpponentsAtLeast = d.Replacements[0].SelfUntappedWithOpponentsAtLeast
		}
		for _, r := range d.Replacements {
			if r.SelfEntersTapped {
				p.LandEntry = "tapped"
			}
			if r.EntryLifeCost <= 0 || !r.SelfReplacement || r.ActiveWhen != (Designation{}) {
				payLife = false
			}
		}
		if payLife && p.LandEntry == "" {
			// Its only own replacement is "you may pay N life; if you
			// don't, it enters tapped" (the shocklands, #6625).
			p.LandEntry = "pay_life"
		}
		for i := range d.Activated {
			// #7224: a fetch land's own row.
			if a := &d.Activated[i]; a.Cost.SacrificeSelf && a.Purpose.Lands > p.FetchesLands {
				p.FetchesLands, p.FetchLife = a.Purpose.Lands, a.Cost.Life
			}
		}
	}
	return p
}

// plus is what two effects declare together: a fused split spell
// does both halves (fuse). Amounts add; a sweep is the first
// half's when it has one, else the second's. The target entries are
// the first half's followed by the second's, whose slots move past the
// first half's `leftClauses` clauses, as the fused statement numbers
// them (split_fuse.go).
func (p Purpose) plus(o Purpose, leftClauses int) Purpose {
	out := Purpose{
		Draws:                      p.Draws + o.Draws,
		DrawsIsX:                   p.DrawsIsX || o.DrawsIsX,
		HalvesX:                    p.HalvesX || o.HalvesX,
		DrawsCounted:               p.DrawsCounted,
		DrawCountSubtype:           p.DrawCountSubtype,
		DrawLosesLife:              p.DrawLosesLife || o.DrawLosesLife,
		PileSplit:                  p.PileSplit + o.PileSplit,
		EachPlayerDrawsX:           p.EachPlayerDrawsX || o.EachPlayerDrawsX,
		EachPlayerDraws:            p.EachPlayerDraws + o.EachPlayerDraws,
		ControllerLosesLife:        p.ControllerLosesLife + o.ControllerLosesLife,
		UntapsLands:                p.UntapsLands || o.UntapsLands,
		UntapsTargets:              p.UntapsTargets || o.UntapsTargets,
		UntapGrowsArtifactCreature: p.UntapGrowsArtifactCreature || o.UntapGrowsArtifactCreature,
		RefundsLands:               p.RefundsLands + o.RefundsLands,
		ReturnsLandsToHand:         p.ReturnsLandsToHand + o.ReturnsLandsToHand,
		SelfMills:                  p.SelfMills + o.SelfMills,
		SelfMillsCounted:           cmp.Or(p.SelfMillsCounted, o.SelfMillsCounted),
		DiscoverCounted:            cmp.Or(p.DiscoverCounted, o.DiscoverCounted),
		MillPlan:                   p.MillPlan || o.MillPlan,
		ShieldsController:          p.ShieldsController || o.ShieldsController,
		GrowsFromPreventedDamage:   p.GrowsFromPreventedDamage || o.GrowsFromPreventedDamage,
		// Declared on the card alone, so at most one half has them.
		EachPlayerReanimates:      p.EachPlayerReanimates + o.EachPlayerReanimates,
		EachPlayerReanimatesMaxMV: max(p.EachPlayerReanimatesMaxMV, o.EachPlayerReanimatesMaxMV),
		// Combat-only when every half that prevents says so.
		PreventsCombatDamageOnly: (p.PreventsCombatDamageOnly || o.PreventsCombatDamageOnly) &&
			(p.PreventsCombatDamageOnly || !p.Answers.Has(AnswerPrevent)) &&
			(o.PreventsCombatDamageOnly || !o.Answers.Has(AnswerPrevent)),
		// Blockers from combat alone when every half that makes them says so.
		BlockersFromCombat: (p.BlockersFromCombat || o.BlockersFromCombat) &&
			(p.BlockersFromCombat || !p.Answers.Has(AnswerMakesBlocker)) &&
			(o.BlockersFromCombat || !o.Answers.Has(AnswerMakesBlocker)),
		// Only damage to its controller when every half that prevents says so.
		PreventsOnlyDamageToYou: (p.PreventsOnlyDamageToYou || o.PreventsOnlyDamageToYou) &&
			(p.PreventsOnlyDamageToYou || !p.Answers.Has(AnswerPrevent)) &&
			(o.PreventsOnlyDamageToYou || !o.Answers.Has(AnswerPrevent)),
		DamagesUntargetedPlayer:     p.DamagesUntargetedPlayer || o.DamagesUntargetedPlayer,
		TapsCreature:                p.TapsCreature || o.TapsCreature,
		HitsUntargetedPermanents:    p.HitsUntargetedPermanents || o.HitsUntargetedPermanents,
		EachOpponentMills:           p.EachOpponentMills + o.EachOpponentMills,
		EachOpponentMillsCounted:    cmp.Or(p.EachOpponentMillsCounted, o.EachOpponentMillsCounted),
		ManaOnly:                    p.ManaOnly && o.ManaOnly,
		CountsFightCreatures:        p.CountsFightCreatures || o.CountsFightCreatures,
		StripsProtection:            p.StripsProtection || o.StripsProtection,
		LosesLifeTargetManaValue:    p.LosesLifeTargetManaValue || o.LosesLifeTargetManaValue,
		DamagesController:           p.DamagesController + o.DamagesController,
		EntersRemovesCreature:       p.EntersRemovesCreature + o.EntersRemovesCreature,
		EntersReturnsToHand:         cmp.Or(p.EntersReturnsToHand, o.EntersReturnsToHand),
		EntersDrawsWith:             cmp.Or(p.EntersDrawsWith, o.EntersDrawsWith),
		EntersTreasuresPer:          cmp.Or(p.EntersTreasuresPer, o.EntersTreasuresPer),
		SearchesLibrary:             p.SearchesLibrary || o.SearchesLibrary,
		SearchesForX:                p.SearchesForX || o.SearchesForX,
		MoreAtX:                     max(p.MoreAtX, o.MoreAtX),
		EntersReanimates:            cmp.Or(p.EntersReanimates, o.EntersReanimates),
		EntersReanimatesLosesLife:   p.EntersReanimatesLosesLife || o.EntersReanimatesLosesLife,
		EntersDestroys:              cmp.Or(p.EntersDestroys, o.EntersDestroys),
		EntersSteals:                cmp.Or(p.EntersSteals, o.EntersSteals),
		EntersStealsUpToX:           p.EntersStealsUpToX || o.EntersStealsUpToX,
		EntersExilesEachOpponent:    p.EntersExilesEachOpponent || o.EntersExilesEachOpponent,
		EntersDamagesCreature:       max(p.EntersDamagesCreature, o.EntersDamagesCreature),
		UpkeepDamageEachPlayerGrows: p.UpkeepDamageEachPlayerGrows + o.UpkeepDamageEachPlayerGrows,
		PowerCountsCreatures:        p.PowerCountsCreatures || o.PowerCountsCreatures,
		DamageSacrificesPermanents:  p.DamageSacrificesPermanents || o.DamageSacrificesPermanents,
		SizeCounts:                  cmp.Or(p.SizeCounts, o.SizeCounts),
		TargetsSpell:                p.TargetsSpell || o.TargetsSpell,
		Storm:                       max(p.Storm, o.Storm),
		RemovesByExile:              p.RemovesByExile || o.RemovesByExile,
		DestroysTarget:              p.DestroysTarget || o.DestroysTarget,
		StunsTarget:                 p.StunsTarget + o.StunsTarget,
		Steals:                      p.Steals || o.Steals,
		KickedEach:                  p.KickedEach || o.KickedEach,
		ExilesHost:                  p.ExilesHost || o.ExilesHost,
		FreeCastTop:                 cmp.Or(p.FreeCastTop, o.FreeCastTop),
		FreeCastMaxManaValue:        max(p.FreeCastMaxManaValue, o.FreeCastMaxManaValue),
		FreeCastTopCount:            max(p.FreeCastTopCount, o.FreeCastTopCount),
		FreeCastFromHandMaxMV:       max(p.FreeCastFromHandMaxMV, o.FreeCastFromHandMaxMV),
		FreeWithCommander:           p.FreeWithCommander && o.FreeWithCommander,
		DrawStepDraws:               p.DrawStepDraws + o.DrawStepDraws,
		RevealsTopDrains:            p.RevealsTopDrains || o.RevealsTopDrains,
		FreePlayExiled:              cmp.Or(p.FreePlayExiled, o.FreePlayExiled),
		PutsCreatureFromHandOrTop:   p.PutsCreatureFromHandOrTop || o.PutsCreatureFromHandOrTop,
		LandsFromHand:               p.LandsFromHand || o.LandsFromHand,
		SurviveNeedsGift:            p.SurviveNeedsGift || o.SurviveNeedsGift,
		SurviveBlinksSelf:           p.SurviveBlinksSelf || o.SurviveBlinksSelf,
		SurvivePhasesOut:            p.SurvivePhasesOut || o.SurvivePhasesOut,
		RemovesByBounce:             p.RemovesByBounce || o.RemovesByBounce,
		ExilesUntilLeaves:           p.ExilesUntilLeaves || o.ExilesUntilLeaves,
		Discards:                    p.Discards + o.Discards,
		DiscardsUnlessNonbasic:      p.DiscardsUnlessNonbasic + o.DiscardsUnlessNonbasic,
		DiscardsHand:                p.DiscardsHand || o.DiscardsHand,
		EachPlayerLosesHand:         p.EachPlayerLosesHand || o.EachPlayerLosesHand,
		DrawsIfDiscards:             p.DrawsIfDiscards || o.DrawsIfDiscards,
		Lands:                       p.Lands + o.Lands,
		Tutors:                      p.Tutors + o.Tutors,
		TutorsOntoBattlefield:       p.TutorsOntoBattlefield + o.TutorsOntoBattlefield,
		TutorsLandToHand:            p.TutorsLandToHand + o.TutorsLandToHand,
		TutorsAnyCard:               p.TutorsAnyCard + o.TutorsAnyCard,
		RevealsLandsToHand:          p.RevealsLandsToHand + o.RevealsLandsToHand,
		SelfMillTutor:               p.SelfMillTutor + o.SelfMillTutor,
		Tokens:                      p.Tokens + o.Tokens,
		CreatureTokens:              p.CreatureTokens + o.CreatureTokens,
		CreatureTokenPower:          p.CreatureTokenPower,
		CreatureTokenToughness:      p.CreatureTokenToughness,
		CreatureTokenKeywords:       p.CreatureTokenKeywords,
		CreatureTokenSizeX:          p.CreatureTokenSizeX || o.CreatureTokenSizeX,
		CycledPayoff:                p.CycledPayoff || o.CycledPayoff,
		FaceDown:                    p.FaceDown + o.FaceDown,
		FaceDownFromHand:            p.FaceDownFromHand || o.FaceDownFromHand,
		TokensPerControlled:         p.TokensPerControlled,
		Energy:                      p.Energy + o.Energy,
		Sweep:                       p.Sweep,
		DeathPayoff:                 p.DeathPayoff || o.DeathPayoff,
		DeathPayoffAnyCreature:      p.DeathPayoffAnyCreature || o.DeathPayoffAnyCreature,
		DeathPayoffOthersOnly:       p.DeathPayoffOthersOnly || o.DeathPayoffOthersOnly,
		DeathPayoffCreatureCards:    p.DeathPayoffCreatureCards || o.DeathPayoffCreatureCards,
		DeathPayoffTokensOnly:       p.DeathPayoffTokensOnly || o.DeathPayoffTokensOnly,
		GraveyardLeavePayoff:        cmp.Or(p.GraveyardLeavePayoff, o.GraveyardLeavePayoff),
		ExilesTargetGraveyard:       p.ExilesTargetGraveyard || o.ExilesTargetGraveyard,
		ReturnsGraveyardCreatures:   p.ReturnsGraveyardCreatures || o.ReturnsGraveyardCreatures,
		ReturnsOwnGraveyard:         cmp.Or(p.ReturnsOwnGraveyard, o.ReturnsOwnGraveyard),
		ReturnedPower:               cmp.Or(p.ReturnedPower, o.ReturnedPower),
		ReturnedToughness:           cmp.Or(p.ReturnedToughness, o.ReturnedToughness),
		ReturnedKeywords:            cmp.Or(p.ReturnedKeywords, o.ReturnedKeywords),
		SurveilsThenReturnsCreature: p.SurveilsThenReturnsCreature || o.SurveilsThenReturnsCreature,
		ReturnsTopCreatureForTurn:   p.ReturnsTopCreatureForTurn || o.ReturnsTopCreatureForTurn,
		DiscardPayoff:               p.DiscardPayoff,
		OnOpponentDiscard:           p.OnOpponentDiscard,
		LandfallPayoff:              p.LandfallPayoff,
		CreatureEnterPayoff:         p.CreatureEnterPayoff,
		LifeGainPayoff:              p.LifeGainPayoff,
		Pump:                        p.Pump,
		AttackerPump:                cmp.Or(p.AttackerPump, o.AttackerPump),
		AttackerPumpPerEnergy:       p.AttackerPumpPerEnergy || o.AttackerPumpPerEnergy,
		ExtraCombat:                 p.ExtraCombat + o.ExtraCombat,
		ExtraCombatAttackers:        cmp.Or(p.ExtraCombatAttackers, o.ExtraCombatAttackers),
		ExtraTurns:                  p.ExtraTurns + o.ExtraTurns,
		SkipsTurns:                  p.SkipsTurns + o.SkipsTurns,
		LosesAtExtraTurnEnd:         p.LosesAtExtraTurnEnd || o.LosesAtExtraTurnEnd,
		PreventCombatDamageToSelf:   p.PreventCombatDamageToSelf || o.PreventCombatDamageToSelf,
		ShieldsAttacker:             p.ShieldsAttacker || o.ShieldsAttacker,
		DamageToCreature:            p.DamageToCreature + o.DamageToCreature,
		DamageEachOpponent:          p.DamageEachOpponent + o.DamageEachOpponent,
		DamageDefender:              p.DamageDefender + o.DamageDefender,
		LifeGain:                    p.LifeGain + o.LifeGain,
		AwakenLand:                  p.AwakenLand + o.AwakenLand,
		ExtraLandDrops:              p.ExtraLandDrops + o.ExtraLandDrops,
		LandfallExtraTriggers:       p.LandfallExtraTriggers + o.LandfallExtraTriggers,
		InstantSorceryExtraTriggers: p.InstantSorceryExtraTriggers + o.InstantSorceryExtraTriggers,
		WizardExtraTriggers:         p.WizardExtraTriggers + o.WizardExtraTriggers,
		DeathExtraTriggers:          p.DeathExtraTriggers + o.DeathExtraTriggers,
		ControlPassesEachUpkeep:     p.ControlPassesEachUpkeep || o.ControlPassesEachUpkeep,
		LoseLifeEachOpponent:        p.LoseLifeEachOpponent + o.LoseLifeEachOpponent,
		CastPayoff:                  p.CastPayoff,
		ExtraLoyaltyActivations:     p.ExtraLoyaltyActivations + o.ExtraLoyaltyActivations,
		Impulse:                     p.Impulse + o.Impulse,

		// #7963 (self_sacrifice_doom.go).
		UpkeepSacrificesSelfWithoutCreature: p.UpkeepSacrificesSelfWithoutCreature || o.UpkeepSacrificesSelfWithoutCreature,

		// #8238 (enter_reanimate.go).
		EntersReanimatesAnyGraveyard: p.EntersReanimatesAnyGraveyard || o.EntersReanimatesAnyGraveyard,
	}
	// #6595: a split card has no triggered rows and no statics; the
	// first half's declaration, else the second's.
	out.Fires, out.EnteringCounters, out.DrawsAtPower, out.LoseLifeThatMuch, out.DrawerLosesLife = p.Fires, p.EnteringCounters, p.DrawsAtPower, p.LoseLifeThatMuch, p.DrawerLosesLife
	out.EnteringDamage = p.EnteringDamage
	out.SparesDrawStepDraw = p.SparesDrawStepDraw
	out.UnlocksAtPower = max(p.UnlocksAtPower, o.UnlocksAtPower)
	out.DrawerAnyPlayer = p.DrawerAnyPlayer
	out.EntererLosesLife, out.EntererAnyPlayer = p.EntererLosesLife, p.EntererAnyPlayer
	out.CasterLosesLife, out.CasterHitAtPower = p.CasterLosesLife, p.CasterHitAtPower
	out.ActivatorLosesLife, out.ActivatorSourceTypes, out.ActivatorAnyPlayer = p.ActivatorLosesLife, p.ActivatorSourceTypes, p.ActivatorAnyPlayer
	out.GainLifeThatMuch = p.GainLifeThatMuch
	out.ReflectsDamageOf = cmp.Or(p.ReflectsDamageOf, o.ReflectsDamageOf)
	out.SacrificerPoison, out.SacrificedNoncreatureToken = p.SacrificerPoison, p.SacrificedNoncreatureToken
	out.CastSpells = p.CastSpells
	out.FiresSubtype = p.FiresSubtype
	out.FiresIf = p.FiresIf
	out.EnchantedPlayerDraws = p.EnchantedPlayerDraws + o.EnchantedPlayerDraws
	out.EnchantedPlayerUpkeeps = p.EnchantedPlayerUpkeeps + o.EnchantedPlayerUpkeeps
	out.PlayerSacrifices = cmp.Or(p.PlayerSacrifices, o.PlayerSacrifices)
	out.EachPlayerSacrificesX = cmp.Or(p.EachPlayerSacrificesX, o.EachPlayerSacrificesX)
	out.CountersPerSacrificed = p.CountersPerSacrificed + o.CountersPerSacrificed
	out.SacrificedWithout = cmp.Or(p.SacrificedWithout, o.SacrificedWithout)
	if out.Fires == "" {
		out.Fires, out.EnteringCounters, out.DrawsAtPower, out.LoseLifeThatMuch, out.DrawerLosesLife = o.Fires, o.EnteringCounters, o.DrawsAtPower, o.LoseLifeThatMuch, o.DrawerLosesLife
		out.EnteringDamage = o.EnteringDamage
		out.DrawerAnyPlayer = o.DrawerAnyPlayer
		out.EntererLosesLife, out.EntererAnyPlayer = o.EntererLosesLife, o.EntererAnyPlayer
		out.CasterLosesLife, out.CasterHitAtPower = o.CasterLosesLife, o.CasterHitAtPower
		out.ActivatorLosesLife, out.ActivatorSourceTypes, out.ActivatorAnyPlayer = o.ActivatorLosesLife, o.ActivatorSourceTypes, o.ActivatorAnyPlayer
		out.GainLifeThatMuch = o.GainLifeThatMuch
		out.SacrificerPoison, out.SacrificedNoncreatureToken = o.SacrificerPoison, o.SacrificedNoncreatureToken
		out.CastSpells = o.CastSpells
		out.FiresSubtype = o.FiresSubtype
		out.FiresIf = o.FiresIf
	}
	out.DamageEachOpponentCastMV = p.DamageEachOpponentCastMV || o.DamageEachOpponentCastMV
	out.TokenDeathLoseLifeEachOpponent = p.TokenDeathLoseLifeEachOpponent + o.TokenDeathLoseLifeEachOpponent
	out.TargetCounters = p.TargetCounters + o.TargetCounters
	out.OwnReturnDraws = p.OwnReturnDraws + o.OwnReturnDraws
	out.Manifests = p.Manifests + o.Manifests
	out.CopiesToken = p.CopiesToken || o.CopiesToken
	out.TreasureExtraMana = p.TreasureExtraMana + o.TreasureExtraMana
	out.GraveyardReturn = cmp.Or(p.GraveyardReturn, o.GraveyardReturn)
	out.DoublesPlusOneCounters = p.DoublesPlusOneCounters || o.DoublesPlusOneCounters
	out.DoublesTokens = p.DoublesTokens || o.DoublesTokens
	out.DoublesDamageToChosen = p.DoublesDamageToChosen || o.DoublesDamageToChosen
	out.ExtraPlusOneCounters = p.ExtraPlusOneCounters + o.ExtraPlusOneCounters
	out.PickedRemoval = p.PickedRemoval
	if out.PickedRemoval.IsZero() {
		out.PickedRemoval = o.PickedRemoval
	}
	out.CreatureEntryCounters = p.CreatureEntryCounters + o.CreatureEntryCounters
	// #7442: with both halves cast, a land either half needs is enough,
	// and a half that needs none always does something.
	if p.NeedsLandTypes != "" && o.NeedsLandTypes != "" {
		out.NeedsLandTypes = p.NeedsLandTypes + " " + o.NeedsLandTypes
	}
	out.LandsBecomeCopies = p.LandsBecomeCopies || o.LandsBecomeCopies
	// #4978: the riders. A discover's N is one discover's, so a fused
	// spell keeps the half that declares one rather than adding them.
	out.Scry, out.Learn, out.Amass, out.RingTempts = p.Scry+o.Scry, p.Learn+o.Learn, p.Amass+o.Amass, p.RingTempts+o.RingTempts
	out.Populate, out.Proliferate = p.Populate+o.Populate, p.Proliferate+o.Proliferate
	out.Surveil = p.Surveil + o.Surveil
	out.Discover = p.Discover
	if out.Discover == 0 {
		out.Discover = o.Discover
	}
	// #2877: a fused spell answers what either half does, and a half
	// that declares nothing leaves the whole undeclared, which a reader
	// counts as answering (ADR 0142 owner answer 3), never as `value`.
	if p.Answers != 0 && o.Answers != 0 {
		out.Answers = p.Answers | o.Answers
	}
	if out.Pump == nil {
		out.Pump = o.Pump
	}
	if out.Sweep.IsZero() {
		out.Sweep = o.Sweep
	}
	out.Kicked, out.FaceUp = p.Kicked, p.FaceUp
	if out.Kicked == nil {
		out.Kicked = o.Kicked
	}
	if out.FaceUp == nil {
		out.FaceUp = o.FaceUp
	}
	if out.DiscardPayoff == nil {
		out.DiscardPayoff = o.DiscardPayoff
	}
	if out.OnOpponentDiscard == nil {
		out.OnOpponentDiscard = o.OnOpponentDiscard
	}
	out.SacrificePayoff = p.SacrificePayoff
	if out.SacrificePayoff == nil {
		out.SacrificePayoff = o.SacrificePayoff
	}
	if out.LandfallPayoff == nil {
		out.LandfallPayoff = o.LandfallPayoff
	}
	if out.TokensPerControlled == "" {
		out.TokensPerControlled = o.TokensPerControlled
	}
	if out.DrawsCounted == "" {
		out.DrawsCounted, out.DrawCountSubtype = o.DrawsCounted, o.DrawCountSubtype
	}
	if out.CreatureEnterPayoff == nil {
		out.CreatureEnterPayoff = o.CreatureEnterPayoff
	}
	if out.LifeGainPayoff == nil {
		out.LifeGainPayoff = o.LifeGainPayoff
	}
	out.TargetPunish = cmp.Or(p.TargetPunish, o.TargetPunish)
	out.CountersManaValue = cmp.Or(p.CountersManaValue, o.CountersManaValue)
	if out.CastPayoff == nil {
		out.CastPayoff = o.CastPayoff
	}
	targets := append([]TargetPurpose(nil), p.Targets.List()...)
	for _, t := range o.Targets.List() {
		t.Slot += leftClauses
		targets = append(targets, t)
	}
	out.Targets = ForTargets(targets...)
	return out
}

// WinConditionKind is what an alternate win counts (Purpose.WinsGame,
// #8277). Each is an on-disk name in the view: never renamed, never
// reused.
type WinConditionKind string

const (
	// WinLifeAtLeast: its controller has N or more life (Felidar
	// Sovereign 40, Test of Endurance 50).
	WinLifeAtLeast WinConditionKind = "life_at_least"
	// WinSelfCountersAtLeast: N or more counters of kind Counter on the
	// card itself (Simic Ascendancy's 20 growth, Helix Pinnacle's 100
	// tower).
	WinSelfCountersAtLeast WinConditionKind = "self_counters_at_least"
	// WinGraveyardCreaturesAtLeast: N or more creature cards in its
	// controller's graveyard (Mortal Combat 20).
	WinGraveyardCreaturesAtLeast WinConditionKind = "graveyard_creatures_at_least"
	// WinControlsAtLeast: its controller controls N or more permanents
	// of type or subtype Type (Hellkite Tyrant's 20 "Artifact", Epic
	// Struggle's 20 "Creature", Revel in Riches' 10 "Treasure").
	WinControlsAtLeast WinConditionKind = "controls_at_least"
	// WinControlsNamedAtLeast: its controller controls N or more
	// permanents with the card's name, the card among them
	// (Biovisionary 4).
	WinControlsNamedAtLeast WinConditionKind = "controls_named_at_least"
	// WinHandExactly: exactly N cards in its controller's hand
	// (Triskaidekaphile 13).
	WinHandExactly WinConditionKind = "hand_exactly"
	// WinPowerAtLeast: its controller controls a creature with power N
	// or greater (Mayael's Aria 20).
	WinPowerAtLeast WinConditionKind = "power_at_least"
	// WinDevotionCoversLibrary: as it enters, its controller's devotion
	// to Color, the card's own cost counted, is at least the cards in
	// their library (Thassa's Oracle "U").
	WinDevotionCoversLibrary WinConditionKind = "devotion_covers_library"
	// WinDrawFromEmptyLibrary: its controller would draw from an empty
	// library (Laboratory Maniac, Jace, Wielder of Mysteries).
	WinDrawFromEmptyLibrary WinConditionKind = "draw_from_empty_library"
	// WinSecondCast: the spell resolves, cast from hand, after its
	// controller has cast another spell of its name this game (Approach
	// of the Second Sun).
	WinSecondCast WinConditionKind = "second_cast"
)

// WinCondition is what an alternate win counts (Purpose.WinsGame,
// #8277).
type WinCondition struct {
	Kind WinConditionKind
	// N is the threshold: the life, counters, cards or power the kind
	// counts. Unused by devotion_covers_library, draw_from_empty_library
	// and second_cast.
	N int
	// Counter is self_counters_at_least's counter kind ("growth").
	Counter string
	// Type is controls_at_least's card type or subtype ("Artifact").
	Type string
	// Color is devotion_covers_library's colour letters ("U").
	Color string
}

// DamageBonus is what a damage amplifier adds to each damage event a
// source of its controller deals an opponent or an opponent's permanent
// (Purpose.DamageBonus, #6638). The event's amount is multiplied by
// Times (when it is 2 or more) and then Plus is added; when both kinds
// apply, the affected player orders them (CR 616.1), so a reader counts
// the smaller "×Times then +Plus".
type DamageBonus struct {
	// Plus is added to each event: Torbran's 2.
	Plus int
	// Times multiplies each event: Fiery Emancipation's 3. 0 or 1 is
	// no multiplier.
	Times int
	// Colors, when set, are the colour letters a source must have one of
	// for the bonus to apply: Torbran's "R". Empty is any source its
	// controller controls.
	Colors string
	// HalvesTaken: the permanent also prevents half of each damage event
	// to its controller or a permanent its controller controls, rounded
	// up, so floor(d/2) is dealt (#7141): Gisela, Blade of Goldnight. A
	// reader halves what an opponent's attackers deal the controller and
	// its blockers.
	HalvesTaken bool
	// PlusOneCounterSources: the bonus applies only to a creature its
	// controller controls with a +1/+1 counter on it, and to the damage
	// it deals any permanent or player, not only an opponent (#7729):
	// Uncivil Unrest's double. A reader that cannot see the source
	// counts none of it.
	PlusOneCounterSources bool
	// OpponentsLifeOnOwnTurn: the bonus is to the life an opponent loses,
	// and only during its controller's turn (#7841): Bloodletter of
	// Aclazotz's "If an opponent would lose life during your turn, they
	// lose twice that much life instead". Damage to an opponent loses
	// them that much life (CR 120.3a), so a reader counts it on that
	// damage while its controller is the active player, and never on
	// damage to a permanent.
	OpponentsLifeOnOwnTurn bool
	// AnySource: the bonus applies to damage from any source, not only
	// the controller's, dealt to an opponent of the controller or a
	// permanent one controls (#7750): Gisela, Blade of Goldnight. A
	// reader counts a third seat's AnySource amplifier on another
	// opponent's attackers at the bot.
	AnySource bool
}

// The ways an activated graveyard row returns its card (#7009,
// Purpose.ReturnsSource).
const (
	ReturnsSourceBattlefield = "battlefield"
	ReturnsSourceUnearth     = "unearth"
	ReturnsSourceEncore      = "encore"
	// ReturnsSourceNoncreature is for a self_dies trigger alone (#7141).
	ReturnsSourceNoncreature = "noncreature"
	// ReturnsDyingNonflying is Purpose.ReturnsDying for a permanent that
	// returns each nontoken creature its controller controls without
	// flying as it dies (#8176: Luminous Broodmoth).
	ReturnsDyingNonflying = "nonflying"
)

// ExtraCombatAttackers is Purpose.ExtraCombatAttackers (#8287).
type ExtraCombatAttackers string

const (
	// ExtraCombatAttacked: the creatures that attacked this turn attack
	// again, untapped by the effect ("Untap all creatures that attacked
	// this turn", "untap each creature you control"). Worth nothing before
	// the turn's first combat.
	ExtraCombatAttacked ExtraCombatAttackers = "attacked"
	// ExtraCombatVigilant: the creatures untapped as it resolves can
	// attack, with vigilance, in the added combat and in the turn's own
	// (Resurgence).
	ExtraCombatVigilant ExtraCombatAttackers = "vigilant"
	// ExtraCombatUntapped: every creature its controller controls is
	// untapped by it and can attack in the added combat, whether it
	// attacked this turn or stayed home (#8300: Aggravated Assault's
	// "untap all creatures you control", and Moraug, Fury of Akoum's
	// landfall row, whose added combat untaps them as it begins). Before the turn's first combat
	// the added combat only comes first, so it is worth nothing there.
	ExtraCombatUntapped ExtraCombatAttackers = "untapped"
	// ExtraCombatEachCombat: the creatures that attacked this turn are
	// untapped at the beginning of each combat this turn, so every
	// creature its controller can attack with swings in each added combat
	// (#8300: Full Throttle's "At the beginning of each combat this turn,
	// untap all creatures that attacked this turn"). Cast before the
	// turn's own combat, they swing in that one too.
	ExtraCombatEachCombat ExtraCombatAttackers = "each_combat"
	// ExtraCombatOneTarget: the one target creature the effect untaps,
	// and its controller's creatures still untapped, can attack in the
	// added combat (#8300: Seize the Day's "Untap target creature. After
	// this main phase, there is an additional combat phase"). Before the
	// turn's first combat it has nothing to untap, so it is worth nothing
	// there.
	ExtraCombatOneTarget ExtraCombatAttackers = "one_target"
	// ExtraCombatAttacking: the creatures attacking as it resolves, which
	// it untaps, attack again in the added combat, and it costs nothing:
	// a mandatory trigger of an attack declared in the turn's first combat
	// (#8300: Karlach, Fury of Avernus's "Whenever you attack, if it's the
	// first combat phase of the turn, untap all attacking creatures ...
	// After this phase, there is an additional combat phase"). So an
	// attack in that combat leaves each attacker untapped, as vigilance
	// would. A trigger its controller may pay for (Hellkite Charger)
	// declares "attacked" instead.
	ExtraCombatAttacking ExtraCombatAttackers = "attacking"
)

// auraRestrictsOf is Purpose.AuraRestricts for d: the restrictions its
// statics put on its host, or zero unless d has a static and every one of
// them only restricts (StaticAbility.AttachedRestricts).
func auraRestrictsOf(d *CardDef) Restriction {
	var r Restriction
	for i := range d.Static {
		if d.Static[i].AttachedRestricts == 0 {
			return 0
		}
		r |= d.Static[i].AttachedRestricts
	}
	return r
}
