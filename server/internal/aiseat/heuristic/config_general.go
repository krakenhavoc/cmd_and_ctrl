package heuristic

// GeneralConfig holds the switches and numbers for the evaluation
// weights, the thresholds and what fits no other theme. Config embeds
// it.
type GeneralConfig struct {
	Weights Weights
	// PassThreshold is how much better than passing a move has to
	// be before the bot takes it in its own main phase. Small and
	// positive: the bot should act, but not for nothing.
	PassThreshold float64
	// InstantThreshold is the same bar outside a sorcery-speed
	// window. Higher, because holding an instant is a real option
	// and a bot that fires its removal at the first legal moment is
	// the classic rule-based-AI tell.
	InstantThreshold float64
	// SpellFloor is the least an untargeted instant or sorcery is worth
	// once it resolves (ADR 0126 §5): a spell whose effect the wire does
	// not carry is priced as a card that replaces itself and does a
	// little more. Just above Weights.Hand, so the cast clears
	// LeftoverThreshold and stays below PassThreshold: cheap spells fill
	// the leftover windows and never crowd out development in the first
	// main phase. A targeted spell is priced by its targets instead
	// (InstantThreshold's "hold it" is unchanged outside the windows,
	// ADR 0126 Out of scope), and an unimplemented card gets no floor.
	// Zero is off, the pre-S66 heuristic.
	SpellFloor float64
	// CountActivationsWaitForMain extends WaitForMain to a free activation
	// whose count reads a creature subtype the bot controls (Krenko, Mob
	// Boss's `tokens_per_controlled`): in the upkeep, before the draw, and
	// while the hand holds a creature card of it the bot can cast this
	// turn (waitmain_count.go, #8067). On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-without:CountActivationsWaitForMain`.
	CountActivationsWaitForMain bool
	// TeamAware reads a Two-Headed Giant table's teams off the wire
	// (PlayerView.Team, ADR 0248, #8521): a teammate is not an opponent
	// (CR 102.3), so it is left out of the opponent ranking and the
	// threat model, never attacked, and its permanents, spells and seat
	// are priced as the bot's own when a target is picked; and since the
	// team's life is shared (CR 810.4, 810.9), an attacker at the
	// teammate is blocked as one at the bot (teams.go). At a table with
	// no teams it changes nothing. On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-without:TeamAware`.
	TeamAware bool
	// TeamCoordination plays a Two-Headed Giant table with the teammate,
	// on top of TeamAware (#8521, teams_play.go): the crack-back is one
	// pooled swing at the team's shared life (CR 805.10a, 810.9) met by
	// both teammates' blockers (CR 805.10d), the all-in check counts the
	// team's attack at the whole opposing team (CR 805.10b), a team loses
	// to fifteen poison (CR 810.8d), damage at either opponent is worth
	// the same, and a commander attacks the opponent its commander damage
	// is on (CR 903.10a). It does nothing without a teammate. On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-without:TeamCoordination`.
	TeamCoordination bool
	// ArchenemyTeam, with TeamAware, plays an Archenemy table (ADR 0231,
	// GameView.archenemy) as a team game (#8582, archenemyTeams in
	// teams.go): the archenemy's opponents are one team (ADR 0231 owner
	// answer Q4(b)), so each takes the archenemy as its only opponent and
	// never attacks, burns or targets another with harm. They share no
	// life and no turns. Off, they play free-for-all, as before: 33 of 36
	// arena games went to the archenemy. On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-without:ArchenemyTeam`.
	ArchenemyTeam bool
	// TeamRace has the two-turn race and the attrition horizon count the
	// bot's team, on top of TeamCoordination (#8521, team_race.go): the
	// attackers its teammate has declared join the swing at the
	// defending team's shared life (CR 805.10b, 810.9), both defenders'
	// creatures block it now and next turn (CR 805.10d), a kill takes
	// both opponents out (CR 810.8a), and a teammate that is a bot is
	// banked to attack again next turn. A person's undeclared creatures
	// are never counted. It does nothing without a teammate. On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-without:TeamRace`.
	TeamRace bool
	// SharedTurnNext reads the next turn as the bot's when it is its
	// team's (CR 805.4), wherever a rule asks who plays next or walks the
	// seats until the bot (#9576, shared_turn_next.go): a chump before the
	// bot untaps, a block before its own sweep, a free tap, a forced
	// attack held for, and an extra turn. It does nothing without shared
	// turns. On in DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-without:SharedTurnNext`.
	SharedTurnNext bool
	// DrawPunishersCountTheStep reads an opposing draw punisher (Spiteful
	// Visions, Scrawling Crawler) by every card the coming draw step
	// brings, the extra ones shared-draw permanents give among them, to
	// the bot and to a teammate on the same life total (#9577,
	// draw_step_loss.go). It decides when an upkeep answer has to go at
	// the punisher, and how near the punisher is to killing the bot. On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-without:DrawPunishersCountTheStep`.
	DrawPunishersCountTheStep bool
	// TeamLastChance reads an opposing Two-Headed Giant team as the one
	// opponent left in DeadAnywayAttacks and DoomedKeepsNothing (#9575,
	// team_last_chance.go): one attack at the team's shared life (CR
	// 805.10a, 810.9), and one swing back that adds the teammate's
	// declared attackers. It needs TeamCoordination and does nothing
	// without a teammate. On in DefaultConfig; off in BaselineConfig and
	// the arena's `heuristic-without:TeamLastChance`.
	TeamLastChance bool
	// EmperorAware plays an Emperor table (ADR 0250, #8523, emperor.go):
	// an emperor's strength and threat count EmperorWeight times, since
	// a team wins and loses with its emperor (CR 809.5a–b); and an
	// emperor with no opponent beside it to attack (CR 809.3c) deploys
	// its creatures to a general who has one (CR 804.2). Without it the
	// bot never deploys. At any other table it changes nothing. On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-without:EmperorAware`.
	EmperorAware bool
	// StarAware plays a Star table (ADR 0252 §6, #8524, star.go): the
	// bot's two enemies (the players not beside it, whose departure wins
	// it the game) count StarEnemyWeight times in ScoreEval and the
	// threat ranking, its two allies StarAllyWeight, and an ally one
	// departure from winning StarRacingAllyWeight. At any other table it
	// changes nothing. On in DefaultConfig; off in BaselineConfig and the
	// arena's `heuristic-without:StarAware`.
	StarAware bool
	// StarAllyRemoval scales a removal or counter pick at an ally of
	// convenience's permanent or spell at a Star table by that ally's
	// weight over an enemy's (StarAllyWeight / StarEnemyWeight), so that
	// between two comparable targets the enemy's is taken: 46 of 135
	// removal picks went at an ally (star_removal.go, #9888). A racing
	// ally and every other table are unchanged. On in DefaultConfig; off
	// in BaselineConfig and `heuristic-without:StarAllyRemoval`.
	StarAllyRemoval bool
	// StarAllyChipAttacks declares no attack at a Star ally of
	// convenience (an ally whose own enemies are both still in) unless
	// the aggression rotation has turned to it, or the attacker's own
	// attack triggers pay for the swing (star_ally_chip.go, #10183):
	// chip damage at such an ally wins the bot nothing (ADR 0252 §6).
	// A kill there is already spared (StarSparesAllies), and a racing
	// ally and every other table are unchanged. On in DefaultConfig;
	// off in BaselineConfig and `heuristic-without:StarAllyChipAttacks`.
	StarAllyChipAttacks bool
	// EmperorSweepRange prices a wipe at a table with limited ranges of
	// influence by what it can reach (emperor_range.go, #8523): CR 801.10
	// spares every permanent whose controller is out of the caster's
	// range, so it is no part of the wipe's price. Inert at every other
	// table. On in DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-without:EmperorSweepRange`.
	EmperorSweepRange bool
	// SweepDeathsInRange carries EmperorSweepRange to a sweep's deaths
	// (emperor_range.go, #10329): the bot's own sweep kills no creature
	// out of its range of influence (CR 801.10), so no death payoff,
	// drain or aftermath counts it, and the bot's death drains reach no
	// opponent out of range. Inert at every table without limited
	// ranges. On in DefaultConfig; off in BaselineConfig and
	// `heuristic-without:SweepDeathsInRange`.
	SweepDeathsInRange bool
	// StarKingmakerSeat, with StarAware, keeps alive this turn a player
	// whose departure from a Star table wins the game for somebody else
	// and not the bot (star_kingmaker.go, bot263): no all-in, margin or
	// lethal attack at them and no each-opponent bullet that kills them.
	// At any other table it changes nothing. On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-without:StarKingmakerSeat`.
	StarKingmakerSeat bool
	// StarSparesAllies, with StarAware, plans no kill at a Star ally of
	// convenience (an ally whose own enemies are both still in,
	// star_kingmaker.go's starSpared, bot263): no all-in, race, attrition
	// line, lethal line or lethal attack at them. On in DefaultConfig; off
	// in BaselineConfig and the arena's `heuristic-without:StarSparesAllies`.
	StarSparesAllies bool
	// EmperorDeployByNeed sends an emperor's deploy (CR 804.2) to the
	// general who needs it most (emperor_flank.go, judged122, #9792): the one
	// whose opponents beside it bring the most power against its own,
	// the lower life on a tie. Before, the first general the moves listed
	// got every creature, and the other flank's general, unarmed, died
	// first and left the emperor open (CR 809.3c). Needs EmperorAware.
	// On in DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-without:EmperorDeployByNeed`.
	EmperorDeployByNeed bool
	// EmperorDeployLasting deploys (CR 804.2) only a creature that stays
	// one: a permanent that is a creature this turn only
	// (CardView.CreatureThisTurnOnly: a manland the emperor animated, a
	// crewed Vehicle) stays home (emperor_deploy_lasting.go, #10357). The
	// deploy taps it, so it can't attack that turn, and once the effect
	// ends it is a land or an artifact the general controls for good.
	// Before, the emperor paid {2}{R}{G} to animate Raging Ravine and gave
	// it away. Needs EmperorAware. On in DefaultConfig; off in
	// BaselineConfig and the arena's
	// `heuristic-without:EmperorDeployLasting`.
	EmperorDeployLasting bool
	// TeamLosses, with TeamAware, prices what a move costs the bot's
	// teammate as a cost to the bot (team_losses.go, data119): removal,
	// damage, a "you may destroy", a harmful counter and a shrink until
	// end of turn (#8620) aimed at the teammate's permanent,
	// a drain or graveyard hate aimed at the teammate, and the creature
	// an "each player sacrifices" enters trigger takes from it. On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-without:TeamLosses`.
	TeamLosses bool
	// TapsSpareTeammate, with TapStopsAttackers, reads a tap-only row's
	// pick of the teammate's permanent as one of the bot's own (#10044,
	// tap_stops.go): it stops nothing, so it is refused. Off, Drowner of
	// Hope tapped the teammate's Valgavoth before the team's combat at
	// the price of tapping an opponent's creature. On in DefaultConfig;
	// off in BaselineConfig and the arena's
	// `heuristic-without:TapsSpareTeammate`.
	TapsSpareTeammate bool
	// TeamTriggerLosses, with TeamLosses, carries it to the bot's own
	// triggers and to the enters removal a cast is credited with
	// (team_trigger_losses.go, #8643): a destroy, exile or stun trigger's
	// pick of the teammate's permanent is a loss, an exile trigger's pick
	// of the bot's own is too, and an enters trigger's removal counts
	// only the other team's permanents. On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-without:TeamTriggerLosses`.
	TeamTriggerLosses bool
	// TeamMassGoad, with TeamAware, prices a mass goad at a team table
	// (team_mass_goad.go, #8814): a goaded creature whose controller can
	// attack only the bot's team turns no attack away from it, so it gets
	// no second share; a teammate's creature is not goaded; and when the
	// goaded power that can reach a teammate (inside its controller's
	// range of influence, CR 801) is at least that teammate's life, the
	// cast is priced as the heads-up forced attack is. At a free-for-all
	// table it changes nothing. On in DefaultConfig; off in BaselineConfig
	// and the arena's `heuristic-without:TeamMassGoad`.
	TeamMassGoad bool
	// TeamEachLoss, with TeamCoordination, counts the bot's own "each
	// opponent loses N" (and N damage) once for each player of a team that
	// shares its life, and the team as one kill (team_each_loss.go, #9573).
	// Where life isn't shared it changes nothing. On in DefaultConfig; off
	// in BaselineConfig and the arena's `heuristic-without:TeamEachLoss`.
	TeamEachLoss bool
	// TeamEachLossAtUs is the same for what the opponents' each-opponent
	// and target drains take from the bot's team (team_each_loss.go,
	// #9573). On in DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-without:TeamEachLossAtUs`.
	TeamEachLossAtUs bool
	// XSearchWaits holds, in the bot's own turn, an X spell that searches
	// the library for a card of mana value X or less (Green Sun's Zenith,
	// Finale of Devastation) while next turn's X is at least twice this
	// one plus three (x_tutor_wait.go, #8076). Off, the arena's
	// `heuristic-without:XSearchWaits`, Finale was cast for X=1 on 22
	// permanents and found Stitcher's Supplier. On in DefaultConfig; off
	// in BaselineConfig.
	XSearchWaits bool
	// XSpellWaits holds, in the bot's own turn, any mana X spell cast for
	// an X that next turn's X is at least twice plus three, when that X
	// is priced at twice this one (x_spell_wait.go, #9775). Off, Epic
	// Experiment went for X=1 after X=6 was on offer the same turn. On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-without:XSpellWaits`.
	XSpellWaits bool
	// PriceReplacedValue prices an offer against what it replaces: a free cast
	// at X=0 against the card in hand, a dredge for lands against the draw
	// with the hand full of them, a new imprint against the old one
	// (replaced_value.go, #7119). On in DefaultConfig; off in BaselineConfig
	// and the arena's `heuristic-blindswap`.
	PriceReplacedValue bool
	// ImprintNeedsItsExile reads an unmarked creature card in exile as
	// Mimic Vat's imprint only when the view's log shows the Vat's own
	// trigger exiling it (replaced_value.go, #8458). A live view marks an
	// imprint (`exiled_with`), so an unmarked card is usually something
	// else's: an encore's or an escape's. Off (the baseline and
	// `heuristic-without:ImprintNeedsItsExile`) the only creature card in
	// exile is the imprint, and an empty Vat refused every creature.
	ImprintNeedsItsExile bool
	// PriceFreeActivations prices a tap row in the last window before the bot
	// untaps by the counters it puts, and a sacrifice whose creature comes
	// back at the end step without the body (free_activation.go, #7120). On in
	// DefaultConfig; off in BaselineConfig and the arena's `heuristic-
	// idlefree`.
	PriceFreeActivations bool
	// PriceDepartedSources prices the pick of a trigger whose source has
	// left the battlefield by what it does: the declared rows of the bot's
	// commander in the command zone, and a plain "N damage to any target"
	// (departed_source.go, #7629). On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-without:PriceDepartedSources`.
	PriceDepartedSources bool
	// PricePreconRows prices "exile enchanted creature" by the creature an
	// Aura is on, and a land put onto the battlefield from the hand only when
	// the hand holds one to spare (precon_rows.go, #7081). On in
	// DefaultConfig; off in BaselineConfig and the arena's `heuristic-
	// preconrowsflat`.
	PricePreconRows bool
	// PriceUnusedRows prices the activated rows that put a card onto the
	// battlefield, play one free from exile, drain each opponent as a mode or
	// pay for a spell with life (unused_rows.go, #6665). On in DefaultConfig;
	// off in BaselineConfig and the arena's `heuristic-unusedrows`.
	PriceUnusedRows bool
	// SpellPerMana is the value-per-mana proxy for a non-permanent
	// spell whose text the wire does not carry.
	SpellPerMana float64
	// CommanderBonus is the extra value of casting the commander:
	// it is the deck's best card and it comes back when it dies.
	CommanderBonus float64
	// CommanderFirstCastBonus is added to CommanderBonus while the
	// bot's commander has never been cast (#3615, fuel.go). In the
	// curated-deck baseline the commander went uncast in a fifth of
	// seat-games and waited a turn or more in another third, outbid
	// every main phase by cheaper cards. A recast pays tax and keeps
	// CommanderBonus alone. Zero (the arena's
	// `heuristic-nocommanderfirst`) prices a first cast like a recast.
	CommanderFirstCastBonus float64
	// PriceCommandZoneRows reads the ability rows and purpose the
	// command zone carries (#6659), so a commander's cast is priced by
	// what it declares, as a hand card's is: Tatyova's landfall,
	// Adeline's Humans, Teysa's doubled death triggers. Off (the arena's
	// `heuristic-nocommanderrows`) the bot reads its commander as the
	// bare body it saw before the wire sent them.
	PriceCommandZoneRows bool
	// ActivateBase is the flat value of using an activated ability.
	ActivateBase float64
	// PricePurposes turns on ADR 0126 §6's prices (purpose.go): a
	// spell, mode, alternative cost or own activated row that declares
	// what it does is priced by that, in place of the mana-value proxy
	// or ActivateBase, and a permanent's declared enters effect is added
	// to its body. Off (the zero value) is the pre-S66 heuristic.
	PricePurposes bool
	// CastSeesOpponentCards finds the card a cast names in an opponent's
	// hand or library when the view shows it, so a free cast of an
	// opponent's card (Silent-Blade Oni, Extract Brain) is priced as that
	// card under the bot's control, not as an unknown card at −1.20
	// (opponent_cards.go, #7270). On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-blindtheircards`.
	CastSeesOpponentCards bool
	// PriceHandAnthems prices the cast of a permanent with a declared
	// anthem (CardView.Anthems on a hand card: the creatures it would
	// reach now) by what it adds to them: each creature's value pumped
	// less its value now, the bot's own counted up and an opponent's
	// down (hand_anthem.go, #8173, bot111: Glorious Anthem was +0.80
	// beside 0 or 8 creatures, Legion Lieutenant +1.86 beside 10 Vampire
	// tokens). Off (the baseline and `heuristic-without:PriceHandAnthems`)
	// the cast keeps its flat price.
	PriceHandAnthems bool
	// PriceOpponentAmps adds to the removal price of an opponent's
	// damage amplifier (Torbran) the extra damage it makes that seat's
	// attackers and pingers deal the bot next turn, at LifeCostValue
	// (opponent_amps.go, #7073). Needs DamageAmplifiers. On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-noopponentamps`.
	PriceOpponentAmps bool
	// PriceIdlePumps prices a self pump that only adds toughness (Basalt
	// Gargoyle's "{R}: +0/+1 until end of turn") at valueInResponse
	// outside combat when nothing on the stack threatens its source
	// (idle_pump.go, #3615), where it was the flat ActivateBase and the
	// bot spent its spare mana on it every turn. On in DefaultConfig;
	// off in BaselineConfig and the arena's `heuristic-noidlepumps`.
	PriceIdlePumps bool
	// PriceUtilityBodies prices casting a creature with ability rows at
	// no less than the same card would be worth as a noncreature
	// permanent (Weights.utilityPermanentValue): Blood Artist's 0/1,
	// Thermo-Alchemist's 0/3 and Master of Etherium's */* priced their
	// body alone and sat below holding the card, so the curated decks
	// never cast their engines (#3615, utility_body.go). On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-noutilitybodies`.
	PriceUtilityBodies bool
	// PriceMayRummage prices a "you may discard N. If you do, draw M"
	// (Purpose.DrawsIfDiscards, #8026, data78, may_rummage.go) as the
	// draws less the discards when the hand left after the cast holds N
	// cards, and as nothing drawn when it doesn't: Thrilling Discovery.
	// Off (the baseline and `heuristic-without:PriceMayRummage`) such a
	// purpose is not priced, as before it was declared.
	PriceMayRummage bool
	// NinjaHoldKeepsActivations extends the same hold to activations: in
	// the window where a Ninja's cast is held, an activation that costs
	// mana waits when what it leaves no longer pays the cheapest held
	// ninjutsu, or the window's best held cast when that cast is worth
	// more (ninja_hold.go, #8190). Winged Boots' equip and two Cactus
	// Preserve animations took the mana Gonti and Fallen Shinobi's
	// ninjutsu were held for, at 10 life. On in DefaultConfig; off in
	// BaselineConfig and `heuristic-without:NinjaHoldKeepsActivations`.
	NinjaHoldKeepsActivations bool
	// NinjaHoldKeepsCasts extends it to the other casts and the turn
	// plan: in that window, a cast, or a plan's first cast, waits when
	// what it leaves no longer pays the window's best held cast and that
	// cast is worth more than it (the plan's total for a plan;
	// ninja_hold.go, #8272). Silver-Fur Master → Ledger Shredder (+6.56)
	// took the mana of a held Kindred Dominance (+65.77) at 14 life under
	// twelve Plants. On in DefaultConfig; off in BaselineConfig and
	// `heuristic-without:NinjaHoldKeepsCasts`.
	NinjaHoldKeepsCasts bool
	// StopOptionalLoops declines a "you may" trigger prompt the bot has
	// already answered yes optionalLoopCap times this turn, read by the
	// prompt's words so a loop of new objects counts as one ability
	// (optional_loop.go). Ondu Spiritdancer under Secret Arcade copies
	// itself, each copy triggers on its own entry with a fresh "once each
	// turn", and a bot that always says yes never ends the turn: CR
	// 732.2a leaves stopping an optional loop to its controller, and the
	// engine's breaker never sees it (every yes is a decision and every
	// token a new source). It also declines a "you may pay" of the
	// bot's own trigger once the stack holds optionalStackCap objects
	// (#7049: Ulalek, Fused Atrocity's copies double the stack with
	// each payment). And it accepts an opposing card's tap offer the bot
	// has declined optionalLoopCap times this turn (#9254,
	// tap_offer_loop.go): there the "no" is what goes round, with a
	// Charismatic Conqueror on each side. On in DefaultConfig; off in
	// BaselineConfig.
	StopOptionalLoops bool
	// StopTargetLoops prices a target pick of the bot's own below every
	// other once the bot has picked that target for the same prompt
	// optionalLoopCap times this turn, read by the prompt's words
	// (target_loop.go). A token copy of an opponent's Venser, Fervent
	// Forger copies that Venser again with each enter trigger, and the
	// trigger is not a "you may", so StopOptionalLoops never sees it
	// (data42, cube deal 1042215). Off, the arena's
	// `heuristic-targetloops`. On in DefaultConfig; off in BaselineConfig.
	StopTargetLoops bool
	// CommanderCapYield adds one turn of an opposing commander's declared
	// engine yield (PriceOpposingYield's rows, PriceOpposingPayoffs's
	// included) to #2679's cap on removal at it (net_removal.go,
	// commander_engine.go, #7212): the cap is its tax and one turn of
	// what it does, and for Purphoros, God of the Forge that turn is its
	// damage, not its noncreature body. Off, the arena's
	// `heuristic-commandercap`, the turn is its combat power alone, as
	// before. On in DefaultConfig; off in BaselineConfig.
	CommanderCapYield bool
	// ActBeforeLockedTurn does not hold an instant for an opponent's turn
	// the bot can't cast in ("your opponents can't cast spells during
	// your turn", Dragonlord Dromoka) when it removes the creature that
	// makes that opponent's next swing lethal (locked_turn.go, #6696),
	// and prices that creature's removal at LethalClockFloor or more. On
	// in DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-without:ActBeforeLockedTurn`.
	ActBeforeLockedTurn bool
	// RowCounterPicksBeneficial is PriceUndeclaredCounterPicks for the
	// bot's own activated rows (row_counter_pick.go, #7561): a row whose
	// effect puts +1/+1 counters on "target creature" and whose clause
	// declares neither Beneficial nor Harmful (Shambling Shell's
	// "Sacrifice this creature: Put a +1/+1 counter on target creature")
	// is priced as a Beneficial row under PriceBeneficialRows, so an
	// opponent's creature is no longer its removal target. On in
	// DefaultConfig; off in BaselineConfig.
	RowCounterPicksBeneficial bool
	// PriceCastEngines credits a cast with the bot's own "whenever you
	// cast a <kind> spell" rows it sets off (Sai), and the turn plan casts
	// a permanent with such a row (Vedalken Archmage) before the spells it
	// fires on and counts what it gives for them (cast_engines.go, #6696).
	// On in DefaultConfig; off in BaselineConfig.
	PriceCastEngines bool
	// CommanderPickByRecast prices an opposing commander the same way when
	// the bot answers a target prompt of its own effect, a trigger that is
	// already happening (commander_pick.go, #6719). Off (the baseline and
	// the arena's `heuristic-without:CommanderPickByRecast`) it keeps #2679's cap, and
	// the trigger takes a mana creature over the commander. A spell or an
	// activation being weighed keeps the cap either way.
	CommanderPickByRecast bool
	// CommanderCapCountsTax counts, under #2679's cap on a spell's removal
	// of an opposing commander, the turns past the next one its owner
	// can't pay for its next cast, tax included (commander_away.go,
	// #9512). Off (the baseline and the arena's
	// `heuristic-without:CommanderCapCountsTax`) a commander whose next
	// cast is fourteen mana beside nine lands is capped as if it came back
	// next turn.
	CommanderCapCountsTax bool
	// PriceEvenSplitDamage reads a target entry's DamageDividedEvenly
	// (Fireball's "X damage divided evenly, rounded down, among any
	// number of targets") as X divided by the move's picks, and declines a
	// split that deals each pick nothing (even_split_damage.go, #7960).
	// Off, `heuristic-without:PriceEvenSplitDamage`, the entry is hidden
	// and each pick is priced as an undeclared one. On in DefaultConfig;
	// off in BaselineConfig.
	PriceEvenSplitDamage bool
	// RefuseEmptyActivations prices below the pass an activation whose
	// only result on this board is a loss (empty_activations.go, #7183):
	// an undeclared row that gives up its source and removes X counters
	// it holds none of (Hourglass of the Lost at X = 0), and a creature
	// token whose declared toughness the bot's own entering damage
	// reaches (Glass-Cast Heart's Vampire under Marauding Raptor), worth
	// nothing. Off (the baseline and the arena's
	// `heuristic-emptyactivations`) both keep their old prices.
	RefuseEmptyActivations bool
	// RefuseEmptyCopyRows prices below the pass a row that copies a card
	// exiled with its source while none is (empty_copy_rows.go, #7439):
	// Mimic Vat with nothing imprinted makes no token. So does a row that
	// declares it only moves such cards (Currency Converter, #7459). Off (the baseline
	// and the arena's `heuristic-copyemptyvat`) it keeps the price of
	// what it declares.
	RefuseEmptyCopyRows bool
	// RefuseEmptyWhen prices below the pass a row on the board where it
	// declares it does nothing (empty_when.go, #7613): an animated land
	// that can't fight this turn, a self-copy under an earlier one on the
	// stack, +1/+1 counters on a noncreature, a loot with no hand. Off
	// (the baseline) such a row keeps its price.
	RefuseEmptyWhen bool
	// RefuseSameCopy extends RefuseEmptyWhen's "under_own_copy" to a
	// source that already is a copy of the pick (#10145,
	// held_graveyard_target.go): Lazav, the Multifarious became Copy
	// Catchers four times in one main phase. Off in BaselineConfig and
	// `heuristic-without:RefuseSameCopy`.
	RefuseSameCopy bool
	// RefuseUntargetedEmptyCast prices below the pass the cast of a spell
	// that declares it does nothing with no target (Purpose.EmptyWhen
	// "without_targets": Finale of Promise) when the cast picks none
	// (empty_cast.go, #8414). Off (the baseline, and the arena's
	// `heuristic-without:RefuseUntargetedEmptyCast`) such a cast keeps the
	// flat cast price, which climbs with X.
	RefuseUntargetedEmptyCast bool
	// PriceCastLockout charges a cast that bars the bot's other spells
	// this turn (Conduit of Worlds' graveyard cast) the best spell from
	// its hand or command zone it could pay for instead (cast_lockout.go,
	// #7643). On in DefaultConfig; off in BaselineConfig.
	PriceCastLockout bool
	// IdleCombatRows holds, with nothing of an opponent's on the stack,
	// a self pump of power alone or a self grant of combat or evasion
	// keywords (landwalk included) in a postcombat main or end step of
	// any turn, and a row that declares it reads only the attacking
	// creatures (NeedsAttackers, Tidal Flats) while none is in combat, for
	// the stack, as IdleKeywordGrants does (idle_combat_rows.go, #7573).
	// Off (the baseline and `heuristic-without:IdleCombatRows`) they keep
	// the flat ActivateBase there: Immolating Souleater paid 26 life after
	// combat.
	IdleCombatRows bool
	// PriceNamedOptions answers "as this enters, choose Believe or Doubt"
	// with the word whose declared abilities are worth more on the board,
	// and returns a permanent of the bot's to its hand for a card when the
	// card is worth more than replaying it (named_option.go, #7952). A
	// prompt with a word it can't price keeps the first. Off (the baseline
	// and `heuristic-without:PriceNamedOptions`) the first word is always
	// taken and nothing is returned.
	PriceNamedOptions bool
	// PriceBlackMarketModes, PriceTwoStreamsChoice and PriceCircusReturns
	// answer three planar prompts by what each answer makes
	// (planar_prompts.go, #8336): High and Dry Black Market's modes, Two
	// Streams Facility's green anchor or red waterfall, and Circus of the
	// Sun's return for cards. Off (the baseline and the arena's
	// `heuristic-without:<field>`) each keeps the enumerator's first answer.
	PriceBlackMarketModes bool
	PriceTwoStreamsChoice bool
	PriceCircusReturns    bool
	// PriceExileForSoldiers prices Abdel Adrian, Gorion's Ward's enters
	// pick ("exile any number of other nonland permanents you control
	// until Abdel Adrian leaves the battlefield; a 1/1 Soldier for each")
	// by each pick's Soldier against the permanent it takes off the
	// battlefield until it comes back, and never exiles a noncreature
	// permanent: its own Background, an Oblivion Ring (abdel_exile.go,
	// #8402). Off (the baseline and `heuristic-without:PriceExileForSoldiers`)
	// every answer is the flat 0.5, so the enumerator's "choose nothing"
	// stands.
	PriceExileForSoldiers bool
	// RareCastEngines prices a noncreature "whenever you cast a <kind>
	// spell" permanent a surveil looks at by what its trigger is expected
	// to give, when the bot's own cards are seldom of the kind
	// (rare_cast_engine.go, #7331): Ugin's Mastery. On in DefaultConfig;
	// off in BaselineConfig and as `heuristic-without:RareCastEngines`.
	RareCastEngines bool
	// BenefitsNoThreat stops an opponent's spell or ability aimed at the
	// bot's creature from reading as removal when its declared entry for
	// that target is a benefit, until end of turn or lasting (answers.go
	// declaredBenefit, #6757): Omo, Queen of Vesuva's everything counter
	// had Mortivore regenerate in answer. On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-benefitthreats`.
	BenefitsNoThreat bool
	// UnsupportedCasts prices no body for a creature that its own "when
	// you control no <permanents>, sacrifice this" takes as it lands
	// (doomed_creatures.go, #7617).
	UnsupportedCasts bool
	// BaitPassesWaitTest skips a bait that is itself a key spell (the
	// commander, or a costly spell priced high) when ADR 0246's wait test
	// would hold it at the table's risk (counter_wary_bait.go, #8142).
	// Off (the baseline and the arena's
	// `heuristic-without:BaitPassesWaitTest`) any cheaper cast is bait,
	// and the commander was cast into 79% counter risk.
	BaitPassesWaitTest bool
	// BaitHoldsWholeCard skips every cast of a card when BaitPassesWaitTest
	// skips one of them, so the weakest mode or target of a held modal
	// spell is no bait for it (counter_wary_card.go, #8720).
	BaitHoldsWholeCard bool
	// FreeHandCastFirst casts a spell that lets the bot cast another card
	// from its hand free before that card (free_hand_cast_first.go).
	FreeHandCastFirst bool
	// CommanderFreesHolds keeps no mana open for a spell that a commander
	// the bot controls or is casting makes free (free_with_commander.go).
	CommanderFreesHolds bool
	// SpecialActionValue prices a CR 116.2 special action —
	// foretelling a card, suspending one. Positive and modest: both
	// keywords trade this turn's mana for a cheaper or free cast
	// later, which is real value a seat should take when it has
	// nothing better to do with the mana, and never a reason to skip
	// casting the spell outright (a cast is priced by what it does,
	// and is usually worth more). It is the one price that makes
	// Lotus Bloom and Ancestral Vision playable at all: a card with
	// no mana cost can never be cast from hand (CR 118.6), so
	// suspending it is the only move it will ever have.
	SpecialActionValue float64
	// LeaderBoost multiplies a payoff aimed at the table's biggest
	// threat.
	LeaderBoost float64
	// SelfTargetPenalty prices a target pointed at the bot itself.
	SelfTargetPenalty float64
	// OwnPermanentTarget prices a target pointed at the bot's own
	// permanent — presumed a pump or a protection.
	OwnPermanentTarget float64
	// CounterValue prices countering a spell on the stack.
	CounterValue float64
	// PriceRiders prices the riders a purpose declares beside its main
	// effect (#4978, riders.go): scry, learn, discover, amass and the
	// Ring tempting the bot, at the weights below. Off (the zero value,
	// BaselineConfig, and the arena's `heuristic-noriders`) prices them
	// at nothing, as before: Preordain is Opt's draw and no more.
	PriceRiders bool
	// RingTempt is one tempting by the Ring while the bot controls a
	// creature to bear it; half of it with none, for the Ring's level.
	RingTempt float64
	// IdleRestrictRows prices a row whose whole purpose is "target
	// creature can't attack or block this turn" below passing once this
	// turn's blockers are declared (idle_restrict.go, #8010). Off (the
	// baseline and `heuristic-without:IdleRestrictRows`) Endbringer's row
	// was priced as removal at the bot's own end step.
	IdleRestrictRows bool
	// FaceCastReadsPurpose prices a cast of a card's other face by that
	// face's own declared purpose (CardFaceView.Purpose), where the face
	// had none (#8034, face_purpose.go): Earth, Heaven // Earth's aftermath
	// half, is the sweep it declares. On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-without:FaceCastReadsPurpose`.
	FaceCastReadsPurpose bool
	// Concede enables the concede heuristic. On by default and
	// deliberately conservative — see concede.go.
	Concede bool
	// ConcedeLife and ConcedeTurns are the trigger: at or below
	// ConcedeLife, with no board and no hand, for ConcedeTurns
	// consecutive turns.
	ConcedeLife int

	ConcedeTurns int
	// ConcedeOtherClocks lets the concede heuristic count a bot whose next
	// hit loses to poison or commander damage, whatever its life
	// (concede.go, #9306). On in DefaultConfig; off in BaselineConfig and
	// the arena's `heuristic-without:ConcedeOtherClocks`.
	ConcedeOtherClocks bool
	// ConcedeSparesTeammate keeps a bot at a Two-Headed Giant table from
	// conceding while its teammate is in the game, since the team leaves
	// together (concede.go). On in DefaultConfig; off in BaselineConfig and
	// the arena's `heuristic-without:ConcedeSparesTeammate`.
	ConcedeSparesTeammate bool
	// ConcedeReadsTurnStart judges each turn hopeless or not once, at the
	// bot's first decision in it (concede.go, #9302). Judged at every
	// decision, the card the bot draws for its turn reset the count
	// before it could play it, so heads-up, where every other turn is the
	// bot's own, three hopeless turns in a row never came. On in
	// DefaultConfig; off in BaselineConfig and
	// `heuristic-without:ConcedeReadsTurnStart`.
	ConcedeReadsTurnStart bool
	// PriceLastingMarks prices a pick whose clause declares a lasting
	// change (TargetPurpose.Lasting) as one that removes nothing: a harm
	// (Bounty Board's bounty counter) at an opponent's permanent is worth
	// a little and costs that at the bot's own; a benefit (Butch DeLoria's
	// menace counter) at an opponent's is a gift
	// (lasting_marks.go, #7635). Off (the baseline and
	// `heuristic-without:PriceLastingMarks`) every opposing pick is priced
	// as removal.
	PriceLastingMarks bool
	// PriceLastingShrinks prices a pick whose clause puts -1/-1 counters on
	// it (a lasting harm with a -N/-N Pump: Yawgmoth, Thran Physician) as
	// removal only when they kill it, otherwise by the power and toughness
	// they take (lasting_shrinks.go, #8557). Off (the baseline and
	// `heuristic-without:PriceLastingShrinks`) every opposing pick is
	// priced as removal.
	PriceLastingShrinks bool
	// TrinketSkipsSpentRows reads the view's spent mark on triggered rows
	// (ramp_first_minor.go's trinket, #7711): a spent row (rowSpent) on a
	// noncreature permanent does not make it an engine, so removal at a
	// Clue whose enters trigger has fired waits behind ramp on turns 2 and
	// 3. Off (the baseline and the arena's
	// `heuristic-without:TrinketSkipsSpentRows`) every triggered row makes
	// an engine.
	TrinketSkipsSpentRows bool
	// CompanionWaits takes the companion (ADR 0172 §7) only with mana
	// nothing else wants and into a hand with room for it: its {3} counts
	// against a held answer's mana, it is priced below a cast it can't be
	// paid beside, and it waits while the cleanup would discard for it
	// (companion_waits.go, #6768). Off (the baseline and the arena's
	// `heuristic-without:CompanionWaits`) it keeps its flat price, and the bot
	// took Jegantha into a full hand on turn 3 and discarded Path to Exile.
	CompanionWaits bool
	// PriceCastTriggerPicks prices the target of a cast trigger (Artisan
	// of Kozilek) by its declared row, its source still on the stack
	// (trigger_targets.go, #6699).
	PriceCastTriggerPicks bool
	// PriceDiceIgnore answers the roller's own "choose one of those rolls
	// to ignore" (Probability Flux, Ichor Elixir) by ignoring the worst
	// roll: a numbered die's lowest, and on the planar die anything before
	// a chaos (dice_ignore.go, #8112). Off
	// (`heuristic-without:PriceDiceIgnore`), every answer is unrecognised
	// and die 1 is always ignored. On in DefaultConfig; off in
	// BaselineConfig.
	PriceDiceIgnore bool
	// DuplicateLegendCasts prices a legendary permanent spell whose name
	// a legendary permanent the bot controls already has without a
	// lasting body, as DoomedCastBodies does, since the legend rule takes
	// one of the two (legend_duplicate_cast.go, #7936): a second Krenko,
	// Mob Boss cast beside an untapped one for 4 mana. Off (BaselineConfig
	// and the arena's `heuristic-without:DuplicateLegendCasts`) it is
	// priced as the only one.
	DuplicateLegendCasts bool
	// CommanderAwaitsReturn answers CR 903.9a's "put it into the command
	// zone?" no when the commander is owed a return to the battlefield: a
	// delayed end-step return (Disorder in the Court) or a waiting dies
	// trigger that returns it (Supernatural Stamina, undying), read from
	// delayed_triggers and pending_triggers (commander_return_owed.go,
	// #7784). Off (the baseline) it goes home and the return is lost.
	CommanderAwaitsReturn bool
	// CommanderSkipsLeavesReturns limits CommanderAwaitsReturn (#8481):
	// an "until it leaves the battlefield" exile by an opponent's
	// permanent that isn't a Saga (Grasp of Fate) is not a return owed,
	// so the commander goes home (commander_leaves_return.go). Off (the
	// baseline and `heuristic-without:CommanderSkipsLeavesReturns`) it
	// waits in exile for that permanent to leave.
	CommanderSkipsLeavesReturns bool
	// StopCastLoops stops a loop of the bot's own casts: past
	// castLoopCap casts of the same move in one turn it no longer offers
	// itself that cast (cast_loop.go, data70: Oathsworn Vampire into
	// Marauding Raptor and Pitiless Plunderer ran out the arena's wall).
	// On in DefaultConfig; off in BaselineConfig and
	// `heuristic-without:StopCastLoops`.
	StopCastLoops bool
	// StopActivationLoops stops a loop of the bot's own activations the
	// same way: past castLoopCap activations of the same move in one
	// turn it no longer offers itself that activation (cast_loop.go,
	// #8241). The move's label names the card and the row, not the
	// permanent, so a blink that returns its source as a new object is
	// still counted. Off (the baseline and
	// `heuristic-without:StopActivationLoops`) only casts are capped.
	StopActivationLoops bool
	// WinningLoopsRunOn lets a loop StopCastLoops, StopActivationLoops or
	// StopOptionalLoops would stop run on past the cap while each time
	// round lowers the opponents' remaining life and not the bot's
	// (winning_loop.go, #9289): a drain loop is a win, not a stall. It
	// still ends, at winningLoopCeiling or when the life stops falling.
	// On in DefaultConfig; off in BaselineConfig and
	// `heuristic-without:WinningLoopsRunOn`.
	WinningLoopsRunOn bool
	// CountLastOpponentOnce counts the last opponent's Strength once in
	// ScoreEval when two seats are left (#8116, ADR 0126 §4 amendment of
	// 2026-12-26). With one opponent the mean and the max are the same
	// seat, so OpponentMean plus OpponentMax counted it 1.5 times against
	// the bot's own once, and any sweep that cost the bot less than 1.5
	// times what it cost the opponent read as a gain, even well ahead
	// (9900300 round 9). On, both sides weigh 1x (OpponentMean). Off (the
	// baseline and `heuristic-without:CountLastOpponentOnce`) the opponent
	// weighs OpponentMean + OpponentMax. Three or more seats are unchanged.
	CountLastOpponentOnce bool
}

// generalDefaults sets the shipped values.
func generalDefaults(c *GeneralConfig) {
	c.Weights = DefaultWeights()
	c.PassThreshold = 0.25
	c.InstantThreshold = 1.50
	c.SpellFloor = 1.30
	c.SpellPerMana = 0.60
	c.CommanderBonus = 1.50
	// #3615: the first cast is worth more than a recast.
	c.CommanderFirstCastBonus = 1.50
	c.PriceCommandZoneRows = true
	c.ActivateBase = 0.50
	c.PricePurposes = true
	// #8173: an anthem in hand by the creatures it would pump.
	c.PriceHandAnthems = true
	// #3615: a toughness pump with nothing to stop waits.
	c.PriceIdlePumps = true
	// #3615: a utility creature is worth its rows.
	c.PriceUtilityBodies = true
	// #8190: from activations too.
	c.NinjaHoldKeepsActivations = true
	// #8272: and from other casts and the turn plan.
	c.NinjaHoldKeepsCasts = true
	c.PriceMayRummage = true
	// A "you may" loop of its own is stopped (optional_loop.go).
	c.StopOptionalLoops = true
	// A loop of its own through a target pick is stopped
	// (target_loop.go).
	c.StopTargetLoops = true
	// #7212: an engine commander's cap counts a turn of its engine.
	c.CommanderCapYield = true
	// #6719: a commander picked by the bot's own trigger.
	c.CommanderPickByRecast = true
	// #9512: a commander its owner can't recast next turn stays away.
	c.CommanderCapCountsTax = true
	// #6696: removal before a turn the bot can't cast in.
	c.ActBeforeLockedTurn = true
	// #6696: Vedalken Archmage before the artifacts it draws for.
	c.PriceCastEngines = true
	// #7561: an undeclared +1/+1 counter row's pick.
	c.RowCounterPicksBeneficial = true
	// #7960: Fireball's X is shared among its targets.
	c.PriceEvenSplitDamage = true
	// #7183: an activation that only costs the bot is not made.
	c.RefuseEmptyActivations = true
	// #7439: no copy of a card exiled with nothing.
	c.RefuseEmptyCopyRows = true
	// #7613: no activation that does nothing on this board, and no
	// mana for a mill without a plan.
	c.RefuseEmptyWhen = true
	c.RefuseSameCopy = true
	// #8414: nor a spell cast with no target when it does nothing then.
	c.RefuseUntargetedEmptyCast = true
	// #7643: a cast that is the turn's last costs the best it bars.
	c.PriceCastLockout = true
	c.IdleCombatRows = true
	c.PriceNamedOptions = true
	// #8336: three planar prompts.
	c.PriceBlackMarketModes = true
	c.PriceTwoStreamsChoice = true
	c.PriceCircusReturns = true
	// #8402: Abdel Adrian's exile for Soldiers.
	c.PriceExileForSoldiers = true
	// #7073: an opponent's damage amplifier is priced by its damage.
	c.PriceOpponentAmps = true
	// #7331: nor is an engine nothing fires worth a draw.
	c.RareCastEngines = true
	// #6757: a benefit aimed at the bot's creature is no threat.
	c.BenefitsNoThreat = true
	c.UnsupportedCasts = true
	// #8076: a Zenith waits for a much bigger X.
	c.XSearchWaits = true
	// #9775: and any X spell for a much more valuable X.
	c.XSpellWaits = true
	// #7119: an offer is weighed against what it replaces.
	c.PriceReplacedValue = true
	c.ImprintNeedsItsExile = true
	// #7120: an activation that costs nothing is taken.
	c.PriceFreeActivations = true
	// #7629: a dead creature's trigger is priced by what it does.
	c.PriceDepartedSources = true
	// #7081: an Aura exiles its host for what that is worth, and a hand land
	// needs a land in hand.
	c.PricePreconRows = true
	// #6665: a row that cheats a card out is worth the card.
	c.PriceUnusedRows = true
	// #8067: and Krenko waits for the Goblin in hand.
	c.CountActivationsWaitForMain = true
	c.TeamAware = true
	c.TeamCoordination = true
	c.ArchenemyTeam = true
	c.TeamRace = true
	c.SharedTurnNext = true
	c.DrawPunishersCountTheStep = true
	c.TeamLastChance = true
	c.EmperorAware = true
	c.StarAware = true
	// #9888: removal goes at an enemy before an ally of convenience.
	c.StarAllyRemoval = true
	// #10183: and no chip attack at an ally of convenience.
	c.StarAllyChipAttacks = true
	// #8523: and a wipe is priced by what its range reaches.
	c.EmperorSweepRange = true
	// #10329: and so are its deaths and the drains they make.
	c.SweepDeathsInRange = true
	c.StarKingmakerSeat = true
	c.StarSparesAllies = true
	c.EmperorDeployByNeed = true
	// #10357: and only a creature that stays one.
	c.EmperorDeployLasting = true
	// data119: and the teammate's losses are the bot's.
	c.TeamLosses = true
	// #10044: and a tap-only row spares the teammate's permanents.
	c.TapsSpareTeammate = true
	// #8643: and so are those its own triggers cause.
	c.TeamTriggerLosses = true
	// #8814: and a mass goad sends the attacks at the bot's team.
	c.TeamMassGoad = true
	// #9573: and "each opponent loses N" takes 2N from a shared life.
	c.TeamEachLoss = true
	c.TeamEachLossAtUs = true
	// #8142: and a key spell is no bait the wait rule would hold.
	c.BaitPassesWaitTest = true
	// #8720: and no other variant of a card it holds.
	c.BaitHoldsWholeCard = true
	c.FreeHandCastFirst = true
	c.CommanderFreesHolds = true
	c.SpecialActionValue = 1.00
	c.LeaderBoost = 1.50
	c.SelfTargetPenalty = 1.50
	c.OwnPermanentTarget = 0.40
	c.CounterValue = 3.00
	// #4978: the riders.
	c.PriceRiders = true
	c.RingTempt = 0.80
	// #8010: a combat restriction after the turn's blocks does nothing.
	c.IdleRestrictRows = true
	// #8034: a face cast is priced by the face's own purpose.
	c.FaceCastReadsPurpose = true
	c.Concede = true
	c.ConcedeLife = 3
	c.ConcedeTurns = 3
	// #9306: poison and commander damage lose the game too.
	c.ConcedeOtherClocks = true
	// A Two-Headed Giant concession is the teammate's loss too.
	c.ConcedeSparesTeammate = true
	// #9302: one judgement a turn, at its first decision.
	c.ConcedeReadsTurnStart = true
	// #7270: a free cast of an opponent's card is priced as the card.
	c.CastSeesOpponentCards = true
	// #7711: a spent enters row does not make an engine.
	c.TrinketSkipsSpentRows = true
	c.PriceLastingMarks = true
	// #8557: -1/-1 counters are removal only when they kill.
	c.PriceLastingShrinks = true
	// #6768: the companion waits for spare mana and hand room.
	c.CompanionWaits = true
	c.PriceCastTriggerPicks = true
	// #8112: the roller ignores its worst die.
	c.PriceDiceIgnore = true
	// #7936: a second copy of a legend it controls keeps no body.
	c.DuplicateLegendCasts = true
	// #7784: a commander owed a return to the battlefield waits for it.
	c.CommanderAwaitsReturn = true
	// #8481: but not for an opponent's Grasp of Fate to leave.
	c.CommanderSkipsLeavesReturns = true
	// data70: a loop of its own casts stops at castLoopCap.
	c.StopCastLoops = true
	// #8241: and so does a loop of its own activations.
	c.StopActivationLoops = true
	// #9289: but a loop draining the table runs on to the win.
	c.WinningLoopsRunOn = true
	// #8116: heads-up, the last opponent counts once.
	c.CountLastOpponentOnce = true
}

// generalBaseline turns off what BaselineConfig leaves out.
func generalBaseline(c *GeneralConfig) {
	c.CommanderFirstCastBonus = 0
	c.PriceCommandZoneRows = false
	// §2, mana sources (PR 3).
	c.Weights.ManaPerExtra = 0
	// §3, permanents by what they do (PR 4).
	c.Weights.PermanentPerMana = 0
	c.Weights.RowTriggered = 0
	c.Weights.RowStatic = 0
	c.Weights.RowActivated = 0
	c.Weights.RowCap = 0
	c.SpellFloor = 0
	// §4, §6's prices and §7's discard half (PR 7).
	c.PricePurposes = false
	c.CastSeesOpponentCards = false
	// ADR 0129 §7: energy, priced at nothing before it.
	c.Weights.Energy = 0
	// ADR 0188 Decision 10: extra and skipped turns, priced at nothing.
	c.Weights.Turn = 0
	c.Weights.BlockOnlyBody = 0
	// #9938: no memory of who attacked the bot.
	c.Weights.Retaliation = 0
	// #6665: every loyalty counter was worth the same.
	c.Weights.SpareLoyalty = 0
	c.FaceCastReadsPurpose = false
	c.IdleRestrictRows = false
	c.PriceHandAnthems = false
	c.PriceIdlePumps = false
	c.PriceUtilityBodies = false
	c.PriceMayRummage = false
	c.NinjaHoldKeepsActivations = false
	c.NinjaHoldKeepsCasts = false
	c.StopOptionalLoops = false
	c.StopTargetLoops = false
	c.CommanderCapYield = false
	c.CommanderPickByRecast = false
	c.CommanderCapCountsTax = false
	c.ActBeforeLockedTurn = false
	c.PriceCastEngines = false
	c.RowCounterPicksBeneficial = false
	c.PriceEvenSplitDamage = false
	c.RefuseEmptyActivations = false
	c.RefuseEmptyCopyRows = false
	c.RefuseEmptyWhen = false
	c.RefuseSameCopy = false
	c.RefuseUntargetedEmptyCast = false
	c.PriceCastLockout = false
	c.IdleCombatRows = false
	c.PriceNamedOptions = false
	c.PriceBlackMarketModes = false
	c.PriceTwoStreamsChoice = false
	c.PriceCircusReturns = false
	c.PriceExileForSoldiers = false
	c.PriceOpponentAmps = false
	c.RareCastEngines = false
	c.BenefitsNoThreat = false
	c.UnsupportedCasts = false
	c.XSearchWaits = false
	c.XSpellWaits = false
	c.PriceReplacedValue = false
	c.ImprintNeedsItsExile = false
	c.PriceFreeActivations = false
	c.PriceDepartedSources = false
	c.PricePreconRows = false
	c.PriceUnusedRows = false
	c.CountActivationsWaitForMain = false
	c.TeamAware = false
	c.TeamCoordination = false
	c.ArchenemyTeam = false
	c.TeamRace = false
	c.SharedTurnNext = false
	c.DrawPunishersCountTheStep = false
	c.TeamLastChance = false
	c.EmperorAware = false
	c.StarAware = false
	c.StarAllyRemoval = false
	c.StarAllyChipAttacks = false
	c.EmperorSweepRange = false
	c.SweepDeathsInRange = false
	c.StarKingmakerSeat = false
	c.StarSparesAllies = false
	c.EmperorDeployByNeed = false
	c.EmperorDeployLasting = false
	c.TeamLosses = false
	c.TapsSpareTeammate = false
	c.TeamTriggerLosses = false
	c.TeamMassGoad = false
	c.TeamEachLoss = false
	c.TeamEachLossAtUs = false
	c.BaitPassesWaitTest = false
	c.BaitHoldsWholeCard = false
	c.FreeHandCastFirst = false
	c.CommanderFreesHolds = false
	// #4978: riders priced at nothing.
	c.PriceRiders = false
	c.TrinketSkipsSpentRows = false
	c.PriceLastingMarks = false
	c.PriceLastingShrinks = false
	c.CompanionWaits = false
	c.PriceCastTriggerPicks = false
	c.PriceDiceIgnore = false
	c.DuplicateLegendCasts = false
	c.CommanderAwaitsReturn = false
	c.CommanderSkipsLeavesReturns = false
	c.StopCastLoops = false
	c.StopActivationLoops = false
	c.WinningLoopsRunOn = false
	c.CountLastOpponentOnce = false
	// #9306
	c.ConcedeOtherClocks = false
	c.ConcedeSparesTeammate = false
	c.ConcedeReadsTurnStart = false
}
