package heuristic

// LifeConfig holds the switches and numbers for life as a cost, a
// payoff and a total. Config embeds it.
type LifeConfig struct {
	// PunisherPickAtBest moves #6626's upkeep removal of a draw punisher
	// to the same card's best pick when that pick is priced more than
	// HeldPickMargin above the punisher's plus the life the draw step
	// would cost the bot (punisher_pick.go, #7828): Stroke of Midnight at
	// Scrawling Crawler to save 1 life at 26, with Avenger of Zendikar on
	// the table. On in DefaultConfig; off in BaselineConfig and the
	// arena's `heuristic-without:PunisherPickAtBest`.
	PunisherPickAtBest bool
	// HalfLifePlainFogs extends FogSavesHalfLife to a plain fog, one that
	// declares `prevent` and nothing beside its defensive answers (Fog,
	// Holy Day, Moment's Peace, Riot Control; half_life_fog.go's plainFog,
	// #8145). Off, the arena's `heuristic-without:HalfLifePlainFogs`, only
	// a fog that declares ShieldsController got the half-life price, and
	// Riot Control was held through 18 damage at 26 life. On in
	// DefaultConfig; off in BaselineConfig.
	HalfLifePlainFogs bool
	// PriceCountedLifeLoss prices a target's life loss counted from the
	// bot's board (TargetPurpose.LifeLossPerControlled, Ishkanah's 1 for
	// each Spider) as that much life (counted_life_loss.go, #7584). Off, the pick
	// keeps the generic target price. On in DefaultConfig; off in
	// BaselineConfig.
	PriceCountedLifeLoss bool
	// DeclaredRowsPayLife charges the life an activated row costs when the
	// row's purpose already prices what it does, at the life the opposing
	// board leaves. Off, the LifePayoff proxy is added on top of a declared
	// draw (declared_life.go, #7117). On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-lifeproxystack`.
	DeclaredRowsPayLife bool
	// RiderRowsPayLife counts an activated row whose purpose declares a
	// rider (scry, populate, proliferate, ...) and nothing else priced as
	// declared for DeclaredRowsPayLife: the rider is what the life buys, so
	// the life is a cost, not the LifePayoff proxy (#7187, declared_life.go).
	// Staff of Compleation's "{T}, Pay 3 life: Proliferate." with no counter
	// on the table was +1.19, all of it the proxy for the life. Needs
	// DeclaredRowsPayLife and PriceRiders. On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-riderlifeproxy`.
	RiderRowsPayLife bool
	// ReadLifeGainLock reads "you can't gain life" on the bot's seat
	// (gain_lock.go, #7626): a Food given up for something else costs next
	// to nothing, and it is not eaten. On in DefaultConfig; off in BaselineConfig.
	ReadLifeGainLock bool
	// PricePlayerPickGains prices a player pick by who gains from it:
	// Oblivion Sower at the opponent with lands in exile, a mill at the
	// bot itself when its graveyard pays (player_picks.go, #7148). On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-playerpickharm`.
	PricePlayerPickGains bool
	// ChargeOwnCastLife charges a cast the life the bot's own Teval takes
	// for it (own_cast_life.go, #7061). On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-owncastlifefree`.
	ChargeOwnCastLife bool
	// PriceCastPunishers charges a cast the life an opponent's per-cast
	// punisher may take for it, the spell's mana value under Kaervek the
	// Merciless, and refuses one that costs the bot its last life
	// (cast_punisher.go, #8273). On in DefaultConfig; off in BaselineConfig
	// and the arena's `heuristic-without:PriceCastPunishers`.
	PriceCastPunishers bool
	// CastPunishersHitCaster extends PriceCastPunishers to a row that hits
	// the caster itself, a fixed amount (CasterLosesLife: Kambal, Consul
	// of Allocation, Cindervines) or its source's power (CasterHitAtPower:
	// Gleeful Arsonist), on the spells its CastSpells names (#10362). Off
	// (the baseline and `heuristic-without:CastPunishersHitCaster`) only a
	// mana-value hit (Kaervek) is charged.
	CastPunishersHitCaster bool
	// PriceActivationPunishers charges an activation the life a declared
	// "whenever an opponent activates" punisher takes for it
	// (ActivatorLosesLife: Harsh Mentor 2, Immolation Shaman 1), and
	// refuses one that takes the bot's last life (activation_punisher.go,
	// #10397). Off (the baseline and
	// `heuristic-without:PriceActivationPunishers`), seed 16230000 activated
	// Cayth on 2 life under Harsh Mentor and died.
	PriceActivationPunishers bool
	// CastPainReadsStack refuses a cast whose mana costs the bot life (City
	// of Brass, Mana Confluence, a painland), when that life with the
	// damage to the bot already on the stack would leave it at 0 or less
	// (stack_pain.go, #9987). On in DefaultConfig; off in BaselineConfig
	// and the arena's `heuristic-without:CastPainReadsStack`.
	CastPainReadsStack bool
	// ActivationPainReadsStack refuses an activated ability whose mana
	// costs the bot life, as CastPainReadsStack refuses a cast, when that
	// life with the damage to the bot already on the stack would leave it
	// at 0 or less (activation_pain.go, #9987). On in DefaultConfig; off in
	// BaselineConfig and the arena's
	// `heuristic-without:ActivationPainReadsStack`.
	ActivationPainReadsStack bool
	// DeclineExtraTurnLoss refuses a cast that gives the bot an extra turn
	// and loses it the game at that turn's end step (Chance for Glory,
	// Final Fortune), unless the bot's creatures' power covers every open
	// opponent's life (extra_turn_loss.go, #9676). On in DefaultConfig;
	// off in BaselineConfig and the arena's
	// `heuristic-without:DeclineExtraTurnLoss`.
	DeclineExtraTurnLoss bool
	// PriceTargetPunishers charges a cast, an activation or a trigger's
	// pick the life the "becomes the target of a spell or ability" triggers
	// of its targets take from the bot (Giggling Skitterspike, Bonecrusher
	// Giant, Thunderbreak Regent), and refuses one that takes its last life
	// (target_punish.go, #9045). On in DefaultConfig; off in BaselineConfig
	// and the arena's `heuristic-without:PriceTargetPunishers`.
	PriceTargetPunishers bool
	// RefuseFatalEntries refuses a cast, a land drop or an activation whose
	// creatures set off enough "whenever a creature an opponent controls
	// enters" triggers to take the bot's last life (Blood Seeker, Suture
	// Priest, Poisonbelly Ogre; entry_punisher.go, #9415). On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-without:RefuseFatalEntries`.
	RefuseFatalEntries bool
	// PriceSylvanPick prices Sylvan Library's pick by what each card is
	// worth to put back or buy at 4 life, a land past this turn's land drops
	// at half, and declines to pay for such a land (sylvan_pick.go, #7302).
	// On in DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-sylvanflat`.
	PriceSylvanPick bool
	// ConfirmLifeReadsAttack charges the life a confirm's accept costs
	// (Sylvan Library's "pay 4 life to keep it?") at the life the
	// opposing board leaves, as DeclaredRowsPayLife does for an activated
	// row (confirm_life_attack.go, #9036). Off, it is priced at the bot's
	// life now, and the bot paid 12 into 8 facing a swing for 8. On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-without:ConfirmLifeReadsAttack`.
	ConfirmLifeReadsAttack bool
	// PriceSylvanKeep prices Sylvan Library's "pay 4 life to keep it?"
	// with room in the hand by the card kept, at sylvanKeepShare of its
	// keep value, against the life scaled by the share of the starting
	// life left (sylvan_keep.go, #9039). On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-without:PriceSylvanKeep`.
	PriceSylvanKeep bool
	// CastDeathDrainByLife prices what the declared death drains take when
	// a cast's cost sacrifices a creature (Deadly Dispute beside Cauldron
	// of Essence) at the life each seat is on, when that is more than the
	// flat DeathPayoff (#7634, cast_death_drain.go). Off (the baseline) a
	// drain is worth DeathPayoff with the opponent at 40 or at 5.
	CastDeathDrainByLife bool
	// PriceLifeGainPayoffs adds, to a lifelink grant on the bot's
	// creature in combat made with spare mana, what its own declared
	// lifegain payoffs pay for the life-gain event that creature's damage
	// makes (#4979, lifegain_payoff.go): Heliod, Sun-Crowned's and Ajani's
	// Pridemate's +1/+1 counter. Off (the zero value) prices the grant by
	// its life alone.
	PriceLifeGainPayoffs bool
	// PriceDrawPunishers charges each card a move draws for the bot the
	// life its opponents' declared per-draw punishers make it lose
	// (#6920, draw_punisher.go): Sheoldred, the Apocalypse's 2. Off (the
	// zero value) prices a draw by its cards alone.
	PriceDrawPunishers bool
	// PriceSacrificePunishers charges each permanent a move sacrifices
	// (Treasures its payment cracks included) the poison its opponents'
	// declared per-sacrifice punishers give the bot, and refuses a move
	// that reaches ten counters (#7023, sacrifice_punisher.go): Bloodroot
	// Apothecary's 2 for a noncreature token. Off (the zero value) prices
	// a sacrifice by the permanent alone.
	PriceSacrificePunishers bool
	// SacrificePoisonWithoutCost charges PriceSacrificePunishers' poison
	// to a move whose cost is only mana and a self-sacrifice, so it
	// carries no legal.MoveCost (#8391, sacrifice_punisher_nocost.go): a
	// Clue cracked at 8 poison under Bloodroot Apothecary. Off (the zero
	// value) charges the poison only to a move with a MoveCost.
	SacrificePoisonWithoutCost bool
	// LifelinkTeamDrain prices a lifelink grant on the bot's attackers
	// once they are declared by the damage each deals (blocked or not),
	// as life at the bot's life price, plus what the bot's declared
	// "whenever you gain life, target opponent loses that much life"
	// rows turn that life into, counted toward the kill (#6919,
	// lifelink_drain.go): Vito, Thorn of the Dusk Rose's team grant.
	// Off (the zero value) prices a keyword-only grant after blocks by
	// the power it adds, which is none.
	LifelinkTeamDrain bool
	// PriceNextSpellLife prices a row that lets the bot pay life rather
	// than the mana cost of its next spell this turn
	// (`next_spell_for_life`, #6665, next_spell_life.go: Marshland
	// Bloodcaster) by the best card in hand it lets the bot cast now and
	// could not otherwise, at NextSpellLifeShare of its worth, less the
	// life. Off, the arena's `heuristic-nonextlife`, the row keeps the
	// flat ActivateBase.
	PriceNextSpellLife bool
	// NextSpellLifeShare is the share of a card's worth that casting it
	// this turn, for life, is worth (next_spell_life.go).
	NextSpellLifeShare float64
	// DevotionDrains counts a permanent's enters drain by devotion
	// (Purpose.DevotionDrain, Gray Merchant of Asphodel)
	// at the bot's devotion with the card on the battlefield, in the
	// kill search and in the drain's price (devotion_drain.go, #6724).
	// Off (the baseline and the arena's `heuristic-nodevotiondrains`)
	// the drain is not seen, as before.
	DevotionDrains bool
	// PriceSubtypeDrains counts a permanent's enters drain by the
	// permanents of a subtype the bot controls (Purpose.SubtypeDrain,
	// Malakir Bloodwitch's Vampires), the entering card among them, in
	// the drain's price and the kill search, and casts the tribe first
	// (subtype_drain.go, #8385). Off (BaselineConfig and
	// `heuristic-without:PriceSubtypeDrains`) the drain is not seen, as
	// before it was declared.
	PriceSubtypeDrains bool
	// PriceSubtypeTriggers reads a trigger narrowed to a creature subtype
	// (Purpose.FiresSubtype, subtype_triggers.go, #8385): Deeproot Waters'
	// token for each Merfolk spell as a cast engine, and Sanctum Seeker's
	// drain for each attacking Vampire in the Seeker's cast price and in
	// the swing. Off (BaselineConfig and
	// `heuristic-without:PriceSubtypeTriggers`) such a row reads as
	// undeclared, as before it was declared.
	PriceSubtypeTriggers bool
	// PriceLifeShareLoss prices a permanent whose enters effect makes
	// each player lose a share of their life (Purpose.EachPlayerLosesLifeShare,
	// Dire Fleet Ravager's third, #8333): each opponent's loss at
	// DamageToOpponent and any kill, less the bot's own loss on its life
	// curve, on a cast, a return and each encore copy
	// (life_share_loss.go). Off (the baseline and
	// `heuristic-without:PriceLifeShareLoss`) the enters loss is not
	// seen, as before.
	PriceLifeShareLoss bool
	// PunisherKillsSeat sends no attacker at a seat an attack-count
	// trigger (Aurelia, the Law Above) kills before blocks, when the
	// attack reaches the trigger's count without it
	// (attack_punisher_seat.go, #6610). On in DefaultConfig; off in
	// BaselineConfig.
	PunisherKillsSeat bool
	// LifeGainReadsLock prices a life-gain payoff (Fires life_gain) as
	// never firing while the bot's seat can't gain life
	// (PlayerView.CantGainLife, CR 119.7: The Lord of Pain), and a Class
	// level that adds only such payoffs below the flat ActivateBase
	// (life_gain_lock.go, #7708). On in DefaultConfig; off in
	// BaselineConfig.
	LifeGainReadsLock bool
	// ReadLockedLife reads a seat's locked life total (PlayerView
	// LifeTotalLocked) as one that can't lose to life, and its
	// protection from everything as no damage at all, so the bot does
	// not attack it (locked_life.go, #6762). Off, the bot swung all-in
	// at a player under Teferi's Protection. On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-attacklocked`.
	ReadLockedLife bool
	// DeathDrains counts the bot's death drains (Zulaport Cutthroat,
	// Blood Artist: a death_payoff row that declares what one death
	// drains, doubled by Teysa Karlov's death_extra_triggers) in the
	// kill search when it has, or casts, a free sacrifice outlet; makes
	// the outlet's sacrifices once the board alone drains a seat out,
	// fodder first; aims a drain trigger's target at the opponent
	// closest to dead; and prices a drain permanent's cast, and
	// Sanguine Bond's, by the deaths it expects over its next turns
	// (death_drain.go, #6610, #6595). On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-nodeathdrains`.
	DeathDrains bool
	// DrainTargetCountsEach counts the bot's own each-opponent drains
	// waiting on the stack or in the trigger batch (Syr Konrad's 1 to
	// each opponent, Cruel Celebrant's) against a drain trigger's target,
	// as data180 counts its targeted ones (drain_each_pending.go, #10379).
	// Off, seed 19410801 aimed eighteen Blood Artist drains at a seat on
	// 18 that eighteen Konrad pings already killed. On in DefaultConfig;
	// off in BaselineConfig.
	DrainTargetCountsEach bool
	// CastTriggersKillPick declines a cast whose every target is an
	// opponent that the bot's own "whenever you cast" triggers, with its
	// trigger doublers, kill before the spell resolves
	// (cast_trigger_kill.go, #10390). Off, seed 19510901 aimed Lightning
	// Strike at a seat on 2 that six Guttersnipe and Firebrand Archer
	// triggers killed, and the Strike did nothing. On in DefaultConfig;
	// off in BaselineConfig.
	CastTriggersKillPick bool
	// PriceLifeBuys prices life the bot pays by what it buys on this
	// board (life_buys.go, #6713): an untap of its lands by the mana its
	// hand then spends, a card kept at a life price by the room in its
	// hand, and a spell's own life loss (Feed the Swarm) as a price,
	// refused below LifeFloor. Off (the baseline and the arena's
	// `heuristic-freelife`) each is priced as before.
	PriceLifeBuys bool
	// PriceResolutionLife charges a cast the life its own resolution
	// takes from the bot (resolution_life.go, #7056, #7057): a
	// reanimated card's mana value read from the graveyard (Reanimate), a
	// declared DamagesController (Ashes to Ashes), and the damage a
	// removal's gifted creature token sets off as it enters under its
	// new controller's payoffs (Rapid Hybridization under Purphoros);
	// refused below LifeFloor. Off (the baseline and the arena's
	// `heuristic-freeresolutionlife`) each is free, as before.
	PriceResolutionLife bool
	// PriceUpkeepLifeRows reads a your_upkeep row that costs its
	// controller life (Phyrexian Arena) as an engine row, less that life
	// over the window, as PriceFirstMainRows does a first-main row
	// (upkeep_row_life.go, #8168). Off, such a row yields nothing. On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-without:PriceUpkeepLifeRows`.
	PriceUpkeepLifeRows bool
	// PriceOwnDrawPunishers adds to an each-player draw (Folio of
	// Fancies) the life the bot's own per-draw punishers take from each
	// opponent (Scrawling Crawler, a row declaring Fires opponent_draw
	// with DrawerLosesLife), at DamageToOpponent and LethalBonus for each
	// seat it kills (symmetric_draw.go, #6724). Off (the baseline and the
	// arena's `heuristic-blindpunishers`) Folio for X=1 into a seat on 1
	// under the bot's Crawler priced as a gift and was passed.
	PriceOwnDrawPunishers bool
	// PriceSharedDrawPunishers prices the bot's own cast of a shared-draw
	// permanent whose opponent_draw row hits every drawer, its controller
	// too (DrawerAnyPlayer: Spiteful Visions), with the life it takes from
	// each live opponent's draws over engineTurns turns, less the life the
	// bot's own draws cost it on LifeCostValue's curve
	// (shared_draw_punishers.go, #8373). Off (BaselineConfig and
	// `heuristic-without:PriceSharedDrawPunishers`) the row is unpriced and
	// the card is a Howling Mine, as before.
	PriceSharedDrawPunishers bool
	// PriceSymmetricDamage refuses the cast of a symmetric upkeep damage
	// engine (Descent into Avernus, symmetric_damage.go, #6793) that
	// kills the bot no later than it kills every live opponent. Off (the
	// baseline and the arena's `heuristic-freedamage`) it is priced as
	// the Treasures it makes, as before.
	PriceSymmetricDamage bool
	// DrainOthersOnly reads a death_payoff row declared
	// death_payoff_others_only ("whenever another creature dies": Syr
	// Konrad, #6918) as not seeing its own source's death: the drain
	// kill search does not count it, sacrifices such a payoff last and
	// never feeds the last drain to the outlet, and a sweep's drain
	// loss leaves it out. Off, the arena's `heuristic-noothersonly`,
	// every payoff counts its own death, as before. On in DefaultConfig;
	// off in BaselineConfig.
	DrainOthersOnly bool
	// DrainCountsSacrificeGain makes the drain kill count what each
	// opponent gains back for each sacrifice (an opponent_sacrifice row's
	// LifeGain: Carmen, Cruel Skymarcher), and lets a creature outlet die
	// to another outlet that stays (sacrifice_gain.go, #6724). Off, the
	// arena's `heuristic-blindsacgain`, the count ignores the gain and
	// never sacrifices an outlet, as before. On in DefaultConfig; off in
	// BaselineConfig.
	DrainCountsSacrificeGain bool
	// PriceOwnPickGain prices a trigger's pick among the bot's own
	// creatures by what the effect adds to each (own_pick_gain.go,
	// #6895): nothing on a Saga creature past its last chapter, for a
	// keyword it has or for growth on a creature already lethal; a
	// shield by what losing the creature costs. It also sets
	// PriceBeneficialPicks' tiebreak. Off, the arena's
	// `heuristic-flatownpicks`, every own creature is priced the same
	// and the first listed wins. On in DefaultConfig; off in
	// BaselineConfig.
	PriceOwnPickGain bool

	FoodByLife bool
	// FoodReadsThreat prices FoodByLife's Food at the life the bot would
	// be on after the biggest opposing board's next swing, not at its
	// life now (food_treasure.go, #7475). Needs FoodByLife. On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-foodlifenow`.
	FoodReadsThreat bool
	// TopCardsFeedRevealDrain prices what the bot leaves on top of its own
	// library by the drain of a trigger of its own that reveals the top
	// card and makes each opponent lose its mana value
	// (Purpose.RevealsTopDrains, Yuriko; reveal_drain_top.go, #7953), when
	// a Ninja of its own is likely to connect. Off (the baseline and the
	// arena's `heuristic-without:TopCardsFeedRevealDrain`), the put-back
	// keeps what it least wants to hold.
	TopCardsFeedRevealDrain bool
	// OfferXLifeSteps asks the enumerator to announce a sweep whose X is
	// paid in life (Toxic Deluge) at each creature toughness on the board
	// as well as the largest X (xlife_offer.go, aiseat.XOfferer, #6711),
	// so the move price can pick the smallest X that does the job. Off
	// (the baseline and the arena's `heuristic-maxxlife`) only the
	// largest X is offered, as before.
	OfferXLifeSteps bool
	// ReadPromptLife prices a "pay {1} and 3 life" pay_unless, whose
	// life half rides only its question (Ripples of Undeath), as a
	// life payment: declined below the Phyrexian life floor (#6713).
	// Off in BaselineConfig and the arena's `heuristic-nocardtax`.
	ReadPromptLife bool
	// LifePayoff is the value proxy for one point of life a move's
	// cost charges — the life-cost twin of SpellPerMana, and there
	// for the same reason. No oracle text reaches a policy, so what
	// an ability DOES is unreadable and the only evidence of how
	// much it does is what it asks for. An ability that charges
	// seven life is presumed to buy about seven life's worth.
	//
	// Above Weights.Life on purpose, and that gap is the whole
	// behaviour: while the bot is comfortable, paying life is a
	// small profit, and as the total falls the quadratic danger
	// term in LifeCostValue overwhelms a linear payoff and the same
	// ability stops being worth it. Griselbrand at 40 draws seven;
	// Griselbrand at 12 does not.
	LifePayoff float64
	// LifeFloor is the life total a move's cost may never take the
	// bot below. One: the seat may spend itself to 1 if the
	// arithmetic really says so, and may never spend itself to 0,
	// because 0 is not a bad position — it is the end of the game
	// (CR 704.5a) and no payoff on the wire can be worth it.
	LifeFloor int
	// ScaleLifeToStart reads BlockChumpLife, BlockCardTradeLife,
	// Weights.DangerLife (and with it the life curve) and the floors
	// pegged to it as shares of the table's starting life over
	// StartingLife (start_life.go, #7192): a 20-life duel chumps at 4
	// and feels danger under 5, a 40-life Commander table keeps 8 and
	// 10. On in DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-fixedlife`.
	ScaleLifeToStart bool
	// FoodFeedsLifePayoffs counts each Food the bot controls as a
	// life-gain event it can make, one a turn, for a level or a permanent
	// that pays off life gain (Gourmand's Talent's level 2), and prices
	// eating one by what that event pays now (food_life.go, #7080). Off
	// (the baseline and the arena's `heuristic-foodlifeblind`) a Food
	// feeds nothing and eating it is the flat ActivateBase.
	FoodFeedsLifePayoffs bool
	// DrainGainsLife counts the life a devotion drain (Gray Merchant)
	// gains the bot, over its own life curve, beside the life the
	// opponents lose (return_aftermath.go, #6699). Off (the baseline and
	// the arena's `heuristic-nodraingain`) only their loss is counted.
	DrainGainsLife bool
	// DrainCountsOutletDeath lets a drain kill end with a creature
	// outlet sacrificed to itself (outlet_last_death.go, #6724): Carrion
	// Feeder, which can pay its own "sacrifice a creature", as the last
	// death a payoff sees. Off (the baseline and the arena's
	// `heuristic-without:DrainCountsOutletDeath`) the count always keeps the last outlet
	// back, and the bot passed with exactly that kill on board.
	DrainCountsOutletDeath bool
	// TokenRowsPayLife counts an activated row that declares makes_blocker
	// as declared for DeclaredRowsPayLife: the life buys that body, so it
	// is a cost, not the LifePayoff proxy (token_row_life.go, #7656). Off,
	// Trading Post's Goat was worth more for costing 1 life. On in
	// DefaultConfig; off in BaselineConfig.
	TokenRowsPayLife bool
	// FoodKeptAsFuel keeps a Food the bot would eat for life while another
	// of its own activated or mana abilities lists it among the Foods its
	// sacrifice cost takes (food_fuel.go, #8193, judged-44203ade-1183-s2:
	// Insatiable Frugivore's pump). Off, `heuristic-without:FoodKeptAsFuel`,
	// the Food is eaten at the flat price. On in DefaultConfig; off in
	// BaselineConfig.
	FoodKeptAsFuel bool
	// LethalSaveKeepsLife takes, from the casts that save the bot from
	// lethal combat damage (a life gain that outlives it, removal of
	// attackers, an attackers-only sweep), the one that leaves the most
	// life after combat (lethal_save_life.go, #10022): Aetherize over
	// Sphinx's Revelation for X=4 at 5 life against 7. Off,
	// `heuristic-without:LethalSaveKeepsLife`, the best-priced save is
	// cast. On in DefaultConfig; off in BaselineConfig.
	LethalSaveKeepsLife bool
	// ChargeOwnRowLife charges an activation of the bot's own the life its
	// row declares its controller loses (ControllerLosesLife on an
	// activated row: Professor Onyx's +1, Ob Nixilis Reignited's +1), at
	// LifeCostValue, and refuses one that takes the bot's last life
	// (own_row_life.go, #10344). Off, `heuristic-without:ChargeOwnRowLife`,
	// the life is free, as before the rows declared it. On in
	// DefaultConfig; off in BaselineConfig.
	ChargeOwnRowLife bool
}

// lifeDefaults sets the shipped values.
func lifeDefaults(c *LifeConfig) {
	// #6920: a card drawn under Sheoldred costs 2 life.
	c.PriceDrawPunishers = true
	// #7023: a token sacrificed under Bloodroot Apothecary costs 2 poison.
	c.PriceSacrificePunishers = true
	// #8391: and to a Clue's crack, whose move carries no MoveCost.
	c.SacrificePoisonWithoutCost = true
	c.ReadPromptLife = true
	c.PriceLifeGainPayoffs = true
	// #6919: Vito's team lifelink is the damage it gains and drains.
	c.LifelinkTeamDrain = true
	c.PriceNextSpellLife = true
	c.NextSpellLifeShare = 0.5
	// #6724: Gray Merchant's drain is a kill on board.
	c.DevotionDrains = true
	// #8385: Malakir Bloodwitch's drain by the Vampires.
	c.PriceSubtypeDrains = true
	// #8385: Deeproot Waters' Merfolk and Sanctum Seeker's Vampires.
	c.PriceSubtypeTriggers = true
	// #8333: Dire Fleet Ravager's third of each player's life.
	c.PriceLifeShareLoss = true
	// #6762: a locked life total and protection from everything.
	c.ReadLockedLife = true
	c.PunisherKillsSeat = true
	// #7708: a life-gain payoff under a lock never fires.
	c.LifeGainReadsLock = true
	c.DeathDrains = true
	// #10379: and the each-opponent drains already on their way.
	c.DrainTargetCountsEach = true
	// #10390: and the cast's own triggers.
	c.CastTriggersKillPick = true
	// #6713: life is priced by what it buys.
	c.PriceLifeBuys = true
	// #7056, #7057: and the life a spell's resolution takes.
	c.PriceResolutionLife = true
	// #8168: and an upkeep row's life (upkeep_row_life.go).
	c.PriceUpkeepLifeRows = true
	// #6724: Folio of Fancies under the bot's own Scrawling Crawler.
	c.PriceOwnDrawPunishers = true
	// #8373: Spiteful Visions' damage to every drawer.
	c.PriceSharedDrawPunishers = true
	// #6793: a symmetric damage engine is a race the bot must win.
	c.PriceSymmetricDamage = true
	// #6918: Syr Konrad does not see his own death.
	c.DrainOthersOnly = true
	// #6724: Carmen's gain per sacrifice is in the drain count.
	c.DrainCountsSacrificeGain = true
	// #6895: and to the creature it helps most.
	c.PriceOwnPickGain = true
	c.FoodByLife = true
	// #7475: the Food's life after the next swing.
	c.FoodReadsThreat = true
	// #7953: Yuriko's reveal drains by the card left second.
	c.TopCardsFeedRevealDrain = true
	// #8145: and a plain fog.
	c.HalfLifePlainFogs = true
	// #7584: a drain counted from the board is worth what it takes.
	c.PriceCountedLifeLoss = true
	// #7117: a declared row's life is a cost, not a second payoff.
	c.DeclaredRowsPayLife = true
	// #7187: so is a rider row's.
	c.RiderRowsPayLife = true
	// #7626: a Food nobody can eat is cheap, and the Greaves go back to
	// the commander after combat.
	c.ReadLifeGainLock = true
	// #7148: a player pick goes where it gains the most.
	c.PricePlayerPickGains = true
	// #7061: its own Teval's life is part of a cast's price.
	c.ChargeOwnCastLife = true
	// #7302: Sylvan Library names the spare lands, not the spell.
	c.PriceSylvanPick = true
	// #9036: and its 4 life at the total the next attack leaves.
	c.ConfirmLifeReadsAttack = true
	// #9039: and buys a card for what the card is worth.
	c.PriceSylvanKeep = true
	// #7828: the upkeep's punisher cast goes at a far better pick.
	c.PunisherPickAtBest = true
	// #4976: PriceXPumps stays off (no gain in the arena);
	// `heuristic-xpumps` turns it on.
	// #6711: a sweep whose X is paid in life is offered at each
	// toughness on the board.
	c.OfferXLifeSteps = true
	c.LifePayoff = 0.35
	c.LifeFloor = 1
	// #7634: a drain from a cast's sacrifice, by the life it leaves.
	c.CastDeathDrainByLife = true
	// #7192 (start_life.go).
	c.ScaleLifeToStart = true
	// #7080: a Food is a life-gain event for what pays one off.
	c.FoodFeedsLifePayoffs = true
	// #6699: what a graveyard return does besides the card.
	c.DrainGainsLife = true
	// #6724: the outlet's own death ends a drain kill.
	c.DrainCountsOutletDeath = true
	// #7656: the life a token-making row costs is only a cost.
	c.TokenRowsPayLife = true
	// #8193: a Food another row sacrifices is not eaten for life.
	c.FoodKeptAsFuel = true
	// #8273: a cast under an opponent's Kaervek costs its mana value.
	c.PriceCastPunishers = true
	// #10362: and Gleeful Arsonist's hit on the caster.
	c.CastPunishersHitCaster = true
	// #10397: and Harsh Mentor's hit on an activation.
	c.PriceActivationPunishers = true
	// #9987: and one whose pain, with the stack's damage, kills the bot.
	c.CastPainReadsStack = true
	// #9987: and an activation's.
	c.ActivationPainReadsStack = true
	// #9676: and one whose extra turn ends in the bot's loss.
	c.DeclineExtraTurnLoss = true
	// #9045: and a pick its target's own trigger punishes, that damage.
	c.PriceTargetPunishers = true
	// #9415: nor a creature that is its last life under a Blood Seeker.
	c.RefuseFatalEntries = true
	// #10022: the lethal save that leaves the most life.
	c.LethalSaveKeepsLife = true
	// #10344: an own row's "you lose N life" is paid out of its price.
	c.ChargeOwnRowLife = true
}

// lifeBaseline turns off what BaselineConfig leaves out.
func lifeBaseline(c *LifeConfig) {
	c.CastDeathDrainByLife = false
	c.ScaleLifeToStart = false
	c.ReadPromptLife = false
	c.PriceDrawPunishers = false
	c.PriceSacrificePunishers = false
	c.SacrificePoisonWithoutCost = false
	// #4979: lifegain payoffs on a lifelink attack.
	c.PriceLifeGainPayoffs = false
	c.LifelinkTeamDrain = false
	c.PriceNextSpellLife = false
	c.NextSpellLifeShare = 0
	c.DevotionDrains = false
	c.PriceSubtypeDrains = false
	c.PriceSubtypeTriggers = false
	c.PriceLifeShareLoss = false
	c.PunisherKillsSeat = false
	c.LifeGainReadsLock = false
	c.ReadLockedLife = false
	c.DeathDrains = false
	c.DrainTargetCountsEach = false
	c.CastTriggersKillPick = false
	c.PriceLifeBuys = false
	c.PriceResolutionLife = false
	c.PriceUpkeepLifeRows = false
	c.PriceOwnDrawPunishers = false
	c.PriceSharedDrawPunishers = false
	c.PriceSymmetricDamage = false
	c.DrainOthersOnly = false
	c.DrainCountsSacrificeGain = false
	c.PriceOwnPickGain = false
	c.FoodByLife = false
	c.FoodReadsThreat = false
	c.TopCardsFeedRevealDrain = false
	c.HalfLifePlainFogs = false
	c.PriceCountedLifeLoss = false
	c.DeclaredRowsPayLife = false
	c.RiderRowsPayLife = false
	c.ReadLifeGainLock = false
	c.PricePlayerPickGains = false
	c.ChargeOwnCastLife = false
	c.PriceCastPunishers = false
	c.PriceActivationPunishers = false
	c.CastPunishersHitCaster = false
	c.CastPainReadsStack = false
	c.ActivationPainReadsStack = false
	c.DeclineExtraTurnLoss = false
	c.PriceTargetPunishers = false
	c.RefuseFatalEntries = false
	c.PriceSylvanPick = false
	c.ConfirmLifeReadsAttack = false
	c.PriceSylvanKeep = false
	c.PunisherPickAtBest = false
	c.OfferXLifeSteps = false
	c.FoodFeedsLifePayoffs = false
	c.DrainGainsLife = false
	c.DrainCountsOutletDeath = false
	c.TokenRowsPayLife = false
	c.FoodKeptAsFuel = false
	c.LethalSaveKeepsLife = false
	c.ChargeOwnRowLife = false
}
