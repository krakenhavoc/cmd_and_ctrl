package heuristic

// AttackConfig holds the switches and numbers for attacks, races and
// what stays home. Config embeds it.
type AttackConfig struct {
	// CapEquipDryRuns bounds one decision's dry runs of the attack planner
	// on a board after an equip move, for the haste moves
	// (haste_equip_move.go) and the kill splits (equip_split.go) together
	// (equip_dry_run_cap.go, #9944): as many as fit in three full runs at
	// the base run's cost, at least three and at most eight. A window that
	// asks for more runs them for the hardest-hitting new hosts and judges
	// the rest as moves with no dry run. On in DefaultConfig; off in
	// BaselineConfig and `heuristic-without:CapEquipDryRuns`.
	CapEquipDryRuns bool
	// WaitPastGoadEnds reads the legacy "goad — the goad ends" trigger
	// (goad_ends.go, #7535) as a trigger that targets nothing for
	// WaitPastTriggers (waitmain.go, #8147): it does nothing, and the
	// creatures it lists are no targets (CR 115.1). Laser Screwdriver
	// paid {3} to goad in the bot's own upkeep above two of them and
	// stranded Gisela in the main phase. On in DefaultConfig; off in
	// BaselineConfig and `heuristic-without:WaitPastGoadEnds`.
	WaitPastGoadEnds bool
	// CombatRemovalAimsAtMe declines the pick of a row of the bot's own
	// that declares RemovesAttacker (Labyrinth of Skophos) when the pick
	// is an opponent's attacker aimed at another player or at a permanent
	// the bot doesn't control (combat_removal_pick.go, #8302). Off,
	// `heuristic-without:CombatRemovalAimsAtMe`, the pick is priced as
	// removal whoever the attacker attacks. On in DefaultConfig; off in
	// BaselineConfig.
	CombatRemovalAimsAtMe bool
	// CombatRemovalSparesTheirBlocker prices such a row's pick of an
	// opponent's creature blocking another opponent's attacker by the
	// trample damage it lets through (combat_removal_blocker.go, #9469). On
	// in DefaultConfig; off in BaselineConfig and
	// `heuristic-without:CombatRemovalSparesTheirBlocker`.
	CombatRemovalSparesTheirBlocker bool
	// PendingCombatRemoval reads an attacker that the bot's own pending
	// activation of a RemovesAttacker row (Labyrinth of Skophos) targets
	// as out of combat (combat_removal_pending.go, #8380): its combat
	// damage at the bot no longer counts toward a second answer's lethal
	// credit or the damage removing it saves. Off,
	// `heuristic-without:PendingCombatRemoval`, the attacker is priced as
	// still attacking. On in DefaultConfig; off in BaselineConfig.
	PendingCombatRemoval bool
	// AttackReadsDamageDoublers doubles the bot's combat damage at a seat
	// for each permanent declaring DoublesDamageToChosen with that seat
	// as its chosen player (Sawhorn Nemesis), in the attack price, and
	// prices an attack at a seat the bot's own doubler chose while another
	// seat is open (damage_doubler.go, #8370). Off,
	// `heuristic-without:AttackReadsDamageDoublers`, the damage is read
	// undoubled and the open-seat rule skips that seat. On in
	// DefaultConfig; off in BaselineConfig.
	AttackReadsDamageDoublers bool
	// AttackReadsExchangeAmps has an attack's one-on-one exchange, at a
	// seat and at a planeswalker, read the damage amplifiers on both
	// creatures: the bot's own and a third seat's AnySource ones on the
	// attacker, the defender's (and a third seat's AnySource ones) on its
	// blocker, and either side's halving (Gisela) on what its creature is
	// dealt (attack_exchange_amps.go, #10003). Needs DamageAmplifiers.
	// Off, `heuristic-without:AttackReadsExchangeAmps`, the exchange reads
	// printed power. On in DefaultConfig; off in BaselineConfig.
	AttackReadsExchangeAmps bool
	// HoldOpensAttackMin is what the attack a held removal's pick opens
	// must gain for the bot to cast it in its own main phase anyway
	// (hold_removal.go, #6719). DefaultConfig's 1.50 is five damage at
	// DamageToOpponent, and any kill clears it (LethalBonus). Zero (the
	// baseline and the arena's `heuristic-chipopenings`) uses
	// PassThreshold, as #6596 did.
	HoldOpensAttackMin float64
	// OpensAttackBarExact keeps a rounding error from carrying an opened
	// attack worth exactly HoldOpensAttackMin past it (hold_removal.go,
	// #7631). On in DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-without:OpensAttackBarExact`.
	OpensAttackBarExact bool
	// OpensAttackOnEmptyStack lets held instant removal go for the attack
	// its pick opens only with the stack empty (hold_removal.go, #6767):
	// with anything on the stack, priority comes back in the same main
	// phase once it resolves, and the attack is weighed on the board it
	// leaves. Off, the attack releases the cast in response to the bot's
	// own spell, as before. On in DefaultConfig; off in BaselineConfig
	// and the arena's `heuristic-opensonstack`.
	OpensAttackOnEmptyStack bool
	// HoldAttackBounce makes an instant that sweeps only the attacking
	// creatures (Aetherize) a hold card for HoldUpMana while an opponent
	// can attack for the bot's life (attack_bounce_hold.go, #6770). On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-noattackbouncehold`.
	HoldAttackBounce bool
	// AttackBounceSweepsBoard also holds that sweep for the creature
	// tokens it ends when an opponent attacks with them, at any seat,
	// with no lethal attack needed (attack_bounce_hold.go, #6770): Aetherize kept up over Fact
	// or Fiction against twenty tokens. On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-attackbouncelethal`.
	AttackBounceSweepsBoard bool
	// ReleaseBeforeOutgrow casts held damage removal while it still kills
	// its pick: when the pick's controller has a land drop to come for a
	// landfall row that grows it, or an opposing team pump on the stack
	// reaches it, and the damage would not kill it after
	// (outgrow_hold.go, #8065). On in DefaultConfig; off in
	// BaselineConfig and the arena's
	// `heuristic-without:ReleaseBeforeOutgrow`.
	ReleaseBeforeOutgrow bool
	// ReleaseBeforeLandfallTeam casts held instant removal at a landfall
	// payoff that grows its controller's board (Avenger of Zendikar's
	// counters on each Plant, Rampaging Baloths' token) while that player
	// is the active player with a land drop left, short of its end step (landfall_team_hold.go, #10381). On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-without:ReleaseBeforeLandfallTeam`.
	ReleaseBeforeLandfallTeam bool
	// EquipStaysOnAttacker declines an optional trigger that would move
	// the bot's own Equipment onto a creature that just entered (Sword of
	// the Squeak, Inventor's Goggles, Hero's Blade) while it is on the
	// bot's creature that can still attack this turn, before attackers,
	// unless the Equipment grants haste (equip_reattach.go, #7301: Sword
	// of the Squeak moved off a hasty 10/9 onto a summoning-sick Squirrel
	// token). Off, the may keeps its default yes. On in DefaultConfig; off
	// in BaselineConfig and the arena's `heuristic-equipfollowsentry`.
	EquipStaysOnAttacker bool
	// EquipTakesCheaperRow prices an equip at idleEquipMove when another
	// offered equip of the same Equipment onto the same host costs
	// strictly less mana (equip_cheaper_row.go, #8418: under Puresteel
	// Paladin's Equip {0}, Kaldra Compleat's own Equip {7} tied it at
	// +0.90 and, offered first, was the one paid). Off, both rows keep
	// their price and the first offered wins the tie. On in
	// DefaultConfig; off in BaselineConfig and
	// `heuristic-without:EquipTakesCheaperRow`.
	EquipTakesCheaperRow bool
	// CreditAttackerRemoval credits removal at an attacker with
	// shieldLethalSave when the combat damage coming at the bot kills it
	// and, without that attacker, no longer does (attacker_save.go,
	// #7089). Off, the pick is priced by the attacker's body alone. On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-noattackersave`.
	CreditAttackerRemoval bool
	// AttackerRemovalBigHit credits removal at an attacker in an
	// opponent's declare attackers step while one of the bot's untapped
	// creatures could still block (attacker_big_hit.go, #10348): after
	// the bot's best blocks, the combat damage the kill stops is counted
	// when that damage is lethal or at least BlockHalverChumpShare of the
	// bot's life. Off, that step is not read while a blocker could block
	// (#7089's rule). On in DefaultConfig; off in BaselineConfig and
	// `heuristic-without:AttackerRemovalBigHit`.
	AttackerRemovalBigHit bool
	// AmpLethalRelease casts held removal at an opposing damage amplifier
	// (Purpose.DamageBonus: a third seat's Gisela) once the blocks are
	// known, when the combat damage coming at the bot kills it with the
	// amplifiers and not without the ones it picks (amp_lethal_release.go,
	// #10135). Off, such removal is held like any pick not in combat. On in
	// DefaultConfig; off in BaselineConfig and
	// `heuristic-without:AmpLethalRelease`.
	AmpLethalRelease bool
	// EvasiveAttackSave reads the combat damage coming at the bot in an
	// opponent's declare attackers step when the bot's untapped
	// creatures can block none of the attackers (fliers against a
	// ground team), for CreditAttackerRemoval and DrawSavesFromLethal
	// (attacker_save.go, #7089). Off, an untapped creature of any kind
	// leaves that step unread. On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-noevasivesave`.
	EvasiveAttackSave bool
	// PriceCrewAttacks prices a crew of the bot's own Vehicle in its own
	// precombat main phase and beginning of combat by the attack the
	// crewed Vehicle makes, in place of ActivateBase (crew_attack.go). On
	// in DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-nocrewattacks`.
	PriceCrewAttacks bool
	// CrewCountsAttackTriggers adds to that crew price what the crewed
	// Vehicle's attack sets off among the bot's own declared attack
	// triggers, its own "whenever this Vehicle attacks" first
	// (crew_attack.go, #8240: Rolling Hamsphere's three Hamsters). Off
	// (BaselineConfig and `heuristic-without:CrewCountsAttackTriggers`)
	// the crew is worth the Vehicle's attack alone.
	CrewCountsAttackTriggers bool
	// PriceCantBlock prices a declared "can't block this turn" on an
	// opponent's creature (Pump.CantBlock, #4977, cant_block.go) by the
	// attack it opens: on the bot's own turn before blockers, the swing
	// at that creature's controller with the move's can't-block picks
	// unable to block, less the swing with them able, plus LethalBonus
	// when they turn the all-in swing into a kill; after blockers and on
	// another seat's turn nothing. Off (the zero value, DefaultConfig
	// and BaselineConfig) prices each such pick as the removal a harm
	// with no printed amount is, so Daring Discovery is three removal
	// spells: in #4977's arena the price lost head-to-head, so it ships
	// off and the arena's `heuristic-cantblock` turns it on
	// (docs/bot-testing.md). Read only with PriceTemporaryEffects on.
	PriceCantBlock bool
	// CantBlockNeedsBlocker prices a declared "can't block this turn" with
	// no -N/-N at nothing on a creature that can't block this turn anyway:
	// tapped, already barred from blocking, or after the turn's blocks are
	// declared (cant_block_idle.go, #7627). Off (BaselineConfig and
	// `heuristic-without:CantBlockNeedsBlocker`) Duct Crawler's row was
	// priced as removal of an already-tapped Custodi Soulbinders (+16.89).
	CantBlockNeedsBlocker bool
	// CantBlockNeedsAttacker extends CantBlockNeedsBlocker (#9336's audit,
	// cant_block_idle.go): a bare "can't block this turn" is also worth
	// nothing off the bot's own turn, and on it when the bot has no creature
	// that could attack (or is attacking) that the pick could block. Off
	// (`heuristic-without:CantBlockNeedsAttacker`) such a pick was priced
	// as removal: 9.58 on an opponent's 5/5 with the bot's board empty,
	// against Murder's 10.78.
	CantBlockNeedsAttacker bool
	// PriceExert turns on ADR 0130 §9 (owner decision 4): the twin
	// attack move that exerts its attacker is priced by what the
	// exert's rows declare against what the creature gives up by
	// staying tapped (exert.go), and taken when it is worth more than
	// the plain attack. Off (the zero value) never exerts.
	PriceExert bool
	// ExertCostWeight scales an exert's cost: the creature's next-turn
	// attack value plus its blocking value across the opponents' turns.
	ExertCostWeight float64
	// AttackPunishers prices the attacker that brings the bot's attack
	// to an opponent's declared attack-count trigger (#6922,
	// attack_punisher.go): Aurelia, the Law Above's 3 damage at five
	// attackers. It is never sent when the damage kills the bot, nor as
	// a spare attacker in a kill already made, nor when its attack is
	// worth less than the trigger costs. Off (the zero value) reads such
	// a permanent as its body.
	AttackPunishers bool
	// PriceAnimateAttacks prices a row of the bot's own whose target
	// entry declares Animates (Llanowar Loamspeaker's land made a 3/3
	// haste creature, #6665, animate_attack.go) by the attack the
	// animated permanent makes this turn, in place of ActivateBase. Off
	// (the zero value, and the arena's `heuristic-noanimateattacks`)
	// keeps ActivateBase.
	PriceAnimateAttacks bool
	// RemovalSeesAttackGrowth prices removing an opponent's creature
	// whose own attack trigger doubles its +1/+1 counters (Kalonian
	// Hydra, Purpose.DoublesTeamCounters on a self_attacks row) at the
	// size its next attack makes it (#6921, picked_removal.go). Off (the
	// zero value) prices it at its size now.
	RemovalSeesAttackGrowth bool
	// PumpUnblockedAttackers lets an untargeted self power pump on the
	// bot's own attacker that no creature blocks, after blocks, clear
	// the spare-mana-in-combat bar as a targeted pump does (#7797,
	// unblocked_pump.go): Shivan Dragon's firebreathing was never used
	// in 197 windows of data65's Standard games. When the pumps the
	// bot's mana pays make the attack lethal, mana kept for a later cast
	// doesn't hold it back. On in DefaultConfig; off in BaselineConfig
	// and the arena's `heuristic-without:PumpUnblockedAttackers`.
	PumpUnblockedAttackers bool
	// DeadAnywayAttacks sends every attacker with power at the last
	// opponent when the crack-back kills the bot whatever it keeps home
	// and the swing could kill unblocked (dead_anyway.go, #6724, #6791).
	// On in DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-nodeadanyway`.
	DeadAnywayAttacks bool
	// OwnAttackPumps counts the bot's own "whenever this attacks" team
	// pumps (Purpose.Fires self_attacks with a TeamPump: Goreclaw's
	// +1/+1 and trample for power 4 or greater) in every check that asks
	// what its swing deals, while that swing is still to be declared
	// (own_attack_pumps.go, #6724). On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-noattackpumps`.
	OwnAttackPumps bool
	// AttackPings counts the damage the bot's "whenever a creature you
	// control attacks" rows deal (Purpose.Fires creature_attacks with
	// DamageDefender: Hellrider's 1 for each attacker) in every check
	// that asks what its swing deals, while that swing is still to be
	// declared (attack_pings.go, #6724). On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-noattackpings`.
	AttackPings bool
	// SelfAttackDamage counts the damage each opponent takes from an
	// attacker's own "whenever this creature attacks" row (Purpose.Fires
	// self_attacks with DamageEachOpponent: Tectonic Giant's 3) in every
	// check that asks what its swing deals, while that swing is still to
	// be declared (attack_pings.go, #6610). On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-noselfattackdamage`.
	SelfAttackDamage bool
	// SelfAttackDefenderDamage counts, in the same checks, what a
	// "whenever this attacks" row deals the defending player counted on
	// that player's permanents (Purpose.DamageDefenderPerType: Generous
	// Plunderer's artifacts), for the seat being checked
	// (attack_defender_damage.go, #8234). On in DefaultConfig; off in
	// BaselineConfig and `heuristic-without:SelfAttackDefenderDamage`.
	SelfAttackDefenderDamage bool
	// PriceAttackPings adds the pings AttackPings counts to the price of a
	// swing that does not kill: wideValue's damage and attackValue's, at
	// the rate and threat scale of combat damage (attack_ping_price.go,
	// #6868). Off (the baseline and the arena's `heuristic-nopingprice`)
	// the pings count toward a kill only.
	PriceAttackPings bool
	// KeepBestPick casts a removal card whose best pick is held for an
	// opponent's turn (hold_removal.go, keep_answers.go) at that pick,
	// not at one worth HeldPickMargin less, when the card is spent now
	// (held_pick.go, #6767). On
	// in DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-nobestpick`.
	KeepBestPick bool
	// BestPickInCombat extends KeepBestPick to a pick released because it
	// attacks the bot: the card goes at its best held pick when that pick
	// is worth more than HeldPickMargin above the attacker's price plus
	// the life its damage costs this combat (held_pick.go, #6767). Off,
	// an attacker at the bot is always answered, as #6800 had it. On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-attackerpick`.
	BestPickInCombat bool
	// BestPickKeepsOpening extends BestPickInCombat to a pick released
	// because removing it opens the bot's attack (hold_removal.go): the
	// pick is worth its price plus the attack it opens (removalOpens), and
	// the card leaves it for its best held pick only past HeldPickMargin
	// above that (opened_pick.go, #9038). Off, Swords to Plowshares let go
	// at Laurine for an attack at a seat on 8 life went at another seat's
	// Whisperwood Elemental, and the bot attacked nobody. On in
	// DefaultConfig; off in BaselineConfig.
	BestPickKeepsOpening bool
	// BestPickKeepsResponse extends BestPickInCombat to a pick released
	// because an opponent's stack item targets it (stack_hold.go): the card
	// leaves it for its best held pick, which no such item targets, only
	// past InCombatPickRatio of its price, since what the response stops
	// is not priced (response_pick.go, #9038). Off, Path to Exile let go at Body of
	// Knowledge in answer to the fight that kills the bot's Angelic
	// Aberration went at another seat's 2/4. On in DefaultConfig; off in
	// BaselineConfig.
	BestPickKeepsResponse bool
	// HoldThroughChip keeps held instant removal through an attack at the
	// bot that costs it no more than PassThreshold on the life curve
	// (hold_chip_attack.go, #7608). Off, any attacker at the bot lets the
	// removal go. On in DefaultConfig; off in BaselineConfig.
	HoldThroughChip bool
	// ChipBarHeldGap raises HoldThroughChip's bar to holdRemovalShare of
	// the gap between the card's best held pick and the attacker's price,
	// when that is more than PassThreshold (chip_bar_held_gap.go, #9955).
	// Off, the bar is PassThreshold. On in DefaultConfig; off in
	// BaselineConfig.
	ChipBarHeldGap bool
	// ChipSkipsNonHitRows leaves out of HoldThroughChip's "may fire on a
	// hit" the triggered rows that cannot: an enters row, an enrage
	// (damaged_payoff) row, and an Equipment row whose host_trigger is
	// another event (hold_chip_attack.go, #9030). Off, a lone 1/3 Aftermath
	// Analyst, whose only trigger is its enters mill, is no chip attack. On
	// in DefaultConfig; off in BaselineConfig.
	ChipSkipsNonHitRows bool
	// BestPickBlockers extends BestPickInCombat to a pick released
	// because it blocks one of the bot's attackers: the blocker is priced
	// with what removing it saves this combat (the attacker it would
	// help kill, a trampler's damage it soaks), and the card goes at its
	// best held pick when that is worth more (held_pick.go, #6767). Off,
	// a blocker is always answered. On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-blockerpick`.
	BestPickBlockers bool
	// BestPickIdleBlocker drops InCombatPickRatio for a blocker whose
	// removal saves nothing this combat (blockerSaved is 0: no attacker
	// it blocks lives without it, no trampler's damage goes through):
	// the card goes at its best held pick whenever that is worth
	// HeldPickMargin more, as at a pick out of combat (held_pick.go,
	// #8935). Off, the arena's `heuristic-without:BestPickIdleBlocker`,
	// such a blocker keeps the ratio. On in DefaultConfig; off in
	// BaselineConfig.
	BestPickIdleBlocker bool
	// BestPickTakesChipHold moves a removal cast to the same card's pick
	// that HoldThroughChip set aside when that pick is priced more than
	// HeldPickMargin higher: the card is spent in the window either way
	// (chip_held_pick.go, bot321's removal-target audit: Infernal Grasp at
	// Walking Ballista over an attacking Chief of the Foundry). On in
	// DefaultConfig; off in BaselineConfig.
	BestPickTakesChipHold bool
	// BestPickAtWalkers extends BestPickInCombat to a pick released because
	// it attacks the bot's planeswalker: the attacker is priced with what
	// the planeswalker loses to it (held_pick.go, #6767). Off, such an
	// attacker is always answered. On in DefaultConfig; off in
	// BaselineConfig.
	BestPickAtWalkers bool
	// GradeLeaderBoost grades RemovalByThreat's LeaderBoost by how far
	// the leader's threat Score leads the second opponent's
	// (removal_threat.go, #7213): toward 1 below LeaderTieRatio, toward
	// LeaderBoostMax from LeaderRunawayRatio up, LeaderBoost between. A
	// duel keeps LeaderBoost. Off, the arena's `heuristic-flatleaderboost`,
	// the leader gets LeaderBoost however small or large its lead, as
	// before. On in DefaultConfig; off in BaselineConfig.
	GradeLeaderBoost bool
	// PlayerPickRanksOpponents breaks a tie between opponents for a harmful
	// player pick the bot can't size by their place in the threat ranking
	// (player_pick_rank.go): the next most threatening opponent, not the
	// lowest seat. Off (the baseline and
	// `heuristic-without:PlayerPickRanksOpponents`) the tie goes to the
	// enumerator's first.
	PlayerPickRanksOpponents bool
	// LeaderTieRatio is the leader's Score over the second opponent's
	// below which GradeLeaderBoost counts the seats near-tied. 1 or less
	// turns that half off.
	LeaderTieRatio float64
	// LeaderRunawayRatio is the ratio from which GradeLeaderBoost counts
	// the leader running away; the boost reaches LeaderBoostMax at twice
	// it.
	LeaderRunawayRatio float64
	// LeaderBoostMax caps GradeLeaderBoost's boost for a runaway leader.
	// At LeaderBoost that half is off.
	LeaderBoostMax float64
	// TeamDuelBoost gives both players of an opposing Two-Headed Giant
	// team the duel's LeaderBoost, in leaderBoost and removalBoost, instead
	// of grading one against the other (team_duel_boost.go, #9871): they
	// share one life and one result (CR 810.1, 810.9). It needs
	// TeamCoordination and does nothing at any other table. On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-without:TeamDuelBoost`.
	TeamDuelBoost bool
	// PriceAttackDoubling prices the cast of a creature whose own attack
	// doubles the +1/+1 counters on the bot's creatures (Kalonian Hydra)
	// with half of one such attack (attack_doubling.go, #7653). Off (the
	// baseline and the arena's `heuristic-without:PriceAttackDoubling`) the
	// row is worth what any triggered row is.
	PriceAttackDoubling bool
	// PriceCrownCasts prices a permanent whose enters row makes the bot
	// the monarch (Purpose.BecomesMonarch, crown_cast.go, #8104) at
	// CrownCards cards, the crown #7225's attacks are priced by, while
	// the bot is not the monarch. Off, the arena's
	// `heuristic-without:PriceCrownCasts`, Court of Locthwain was a flat
	// +2.00 and never cast. On in DefaultConfig; off in BaselineConfig.
	PriceCrownCasts bool
	// PriceInitiativeCasts prices a permanent whose enters row makes the
	// bot take the initiative (Purpose.TakesInitiative, crown_cast.go,
	// #8332) the same way, at CrownCards cards while the bot doesn't hold
	// it. Off, the arena's `heuristic-without:PriceInitiativeCasts`,
	// Undermountain Adventurer is priced as its body. On in DefaultConfig;
	// off in BaselineConfig.
	PriceInitiativeCasts bool
	// PriceInitiativeRows prices a spell or an activated row that makes
	// the bot take the initiative (Purpose.TakesInitiative on the card or
	// the row: From the Catacombs, Explore the Underdark, Dungeoneer's
	// Pack; initiative_rows.go, #8338) at CrownCards cards while the bot
	// doesn't hold it. Off, the arena's
	// `heuristic-without:PriceInitiativeRows`, the spell is its proxy and
	// the row the flat ActivateBase. On in DefaultConfig; off in
	// BaselineConfig.
	PriceInitiativeRows bool
	// PriceInitiativeRetakes prices a take of the initiative by a bot that
	// already holds it (initiative_retake.go, #8338): no second
	// designation, but the "whenever a player takes the initiative" venture
	// into Undercity still triggers (CR 726.5), at VentureWeight of the room
	// it enters. Read where PriceInitiativeCasts and PriceInitiativeRows
	// price the take. Off, the arena's
	// `heuristic-without:PriceInitiativeRetakes`, a retake is worth
	// nothing, as before. On in DefaultConfig; off in BaselineConfig.
	PriceInitiativeRetakes bool
	// AttackDrawsCheckLibrary keeps home an attacker whose own
	// mandatory attack trigger (a declared self_attacks row's Draws)
	// draws the bot more cards than its library holds
	// (attack_deck_out.go, #7563; CR 704.5b): Ambling Stormshell from a
	// library of two. On in DefaultConfig; off in BaselineConfig.
	AttackDrawsCheckLibrary bool
	// AttackDrawsCountTeamRows adds to AttackDrawsCheckLibrary's count
	// the draws of the bot's mandatory creature_attacks rows on other
	// permanents (attack_deck_out.go, #10265): The Ur-Dragon's "whenever
	// one or more Dragons you control attack, draw that many cards", one
	// card for the attacker and one for each attacker of the row's
	// subtype already declared. On in DefaultConfig; off in
	// BaselineConfig.
	AttackDrawsCountTeamRows bool
	// AttackMillsKeepLibrary keeps home an attacker whose own mandatory
	// attack trigger (a declared self_attacks row's SelfMills) mills the
	// bot's library under the floor MillsKeepLibrary keeps, unless the
	// attack sets up a kill of the seat it attacks (attack_self_mill.go,
	// #8654): Winter, Cynical Opportunist at a library of 3. Read only
	// with MillsKeepLibrary. On in DefaultConfig; off in BaselineConfig.
	AttackMillsKeepLibrary bool
	// PriceAttackerSweeps reads an "attacking creatures" sweep
	// (Aetherize) as the creatures attacking now, which is none outside
	// combat (#3615). Off, the arena's `heuristic-noattackersweeps`, it
	// is read as the catalog declared it before: every opposing
	// creature, partially, so the bot cast Aetherize in its own main
	// phase. On in DefaultConfig; off in BaselineConfig.
	PriceAttackerSweeps bool
	// PriceNinjutsu prices a ninjutsu or commander ninjutsu row by the
	// swap it makes (ninjutsu.go, #6808): the Ninja's body, its damage
	// and hit triggers before combat damage, the returned attacker and
	// the mana saved over a cast. Off (the baseline and the arena's
	// `heuristic-noninjutsu`) it is a flat ActivateBase, as before.
	PriceNinjutsu bool
	// HoldNinjas keeps a Ninja in hand in the bot's first main phase when
	// this turn's attack can bring it in by ninjutsu for less: an
	// attacker some opponent cannot block, and the mana for the row
	// (ninja_hold.go, #6879). On in DefaultConfig; off in BaselineConfig
	// and the arena's `heuristic-castninjas`.
	HoldNinjas bool
	// NinjutsuPassBar lets a ninjutsu before combat damage clear
	// PassThreshold instead of InstantThreshold (ninjutsu.go, #6879):
	// the swap has no later window. On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-ninjutsubar`.
	NinjutsuPassBar bool
	// NinjutsuReadsDoubleStrike counts a double striker's hit twice in a
	// ninjutsu swap's price: its kill check (ninjutsuLosesKill) and its
	// damage term (ninjutsu.go, #8311). Off,
	// `heuristic-without:NinjutsuReadsDoubleStrike`, power counts once,
	// and Orochi Soul-Reaver's 5 replaced Goldspan Dragon's 8 at a seat on
	// 7. On in DefaultConfig; off in BaselineConfig.
	NinjutsuReadsDoubleStrike bool
	// CombatDoomFreesAttackers keeps PriceCombatDoom off a blocker of
	// the bot's attacker whose removal saves that attacker (a deathtouch
	// blocker it would trade with) or puts a trampler's lethal damage
	// through to its defender (combat_doom.go's combatDoomedAtNothing,
	// #6767): that pick is priced as before #7099. On in DefaultConfig;
	// off in BaselineConfig and the arena's `heuristic-doomblockers`.
	CombatDoomFreesAttackers bool
	// AttackUltimates attacks an opponent's planeswalker one or two
	// turns from its ultimate, when the attack puts the ultimate back,
	// before the race and attrition plans (attack_ultimate.go, #6897).
	// UntaxedFocus withholds the focus bonus from an attack that pays a
	// tax when the same attacker has an untaxed seat to hit. Off, the
	// arena's `heuristic-flatdefenders`, both are as before. On in
	// DefaultConfig; off in BaselineConfig.
	AttackUltimates bool

	UntaxedFocus bool
	// GrantsNeedAnAttack prices a pump or evasion grant until end of turn
	// only at the seats its creature can still attack once the grant is
	// paid for: not a creature the grant's own {T} taps, not a seat the
	// creature is barred from, not a seat whose attack tax the mana left
	// cannot pay (grant_reach.go, #7209). On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-grantsanywhere`.
	GrantsNeedAnAttack bool
	// WalkerKillBeforeAttrition sends an attacker that certainly kills an
	// opponent's planeswalker (its power is the loyalty left, and nothing
	// untapped there can block it) before an attrition plan is made
	// (attack_walker_sure.go, #7611). The plan prices only seats. Off (the
	// baseline) the plan comes first.
	WalkerKillBeforeAttrition bool
	// TramplersKillWalkers reads an attack at an opponent's planeswalker
	// by a trampler whose power, after its own attack trigger, kills it
	// past every creature that could block (attack_walker_trample.go,
	// #9180) as a certain kill, not one any block stops. Off (the
	// baseline and the arena's `heuristic-without:TramplersKillWalkers`)
	// a block keeps all the loyalty.
	TramplersKillWalkers bool
	// UltimateDelayNeedsDamage withholds AttackUltimates' premium (the
	// walker's worth again, for the ultimate an attack puts back) from an
	// attack the walker's controller has a free creature to block: the
	// block keeps the loyalty, so the ultimate is not put back
	// (attack_ultimate_block.go). The attack is still priced as any walker
	// attack is. Off (the baseline and the arena's
	// `heuristic-without:UltimateDelayNeedsDamage`) a Beast went at
	// Elspeth, Knight-Errant on 6 to 9 four turns running, chumped by her
	// Soldier each time, and Merciless Executioner into a 5/3 Beast.
	UltimateDelayNeedsDamage bool
	// RaceSpareKillsWalker lets a committed race or attrition plan, once
	// its swing is declared, send an attacker outside it that certainly
	// kills an opponent's planeswalker (sureWalkerKill), while no
	// crack-back kills the bot with nothing home (race_walker_extra.go,
	// #8017, judged67: Marauding Raptor kept home beside Ugin on 1
	// loyalty). Off (the baseline) every creature outside the swing stays
	// home unless raceFreeExtra sends it.
	RaceSpareKillsWalker bool
	// WideKeepsOpenSeats holds the swing of several attackers
	// (attack_wide.go) to AttackOpenSeats' rule: an attacker with a seat
	// where nothing can block it does not join a swing at a seat that can
	// (#7611). Off (the baseline) the swing reads only its own price.
	WideKeepsOpenSeats bool
	// WidePricesPunishers prices a swing of several attackers
	// (attack_wide.go) with the opponents' attack-count triggers its
	// size sets off (Aurelia, the Law Above), and sends a member of a
	// swing so priced past AttackPunishers' gate (#8502,
	// attack_wide_punisher.go). Off (the baseline) the swing is planned
	// without them and the gate can stop it after its first members.
	WidePricesPunishers bool
	// WideSwingTakesCrown adds to a whole swing (attack_wide.go) the
	// monarch and the initiative its connecting damage takes from the
	// defender, CrownCards cards each, as #7225's AttackForCrown prices a
	// single attacker that connects (crown_wide.go, #8267; CR 725.2, CR
	// 726.3a). Off, `heuristic-without:WideSwingTakesCrown`, a swing reads
	// only its damage, so seven 1/1 tokens stayed home against the
	// monarch's two blockers.
	WideSwingTakesCrown bool
	// AttackGangFullWorth has the defender's gang block weigh its losses
	// against all the attacker is worth, its engine and its commander tax
	// included, as the rest of the attack price does (#7611). Off (the
	// baseline) it weighs them against the attacker's body alone.
	AttackGangFullWorth bool
	// ReserveYieldsToCrackBack lets the attack reserve's last body attack
	// while the bot would live through every opponent swinging everything
	// at it before it untaps, with nothing at home and half again the
	// damage (attack_reserve.go, #7284, #3615 judged28). What the attacker
	// is worth at home is then the priced crack-back's to say, so it needs
	// AttackKeepsBlockers. At 17 life Shredder, Shadow Master stayed home
	// from 9 power on three boards. Off (the baseline) the reserve holds
	// whatever the boards show.
	ReserveYieldsToCrackBack bool
	// ExtraTurnSkipsCrackBack reads no crack-back on the bot's own turn when
	// the next turn is its own too (an extra turn: Temporal Manipulation,
	// Time Stretch): no opponent swings before it untaps, so keepValue is 0
	// and the flat reserve keeps nobody home (extra_turn_crack.go, #8283).
	// Off (the baseline) the crack-back is read as if an opponent were next.
	ExtraTurnSkipsCrackBack bool
	// PriceExtraCombatCasts prices an instant's or a sorcery's added combat
	// phases by the attacks they add, when the card declares who attacks in
	// them (Purpose.ExtraCombatAttackers): the creatures that attacked this
	// turn (Overpowering Attack, worth nothing before combat), or the
	// untapped ones given vigilance (Resurgence), with LethalBonus when they
	// kill a seat (extra_combat_cast.go, #8287). Off (the baseline) the cast
	// keeps the mana-value proxy and SpellFloor.
	PriceExtraCombatCasts bool
	// PriceExtraCombatRows prices an activated row's added combat phases
	// the same way, when the row declares who attacks in them (#8300,
	// extra_combat_cast.go's extraCombatRowValue): Aggravated Assault's
	// "untap all creatures you control" (`untapped`) is worth nothing
	// before the turn's combat and the attacks of every creature that can
	// attack after it, with LethalBonus when they kill a seat, in place of
	// the flat ActivateBase, and such a row is not a mana sink taken after
	// every cast (mana_sink.go). Off (the baseline) the row keeps
	// ActivateBase.
	PriceExtraCombatRows bool
	// PriceEachCombatUntaps prices a spell whose added combats each untap
	// the creatures that attacked this turn (`each_combat`, Full
	// Throttle's "at the beginning of each combat this turn, untap all
	// creatures that attacked this turn"; extra_combat_cast.go, #8300) by
	// the attacks of every creature that can swing in them, before combat
	// or after it, with LethalBonus when they kill a seat. Off, the
	// arena's `heuristic-without:PriceEachCombatUntaps`, the cast keeps the
	// mana-value proxy and SpellFloor. On in DefaultConfig; off in
	// BaselineConfig.
	PriceEachCombatUntaps bool
	// PriceOneTargetUntaps prices a spell whose added combat follows an
	// untap of one target creature (`one_target`, Seize the Day's "Untap
	// target creature. After this main phase, there is an additional
	// combat phase"; extra_combat_one_target.go, #8300) by the attacks of
	// the creatures still untapped plus the one the cast untaps, after
	// combat, with LethalBonus when they kill a seat. Before combat it is
	// worth nothing. Off, the arena's
	// `heuristic-without:PriceOneTargetUntaps`, the cast keeps the
	// mana-value proxy and SpellFloor. On in DefaultConfig; off in
	// BaselineConfig.
	PriceOneTargetUntaps bool
	// PriceExtraCombatPayments answers the bot's own "you may pay … for an
	// additional combat" prompt by the attacks that combat adds, when the
	// prompt's source row declares who attacks in it (#8300,
	// extra_combat_payment.go): Hellkite Charger's {5}{R}{R} is declined
	// when its untapped attackers are worth nothing in the added combat.
	// Off (BaselineConfig and `heuristic-without:PriceExtraCombatPayments`)
	// every payable one is paid, as before.
	PriceExtraCombatPayments bool
	// HasteNeedsOpenAttack prices haste for a summoning-sick creature at
	// nothing once the bot has declared an attacker: the pass that lets the
	// haste resolve ends the declaration (haste_window.go, #7150). Off (the
	// baseline) it is worth the attack until blockers are declared.
	HasteNeedsOpenAttack bool
	// PriceAttackTaxRelief adds to the removal price of an opponent's
	// fixed attack tax (Propaganda, Ghostly Prison) the attacks it stops
	// the bot's creatures making, one combat's worth
	// (attack_tax_relief.go, #6767): Ugin exiled a 2/1 Ninja over
	// Propaganda. On in DefaultConfig; off in BaselineConfig and the
	// arena's `heuristic-notaxrelief`.
	PriceAttackTaxRelief bool
	// TapStopsAttackers charges a tap-only row's own {T} (TapKeepsBlockers)
	// with the opposing attacker its pick stops left out of the
	// crack-back, and refuses a tap-only pick of the bot's own permanent
	// (tap_stops.go, #7319): Giant Killer taps Goldspan Dragon at its
	// controller's beginning of combat. Off (BaselineConfig and the
	// arena's `heuristic-tapkeepsattacker`) the tapper is charged as the
	// blocker for the attacker it taps, and an own pick keeps the flat
	// price.
	TapStopsAttackers bool
	// PriceForcedAttacks prices a row that makes the opponents' creatures
	// attack this turn if able (Purpose.ForcesOpponentsAttack, Bident of
	// Thassa, #7041, forced_attack.go): below passing on the bot's own
	// turn, after attackers are declared, with nothing to force or when
	// the forced attack could kill the bot; else each non-vigilant
	// attacker of the active opponent's priced as a tap pick, the blocker
	// it leaves tapped for the bot's turn. Off, the arena's
	// `heuristic-noforcedattacks`, the row keeps the flat ActivateBase. On
	// in DefaultConfig; off in BaselineConfig.
	PriceForcedAttacks bool
	// HoldForcedAttackMana makes such a row a hold card for HoldUpMana
	// (forced_attack_hold.go, #7164): the bot keeps its mana open through
	// its own turn when the first opponent's forced attack worth making
	// before it untaps is worth more than what the mana develops. It also
	// adds to that price what the attack does to the bot: the attackers
	// its blockers kill, less the life the unblocked ones take. Needs
	// PriceForcedAttacks. Off, the arena's `heuristic-without:HoldForcedAttackMana`, the
	// mana is spent on the bot's own turn. On in DefaultConfig; off in
	// BaselineConfig.
	HoldForcedAttackMana bool
	// PriceMassGoad prices a spell that goads every opposing creature
	// (Purpose.GoadsOpponents: Disrupt Decorum, Fast Forward, Taunt from
	// the Rampart; #7154, mass_goad.go) by the attacks it turns away:
	// each goaded creature's tap share, as a forced attack's, plus the
	// same again while its controller has another player to attack.
	// Off, the arena's `heuristic-nomassgoad`, the cast keeps the flat
	// proxy. On in DefaultConfig; off in BaselineConfig.
	PriceMassGoad bool
	// GoadBufferSeat keeps alive this turn the one of two opponents left
	// whose death would turn the other's army, goaded by the bot, at the
	// bot (goad_buffer.go, #8697): no push or margin at it, no attack that
	// brings it to lethal, and a modal trigger's damage-to-each-opponent
	// bullet that would kill it is charged LethalBonus. On in
	// DefaultConfig; off (the baseline and
	// `heuristic-without:GoadBufferSeat`) such a seat is attacked like any
	// other.
	GoadBufferSeat bool
	// GoadedReturnNeedsTwo declines a spell that returns an opponent's
	// creature to them goaded and unable to attack the bot
	// (Purpose.ReturnsGoadedToOpponent, Immortal Obligation) when only one
	// opponent is left (goaded_return.go, #7939, #3615 judged62): the
	// creature can attack nobody, so the cast hands that opponent a free
	// creature. Off (the baseline and the arena's
	// `heuristic-without:GoadedReturnNeedsTwo`) it keeps the flat +0.40.
	GoadedReturnNeedsTwo bool
	// GoadEndsNoThreat stops an opponent's legacy "goad — the goad ends"
	// delayed trigger from reading as removal aimed at the creatures it
	// lists (goad_ends.go, #7535): it ends nothing, and its payload is no
	// target (CR 115.1), yet Walking Ballista fired its last counter at a
	// player as "counters dying anyway". On in DefaultConfig; off in
	// BaselineConfig and `heuristic-without:GoadEndsNoThreat`.
	GoadEndsNoThreat bool
	// GoadItemsNoThreat stops an opponent's stack item whose whole effect
	// on its target is to goad or suspect it (Nelly Borca's "suspect
	// target creature, then goad all suspected creatures") from reading as
	// removal aimed at that target (goad_ends.go, #9789). A goad or a
	// suspicion takes nothing away, yet the dying-anyway read priced
	// Sheoldred, Whispering One at a fifth of her value, and the bot fed
	// her to Deadly Dispute in response. On in DefaultConfig; off in
	// BaselineConfig and `heuristic-without:GoadItemsNoThreat`.
	GoadItemsNoThreat bool
	// AttackTaxKeepsRemoval charges a taxed attack that is not an all-in
	// kill the held instant removal its tax leaves uncastable
	// (attack_tax_held.go, #8101).
	AttackTaxKeepsRemoval bool
	// ThreatWeightedAttacks prices an ordinary attack's damage by the
	// defender's part of the opponents' total threat (table_threat.go,
	// #3615): a point at the leader is worth up to 2 of the flat
	// DamageToOpponent, a point at a seat that threatens nobody as
	// little as a quarter (#8030), so free damage at the weakest board no longer
	// outbids pressure on the seat running away with the game. A kill
	// is not scaled. On in DefaultConfig; off in BaselineConfig and the
	// arena's `heuristic-nothreatdamage`.
	ThreatWeightedAttacks bool
	// RunawayLeaderFocus prices an ordinary attack's damage at half of
	// ThreatWeightedAttacks' price at any opponent but a runaway leader,
	// one whose Score leads every other seat's by 15 or more
	// (runaway_leader.go, #9057), so the seats behind it stop trading
	// damage among themselves. Off in DefaultConfig and BaselineConfig:
	// an owner decision. `heuristic-with:RunawayLeaderFocus` measures it.
	RunawayLeaderFocus bool
	// SpreadAttacks prices an ordinary attack's damage lower at a seat
	// the other seats have already hit hard this round (attack_spread.go,
	// #7943, owner decision 2026-12-25): each point of life the seat has
	// lost since its last turn, past the other opponents' average, takes
	// SpreadWeight off a point of damage there, down to SpreadFloor, and
	// a seat SpreadHardHit or more past that average is no open door for
	// #6609's open-seat rules. A kill, an all-in push and a lethal
	// attack are not scaled. Off in BaselineConfig and the arena's
	// `heuristic-without:SpreadAttacks`.
	SpreadAttacks bool
	// SpreadWeight is the share of a point of damage's worth each point of
	// excess life lost this round takes off (Config.SpreadAttacks).
	SpreadWeight float64
	// SpreadFloor is the least a point of damage at a seat hit hard this
	// round is worth, as a multiple of its unspread worth.
	SpreadFloor float64
	// SpreadHardHit is the excess life lost this round at which a seat no
	// longer counts as open to an attacker (Config.SpreadAttacks); 0 keeps
	// every open seat open.
	SpreadHardHit int
	// SpreadSkipsPlans has the race and attrition plans start no new
	// line at a seat Config.SpreadAttacks reads as hit hard this round
	// (attack_spread.go); a line already under way is finished. Off, the
	// race at such a seat is only weighed a turn slower.
	SpreadSkipsPlans bool
	// TeamSpread reads Config.SpreadAttacks' life lost this round per
	// team where a team shares one life (Two-Headed Giant, CR 810.4,
	// 810.9; attack_spread.go, #9588). The wire counts a point at
	// the player it was dealt to, but it comes off both opponents' one
	// total, so a point at either is worth the same and nothing is
	// spread between them. Off, the opponent dealt more of the team's
	// loss drew a discount of up to SpreadFloor and lost its open doors.
	// On in DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-without:TeamSpread`.
	TeamSpread bool
	// AttackStrikeOrder reads each blocker an attack could meet the way
	// combat damage is dealt, first strike, double strike and deathtouch
	// included (strike_order.go, #3615), where attackValue read power
	// against toughness as though both struck at once. On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-nostrikeorder`.
	AttackStrikeOrder bool
	// DamageToOpponent prices one point of damage the bot DEALS.
	DamageToOpponent float64
	// DesperateDamage replaces DamageValue once a hit would put the
	// bot at or below BlockChumpLife: this is what buys chump blocks.
	DesperateDamage float64
	// FocusBonus is the extra value of attacking the seat the
	// aggression rotation has settled on, so the bot applies
	// sustained pressure instead of poking whoever is momentarily
	// cheapest.
	FocusBonus float64
	// FocusByDamage sizes FocusBonus by the attacker's damage: the whole
	// bonus from FocusFullPower up, a share of it below
	// (attack_focus.go, #6608). On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-flatfocus`.
	FocusByDamage bool
	// FocusFullPower is the damage that earns the whole FocusBonus.
	FocusFullPower float64
	// FocusNeedsValue adds FocusBonus only to an attack whose own value
	// is positive (#2675), so pressure on the focus seat never sends a
	// creature that deals no damage, or one the defender blocks at a
	// profit, into combat. It also stops an attacker with no power from
	// counting as a blocker the defender has to spend, since nothing
	// needs to block it. Off (the zero value) adds the bonus to every
	// attack on the focus seat, and a 0/1 token attacks at +1.00.
	FocusNeedsValue bool
	// Retaliate raises the threat of an opponent that attacked the bot
	// within the last round by Weights.Retaliation when the aggression
	// rotation picks its focus, fading over the round after
	// (retaliation.go, #9938, owner decision 2026-12-30). On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-without:Retaliate`.
	Retaliate bool
	// RaceNeedsPower keeps an attacker with no combat power out of the
	// two-turn race and attrition plans (raceSwing, race_power.go,
	// #7064), as FocusNeedsValue does for the focus bonus: Birds of
	// Paradise sorted first as an evasive attacker that deals nothing.
	// An attacker the attack itself rewards (an attack trigger, exert)
	// or a swing with an attack-trigger team pump keeps it. On in
	// DefaultConfig; off in BaselineConfig.
	RaceNeedsPower bool
	// GangAwareAttacks prices an attack against every way the defender
	// can block it, not only the best single block (#2690): any group of
	// its free blockers that kills the attacker (gangJoin, #1548). A
	// commander attacker that dies also costs CommanderTax, the next
	// cast's surcharge. And tapping a creature that could attack, in the
	// bot's own first main phase, costs the attack it gives up priced by
	// attackValue, the same number the attack would be declared at,
	// rather than Weights.Power per point. Off (the zero value) checks
	// single blocks only and prices a given-up attack by power.
	GangAwareAttacks bool
	// PriceOutnumberLoss keeps the best single-block loss price for a
	// late attacker that a blocker kills without dying (#4316), even
	// when earlier declarations outnumber blockers. The exact lethal
	// push still overrides that price. Off restores the free-damage price.
	PriceOutnumberLoss bool
	// WalkerOutnumberLoss is PriceOutnumberLoss at a planeswalker: an
	// attack there is priced against its blocks, not as undefended, when
	// a blocker kills it without dying, however many attackers are
	// already declared at the seat (attack_walker_exposed.go, #10004).
	// Off, `heuristic-without:WalkerOutnumberLoss`, declared attackers
	// draw every block. On in DefaultConfig; off in BaselineConfig.
	WalkerOutnumberLoss bool
	// AttackOutnumberTrades extends PriceOutnumberLoss to a blocker that
	// kills the attacker and dies, when the trade costs the bot more than
	// the blocker costs its controller, and takes off a blocker's loss,
	// in the single-attacker and the wide-swing prices, what its own
	// death pays its controller back (deathPayback: Wurmcoil Engine's
	// Wurms) (attack_outnumber_trade.go, #7851). Off (the baseline and
	// `heuristic-without:AttackOutnumberTrades`) only a free kill exposes
	// an outnumbering attacker, and a blocker is lost at its body.
	AttackOutnumberTrades bool
	// AttackGangPastDeclared counts against an attacker's blockers only
	// the declared attackers they could block, and weighs a gang that
	// kills it even when the gang leaves a declared attacker unblocked,
	// charged that attacker's damage (attack_gang_declared.go, #8501).
	// Off, fliers declared at a ground board made Sai, Master Thopterist
	// "outnumbers their blockers", and two blockers killed it. On in
	// DefaultConfig; off in BaselineConfig.
	AttackGangPastDeclared bool
	// RaceEndsSoonest changes which swing the two-turn race and the
	// attrition horizon send among the ones that qualify (#2400). Off
	// (the zero value) sends the smallest: the shortest prefix of the
	// race's attack order that qualifies. On tries every prefix and
	// sends the one that ends the game soonest — the fewest turns to
	// the kill the model sees, then the most damage the defender
	// cannot avoid (the least of what it takes blocking to survive and
	// what gets past its free blocks), then the smallest.
	RaceEndsSoonest bool
	// RaceRefusesFreeKills turns down a two-turn race or attrition
	// swing that does not kill now and sends a new attacker into a block
	// that kills it for free (givesFreeKill, #6569): the
	// attacker deals nothing and is lost, and the ordinary attack price
	// decides instead. On in DefaultConfig; off in BaselineConfig and the
	// arena's `heuristic-racefreekills`.
	RaceRefusesFreeKills bool
	// RaceSparesFreeKills ranks the swings Config.RaceEndsSoonest
	// chooses between by the attackers each hands the defender as free
	// kills, after the turns to the kill and before the damage now
	// (swingKey, #6597): the race stops adding attackers once it
	// qualifies, rather than sending small creatures into blockers that
	// kill them and live. On in DefaultConfig; off in BaselineConfig and
	// the arena's `heuristic-racespendsfree`.
	RaceSparesFreeKills bool
	// RaceKeepsTappersHome keeps a creature with a {T} ability (a mana
	// creature, a pinger) out of a two-turn race when a blocker could kill
	// it for free and the swing without it still races as soon
	// (race_tapper_home.go, #8744: Boreal Druid 1/1 into a lone 3/3 for "9
	// now + 23 next" when 8 + 23 already raced). On in DefaultConfig; off
	// in BaselineConfig and `heuristic-without:RaceKeepsTappersHome`.
	RaceKeepsTappersHome bool
	// RaceKeepsFreebiesHome keeps an attacker the defender's free blocks
	// kill out of a two-turn race when the swing without it still races as
	// soon and gives away less than the damage it loses is worth
	// (race_freebie_home.go, #9019: Junk Winder 5/6 into an 8/8 for a race
	// that never counted its damage). On in DefaultConfig; off in
	// BaselineConfig and `heuristic-without:RaceKeepsFreebiesHome`.
	RaceKeepsFreebiesHome bool
	// PriceAttackSacrifices prices the optional sacrifice a creature's own
	// attack trigger offers (Purpose.SacrificePayoff on a self_attacks
	// row) at its best answer, and counts what a card of the bot's makes
	// as it goes to the graveyard (Fires your_card_binned) in every such
	// answer (attack_sacrifice.go, #8698: Yuma, Proud Protector's Desert
	// for a card and a 4/2). On in DefaultConfig; off in BaselineConfig
	// and `heuristic-without:PriceAttackSacrifices`.
	PriceAttackSacrifices bool
	// RaceSendsTriggerExtras lets a committed race or attrition plan, once
	// its swing is declared, also send an attacker it left home when that
	// attacker's own attack trigger makes the attack worth sending
	// (race_trigger_extra.go, #8698). On in DefaultConfig; off in
	// BaselineConfig and `heuristic-without:RaceSendsTriggerExtras`.
	RaceSendsTriggerExtras bool
	// RaceSpendsSpareReserve makes a committed race, when no crack-back
	// could kill the bot with nothing at home, prefer of the swings that
	// end the game as soon the one whose next-turn kill survives the loss
	// of any one attacker, and count two blockers for a menace attacker
	// (race_spare_reserve.go, #7413: Rendmaw and Bolg kept home beside a
	// goaded Bird at a seat on 3, crack-back 6 against 33). Off, the
	// fewest free kills and then the smaller swing decide, and one
	// blocker stops a menace attacker. On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-raceholdsreserve`.
	RaceSpendsSpareReserve bool
	// RaceDefenderTrades has the race's and the attrition search's model
	// of the defender (blockToSurvive) trade a cheaper spare blocker for
	// a commander of the bot's it kills alone, as decideBlock does
	// (race_trade.go, #7544: Tower Winder, 1/1 deathtouch, for Olivia).
	// Another attacker's trade is RaceDefenderTradesSpares's. Off, it only
	// blocks to live, chumps to survive and joins a block to kill. On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-racenotrades`.
	RaceDefenderTrades bool
	// RaceDefenderTradesSpares has that model trade a cheaper spare blocker
	// for any other attacker too, where decideBlock would
	// (race_trade_spare.go, #7544: a 2/2 token for Captivating Crew). Off,
	// only the commander is traded for. On in DefaultConfig; off in
	// BaselineConfig.
	RaceDefenderTradesSpares bool
	// AttritionPricesCommander refuses an attrition exchange that loses
	// the bot's commander to blockers worth less than it with its tax
	// (race_trade.go, #7544); commander for commander (#2474) stands.
	// Off, a commander that is cast again costs an exchange nothing. On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-attritionfreecommander`.
	AttritionPricesCommander bool
	// RaceFindsGangKill has the race's and the attrition search's model
	// of the defender (blockToSurvive) look for a gang that kills the
	// attacker worth the most, its commander tax included, before it
	// spends its blockers elsewhere (race_gang.go, #7545: Tarmogoyf and a
	// 1/1 Human on Satya). Off, blockers go first where they live, and a
	// gang only joins a block already made. On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-racegangblind`.
	RaceFindsGangKill bool
	// RaceFirstStrikeGang lets RaceFindsGangKill's gang be first strikers
	// that destroy the attacker together before it deals damage, none of
	// which lives through blocking it alone (race_first_strike_gang.go,
	// #3615 bot62: Knight of the White Orchid and Thalia, Heretic Cathar
	// on Annoyed Altisaur). Off (the baseline and the arena's
	// `heuristic-without:RaceFirstStrikeGang`) every gang has a blocker that
	// survives alone.
	RaceFirstStrikeGang bool
	// MenaceGangJoins lets the wide swing's gang that kills a menace
	// attacker with one blocker take a second one (attack_wide_gang.go,
	// race_gang.go, #8490): menace needs two blockers (CR 702.111b), and
	// the cheapest other blocker that can block it joins. The race's
	// gangs read RaceMenaceGangJoins. Off (the baseline and
	// `heuristic-without:MenaceGangJoins`) such a gang was dropped, so a
	// menace attacker that any one blocker kills was priced unblockable:
	// Satya 3/5 went at two Oblivion Sowers 5/8 as "6 through".
	MenaceGangJoins bool
	// RaceMenaceGangJoins is MenaceGangJoins for the race's and the
	// attrition search's model of the defender (gangTheBest, race_gang.go,
	// #8490's second half): a menace attacker that one blocker kills is
	// gangable by that blocker and the cheapest other one. Off (the
	// baseline and `heuristic-without:RaceMenaceGangJoins`) the race
	// priced such an attacker as one no gang could kill.
	RaceMenaceGangJoins bool
	// AttackOpenSeats sends an attacker that has a legal seat with
	// nothing able to block it only at such a seat, unless the whole
	// swing kills the other seat this turn, and points an attack a
	// requirement owes at the seat it does most against
	// (attack_open_seat.go, #6609). On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-attackblocked`.
	AttackOpenSeats bool
	// AttackKeepsBlockers charges an attacker without vigilance what it
	// is worth on defence until the bot's next untap (crack_back.go,
	// #6608): the crack-back's cost on the life curve with it tapped
	// less the cost with it home, plus CrackBackDeath where its absence
	// makes the crack-back lethal. An attacker the defender's block
	// kills is lost at its board value. On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-noblockersathome`.
	AttackKeepsBlockers bool
	// KeepCountsLifelink reads that crack-back, for an attacker with
	// lifelink, at the bot's life plus the attacker's power: its own hit
	// gains that life in this combat, before any opponent swings
	// (crack_lifelink.go, #8478). Not where the bot can't gain life, or
	// where an untapped creature that could block it stops its damage
	// first (first strike that kills it, protection from it). Archangel of
	// Thune stayed home at 13 life with no flier to block her. Needs
	// AttackKeepsBlockers. On in DefaultConfig; off in BaselineConfig and
	// the arena's `heuristic-without:KeepCountsLifelink`.
	KeepCountsLifelink bool
	// AttackKeepsCastMana charges an attack with an untapped mana
	// creature without vigilance the casts its mana pays for this turn
	// (attack_cast_mana.go, #7191): what the bot's hand casts with the
	// mana it can make now (and a land drop still to come) less what it
	// casts with the attackers' mana gone. Llanowar Elves swung for 1
	// and the Chromatic Lantern in hand lost its third mana. On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-dorksattack`.
	AttackKeepsCastMana bool
	// AttackKeepsSavers keeps home an untapped creature without
	// vigilance whose {T} activation saves a creature (protection,
	// hexproof, shroud or indestructible on a target, or a declared
	// protect or survive answer), unless an all-in swing kills a seat
	// that it no longer kills with that creature home
	// (attack_keeps_savers.go, #7538). Mother of Runes swung for 1 and
	// her protection was gone for the turn cycle. On in DefaultConfig;
	// off in BaselineConfig and the arena's `heuristic-saversattack`.
	AttackKeepsSavers bool
	// SaverHoldsIdleTap prices a saver's {T} grant (tapSaver) at
	// emptyActivation where it gains nothing now: it saves no pick from
	// the stack or from combat damage, and its protection shuts out no
	// seat's blockers before blocks (saver_idle_tap.go, #8454). Mother
	// of Runes was tapped on the bot's turn for protection a flier did not
	// need, and could not save the commander from the next seat's
	// Blasphemous Act. On in DefaultConfig; off in BaselineConfig and the
	// arena's `heuristic-without:SaverHoldsIdleTap`.
	SaverHoldsIdleTap bool
	// TapCostKeepsSavers prices at emptyActivation an activation whose
	// cost taps one of the bot's untapped savers (tapSaver) other than
	// its own source: a crew, a waterbend or a "tap an untapped creature
	// you control" (saver_tap_cost.go, #8518). Mother of Runes crewed a
	// 3/3 flier at 40 life and protected nothing for the turn cycle. Not
	// where the bot's swing kills a seat this turn, where a creature
	// attacks the bot, or where the saver dies in this combat anyway. On
	// in DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-without:TapCostKeepsSavers`.
	TapCostKeepsSavers bool
	// SaverEvasionNeedsKill lets SaverHoldsIdleTap count a saver's
	// protection grant as evasion only where the attack it joins can kill:
	// every attacker at its player connecting reaches that player's life
	// (or the pick's commander damage reaches the limit), or those at a
	// planeswalker reach its loyalty (saver_evasion_kill.go, #8610). Mother
	// of Runes was tapped on the bot's turn for 1 point of evasion at a
	// seat on 40, and could save nothing for the turn cycle. On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-without:SaverEvasionNeedsKill`.
	SaverEvasionNeedsKill bool
	// AttackReadsMenace prices an attacker with menace as unblocked where
	// fewer than two of the defender's untapped creatures could block it
	// (attack_menace.go, #7630). A 3/3 with menace stayed home from a seat
	// whose only creature was an 8/8. An attack at a planeswalker is not
	// changed.
	// On in DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-without:AttackReadsMenace`, where the best single blocker
	// is taken to stop it.
	AttackReadsMenace bool
	// AttackKeepsHomeJobs charges an attacker without vigilance for the
	// planeswalker it keeps alive, the poison it stops and the {T}
	// ability the bot would use before it untaps, when one of them is worth more
	// than the life AttackKeepsBlockers charges it (attack_home_jobs.go,
	// #7644). Needs AttackKeepsBlockers. On in DefaultConfig; off in
	// BaselineConfig and the arena's
	// `heuristic-without:AttackKeepsHomeJobs`.
	AttackKeepsHomeJobs bool
	// AttackPlaneswalkers prices an attack at an opponent's planeswalker
	// by the share of its loyalty the attacker removes, as burn at a
	// planeswalker is priced, less the controller's best block
	// (attack_walker.go, #6633). Off (the zero value) skips every
	// attack at a planeswalker. On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-nowalkerattacks`.
	AttackPlaneswalkers bool
	// AttackWalkerGangs prices attackers at one opposing planeswalker
	// together against the blockers its controller has to spare: the
	// defender blocks the hardest hitters, and the power left over that
	// reaches the loyalty kills it, so an attacker that completes such a
	// kill, or starts one other offered attackers can finish, is priced
	// at its share, and such a gang goes before an attrition plan
	// (attack_walker_gang.go, #7332: two attackers at Elspeth, Storm
	// Slayer on 3 behind one Atraxa). Needs AttackPlaneswalkers. On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-walkersolo`.
	AttackWalkerGangs bool
	// AttackOwnBattles prices an attack at a battle the bot controls,
	// which its protector defends (CR 310.9a), by the share of its
	// defense the attacker removes of what defeating it is worth: the
	// transformed face, cast for free (attack_battle.go, #9673). Off,
	// every attack at a battle is skipped, so a Siege was never defeated:
	// 61 cast and 0 attacked in judged119's 24 games. On in
	// DefaultConfig; off in BaselineConfig.
	AttackOwnBattles bool
	// AttackPricesHitTriggers adds, to an attack at a player that
	// connects (no blocker can profit from it), what the attacker's own
	// "deals combat damage to a player" triggers are worth: a row that
	// declares fires combat_damage_to_player at one firing's value, and
	// a Ninja's other triggered rows (ninjutsu.go's hitTriggers) at a
	// card each (attack_hit_triggers.go, #7351). Off (the zero value)
	// prices the attack by its damage alone, so an attack at a
	// planeswalker beat Yuriko's reveal and drain on an open seat. On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-hitblind`.
	AttackPricesHitTriggers bool
	// AttackWide sends a swing of several attackers at a seat with fewer
	// blockers when no one attacker is worth sending alone, priced by
	// what connects after the defender's best blocks, less the blocks'
	// kills and the defence the swing takes away (attack_wide.go,
	// #6640). Off (the zero value, the baseline and the arena's
	// `heuristic-nowide`) prices attackers one at a time only.
	AttackWide bool
	// AttackOpenFree sends the best attack at a seat with nothing that
	// can block it whenever its whole price, what the attacker is worth
	// at home included, is above zero, though it is under
	// PassThreshold (attack_open_free.go, #6795): free damage is not
	// passed. An attacker with a {T} ability is left out. Off (the
	// baseline and the arena's `heuristic-noopenfree`) such an attack
	// needs PassThreshold like any other.
	AttackOpenFree bool
	// AttackBounceOff prices an attack that bounces off a blocker (one
	// survives it without killing the attacker, and none kills it alone
	// or in a double block) by the attack triggers it sets off, and a
	// vigilant one with no downside (no attack cost, punisher or forced
	// sacrifice) at a small positive value; the best such attack above
	// zero is sent when no attack clears PassThreshold
	// (attack_bounce_off.go, #6795, the owner's decision of
	// 2026-12-21). Off (the baseline and the arena's
	// `heuristic-nobounceoff`) AttackFreeBlocks prices it at nothing.
	AttackBounceOff bool
	// AttackCountedTokens adds to AttackBounceOff's attack triggers the
	// creature tokens a row counts off its source as it fires
	// (Purpose.TokensCounted on a self_attacks row, #7381): Jacked
	// Rabbit's 1/1 Rabbits, one per point of its power, make its attack
	// at a seat whose blockers can't kill it worth sending. On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-attacktokensflat`.
	AttackCountedTokens bool
	// AttackForCrown prices an attack at the opponent holding the
	// monarch or the initiative that is expected to connect (no
	// blocker can take it, or the attackers outnumber the blockers) by
	// the crown its combat damage takes, CrownCards cards for each, once
	// per combat (crown_attack.go, #7225; CR 725.2, CR 726.3a). Off
	// (the baseline and the arena's `heuristic-crownblind`) a seat's
	// crown is not read.
	AttackForCrown bool
	// CrownCards is what a crown changing hands is worth, in cards
	// (Weights.Hand each): the draw (or venture) the holder loses and
	// the one the taker gains (#7225).
	CrownCards float64
	// PriceSaddleAttacks prices a saddle of the bot's own Mount in its
	// precombat main phase or beginning of combat by one firing of the
	// Mount's "saddled_attacks" rows, when the Mount's attack with that
	// payoff is worth sending, in place of ActivateBase (saddle_attack.go,
	// #6851): Autarch Mammoth's Saddle 5 for a 3/3 Elephant. Off (the
	// baseline and the arena's `heuristic-nosaddleattacks`) a saddle keeps
	// the flat activation price.
	PriceSaddleAttacks bool
	// AttackFreeBlocks prices the damage a blocker that survives the
	// block saves the defender at what the attack would have earned, so
	// an attack a blocker stops for free is worth nothing
	// (attack_blocks.go, #6609). On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-nofreeblocks`.
	AttackFreeBlocks bool
	// AttackDeathTriggers takes what the bot's death_payoff rows pay for
	// an attacker's death (cards drawn, drains, and an edict at each
	// opponent's cheapest creatures), times its death-trigger doublers,
	// off what the defender gains by killing it (attack_blocks.go,
	// #6609). On in DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-nodeathattacks`.
	AttackDeathTriggers bool
	// AttackTokenTrades prices a token the defender blocks with, and
	// loses, at TokenLossShare of its body, as BlockTradesByCard prices
	// the bot's own (attack_blocks.go, #6609). On in DefaultConfig; off
	// in BaselineConfig and the arena's `heuristic-notokentrades`.
	AttackTokenTrades bool
	// AttritionOpenSeats has the attrition plan try the seats where
	// nothing can block its attackers first, the focus first among them
	// (attack_open_seat.go, #6609). On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-attritionfocus`.
	AttritionOpenSeats bool
	// PressRunawayLeader (#6985, attack_runaway.go): with two or more
	// opponents, one whose board power is at least RunawayLeaderPower
	// and at least max(2×, +8) the next opponent's, with an attacker that
	// would survive any one of its blockers, is pressed: that attacker's
	// attack there is priced even while another seat is open, the
	// attrition plan goes nowhere else, and of two races that end as
	// soon the one at it is sent. Off (the zero value) chooses seats as
	// before.
	PressRunawayLeader bool
	// RunawayLeaderPower is the least board power a runaway leader has.
	RunawayLeaderPower int
	// RaceBestSeat weighs every seat's two-turn race and sends the one
	// that ends soonest by swingKey, the focus first on a tie, in place
	// of the first seat in focus order that races (race.go, #6609).
	// Needs RaceEndsSoonest. On in DefaultConfig; off in BaselineConfig
	// and the arena's `heuristic-racefocusfirst`.
	RaceBestSeat bool
	// BorrowedCreaturesAttack reads a creature the bot controls until end
	// of turn as neither a blocker at home nor an attacker next turn, and
	// sends it when the planner leaves it out (home_worth.go, #7640). On
	// in DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-without:BorrowedCreaturesAttack`.
	BorrowedCreaturesAttack bool
	// TurnCreaturesAttack sends a creature that is one only this turn (a
	// crewed Vehicle, Bello's animated artifacts) when the planner leaves
	// it home, at a seat where no block kills it: it blocks nothing on an
	// opponent's turn (turn_creature_attack.go, #8702). On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-without:TurnCreaturesAttack`.
	TurnCreaturesAttack bool
	// DoomedKeepsNothing charges an attacker nothing for leaving home,
	// and holds no reserve, when the last opponent's next swing kills the
	// bot through every blocker it could have (home_worth.go, #7640). On
	// in DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-without:DoomedKeepsNothing`.
	DoomedKeepsNothing bool
	// ReserveReadsGoad holds no reserve when the bot goaded every creature
	// that could otherwise attack it (home_worth.go, #7640). On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-without:ReserveReadsGoad`.
	ReserveReadsGoad bool
	// GoadSkipsGoaded prices a goad at a creature the bot has already
	// goaded at nothing: the second goad ends when the first does and
	// adds no attack (goad_regoad.go, #7253, #3615 judged25). Laurine
	// paid {2} and a sacrifice to goad Nelly Borca again. Off (the
	// baseline and the arena's `heuristic-regoad`) the pick keeps its
	// body price.
	GoadSkipsGoaded bool
	// FreeTrampleOverflow lets a trampler's overflow past a free block
	// through in the race's free answer (#2400, CR 702.19b): a
	// commander chumping a Wurm still lets the Wurm's power less the
	// commander's toughness through. Off (the zero value) holds a
	// trampler a free block stops in full.
	FreeTrampleOverflow bool
	// FreeCommanderNeedsTax counts the defender's commander as a free
	// blocker only while its controller's mana sources can pay to cast
	// it again: its mana value plus {2} for each earlier cast from the
	// command zone (#2400, CR 903.8). Off (the zero value) counts a
	// commander as free whatever the tax.
	FreeCommanderNeedsTax bool
	// AttackReserve is how many untapped creatures the bot keeps
	// home as blockers when an opponent's board threatens it, and
	// ReserveLife is the life total below which it starts doing so.
	// Above ReserveLife the bot swings freely: at 40 life the
	// crack-back is not what kills you, and a Commander bot that
	// never commits never wins.
	AttackReserve int

	ReserveLife int
	// ScaleReserveLife reads ReserveLife as a share of the table's
	// starting life under ScaleLifeToStart (start_life.go, #7192): a
	// 20-life duel keeps a body home under 13, not from its first turn.
	// On in DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-fixedreserve`.
	ScaleReserveLife bool
	// AttackTaxPenalty is what one point of CR 508.1h attack tax costs
	// an attack's value (ADR 0080, #1063) — Propaganda's {2} is worth
	// 2 × this. ADR 0221 prices a CR 509.1d block tax (Archangel of
	// Tithes) with the same weight: one mana is one mana. It is a MANA price rather than a life or card price,
	// so it is tuned against DamageToOpponent: at the default, {2}
	// cancels roughly a 6-power swing, which is the right shape for
	// "a 1/1 into Ghostly Prison is not worth the turn's mana, a Wurm
	// usually is".
	//
	// Deliberately a flat generic count rather than a colour-aware
	// price: what else the mana could have bought is the fuel pricer's
	// question, not a combat term's, and LethalBonus dwarfs this
	// anyway so a lethal swing still happens at any price the seat can
	// pay.
	AttackTaxPenalty float64
	// HoldNinjasPastBlockers widens HoldNinjas' attacker that gets
	// through (ninja_hold.go, #7352): an attacker every one of some
	// opponent's untapped creatures able to block it would die blocking,
	// without killing it, counts as well as one that opponent cannot
	// block at all. Off (the baseline and the arena's
	// `heuristic-ninjaholdopen`) only an unblockable attacker holds the
	// Ninja.
	HoldNinjasPastBlockers bool
	// LoneAttackGrants counts what attacking alone adds to one attacker
	// (lone_attack.go, #7450): each exalted permanent's +1/+1 and a
	// triggered row's "the lone attacker gains double strike" (Squall,
	// SeeD Mercenary). A creature that kills a seat alone, past its
	// blockers, is declared, and nothing joins it. Off (the baseline and
	// `heuristic-without:LoneAttackGrants`) every attacker is priced at
	// its printed power.
	LoneAttackGrants bool
	// RaceSendsFreeExtras lets a committed race or attrition plan, once
	// its swing is declared, still send an attacker that can't block or
	// has vigilance when no creature at the defending seat can block it
	// (race_free_extra.go, #3615 judged40): it is no part of the reserve
	// the crack-back check counted on. Off (the baseline and the arena's
	// `heuristic-racekeepsextras`) every creature outside the swing stays
	// home.
	RaceSendsFreeExtras bool
	// AttackCountsOwnSweep takes the creatures an attacker's own declared
	// attack trigger kills at the seat it attacks out of that seat's
	// blockers, and adds what they are worth (attack_sweep.go, #7499).
	// Off (the baseline and the arena's `heuristic-attackersweepblind`)
	// every untapped creature there may still block.
	AttackCountsOwnSweep bool
	// AttackPricesOwnPumps prices an attack with the team pump its own
	// declared attack trigger gives (attack_own_pump.go, #7638): the
	// attacker and a wide swing block and hit as pumped, an attacker
	// already declared that nothing can block deals the extra damage, and
	// a pumping attacker a race left home joins its swing when it is
	// worth sending and no block kills it. Off
	// (the baseline and the arena's `heuristic-without:AttackPricesOwnPumps`)
	// only the kill checks count it (OwnAttackPumps).
	AttackPricesOwnPumps bool
	// AttackRowConditions reads the bot's "whenever you attack a player"
	// rows (Purpose.Fires you_attack_player, once for each player
	// attacked) and the power an attacker needs to fire a row
	// (AttackerMinPower: Bitter Work's 4) into the price of an attack and
	// of the permanent's cast (attack_row_conditions.go, #7638). Off (the
	// baseline and the arena's `heuristic-without:AttackRowConditions`)
	// such a row is worth nothing.
	AttackRowConditions bool
	// AttackCountedDamage counts the damage an attacker's own attack
	// trigger deals to each opponent when its power or a count of
	// permanents sets it (DamageEachOpponentPower: Giggling
	// Skitterspike; DamageEachOpponentPerType: Dáin of the Ancient
	// Halls) in the attack's price and in the kill checks
	// (attack_counted_damage.go, #7638). Off (the baseline and the
	// arena's `heuristic-without:AttackCountedDamage`) it is worth
	// nothing.
	AttackCountedDamage bool
	// MenaceNeedsTwo charges the defender two blockers for each menace
	// attacker in the kill count (menace_two.go, #6724). It refines
	// MenaceBlocks and does nothing without it. Off (the baseline) one
	// blocker stops a menace attacker that two could block.
	MenaceNeedsTwo bool
	// RaceSturdySeat sends, of two seats' races that end as soon, the one
	// that survives the loss of the bot's biggest attacker
	// (race_sturdy.go, #6724). Off (the baseline) a race with nothing to
	// spare is sent when it deals more now.
	RaceSturdySeat bool
	// RaceBeforeUltimate sends a sturdy race at the last opponent before
	// an attack that delays its planeswalker's ultimate, when that
	// ultimate cannot be used on the turn between (race_sturdy.go,
	// #6724). Off (the baseline) the planeswalker comes first.
	RaceBeforeUltimate bool
	// RaceSurvivesSecondCrack refuses a two-turn race that is not a kill
	// this turn when another opponent outlives the defender and the
	// crack-back plus those opponents' second one, after the bot's kill
	// swing, reaches the bot's life (race_second_crack.go, #10112). Off
	// (the baseline and the arena's
	// `heuristic-without:RaceSurvivesSecondCrack`) one crack-back is the
	// whole check, and a race on 3 life to spare kills its seat and loses
	// the game to the next.
	RaceSurvivesSecondCrack bool
	// LeaveForRecursion charges a creature card picked from the graveyard
	// for the bot's hand what leaving it is worth when a permanent of the
	// bot's can return it to the battlefield (Meren, within its
	// experience) (return_aftermath.go, #6699).
	LeaveForRecursion bool
	// RaceSendsForcingExtras lets a committed race or attrition plan, once
	// its swing is declared, also send an attacker at the plan's seat when
	// the swing's damage plus that attacker's kills the seat unless it
	// blocks the attacker, and no creature there can kill it in a block
	// (race_forcing_extra.go, #7413, judged47). The bot's life must stay
	// above the plan's crack-back plus the biggest opposing creature's
	// power, the block the attacker no longer makes at home. Off (the
	// baseline and the arena's `heuristic-racekeepsforcers`) Fire-Field
	// Ogre (4/2 first strike) stayed home while Seacoast Drake raced a
	// seat on 2 whose only blocker was Ancient Hydra 5/1.
	RaceSendsForcingExtras bool
	// PriceEntryAttacks prices "what does it attack?" for a creature put
	// onto the battlefield attacking as the attack it is, blockers, kills
	// and planeswalkers included (entry_attack.go, #7552: Arthur,
	// Marigold Knight; Kira Nerys, Firebrand). Off (the baseline) an
	// option pick goes at the first defender offered, and an
	// entry_attack_target at the opponent with the least life.
	PriceEntryAttacks bool
	// StripAttackerShield adds a share of a hexproof attacker to the
	// Equipment that gives it hexproof, for a trigger's target, while the
	// bot holds an instant-speed play (attacker_shield.go, #7627). Off
	// (the baseline) every Equipment on it is priced by its mana.
	StripAttackerShield bool
	// PriceGoadRows prices an activated ability that only goads its target
	// by the blocker it taps and the attack it turns away (goad_rows.go,
	// #7627). Off (the baseline) it is priced as removal of the creature.
	PriceGoadRows bool
	// TeamGoadRows reads PriceGoadRows at a table where the bot has a
	// teammate: the teammate's creature is worth no goad, and the attack
	// turned away counts only seats off the bot's team (goad_rows_team.go,
	// #9601). Off (the baseline) it is priced as at a free-for-all table.
	TeamGoadRows bool
	// LateGoadRowsIdle prices a goad row at nothing once no combat is left
	// before the bot's next turn (goad_rows_team.go, #9601). Off (the
	// baseline) the window is not read.
	LateGoadRowsIdle bool
	// PriceChosenGoadMode prices the goad bullet of a modal activated row
	// (Ransom Note) by goadPickValue when the move chooses it, not by the
	// purpose the row declares for all its modes (goad_mode.go, #9698).
	// Off (the baseline) the chosen goad is priced as the row's answer
	// and draw.
	PriceChosenGoadMode bool
	// AttackCopyEntry adds to AttackBounceOff's attack triggers what a
	// self_attacks row's token copy deals as it enters (attack_copy_entry.go,
	// #8699): Satya, Aetherflux Genius copying a Pyrogoyf of power 5 sets
	// off both Pyrogoyfs, 10 damage at the table, whatever blocks, and the
	// flat reserve no longer keeps her home unpriced. On in DefaultConfig;
	// off (the baseline and `heuristic-without:AttackCopyEntry`) only
	// AttackCopyKill reads the copy, and only for a kill.
	AttackCopyEntry bool
	// AttackChargesCommanderRecast charges a commander attacker that dies
	// what attackerWorth charges it in the race: one CommanderTax for
	// this death and one for each cast already made (CR 903.8), not one
	// whatever its tax (combat.go commanderDeath, #8815). Off (the
	// baseline and `heuristic-without:AttackChargesCommanderRecast`) a
	// commander cast four times dies attacking for the price of one cast.
	AttackChargesCommanderRecast bool
	// AttackTrickRisk adds to what a defender gains by blocking an
	// attacker the pump it could cast on the blocker (attack_trick.go,
	// #8362 look-ahead): a blocker that falls AttackTrickPump points of
	// damage or fewer short of killing the attacker, when its controller
	// has a card in hand and open mana that makes a pump colour, is priced
	// again pumped, and AttackTrickShare of what that adds is charged. It
	// reads only public information: the hand count, the untapped mana
	// sources and the commanders' colours. Off in DefaultConfig and
	// BaselineConfig, where blockers are read at their printed stats:
	// 288 curated games against it found no difference (#9451,
	// docs/bot-measurements/9451-an-attack-weighs-the-defenders-pump.md).
	// `heuristic-with:AttackTrickRisk` seats it.
	AttackTrickRisk bool
	// AttackTrickShare is the chance AttackTrickRisk gives the pump,
	// BlockTrickShare's attacking twin.
	AttackTrickShare float64
	// AttackTrickPump is the +N/+N AttackTrickRisk pumps a blocker by.
	AttackTrickPump int
	// AttackTrickSeen, with AttackTrickRisk, reads the pump's chance from
	// the defender's hand and the combat tricks it has shown this game in
	// a graveyard (attack_trick_seen.go, #9545): each card in hand is one
	// with AttackTrickCardShare, plus AttackTrickSeenShare per trick seen
	// (to AttackTrickSeenMax), in place of the flat AttackTrickShare.
	AttackTrickSeen bool
	// AttackTrickCardShare is the chance one card in hand is a trick
	// before any is seen.
	AttackTrickCardShare float64
	// AttackTrickSeenShare is what each trick seen adds to it.
	AttackTrickSeenShare float64
	// AttackTrickSeenMax caps the tricks counted.
	AttackTrickSeenMax int
	// AttackReadsDefenderGrants prices a block as saved when the
	// defender can give its blocker protection or indestructible from an
	// untapped source after blocks (attack_defender_grant.go, #10066):
	// Mother of Runes behind Aurelia, the Law Above. The block side has
	// read the bot's own grant since #6637 (GrantCombatSaves). On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-without:AttackReadsDefenderGrants`.
	AttackReadsDefenderGrants bool
	// AttackReadsCastPumps prices a blocker whose own trigger pumps it
	// when its controller casts an instant (a you_cast row with a Pump,
	// or prowess) as pumped once, times its controller's trigger
	// doublers, when the controller has a card in hand and mana open
	// (attack_cast_pump.go, #10067): Veyran, Voice of Duality. On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-without:AttackReadsCastPumps`.
	AttackReadsCastPumps bool
	// AttackQuietTable eases keepValue's crack-back charge on a table of
	// three or more living seats once every living opponent has gone
	// AttackQuietRounds rounds without declaring an attacker: halved for
	// each round past that, above Weights.DangerLife only
	// (attack_quiet_table.go, #10432). On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-without:AttackQuietTable`.
	AttackQuietTable bool
	// AttackQuietRounds is the quiet rounds AttackQuietTable waits for.
	AttackQuietRounds int
}

// attackDefaults sets the shipped values.
func attackDefaults(c *AttackConfig) {
	c.CapEquipDryRuns = true
	// #7627: a can't-block on a creature that can't block is nothing.
	c.CantBlockNeedsBlocker = true
	c.CantBlockNeedsAttacker = true
	// #8302: Labyrinth of Skophos only at an attacker aimed at the bot.
	c.CombatRemovalAimsAtMe = true
	c.CombatRemovalSparesTheirBlocker = true
	// #8380: an attacker the bot's own Labyrinth already takes.
	c.PendingCombatRemoval = true
	// #8370: a Sawhorn Nemesis's chosen seat takes double.
	c.AttackReadsDamageDoublers = true
	// #10003: Gisela's doubling and halving in an attack's exchange.
	c.AttackReadsExchangeAmps = true
	c.PriceExert = true
	c.ExertCostWeight = 1.00
	// #6922: Aurelia's five-attacker trigger.
	c.AttackPunishers = true
	c.RemovalSeesAttackGrowth = true
	c.PriceAnimateAttacks = true
	// #7797: firebreathing on an unblocked attacker.
	c.PumpUnblockedAttackers = true
	// #6724, #6791: dead to the crack-back anyway, swing.
	c.DeadAnywayAttacks = true
	// #6724: Goreclaw's attack pump counts in the bot's own swing.
	c.OwnAttackPumps = true
	// #6724: Hellrider's pings count in the bot's own swing.
	c.AttackPings = true
	// #6610: and Tectonic Giant's 3 to each opponent as it attacks.
	c.SelfAttackDamage = true
	// #8234: Generous Plunderer's damage to the defender's artifacts.
	c.SelfAttackDefenderDamage = true
	// #6868: and in the price of a swing that does not kill.
	c.PriceAttackPings = true
	// #6767: one removal card, its best pick held, is not spent on a
	// weaker one now.
	c.KeepBestPick = true
	// #6767: an attacker's release is weighed against the best pick.
	c.BestPickInCombat = true
	// #9038: and an opener's, with the attack it opens.
	c.BestPickKeepsOpening = true
	// #9038: and a response's, at the ratio.
	c.BestPickKeepsResponse = true
	// #7608: a 1/1's attack at 40 life lets no held removal go.
	c.HoldThroughChip = true
	// #9955: and a hit worth less than the card's better held pick is too.
	c.ChipBarHeldGap = true
	// #9030: an enters trigger is no hit trigger.
	c.ChipSkipsNonHitRows = true
	// #6767: so is a blocker's.
	c.BestPickBlockers = true
	// #8935: and a blocker whose removal saves nothing needs no ratio.
	c.BestPickIdleBlocker = true
	c.BestPickTakesChipHold = true
	// #6767: and an attacker's at the bot's planeswalker.
	c.BestPickAtWalkers = true
	// #7213: the leader's boost grows with its lead.
	c.GradeLeaderBoost = true
	// player_pick_rank.go: a tie between opponents goes by threat.
	c.PlayerPickRanksOpponents = true
	c.LeaderTieRatio = 1.1
	c.LeaderRunawayRatio = 2.0
	c.LeaderBoostMax = 2.0
	// #9871: a 2HG team is one opponent.
	c.TeamDuelBoost = true
	c.PriceAttackDoubling = true
	// #8104: a cast that takes the crown.
	c.PriceCrownCasts = true
	// #8332: and the initiative's.
	c.PriceInitiativeCasts = true
	// #8338: and a spell's or an activated row's.
	c.PriceInitiativeRows = true
	// #8338: and a retake's venture into Undercity.
	c.PriceInitiativeRetakes = true
	// #7563: no attack whose own trigger decks the bot.
	c.AttackDrawsCheckLibrary = true
	c.AttackDrawsCountTeamRows = true
	// #8654: nor one whose own attack trigger mills it under the floor.
	c.AttackMillsKeepLibrary = true
	// #3615: Aetherize answers an attack, not a board.
	c.PriceAttackerSweeps = true
	c.PriceNinjutsu = true
	// #6879: a Ninja waits in hand for this turn's ninjutsu.
	c.HoldNinjas = true
	// #6879: a swap before damage has no later window.
	c.NinjutsuPassBar = true
	// #8311: a double striker's hit is twice its power.
	c.NinjutsuReadsDoubleStrike = true
	// #6767: except at a blocker whose removal frees the attacker.
	c.CombatDoomFreesAttackers = true
	// #6897: a planeswalker near its ultimate, and no focus bonus
	// for a tax.
	c.AttackUltimates = true
	c.UntaxedFocus = true
	c.GrantsNeedAnAttack = true
	// #7611: attacks that can't go wrong, at the right target.
	c.WalkerKillBeforeAttrition = true
	// #9180: a trampler kills a planeswalker past its blockers.
	c.TramplersKillWalkers = true
	// bot286: a block keeps an ultimate where it is.
	c.UltimateDelayNeedsDamage = true
	// #8017: a race's leftover attacker kills a planeswalker.
	c.RaceSpareKillsWalker = true
	c.WideKeepsOpenSeats = true
	c.WidePricesPunishers = true
	// #8267: a swing that connects takes the crown.
	c.WideSwingTakesCrown = true
	c.AttackGangFullWorth = true
	// #7284: and yields while no crack-back comes near a kill.
	c.ReserveYieldsToCrackBack = true
	// #8283: and reads none before the bot's own extra turn.
	c.ExtraTurnSkipsCrackBack = true
	// #8287: a spell's added combat is worth the attacks in it.
	c.PriceExtraCombatCasts = true
	// #8300: and an activated row's.
	c.PriceExtraCombatRows = true
	// #8300: and Full Throttle's, whose combats each untap the attackers.
	c.PriceEachCombatUntaps = true
	// #8300: and Seize the Day's, whose combat follows one untap.
	c.PriceOneTargetUntaps = true
	// #8300: and Hellkite Charger's payment.
	c.PriceExtraCombatPayments = true
	c.HasteNeedsOpenAttack = true
	// #6767: an attack tax is priced with the attacks it stops.
	c.PriceAttackTaxRelief = true
	// #7319: a tapper stops the attacker it taps.
	c.TapStopsAttackers = true
	// #7041: Bident of Thassa's forced attack.
	c.PriceForcedAttacks = true
	// #7164: and its mana kept for an opponent's turn.
	c.HoldForcedAttackMana = true
	// #7154 (mass_goad.go).
	c.PriceMassGoad = true
	// #8697: the seat that soaks the goaded army stays alive.
	c.GoadBufferSeat = true
	// judged62: Immortal Obligation heads-up is a gift.
	c.GoadedReturnNeedsTwo = true
	// #7535: "the goad ends" is no threat.
	c.GoadEndsNoThreat = true
	// #9789: nor is a goad or a suspicion.
	c.GoadItemsNoThreat = true
	// #8101: nor from an attack tax.
	c.AttackTaxKeepsRemoval = true
	// #6719: a chip attack does not spend held removal.
	c.HoldOpensAttackMin = 1.50
	// #7631: nor does one worth exactly the bar, and removal at the
	// bot's own permanent buys nothing.
	c.OpensAttackBarExact = true
	// #6767: an opened attack releases removal at sorcery speed only.
	c.OpensAttackOnEmptyStack = true
	// #6770: Aetherize is held against a lethal attack.
	c.HoldAttackBounce = true
	c.AttackBounceSweepsBoard = true
	// #8065: and a held kill is cast before its pick outgrows it.
	c.ReleaseBeforeOutgrow = true
	// #10381: and before a landfall payoff grows its controller's board.
	c.ReleaseBeforeLandfallTeam = true
	c.EquipStaysOnAttacker = true
	// #8418: an equip takes the cheapest row that does the same.
	c.EquipTakesCheaperRow = true
	// #7089: removal at an attacker is credited with the kill it stops.
	c.CreditAttackerRemoval = true
	// #10348 (owner decision): and with a blocker untapped, the big hit
	// it stops.
	c.AttackerRemovalBigHit = true
	// #10135: and removal at the amplifier that makes the combat lethal
	// is not held.
	c.AmpLethalRelease = true
	c.EvasiveAttackSave = true
	// #8147: and so does "the goad ends", which does nothing.
	c.WaitPastGoadEnds = true
	// A crew before attackers is priced by the Vehicle's attack.
	c.PriceCrewAttacks = true
	// #8240: and the attack triggers the crewed Vehicle sets off.
	c.CrewCountsAttackTriggers = true
	// #3615: damage at the leader is worth more than at the weakest.
	c.ThreatWeightedAttacks = true
	// #7943: and less at a seat the table already hit hard this round.
	c.SpreadAttacks = true
	c.SpreadWeight = 0.10
	c.SpreadFloor = 0.25
	c.SpreadHardHit = 3
	c.SpreadSkipsPlans = true
	// #9588: and per team where the team's life is one.
	c.TeamSpread = true
	// #3615: an attack meets its blockers in damage-step order.
	c.AttackStrikeOrder = true
	c.DamageToOpponent = 0.30
	c.DesperateDamage = 2.00
	c.FocusBonus = 1.00
	// #6608: sized by the damage the attack does.
	c.FocusByDamage = true
	c.Retaliate = true
	c.FocusFullPower = 4
	c.FocusNeedsValue = true
	c.RaceNeedsPower = true
	c.GangAwareAttacks = true
	c.PriceOutnumberLoss = true
	// #10004: and at a planeswalker.
	c.WalkerOutnumberLoss = true
	// #8501: fliers don't draw a ground board's blocks.
	c.AttackGangPastDeclared = true
	// #7851: and a trade the defender takes.
	c.AttackOutnumberTrades = true
	c.RaceEndsSoonest = true
	// #6569: no race swing hands the defender a free kill.
	c.RaceRefusesFreeKills = true
	// #6597: of the swings that end the game as soon, the one that
	// gives away the fewest free kills.
	c.RaceSparesFreeKills = true
	// #7413: a spare reserve goes when a race's kill rests on one
	// attacker.
	c.RaceSpendsSpareReserve = true
	// #7544: the race's defender trades with the bot's commander, and an
	// exchange counts its death.
	c.RaceDefenderTrades = true
	c.RaceDefenderTradesSpares = true
	c.AttritionPricesCommander = true
	// #7545: and gangs up on the attacker worth the most.
	c.RaceFindsGangKill = true
	// bot62: first strikers that kill it together, none alone.
	c.RaceFirstStrikeGang = true
	c.MenaceGangJoins = true
	c.RaceMenaceGangJoins = true
	// #6609: an attacker goes at a seat it connects with.
	c.AttackOpenSeats = true
	// #6608: an attacker is worth what it blocks next turn.
	c.AttackKeepsBlockers = true
	// #7191: a mana creature's attack costs the casts its mana pays for.
	c.AttackKeepsCastMana = true
	// #7538: a creature whose tap saves one stays home but for a kill.
	c.AttackKeepsSavers = true
	// #8454: a saver's tap waits for a save or real evasion.
	c.SaverHoldsIdleTap = true
	// #8518: a crew or tap cost doesn't spend a saver's tap.
	c.TapCostKeepsSavers = true
	// #8610: and her evasion grant only for a kill.
	c.SaverEvasionNeedsKill = true
	// #8478 (crack_lifelink.go).
	c.KeepCountsLifelink = true
	// #7630: one creature cannot block a menace attacker.
	c.AttackReadsMenace = true
	// #7644: a guard for a planeswalker or against poison, or a tap
	// ability the turn has a use for, is worth more than 1 damage.
	c.AttackKeepsHomeJobs = true
	// #6633: a planeswalker is a target, priced by its loyalty.
	c.AttackPlaneswalkers = true
	c.AttackPricesHitTriggers = true
	// #7332: attackers at a planeswalker past its blockers.
	c.AttackWalkerGangs = true
	c.AttackOwnBattles = true
	// #6640: a swing wider than the defender's blockers.
	c.AttackWide = true
	// #6795: free damage at a seat that cannot block is not passed.
	c.AttackOpenFree = true
	// #6795: a vigilant attack that bounces off a blocker, or one
	// whose attack triggers pay, is not passed.
	c.AttackBounceOff = true
	// #7381: the tokens an attack trigger counts off its source.
	c.AttackCountedTokens = true
	// #7225: an attack that connects on the monarch takes the crown.
	c.AttackForCrown = true
	c.CrownCards = 2
	// #6851: a saddle is worth what the saddled attack pays.
	c.PriceSaddleAttacks = true
	// #6609: a free block stops the attack, a dying attacker pays
	// its death triggers, and the attrition plan goes at an open
	// seat.
	c.AttackFreeBlocks = true
	c.AttackDeathTriggers = true
	c.AttackTokenTrades = true
	c.AttritionOpenSeats = true
	// #7640: a creature kept home that protects nothing attacks.
	c.BorrowedCreaturesAttack = true
	c.TurnCreaturesAttack = true // #8702
	c.DoomedKeepsNothing = true
	c.ReserveReadsGoad = true
	// #7253: no second goad by the bot on one creature.
	c.GoadSkipsGoaded = true
	c.RaceBestSeat = true
	// #6985: a runaway leader is attacked, not ignored.
	c.PressRunawayLeader = true
	c.RunawayLeaderPower = 10
	// #2400: trample overflow and the recast chump measured no
	// better under RaceEndsSoonest, so they stay off.
	c.FreeCommanderNeedsTax = true
	c.AttackReserve = 1
	c.ReserveLife = 25
	// #7192 (start_life.go).
	c.ScaleReserveLife = true
	// One point of tax ≈ one point of power through: at
	// DamageToOpponent 0.30 a {2} tax cancels a 2-power attacker
	// outright and leaves a 7/7 trampler comfortably worth it.
	c.AttackTaxPenalty = 0.30
	// #7352: a Ninja waits for an attacker no blocker can profit from.
	c.HoldNinjasPastBlockers = true
	// #7450: a lone attacker's exalted and double strike in the kill.
	c.LoneAttackGrants = true
	// judged40: a race still sends a free attacker that is no reserve.
	c.RaceSendsFreeExtras = true
	// #7499: Scalding Salamander's trigger kills the X/1s before they
	// block.
	c.AttackCountsOwnSweep = true
	c.AttackPricesOwnPumps = true
	// #7638: Bitter Work's card for each player a 4-power creature
	// attacks, and Giggling Skitterspike's ping.
	c.AttackRowConditions = true
	c.AttackCountedDamage = true
	// #6724: four blockers stop two menace attackers.
	c.MenaceNeedsTwo = true
	// #6724: a race with 20 to spare before one with 2.
	c.RaceSturdySeat = true
	// #6724: the last opponent dies before Tezzeret's emblem matters.
	c.RaceBeforeUltimate = true
	// #10112: a race lives through the other seats' second crack-back.
	c.RaceSurvivesSecondCrack = true
	// #6699: the second pass.
	c.LeaveForRecursion = true
	// judged47: a race sends an attacker that forces a block it survives.
	c.RaceSendsForcingExtras = true
	// #8744: a race that holds without a mana creature keeps it home.
	c.RaceKeepsTappersHome = true
	// #9019: and an attacker a free block eats.
	c.RaceKeepsFreebiesHome = true
	// #8698: Yuma's land for a card and a Plant.
	c.PriceAttackSacrifices = true
	c.RaceSendsTriggerExtras = true
	// #7552: a creature put in attacking goes where its attack is
	// worth the most.
	c.PriceEntryAttacks = true
	c.StripAttackerShield = true
	c.PriceGoadRows = true
	// #9601: at a team table, and not after the last combat before ours.
	c.TeamGoadRows = true
	c.LateGoadRowsIdle = true
	// #9698: Ransom Note's goad bullet is priced as a goad.
	c.PriceChosenGoadMode = true
	// #8699: Satya's copy of Pyrogoyf deals its power twice.
	c.AttackCopyEntry = true
	// #8815: a commander that dies attacking costs each {2} its recast adds.
	c.AttackChargesCommanderRecast = true
	// #8362 look-ahead (#9451): the pump on the blocker a defender has
	// mana for. Off: no difference in games; the share and pump size are
	// set so heuristic-with:AttackTrickRisk runs as measured.
	c.AttackTrickShare = 0.25
	c.AttackTrickPump = 2
	// #9545: the chance read from the tricks a seat has shown.
	c.AttackTrickSeen = true
	c.AttackTrickCardShare = 0.01
	c.AttackTrickSeenShare = 0.08
	c.AttackTrickSeenMax = 3
	// #10066: a defender's Mother of Runes saves its blocker.
	c.AttackReadsDefenderGrants = true
	// #10067: a Veyran that magecraft pumps blocks as one.
	c.AttackReadsCastPumps = true
	// #10432: a three-seat wall of big boards breaks.
	c.AttackQuietTable = true
	c.AttackQuietRounds = 3
}

// attackBaseline turns off what BaselineConfig leaves out.
func attackBaseline(c *AttackConfig) {
	c.AttackQuietTable = false
	c.CapEquipDryRuns = false
	c.CombatRemovalAimsAtMe = false
	c.CombatRemovalSparesTheirBlocker = false
	c.PendingCombatRemoval = false
	c.AttackReadsDamageDoublers = false
	c.AttackReadsExchangeAmps = false
	// #4977: "can't block" was removal.
	c.PriceCantBlock = false
	c.CantBlockNeedsBlocker = false
	c.CantBlockNeedsAttacker = false
	// ADR 0130 §9: exert, never taken before it.
	c.PriceExert = false
	c.ExertCostWeight = 0
	// #2675, #2690, #2676, #4316: combat priced by what combat does.
	c.FocusNeedsValue = false
	c.Retaliate = false
	c.RaceNeedsPower = false
	c.GangAwareAttacks = false
	c.PriceOutnumberLoss = false
	c.WalkerOutnumberLoss = false
	c.AttackGangPastDeclared = false
	c.AttackOutnumberTrades = false
	// #2400: the race and the attrition horizon sent the smallest swing
	// that qualifies, and counted the free answer the #2310 way.
	c.RaceEndsSoonest = false
	c.RaceRefusesFreeKills = false
	c.RaceSparesFreeKills = false
	c.RaceSpendsSpareReserve = false
	c.RaceDefenderTrades = false
	c.RaceDefenderTradesSpares = false
	c.AttritionPricesCommander = false
	c.RaceFindsGangKill = false
	c.RaceFirstStrikeGang = false
	c.MenaceGangJoins = false
	c.RaceMenaceGangJoins = false
	c.AttackOpenSeats = false
	c.AttackKeepsBlockers = false
	c.AttackKeepsCastMana = false
	c.AttackKeepsSavers = false
	c.SaverHoldsIdleTap = false
	c.TapCostKeepsSavers = false
	c.SaverEvasionNeedsKill = false
	c.KeepCountsLifelink = false
	c.AttackReadsMenace = false
	c.AttackKeepsHomeJobs = false
	c.AttackPlaneswalkers = false
	c.AttackWalkerGangs = false
	c.AttackOwnBattles = false
	c.AttackPricesHitTriggers = false
	c.AttackWide = false
	c.AttackOpenFree = false
	c.AttackBounceOff = false
	c.AttackCountedTokens = false
	c.AttackForCrown = false
	c.PriceSaddleAttacks = false
	c.AttackFreeBlocks = false
	c.AttackDeathTriggers = false
	c.AttackTokenTrades = false
	c.FocusByDamage = false
	c.AttritionOpenSeats = false
	c.PressRunawayLeader = false
	c.BorrowedCreaturesAttack = false
	c.TurnCreaturesAttack = false
	c.DoomedKeepsNothing = false
	c.ReserveReadsGoad = false
	c.GoadSkipsGoaded = false
	c.RaceBestSeat = false
	c.FreeTrampleOverflow = false
	c.FreeCommanderNeedsTax = false
	c.ScaleReserveLife = false
	c.AttackPunishers = false
	c.PriceAnimateAttacks = false
	c.RemovalSeesAttackGrowth = false
	c.PumpUnblockedAttackers = false
	c.DeadAnywayAttacks = false
	c.OwnAttackPumps = false
	c.AttackPings = false
	c.SelfAttackDamage = false
	c.SelfAttackDefenderDamage = false
	c.PriceAttackPings = false
	c.KeepBestPick = false
	c.BestPickInCombat = false
	c.BestPickKeepsOpening = false
	c.BestPickKeepsResponse = false
	c.HoldThroughChip = false
	c.ChipBarHeldGap = false
	c.ChipSkipsNonHitRows = false
	c.BestPickBlockers = false
	c.BestPickIdleBlocker = false
	c.BestPickTakesChipHold = false
	c.BestPickAtWalkers = false
	c.GradeLeaderBoost = false
	c.PlayerPickRanksOpponents = false
	c.TeamDuelBoost = false
	c.PriceAttackDoubling = false
	c.PriceCrownCasts = false
	c.PriceInitiativeCasts = false
	c.PriceInitiativeRows = false
	c.PriceInitiativeRetakes = false
	c.AttackDrawsCheckLibrary = false
	c.AttackDrawsCountTeamRows = false
	c.AttackMillsKeepLibrary = false
	c.PriceAttackerSweeps = false
	c.PriceNinjutsu = false
	c.HoldNinjas = false
	c.NinjutsuPassBar = false
	c.NinjutsuReadsDoubleStrike = false
	c.CombatDoomFreesAttackers = false
	c.AttackUltimates = false
	c.UntaxedFocus = false
	c.GrantsNeedAnAttack = false
	c.TapStopsAttackers = false
	c.WalkerKillBeforeAttrition = false
	c.TramplersKillWalkers = false
	c.UltimateDelayNeedsDamage = false
	c.RaceSpareKillsWalker = false
	c.WideKeepsOpenSeats = false
	c.WidePricesPunishers = false
	c.WideSwingTakesCrown = false
	c.AttackGangFullWorth = false
	c.ReserveYieldsToCrackBack = false
	c.ExtraTurnSkipsCrackBack = false
	c.PriceExtraCombatCasts = false
	c.PriceExtraCombatRows = false
	c.PriceEachCombatUntaps = false
	c.PriceOneTargetUntaps = false
	c.PriceExtraCombatPayments = false
	c.HasteNeedsOpenAttack = false
	c.PriceAttackTaxRelief = false
	c.PriceForcedAttacks = false
	c.HoldForcedAttackMana = false
	c.PriceMassGoad = false
	c.GoadBufferSeat = false
	c.GoadedReturnNeedsTwo = false
	c.GoadEndsNoThreat = false
	c.GoadItemsNoThreat = false
	c.AttackTaxKeepsRemoval = false
	c.HoldOpensAttackMin = 0
	c.OpensAttackBarExact = false
	c.OpensAttackOnEmptyStack = false
	c.HoldAttackBounce = false
	c.AttackBounceSweepsBoard = false
	c.ReleaseBeforeOutgrow = false
	c.ReleaseBeforeLandfallTeam = false
	c.EquipStaysOnAttacker = false
	c.EquipTakesCheaperRow = false
	c.CreditAttackerRemoval = false
	c.AttackerRemovalBigHit = false
	c.AmpLethalRelease = false
	c.EvasiveAttackSave = false
	c.WaitPastGoadEnds = false
	c.PriceCrewAttacks = false
	c.CrewCountsAttackTriggers = false
	c.ThreatWeightedAttacks = false
	c.SpreadAttacks = false
	c.SpreadSkipsPlans = false
	c.TeamSpread = false
	c.AttackStrikeOrder = false
	c.HoldNinjasPastBlockers = false
	c.LoneAttackGrants = false
	c.RaceSendsFreeExtras = false
	c.AttackCountsOwnSweep = false
	c.AttackPricesOwnPumps = false
	c.AttackRowConditions = false
	c.AttackCountedDamage = false
	c.MenaceNeedsTwo = false
	c.RaceSturdySeat = false
	c.RaceBeforeUltimate = false
	c.RaceSurvivesSecondCrack = false
	c.LeaveForRecursion = false
	c.RaceSendsForcingExtras = false
	c.RaceKeepsTappersHome = false
	c.RaceKeepsFreebiesHome = false
	c.PriceAttackSacrifices = false
	c.RaceSendsTriggerExtras = false
	c.PriceEntryAttacks = false
	c.StripAttackerShield = false
	c.PriceGoadRows = false
	c.TeamGoadRows = false
	c.LateGoadRowsIdle = false
	c.PriceChosenGoadMode = false
	c.AttackCopyEntry = false
	c.AttackChargesCommanderRecast = false
	c.AttackTrickRisk = false
	c.AttackTrickSeen = false
	c.AttackReadsDefenderGrants = false
	c.AttackReadsCastPumps = false
}
