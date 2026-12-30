package heuristic

// GraveyardConfig holds the switches and numbers for reanimation,
// returns, mills, dredge and fuel. Config embeds it.
type GraveyardConfig struct {
	// GraveyardDrainFirst makes a cast that takes a creature card out of
	// the bot's graveyard wait for the second main phase while an attacker
	// that will connect counts those cards (graveyard_drain_first.go,
	// #7631: Black Widow, Daring Operative's drain). On in DefaultConfig;
	// off in BaselineConfig and the arena's
	// `heuristic-without:GraveyardDrainFirst`.
	GraveyardDrainFirst bool
	// ReanimationWaitsForSetup charges a reanimation cast what a better
	// creature is worth that a card the bot can use now would put into its
	// graveyard first (Entomb, Buried Alive, a discard outlet), less a
	// turn's wait, and credits that card's cast with it
	// (reanimation_setup.go, #8549). It needs DrawsReadOwnLibrary for the
	// library's creatures. On in DefaultConfig; off in BaselineConfig and
	// `heuristic-without:ReanimationWaitsForSetup`.
	ReanimationWaitsForSetup bool
	// MillsKeepLibrary refuses an optional mill of the bot's own library, a
	// "you may mill" confirm (PendingChoiceView.AcceptMills) or a row whose
	// effect mills it (Purpose.SelfMills), that would leave the library
	// under the floor a mill cost keeps. Off, both are taken whatever the
	// library holds (self_mill.go, #7175). On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-millsfree`.
	MillsKeepLibrary bool
	// CastMillsKeepLibrary declines a cast of a permanent whose enters
	// trigger mills the bot's own library (an enters row's
	// Purpose.SelfMills) when that mill would leave the library under the
	// floor MillsKeepLibrary keeps (enters_self_mill.go, #8375: Deadbridge
	// Chant at a library of 7). On in DefaultConfig; off in BaselineConfig
	// and the arena's `heuristic-without:CastMillsKeepLibrary`.
	CastMillsKeepLibrary bool
	// CastMillsCountX, with CastMillsKeepLibrary, also counts an enters
	// mill counted in the cast's X (an enters row's Purpose.SelfMillsCounted
	// "twice_cast_x") at the move's X (enters_self_mill.go, #10208: a
	// miracle The Master of Keys at X=20 from a library of 33). On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-without:CastMillsCountX`.
	CastMillsCountX bool
	// CastRecurringMillsKeepLibrary, with CastMillsKeepLibrary, also holds
	// a cast to the mills of the permanent's triggers that fire in each of
	// the bot's turns (an upkeep or end-step row's Purpose.SelfMills), once
	// for each turn the floor keeps (recurring_self_mill.go, #10127:
	// Demonic Covenant at a library of 7 and of 12). On in DefaultConfig;
	// off in BaselineConfig and the arena's
	// `heuristic-without:CastRecurringMillsKeepLibrary`.
	CastRecurringMillsKeepLibrary bool
	// PutMillsKeepLibrary holds Winter, Cynical Opportunist's exile pick
	// (exile_put.go) to the same floor: a set holding a permanent whose
	// declared enters mill would leave the library under it is not exiled,
	// since the put that follows may take it (enters_self_mill.go, #8646:
	// Deadbridge Chant put at a library of 14). On in DefaultConfig;
	// off in BaselineConfig and the arena's
	// `heuristic-without:PutMillsKeepLibrary`.
	PutMillsKeepLibrary bool
	// ChargeIdleReturns charges a permanent's cast for its enters trigger
	// that returns a card from the bot's graveyard when no card there is
	// of its kind: Eternal Witness with an empty graveyard
	// (idle_return.go, #6655). On in DefaultConfig; off in BaselineConfig
	// and the arena's `heuristic-without:ChargeIdleReturns`.
	ChargeIdleReturns bool
	// ChargeIdleReanimations charges a noncreature permanent's cast whose
	// value is its enters reanimation (Purpose.EntersReanimates:
	// Necromancy) its body and the card kept for later when no graveyard
	// it takes from holds a card of its kind (idle_return.go, #8547). On
	// in DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-without:ChargeIdleReanimations`.
	ChargeIdleReanimations bool
	// ChargeIdleGraveyardCasts charges a permanent's cast for its enters
	// trigger that casts a card it picks from a graveyard when no
	// graveyard it names holds one: Dire Fleet Daredevil with no instant
	// or sorcery in an opponent's graveyard (idle_graveyard_cast.go,
	// #8424). On in DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-without:ChargeIdleGraveyardCasts`.
	ChargeIdleGraveyardCasts bool
	// SacrificesRecur prices a free sacrifice outlet's activation whose
	// creature the bot's own end step returns (Meren of Clan Nel Toth,
	// Mirko, Obsessive Theorist) by what is left once it is back
	// (recurred_sacrifice.go, #7150: Viscera Seer kept a summoning-sick
	// Elvish Mystic). It extends PriceFreeActivations: off, only a tapped
	// creature given to an outlet that grows is priced so. On in
	// DefaultConfig; off in BaselineConfig.
	SacrificesRecur bool
	// ReturnsPayEnters adds the bot's own creature-enter payoffs to a
	// graveyard row that returns its creature (graveyard_return.go,
	// #7150: Molten Gatekeeper's unearth with Purphoros out). On in
	// DefaultConfig; off in BaselineConfig.
	ReturnsPayEnters bool
	// PriceGraveyardSearch prices a search into the graveyard by what the card
	// does there (library_pick.go, #7147). On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-entombbest`.
	PriceGraveyardSearch bool
	// GraveyardPickByUse prices a card a search puts into the graveyard
	// by its graveyard plans: a reanimation target by how soon it returns,
	// a card that works from there, and Syr Konrad's payoff for a creature
	// card (graveyard_pick.go, #7566). It needs PriceGraveyardSearch. On
	// in DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-entombhand`.
	GraveyardPickByUse bool
	// GraveyardPickReturnedWorth prices a creature card GraveyardPickByUse
	// puts into the graveyard, and the best one already there, as the
	// reanimation that returns it will: its enters effect, static sweep,
	// engine and drain, not its body alone (graveyard_pick_worth.go). On in
	// DefaultConfig; off in BaselineConfig.
	GraveyardPickReturnedWorth bool
	// GraveyardPickMassReturn prices each creature card GraveyardPickByUse
	// puts into the graveyard at its whole worth while the bot holds a
	// mass return it can cast (Living Death, from hand or from its
	// graveyard): that spell brings every creature card back, so a card no
	// better than one already there is one more creature returned, not a
	// backup target (graveyard_pick_mass.go, #9138). On in DefaultConfig;
	// off in BaselineConfig and `heuristic-without:GraveyardPickMassReturn`.
	GraveyardPickMassReturn bool
	// GraveyardLeaversWorthless gives a card that leaves the graveyard as
	// soon as it is put there (CardView.LeavesGraveyard: Worldspine Wurm,
	// Kozilek) no reanimation or graveyard-use price in a search or look
	// into the graveyard (graveyard_pick.go, #7643's audit). On in
	// DefaultConfig; off in BaselineConfig.
	GraveyardLeaversWorthless bool
	// FuelKeepsReanimationTargets prices a creature card in the bot's own
	// graveyard, spent to escape, delve or another exile cost, by what its
	// reanimation plans lose (reanimation_fuel.go, #7899), so Woe Strider
	// exiles a spent sorcery before a reanimation target. On in
	// DefaultConfig; off in BaselineConfig.
	FuelKeepsReanimationTargets bool
	// FuelKeepsGraveyardAbilities prices a nonland card in the bot's own
	// graveyard with an ability that works from there (unearth, scavenge,
	// Bridge from Below's triggers, a granted one), spent to escape, delve
	// or another exile cost, as a card it can still cast from there
	// (graveyard_ability_fuel.go, #9054). On in DefaultConfig; off in
	// BaselineConfig.
	FuelKeepsGraveyardAbilities bool
	// PriceReturnedCards prices a graveyard card that one of the bot's spells
	// or abilities returns, or lets it cast, by what the card does when it
	// comes back: its body, enters effect and engine on the battlefield, its
	// cast less the turns its mana is short in hand, and the spell's own
	// effect for a free cast. Off, a return is the body or the mana value
	// (returned_card.go, #6699). On in DefaultConfig; off in BaselineConfig
	// and the arena's `heuristic-noreturnedcards`.
	PriceReturnedCards bool
	// PriceEachPlayerReanimation prices a spell or an enters trigger that
	// has each player return a creature card from their own graveyard
	// (EachPlayerReanimates: Exhume, Crypt Champion) by the best creature
	// each seat gets back, and Exhume in the bot's graveyard, picked to
	// return to its hand, by the same (each_reanimates.go, #7579). Off,
	// Exhume is priced by its mana value. On in DefaultConfig; off in
	// BaselineConfig and the arena's
	// `heuristic-without:PriceEachPlayerReanimation`.
	PriceEachPlayerReanimation bool
	// ReturnRowSkipsCastable ranks below the pass an activation that does
	// nothing but return the bot's graveyard cards to its hand when it can
	// already cast each of them from the graveyard: Phyrexian Reclamation
	// at a creature Muldrotha lets it cast (castable_return_row.go,
	// #7579). On in DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-without:ReturnRowSkipsCastable`.
	ReturnRowSkipsCastable bool
	// ReturnReadsHandRoom ranks below the pass, on the bot's own turn, an
	// activation that does nothing but return the bot's graveyard cards to
	// its hand when the hand has no room for them through the cleanup:
	// Phyrexian Reclamation paid with the turn's last mana into a hand of
	// seven (return_hand_room.go, #8136). On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-without:ReturnReadsHandRoom`.
	ReturnReadsHandRoom bool
	// PriceGraveyardCopyCasts adds to an instant or sorcery's cast the
	// free copy its own GraveyardCopy cast payoff casts (Arcane
	// Bombardment's first instant or sorcery each turn): the mean
	// free-cast price of the graveyard's instants and sorceries
	// (graveyard_copy_payoff.go, #7895, judged-de7e1a83-1994-s3). On in
	// DefaultConfig; off in BaselineConfig and
	// `heuristic-without:PriceGraveyardCopyCasts`.
	PriceGraveyardCopyCasts bool
	// SelfExilePickSkipsSource prices the source of the bot's own trigger
	// at nothing as its pick when the trigger exiles that source from the
	// graveyard before it returns the pick: Greenwarden of Murasa's dies
	// trigger aimed at itself returns nothing (self_exile_pick.go, #7577).
	// On in DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-without:SelfExilePickSkipsSource`.
	SelfExilePickSkipsSource bool
	// CoinPickNeedsReturn prices Athreos, Shroud-Veiled's coin-counter
	// pick by the card it can bring back to the bot: nothing for a token,
	// a commander, an indestructible creature or one already coined, an
	// opposing creature's body, and half of the bot's own (coin_pick.go,
	// #7627, judged-64c0fcbe-2989-s2). On in DefaultConfig; off in
	// BaselineConfig and `heuristic-without:CoinPickNeedsReturn`.
	CoinPickNeedsReturn bool
	// RegrowthSkipsCastable prices the return of one of the bot's graveyard
	// cards to its hand at 1 − FuelRecast of the card when the bot can
	// already cast it from the graveyard (escape, flashback, Muldrotha's or
	// Karador's permission): Woe Strider is not taken back over Exhume
	// (castable_regrowth.go, #7579). On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-without:RegrowthSkipsCastable`.
	RegrowthSkipsCastable bool
	// ActivationReturnsTokenCost charges an activated ability's
	// return-a-permanent cost the whole value of a token it returns, as a
	// cast's return cost already is (selfReturnCost, #5247): a token put
	// into a hand ceases to exist (CR 111.7). Off, the arena's
	// `heuristic-without:ActivationReturnsTokenCost`, the return was free,
	// so Wonderscape Sage's seven "(returning X)" variants tied and it
	// bounced the Forest Dryad token (activation_return_cost.go, #8069).
	// On in DefaultConfig; off in BaselineConfig.
	ActivationReturnsTokenCost bool
	// ReturnReadsNonbasicDiscard charges a returned land the hand's
	// likely discard on a row that declares DiscardsUnlessNonbasic
	// (Wonderscape Sage's "Then discard a card unless that land had a
	// nonbasic land type") when the land's type line shows no nonbasic
	// land type, and an untapped land returnedUntappedCost more than a
	// tapped one (activation_return_cost.go, #8369). Off, the arena's
	// `heuristic-without:ReturnReadsNonbasicDiscard`, every land tied
	// and the Sage returned a basic Forest over Urza's Tower. On in
	// DefaultConfig; off in BaselineConfig.
	ReturnReadsNonbasicDiscard bool
	// SelfMillWeight is a card searched out into the graveyard (Entomb),
	// in cards drawn: below one, because only a graveyard plan the
	// policy cannot see makes it a card.
	SelfMillWeight float64
	// PriceReanimation prices a graveyard target a spell declares it
	// reanimates (TargetPurpose.Reanimates, #3161) as the permanent it
	// becomes, whoever owns the graveyard: the creature's value, with no
	// "can't cast it for a while" discount, where cardValue discounts an
	// expensive one and an opponent's graveyard is worth a cheap
	// OwnPermanentTarget. Needs PriceTargetPurposes. Off (the baseline)
	// prices the pick as cardTargetValue always did.
	PriceReanimation bool
	// ReanimateBlocksLethal adds LethalClockFloor to a declared
	// reanimation's price when the card would be the bot's only
	// creature that can block an opposing commander one hit from lethal
	// (reanimate_blocker.go, #7071): Lyra back from an opponent's
	// graveyard in front of Aurelia at 18 commander damage, over a
	// bigger Arvinox that cannot block a flier. On in DefaultConfig; off
	// in BaselineConfig and the arena's `heuristic-noreanimateblocker`.
	ReanimateBlocksLethal bool
	// PriceReanimatingEngines prices Whip of Erebos (reanimate_engine.go,
	// #7901): a one-turn return (TargetPurpose.ReanimatesForTurn) by the
	// creature it is for the turn, as unearth is, and the cast of a
	// permanent with a declared reanimating activated row by
	// reanimateEngineShare of the best creature card in the bot's
	// graveyard, plus what its static keyword grants
	// (AbilityRow.GrantsKeywords) add to the bot's creatures. On in
	// DefaultConfig; off in BaselineConfig.
	PriceReanimatingEngines bool
	// ReanimateLeavesWithOwner prices a reanimation pick owned by an
	// opponent the bot's swing kills this turn at nothing: the card
	// leaves the game with its owner (CR 800.4a; owner_leaves.go,
	// #7022). On in DefaultConfig.
	ReanimateLeavesWithOwner bool
	// ReturnSeesSurveilKill adds, to a returned creature card whose
	// you_surveil rows deal or drain each opponent at least a live
	// opponent's life, returnSurveilKillShare × LethalBonus per such
	// opponent, once the bot has a surveil to make by its next turn
	// (return_surveil_kill.go, #6699: Whispering Snitch with an opponent at
	// 1 and Tocasia's Dig Site). On in DefaultConfig; off in
	// BaselineConfig.
	ReturnSeesSurveilKill bool
	// PriceGraveyardToHand prices a graveyard pick whose clause puts the
	// card, or a duplicate of it, into the bot's hand
	// (TargetPurpose.ToHand, #7071, graveyard_to_hand.go) at what the
	// card is worth in hand, whoever owns the graveyard. Off, an
	// opponent's card keeps the flat OwnPermanentTarget. On in
	// DefaultConfig.
	PriceGraveyardToHand bool
	// PriceGraveyardExile prices a graveyard target a row or spell
	// declares it exiles (TargetPurpose.Exiles, #4559, mana_sink.go) by
	// what the exile takes away, plus the +1/+1 counter ExileGrows puts on
	// the source: a card of the bot's own costs what a cost that exiled it
	// would (fuelValue), an opponent's denies FuelIdle (FuelFloor for a
	// land), the unseen recursion it could feed. Needs PriceTargetPurposes.
	// Off (the baseline) prices the pick as cardTargetValue always did:
	// the bot's own card as one it could use, an opponent's at
	// OwnPermanentTarget.
	PriceGraveyardExile bool
	// ExileAnswersStackPick adds to PriceGraveyardExile's price of an
	// opposing graveyard card what exiling it answers on the stack: an
	// opposing stack item aimed at it (a reanimation spell, a return's
	// pick) is worth stackGraveyardPick plus the card's mana value, as a
	// whole-graveyard exile already counts it (graveyard_exile_stack.go,
	// #9671). Off in BaselineConfig.
	ExileAnswersStackPick bool
	// GraveyardExilePaysPayoffs charges a graveyard exile of the bot's own
	// (HoldGraveyardExileRows' and PriceGraveyardExile's) the life the
	// graveyard's owner takes from it for the cards leaving
	// (Purpose.GraveyardLeavePayoff: Syr Konrad, the Grim;
	// graveyard_exile_payoffs.go, #8220), and refuses one that would kill
	// the bot. On in DefaultConfig; off in BaselineConfig and
	// `heuristic-without:GraveyardExilePaysPayoffs`.
	GraveyardExilePaysPayoffs bool
	// PriceGraveyardLock prices the cast of a permanent that exiles all
	// graveyards as it enters, or whose static exiles the bot's own
	// creatures instead of letting them die (Rest in Peace), by what it
	// does to the bot (graveyard_lock.go, #9679, bot276): the opponents'
	// graveyards in graveyardHateValue's units, less the bot's own and
	// graveyardLockDeathCost for each death payoff of the bot's on the
	// battlefield. A net below zero ranks below passing. Rest in Peace had
	// been a flat +1.10, and was cast into the bot's own five-card
	// graveyard beside its Blood Artist and Zulaport Cutthroat. Off (the
	// baseline and `heuristic-without:PriceGraveyardLock`) it is a plain
	// permanent.
	PriceGraveyardLock bool
	// StackExileIsNoReanimation stops an opposing stack item that is
	// itself a graveyard exile (Ghost Vacuum, Scavenging Ooze, Cling to
	// Dust: its row or spell declares the graveyard answer or exiles its
	// pick) from counting as a reanimation that HoldGraveyardExileRows
	// answers (graveyard_exile_opposing.go, #9677, bot276: Nihil Spellbomb was
	// sacrificed at +5.30 to exile the one card Ghost Vacuum was already
	// exiling). Off (the baseline and
	// `heuristic-without:StackExileIsNoReanimation`) any opposing item
	// aimed at a graveyard card ends the hold.
	StackExileIsNoReanimation bool
	// PriceMillCost prices a "Mill N cards" cost (#3870,
	// legal.MoveCost.Mill; mill_cost.go): each milled card at what a
	// dredge already pays for one (millValue, the graveyard's fuel
	// read, less the Library weight), and a move that would leave the
	// library under DredgeLibraryFloor declined. Off (the zero value)
	// reads the mill as free, as before.
	PriceMillCost bool
	// SacrificeReturnsTarget prices a declared sacrifice payoff that
	// returns the row's own graveyard target to the battlefield
	// (SacrificePayoff.ReturnsTarget, data50, sacrifice_return.go) at
	// what the returned permanent is worth: Spirit-Sister's Call. Off
	// (the zero value) leaves that payoff at 0, so "choose nothing"
	// wins, as before; the arena's `heuristic-sisterreturnfree`.
	SacrificeReturnsTarget bool
	// SacrificeSeesReturn charges a sacrifice of a nontoken permanent the
	// bot owns, whose row returns it from the graveyard for a price the
	// bot can pay, 1 − FuelRecast of its price, as DiscardSeesReturn
	// credits its discard: an edict's pick, a sacrifice choice and an
	// outlet's payment (sacrifice_self_return.go, #8144, bot106). Off
	// (the baseline and `heuristic-without:SacrificeSeesReturn`)
	// Bloodghast costs its whole body.
	SacrificeSeesReturn bool
	// DelveSavesMana pays a delve spell the bot has decided to cast with as
	// many graveyard cards as its cost takes, when nothing the bot can see of
	// its own uses its graveyard and the mana saved has a use this turn
	// (delve_saves.go, #7318). Off in BaselineConfig and the arena's
	// `heuristic-delveflat`.
	DelveSavesMana bool
	// OwnReturnReadsGraveyard prices a spell that returns every card of
	// a class from the bot's own graveyard (Purpose.ReturnsOwnGraveyard:
	// Redress Fate) below passing, and declines its miracle reveal, when
	// that graveyard holds no such card (own_graveyard_return.go,
	// #7709). On in DefaultConfig; off in BaselineConfig.
	OwnReturnReadsGraveyard bool
	// OwnReturnPricesCreatures adds to a spell that returns every
	// creature card from the bot's own graveyard (Purpose.
	// ReturnsOwnGraveyard "creatures": Storm of Souls) what the returns
	// add to its board, each at the declared size with its own abilities
	// (own_return_value.go, #8012). Off, `heuristic-without:
	// OwnReturnPricesCreatures`, it keeps the flat cast price. On in
	// DefaultConfig; off in BaselineConfig.
	OwnReturnPricesCreatures bool
	// PriceEnterReanimation prices a creature whose enters trigger returns
	// a card from the bot's graveyard to the battlefield
	// (Purpose.EntersReanimates: Phyrexian Delver, Metamorphosis Fanatic)
	// with the best return there, less the life it costs
	// (enter_reanimate.go, #7900). On in DefaultConfig; off in
	// BaselineConfig.
	PriceEnterReanimation bool
	// EnterReanimateAnyGraveyard prices an enters reanimation that may
	// take a card from any graveyard (EntersReanimatesAnyGraveyard:
	// Necromancy) by the best such card in every graveyard, opponents'
	// included, on a cast that keeps the permanent (enter_reanimate.go,
	// #8238). Off (the baseline and
	// `heuristic-without:EnterReanimateAnyGraveyard`) such a card's
	// trigger is left out, and Necromancy is a bare enchantment.
	EnterReanimateAnyGraveyard bool
	// PriceTopCreatureReturns prices a spell that returns the top
	// creature card of the bot's graveyard for the turn (Purpose.
	// ReturnsTopCreatureForTurn: Corpse Dance, Shallow Grave) by what
	// that creature does with haste this turn, and declines it with no
	// creature card there (top_creature_return.go, #8541). On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-without:PriceTopCreatureReturns`.
	PriceTopCreatureReturns bool
	// PriceConditionalReturns reads a declared reanimation that comes with
	// terms (TargetPurpose.ReturnTerms: Victimize, Footsteps of the Goryo,
	// Sheoldred's Restoration, Dose of Dawnglow, Proclamation of Rebirth):
	// its cast is priced by the returns less what the terms take, and
	// declined with nothing to sacrifice, and the plans around it
	// (searches, discards, fuel, tutors) count it (conditional_returns.go,
	// #8543). Off (the baseline and
	// `heuristic-without:PriceConditionalReturns`) such a card reads as
	// one that declares no return. On in DefaultConfig; off in
	// BaselineConfig.
	PriceConditionalReturns bool
	// ReturnReadsSpentColor reads a return's ReturnTerms.SpentColor
	// (#8937, spent_color_returns.go): Torrent of Souls returns only if
	// {B} was spent on its {B/R}. The return is counted only for a card
	// whose controller has a source of that colour, and the cast credits
	// its pick only when an untapped source (or floating mana) of the
	// colour can pay it. Off (BaselineConfig and
	// `heuristic-without:ReturnReadsSpentColor`) such a card reads as one
	// that declares no return, as before #8937.
	ReturnReadsSpentColor bool
	// PriceGraveyardReturns prices a graveyard row that declares
	// returns_source (encore, unearth, Skeleton Crew) by the creature it
	// gets back, in place of the flat ActivateBase (#7009,
	// graveyard_return.go). Off (BaselineConfig and the arena's
	// `heuristic-flatgraveyard`) leaves it at ActivateBase.
	PriceGraveyardReturns bool
	// GraveyardTargetOrder (#8024, graveyard_target_order.go) ranks a
	// card in a graveyard in TargetOrder by its mana value, creature
	// cards first among equals and lands last, so the enumerator's cap
	// keeps the biggest reanimation targets: Scavenging Ooze is offered
	// Sheoldred, Whispering One in a forty-card set of graveyards. Off
	// (the baseline) a graveyard card scores zero and the cap keeps the
	// engine's order, the first seat's graveyard oldest first.
	GraveyardTargetOrder bool
	// GraveyardExileOrdersOwnLast puts the bot's own graveyard cards after
	// the opponents' in that order when the source exiles what it picks
	// (graveyard_exile_order.go, bot222), so Scavenging Ooze's capped
	// offers are the opponents' cards. Off (BaselineConfig and the arena's
	// `heuristic-without:GraveyardExileOrdersOwnLast`) the order ignores
	// who owns the card.
	GraveyardExileOrdersOwnLast bool
	// DrainCountsReturns lets the drain count bring back the creature
	// cards a dying body's leave trigger returns from the graveyard
	// (Reveillark), each card once, after their returner dies
	// (drain_returns.go, #7737, judged-ef0fdf40-1387-s3). On in
	// DefaultConfig; off in BaselineConfig.
	DrainCountsReturns bool
	// CommanderKillByRecast prices an opposing commander that a division
	// of the bot's combat damage kills by what the death costs its owner:
	// the mana of its next cast, its counters and a turn of it
	// (commander_kill.go, #7316). Off (the baseline and the arena's
	// `heuristic-commanderkillcap`) it keeps the cap a removal spell's
	// target has, its tax and a turn, and two small blockers outrank it.
	CommanderKillByRecast bool
	// MillNeedsPlan prices below the pass mana spent milling an opponent
	// (mill_plan.go, #7613) while no card of the bot's wants it and the
	// library is far from empty. Off (the baseline) it is priced as harm
	// to the target.
	MillNeedsPlan bool
	// PriceDeckingMills prices a mill of each opponent that takes an
	// opponent's last card as the kill it is at that player's next draw
	// (decking_mill.go, #7655). A mill that leaves a library a card adds
	// nothing. Off in BaselineConfig.
	PriceDeckingMills bool
	// DeathsReadReturns credits a dies trigger that returns a card from the
	// graveyard (graveyard_return on a self_dies row: Undead Butler) with
	// what it would return now, nothing when there is nothing, and credits
	// a sacrifice pick that gives such a trigger its first card
	// (dies_returns.go, #7615). Off (the baseline), the row pays
	// DeathPayoff whatever the graveyard holds.
	DeathsReadReturns bool
	// DiesTokensCredit credits the bot's own creature's dies row that
	// declares creature tokens of a declared size (Wurmcoil Engine's two
	// 3/3 Wurms) with those tokens at the board's price of summoning-sick
	// creatures, the price a kill of an opponent's Wurmcoil already
	// charges for them (dies_tokens_credit.go, #8527). Off (the baseline
	// and `heuristic-without:DiesTokensCredit`) the row pays the flat
	// DeathPayoff, so an edict gave up Falkenrath Noble over Wurmcoil.
	DiesTokensCredit bool
	// PriceMassReturns prices a spell that returns every player's
	// graveyard creatures (ReturnsGraveyardCreatures: Living Death) by
	// each seat's returned board and the damage the opponents' declared
	// creature_enters payoffs deal the bot as they come back, refusing
	// the cast when that is the bot's life (mass_return.go, #6923). Off,
	// the arena's `heuristic-nomassreturns`, the returns are priced at
	// nothing. On in DefaultConfig; off in BaselineConfig.
	PriceMassReturns bool
	// BinnedCardsReturn credits a creature card a surveil or explore puts
	// into the graveyard with its body on the battlefield when a free
	// return the bot already has brings it back: an end-step row (Mirko,
	// Meren) or the surveilling spell's own next clause (Charnel
	// Serenade) (binned_returns.go, #7331). On in DefaultConfig; off in
	// BaselineConfig and as `heuristic-without:BinnedCardsReturn`.
	BinnedCardsReturn bool
	// BinnedCardReturnsItself credits a nonland card a surveil puts into
	// the graveyard with FuelRecast of its worth as the next draw when it
	// returns itself from there (Purpose.SelfReturn) for a price the bot
	// can pay (binned_self_return.go, #7331): Reassembling Skeleton. On in
	// DefaultConfig; off in BaselineConfig and as
	// `heuristic-without:BinnedCardReturnsItself`.
	BinnedCardReturnsItself bool
	// DelveIsLeftover gives a cast whose only cost besides mana is delve
	// the leftover window's bar (windows.go).
	DelveIsLeftover bool
	// FuelFloor is what a LAND in a graveyard or in exile is worth to
	// its owner (#1013, fuel.go). The bottom of the scale: a land card
	// in a graveyard does nothing at all without a Crucible, which is
	// why it is the first thing an escape eats. Small and positive,
	// not zero — a floor of zero would make it free rather than
	// cheapest, and free is what "eat it before anything else" already
	// means.
	FuelFloor float64
	// FuelIdle is what any OTHER card in a graveyard or exile is worth
	// when the seat cannot cast it from there. Above FuelFloor, and
	// that gap is the whole of "eat the lands, not the spells": it
	// stands for the graveyard synergies the policy cannot see —
	// delve, a flashback granted later, a Snapcaster target — which
	// want a spell far more often than they want a land.
	FuelIdle float64
	// FuelRecast discounts a graveyard or exile card the seat CAN
	// still cast — escape, flashback, a granted impulse — against the
	// same card in hand. Below one, and that gap is the whole
	// behaviour: an escaping Uro eats the lands rather than the
	// Snapcaster target, and it eats a second Uro last of all. It is a
	// real card and it is not a card in hand: it needs its own cost,
	// its own window, and it can be exiled out from under the plan.
	FuelRecast float64
	// PriceHandFlashback credits a cast from hand with what its
	// graveyard cast keeps when the card has flashback (#6639,
	// hand_flashback.go): the card leaves the hand, not the game.
	// Off charged the whole hand card, so Strike It Rich on turn 1 was
	// priced below passing. Off is the arena's
	// `heuristic-nohandflashback`.
	PriceHandFlashback bool
	// ExileReadsDredge prices a graveyard's dredge cards (CardView.Dredge,
	// #6900) when the bot exiles that graveyard: a Bojuka Bog drop
	// (land_text.go) and the graveyard a hate effect targets
	// (graveyardHateValue). Off read reanimation targets alone, so a
	// Stinkweed Imp in an opposing graveyard was worth nothing to the
	// Bog. Off is the arena's `heuristic-nobogdredge`.
	ExileReadsDredge bool
	// ModeGraveyardExileReadsYard prices a chosen mode's "exile target
	// player's graveyard" player pick (Titania's Command, the Charms) by
	// graveyardHateValue and the life it gains, as the same exile on a
	// trigger is, not as damage at that player (mode_graveyard_exile.go,
	// #8710). Off (BaselineConfig and the arena's
	// `heuristic-without:ModeGraveyardExileReadsYard`) the pick follows
	// the threat read.
	ModeGraveyardExileReadsYard bool
	// DredgePlaySoon is what a dredged card is worth on top of its
	// cardValue when the bot could play it this turn or next (#2390,
	// dredge.go). A dredge trades an unknown card for a known one, and
	// a known card the bot can play at once is the trade at its best.
	DredgePlaySoon float64
	// DredgeLibraryFloor is the fewest cards a dredge may leave in the
	// bot's library. A dredge that would mill it below this is
	// declined whatever it returns: mill N with a few cards left puts
	// the CR 704.5b decking loss on a timer. A "Mill N cards" cost is
	// held to the same floor under PriceMillCost (#3870), and an
	// "Exile the top N cards of your library" cost under
	// PriceLibraryExileCost (#3966).
	DredgeLibraryFloor int
	// FuelReadsAltCosts prices a card in hand that a cost would spend
	// (a pitch, a discard) at the best of its own purpose and each
	// alternative cost's declared purpose: Cyclonic Rift by its overload
	// (fuel.go, #7204). Off (the baseline and the arena's
	// `heuristic-fuelprintedonly`) it is priced by its own purpose alone.
	FuelReadsAltCosts bool
	// PriceReturnLifeLoss charges a trigger's graveyard pick the life the
	// trigger takes for its mana value (Phyrexian Delver), and refuses one
	// below LifeFloor (return_aftermath.go, #6699). Off (the baseline and
	// the arena's `heuristic-freereturnlife`) the life is free.
	PriceReturnLifeLoss bool
	// KeepReanimationTarget charges a creature card returned to hand what
	// it was worth as the target of a reanimation spell the bot already
	// holds (return_aftermath.go, #6699). Off (the baseline and the
	// arena's `heuristic-takesreanimationtarget`) the return ignores the
	// spell.
	KeepReanimationTarget bool
	// KeepBoardReanimationTarget charges it, too, what it was worth as the
	// target of a reanimation ability of the bot's own permanents, ready
	// next turn: Liliana, Death's Majesty's −3 (board_reanimator.go,
	// #7625). It needs KeepReanimationTarget. Off (the baseline) the
	// return counts only the spells in hand.
	KeepBoardReanimationTarget bool
	// PriceFaceUpReturns prices the turn_face_up special action of a
	// permanent whose Purpose.FaceUp declares a graveyard return to hand
	// by what the bot's graveyard holds of that kind, at Weights.Hand a
	// card (face_up_return.go, #7975, data74: a face-down Den Protector
	// was offered its megamorph flip in 42 windows and taken in none,
	// +1.10 under the "nothing worth doing" bar with eight idle mana and
	// five spells in the graveyard). Off (the baseline and
	// `heuristic-without:PriceFaceUpReturns`) the return is unpriced.
	PriceFaceUpReturns bool
	// PriceFaceUpBody prices the turn_face_up special action by the
	// creature the face-down permanent becomes, read off the controller's
	// own CardView.FaceUp: its creature value less the 2/2's
	// (face_up_body.go, #8172, data89: a cloaked Hellkite Tyrant was
	// offered face up in 32 windows at +1.00 and turned up in round 11).
	// Off (the baseline and `heuristic-without:PriceFaceUpBody`) the flip
	// keeps its flat price.
	PriceFaceUpBody bool
	// PriceFaceUpSelfDamage prices a turned-face-up trigger's damage to
	// each player, the bot among them, as a rider on the flip
	// (face_up_self_damage.go, #10078, judged135: seed 13510102's Ashcloud
	// Phoenix was flipped at 3 life under Panoptic Projektor and its own
	// two triggers killed the bot). Needs PriceRiders. Off (the baseline
	// and `heuristic-without:PriceFaceUpSelfDamage`) the damage is
	// unpriced.
	PriceFaceUpSelfDamage bool
	// FaceUpDeathIsLoss prices a turn_face_up that leaves the creature
	// with toughness 0 or less as the loss of the creature, not the
	// flat +1.00 (face_up_dies.go, #8989, data131: seed 13110401's
	// manifested Walking Ballista was turned up for X=0 and died to CR
	// 704.5f). A `*` toughness (FaceUpView.VariableToughness) is not
	// read as 0. Off (the baseline and
	// `heuristic-without:FaceUpDeathIsLoss`) the flip keeps its price.
	FaceUpDeathIsLoss bool
	// SmallestSetPerCard asks the enumerator to offer an optional
	// choose_cards prompt with a set rule the smallest accepted set
	// holding each of its best-ranked candidates (#8408,
	// legal.Options.SmallestSetPerCard): Winter, Cynical Opportunist then
	// exiles four cards for Metamorphosis Fanatic, not the fourteen the
	// graveyard holds before it (bot159, seed 1590000 turn 8). Off (the
	// baseline and `heuristic-without:SmallestSetPerCard`) the prompt is
	// offered the walk's prefixes only.
	SmallestSetPerCard bool
	// PriceLibraryTopReturns prices an activation that puts cards from the
	// bot's own graveyard on top of its library (Hall of Heliod's
	// Generosity, Academy Ruins) as a card to the top of the library, as a
	// tutor to the top is: TutorWeight hands each, never above the return
	// to hand (library_top_return.go, #8415). Off (the baseline and
	// `heuristic-without:PriceLibraryTopReturns`) each card is priced as a
	// return to hand, as before.
	PriceLibraryTopReturns bool
	// ReturnPricesSaver adds, to a returned creature whose {T} activation
	// saves a creature (Mother of Runes' protection), a share of the
	// bot's best creature it can protect (return_saver.go, #6699). Off
	// (BaselineConfig, the arena's `heuristic-without:ReturnPricesSaver`)
	// the saver is priced as its body.
	ReturnPricesSaver bool
	// PriceGraveyardCount credits a surveil or a discard that closes the
	// graveyard count one of the bot's own creatures waits for (delirium's
	// four card types, threshold's seven cards, the card's
	// `graveyard_count`) with the P/T that creature then gets
	// (graveyard_count.go, #9163). Off (BaselineConfig, the arena's
	// `heuristic-without:PriceGraveyardCount`) each binned card is priced
	// by its draw alone.
	PriceGraveyardCount bool
	// PriceOneCardGraveyardExile prices an activation of the bot's own that
	// makes its target player exile a card from their graveyard (Relic of
	// Progenitus's {T}) by that graveyard: below passing when it is empty
	// or the bot's own, else the least card its owner can give up
	// (graveyard_exile_one_card.go, #9678, bot276: the row was priced as a
	// player target, +2.30 every upkeep, at empty graveyards). Off (the
	// baseline and `heuristic-without:PriceOneCardGraveyardExile`) it keeps
	// the player-target price.
	PriceOneCardGraveyardExile bool
}

// graveyardDefaults sets the shipped values.
func graveyardDefaults(c *GraveyardConfig) {
	c.PriceReanimation = true
	c.SelfMillWeight = 0.50
	c.ReanimationWaitsForSetup = true
	// #4559: a mana sink spent last, an exile priced by what it takes.
	c.PriceGraveyardExile = true
	c.GraveyardExilePaysPayoffs = true
	// #9679: Rest in Peace is priced by the graveyards and deaths it takes.
	c.PriceGraveyardLock = true
	// #3870: a mill cost priced like the dredge's mill.
	c.PriceMillCost = true
	// data50: Spirit-Sister's Call's sacrifice buys its target back.
	c.SacrificeReturnsTarget = true
	// #8144: and so does sacrificing it.
	c.SacrificeSeesReturn = true
	// #7318: Treasure Cruise delves seven when the hand can use the mana.
	c.DelveSavesMana = true
	// #7709: a graveyard return with nothing to return is not cast.
	c.OwnReturnReadsGraveyard = true
	// #8012: and Storm of Souls by the creatures it returns.
	c.OwnReturnPricesCreatures = true
	// #7900: an enters trigger's reanimation is priced with its return.
	c.PriceEnterReanimation = true
	// #8238: and Necromancy's from any graveyard.
	c.EnterReanimateAnyGraveyard = true
	// #8541: Corpse Dance by its top creature card, and not into an
	// empty graveyard.
	c.PriceTopCreatureReturns = true
	c.PriceConditionalReturns = true
	// #8937: and one that needs a colour spent, read.
	c.ReturnReadsSpentColor = true
	// #7009: encore, unearth and Skeleton Crew by what they return.
	c.PriceGraveyardReturns = true
	// #8024: the cap keeps a graveyard's biggest cards.
	c.GraveyardTargetOrder = true
	// bot222: an exiling source is offered the opponents' graveyard cards first.
	c.GraveyardExileOrdersOwnLast = true
	// #9671: a single-card exile takes the card a reanimation aims at.
	c.ExileAnswersStackPick = true
	// #7737: Reveillark's returns drain too.
	c.DrainCountsReturns = true
	// #7316: a commander killed by the damage division.
	c.CommanderKillByRecast = true
	c.MillNeedsPlan = true
	// #7655: a mill that takes an opponent's last card is a kill, in any
	// window, and a sweep's damage to each opponent is damage.
	c.PriceDeckingMills = true
	// #7615: and Undead Butler's death by what it would return.
	c.DeathsReadReturns = true
	// #8527: and Wurmcoil's death by the Wurms it makes.
	c.DiesTokensCredit = true
	// #6923: Living Death by whose creatures come back.
	c.PriceMassReturns = true
	// #7071: a reanimated blocker in front of a lethal commander.
	c.ReanimateBlocksLethal = true
	// #7901: Whip of Erebos's return and its team lifelink.
	c.PriceReanimatingEngines = true
	// #7331: a creature a free return brings back is not lost.
	c.BinnedCardsReturn = true
	// #7331: nor is a card that returns itself.
	c.BinnedCardReturnsItself = true
	// #7631: the graveyard's creature cards count for this turn's hit
	// before a cast takes one.
	c.GraveyardDrainFirst = true
	// #7175: an optional self-mill keeps the library's floor.
	c.MillsKeepLibrary = true
	// #8375: and so does a cast whose enters trigger mills it.
	c.CastMillsKeepLibrary = true
	// #10208: counting a mill of twice the cast's X.
	c.CastMillsCountX = true
	// #10127: with the mills it repeats each turn.
	c.CastRecurringMillsKeepLibrary = true
	// #8646: and so does a put of one onto the battlefield.
	c.PutMillsKeepLibrary = true
	// #6655: an enters trigger with nothing to return.
	c.ChargeIdleReturns = true
	// #8547: nor a Necromancy with no creature card in any graveyard.
	c.ChargeIdleReanimations = true
	// #8424: nor one with no graveyard spell to cast.
	c.ChargeIdleGraveyardCasts = true
	// #7150: a sacrifice the end step brings back, and what a returned
	// creature's entry pays.
	c.SacrificesRecur = true
	c.ReturnsPayEnters = true
	// #7147: a search into the graveyard is priced by what the card does
	// there.
	c.PriceGraveyardSearch = true
	// #7566: and by its graveyard plans.
	c.GraveyardPickByUse = true
	// bot108: and a creature is priced as its reanimation will price it.
	c.GraveyardPickReturnedWorth = true
	// #9138: and every creature card counts with a mass return in hand.
	c.GraveyardPickMassReturn = true
	// #7643's audit: Worldspine Wurm doesn't stay there.
	c.GraveyardLeaversWorthless = true
	// #7899: and an escape keeps the creature cards it can bring back.
	c.FuelKeepsReanimationTargets = true
	// #9054: and the cards whose own abilities work from there.
	c.FuelKeepsGraveyardAbilities = true
	// #6699: a graveyard return is priced by what the card does.
	c.PriceReturnedCards = true
	// #7579: Exhume by the creatures it returns, and no mana paid to
	// return a card castable from the graveyard.
	c.PriceEachPlayerReanimation = true
	c.ReturnRowSkipsCastable = true
	// #8136: no regrowth into a hand the cleanup trims.
	c.ReturnReadsHandRoom = true
	// #7895: Arcane Bombardment's free copy.
	c.PriceGraveyardCopyCasts = true
	// #7577: a self-exiling trigger is not aimed at its own source.
	c.SelfExilePickSkipsSource = true
	// #7627: Athreos's coin goes where it can bring a card back.
	c.CoinPickNeedsReturn = true
	// #7579: a card castable from the graveyard gains less from a regrowth.
	c.RegrowthSkipsCastable = true
	c.DelveIsLeftover = true
	c.FuelFloor = 0.05
	c.FuelIdle = 0.30
	c.FuelRecast = 0.55
	// #6639: a flashback card cast from hand keeps its second cast.
	c.PriceHandFlashback = true
	// #6900: Bojuka Bog reads a dredge engine.
	c.ExileReadsDredge = true
	// #8710: a modal graveyard exile reads the graveyards.
	c.ModeGraveyardExileReadsYard = true
	c.DredgePlaySoon = 0.50
	c.DredgeLibraryFloor = 10
	// #8069: a token returned to pay an activation is lost.
	c.ActivationReturnsTokenCost = true
	// #8369: a basic returned to Wonderscape Sage costs the discard.
	c.ReturnReadsNonbasicDiscard = true
	// #7022: not a card that leaves with the owner the bot kills.
	c.ReanimateLeavesWithOwner = true
	// #6699: a returned Whispering Snitch that pings the seat at 1 out.
	c.ReturnSeesSurveilKill = true
	// #7071: an opponent's graveyard card coming to the bot's hand.
	c.PriceGraveyardToHand = true
	// #7204: a held card's fuel price reads its alternative costs.
	c.FuelReadsAltCosts = true
	c.PriceReturnLifeLoss = true
	c.KeepReanimationTarget = true
	c.KeepBoardReanimationTarget = true
	// #7975: Den Protector's flip is priced by the card it returns.
	c.PriceFaceUpReturns = true
	// #8172: and by the creature it turns into.
	c.PriceFaceUpBody = true
	// #10078: and a turn-up's damage to each player, the bot's own too.
	c.PriceFaceUpSelfDamage = true
	// #8989: and a flip that kills it is a loss.
	c.FaceUpDeathIsLoss = true
	// #8408: Winter is offered the smallest set holding each best card.
	c.SmallestSetPerCard = true
	// #8415: a graveyard card put on top of the library is the next draw.
	c.PriceLibraryTopReturns = true
	// #6699: Mother of Runes comes back for the creature she protects.
	c.ReturnPricesSaver = true
	// #9677: an opposing graveyard exile is no reanimation to answer.
	c.StackExileIsNoReanimation = true
	// #9163: a surveil beside Grim Flayer bins what turns delirium on.
	c.PriceGraveyardCount = true
	// #9678: Relic's one-card exile is priced by the graveyard it picks.
	c.PriceOneCardGraveyardExile = true
}

// graveyardBaseline turns off what BaselineConfig leaves out.
func graveyardBaseline(c *GraveyardConfig) {
	c.PriceOneCardGraveyardExile = false
	c.PriceHandFlashback = false
	c.ExileReadsDredge = false
	c.ModeGraveyardExileReadsYard = false
	c.PriceGraveyardExile = false
	c.GraveyardExilePaysPayoffs = false
	c.PriceGraveyardLock = false
	// #3161: a reanimation target priced as the permanent it becomes.
	c.PriceReanimation = false
	c.ReanimateLeavesWithOwner = false
	c.ReturnSeesSurveilKill = false
	c.PriceGraveyardToHand = false
	c.SelfMillWeight = 0
	c.ReanimationWaitsForSetup = false
	c.ActivationReturnsTokenCost = false
	c.ReturnReadsNonbasicDiscard = false
	// #3870: a mill cost, read as free before it.
	c.PriceMillCost = false
	c.SacrificeReturnsTarget = false
	c.SacrificeSeesReturn = false
	c.DelveSavesMana = false
	c.OwnReturnReadsGraveyard = false
	c.OwnReturnPricesCreatures = false
	c.PriceEnterReanimation = false
	c.EnterReanimateAnyGraveyard = false
	c.PriceTopCreatureReturns = false
	c.PriceConditionalReturns = false
	c.ReturnReadsSpentColor = false
	c.PriceGraveyardReturns = false
	c.GraveyardTargetOrder = false
	c.GraveyardExileOrdersOwnLast = false
	c.ExileAnswersStackPick = false
	c.DrainCountsReturns = false
	c.CommanderKillByRecast = false
	c.MillNeedsPlan = false
	c.PriceDeckingMills = false
	c.DeathsReadReturns = false
	c.DiesTokensCredit = false
	c.PriceMassReturns = false
	c.ReanimateBlocksLethal = false
	c.PriceReanimatingEngines = false
	c.BinnedCardsReturn = false
	c.BinnedCardReturnsItself = false
	c.GraveyardDrainFirst = false
	c.MillsKeepLibrary = false
	c.CastMillsKeepLibrary = false
	c.CastMillsCountX = false
	c.CastRecurringMillsKeepLibrary = false
	c.PutMillsKeepLibrary = false
	c.ChargeIdleReturns = false
	c.ChargeIdleReanimations = false
	c.ChargeIdleGraveyardCasts = false
	c.SacrificesRecur = false
	c.ReturnsPayEnters = false
	c.PriceGraveyardSearch = false
	c.GraveyardPickByUse = false
	c.GraveyardPickReturnedWorth = false
	c.GraveyardPickMassReturn = false
	c.GraveyardLeaversWorthless = false
	c.FuelKeepsReanimationTargets = false
	c.FuelKeepsGraveyardAbilities = false
	c.PriceReturnedCards = false
	c.PriceEachPlayerReanimation = false
	c.ReturnRowSkipsCastable = false
	c.ReturnReadsHandRoom = false
	c.PriceGraveyardCopyCasts = false
	c.SelfExilePickSkipsSource = false
	c.CoinPickNeedsReturn = false
	c.RegrowthSkipsCastable = false
	c.DelveIsLeftover = false
	c.FuelReadsAltCosts = false
	c.PriceReturnLifeLoss = false
	c.KeepReanimationTarget = false
	c.KeepBoardReanimationTarget = false
	c.PriceFaceUpReturns = false
	c.PriceFaceUpBody = false
	c.PriceFaceUpSelfDamage = false
	c.FaceUpDeathIsLoss = false
	c.SmallestSetPerCard = false
	c.PriceLibraryTopReturns = false
	c.ReturnPricesSaver = false
	c.StackExileIsNoReanimation = false
	c.PriceGraveyardCount = false
}
