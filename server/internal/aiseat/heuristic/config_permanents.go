package heuristic

// PermanentConfig holds the switches and numbers for enter effects,
// engines, sacrifices, planeswalkers and other permanents. Config
// embeds it.
type PermanentConfig struct {
	// ChargeIdleEnters charges a permanent's cast for an enters effect
	// that does nothing now and would later: Garruk's Uprising with no
	// creature of power 4 or greater, an {X} permanent at X=0. A mana
	// rock on offer goes before such a cast (idle_enters.go, #6655). On
	// in DefaultConfig; off in BaselineConfig.
	ChargeIdleEnters bool
	// IdleEntersReadsEntersMark charges an {X} permanent at X=0 only for a
	// triggered row the view marks as its enters row (AbilityRowView.Enters,
	// #7637), not for the first unmarked trigger whatever fires it
	// (idle_enters.go, #7711). Off (the baseline and the arena's
	// `heuristic-without:IdleEntersReadsEntersMark`) the first triggered row
	// that is not a dies or exert row is charged.
	IdleEntersReadsEntersMark bool
	// PriceLandingAbility adds to a planeswalker's cast the best removal it
	// can use the turn it lands (landing_ability.go, #6715). On in
	// DefaultConfig; off in BaselineConfig and the arena's `heuristic-
	// walkerlandsflat`.
	PriceLandingAbility bool
	// PriceLandingSweep lets that ability be a sweep the walker survives
	// (landing_sweep.go, #7633). Needs PriceLandingAbility. On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-without:PriceLandingSweep`.
	PriceLandingSweep bool
	// PriceVentureCastTriggers widens PriceVentureTriggers to a row that
	// ventures as its controller casts a spell (Varis, Silverymoon
	// Ranger, once a turn) or as a creature enters under its control
	// (Radiant Solar's others): the creature's cast is worth one venture
	// for each such spell in hand the bot expects to cast over the window
	// (venture_triggers.go, #8338). Needs PriceVentureTriggers. On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-without:PriceVentureCastTriggers`.
	PriceVentureCastTriggers bool
	// PriceVentures adds to a cast or an activated row that ventures into
	// the dungeon (Purpose.Ventures: Bar the Gate, Veteran Dungeoneer,
	// Dungeon Map) VentureWeight of the room it would enter, read off the
	// bot's dungeon (venture_value.go, #8338). On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-without:PriceVentures`.
	PriceVentures bool
	// VentureWeight is the share of a room's venture.go price one venture
	// is worth on a cast or a row (venture_value.go).
	VentureWeight float64
	// PriceVentureTriggers adds to a creature's cast its triggered rows'
	// ventures (venture_triggers.go, #8338): Triumphant Adventurer's on
	// each attack, Yuan-Ti Malison's on each hit, Clattering Skeletons'
	// on its death, each at PriceVentures' room times the firings expected
	// over the window. On in DefaultConfig; off in BaselineConfig and the
	// arena's `heuristic-without:PriceVentureTriggers`.
	PriceVentureTriggers bool
	// PriceVentureConditions widens PriceVentureTriggers to the rows whose
	// firing depends on the board (venture_conditions.go, #8338): Zombie
	// Ogre, Wandering Troubadour, Intrepid Outlander, Delver's Torch,
	// Zalto, Immovable Rod, Sefris and Thorough Investigation. Needs
	// PriceVentureTriggers. Off in BaselineConfig and the arena's
	// `heuristic-without:PriceVentureConditions`.
	PriceVentureConditions bool
	// PriceVentureActivations adds to an activation the ventures it sets
	// off on the bot's own triggers (venture_activation.go, #8338): a Clue
	// sacrificed beside Thorough Investigation, Immovable Rod's {3}{W},
	// {T} row, which ventures when the Rod untaps. Priced at
	// PriceVentures' room. Off in BaselineConfig and the arena's
	// `heuristic-without:PriceVentureActivations`.
	PriceVentureActivations bool
	// PriceModeVentures prices a modal spell's chosen modes' ventures
	// (You Find a Cursed Idol's "Steal Its Eyes") at PriceVentures' room,
	// in place of the card's own (venture_value.go, #8338). On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-without:PriceModeVentures`.
	PriceModeVentures bool
	// PriceHandVentureRows prices a row activated from the hand that
	// discards its card and ventures (Radiant Solar's) at PriceVentures'
	// room less the card's discard-cost price, in place of the flat
	// ActivateBase that charged nothing for the card (venture_hand_row.go,
	// #8338). Needs PriceVentures. On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-without:PriceHandVentureRows`.
	PriceHandVentureRows bool
	// PriceIdleCrew prices crewing a Vehicle below passing when the crew
	// can pay off nothing this turn: the Vehicle is already a creature,
	// or no attack (the bot's turn) or block (an opponent's) is left
	// before cleanup ends it (idle_crew.go, #6615). On in DefaultConfig;
	// off in BaselineConfig and the arena's `heuristic-noidlecrew`.
	PriceIdleCrew bool
	// PriceGodDevotion prices the cast of a God whose devotion gate is
	// not met as the enchantment it enters as, not the creature its
	// printed type line names (#6659, god_devotion.go): Heliod,
	// Sun-Crowned with three white pips out is no 5/5. Off (the arena's
	// `heuristic-nogoddevotion`) the printed body is priced.
	PriceGodDevotion bool
	// SacrificeDyingAnyway prices a permanent sacrificed to pay a cost
	// by the chance the bot would have kept it (ADR 0126 §7,
	// sacrifice.go): a target of an opponent's spell or ability on the
	// stack is kept with 1 − RemovalConfidence, one a declared sweep on
	// the stack would remove is not kept, and so is a creature losing
	// its combat once blockers are declared. A move whose only non-mana
	// cost is such a sacrifice clears LeftoverThreshold, because it
	// spends nothing the bot would otherwise keep. Off (the zero value)
	// charges the whole board value, the pre-S66 price.
	SacrificeDyingAnyway bool
	// SacrificeExiledAnyway prices sacrificing a permanent an opponent's
	// item on the stack is about to exile (RemovesByExile) at nothing, and
	// credits its own death triggers at DeathPayoff; a mana ability that
	// sacrifices it (Ashnod's Altar) is priced as that sacrifice, and
	// Layer A lets such a window through (sacrifice_exiled.go, #6850).
	// Off (the baseline and the arena's `heuristic-noexiledsacrifice`)
	// an exile is read as any removal.
	SacrificeExiledAnyway bool
	// SacrificeExiledTriggers reads a triggered item on the stack for
	// SacrificeExiledAnyway by its source's row: Oblivion Ring's exile,
	// Agent of Treachery's steal (sacrifice_exiled.go, #6850). Off (the
	// baseline and the arena's `heuristic-noexiledtriggers`) only spells
	// and activations count.
	SacrificeExiledTriggers bool
	// DeathPayoff is what each `death_payoff` row on a permanent the bot
	// controls (Blood Artist, Zulaport Cutthroat, Bastion of
	// Remembrance) adds to every creature it sacrifices (ADR 0126 §7).
	// Zero is the pre-S66 price.
	DeathPayoff float64
	// PriceTokenPayoffs adds, to every creature token a declared purpose
	// makes, what the bot's own creature-enter payoffs pay for it
	// (#3165, token_payoff.go): Purphoros's 2 damage, Impact Tremors's 1.
	// It also prices a token maker whose count is read from the board
	// (Krenko, Mob Boss: X Goblins) at TokenWeight per token. Off (the
	// zero value) prices a token by TokenWeight alone, and Krenko's
	// activation at the flat ActivateBase.
	PriceTokenPayoffs bool
	// PriceCastEnterPayoffs adds, to a creature cast, what the bot's own
	// declared creature-enter rows pay as the creature enters: Purphoros's
	// damage, Guardian Project's card, Tribute to the World Tree's card or
	// counters (cast_enter_payoff.go, #7317's first step). Off (the
	// baseline and the arena's `heuristic-castenterflat`) a creature spell
	// is priced by its own body and rows alone.
	PriceCastEnterPayoffs bool
	// PriceEmergeEnterPayoffs adds, to an emerge cast, what the bot's own
	// `fires: creature_emerges` rows pay as the emerged creature enters
	// (Xeketh's loot), unless the cost sacrifices the row's source
	// (emerge_enter_payoff.go, #9597). Off (the baseline and
	// `heuristic-without:PriceEmergeEnterPayoffs`) the row is not read.
	PriceEmergeEnterPayoffs bool
	// PriceSacrificePayoffs prices an optional "you may sacrifice X.
	// When you do, <payoff>" prompt whose trigger row declares the payoff
	// (Purpose.SacrificePayoff, #6984, sacrifice_payoff.go) as the payoff
	// less X's sacrifice cost: Ziatora, Skyfisher Spider, Chitterspitter,
	// Promise of Aclazotz. Off (the zero value) leaves every answer at 0,
	// so "choose nothing" wins.
	PriceSacrificePayoffs bool
	// PriceNamedSacrificePayoffs also prices the payoffs #7668 declares
	// (named_sacrifice_payoff.go): fixed damage, damage only a creature
	// or only an opponent or planeswalker can take, "destroy target
	// creature", +1/+1 counters on the source. It also leaves out of
	// every sacrifice payoff a permanent that can't be its target
	// (hexproof, shroud, protection). Needs PriceSacrificePayoffs. Off
	// (BaselineConfig and the arena's
	// `heuristic-without:PriceNamedSacrificePayoffs`) such a payoff is
	// worth nothing, so Bolg of the North's prompt is declined. On in
	// DefaultConfig.
	PriceNamedSacrificePayoffs bool
	// SacrificePickReadsPayoff adds, to each answer of a sacrifice_choice
	// that the bot's own triggered row asks, the payoff that row declares
	// (Purpose.SacrificePayoff) for the permanent named, and prices
	// SacrificePayoff.DrawsAtPower at the sacrificed creature's power in
	// cards (#7804, sacrifice_power_payoff.go): Altar of the Wretched gives
	// up a 2-power creature, not a 0-power one. Off (the zero value)
	// prices the pick as the sacrifice alone, as before.
	SacrificePickReadsPayoff bool
	// PriceEachSacrificePayoff prices an "any number" sacrifice whose row
	// pays once for each permanent given up (SacrificePayoff.Each) as the
	// sum, over the permanents named, of the payoff less each one's
	// sacrifice cost, and a declared token body (TokenPower,
	// TokenToughness, TokenKeywords) at tokenBodyValue in place of
	// TokenWeight (#9900, sacrifice_each_payoff.go: Angelic Aberration
	// trades an Eldrazi Spawn for a 4/4 flying Angel). Needs
	// PriceSacrificePayoffs. Off (BaselineConfig and the arena's
	// `heuristic-without:PriceEachSacrificePayoff`) every answer to such a
	// pick of two or more scores 0 and "choose nothing" wins.
	PriceEachSacrificePayoff bool
	// FabricateFeedsPayoff answers fabricate's counters-or-Servos confirm
	// (AcceptCounters, DeclineTokens) by what each side is worth while one
	// of the bot's own triggers on the stack pays for each creature it
	// sacrifices (#10185, fabricate_payoff.go: Angelic Aberration waits
	// for the Servo, a 4/4 flying Angel). Needs PriceEachSacrificePayoff.
	// Off (BaselineConfig and the arena's
	// `heuristic-without:FabricateFeedsPayoff`) the confirm takes the
	// counters, as before.
	FabricateFeedsPayoff bool
	// PriceClassLevels prices a Class's "{cost}: Level N" row by what
	// the level adds (the row's level_adds, read as an engine's yield)
	// in place of the flat ActivateBase, never below it
	// (class_level.go, #7080). On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-flatclasslevels`.
	PriceClassLevels bool
	// PriceClassLevelEffects adds to a level-up's price what
	// PriceClassLevels' yield leaves out: a "becomes level N" trigger's
	// one firing (Fires becomes_level) and a repeating row's +1/+1
	// counters on each of the bot's creatures (class_level.go, #7080).
	// On in DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-noclasseffects`.
	PriceClassLevelEffects bool
	// PriceClassLevelCasts adds to a level-up's price a level row that
	// fires on each spell the bot casts (Fires you_cast: Stormchaser's
	// Talent 3's Otters, Sorcerer Class 3's damage, Leader's Talent 3's
	// team counters, Bard Class 3's impulse), once per qualifying spell
	// in hand over engineTurns (class_level_casts.go, #7080). On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-noclasscasts`.
	PriceClassLevelCasts bool
	// PriceClassLevelBoard prices the level-ups whose worth is counted
	// from the bot's board, hand and graveyard (class_level_board.go,
	// #7080): Alchemist's Talent 3 by the spells its Treasures will pay
	// for, Wizard Class 3 by its draw steps, a gated anthem by the
	// creatures it reaches, a graveyard return by the best card there. On
	// in DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-without:PriceClassLevelBoard`.
	PriceClassLevelBoard bool
	// ClassLevelsNotSinks keeps a Class's level-up row whose level_adds
	// declare what it buys from being taken last as SinkManaLast takes
	// a mana sink (class_level.go, classLevelOneShot): each level is
	// gained once, so it competes with the turn's casts on its price,
	// as OneShotCountersNotSinks lets monstrosity. It still waits for
	// the main phase and the stack as a sink does (#7080). On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-noclasseffects`.
	ClassLevelsNotSinks bool
	// HostExileNotSink keeps an Aura's "exile enchanted creature" row
	// (Purpose.ExilesHost: Redemption Arc, Cooped Up) from being taken last
	// as SinkManaLast takes a mana sink (host_exile_sink.go, #10111's
	// sibling #10121): the host and the Aura leave together, so the row is
	// used once and competes with the turn's other moves on its price. Off,
	// `heuristic-without:HostExileNotSink`, Redemption Arc's exile of a 6/6
	// (+11.96) lost its last {1}{W} to a 0.50 surveil, and the 6/6 swung
	// for the kill. On in DefaultConfig; off in BaselineConfig.
	HostExileNotSink bool
	// BeforeCastYieldsToOwnLoyalty keeps LoyaltyBeforeCast from firing a
	// plus ability when another loyalty ability of the same planeswalker
	// is priced higher (loyalty_before_cast.go, #8186): the plus spends
	// the walker's one activation this turn, and Grist's +1 Insect
	// (+1.44) went before a sorcery over its own −2 kill (+5.31). On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-without:BeforeCastYieldsToOwnLoyalty`.
	BeforeCastYieldsToOwnLoyalty bool
	// PriceEnterDamage prices a permanent whose enters trigger deals
	// damage to a creature an opponent controls (Purpose.EntersDamagesCreature)
	// by the best opposing creature that damage kills (enter_damage.go,
	// #8051: Skysovereign, Consul Flagship). On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-without:PriceEnterDamage`.
	PriceEnterDamage bool
	// PriceOpposingYield prices an opposing engine, as a removal target,
	// with what its declared firing rows (ADR 0241's `fires`: Smothering
	// Tithe, Rhystic Study, Sheoldred, the Apocalypse) will yield its
	// controller over engineTurns turns (opposing_yield.go, #6719). Off
	// (the baseline and the arena's `heuristic-noopposingyield`) it is
	// priced as its body, as before.
	PriceOpposingYield bool
	// PriceCommanderGrants prices a Background that declares what it
	// gives a commander creature (Purpose.CommanderGrant, ADR 0251) by
	// the commander creature it goes on, both when the bot casts it and
	// as a removal target: more with one on the battlefield or a turn
	// from it, and with none a poorer target (commander_grant.go,
	// #8402: Noble Heritage was +3.00 either way). On in DefaultConfig;
	// off in BaselineConfig and the arena's
	// `heuristic-without:PriceCommanderGrants`.
	PriceCommanderGrants bool
	// GrantYieldsToCastableCommander gives a Background no in-reach credit
	// for its commander creature while the bot can cast that commander now
	// but not beside it, except what the commander's entry fires
	// (commander_grant.go, #8644: Inspiring Leader went down ahead of a
	// castable Abdel Adrian, who waited a turn). On in DefaultConfig; off
	// in BaselineConfig and the arena's
	// `heuristic-without:GrantYieldsToCastableCommander`.
	GrantYieldsToCastableCommander bool
	// VoidSelfTargetSacrifice prices an activation whose cost sacrifices
	// its source, with that source as its only pick, at minus the
	// source: the ability cannot resolve (self_target_sacrifice.go,
	// #7182). On in DefaultConfig; off in BaselineConfig and
	// the arena's `heuristic-selftargetsac`.
	VoidSelfTargetSacrifice bool
	// PriceFlickers prices an opposing pick a clause exiles and returns to
	// the battlefield (TargetPurpose.Flickers, Eldrazi Confluence) as
	// removal only on a token, and at nothing otherwise (flicker_picks.go,
	// #7086). On in DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-noflickers`.
	PriceFlickers bool
	// PriceDelayedFlickers prices an opposing pick a clause exiles and
	// returns at a later step (TargetPurpose.FlickersLater, The Eternal
	// Wanderer's +1) as phaseOutShare of removal, and a token as removal
	// (flicker_later.go, #7877). Off, the pick is priced as removed for
	// good. On in DefaultConfig; off in BaselineConfig.
	PriceDelayedFlickers bool
	// FlickerSparesEntersPicks prices a declared flicker, at once or
	// later, of an opponent's nontoken permanent with a "when this
	// enters" row at no more than taking it out of combat: it comes back
	// and its enters trigger fires again for its controller
	// (flicker_enters_pick.go, #8028). Off (the baseline and
	// `heuristic-without:FlickerSparesEntersPicks`) a delayed flicker's
	// pick keeps phaseOutShare of its removal price, and Roon's exile of
	// Avenger of Zendikar is still among the bot's best moves.
	FlickerSparesEntersPicks bool
	// PriceSagaChapters prices removal at an opposing noncreature Saga by
	// the share of its chapters still to come (saga_chapters.go, #6719):
	// The Mending of Dominaria at lore 1 of 3 at two thirds. Off, the
	// arena's `heuristic-wholesagas`, it is priced as a whole permanent,
	// as before. On in DefaultConfig; off in BaselineConfig.
	PriceSagaChapters bool
	// PriceOpposingPayoffs adds to PriceOpposingYield an opposing
	// permanent's creature-enter and cast payoff rows, which say what
	// they pay but not how often (opposing_payoffs.go, #7211): Purphoros,
	// God of the Forge's 2 damage to each opponent per creature, and
	// Guttersnipe's per instant or sorcery. Off, the arena's
	// `heuristic-nopayoffengines`, they are priced as the body, as before.
	// On in DefaultConfig; off in BaselineConfig.
	PriceOpposingPayoffs bool
	// PriceOpposingCastEngines adds to PriceOpposingYield an opposing
	// permanent's "whenever you cast" rows, at what they make over the
	// engine window, and a trigger doubler's extra firings of them
	// (opposing_cast_engines.go, #10033): Third Path Iconoclast's Soldier
	// a spell, twice beside Veyran, Voice of Duality. Off, they are
	// priced as the body, as before. On in DefaultConfig; off in
	// BaselineConfig.
	PriceOpposingCastEngines bool
	// SacrificeDiesCredit prices a sacrificed creature with a dies row
	// at its body less what the row pays, and a land at a mana source
	// more while the hand or command zone waits on mana
	// (sacrifice_dies.go, #6901): Solemn Simulacrum over a land for
	// Korvold. DamageByKills prices a
	// combat damage assignment by what each blocker it kills is worth,
	// an anthem lord with the bonus it gives (damage_kills.go).
	// FoodByLife answers "a Food or a Treasure" by the life the Food
	// buys against the mana the Treasure adds (food_treasure.go). Off,
	// the arena's `heuristic-flatchoices`, all three are as before. On
	// in DefaultConfig; off in BaselineConfig.
	SacrificeDiesCredit bool
	// PriceConvertPicks prices a choose_cards pick that sends an exiled
	// card to its owner's graveyard for a token (Currency Converter's
	// Treasure or 2/2 Rogue) by the token it makes (convert_pick.go,
	// #6764 judged22). Off (the baseline and the arena's
	// `heuristic-convertflat`) every answer keeps choose_cards' flat
	// price and the bot chooses nothing after paying the activation.
	PriceConvertPicks bool
	// SacrificePickPayoffs credits a sacrifice the bot chooses among its
	// own creatures (an edict, Fleshbag Marauder) with the death_payoff
	// rows it keeps, as sacrificeCost does for a sacrifice paid as a
	// cost (sacrifice_pick.go, #7241, #3615 judged24): its own Fleshbag
	// Marauder took Vindictive Vampire over the spent Marauder. Off (the
	// baseline and the arena's `heuristic-sacpickflat`) a pick is
	// sacrificeLoss alone.
	SacrificePickPayoffs bool
	// SacrificeKeepsEngines prices a keep pick ("choose a creature you
	// control to keep; you sacrifice the rest", Promise of Loyalty) by
	// what it sacrifices, and adds to a sacrifice of the bot's own
	// permanent what its declared anthems, landfall rows and yield make
	// (sacrifice_engine.go, #7401, #3615 judged37): it kept a Bird token
	// over Emeria Angel and gave The Eldest Reborn its Stridehangar
	// Automaton over the Thopter it pumps. Off (the baseline and the
	// arena's `heuristic-sacengineflat`) a keep pick is priced as a
	// give-up and a sacrifice by sacrificeLoss alone.
	SacrificeKeepsEngines bool
	// SacrificePicksReadBoard prices an edict's pick (a choose_cards
	// prompt that sacrifices) from the battlefield's copy of each
	// permanent, its landfall payoffs and yield included, as a
	// sacrifice_choice is priced (sacrifice_board.go, #7615). Off (the baseline), the prompt's own
	// copy is priced, which carries no ability rows, anthems or grants, so
	// an engine costs its body alone.
	SacrificePicksReadBoard bool
	// ChargeFreedExiles charges a permanent of the bot's that holds an
	// opponent's card in exile "until this leaves the battlefield" with
	// that card, wherever the bot gives the holder up or loses it in combat
	// (freed_exiles.go, #9468, data137). Off (the baseline and
	// `heuristic-without:ChargeFreedExiles`) an edict took Bronzebeak
	// Foragers over a neutered Charismatic Conqueror and gave an opponent
	// Florian back.
	ChargeFreedExiles bool
	// TappedFlickers prices a flicker of the teammate's permanent as one of
	// the bot's own, and a row that returns its pick tapped (Eldrazi
	// Displacer) by that tap too (tapped_flicker.go, #9691). On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-without:TappedFlickers`.
	TappedFlickers bool
	// OwnFlickersPriced prices a declared flicker of the bot's own
	// permanent (TargetPurpose.Flickers, Eldrazi Confluence's second
	// mode) by what it does to it: a token is gone, and a nontoken
	// permanent with no enters trigger, out of combat and with nothing
	// on the stack at it, gains nothing (flicker_picks.go, #7274). Off
	// (the baseline and `heuristic-ownflickerflat`) such a pick keeps
	// the flat OwnPermanentTarget.
	OwnFlickersPriced bool
	// FlickerChargesEquipment charges a declared flicker of the bot's own
	// creature SpellPerMana per mana of the equip cost of each of the
	// bot's Equipment attached to it, which falls off (CR 400.7,
	// own_flicker_equipment.go, #8372). Off (the baseline), the
	// Equipment is not counted, and a host with nothing to repeat ties
	// declining an "up to one" flicker.
	FlickerChargesEquipment bool
	// OwnFlickerChargesLoss charges a declared flicker of the bot's own
	// nontoken permanent with what does not come back (CR 400.7): a
	// creature's +1/+1 counters, less its -1/-1 counters, or the whole
	// creature when its toughness without them is 0 (Hangarback Walker),
	// and the bot's own Auras on it, which go to the graveyard
	// (flicker_loss.go, #8223). Off (the baseline), Cloudshift reset a
	// creature's counters for nothing.
	OwnFlickerChargesLoss bool
	// OwnFlickerResetsLoyalty prices a declared flicker of the bot's own
	// planeswalker by the loyalty it comes back with (CR 306.5b): a cost
	// above its printed loyalty, a gain below it (flicker_loss.go,
	// #8223). Off (the baseline and
	// `heuristic-without:OwnFlickerResetsLoyalty`) loyalty is not counted.
	OwnFlickerResetsLoyalty bool
	// RememberEnterPayoffs reads a returning graveyard creature's
	// declared creature_enters damage (Witty Roastmaster, #6923) from
	// the rows the policy saw on a card of the same name earlier in the
	// game, on the battlefield, in a hand or on the stack. Since
	// #6699 a face-up graveyard card carries its own rows, read first. Read only with
	// PriceMassReturns. Off (the zero value) counts only the payoffs
	// that survive on the battlefield (Purphoros).
	RememberEnterPayoffs bool
	// PriceRowSacrificePayoffs prices an activated row of the bot's own
	// that declares a SacrificePayoff ("you may sacrifice a creature.
	// When you do, …") at the best creature to give up for it, and
	// answers the prompt it asks as a triggered row's is answered
	// (row_sacrifice_payoff.go, #7081): Grist, the Hunger Tide's −2.
	// Off, the arena's `heuristic-norowsacpayoffs`, the row keeps the
	// flat activation price and its prompt is declined. On in
	// DefaultConfig; off in BaselineConfig.
	PriceRowSacrificePayoffs bool
	// SacrificePayoffReadsLeftSource answers a "you may sacrifice …
	// When you do, …" prompt whose source has left the battlefield
	// before its own ability resolved from that source's last known
	// information: the bot's graveyard or exile view of it, while its
	// ability from it is on the stack (left_source_payoff.go, #7771).
	// Grist, the Hunger Tide's −2 from 2 loyalty. Off, every answer is
	// "unrecognised choice" and "choose nothing" wins. On in
	// DefaultConfig; off in BaselineConfig.
	SacrificePayoffReadsLeftSource bool
	// PriceSacrificeLoss prices a permanent the bot must sacrifice by
	// what losing it for good costs: no discount for being tapped or
	// summoning sick this turn, a card more than a token, and its own
	// commander's recast (sacrifice_loss.go, #3615). Off, it is the board
	// value, and the bot gave up a commander or a creature it had just
	// cast to keep a token. On in DefaultConfig; off in BaselineConfig
	// and the arena's `heuristic-nosacrificeloss`.
	PriceSacrificeLoss bool
	// SacrificeReadsStun takes off a sacrificed creature's price the share
	// of its body that its stun counters idle (sacrifice_stunned.go, #9595): each
	// counter is an untap it misses (CR 122.1d). Off, The Watcher in the
	// Water with nine stun counters was priced as an untapped 9/9, so the
	// bot emerged Tromokratis off its commander Xeketh instead (judged118,
	// seed 11800301 turn 5). On in DefaultConfig; off in BaselineConfig.
	SacrificeReadsStun bool
	// AltCostSacrificeLoss prices a permanent an alternative cost
	// sacrifices (Flare of Denial's nontoken blue creature) as the
	// sacrifice it is (alt_cost_sacrifice.go, #7976): sacrificeLoss, not
	// its board price, less the chance it dies anyway; a counter credits
	// no save of a permanent its own cost sacrifices; and keepsCounter
	// counts that permanent as a second card spent, as Force of
	// Negation's pitched card. Off (the baseline and
	// `heuristic-without:AltCostSacrificeLoss`) the bot sacrificed
	// Faerie Mastermind to counter the Infernal Grasp aimed at it, and
	// its tapped commander Dragonlord Ojutai to counter an Imperiosaur.
	AltCostSacrificeLoss bool
	// OutletChargesCommander charges the bot's own commander, sacrificed
	// to pay an activated ability's or a spell's cost (Yawgmoth's "Pay 1
	// life, Sacrifice another creature", Deadly Dispute), what
	// sacrificeLoss charges an edict for it: CommanderBonus and the tax
	// of the recast, less the chance it dies anyway
	// (outlet_commander.go, #8554). Off (the baseline and
	// `heuristic-without:OutletChargesCommander`) the bot gave Teysa
	// Karlov to Yawgmoth for a card and a -1/-1 counter the turn it
	// recast her.
	OutletChargesCommander bool
	// SacrificeCostKeepsEngines charges a creature sacrificed to pay an
	// activated ability's or a spell's cost what it makes (engineLoss, as an
	// edict does), and a stolen commander what the bot's own costs
	// (sacrificed_engine_cost.go, #9470, data137). Off (the baseline and
	// `heuristic-without:SacrificeCostKeepsEngines`) the bot gave up a
	// stolen Chatterfang to kill a 2/1.
	SacrificeCostKeepsEngines bool
	// PricePlaneswalkerLoyalty prices a planeswalker's cast with its
	// printed loyalty as counters, as the board prices it once it
	// resolves (engine_value.go, #6595). Off, the card in hand had no
	// loyalty. On in DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-noengines`.
	PricePlaneswalkerLoyalty bool
	// PriceExposedLoyalty charges a minus loyalty ability for the
	// planeswalker it leaves within one opposing attacker's reach, where
	// its loyalty now is out of that reach (exposed_loyalty.go, #7720).
	// On in DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-without:PriceExposedLoyalty`.
	PriceExposedLoyalty bool
	// SignatureBeforeOathbreakerExit casts the bot's signature spell from
	// the command zone before a loyalty activation that takes its
	// Oathbreaker to 0 and locks the spell (oathbreaker_guard.go, #8690,
	// rule 906.11). On in DefaultConfig; off in BaselineConfig and the
	// arena's `heuristic-without:SignatureBeforeOathbreakerExit`.
	SignatureBeforeOathbreakerExit bool
	// PriceSacOutlets prices a permanent whose only mana abilities
	// sacrifice another permanent (Ashnod's Altar) as a utility permanent
	// and a sacrifice outlet for the bot's death payoffs, not as a mana
	// source (engine_value.go, #6595). On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-noengines`.
	PriceSacOutlets bool
	// PriceEngineYield prices an engine permanent's cast by what its
	// declared rows yield over the bot's next turns: a row's `fires`
	// times what one firing does, a +1/+1 counter doubler and a riot
	// grant by the counters the bot expects to put (engine_yield.go,
	// #6595). On in DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-noyield`.
	PriceEngineYield bool
	// DeathsAnyCreature counts, for a death payoff that also fires on
	// another player's creature's death (Blood Artist, Falkenrath Noble,
	// Syr Konrad), the opponents' creatures the bot expects to die over
	// its next turns in that payoff's yield and in Sanguine Bond's
	// (death_drain.go, #6595). Needs DeathDrains. On in DefaultConfig;
	// off in BaselineConfig and the arena's `heuristic-noengines6`.
	DeathsAnyCreature bool
	// DevourCommander is what eating the bot's own commander costs on
	// top of its board value (#2419, devour.go): a commander is the
	// win condition and a recurring cast, never fodder.
	DevourCommander float64
	// DevourPermanent is the flat premium on eating a nontoken
	// creature, over and above its stats: a card on the board is an
	// ability the stat line does not show, where a token is just a body.
	DevourPermanent float64
	// DevourCountsCounterRows adds, to what a devoured creature's counters
	// buy, the tokens the devourer's own upkeep row makes for each of them
	// (Mycoloth's Saprolings), less the chance it dies first
	// (devour_counter_rows.go, #9419). Off (the baseline and the arena's
	// `heuristic-without:DevourCountsCounterRows`) a counter is a point of
	// power and of toughness.
	DevourCountsCounterRows bool
	// SpendDoomedLoyalty gives a minus ability back the share of its
	// loyalty cost that the opponents' next swing would take with the game
	// (doomed_loyalty.go, #7620). On in DefaultConfig; off in
	// BaselineConfig.
	SpendDoomedLoyalty bool
	// ChargeCreatureSelfSacrifice charges an unpriced, untargeted row of a
	// nontoken creature's own that sacrifices it for the creature, scaled by
	// the chance it is dying anyway (creature_self_sacrifice.go, #3615
	// judged42). Off (the baseline and the arena's
	// `heuristic-freecreaturesac`) such a row keeps the flat activation price
	// with the creature free, and Whisperwood Elemental was sacrificed with
	// no sweep in sight.
	ChargeCreatureSelfSacrifice bool
	// OutletFeedsPayoffs prices a permanent that is the bot's first free
	// sacrifice outlet by the death payoffs it feeds (outlet_payoffs.go,
	// #6699).
	OutletFeedsPayoffs bool
	// PriceOwnEdictEngines prices the bot's own permanent that makes the
	// opponents sacrifice a creature for each of its deaths (Grave Pact)
	// by the creatures those edicts take (own_edict_engine.go, #9281). On
	// in DefaultConfig; off in BaselineConfig.
	PriceOwnEdictEngines bool
	// PriceLegendKeep prices the legend rule's "keep one" prompt
	// (CR 704.5j) by what the permanents that go are worth at
	// sacrificeLoss, so the card stays over its token and an untapped
	// copy over a tapped one (legend_keep.go, #7594). Off, the arena's
	// `heuristic-without:PriceLegendKeep`, the first listed is kept, as
	// before. On in DefaultConfig; off in BaselineConfig.
	PriceLegendKeep bool
	// PriceLandingSacrifice adds to a planeswalker's cast the "you may
	// sacrifice a creature. When you do, …" ability it can use the turn it
	// lands (Grist, the Hunger Tide's −2; landing_sacrifice.go, #7652).
	// Off (the baseline) such a walker is cast at its body alone.
	PriceLandingSacrifice bool
	// PriceTypedEnterTriggers adds, to a creature cast, the bot's own
	// creature-enter rows that need a creature subtype the card has: their
	// printed amounts, and the best steal of one that threatens its target
	// (typed_enter_triggers.go, #7317). PriceCastEnterPayoffs prices the
	// rows any creature fires. Off (the baseline and
	// `heuristic-without:PriceTypedEnterTriggers`) Gemcutter Buccaneer
	// beside Coercive Recruiter is a 1/3.
	PriceTypedEnterTriggers bool
	// PriceKeepLegs prices each leg of The Eternal Wanderer's "choose
	// the creature that player keeps" by what is kept: an opponent's at
	// minus its value, the bot's own at what losing it would cost
	// (keep_leg.go, #7768, judged54: Mondrak and Purphoros kept over 1/1
	// tokens). Off (the baseline and the arena's
	// `heuristic-without:PriceKeepLegs`) the first listed is named.
	PriceKeepLegs bool
	// OutletSacrificesLast prices an outlet's sacrifice of itself, in a
	// dying-anyway window where the same row offers other doomed
	// sacrifices, just under the cheapest of them, so the outlet goes
	// last. Off (the baseline) Viscera Seer scried off itself under its
	// own wipe while Skeleton Pirate and Cordial Vampire died for nothing
	// (outlet_last.go, #7853, judged59).
	OutletSacrificesLast bool
	// KeepLastOutlet charges a sacrifice of the bot's only free sacrifice
	// outlet, while it is not dying anyway, Config.DeathPayoff for each
	// death payoff that stays, per creature that stays (up to
	// outletFodderCap). Off (the baseline and
	// `heuristic-without:KeepLastOutlet`) Viscera Seer, tapped under
	// Kinjalli's Sunwing, scried off itself beside Syr Konrad and
	// Falkenrath Noble (last_outlet.go, #3615 bot192).
	KeepLastOutlet bool
	// EdictKeepsLastOutlet charges the same last-outlet price in an
	// edict's pick (both choices.go paths: "each player sacrifices a creature",
	// Grave Pact, Fleshbag Marauder), which KeepLastOutlet's cost path
	// never reaches. Off (the baseline and
	// `heuristic-without:EdictKeepsLastOutlet`) Viscera Seer went to an
	// edict beside Syr Konrad over a spent Accursed Marauder
	// (last_outlet.go, #9261, judged114).
	EdictKeepsLastOutlet bool
	// KeepDeathPayoff charges a sacrifice of a permanent with death_payoff
	// rows, while another free sacrifice outlet of the bot's stays and the
	// payoff is not dying anyway, Config.DeathPayoff for each of its rows,
	// times each death's triggers, per creature that stays (up to
	// outletFodderCap). Off (the baseline and
	// `heuristic-without:KeepDeathPayoff`) Carrion Feeder ate Blood Artist
	// for its counter beside three Spirit tokens (keep_payoff.go,
	// #9118).
	KeepDeathPayoff bool
	// EdictKeepsDeathPayoff charges an edict's pick of a permanent with
	// death_payoff rows the deaths it would still turn into drains, as
	// KeepDeathPayoff charges a sacrifice cost (edict_payoff_keep.go,
	// #9296): each row, times each death's triggers, for each creature that
	// stays but one (the tokens only when no sacrifice outlet stays). Off (the
	// baseline and `heuristic-without:EdictKeepsDeathPayoff`) Teysa
	// Karlov's Nadier's Nightblade went to an edict over the two Spirit
	// tokens it drains for (seed 2600301, round 5).
	EdictKeepsDeathPayoff bool
	// KeepSweptPayoff charges a sacrifice of the bot's own death payoff,
	// while a sweep on the stack kills it, Config.DeathPayoff for each of
	// its death_payoff rows for each other creature the same sweep kills
	// that the row sees die (swept_payoff_keep.go, #10323): a swept
	// payoff still sees them (CR 603.10a). Off (the baseline and
	// `heuristic-without:KeepSweptPayoff`) Syr Konrad went to Carrion
	// Feeder in answer to the bot's own Damnation, priced "its deaths
	// drain 36 for lethal", and the wipe drained nothing (seed 18620403).
	KeepSweptPayoff bool
	// OwnFlickerRepeatsEnters prices a declared flicker of the bot's own
	// nontoken permanent with an enters trigger by what that trigger
	// does again (entersValue of its declared purpose), so Ghostly
	// Flicker picks Cloudblazer over a Forest (flicker_picks.go, #8029).
	// Off (the baseline and `heuristic-without:OwnFlickerRepeatsEnters`)
	// such a pick keeps the flat own-permanent price.
	OwnFlickerRepeatsEnters bool
	// OwnDelayedFlickersPriced prices a declared delayed flicker of the
	// bot's own permanent (TargetPurpose.FlickersLater: Venser, the
	// Sojourner's +2, Roon of the Hidden Realm) as ownFlickerValue prices
	// one at once: a token costs what it is worth, a pick with an enters
	// trigger gains what that trigger does again, and one with nothing to
	// repeat gains nothing (flicker_later.go, #8029, bot238). Off (the
	// baseline and `heuristic-without:OwnDelayedFlickersPriced`) the
	// bot's own pick kept the flat own-permanent price, so Venser's +2
	// tied Peregrine Drake with its own Clue token.
	OwnDelayedFlickersPriced bool
	// ModeFlickerPicks prices a modal trigger's bullet that declares a
	// flicker (TargetPurpose.Flickers or FlickersLater: Charming Prince's
	// third bullet) by its best pick, as flickerValue and
	// delayedFlickerValue price it, both when the bullet is chosen and
	// when its target is (mode_flicker.go, #8029). Off (the baseline and
	// `heuristic-without:ModeFlickerPicks`) such a bullet was worth
	// nothing, since its clause can pick the bot's own, and its pick was
	// priced flat: a token tied a creature with an enters trigger.
	ModeFlickerPicks bool
	// PriceSpareUtilityTokens prices a utility token (Blood, Clue, Food,
	// Map) sacrificed to pay a cost at spareUtilityTokenCost (0.30) when
	// the bot keeps at least SpareUtilityTokenKeep others of its name
	// (spare_utility_token.go, #8354). Off (the baseline and
	// `heuristic-without:PriceSpareUtilityTokens`) the eleventh Blood cost
	// its board value, 1.60, and Laurine's goad was paid with Thought
	// Vessel instead.
	PriceSpareUtilityTokens bool
	// SpareUtilityTokenKeep is how many copies of a utility token the bot
	// keeps at their full price under PriceSpareUtilityTokens.
	SpareUtilityTokenKeep int
	// ExposedLoyaltyBestLine charges a minus loyalty ability, against a seat
	// with a castable signature burn spell (SignatureBurnReach), from the
	// best loyalty the walker could reach this turn, its loyalty now or
	// after its best plus ability on offer, rather than its loyalty now
	// (exposed_loyalty.go, #8691). Off, a walker already in reach was
	// charged nothing for staying there, so Garruk Wildspeaker on 3 beside
	// a castable Bolt took his −1 over the +1 that moves him out of it.
	// Needs PriceExposedLoyalty and SignatureBurnReach. On in DefaultConfig
	// with GradedBurnReach (bot352): without it, the pair measured level to
	// below even (docs/bot-measurements/8691-a-minus-into-a-signature-bolt.md).
	// Off in BaselineConfig.
	ExposedLoyaltyBestLine bool
	// SignatureBurnReach counts an opponent's castable damage signature
	// spell (Lightning Bolt in the command zone at an Oathbreaker table,
	// rule 906.12 brings it back after every cast) in that seat's reach on
	// the bot's walker (exposed_loyalty.go, #8691). Needs
	// PriceExposedLoyalty. Outside an Oathbreaker table no card is a
	// signature spell, so nothing changes there. On in DefaultConfig with
	// ExposedLoyaltyBestLine and GradedBurnReach, off in BaselineConfig.
	SignatureBurnReach bool
	// GradedBurnReach reads a seat's signature burn and its biggest
	// attacker as two reaches, not their sum (exposed_loyalty.go,
	// burnReachChance, #8691). A walker the burn alone finishes, or the
	// attacker alone, is taken with exposedChance; one that needs both, the
	// Bolt after a connected attack, with exposedChance squared. With the
	// sum, most walkers were "already in reach" from their best line too,
	// so the two switches above took the charge off minuses the plain
	// charge made: Garruk Wildspeaker on 3 beside a Goblin Rabblemaster and
	// a castable Bolt (bot352's re-decide of table-B games). Needs
	// SignatureBurnReach. On in DefaultConfig, off in BaselineConfig;
	// `heuristic-without:GradedBurnReach` plays the summed reach.
	GradedBurnReach bool
}

// permanentDefaults sets the shipped values.
func permanentDefaults(c *PermanentConfig) {
	// #8338: a venture is worth half the room it would enter.
	c.PriceVentures = true
	c.VentureWeight = 0.5
	c.PriceVentureTriggers = true
	c.PriceVentureConditions = true
	c.PriceVentureActivations = true
	c.PriceModeVentures = true
	c.PriceHandVentureRows = true
	c.PriceGodDevotion = true
	c.PriceTokenPayoffs = true
	c.PriceCastEnterPayoffs = true
	// #9597: and an emerge cast Xeketh's loot.
	c.PriceEmergeEnterPayoffs = true
	// #6984: an optional sacrifice is worth its payoff.
	c.PriceSacrificePayoffs = true
	// #7668: Bolg of the North, Cavalier of Night, Cornered Crook.
	c.PriceNamedSacrificePayoffs = true
	// #7804: Altar of the Wretched's pick reads its draw.
	c.SacrificePickReadsPayoff = true
	// #9900: Angelic Aberration's Spawns for Angels.
	c.PriceEachSacrificePayoff = true
	// #10185: and fabricate keeps the Servos it would eat.
	c.FabricateFeedsPayoff = true
	// #7080: a Class's level is priced by what it adds.
	c.PriceClassLevels = true
	c.PriceClassLevelEffects = true
	c.PriceClassLevelCasts = true
	c.PriceClassLevelBoard = true
	c.ClassLevelsNotSinks = true
	// #10121: and an Aura's exile of its host.
	c.HostExileNotSink = true
	// #8186: but not over the same walker's dearer ability.
	c.BeforeCastYieldsToOwnLoyalty = true
	// #8051: and one that damages an opposing creature.
	c.PriceEnterDamage = true
	// #6719: and an opposing engine's yield.
	c.PriceOpposingYield = true
	c.PriceCommanderGrants = true
	c.GrantYieldsToCastableCommander = true
	// #7182: Seal of Cleansing is not sacrificed at itself.
	c.VoidSelfTargetSacrifice = true
	// #7086: a flicker removes only a token.
	c.PriceFlickers = true
	// #6719: a Saga is worth the chapters it has left.
	c.PriceSagaChapters = true
	// #7211: an opposing damage payoff, Purphoros, is an engine.
	c.PriceOpposingPayoffs = true
	// #10033: and Third Path Iconoclast, doubled by Veyran.
	c.PriceOpposingCastEngines = true
	// #6901: Solemn's draw, the lord's kill, Food at low life.
	c.SacrificeDiesCredit = true
	// #6764: Currency Converter's pick by the token it makes.
	c.PriceConvertPicks = true
	c.SacrificePickPayoffs = true
	// #7401: a keep pick and an engine's sacrifice.
	c.SacrificeKeepsEngines = true
	// #7615: an edict's pick reads the battlefield.
	c.SacrificePicksReadBoard = true
	// #9468: and with what leaves exile when it goes.
	c.ChargeFreedExiles = true
	c.OwnFlickersPriced = true
	c.TappedFlickers = true
	// #8372: a flicker of a suited-up creature costs its Equipment.
	c.FlickerChargesEquipment = true
	// #8223: and its counters and Auras.
	c.OwnFlickerChargesLoss = true
	c.OwnFlickerResetsLoyalty = true
	c.RememberEnterPayoffs = true
	// #7081: Grist's −2 by what it destroys less what it sacrifices.
	c.PriceRowSacrificePayoffs = true
	// #7771: its prompt after Grist has left the battlefield.
	c.SacrificePayoffReadsLeftSource = true
	// #3615: a sacrifice gives up the token, not the commander.
	c.PriceSacrificeLoss = true
	// #9595: and a stunned creature's body by the untaps it misses.
	c.SacrificeReadsStun = true
	// #7976: an alternative cost's sacrifice is a sacrifice.
	c.AltCostSacrificeLoss = true
	// #8554: an outlet's or a cost's sacrifice of the commander costs its recast.
	c.OutletChargesCommander = true
	// #9470: and of an engine, or a stolen commander, what goes with it.
	c.SacrificeCostKeepsEngines = true
	// #6595: a planeswalker's loyalty and an Altar's outlet.
	c.PricePlaneswalkerLoyalty = true
	c.PriceSacOutlets = true
	c.PriceEngineYield = true
	// #7720: a minus ability that leaves the walker in reach.
	c.PriceExposedLoyalty = true
	// #8690: the signature spell before its Oathbreaker's last loyalty.
	c.SignatureBeforeOathbreakerExit = true
	c.DeathsAnyCreature = true
	// #6655: an enters effect that does nothing now.
	c.ChargeIdleEnters = true
	// #7711: only the row the view marks as the enters row is charged.
	c.IdleEntersReadsEntersMark = true
	// #6715: a walker's cast counts the removal it lands with.
	c.PriceLandingAbility = true
	// #7633: or the sweep.
	c.PriceLandingSweep = true
	// #6615: a crew that can neither attack nor block is not taken.
	c.PriceIdleCrew = true
	c.DevourCommander = 10.0
	c.DevourPermanent = 0.25
	// #9419: Mycoloth's counters make Saprolings.
	c.DevourCountsCounterRows = true
	c.SacrificeDyingAnyway = true
	// #6850: and certainly when an exile is taking it.
	c.SacrificeExiledAnyway = true
	// #6850: Oblivion Ring's trigger too.
	c.SacrificeExiledTriggers = true
	c.DeathPayoff = 0.60
	c.SpendDoomedLoyalty = true
	// judged42: a creature's own undeclared sacrifice row pays for it.
	c.ChargeCreatureSelfSacrifice = true
	c.OutletFeedsPayoffs = true
	// #9281: its own Grave Pact by the creatures it takes.
	c.PriceOwnEdictEngines = true
	// #7594: the legend rule keeps the one worth the most.
	c.PriceLegendKeep = true
	// #7652: a walker's removal behind a sacrifice counts at its cast.
	c.PriceLandingSacrifice = true
	// #7317: a Pirate cast fires the bot's own "another Pirate" rows.
	c.PriceTypedEnterTriggers = true
	// judged54: The Eternal Wanderer's keep legs keep the opponents' least.
	c.PriceKeepLegs = true
	// #7853: under a wipe, an outlet sacrifices itself last.
	c.OutletSacrificesLast = true
	// bot192: the last free outlet keeps itself.
	c.KeepLastOutlet = true
	// #9261: and under an edict.
	c.EdictKeepsLastOutlet = true
	// #9118: a death payoff is not an outlet's fodder.
	c.KeepDeathPayoff = true
	c.EdictKeepsDeathPayoff = true
	// #10323: and a swept payoff keeps the sweep's other deaths.
	c.KeepSweptPayoff = true
	// #8028: a flicker that hands its pick's enters trigger back is no
	// removal.
	c.FlickerSparesEntersPicks = true
	// #7877: a flicker that returns later is not removal for good.
	c.PriceDelayedFlickers = true
	// #8029: and repeats its enters trigger.
	c.OwnFlickerRepeatsEnters = true
	// #8029: a delayed flicker of its own permanent, by what it repeats.
	c.OwnDelayedFlickersPriced = true
	// #8029: and a modal trigger's flicker bullet.
	c.ModeFlickerPicks = true
	// #8354: the fourth Blood is paid before the last rock.
	c.PriceSpareUtilityTokens = true
	c.SpareUtilityTokenKeep = 3
	// #8691: a castable signature Bolt is reach on the bot's walker, read
	// apart from the attacker (GradedBurnReach), from the walker's best
	// line.
	c.ExposedLoyaltyBestLine = true
	c.SignatureBurnReach = true
	c.GradedBurnReach = true
	// #8338: and a venture as a spell is cast or a creature enters.
	c.PriceVentureCastTriggers = true
}

// permanentBaseline turns off what BaselineConfig leaves out.
func permanentBaseline(c *PermanentConfig) {
	c.PriceVentures = false
	c.VentureWeight = 0
	c.PriceVentureTriggers = false
	c.PriceVentureConditions = false
	c.PriceVentureActivations = false
	c.PriceModeVentures = false
	c.PriceHandVentureRows = false
	c.PriceGodDevotion = false
	// §7, sacrifice outlets (PR 8).
	c.SacrificeDyingAnyway = false
	c.SacrificeExiledAnyway = false
	c.SacrificeExiledTriggers = false
	c.DeathPayoff = 0
	c.SpendDoomedLoyalty = false
	// #3165: creature-enter payoffs on tokens.
	c.PriceTokenPayoffs = false
	// #7317: and on creature spells.
	c.PriceCastEnterPayoffs = false
	c.PriceEmergeEnterPayoffs = false
	c.PriceSacrificePayoffs = false
	c.PriceNamedSacrificePayoffs = false
	c.SacrificePickReadsPayoff = false
	c.PriceEachSacrificePayoff = false
	c.FabricateFeedsPayoff = false
	c.PriceClassLevels = false
	c.PriceClassLevelEffects = false
	c.PriceClassLevelCasts = false
	c.PriceClassLevelBoard = false
	c.ClassLevelsNotSinks = false
	c.HostExileNotSink = false
	c.BeforeCastYieldsToOwnLoyalty = false
	c.PriceEnterDamage = false
	c.PriceOpposingYield = false
	c.PriceCommanderGrants = false
	c.GrantYieldsToCastableCommander = false
	c.VoidSelfTargetSacrifice = false
	c.PriceFlickers = false
	c.PriceSagaChapters = false
	c.PriceOpposingPayoffs = false
	c.PriceOpposingCastEngines = false
	c.SacrificeDiesCredit = false
	c.PriceConvertPicks = false
	c.SacrificePickPayoffs = false
	c.SacrificeKeepsEngines = false
	c.SacrificePicksReadBoard = false
	c.ChargeFreedExiles = false
	c.OwnFlickersPriced = false
	c.TappedFlickers = false
	c.FlickerChargesEquipment = false
	c.OwnFlickerChargesLoss = false
	c.OwnFlickerResetsLoyalty = false
	c.RememberEnterPayoffs = false
	c.PriceRowSacrificePayoffs = false
	c.SacrificePayoffReadsLeftSource = false
	c.PriceSacrificeLoss = false
	c.SacrificeReadsStun = false
	c.AltCostSacrificeLoss = false
	c.OutletChargesCommander = false
	c.SacrificeCostKeepsEngines = false
	c.PricePlaneswalkerLoyalty = false
	c.PriceExposedLoyalty = false
	c.SignatureBeforeOathbreakerExit = false
	c.PriceSacOutlets = false
	c.PriceEngineYield = false
	c.DeathsAnyCreature = false
	c.ChargeIdleEnters = false
	c.IdleEntersReadsEntersMark = false
	c.PriceLandingAbility = false
	c.PriceLandingSweep = false
	c.PriceIdleCrew = false
	c.ChargeCreatureSelfSacrifice = false
	c.OutletFeedsPayoffs = false
	c.PriceOwnEdictEngines = false
	c.PriceLegendKeep = false
	c.PriceLandingSacrifice = false
	c.PriceTypedEnterTriggers = false
	c.PriceKeepLegs = false
	c.OutletSacrificesLast = false
	c.KeepLastOutlet = false
	c.EdictKeepsLastOutlet = false
	c.KeepDeathPayoff = false
	c.EdictKeepsDeathPayoff = false
	c.KeepSweptPayoff = false
	c.FlickerSparesEntersPicks = false
	c.PriceDelayedFlickers = false
	c.OwnFlickerRepeatsEnters = false
	c.OwnDelayedFlickersPriced = false
	c.ModeFlickerPicks = false
	c.PriceSpareUtilityTokens = false
	c.SpareUtilityTokenKeep = 0
	c.ExposedLoyaltyBestLine = false
	c.SignatureBurnReach = false
	c.GradedBurnReach = false
	c.PriceVentureCastTriggers = false
}
