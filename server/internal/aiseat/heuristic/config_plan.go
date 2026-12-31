package heuristic

// PlanConfig holds the switches and numbers for planning a turn's
// casts, the order of plays, and the lookahead. Config embeds it.
type PlanConfig struct {
	// PlanSweepBeforeLoot orders a plan's draw that also discards after a
	// declared sweep the same mana pays for, when the discard may take the
	// sweep (plan_sweep.go, #6767). On in DefaultConfig; off in
	// BaselineConfig.
	PlanSweepBeforeLoot bool
	// CreatureBeforeEquip casts a creature from hand before the first
	// equip of an Equipment that only adds power and toughness, when the
	// mana does not pay for both (creature_before_equip.go, #7635: Mother
	// of Runes waited for Bonesplitter). On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-without:CreatureBeforeEquip`.
	CreatureBeforeEquip bool
	// EquipBeforeEquipmentCast makes the first equip of an Equipment the
	// bot has on none of its creatures, in place of a cast of another
	// Equipment card that is not a creature and does not attach itself,
	// when the equip costs no more mana than the cast
	// (equip_before_equipment_cast.go, #8189: Loxodon Warhammer was cast
	// while Sword of Fire and Ice sat beside Lyra). On in DefaultConfig;
	// off in BaselineConfig and the arena's
	// `heuristic-without:EquipBeforeEquipmentCast`.
	EquipBeforeEquipmentCast bool
	// OneShotCastYields casts another permanent before a one-shot one
	// (PriceOneShotCasts) when the mana does not pay for both and the
	// other is worth more with the card charged to each
	// (one_shot_yields.go, #7635: Lonis, Cryptozoologist waited for Soul
	// Snare). On in DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-without:OneShotCastYields`.
	OneShotCastYields bool
	// OrderTriggers orders the bot's own simultaneous triggers (CR
	// 603.3b) so what makes tokens, counters, cards or life resolves
	// before what reads them (trigger_order.go, #6676). Off (the
	// baseline and the arena's `heuristic-notriggerorder`) takes the
	// declared order, as before.
	OrderTriggers bool
	// StarTriggerOrder, at a Star table, resolves first the trigger that
	// takes out a player whose leaving wins the bot the game and last one
	// whose departure hands it to another seat (#9686, ADR 0252 §3), read
	// from the prompt's takes_out. On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-without:StarTriggerOrder`.
	StarTriggerOrder bool
	// PlanKeepsSweeps keeps a declared sweep whole in the turn plan
	// (plan_sweep.go, #6710): a creature the sweep would remove is cast
	// after it, not before (Mulldrifter, then Damnation, killed the bot's
	// own Mulldrifter), and the two-turn rock comparison never puts a
	// sweep off to next turn, whose board it cannot price. Off (the
	// baseline and the arena's `heuristic-nosweepplan`) orders the plan
	// as before.
	PlanKeepsSweeps bool
	// PlanSweepsPaidFirst casts the bot's own sweep before a body it
	// would remove even when the body adds mana, when the mana on hand
	// pays the sweep without it (plan_sweep.go, #6722): Kynaios and
	// Tiro, whose end-step land read as ramp, went before Blasphemous
	// Act and died to it. Off (the baseline and the arena's
	// `heuristic-rampbeforesweep`) a mana source keeps its place.
	PlanSweepsPaidFirst bool
	// FreeBeforeHold activates a loyalty ability that charges no mana,
	// priced above PassThreshold, before a hold turns the bot's own main
	// phase into a pass (free_before_hold.go, #7060): the hold keeps its
	// mana and the walker is not skipped for the turn. Off (the baseline
	// and the arena's `heuristic-nofreebeforehold`) the pass stands.
	FreeBeforeHold bool
	// LoyaltyBeforeCast activates the best free plus loyalty ability
	// before an instant or a sorcery that declares no sweep in the bot's
	// own sorcery-speed window (loyalty_before_cast.go, #7088): Elspeth's
	// +1 before Despark, and, with an opponent's mana open, before a
	// permanent spell when the plus is self-contained (#9994,
	// LoyaltyBeforePermanentCast). On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-loyaltyaftercast`.
	LoyaltyBeforeCast bool
	// LoyaltyBeforePermanentCast extends LoyaltyBeforeCast to a permanent
	// spell when an opponent holds open mana and the plus is
	// self-contained (loyalty_before_cast.go, #9994): Ugin, Eye of the
	// Storms's +2 before Liliana, Dreadhorde General. On in DefaultConfig;
	// off in BaselineConfig.
	LoyaltyBeforePermanentCast bool
	// PriceFirstMainRows reads a row that fires at the beginning of its
	// controller's first main phase (Black Market Connections) as an engine
	// row, less the life it costs (first_main_rows.go, #7654). On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-without:PriceFirstMainRows`.
	PriceFirstMainRows bool
	// PlanHandDiscardsLast puts a spell that discards the bot's whole hand
	// (Purpose.DiscardsHand: Windfall) after the other casts of a turn
	// plan (plan_hand_discard.go, #7634). On in DefaultConfig; off in
	// BaselineConfig and the arena's
	// `heuristic-without:PlanHandDiscardsLast`.
	PlanHandDiscardsLast bool
	// PlanStormLast puts a spell with storm (Purpose.Storm) after the
	// turn plan's other casts, so each one cast before it is a copy
	// (plan_storm.go, #8330: Elemental Eruption cast before Winged Boots
	// made one Dragon, not two). Off (BaselineConfig and
	// `heuristic-without:PlanStormLast`) §4's order takes it by value.
	PlanStormLast bool
	// PriceStormCopies prices a storm spell's cast with the copies storm
	// makes of it (storm_copies.go, #8334): one for each spell any seat
	// cast before it this turn (PlayerView.SpellsCastThisTurn, summed),
	// each worth StormCopyWeight of what the spell itself does, at most
	// StormCopyCap of them. Off (BaselineConfig and
	// `heuristic-without:PriceStormCopies`) a storm cast is priced as one
	// copy whatever the count.
	PriceStormCopies bool
	// StormCopyWeight is the share of the spell's own price each storm
	// copy adds. Below 1: a copy aimed at the original's pick may find it
	// gone, and its next-best pick is worth less.
	StormCopyWeight float64
	// StormCopyCap bounds the copies priced, so a long chain does not
	// price one cantrip's copies above the game.
	StormCopyCap int
	// PriceCastCopyEngines prices an instant or sorcery cast beside the
	// bot's own copy-on-cast engine with the copies it makes (#9665:
	// Swarm Intelligence, Double Vision, Chandra, Hope's Beacon,
	// Thousand-Year Storm; CastPayoff.Copies), at StormCopyWeight each
	// and within StormCopyCap with storm's. Off (BaselineConfig and
	// `heuristic-without:PriceCastCopyEngines`) such a cast is priced as
	// one spell.
	PriceCastCopyEngines bool
	// FlashBeforeSearch casts a flash permanent that pays out whenever an
	// opponent searches their library (Archivist of Oghma) in response to
	// an opponent's search on the stack, priced with what it gives, rather
	// than holding it (flash_before_search.go, #6696). On in DefaultConfig;
	// off in BaselineConfig.
	FlashBeforeSearch bool
	// DeckingMillBeforeMain lets such an activation go in the bot's own
	// upkeep or draw step, past ActivationsWaitForMain (decking_mill.go,
	// #7655). Needs PriceDeckingMills. Off in BaselineConfig.
	DeckingMillBeforeMain bool
	// LookBeforeDraw takes a "{T}: Scry N." or "{T}: Surveil N." row of a
	// noncreature permanent that makes no mana in the bot's upkeep, before
	// its draw, at PassThreshold (look_before_draw.go, #7647: The Grim
	// Captain's Locker). On in DefaultConfig; off in BaselineConfig and
	// the arena's `heuristic-without:LookBeforeDraw`, where it waits for
	// the main phase.
	LookBeforeDraw bool
	// RampCreatureWaits extends ActivationsWaitOffTurn to a creature's
	// free row that sacrifices it for lands entering tapped (Sakura-Tribe
	// Elder, ramp_creature_wait.go, bot52): in the bot's own main phase it
	// waits while the creature is untapped and no landfall payoff is out
	// or on offer, since the land is tapped either way and the creature
	// can block first. It is sacrificed in the end step before the bot's
	// turn, or in a block or in response, as before. Off (BaselineConfig
	// and the arena's `heuristic-without:RampCreatureWaits`) it is taken
	// at once.
	RampCreatureWaits bool
	// FreeCastFirst casts a permanent spell that costs no mana before an
	// activation or a pass, above LeftoverThreshold.
	FreeCastFirst bool
	// PowerUnlockPicks puts a trigger's +1/+1 counter on the bot's
	// creature it takes to the power the same trigger then checks
	// (Purpose.UnlocksAtPower, power_unlock.go, #7380): Fight Rigging's
	// counter on the 6/6, which turns the hidden card on, not on a 4/4.
	// On in DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-powerunlockflat`.
	PowerUnlockPicks bool
	// PlanSearchedLandMana counts, in the turn plan, the mana of the land a
	// declared land-only tutor (Sylvan Scrying) puts into the hand, when it
	// is this turn's land drop (searched_land_drop.go, #7632). Off (the
	// baseline and the arena's `heuristic-without:PlanSearchedLandMana`)
	// the tutor's cost is mana gone. It does nothing without
	// PriceSearchedLandDrop.
	PlanSearchedLandMana bool
	// PlanTurnMana turns on ADR 0136's turn plan: in its own main phase
	// with an empty stack, the bot picks the set of casts this turn's
	// mana buys the most with, and makes that set's first move. Off (the
	// zero value, BaselineConfig, and the arena's `heuristic-noplan`)
	// decides one move at a time. See plan.go.
	PlanTurnMana bool
	// PlanMaxCards is how many cards the plan considers: the ones whose
	// best single cast prices highest (ADR 0136 §1). Ten, so at most
	// 1,024 sets. Zero or less considers every card on offer.
	PlanMaxCards int
	// PlanLandDropsAsRamp orders a permanent that declares extra land
	// drops (purpose.extra_land_drops) with the plan's mana members,
	// ahead of its draws, so a land a draw finds can still be played
	// this turn (ADR 0136 §4, the amendment of 2026-10-08). Off (the
	// zero value) orders it with the rest, as PR 4 shipped.
	PlanLandDropsAsRamp bool
	// PlanFilterLands makes a filter land (Flooded Grove's "{G/U}, {T}:
	// Add {G}{G}, {G}{U}, or {U}{U}") a filter in the plan's mana model,
	// as ADR 0136 §2 describes one, its input paid with the colours it
	// names, instead of the plain {C} row that nets as much. Off (the
	// zero value) models the land as its {C} row, as PR 4 shipped.
	PlanFilterLands bool
	// PlanFilterFedLikeForLike feeds a filter's generic input (a
	// Signet's {1}) in the plan's mana model with a unit of a colour the
	// filter makes, when one ties for the auto-tapper's order, so running
	// the filter loses no colour (filter_fed_like.go, #10309). Off (the
	// zero value) the first tied unit feeds it: Izzet Signet ate the only
	// Plains, and Stroke of Midnight read as uncastable on four mana.
	PlanFilterFedLikeForLike bool
	// PlanRestrictedMana counts a mana ability whose mana may be spent
	// only on some spells (Cavern of Souls' chosen type, Delighted
	// Halfling's legendary spells) toward the casts its restriction
	// admits, and never toward the rest, as auto-pay plans it (ADR 0136's
	// amendment of 2026-10-16, #3976). Off (the zero value) leaves such a
	// row out of the plan's mana model, as ADR 0136 §2 shipped.
	PlanRestrictedMana bool
	// PlanTriggerMana counts, on each source the plan's mana model reads,
	// the mana a tap would add through triggered mana abilities, as the
	// view's trigger_adds names it (#4770, ADR 0074's amendment of
	// 2026-10-30, owner decision 2): a Swamp under Crypt Ghast makes
	// {B}{B}, a Forest under Mirari's Wake {G}{G}. Off (the zero value,
	// DefaultConfig and BaselineConfig) counts only `produced`, which CR
	// 106.7 keeps the trigger's mana out of: in #4770's arena the count
	// did not win more games and its plan misses rose (Crypt Ghast's
	// extort spends mana the plan does not budget), so it ships off and
	// the arena's `heuristic-triggermana` turns it on (docs/bot-testing.md).
	PlanTriggerMana bool
	// PlanSkipsTappedRockMana counts no mana this turn from a permanent
	// spell whose own row says it enters tapped (Worn Powerstone,
	// Coldsteel Heart, the Diamonds; plan_tapped_rock.go, #8510). Off,
	// castAddsMana counted the rock's mana the turn it was cast, and the
	// plan "Worn Powerstone → Burnished Hart" on four mana never cast Hart
	// (seed 11201102). On in DefaultConfig; off in BaselineConfig.
	PlanSkipsTappedRockMana bool
	// PlanLandRefunds counts the lands a spell untaps as it resolves
	// ("untap up to three lands", Frantic Search's refunds_lands) as mana
	// back for the plan's members after it, limited by the lands that are
	// tapped by then and what they make, and pays such a spell with lands
	// rather than rocks where they can (plan_land_refunds.go, #6767). On
	// in DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-nolandrefunds`.
	PlanLandRefunds bool
	// PlanOneShotRefunds lets the turn plan pay for such a spell with
	// one-shot mana (a Treasure) when nothing else pays for the set and
	// the lands sure to untap are at least its whole cost
	// (plan_oneshot_refunds.go, #7628). It needs PlanLandRefunds. On in
	// DefaultConfig; off in BaselineConfig.
	PlanOneShotRefunds bool
	// PlanRockTwoTurns weighs a mana source against the turn's chosen
	// line over two turns when this turn's mana pays for one or the
	// other, not both (ADR 0136's amendment of 2026-10-09, rocknow.go):
	// the source now and what next turn's mana then buys with it,
	// against the line now and what next turn's mana buys without it.
	// Off (the zero value) takes the line, as PR 4b shipped.
	PlanRockTwoTurns bool
	// PlanNextTurnDiscount is what next turn's casts are worth, per
	// point, against this turn's in that comparison.
	PlanNextTurnDiscount float64
	// PlanCommanderEngine is the share of its own price the commander
	// adds again in that comparison, wherever a line casts it
	// (rocknow.go, #6655). The commander is the engine the deck is built
	// around, so each turn earlier it lands is worth more than a body's
	// turn: the commander on curve beats a rock and a two-drop, and a
	// rock that puts it on the battlefield a turn early beats a
	// two-drop. Zero (BaselineConfig and the arena's
	// `heuristic-nocommanderengine`) prices it like any other card.
	PlanCommanderEngine float64
	// PlanCountedDrawsLast orders a turn-plan member whose draw is
	// counted over the bot's creatures after the creature members that
	// add to the count (plan_counted_draw.go, #6655): Armorcraft Judge
	// after the dorks Grumgully puts a counter on, Shamanic Revelation
	// after the creatures. It also counts a creature whose counted draw
	// reads its own +1/+1 counter. Off (BaselineConfig and the arena's
	// `heuristic-nocounteddrawslast`) orders the plan as before.
	PlanCountedDrawsLast bool
	// PlanCastPayoffsFirst orders a turn-plan permanent that pays
	// whenever the bot casts a spell before the members it pays on
	// (plan_cast_payoff.go, #7622): Guttersnipe before Faithless
	// Looting, Sunbird's Invocation before Karn and Jace. On in
	// DefaultConfig; off in BaselineConfig.
	PlanCastPayoffsFirst bool
	// RockFundsActivation casts a mana rock before an activation when
	// the mana pays for both in that order only
	// (rock_funds_activation.go, #7622): Arcane Signet off Sol Ring, then
	// Ransom Note off a Mountain and the Signet. On in DefaultConfig;
	// off in BaselineConfig.
	RockFundsActivation bool
	// PlanEnterPayoffsFirst orders, in the turn plan, a permanent with a
	// declared creature-enter payoff (Impact Tremors, Purphoros) before
	// the creatures and creature tokens it pays on (plan_enter_payoff.go,
	// #7589: Goblin Rabblemaster went before Impact Tremors). On in
	// DefaultConfig; off in BaselineConfig
	// (`heuristic-without:PlanEnterPayoffsFirst`).
	PlanEnterPayoffsFirst bool
	// PlanWeighTaxes weighs an opponent's optional mana tax (Rhystic
	// Study's "pay {1}?", Smothering Tithe's "pay {2}?") against the
	// turn plan's next member when paying would leave that member
	// unpayable this turn, and declines when the member is worth more
	// than what the tax prevents (ADR 0136's amendment of 2026-10-09,
	// tax.go). Off (the zero value) pays every tax it can, as before.
	PlanWeighTaxes bool
	// PlanHoldInstants holds the turn plan's instant-speed members for
	// the end step before the bot's turn, unless a later member needs
	// their mana or they draw with mana left after them (ADR 0136 §5,
	// owner answer 6, #2668, holdinstants.go). A held member keeps its
	// mana reserved in the plan; when every member left is held the bot
	// passes, and ADR 0126 §5 casts it in that end step. It also lets a
	// land swap that nets lands (Harrow) be a plan member. Off (the zero
	// value) casts instants like sorceries, as PR 4 shipped.
	PlanHoldInstants bool
	// PlanPhyrexianLife lets the turn plan take a Phyrexian card's
	// all-life cast in place of its mana one (plan_phyrexian.go, #7495):
	// the plan searches again with it, and keeps the set when the spell
	// the saved mana casts is worth more than the life. Only while the
	// life leaves the seat at or above phyrexianLifeFloor. Off (the
	// baseline and `heuristic-without:PlanPhyrexianLife`) a cast that
	// pays life is never a plan member, and mana pays whenever it can.
	PlanPhyrexianLife bool
	// LifeLossDrawsAfterCombat prices "draw a card for each opponent who
	// lost life this turn" by those opponents, and holds that
	// planeswalker's activation for the second main phase when the bot's
	// attack will add to them (after_combat_rows.go, #7620). On in
	// DefaultConfig; off in BaselineConfig.
	LifeLossDrawsAfterCombat bool
	// Lookahead plays the LookaheadWidth best main-phase casts by
	// today's price one turn cycle forward in the heuristic's own board
	// model (the crack-back and the bot's next swing) and re-ranks those
	// the forecast models against today's best cast (lookahead.go,
	// #6642). Off in DefaultConfig; on in the arena's
	// `heuristic-lookahead`.
	Lookahead bool
	// LookaheadWidth is how many candidates are played forward.
	LookaheadWidth int
	// LookaheadWeight scales the forecast's difference.
	LookaheadWeight float64
	// LookaheadNextTurn discounts the bot's next swing for what the
	// opponents do before it.
	LookaheadNextTurn float64
	// LookaheadSurvival adds, across every kind of cast, CrackBackDeath
	// for each lethal crack-back a modelled cast stops (lookahead.go).
	LookaheadSurvival bool
	// LookaheadMaxCards skips the lookahead on a bigger battlefield,
	// the deterministic time budget (0: no cap).
	LookaheadMaxCards int
	// LookaheadChannels has the forecast read the mana, cards and drain
	// channels of the next turn cycle as well as board combat, so ramp,
	// draw and drain casts are compared with bodies and removal instead
	// of being left out (lookahead.go, #6642). Off reads combat only,
	// round 11's like-for-like version.
	LookaheadChannels bool
	// LookaheadKeepPrices has the lookahead only re-rank the casts it
	// weighs: each keeps one of the prices today's model gave that set,
	// handed out in the forecast's order, so the best cast's price, which
	// the hold-ups and the turn plan compare against, never moves
	// (lookahead.go, #9920). Off adds the forecast's difference to each
	// price, which flipped a cast to a pass and back.
	LookaheadKeepPrices bool
	// LookaheadChannelsOffset has the mana, cards and drain channels
	// only make up the combat channel's lead of the best body among the
	// casts weighed, never add a lead of their own: today's price
	// already counts the cards a draw draws (lookahead.go, #9920).
	LookaheadChannelsOffset bool
	// LookaheadKeepsCommander keeps a cast of the bot's own commander
	// from the command zone out of the lookahead's re-ranking (with
	// LookaheadKeepPrices), unless another cast stops a lethal
	// crack-back: the forecast reads a body's power, not the engine a
	// commander is (lookahead_commander.go, #10180).
	LookaheadKeepsCommander bool
	// LookaheadReadsBestPick forecasts a cast that atBestPick will move
	// to its card's best held pick at that pick, not at the weaker target
	// the plan weighs it at (lookahead_best_pick.go, #10203). Off in
	// DefaultConfig and BaselineConfig; on in LookaheadConfig.
	LookaheadReadsBestPick bool
	// PlanRockFundsSet prices a mana rock below zero (a late rock, no
	// open deficit) at fundingRockPrice inside a turn-plan set whose
	// other members spend its mana this turn (plan_rock_funds.go,
	// #7484). Off (the baseline and the arena's
	// `heuristic-rockfundsnothing`) its late price counts in the set,
	// so Vihaan, Goldwaker alone (+4.15) beat Arcane Signet then Vihaan
	// (+3.95) and the Signet was stranded with one Swamp left.
	PlanRockFundsSet bool
	// PlanDropsRefusedCasts keeps a cast priced as refused (at or below
	// suicideValue: an opponent's cast punisher takes the bot's last life
	// for it, or any other refusal) out of the turn plan's candidates
	// (plan_refused.go, #10362). Off (the baseline and
	// `heuristic-without:PlanDropsRefusedCasts`) PlanRockFundsSet lifted a
	// refused rock to fundingRockPrice, and the plan cast it.
	PlanDropsRefusedCasts bool
	// PlanCostCuts lets the turn plan pay for a set with its cost
	// reducers first and the later members at the price they leave, when
	// the set can't be paid at today's prices (plan_cost_cuts.go, #7614):
	// Goreclaw, Terror of Qal Sisma, then Polukranos for {G}{G}. On in
	// DefaultConfig; off in BaselineConfig.
	PlanCostCuts bool
	// PlanDiscountTwoTurns has the two-turn comparison weigh a permanent
	// that makes a card the bot holds cheaper, next turn's casts charged
	// less under it: Goreclaw, Terror of Qal Sisma now and Phyrexian Hydra
	// for {2} less next turn (plan_early.go, #6659). Off in BaselineConfig.
	PlanDiscountTwoTurns bool
	// PlanLandfallTwoTurns weighs a permanent with a landfall payoff
	// against the turn's line over two turns while a land drop is left,
	// less this turn's trigger when it waits: Tatyova, Benthic Druid
	// before Wurmcoil Engine (plan_early.go, #6659). Off in
	// BaselineConfig.
	PlanLandfallTwoTurns bool
	// PlanEnterTreasures lets the Treasures a permanent makes as it enters
	// (the row's enters_treasures) pay for the turn plan's later casts,
	// when nothing else pays for the set (plan_treasures.go, #7871):
	// Prosperous Innkeeper, then Twinblade Assassins off four lands and
	// the Treasure. Off (the baseline) the plan counts no such mana, and
	// the bot cast the dearer creature and stranded the Innkeeper.
	PlanEnterTreasures bool
	// TakeKeepsExpiringCast (judged81, expiring_cast.go): on the bot's own
	// turn, a take that would leave a cast whose grant ends this turn
	// unpayable makes that cast instead, when it is worth more than half
	// the take. Off (the baseline and
	// `heuristic-without:TakeKeepsExpiringCast`) Nevinyrral's Disk took
	// the mana of a Commander's Sphere that left exile at the turn's end.
	TakeKeepsExpiringCast bool
}

// planDefaults sets the shipped values.
func planDefaults(c *PlanConfig) {
	c.PlanTurnMana = true
	c.PlanMaxCards = 10
	c.PlanLandDropsAsRamp = true
	c.PlanFilterLands = true
	c.PlanFilterFedLikeForLike = true
	c.PlanRestrictedMana = true
	// #6767: Frantic Search's three lands pay for the next spell.
	c.PlanLandRefunds = true
	// #7628: and a Treasure may start it when they all come back.
	c.PlanOneShotRefunds = true
	// #4770: PlanTriggerMana stays off (no gain in the arena);
	// `heuristic-triggermana` turns it on.
	// #8510: a rock that enters tapped makes no mana this turn.
	c.PlanSkipsTappedRockMana = true
	// A quarter off next turn: see ADR 0136's amendment of
	// 2026-10-09 for the reason.
	c.PlanRockTwoTurns = true
	c.PlanNextTurnDiscount = 0.75
	c.PlanCommanderEngine = 0.50
	c.PlanCountedDrawsLast = true
	// #7622: Guttersnipe before the spells that trigger it.
	c.PlanCastPayoffsFirst = true
	// #7622: Arcane Signet before the Clue its mana helps crack.
	c.RockFundsActivation = true
	// #7589: Impact Tremors before the Goblins it pays on.
	c.PlanEnterPayoffsFirst = true
	c.PlanWeighTaxes = true
	c.PlanHoldInstants = true
	// #7495: a Phyrexian symbol's life against what its mana casts.
	c.PlanPhyrexianLife = true
	// #7635: and is cast before a plain equip.
	c.CreatureBeforeEquip = true
	// #8189: the Equipment in play is equipped before another is cast.
	c.EquipBeforeEquipmentCast = true
	// #7635: a card that loses nothing by waiting waits.
	c.OneShotCastYields = true
	// #6676: producers before what reads them.
	c.OrderTriggers = true
	// #9686: at a Star table, the winning hit first.
	c.StarTriggerOrder = true
	// #6710: a wipe before the bot's own bodies, and never deferred.
	c.PlanKeepsSweeps = true
	// #6722: and before a ramp body it would kill, when it is paid without it.
	c.PlanSweepsPaidFirst = true
	// #7060: a loyalty ability is not skipped for a hold.
	c.FreeBeforeHold = true
	// #7088: a free plus ability before a cast.
	c.LoyaltyBeforeCast = true
	// #9994: and before a permanent spell, with an opponent's mana open.
	c.LoyaltyBeforePermanentCast = true
	c.PriceFirstMainRows = true
	// #7634: the rest of the hand before Windfall.
	c.PlanHandDiscardsLast = true
	c.PlanStormLast = true
	// #8334: and its copies at this turn's count.
	c.PriceStormCopies = true
	c.StormCopyWeight = 0.75
	c.StormCopyCap = 10
	// #9665: and the copies its own copy engines make.
	c.PriceCastCopyEngines = true
	// #6696: Archivist of Oghma in response to a search.
	c.FlashBeforeSearch = true
	c.DeckingMillBeforeMain = true
	c.RampCreatureWaits = true
	// #7647: a free scry or surveil before the draw.
	c.LookBeforeDraw = true
	// #6767: Damnation before the Faithless Looting that may discard it.
	c.PlanSweepBeforeLoot = true
	// #6642: the lookahead's shape, used only with Lookahead on.
	c.LookaheadWidth = 3
	c.LookaheadWeight = 1.0
	c.LookaheadNextTurn = 0.5
	c.LookaheadMaxCards = 200
	c.FreeCastFirst = true
	// #7380: the counter goes where the power check turns on.
	c.PowerUnlockPicks = true
	c.PlanSearchedLandMana = true
	c.LifeLossDrawsAfterCombat = true
	// #7484: a late rock whose mana pays this turn's other cast.
	c.PlanRockFundsSet = true
	// #10362: and a refused cast is no plan member.
	c.PlanDropsRefusedCasts = true
	// #7614: the card that makes the next one cheaper goes first.
	c.PlanCostCuts = true
	// #6659: casts that are worth more the earlier they go.
	c.PlanDiscountTwoTurns = true
	c.PlanLandfallTwoTurns = true
	// #7871: Prosperous Innkeeper's Treasure pays for the next cast.
	c.PlanEnterTreasures = true
	// judged81: a cast its grant ends this turn goes before one from hand.
	c.TakeKeepsExpiringCast = true
}

// planBaseline turns off what BaselineConfig leaves out.
func planBaseline(c *PlanConfig) {
	c.LifeLossDrawsAfterCombat = false
	// ADR 0136: the turn plan, which the pre-S66 heuristic never had.
	c.PlanTurnMana = false
	c.PlanMaxCards = 0
	c.PlanLandDropsAsRamp = false
	c.PlanFilterLands = false
	c.PlanFilterFedLikeForLike = false
	c.PlanRestrictedMana = false
	// #4770: trigger mana uncounted.
	c.PlanTriggerMana = false
	c.PlanSkipsTappedRockMana = false
	c.PlanLandRefunds = false
	c.PlanOneShotRefunds = false
	c.PlanRockTwoTurns = false
	c.PlanCommanderEngine = 0
	c.PlanCountedDrawsLast = false
	c.PlanCastPayoffsFirst = false
	c.RockFundsActivation = false
	c.PlanEnterPayoffsFirst = false
	c.PlanNextTurnDiscount = 0
	c.PlanWeighTaxes = false
	c.PlanHoldInstants = false
	c.PlanPhyrexianLife = false
	c.CreatureBeforeEquip = false
	c.EquipBeforeEquipmentCast = false
	c.OneShotCastYields = false
	c.OrderTriggers = false
	c.StarTriggerOrder = false
	c.PlanKeepsSweeps = false
	c.PlanSweepsPaidFirst = false
	c.FreeBeforeHold = false
	c.LoyaltyBeforeCast = false
	c.LoyaltyBeforePermanentCast = false
	c.PriceFirstMainRows = false
	c.PlanHandDiscardsLast = false
	c.PlanStormLast = false
	c.PriceStormCopies = false
	c.PriceCastCopyEngines = false
	c.FlashBeforeSearch = false
	c.DeckingMillBeforeMain = false
	c.RampCreatureWaits = false
	c.LookBeforeDraw = false
	c.PlanSweepBeforeLoot = false
	c.FreeCastFirst = false
	c.PowerUnlockPicks = false
	c.PlanSearchedLandMana = false
	c.PlanRockFundsSet = false
	c.PlanDropsRefusedCasts = false
	c.PlanCostCuts = false
	c.PlanDiscountTwoTurns = false
	c.PlanLandfallTwoTurns = false
	c.PlanEnterTreasures = false
	c.TakeKeepsExpiringCast = false
}
