package heuristic

// BlockConfig holds the switches and numbers for blocks and the
// attack that comes back. Config embeds it.
type BlockConfig struct {
	// FlashReleaseNeedsABlock lets an opponent's attack release a flash
	// creature HoldFlashCreatures holds only when the creature can block
	// an attacker at the bot and kill it or survive it, or when the
	// attack would kill the bot (flash_block_release.go, #7791). Off,
	// any attack at the bot released it, and a Faerie Mastermind that
	// could only chump a 4/4 flier came down a postcombat main phase
	// early and blocked nothing. On in DefaultConfig; off in
	// BaselineConfig and `heuristic-without:FlashReleaseNeedsABlock`.
	FlashReleaseNeedsABlock bool
	// FlashReleaseSkipsRefusedTrades narrows FlashReleaseNeedsABlock's
	// "kill it": a block that kills the attacker and loses the flash
	// creature releases it only when the block decision would make that
	// trade, by the life saved and the kill against the creature and
	// cardTradeCost (flash_block_release.go's flashTradeTaken, #8420).
	// Off (BaselineConfig and the arena's
	// `heuristic-without:FlashReleaseSkipsRefusedTrades`) any trade
	// releases it.
	FlashReleaseSkipsRefusedTrades bool
	// FlashReleaseReadsEntryCounters has FlashReleaseNeedsABlock read the
	// held flash creature at the size its cast enters with: its declared
	// entry counters at the move's X (flash_block_release.go's
	// heldCastBody, #8455). Off (BaselineConfig and the arena's
	// `heuristic-without:FlashReleaseReadsEntryCounters`) it reads the
	// printed size, and Wan Shi Tong at X=8 is a 1/1 that blocks nothing.
	FlashReleaseReadsEntryCounters bool
	// BlockKeepsWalkerAlive prices a block that keeps the bot's planeswalker
	// alive, where the attackers at it would otherwise kill it, at the
	// walker's board value with the loyalty it is left on (block_walker.go,
	// #7139). On in DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-walkershareonly`.
	BlockKeepsWalkerAlive bool
	// BlockKeepsWalkerAtCost prices the planeswalker a block keeps with
	// ADR 0126 §3's mana-value floor under its flat part: the larger of
	// Permanent and PermanentPerMana per point of its mana value
	// (block_walker_cost.go, #7913). Off (the baseline and the arena's
	// `heuristic-without:BlockKeepsWalkerAtCost`) every walker's flat part
	// is Permanent, and the bot let Ugin, the Spirit Dragon on 6 (6.60)
	// die rather than chump with an animated Forest (6.45).
	BlockKeepsWalkerAtCost bool
	// BlockPricesDeathTokens takes the creature tokens an attacker's own dies
	// trigger makes off what a block gains by killing it (Wurmcoil Engine's
	// two 3/3 Wurms) (block_kill_tokens.go, #7140). On in DefaultConfig; off
	// in BaselineConfig and the arena's `heuristic-deathtokensfree`.
	BlockPricesDeathTokens bool
	// BlockReadsClampDeaths counts the cards a clamped blocker's death draws
	// (Skullclamp), and the life opposing draw punishers take for them out of
	// what the combat leaves (block_clamp_deaths.go, #7140). On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-clampdeathblind`.
	BlockReadsClampDeaths bool
	// BlockBeforeOwnSweep discounts, in a block, the creatures a sweeper in
	// the bot's hand takes on its next turn, both the blocker it spends and
	// the attacker it kills (block_own_sweep.go, #7140). On in DefaultConfig;
	// off in BaselineConfig and the arena's `heuristic-blocksweepblind`.
	BlockBeforeOwnSweep bool
	// BlockSweepPaysDeaths discounts what a blocker's death pays the bot by
	// the same share when that sweeper kills it anyway
	// (block_sweep_deaths.go, #7639). On in DefaultConfig; off in
	// BaselineConfig.
	BlockSweepPaysDeaths bool
	// BlockReadsDeathDrains calls a combat desperate when one death on the
	// board of the opponent with the biggest death drain would take what it
	// leaves to BlockChumpLife (block_death_drains.go, #7639). On in
	// DefaultConfig; off in BaselineConfig.
	BlockReadsDeathDrains bool
	// BlockDeadEitherWay lets a creature card chump, not only a token, when
	// the attacking player's next swing kills the bot whether it chumps now or
	// not (block_next_attack.go, #6791). On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-lostkeepscards`.
	BlockDeadEitherWay bool
	// BlockDeathTriggers counts, before a block calls a combat survivable,
	// the life the combat's own deaths cost the bot through the opposing
	// seats' declared death triggers: drains, life gained into life-gain
	// drains, and counters a first-strike death puts on attackers still to
	// hit (block_death_triggers.go, #6791). On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-deathtriggerblind`.
	BlockDeathTriggers bool
	// BlockChumpNow lets a creature card chump, with one opponent left, when
	// it would have to chump that opponent's next swing anyway and saves more
	// life now (block_next_attack.go, #6791). On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-chumpnextturn`.
	BlockChumpNow bool
	// BlockChumpBeforeUntap is BlockChumpNow with two or more opponents left:
	// the next swing is the swings of the seats that take a turn before the
	// bot untaps, each at its #8135 chance of attacking the bot
	// (block_chump_before_untap.go, #8175). On in DefaultConfig; off in
	// BaselineConfig.
	BlockChumpBeforeUntap bool
	// BlockChumpWaitsForSwing keeps a desperate chump home when spending
	// the blocker leaves the bot dead to a seat that swings before it
	// untaps and keeping it home doesn't (block_chump_waits.go, #10052).
	// On in DefaultConfig; off in BaselineConfig and
	// `heuristic-without:BlockChumpWaitsForSwing`.
	BlockChumpWaitsForSwing bool
	// BlockEvasiveSwing reads the next swing's evasion before a creature card
	// is kept home from a chump: a body that can't block a flier does not stop
	// one (block_evasive_swing.go, #6791). On in DefaultConfig; off in
	// BaselineConfig.
	BlockEvasiveSwing bool
	// BlockSpareToken lets a spare creature token chump an attacker whose hit
	// kills the bot in three, by life or by commander damage
	// (block_spare_token.go, #6791). On in DefaultConfig; off in
	// BaselineConfig.
	BlockSpareToken bool
	// BlockerShieldsOthers keeps a blocker off dyingAnyway's "losing its
	// combat" read when, with it gone, the attacker's damage kills more of
	// the blockers beside it (blocker_frees_damage.go, #8114). Off, the
	// arena's `heuristic-without:BlockerShieldsOthers`, Whisperwood
	// Elemental was sacrificed out of Yuma's block at +0.20 and three
	// more blockers died. On in DefaultConfig; off in BaselineConfig.
	BlockerShieldsOthers bool
	// PurposedRowsKeepBlocker charges a priced row of a creature's own
	// whose cost does not tap it no flat blocker in the bot's own main
	// phase (#7008, moves.go): the creature stays untapped, so it
	// blocks as before. Outside a sorcery-speed window the charge stays
	// beside the instant bar (a judged hold, Lion Sash in an opponent's
	// main phase, crossed it by 0.02 without the charge). Ant Queen's
	// token row priced 0.50 less the flat 0.30 and sat under the pass
	// bar in every window of 228 precon games. A row with no priced
	// purpose keeps the flat charge (ADR 0126 owner decision 6). On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-rowblocker`.
	PurposedRowsKeepBlocker bool
	// LifelinkBlocks counts, in every check that asks whether a swing
	// kills a seat, the life that seat's untapped lifelink creatures
	// gain by blocking (lifelink_blocks.go, #6727). On in DefaultConfig;
	// off in BaselineConfig and the arena's `heuristic-nolifelinkblocks`.
	LifelinkBlocks bool
	// BlockLifelinkGain credits a block by one of the bot's lifelink
	// creatures with the life that creature gains from the damage it
	// deals the attacker (block_lifelink_gain.go, #9600). On in
	// DefaultConfig; off in BaselineConfig.
	BlockLifelinkGain bool
	// SacrificeGainBlocks counts, in the same checks, the life that seat
	// gains by sacrificing its creatures to a free outlet it controls
	// through its own life-gain death payoffs and doublers
	// (sacrifice_gain_blocks.go, #8233). On in DefaultConfig; off in
	// BaselineConfig and `heuristic-without:SacrificeGainBlocks`.
	SacrificeGainBlocks bool
	// MenaceBlocks makes the combat block model (matchBlocks) read
	// menace: an attacker with menace that fewer than two of the
	// defender's blockers could block goes through (CR 702.111b). Before,
	// one blocker was counted as stopping it, so a menace attacker at a
	// seat with one blocker was not a kill (judged-2f7be6bc-1300-s2,
	// #6610). Two blockers on one menace attacker are still not charged,
	// so the model keeps erring toward "not lethal". On in DefaultConfig;
	// off in BaselineConfig and the arena's `heuristic-nomenaceblocks`.
	MenaceBlocks bool
	// ExtraBodiesBlock prices the creatures a creature cast brings with it
	// (an offspring copy, tokens with a declared body) as blockers at
	// Weights.DangerLife or less (extra_blockers.go, #7653). Off (the
	// baseline and the arena's `heuristic-without:ExtraBodiesBlock`) they
	// are worth their bodies at any life.
	ExtraBodiesBlock bool
	// BlockKillsYield adds to the attacker a block kills what its
	// declared firing rows would yield its controller (opposing_yield.go,
	// read as a removal target reads it), so a trade with an engine is
	// worth more than its body (#7141: Eternal Witness trading with Esper
	// Sentinel, judged24). Off (the baseline and
	// `heuristic-blockkillbody`) the kill is the attacker's board value.
	BlockKillsYield bool
	// BlockPricesManaCreatures adds to a blocker the bot loses the mana
	// it makes each turn, priced as KillPricesManaCreatures prices an
	// opposing mana creature's kill (block_mana_creature.go, #7732: Gyre
	// Engineer chumping a 5/9 at 40 life). Off (the baseline and
	// `heuristic-without:BlockPricesManaCreatures`) a mana creature in a
	// block is its body and rows alone.
	BlockPricesManaCreatures bool
	// BlockDeathSurplus lets a creature token's death in a block pay
	// what the bot's death payoffs return beyond the token's own worth
	// (block_death_surplus.go, #7723: a Vampire token chumping under the
	// bot's Butcher of Malakir). Off (the baseline and
	// `heuristic-without:BlockDeathSurplus`) a payoff can only make the
	// death free.
	BlockDeathSurplus bool
	// BlockLordShrink lets a block's losses kill an anthem lord among the
	// blockers first, then the blockers its death shrinks into lethal:
	// each one's lethal damage less the toughness that lord gives it
	// (block_lord_shrink.go, #8167). Off, the arena's
	// `heuristic-without:BlockLordShrink`, Master of the Pearl Trident and
	// a 4/5 Svyelun in front of a 6/6 read as losing one of them. On in
	// DefaultConfig; off in BaselineConfig.
	BlockLordShrink bool
	// BlockLossPaysBack prices a blocker the bot loses less what its own
	// death gives back: the permanent it returns as (Enduring Curiosity),
	// or a clause that works from the graveyard (Brawn). Tokens are
	// BlockOwnDeathTokens. #7141, block_dies_rows.go. Off in
	// BaselineConfig.
	BlockLossPaysBack bool
	// BlockKillPaysBack prices an attacker a block kills less both the
	// cards and the tokens its dies row declares (Clavileño's), and
	// charges the life its own death drain takes (Flaming Tyrannosaurus).
	// #7141, block_dies_rows.go. Off (the baseline) a row that does both
	// pays for one and the drain is not read.
	BlockKillPaysBack bool
	// BlockSurvivorOverChump drops a chump when this combat does not kill
	// the bot and the same creatures can stop another attacker and live,
	// unless only the chump keeps the bot alive through an opponent's
	// next swing. #7141, block_survivor.go. Off (the baseline) the extra
	// damage a chump stops is priced above the creature.
	BlockSurvivorOverChump bool
	// BlockReadsFlanking reads each blocker of a flanking attacker at the
	// -1/-1 flanking gives it: what it kills, whether it lives, and that
	// a 1/1 dies before damage (block_flanking.go, #7141). On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-without:BlockReadsFlanking`.
	BlockReadsFlanking bool
	// ReserveCountsBlockers counts the bot's untapped creatures that can
	// block toward the attack reserve (AttackReserve below ReserveLife,
	// attack_reserve.go, #3615 judged28), not only the creatures offered
	// an attack: a summoning-sick creature cannot attack but blocks the
	// crack-back. At 13 life with Kamber and Laurine summoning sick,
	// Olivia, Opulent Outlaw was the reserve and never attacked into a
	// table with no untapped flyer. Off (the baseline and the arena's
	// `heuristic-reservebyattackers`) only the creatures offered an attack
	// count.
	ReserveCountsBlockers bool
	// ShieldsMakeBlockers reads a spell whose declared answers are
	// `prevent` with `makes_blocker` (Arachnogenesis, Druid's
	// Deliverance, Inkshield, Galadhrim Ambush) as a shield, so it is
	// held up and priced by what it saves like a plain Fog
	// (shield_save.go, #6770). Off (the baseline and the arena's
	// `heuristic-noblockershields`) the blocker answer kept it out of
	// the shields, and Temple Bell tapped the Arachnogenesis mana at 2
	// life facing a lethal board.
	ShieldsMakeBlockers bool
	// HorizonKeepsPlayableExile counts a landfall row's cards declared
	// mills_playable (Valakut Exploration's exile, which the bot may play
	// and which is damage to each opponent if it does not) as cards kept
	// under DrawsKeepHorizon, as a card drawn into room in hand is, not
	// as cards lost (library_horizon.go, #7367: jund-landfall passed
	// with seven lands in hand on 9 and 18 cards). On in DefaultConfig;
	// off in BaselineConfig and the arena's `heuristic-exileplaysflat`.
	HorizonKeepsPlayableExile bool
	// BlockLifeCurve prices a desperate block's saved damage at no less
	// than its worth on the life curve at the total the combat leaves
	// (desperateSaved, #6570), so a chump keeps the most life it can
	// rather than the cheapest point. On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-noblockcurve`.
	BlockLifeCurve bool
	// CrackBackDeath is what a lethal crack-back costs over its life.
	CrackBackDeath float64
	// CrackBackAttackPumps reads each opponent's attack-trigger team
	// pumps (a triggered row that fires as its source attacks and
	// declares a TeamPump: Goreclaw, Terror of Qal Sisma) into the
	// crack-back AttackKeepsBlockers prices (crack_back.go, #6608). On
	// in DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-noattackpumps`.
	CrackBackAttackPumps bool
	// CrackBackTrample lets a blocker the bot keeps home soak up what it
	// absorbs of a trampler in that crack-back, in place of counting the
	// trampler through in full unless one blocker holds all of it
	// (crackThrough, #6608). On in DefaultConfig; off in BaselineConfig
	// and the arena's `heuristic-crackbacktrample`.
	CrackBackTrample bool
	// CrackKillsGangTramplers reads whether one opponent's crack-back
	// kills the bot (crackBackSwings' killers) through crackThrough's
	// trample slots too, so blockers that absorb a trampler together
	// stop it, in place of crackUnblocked's one-blocker-holds-it-all
	// (crack_kills_trample.go, #8419). On in DefaultConfig; off in
	// BaselineConfig.
	CrackKillsGangTramplers bool
	// CrackKillsMenacePairs reads whether one opponent's crack-back
	// kills the bot with two blockers at home able to stop a menace
	// attacker together (CR 702.111b), in place of counting every menace
	// attacker as unblockable (crack_kills_menace.go, #8707). On in
	// DefaultConfig; off in BaselineConfig.
	CrackKillsMenacePairs bool
	// CrackBackTapRows takes from the crack-back's blockers at home the
	// creatures an opponent's activated "tap target creature" rows can
	// tap before blocks, paid with its mana and its sacrifice fodder,
	// the tokens it remakes on its turn included (crack_back_tappers.go,
	// #8716). On in DefaultConfig; off in BaselineConfig.
	CrackBackTapRows bool
	// CrackBackFocus weighs each opponent in that crack-back by the
	// chance it swings at the bot, raised when the bot is the lowest
	// living seat and when the bot is attacking that opponent this
	// combat, in place of 1/len(opps) (crack_focus.go, #8135). On in
	// DefaultConfig; off in BaselineConfig.
	CrackBackFocus bool
	// CrackBackSeatSpread reads that crack-back seat by seat as well:
	// each set of at most two opponents swinging at the bot, priced on
	// the life curve at the chance that set swings, a blocker meeting the
	// next seat only if it survives its block. keepValue charges the
	// larger of this and the pooled read (crack_seat_spread.go, #10306).
	// Needs CrackBackFocus. On in DefaultConfig; off in BaselineConfig
	// and as `heuristic-without:CrackBackSeatSpread`.
	CrackBackSeatSpread bool
	// CrackSkipsSureKillers leaves out of that crack-back's expected
	// damage the attackers of an opponent whose swing alone kills the bot
	// whatever stays home: the death chance already prices them
	// (crack_sure_killer.go, #9937). Needs CrackBackFocus. On in
	// DefaultConfig; off in BaselineConfig and as
	// `heuristic-without:CrackSkipsSureKillers`.
	CrackSkipsSureKillers bool
	// CrackBackReadsGoad reads goad into that crack-back (goad_crack.go,
	// #7170): a creature of the bot's that owes an attack this combat
	// (MustAttack) is not a blocker at home, and an opponent's creature
	// the bot goaded, whose controller has another player to attack, does
	// not attack the bot. On in DefaultConfig; off in BaselineConfig and
	// the arena's `heuristic-blindgoad`.
	CrackBackReadsGoad bool
	// HomeSkipsLeaving reads a waiting delayed trigger into the same
	// crack-back (leaving_home.go, #9988): a creature of the bot's that
	// the trigger removes this turn (unearth's exile, a sacrifice at the
	// end step) is not a blocker at home, so the reserve and keepValue
	// don't hold it back. Off, the arena's
	// `heuristic-without:HomeSkipsLeaving`, an unearthed Molten Gatekeeper
	// stayed home at 3 life (seed 2424000, round 8). On in DefaultConfig;
	// off in BaselineConfig.
	HomeSkipsLeaving bool
	// CrackBackTeamGrowth reads each opponent's attackers in the
	// crack-back as big as its own activated team rows (TeamCounters,
	// TeamPump) can make them on its next turn, with the mana and the
	// sacrifices it can pay (crack_back_growth.go, #7546): Olivia, Opulent
	// Outlaw's Treasure counters, Purphoros's {2}{R}. On in DefaultConfig;
	// off in BaselineConfig.
	CrackBackTeamGrowth bool
	// CrackBackOwnTurn reads what an opponent animates only on its own
	// turn and the counted damage of an attack trigger into the
	// crack-back (crack_own_turn.go, #10156). On in DefaultConfig; off in
	// BaselineConfig.
	CrackBackOwnTurn bool
	// CrackBackEquips reads each opponent's attackers in the crack-back
	// with the Equipment it leaves unattached, or on a creature that is
	// not attacking, equipped onto its best attacker as its mana pays
	// on its next turn (crack_back_equips.go, #9811, the #8362 look-ahead
	// series): a Loxodon Warhammer lying beside Aurelia. On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-without:CrackBackEquips`.
	CrackBackEquips bool
	// CrackBackCombatCounters reads those attackers with the +1/+1
	// counters their controller's own beginning-of-combat rows (Fires
	// your_combat) put on them first, through the counter doublers beside
	// them (crack_back_combat.go, #7692): Ouroboroid, Hakbal of the
	// Surging Soul. On in DefaultConfig; off in BaselineConfig.
	CrackBackCombatCounters bool
	// BlockTradesByCard prices a block by what its cards are worth
	// (block_value.go, #6611): the attacker it kills at the larger of
	// its body and its board value, a nontoken blocker lost the same
	// way, a token blocker at TokenLossShare of its body, and a blocker
	// whose death triggers a drawn card less. On in DefaultConfig; off
	// in BaselineConfig and the arena's `heuristic-blockbodies`.
	BlockTradesByCard bool
	// TokenLossShare is the share of its body a creature token costs
	// when it dies in a block under BlockTradesByCard.
	TokenLossShare float64
	// RecastChumpForNext counts a commander that dies blocking under
	// the race's blockToSurvive answer as back to block next turn and
	// out of the crack-back unless it has haste, as the free answer
	// already does (#2400, CR 903.9a). Off (the zero value) counts it
	// dead for both.
	RecastChumpForNext bool
	// HorizonRecastsCommander lets the attrition horizon trade my
	// commander (#2474, CR 903.9a, 903.8) when it finds no line
	// without: a second pass, with a budget of its own, in which one
	// of mine that dies in an exchange is not counted lost while my
	// mana sources pay its tax, and is back on the next board,
	// summoning sick. The line may then spend a turn waiting for it,
	// when the crack-back on that turn is less than my life. Off (the
	// zero value) has no second pass, so it counts dead for good.
	HorizonRecastsCommander bool
	// HorizonRecastsSameTurn has the attrition horizon cast that
	// commander again in the same turn's second main phase (#3080),
	// when the mana sources of mine still untapped at the attack pay
	// its tax (every source of mine, on a later turn the line plays
	// forward). It is then ready to attack on my next turn, as in a
	// real game, and the line does not wait a turn for it. Off (the
	// zero value) has it back summoning sick on the next board.
	HorizonRecastsSameTurn bool
	// HorizonPlaysFreeAnswer is which answer the attrition horizon
	// plays forward where blockToSurvive's model only guessed at the
	// defender's blocks (#2474): the free answer, when the defender
	// survives it. Off (the zero value) plays the guess, which counts
	// every attacker of mine dead and nothing of theirs, so no such
	// exchange is ever acceptable.
	HorizonPlaysFreeAnswer bool
	// BlockSetSurvives checks the defender's blocks as a whole set
	// against lethal damage (#3066, blockset.go): life, poison and 21
	// from one commander. When finishing the declaration now would
	// kill the bot, a block is chosen only among those after which some
	// way of spending its free creatures survives, by the usual score,
	// whenever one exists. Off (the zero value) scores each block on
	// its own, so a set of good blocks can let lethal damage through.
	BlockSetSurvives bool
	// BlockPairKills prices a one-creature block that does not kill the
	// attacker as the first half of the best double block that does
	// (block_pair.go, #6701). On in DefaultConfig; off in BaselineConfig
	// and the arena's `heuristic-nopairblocks`.
	BlockPairKills bool
	// BlockGangPairKills extends BlockPairKills to an attacker something
	// already blocks: a one-creature addition that does not complete the
	// kill is priced as the first of two offered additions that do, less
	// what the two add to the block's losses (block_pair.go, #7729:
	// Vizier of the Anointed and Blistercoil Weird beside Yargle on a
	// 6/6). On in DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-without:BlockGangPairKills`.
	BlockGangPairKills bool
	// BlockPairTradeCosts charges the first half of a double block the
	// card trade (BlockTradeCosts) its partner's block will be charged
	// when it completes the pair, when the first half dies blocking alone
	// (block_pair_costs.go, #8435). Without it a pair is begun at a price
	// its partner then refuses, and the first blocker is left chumping:
	// Adeline's Human Warrior token in front of Fertilid at 34 life. On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-without:BlockPairTradeCosts`.
	BlockPairTradeCosts bool
	// BlockPairDeathCosts nets the first half of a double block of the
	// opposing death triggers (BlockDeathTriggers) its two deaths set off,
	// as the partner's own block is netted when it completes the pair
	// (block_pair_costs.go, #8435): Erebor Flamesmith began a pair on Syr
	// Konrad at 12 life beside Falkenrath Noble, priced at +9.85 with
	// neither death's two points of drain, and its partners refused. On
	// in DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-without:BlockPairDeathCosts`.
	BlockPairDeathCosts bool
	// TapSpendsDyingCreatures charges no lost block for tapping a
	// creature of the bot's that dies to this combat's damage
	// (tap_dying_blocker.go, #8485): Mother of Runes blocked "saved by a
	// grant", and her own save was then charged −107 as "taps blockers
	// it needs at home", so she died. On in DefaultConfig; off in
	// BaselineConfig and the arena's
	// `heuristic-without:TapSpendsDyingCreatures`.
	TapSpendsDyingCreatures bool
	// CounterDamageDoublers reads a DamageBonus whose sources are
	// creatures with a +1/+1 counter (PlusOneCounterSources, Uncivil
	// Unrest): such an attacker's damage is changed in the attack's
	// lethal count and in what it deals the bot's blockers and the bot
	// (damage_bonus.go, block_own_amps.go, #7729). Off, every reader
	// skips such a bonus, as no reader sees its source. On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-without:CounterDamageDoublers`.
	CounterDamageDoublers bool
	// OwnTurnLifeDoublers reads a DamageBonus on the life opponents lose
	// during its controller's turn (OpponentsLifeOnOwnTurn, Bloodletter
	// of Aclazotz, #7841): in that player's turn its attackers' damage to
	// a player, their pings and the kill search's burn count it, and
	// damage to a permanent never does (life_amps.go). Off, every reader
	// skips such a bonus, as before it was declared. On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-without:OwnTurnLifeDoublers`.
	OwnTurnLifeDoublers bool
	// BlockDeathPunish charges a block that kills the attacker for the
	// attacking player's death triggers: its edicts (Grave Pact) and
	// drains, doubled by Teysa Karlov (block_punish.go, #6701). On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-noblockpunish`.
	BlockDeathPunish bool
	// BlockDeathGrowth charges a block for the +1/+1 counters its
	// deaths put on an opposing team through a declared death_payoff
	// row (Cordial Vampire; block_growth.go, #6899). On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-noblockgrowth`.
	BlockDeathGrowth bool
	// BlockLifeGainDrains counts, before a block calls a combat
	// survivable, the life the attacking seats' declared "whenever you
	// gain life, each opponent loses N" rows (Marauding Blight-Priest)
	// take from the bot as their lifelink attackers deal damage
	// (block_drains.go, #6791). On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-noblockdrains`.
	BlockLifeGainDrains bool
	// BlockTargetDrains adds, to BlockLifeGainDrains' count, the
	// attacking seat's "target opponent loses that much life" rows
	// (Vito, Sanguine Bond) when the bot is that seat's only live
	// opponent or the drain would kill it (block_drains.go, #6791). On
	// in DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-noblocktargetdrains`.
	BlockTargetDrains bool
	// BlockTradeCosts prices what a block costs beyond the bodies at a
	// total that does not need it (block_trade.go, #6797): a token
	// attacker killed at TokenLossShare, an attacker's own dies row, a
	// creature card traded above BlockCardTradeLife, and a blocker a
	// pump would kill. On in DefaultConfig; off in BaselineConfig and
	// the arena's `heuristic-noblockcosts`.
	BlockTradeCosts bool
	// BlockCardTradeLife is the life total above which a creature card
	// lost in a block costs BlockCardTradeCost more under
	// BlockTradeCosts.
	BlockCardTradeLife int
	// BlockCardTradeCost is that extra cost, per card.
	BlockCardTradeCost float64
	// BlockTrickShare is the share of a blocker's value a block risks
	// when the blocker lives by one point of toughness or less against
	// an attacking player with mana open and a card in hand.
	BlockTrickShare float64
	// BlockTrickSeen reads BlockTrickShare's chance from the attacker's
	// hand and the combat tricks its controller has shown this game, as
	// AttackTrickSeen does for the attacking side (block_trick_seen.go,
	// #9626): 1 − (1 − q)^hand with q = AttackTrickCardShare +
	// AttackTrickSeenShare·min(seen, AttackTrickSeenMax), and none
	// unless the attacker's controller has an open source of a pump
	// colour its deck can hold. A prowess attacker keeps the flat
	// share: any spell grows it.
	BlockTrickSeen bool
	// BlockDeathCredits takes off a blocker's loss what the bot's own
	// death payoffs pay for its death, and doubles its own dies row by
	// Teysa (block_credits.go, #6796). On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-noblockcredits`.
	BlockDeathCredits bool
	// BlockCommanderDamage prices the damage a block saves from an
	// attacking commander on its commander-damage track too
	// (block_credits.go, #6796). On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-noblockcredits`.
	BlockCommanderDamage bool
	// CommanderChumpWaits gives no commander-damage price to a chump by
	// the bot's own commander of an opposing commander without trample
	// whose hit doesn't finish the commander-damage track this combat: the
	// same chump next turn stops the same hit, so only the life it saves
	// counts
	// (block_cmdr_chump.go, #8542, judged96). On in DefaultConfig; off in
	// BaselineConfig and the arena's
	// `heuristic-without:CommanderChumpWaits`.
	CommanderChumpWaits bool
	// CrackBackCommanderDamage counts an opposing commander whose next
	// unblocked hit takes the bot's commander damage from it to the
	// lethal setting as a lethal crack-back: in crackBackThreat (the
	// needed-at-home price), the two-turn race and the attrition
	// exchanges (cmdr_crack.go, #7055). On in DefaultConfig; off in
	// BaselineConfig.
	CrackBackCommanderDamage bool
	// CrackBackCommanderTrack weighs an opposing commander's hit short
	// of lethal commander damage by its share of what is left of the
	// commander-damage track, scaled to the bot's life, when that is more
	// than its damage and at most half the bot's life is left of the
	// track (cmdr_track_crack.go, #10015), as the crack-back
	// already weighs a poison counter. On in DefaultConfig; off in
	// BaselineConfig and the arena's
	// `heuristic-without:CrackBackCommanderTrack`.
	CrackBackCommanderTrack bool
	// CrackBackLifeDoublers reads an opponent's crack-back swing at the
	// life it costs the bot on that opponent's turn: its own-turn life
	// doublers (Bloodletter of Aclazotz) and, for its lifelink attackers,
	// its "whenever you gain life, target opponent loses that much life"
	// rows (Vito, Sanguine Bond), in crackSwingOf, the crack-back's
	// weights and the race's raceCrack (crack_life_doublers.go, #10114).
	// On in DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-without:CrackBackLifeDoublers`.
	CrackBackLifeDoublers bool
	// CrackBackRelief credits, in the bot's own main phase, an answer
	// on offer (a sorcery-speed cast or an activation whose picks kill or exile an
	// opposing creature) with the drop in the crack-back's cost when the
	// crack-back at everything the bot keeps home kills it and, without
	// that creature, has fewer killers (crack_relief.go, #10143). Off,
	// `heuristic-without:CrackBackRelief`, the answer keeps its own
	// price. On in DefaultConfig; off in BaselineConfig.
	CrackBackRelief bool
	// CrackBackDoubleStrike reads an opposing double striker's unblocked
	// hit as twice its power (CR 702.4b): in the crack-back's life and
	// poison tally and its weights, in cmdrKills (the commander-damage
	// track, CR 903.10a) and in the removal side's commander reads,
	// commanderLethalNext and commanderClock (crack_double_strike.go).
	// On in DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-without:CrackBackDoubleStrike`, where it counts once.
	CrackBackDoubleStrike bool
	// CommanderDamageAmps applies damage amplifiers to the commander-damage
	// track (CR 903.10a): an opposing commander's next hit at the bot, in
	// cmdrKills, commanderLethalNext and commanderClock, carries its
	// controller's amplifiers and a third seat's AnySource ones (Angrath's
	// Marauders, Gisela, Fiery Emancipation, Torbran); and the bot's own
	// commander's hit in the kill-this-turn track (trackKillPast) carries
	// the bot's (cmdr_damage_amps.go). On in DefaultConfig; off in
	// BaselineConfig and `heuristic-without:CommanderDamageAmps`.
	CommanderDamageAmps bool
	// CrackBackAnswered counts an opponent whose swing kills the bot once
	// an activated ability on its own board takes one blocker away as an
	// opponent who could kill it: in the needed-at-home price, and in the
	// race and the attrition exchanges when the swing is what opens it
	// (crack_answered.go, #6791). On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-without:CrackBackAnswered`.
	CrackBackAnswered bool
	// CrackBackSpare charges the attacker that is the bot's one spare
	// blocker against an opponent with two or more attackers that are each
	// lethal, as CrackBackAnswered charges a lone blocker (crack_spare.go,
	// #8700). On in DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-without:CrackBackSpare`.
	CrackBackSpare bool
	// BlockNextAttack prices the damage a block of spare creature tokens
	// saves at the desperate rate when the life this combat leaves is no
	// more than the power attacking the bot (block_next_attack.go,
	// #6791). On in DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-nonextattack`.
	BlockNextAttack bool
	// BlockHalvingHits counts the half of the bot's life an attacker's
	// "deals combat damage to a player, that player loses half their
	// life" row takes (Purpose.HalvesLife: Shredder, Shadow Master) in
	// what the combat leaves, and in what a block that stops that
	// attacker saves (block_halving.go, #6791). On in DefaultConfig; off
	// in BaselineConfig and the arena's `heuristic-nohalvinghits`.
	BlockHalvingHits bool
	// TapKeepsBlockers charges an activation that taps the bot's
	// creatures what the crack-back costs with them tapped, as an
	// attacker is charged (tap_keep.go, #6791), and a creature tapped in
	// the beginning of combat on the bot's turn its attack. On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-notapkeep`.
	TapKeepsBlockers bool
	// TapKeepCountsTokens leaves the creature tokens an activation makes
	// at home beside the blockers TapKeepsBlockers takes away
	// (tap_keep_tokens.go, #7935): Krenko, Mob Boss tapped for three
	// Goblins at 7 life was priced −25 as a lost blocker, though it left
	// three blockers for the one it tapped. Off (BaselineConfig and the
	// arena's `heuristic-without:TapKeepCountsTokens`) a token maker's
	// tap is charged as any other.
	TapKeepCountsTokens bool
	// StationStopsWhenFull drops station's payoff on a permanent whose
	// charge counters already reach its highest station number
	// (station_full.go, #7819): Exploration Broodship at 11 charge
	// counters, past its 8+, tapped Evercoat Ursine for nothing. Off (the
	// baseline and the arena's `heuristic-without:StationStopsWhenFull`)
	// every station keeps stationPowerPayoff per point of power.
	StationStopsWhenFull bool
	// GrantCombatSaves prices a protection, indestructible or toughness
	// grant on the bot's creature by the lethal combat damage it saves,
	// and a block by the grant the bot holds (combat_grant.go, #6637).
	// On in DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-nocombatgrants`.
	GrantCombatSaves bool
	// PriceLastingPumps prices counters put on the bot's own creature (a
	// target purpose with `lasting` "benefit" and a `pump`: Gift of the
	// Viper) by the declared block they change or the item on the stack
	// they save it from (lasting_pump.go, #8250). Off (the baseline and
	// `heuristic-without:PriceLastingPumps`) such a pick is the flat
	// OwnPermanentTarget, and the bot never cast the card. On in
	// DefaultConfig.
	PriceLastingPumps bool
	// BlockSavesWalkers prices the damage a block stops on an attacker
	// aimed at the bot's own planeswalker by the share of the walker it
	// keeps, not by life (block_walker.go, #6899). On in DefaultConfig;
	// off in BaselineConfig and the arena's `heuristic-noblockpick`.
	BlockSavesWalkers bool
	// BlockPairLeadsBest breaks a tie between the two halves of one
	// double block by each blocker's own single block on that attacker
	// (#6899): the blocker that does better alone is declared first, so
	// a pair left half-built is the better half. On in DefaultConfig;
	// off in BaselineConfig and the arena's `heuristic-noblockpick`.
	BlockPairLeadsBest bool
	// BlockKillSaves caps what killing an attacker in a block is worth
	// at what saving it costs its controller, when that player controls
	// a row that makes it indestructible (or protects it) for no mana
	// and no tap: Selfless Spirit's sacrifice (block_saves.go, #6701).
	// On in DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-noblocksaves`.
	BlockKillSaves bool
	// BlockHeldFog prices a block at no life saved when the damage the
	// declaration lets through is lethal and the bot holds a shield that
	// declares `prevent` (Riot Control, Holy Day) it can cast now, which
	// shieldSave then casts; a block that would end the lethal is not
	// taken (block_fog.go, #3615 blocks1). On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-chumpunderfog`.
	BlockHeldFog bool
	// BlockReadsPlayerShields reads GameView.PlayerShields in a block: a
	// shield already up that prevents all (combat) damage to the bot
	// this turn leaves no life to block for, unless damage can't be
	// prevented (block_player_shield.go, #7728: Selfless Squire chumping
	// Titania under its own shield). Off (the baseline and
	// `heuristic-without:BlockReadsPlayerShields`) the damage counts.
	BlockReadsPlayerShields bool
	// BlockSetReadsShields reads the same shield in #3066's
	// BlockSetSurvives: under a shield already up, finishing now kills
	// no one, so no "set that survives" is forced (block_player_shield.go,
	// #8231: five blockers on Kodama and a 1/1 Squire into a 9/13, each
	// below passing, behind Selfless Squire's own shield). Off (the
	// baseline and `heuristic-without:BlockSetReadsShields`) the set
	// counts every unblocked point.
	BlockSetReadsShields bool
	// HeldFogReadsCantCast leaves a held Fog stamped `cant_cast` out of
	// BlockHeldFog's test (block_fog.go, #3615 judged25): under an
	// opponent's "your opponents can't cast spells during your turn"
	// (Dragonlord Dromoka, Grand Abolisher) the Fog never comes, so the
	// bot blocked nothing and took 33 at 26 life. Off (the baseline and
	// the arena's `heuristic-fogignorescantcast`) the stamp is not read.
	HeldFogReadsCantCast bool
	// HeldFogPaysColors counts a held Fog for BlockHeldFog only when the
	// bot's open mana pays its cost colour by colour (block_fog.go, #3615
	// data66): with one untapped Clifftop Retreat and Fog ({G}) in hand,
	// the bot declared no block at 6 life facing 8 in the air and died,
	// where Faerie Mastermind's chump left it on 3. Off (the baseline and
	// the arena's `heuristic-without:HeldFogPaysColors`) only the mana
	// value is compared with the open mana.
	HeldFogPaysColors bool
	// HeldFogReadsFullShields counts, for BlockHeldFog, every shield the
	// cast side's Policy.shieldSpell casts against lethal combat damage
	// (block_fog.go, #9884): Take the Bait declares `combat_grant` beside
	// `prevent`, so the strict isShieldSpell turned it away, and the bot
	// chumped with its commander at 7 life, then cast Take the Bait,
	// which prevented the damage anyway (data147, seed 14711402). Off
	// (the baseline and `heuristic-without:HeldFogReadsFullShields`) only
	// a spell that declares nothing but defensive answers counts.
	HeldFogReadsFullShields bool
	// SplitHalfCasts reads a cast of a split card's front half as that
	// half's name, types and cost, not both halves joined (split_half.go,
	// #7879): Commit // Memory's Commit was priced as a ten-mana spell and
	// costs four. A fused cast stays both halves. On in DefaultConfig; off
	// in BaselineConfig and the arena's `heuristic-without:SplitHalfCasts`.
	SplitHalfCasts bool
	// BlockDoubleStrike counts a double striker's two hits in the damage
	// a block reads as coming at the bot and as saved (block_double_strike.go,
	// #3615 blocks1). On in DefaultConfig; off in BaselineConfig and the
	// arena's `heuristic-blockonehit`.
	BlockDoubleStrike bool
	// BlockFirstStrikeTramples reads a first-strike blocker on a trampler
	// it can't kill first as absorbing its toughness, not the trampler's
	// whole power, in what a block saves (block_first_strike_trample.go,
	// #3615 bot62): on 26 facing 24, Thalia (2/1) chumped Rampaging
	// Baloths, read as holding 7, and held 1. Off (the baseline and the
	// arena's `heuristic-without:BlockFirstStrikeTramples`) the attacker's
	// optimistic credit stands.
	BlockFirstStrikeTramples bool
	// BlockToxicPoison prices the poison counters a block keeps off the
	// bot (toxic, and infect's damage, which takes no life) on the
	// poison track, from the bot's counters plus the other attackers'
	// (block_poison.go, #7142). On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-blockignorespoison`.
	BlockToxicPoison bool
	// BlockForCrown credits a block that stops an attacker at the bot
	// while it holds the monarch or the initiative with the crown it
	// keeps, CrownCards cards for each, when every other attacker that
	// would connect can still be stopped by a blocker of its own
	// (crown_block.go, #7226; CR 725.2, CR 726.3a). Off (the baseline and
	// the arena's `heuristic-crownunguarded`) a block is priced without it.
	BlockForCrown bool
	// BlockSpareKill adds a blocker to a gang that kills its attacker
	// with under two toughness to spare when the attacker's controller
	// has mana open and a card in hand (block_poison.go, #7142). On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-blockexactkills`.
	BlockSpareKill bool
	// SpareKillSparesCommander gives BlockSpareKill's credit nothing
	// when the attacker's damage, with the new blocker in the gang, now
	// takes the bot's own commander: the gang already kills, so the
	// commander buys only insurance against a pump, and pays for it with
	// a trip home and its recast (block_spare_kill_commander.go). On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-without:SpareKillSparesCommander`.
	SpareKillSparesCommander bool
	// BlockSpendsCheapest has the attacker's damage kill the blockers
	// that cost the bot most (blockerLoss, the price a block is charged)
	// and charges a chump the damage its creatures would stop elsewhere
	// and live (block_spend.go, #7140). On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-blockspendsany`.
	BlockSpendsCheapest bool
	// BlockFreeSurvivors spares a free block (a lone blocker that lives,
	// nothing of the bot's lost, life or commander damage saved) the
	// trick risk unless the attacker has prowess (block_free.go, #7235). On in DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-blocktrickanyway`.
	BlockFreeSurvivors bool
	// BlockSpendsSaves prices a lost blocker by what the bot cannot keep
	// of it: its own free sacrifice row (Sakura-Tribe Elder), or an
	// instant in hand that saves it in a block that kills the attacker
	// (block_salvage.go, #7235). On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-without:BlockSpendsSaves+BlockStopsHits`.
	BlockSpendsSaves bool
	// BlockStopsHits counts the attacker's combat damage triggers a block
	// stops, unless the block is a chump (block_salvage.go, #7235). On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-without:BlockSpendsSaves+BlockStopsHits`.
	BlockStopsHits bool
	// BlockOwnDamageBonus has a block read the bot's own damage bonuses
	// (Purpose.DamageBonus) on its blockers' damage, and its halving
	// (DamageBonus.HalvesTaken, Gisela) on the damage the attackers at
	// it deal (block_own_amps.go, #7141). On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-blockownamps`.
	BlockOwnDamageBonus bool
	// BlockIncomingAmps has a block read the damage amplifiers on each
	// opposing attacker aimed at the bot or its permanents: its
	// controller's (Angrath's Marauders, Torbran), and a third seat's
	// AnySource one (Gisela); and an own-turn life doubler (Bloodletter)
	// on the life the bot can lose (block_incoming_amps.go, #7750). Needs
	// DamageAmplifiers. On in DefaultConfig; off in BaselineConfig and
	// `heuristic-without:BlockIncomingAmps`.
	BlockIncomingAmps bool
	// BlockFreeGangKills credits each step of a gang block with the
	// attacker's kill when every blocker in it dies for free under the
	// bot's own death payoffs and the free blockers on offer complete
	// the kill (block_free_gang.go, #7141). On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-blockfreegang`.
	BlockFreeGangKills bool
	// BlockEarthbendReturns charges a blocker the bot owns that an
	// earthbend's return names (DelayedTriggerView.Returns) its body less
	// one land's landfall, not its worth as a card, and prices a landfall
	// row's TargetCounters (Bristly Bill) as counters (block_earthbend.go,
	// #7724). On in DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-without:BlockEarthbendReturns`.
	BlockEarthbendReturns bool
	// BlockSourceGrowth reads a death_payoff row's SourceCounters (Elenda,
	// the Dusk Rose: a +1/+1 counter on herself for each other creature
	// that dies): a block is charged the counters its deaths put on an
	// opposing such source (block_growth.go), and one firing of the bot's
	// own is priced by its counters (deathRowValue), #7141. On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-nosourcegrowth`.
	BlockSourceGrowth bool
	// BlockSelfSaves extends BlockKillSaves to the attacker's own free
	// save (#7477): a `survive` row on the attacker with no mana, no tap
	// and at most a sacrifice of another permanent its controller has
	// (Yahenni's "Sacrifice another creature: indestructible") caps the
	// kill at the cheapest sacrifice (block_saves.go). On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-blockignoresselfsave`.
	BlockSelfSaves bool
	// BlockEarlyGrowth prices a block against an attacker with the +1/+1
	// counters that the deaths in the first-strike damage step put on it
	// before regular damage (#7477, block_early_growth.go): Yahenni,
	// Undying Partisan grows when the Saproling chumping a first striker
	// dies. On in DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-without:BlockEarlyGrowth`.
	BlockEarlyGrowth bool
	// BlockChumpLife is the life total at or below which the bot
	// will chump-block to survive, throwing away creatures it would
	// otherwise keep.
	BlockChumpLife int
	// BlockCalmTrade drops a chump when this combat does not kill the bot
	// and the same creature can kill another attacker, unless the life
	// the chump saves is needed against an opponent's next swing
	// (block_calm_trade.go, #7502). Off (the baseline and the arena's
	// `heuristic-chumpovertrade`) a combat that leaves BlockChumpLife or
	// less prices the extra damage above the kill.
	BlockCalmTrade bool
	// BlockOwnDeathTokens takes the creature tokens a blocker's own dies
	// row makes off what losing it costs, when they are worth more than
	// the flat card, and doubles a clamped blocker's draws by the bot's
	// death_extra_triggers (block_own_death.go, #7636). On in
	// DefaultConfig; off in BaselineConfig.
	BlockOwnDeathTokens bool
	// BlockOwnDeathTokensFull counts those tokens at their full worth,
	// as deathPayback already counts the tokens an attacker's death
	// leaves its controller, instead of at TokenLossShare
	// (block_own_death.go, #7850). Off (the baseline and
	// `heuristic-without:BlockOwnDeathTokensFull`) the bot's own are
	// counted at the share.
	BlockOwnDeathTokensFull bool
	// BlockCashesCards lets a creature card chump before a lethal next
	// attack as a spare token does (BlockNextAttack), when its own death
	// pays back enough that losing it costs no more than a token of its
	// body (block_own_death.go, #7636). On in DefaultConfig; off in
	// BaselineConfig.
	BlockCashesCards bool
	// BlockDropsSpentEnters leaves an enters trigger out of what a
	// creature in a block is worth, on both sides
	// (block_spent_enters.go, #7637). Off (the baseline) the spent
	// trigger is priced as a row that still works.
	BlockDropsSpentEnters bool
	// BlockCountsEnterBurn counts the damage opposing token makers deal
	// next turn through creature-enter payoffs when a block asks whether
	// the life it saves is needed (block_enter_burn.go, #7637). Off (the
	// baseline) only attackers threaten the life this combat leaves.
	BlockCountsEnterBurn bool
	// BlockKillReturns makes killing an attacker that returns from the
	// graveyard on its own trigger worth nothing (block_returns.go,
	// #7637). Off (the baseline) it is a card gone for good.
	BlockKillReturns bool
	// BlockKillsHalvers prices the kill of a declared halving attacker
	// (Purpose.HalvesLife: Shredder, Shadow Master) with the halvings it
	// would go on dealing, counted in opposing_yield.go's yield as a
	// removal target's are, and charges a kill the cards its controller's
	// clamp draws as it dies (Skullclamp; block_halvers.go, #7725). Off
	// (the baseline) a halving row yields nothing past this combat and the
	// kill's draws are not counted.
	BlockKillsHalvers bool
	// BlockReadsDamageSacrifices reads an attacker whose controller
	// sacrifices permanents instead of it being dealt damage
	// (Purpose.DamageSacrificesPermanents: Dralnu, Lich Lord;
	// damage_sacrifices.go, #7727): a block kills nothing of it, and each
	// point its blockers deal it is worth its controller's cheapest
	// permanent. Off (the baseline) it is a body damage kills.
	BlockReadsDamageSacrifices bool
	// BlockKillReturnsDying makes killing an attacker that a permanent of
	// its controller's returns as it dies (Luminous Broodmoth, a nontoken
	// creature without flying) worth nothing, as BlockKillReturns prices
	// a Bloodghast (block_returns.go, #8176). Off (the baseline) it is a
	// card gone for good.
	BlockKillReturnsDying bool
	// ReadBlockerBars reads an attacker's "can't be blocked by creatures
	// with power 2 or less" and the other comparisons of power off the view
	// (blocker_bars.go, #7550), so couldBlock leaves the barred creatures
	// out. Off (the baseline and the arena's `heuristic-blockbarsblind`)
	// any untapped creature may block it, and Questing Beast was priced as
	// chumped by a 1/1.
	ReadBlockerBars bool
	// ReadAttackerBars reads a blocker's "can't block creatures with power
	// 2 or less" and the other blocker-side comparisons of power off the
	// view (blocker_bars.go, #8392), so couldBlock leaves the barred
	// attackers alone. Off (the baseline and the arena's
	// `heuristic-attackbarsblind`) a ground creature under Sidar Kondo of
	// Jamuraa may block a 1/1, and thirteen tokens stayed home at a seat on
	// 13 life.
	ReadAttackerBars bool
	// BlockPricesSizeGrowth charges a blocker the bot loses whose size is a
	// count (Purpose.SizeCounts: Old Stickfingers' creature cards in its
	// graveyard, Lumra's lands) as the body it grows to over the next
	// sizeGrowthTurns turns, one more of what it counts each turn
	// (size_growth.go, #7730). Off (the baseline) it is charged at
	// today's size, so a 1/1 Stickfingers is spent before a vanilla 2/2.
	BlockPricesSizeGrowth bool
	// BlockChargesWither charges a blocker the bot keeps what the -1/-1
	// counters cost it that a wither or infect attacker's damage leaves on
	// it (CR 702.80a, 702.90b; size_growth.go, #7726). Off (the baseline)
	// a blocker that survives costs nothing, and Valgavoth (8/6) blocks a
	// 5/5 wither attacker and is a 3/1 for good.
	BlockChargesWither bool
	// GrantsReadDoubleStrike has the toughness-grant checks and the
	// block's trick risk read a double striker's combat damage as twice
	// its power (CR 702.4b; grant_double_strike.go, #8564). Off (the
	// baseline) they read it once, so a +2/+2 is cast on a 3/4 blocker
	// that a 3/3 double striker still kills.
	GrantsReadDoubleStrike bool
	// BlockPumpKills prices a lone blocker the attacker would kill, when
	// an instant pump in hand that the bot's open mana pays for both
	// keeps it alive and makes it kill the attacker, as that kill less
	// the card (block_pump_kill.go, #8565). Off (the baseline) the
	// pump's save counts only for a block that already kills, so a 2/2
	// with Giant Growth ready stays home against a 3/3.
	BlockPumpKills bool
	// PumpKillsAfterBlocks prices, after blocks with nothing on the
	// stack, a pump on the bot's blocker that makes it kill the attacker
	// it blocks (and keeps it alive) as that kill, and lets
	// BlockPumpKills count a blocker that lives anyway
	// (pump_block_kill.go, #8583): a 2/4 blocking a 3/3 casts Giant
	// Growth. Off (the baseline and
	// `heuristic-without:PumpKillsAfterBlocks`) a pump after blocks is
	// priced only as the save it is.
	PumpKillsAfterBlocks bool
	// BlockChargesCommanderRecast charges the bot's own commander, lost
	// in a block that does not kill the attacker, Weights.CommanderTax
	// for each cast already made, the {2}s its recast pays again
	// (block_commander_recast.go, #8815). Off (the baseline and
	// `heuristic-without:BlockChargesCommanderRecast`) Stella Lee, cast
	// three times, chumped a 4/4 to keep Ugin on 1 loyalty.
	BlockChargesCommanderRecast bool
	// BlockNextAttackTrampleWaits keeps BlockNextAttack's desperate price
	// off a chump by spare tokens in front of a trampler that kills
	// nothing and leaves some of its damage connecting, unless the bot's
	// free blockers can grow it into a kill or its spare tokens outnumber
	// the opponents' creatures (block_trample_waits.go, #8840). Off (the
	// baseline and `heuristic-without:BlockNextAttackTrampleWaits`) four
	// Warrior 1/1s chump a 12/12 trampler for 1 life each at 26.
	BlockNextAttackTrampleWaits bool
	// BlockTrickReadsSeenHand has a block's trick risk read the cards of
	// the attacker's controller's hand the bot has seen
	// (block_seen_trick.go, #9257, #8362 look-ahead, ADR 0247 §3): a known
	// instant pump its open mana pays for widens the risk to the pump's
	// power at counterKnownShare, and a hand the bot knows whole with no
	// instant-speed card castable carries no risk. Off (the baseline and
	// `heuristic-without:BlockTrickReadsSeenHand`) the risk reads the
	// board and the hand count only.
	BlockTrickReadsSeenHand bool
	// BlockChumpsHalvers prices the life a block saves from a halving
	// attacker (Shredder, Shadow Master's copies) at the desperate rate,
	// at any life, when the block stops its hit and saves at least
	// BlockHalverChumpShare of the bot's life, and no blocker it adds is
	// the bot's commander (block_halving_chump.go, #10137). On in
	// DefaultConfig since the owner chose it on #10137 ("chump big
	// halves"); the arena's `heuristic-without:BlockChumpsHalvers` seats
	// today's bot without it.
	BlockChumpsHalvers bool
	// BlockHalverChumpShare is the share of the bot's life the block
	// must save.
	BlockHalverChumpShare float64
	// BlockGangRemovalRisk charges a block that completes a gang whose
	// kill needs every member a share of what removing one member after
	// blocks costs: the kill, and the damage the rest then take
	// (block_gang_removal.go, #10154: two Beasts lost to Void Rend under
	// Sheoldred). Only when the attacker's controller has a card in hand
	// and mana open. Off (the baseline and
	// `heuristic-without:BlockGangRemovalRisk`) the gang is a sure kill.
	BlockGangRemovalRisk bool
	// BlockGangRemovalPerCard is the chance that one card in the
	// attacker's controller's hand is an instant-speed removal it can cast
	// (about six in a 99-card deck); BlockGangRemovalRisk's share is the
	// chance that at least one card that hand could cast is.
	BlockGangRemovalPerCard float64
	// BlockGangRemovalMinHand is the fewest cards that could be such a
	// removal (the hand less the cards the bot has seen that can't be)
	// before BlockGangRemovalRisk charges anything.
	BlockGangRemovalMinHand int
	// BlockReadsDamageDoublers has a block read the damage doublers that
	// chose the bot (Purpose.DoublesDamageToChosen, Sawhorn Nemesis) on
	// the life it can lose: on 20 under one Nemesis it is as near to dead
	// as on 10 (block_doublers.go, #10372). Needs CountsDamageDoublers.
	// On in DefaultConfig; off in BaselineConfig and
	// `heuristic-without:BlockReadsDamageDoublers`.
	BlockReadsDamageDoublers bool
}

// blockDefaults sets the shipped values.
func blockDefaults(c *BlockConfig) {
	// #7008: nor is any other priced row that leaves its creature
	// untapped.
	c.PurposedRowsKeepBlocker = true
	// #6727: a lifelink blocker's gain counts against a kill.
	c.LifelinkBlocks = true
	// #9600: and in the price of its own block.
	c.BlockLifelinkGain = true
	// #8233: a free outlet's death-payoff gain counts against a kill.
	c.SacrificeGainBlocks = true
	// #6610: one blocker cannot stop a menace attacker.
	c.MenaceBlocks = true
	c.ExtraBodiesBlock = true
	c.BlockKillsYield = true
	// #7732: and a blocker's mana.
	c.BlockPricesManaCreatures = true
	// #7723: and what a token's death pays beyond the token.
	c.BlockDeathSurplus = true
	// #8167: and a block reads a lord's death shrinking its partner.
	c.BlockLordShrink = true
	// #7141: flanking shrinks the bot's blockers.
	c.BlockReadsFlanking = true
	// #7141: what a death in a block pays, on either side, and a
	// block the creature lives through before a chump.
	c.BlockLossPaysBack = true
	c.BlockKillPaysBack = true
	c.BlockSurvivorOverChump = true
	c.ReserveCountsBlockers = true
	// #6770: Arachnogenesis is a shield.
	c.ShieldsMakeBlockers = true
	// #7367: Valakut Exploration's card is kept under the horizon.
	c.HorizonKeepsPlayableExile = true
	// #7791: an attack releases it only for a block worth making.
	c.FlashReleaseNeedsABlock = true
	// #8420: and a trade only when the block would make it.
	c.FlashReleaseSkipsRefusedTrades = true
	// #8455: at the size the cast's X buys.
	c.FlashReleaseReadsEntryCounters = true
	// #7139: a planeswalker a block keeps alive is worth its board value at
	// the loyalty left.
	c.BlockKeepsWalkerAlive = true
	// #7913: and is worth at least what it cost.
	c.BlockKeepsWalkerAtCost = true
	// #7140: an attacker that dies into tokens is worth less to kill.
	c.BlockPricesDeathTokens = true
	// #7140: a clamped blocker's death draws, into the opponents' punishers.
	c.BlockReadsClampDeaths = true
	// #7140: bodies my sweeper takes next turn are nearly spent already.
	c.BlockBeforeOwnSweep = true
	// #7639: that sweeper pays my death payoffs too.
	c.BlockSweepPaysDeaths = true
	// #7639: an opponent's death drains are life I don't have to spend.
	c.BlockReadsDeathDrains = true
	// #6791: a creature card chumps when the next swing kills either way.
	c.BlockDeadEitherWay = true
	// #6791: the attackers' death triggers in what a combat takes.
	c.BlockDeathTriggers = true
	// #6791: a card that must chump next turn chumps now for more.
	c.BlockChumpNow = true
	// #8175: and with two or more opponents, the seats before my untap.
	c.BlockChumpBeforeUntap = true
	c.BlockChumpWaitsForSwing = true // #10052
	// #6791: ground bodies do not stop the next swing's fliers.
	c.BlockEvasiveSwing = true
	// #6791: a spare token chumps a hit that kills in three.
	c.BlockSpareToken = true
	// #8114: a blocker that soaks damage for the others is kept.
	c.BlockerShieldsOthers = true
	c.CrackBackDeath = 8.0
	// #6608: the crack-back sees attack-trigger pumps and the
	// trample a chump blocker soaks up.
	c.CrackBackAttackPumps = true
	c.CrackBackTrample = true
	// #8419: and a crack-back kill reads the same gang blocks.
	c.CrackKillsGangTramplers = true
	// #8707: and two blockers stop a menace attacker.
	c.CrackKillsMenacePairs = true
	// #8716: and a blocker an opponent can tap first doesn't block.
	c.CrackBackTapRows = true
	c.CrackBackFocus = true
	// #10306 (crack_seat_spread.go).
	c.CrackBackSeatSpread = true
	// #9937 (crack_sure_killer.go).
	c.CrackSkipsSureKillers = true
	// #7170 (goad_crack.go).
	c.CrackBackReadsGoad = true
	// #9988 (leaving_home.go).
	c.HomeSkipsLeaving = true
	// #7546 (crack_back_growth.go).
	c.CrackBackTeamGrowth = true
	c.CrackBackOwnTurn = true
	// #9811 (crack_back_equips.go).
	c.CrackBackEquips = true
	// #7692 (crack_back_combat.go).
	c.CrackBackCombatCounters = true
	// #6611: a token trades up, an engine is worth killing.
	c.BlockTradesByCard = true
	c.TokenLossShare = 0.6
	// #2474: the attrition horizon trades commanders.
	c.HorizonRecastsCommander = true
	c.HorizonPlaysFreeAnswer = true
	// #3080: and casts mine again after combat, in main phase 2.
	c.HorizonRecastsSameTurn = true
	// #3066: the defender's blocks survive as a set.
	c.BlockSetSurvives = true
	// #6701: a double block that kills what neither kills alone.
	c.BlockPairKills = true
	// #7729: and two that join a block and complete its kill.
	c.BlockGangPairKills = true
	// #8435: a pair is priced with the costs its partner pays.
	c.BlockPairTradeCosts = true
	c.BlockPairDeathCosts = true
	// #8485: a creature dying this combat loses no block by tapping.
	c.TapSpendsDyingCreatures = true
	// #7729: Uncivil Unrest doubles a countered creature's damage.
	c.CounterDamageDoublers = true
	// #7841: Bloodletter doubles the life opponents lose in its turn.
	c.OwnTurnLifeDoublers = true
	// #6701: a kill that sets off the attacker's Grave Pact.
	c.BlockDeathPunish = true
	c.BlockDeathGrowth = true
	// #6791: lifelink drains count toward a lethal combat.
	c.BlockLifeGainDrains = true
	c.BlockTargetDrains = true
	// #6797: trades at a comfortable total.
	c.BlockTradeCosts = true
	c.BlockCardTradeLife = 20
	c.BlockCardTradeCost = 1.20
	c.BlockTrickShare = 0.25
	// #9626: the block's trick chance from the tricks a seat has shown.
	// Off until measured; heuristic-with:BlockTrickSeen seats it.
	c.BlockTrickSeen = false
	// #6796: commander damage and the blocker's own death value.
	c.BlockDeathCredits = true
	c.BlockCommanderDamage = true
	c.CommanderChumpWaits = true
	c.CrackBackCommanderDamage = true
	// #10015: and a commander's hit on the way to 21.
	c.CrackBackCommanderTrack = true
	// #10114: and an opponent's own-turn life doublers and lifelink drains.
	c.CrackBackLifeDoublers = true
	c.CrackBackRelief = true
	// crack_double_strike.go: a double striker hits twice.
	c.CrackBackDoubleStrike = true
	// cmdr_damage_amps.go: a doubled commander hit.
	c.CommanderDamageAmps = true
	// #6791: a lone blocker their board can answer.
	c.CrackBackAnswered = true
	// #8700: one spare blocker against several lethal attackers.
	c.CrackBackSpare = true
	// #6791: spare tokens chump inside the next attack.
	c.BlockNextAttack = true
	// #6791: Shredder's halving counts in a block.
	c.BlockHalvingHits = true
	// #6637: Mother of Runes saves a blocker.
	c.GrantCombatSaves = true
	// #8250: and counters that change a block.
	c.PriceLastingPumps = true
	// #7819: no station past the highest station number.
	c.StationStopsWhenFull = true
	// #6791: a tap cost pays for the blockers it taps.
	c.TapKeepsBlockers = true
	c.TapKeepCountsTokens = true
	// #6899: a block that keeps the bot's planeswalker, and a
	// double block led by its better half.
	c.BlockSavesWalkers = true
	c.BlockPairLeadsBest = true
	// #6701: a kill its controller can undo for free.
	c.BlockKillSaves = true
	// blocks1: no chump under a held Fog.
	c.BlockHeldFog = true
	// #7728: a shield already up.
	c.BlockReadsPlayerShields = true
	// #8231: and so does the set that survives.
	c.BlockSetReadsShields = true
	// judged25: a Fog the table stops casting is no Fog.
	c.HeldFogReadsCantCast = true
	// data66: a Fog the open mana's colours can't pay is no Fog.
	c.HeldFogPaysColors = true
	// #9884: and a Fog that does something else too is a Fog.
	c.HeldFogReadsFullShields = true
	// #7879: a split card's front half is cast as that half.
	c.SplitHalfCasts = true
	// blocks1: a double striker's second hit in a block.
	c.BlockDoubleStrike = true
	// bot62: a first striker that can't kill a trampler holds its toughness.
	c.BlockFirstStrikeTramples = true
	// #7142: toxic poison, and a kill with damage to spare.
	c.BlockToxicPoison = true
	c.BlockSpareKill = true
	// block_spare_kill_commander.go: not with the commander.
	c.SpareKillSparesCommander = true
	// #7140: the cheaper creature spent.
	c.BlockSpendsCheapest = true
	// #7226: a block that keeps the monarch.
	c.BlockForCrown = true
	// #7235: a free block is taken.
	c.BlockFreeSurvivors = true
	c.BlockSpendsSaves = true
	c.BlockStopsHits = true
	// #7141: Gisela's doubling and halving in a block.
	c.BlockOwnDamageBonus = true
	// #7750: and the attackers' amplifiers on their damage at it.
	c.BlockIncomingAmps = true
	// #7141: a gang of free deaths built up to a kill.
	c.BlockFreeGangKills = true
	// #7724: an earthbent land that dies in a block comes back.
	c.BlockEarthbendReturns = true
	// #7141: Elenda's growth on each death.
	c.BlockSourceGrowth = true
	c.BlockSelfSaves = true
	c.BlockEarlyGrowth = true
	c.BlockChumpLife = 8
	// #6570: a desperate block's points priced on the life curve.
	c.BlockLifeCurve = true
	// #7502: a trade before a chump whose life is not needed.
	c.BlockCalmTrade = true
	// #7636: Wurmcoil Engine's own Wurms, and Common Crook's Treasure.
	c.BlockOwnDeathTokens = true
	// #7850: at full worth, as an attacker's are.
	c.BlockOwnDeathTokensFull = true
	c.BlockCashesCards = true
	// #7637: a spent enters trigger, next turn's token burn, and a
	// kill that comes back.
	c.BlockDropsSpentEnters = true
	c.BlockCountsEnterBurn = true
	c.BlockKillReturns = true
	// #7725: a halving attacker's kill stops its later halvings.
	c.BlockKillsHalvers = true
	// #7727: damage to Dralnu sacrifices permanents instead.
	c.BlockReadsDamageSacrifices = true
	// #8176: and one its controller's Luminous Broodmoth returns.
	c.BlockKillReturnsDying = true
	// #7550: a 1/1 can't block Questing Beast.
	c.ReadBlockerBars = true
	// #8392: nor a ground creature a 1/1 under Sidar Kondo.
	c.ReadAttackerBars = true
	// #7730: a blocker whose size is a count is charged its growth.
	c.BlockPricesSizeGrowth = true
	// #7726: and a surviving blocker its wither and infect counters.
	c.BlockChargesWither = true
	// #8564: a double striker's second hit in the grant checks.
	c.GrantsReadDoubleStrike = true
	// #8565: a block a pump in hand turns into a kill.
	c.BlockPumpKills = true
	// #8583: and the cast after blocks that makes the kill.
	c.PumpKillsAfterBlocks = true
	// #8815: a commander lost blocking costs its recast.
	c.BlockChargesCommanderRecast = true
	// #8840: a token keeps for later the trampler's chump it makes as well
	// then.
	c.BlockNextAttackTrampleWaits = true
	// #9257: the trick risk reads a hand the bot has seen.
	c.BlockTrickReadsSeenHand = true
	// #10137 (owner decision, option (b)): chump a halving attacker whose
	// hit takes about 0.4 or more of the bot's life.
	c.BlockChumpsHalvers = true
	c.BlockHalverChumpShare = 0.4
	// #10154: a gang's kill can be broken by removal after blocks.
	c.BlockGangRemovalRisk = true
	c.BlockGangRemovalPerCard = 0.06
	c.BlockGangRemovalMinHand = 6
	// #10372: a Sawhorn Nemesis that chose the bot doubles what a block
	// leaves coming.
	c.BlockReadsDamageDoublers = true
}

// blockBaseline turns off what BaselineConfig leaves out.
func blockBaseline(c *BlockConfig) {
	c.BlockerShieldsOthers = false
	c.CrackBackAttackPumps = false
	c.CrackBackTrample = false
	c.CrackKillsGangTramplers = false
	c.CrackKillsMenacePairs = false
	c.CrackBackTapRows = false
	c.CrackBackFocus = false
	c.CrackBackSeatSpread = false
	c.CrackSkipsSureKillers = false
	c.CrackBackReadsGoad = false
	c.HomeSkipsLeaving = false
	c.CrackBackTeamGrowth = false
	c.CrackBackOwnTurn = false
	c.CrackBackEquips = false
	c.CrackBackCombatCounters = false
	c.BlockTradesByCard = false
	c.BlockLifeCurve = false
	c.RecastChumpForNext = false
	// #2474: the attrition horizon never traded my commander.
	c.HorizonRecastsCommander = false
	c.HorizonPlaysFreeAnswer = false
	// #3080: a commander of mine cast again waited a turn.
	c.HorizonRecastsSameTurn = false
	// #3066: each block was scored on its own.
	c.BlockSetSurvives = false
	c.BlockPairKills = false
	c.BlockGangPairKills = false
	c.BlockPairTradeCosts = false
	c.BlockPairDeathCosts = false
	c.TapSpendsDyingCreatures = false
	c.CounterDamageDoublers = false
	c.OwnTurnLifeDoublers = false
	c.BlockDeathPunish = false
	c.BlockDeathGrowth = false
	c.BlockLifeGainDrains = false
	c.BlockTargetDrains = false
	c.BlockTradeCosts = false
	c.BlockTrickSeen = false
	c.BlockDeathCredits = false
	c.BlockCommanderDamage = false
	c.CommanderChumpWaits = false
	c.CrackBackCommanderDamage = false
	c.CrackBackCommanderTrack = false
	c.CrackBackLifeDoublers = false
	c.CrackBackRelief = false
	c.CrackBackDoubleStrike = false
	c.CommanderDamageAmps = false
	c.CrackBackAnswered = false
	c.CrackBackSpare = false
	c.BlockNextAttack = false
	c.BlockHalvingHits = false
	c.GrantCombatSaves = false
	c.PriceLastingPumps = false
	c.BlockSavesWalkers = false
	c.BlockPairLeadsBest = false
	c.BlockKillSaves = false
	c.BlockHeldFog = false
	c.BlockReadsPlayerShields = false
	c.BlockSetReadsShields = false
	c.HeldFogReadsCantCast = false
	c.HeldFogPaysColors = false
	c.HeldFogReadsFullShields = false
	c.SplitHalfCasts = false
	c.BlockDoubleStrike = false
	c.BlockFirstStrikeTramples = false
	c.BlockToxicPoison = false
	c.BlockForCrown = false
	c.BlockSpareKill = false
	c.SpareKillSparesCommander = false
	c.BlockSpendsCheapest = false
	c.BlockFreeSurvivors = false
	c.BlockSpendsSaves = false
	c.BlockStopsHits = false
	c.BlockOwnDamageBonus = false
	c.BlockIncomingAmps = false
	c.BlockFreeGangKills = false
	c.BlockEarthbendReturns = false
	c.BlockSourceGrowth = false
	c.BlockSelfSaves = false
	c.BlockEarlyGrowth = false
	c.TapKeepsBlockers = false
	c.TapKeepCountsTokens = false
	c.StationStopsWhenFull = false
	c.PurposedRowsKeepBlocker = false
	c.LifelinkBlocks = false
	c.BlockLifelinkGain = false
	c.SacrificeGainBlocks = false
	c.MenaceBlocks = false
	c.ExtraBodiesBlock = false
	c.BlockKillsYield = false
	c.BlockPricesManaCreatures = false
	c.BlockDeathSurplus = false
	c.BlockLordShrink = false
	c.BlockReadsFlanking = false
	c.BlockLossPaysBack = false
	c.BlockKillPaysBack = false
	c.BlockSurvivorOverChump = false
	c.ReserveCountsBlockers = false
	c.ShieldsMakeBlockers = false
	c.HorizonKeepsPlayableExile = false
	c.FlashReleaseNeedsABlock = false
	c.FlashReleaseSkipsRefusedTrades = false
	c.FlashReleaseReadsEntryCounters = false
	c.BlockKeepsWalkerAlive = false
	c.BlockKeepsWalkerAtCost = false
	c.BlockPricesDeathTokens = false
	c.BlockReadsClampDeaths = false
	c.BlockBeforeOwnSweep = false
	c.BlockSweepPaysDeaths = false
	c.BlockReadsDeathDrains = false
	c.BlockDeadEitherWay = false
	c.BlockDeathTriggers = false
	c.BlockChumpNow = false
	c.BlockChumpBeforeUntap = false
	c.BlockChumpWaitsForSwing = false
	c.BlockEvasiveSwing = false
	c.BlockSpareToken = false
	c.BlockCalmTrade = false
	c.BlockOwnDeathTokens = false
	c.BlockOwnDeathTokensFull = false
	c.BlockCashesCards = false
	c.BlockDropsSpentEnters = false
	c.BlockCountsEnterBurn = false
	c.BlockKillReturns = false
	c.BlockKillsHalvers = false
	c.BlockReadsDamageSacrifices = false
	c.BlockKillReturnsDying = false
	c.ReadBlockerBars = false
	c.ReadAttackerBars = false
	c.BlockPricesSizeGrowth = false
	c.BlockChargesWither = false
	c.GrantsReadDoubleStrike = false
	c.BlockPumpKills = false
	c.PumpKillsAfterBlocks = false
	c.BlockChargesCommanderRecast = false
	c.BlockNextAttackTrampleWaits = false
	c.BlockTrickReadsSeenHand = false
	c.BlockChumpsHalvers = false
	c.BlockGangRemovalRisk = false
	c.BlockReadsDamageDoublers = false
}
