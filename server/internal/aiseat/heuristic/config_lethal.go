package heuristic

// LethalConfig holds the switches and numbers for finding a kill and
// playing up to it. Config embeds it.
type LethalConfig struct {
	// DuelFaceBurnReach prices a burn spell that could hit a creature at
	// nothing for its picks when they are all the one live opponent's face
	// and the damage neither kills nor brings that opponent within the
	// bot's board's combat power. Off, the face is priced at
	// DamageToOpponent a point however far from dead it is (duel_burn.go,
	// #7186). On in DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-earlyfaceburn`.
	DuelFaceBurnReach bool
	// DuelOpeningDorkKill prices removal at the one live opponent's mana
	// creature, while that opponent has at most duelOpeningSources mana
	// sources, with the land drop's worth of tempo the creature adds on
	// top of its body (duel_dork_kill.go, #8055). On in DefaultConfig;
	// off in BaselineConfig and the arena's
	// `heuristic-without:DuelOpeningDorkKill`.
	DuelOpeningDorkKill bool
	// EquipSplitsKill judges a precombat move of an Equipment between two
	// of the bot's creatures by the seats its planned attack kills and the
	// damage it lands, when it kills one (equip_split.go, #7150). Off, it
	// moves only to a better body. On in DefaultConfig; off in
	// BaselineConfig.
	EquipSplitsKill bool
	// TrimCountsLethalCombat counts the damage the declared attackers
	// already deal a seat as the kill check does (lethalCombat: double
	// strike twice, protection, attack triggers), so TrimLethalPush stops
	// once they kill it (lethal_push.go, #7150). Needs SearchLethal. Off, a
	// double striker counted once and the rest of the team piled on. On in
	// DefaultConfig; off in BaselineConfig.
	TrimCountsLethalCombat bool
	// OwnAttackDoubling counts the bot's own "whenever this attacks,
	// double the +1/+1 counters on each creature you control" rows
	// (Kalonian Hydra: Purpose.DoublesTeamCounters on a self_attacks row)
	// in every check that asks what its swing deals, while the swing is
	// still to be declared (own_attack_doubling.go, look25). So the
	// all-in push stops once the doubled swing kills, and keeps the rest
	// home for the crack-back. On in DefaultConfig; off in BaselineConfig.
	OwnAttackDoubling bool
	// SacrificeKills (#6610, sac_kill.go) makes death_drain.go's drain kill
	// count the creature tokens its deaths make (Elenda, the Dusk Rose), and
	// refuses it where the drains don't reach a seat, the creatures would not
	// die, or the deaths would kill the bot. DrainWinsNow is the kill of
	// every opponent left, in any window. It
	// needs SearchLethal and DeathDrains. On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-nosacrificekills`.
	SacrificeKills bool
	// PriceCommanderClock prices an opposing commander's removal, and what
	// shields it, by the hits it needs to kill the bot by commander damage
	// (commander_clock.go, #6719). On in DefaultConfig; off in BaselineConfig
	// and the arena's `heuristic-clockflat`.
	PriceCommanderClock bool
	// DamageByLethality prices a declared damage entry by what the
	// damage does (ADR 0126's amendment of 2026-10-08, C1 and D1;
	// target_purpose.go). At a creature: removal if it dies (CR 120.6,
	// 702.2b, 702.12b, 702.16e), DamageChip of removal if it survives,
	// since marked damage goes in cleanup (CR 514.2). At a planeswalker:
	// the share of its loyalty removed (CR 120.3c, 704.5i). At a player:
	// DamageToOpponent per point through the opposition weights, with
	// LethalBonus when it reaches their life (CR 704.5a). It needs
	// PriceTargetPurposes. Off (the zero value) prices a damage entry as
	// targetsValue does: every creature as removed, every player as hit.
	DamageByLethality bool
	// SweepFinishesDamage counts a -N/-N or damage sweep already on the
	// stack toward a declared damage pick's kill, after the +1/+1 counters
	// the triggers above it put on the creature first (sweep_finish.go,
	// judged58): Walking Ballista's last ping at Valgavoth, an 8/8 by the
	// time Toxic Deluge's -7/-7 resolves, is the kill a 1/1 left over
	// makes it. Off (the baseline) the ping is chip damage at a 7/7, and
	// what the sweep already kills is priced as if it lived.
	SweepFinishesDamage bool
	// PunisherKill makes an all-in kill with attackers that stay under
	// an opponent's attack-count trigger when such a kill exists (#6922,
	// attack_punisher_kill.go): four 3/3s at a seat on 9, not a 1/1
	// first and a fifth attacker that sets off Aurelia, the Law Above.
	// Needs AttackPunishers. Off (the zero value) declares the kill's
	// attackers in the push's own order.
	PunisherKill bool
	// PunisherSureCrack keeps home the attacker that sets off an
	// opponent's attack-count trigger whose damage, short of the bot's
	// last life, takes it into the reach of one opponent's crack-back
	// that nothing it keeps home can block (#10316,
	// punisher_sure_crack.go): Aurelia, the Law Above's 3 from 13 to 10,
	// beside her own 10/8 first-strike flier that a green board can't
	// block. A kill that ends the game is still made. Needs
	// AttackPunishers. Off (the zero value) the push sends the attacker
	// whenever its kill still needs it.
	PunisherSureCrack bool
	// PunisherPushCut decides at the start of an all-in push whether
	// AttackPunishers' gate would stop it at an opponent's attack-count
	// trigger (#10353, attack_punisher_push.go): a kill that needs
	// Aurelia, the Law Above's fifth attacker, whose firing the gate
	// refuses, is no push, and its attackers are priced as ordinary
	// attacks. Off (the zero value) the push declares four attackers at
	// all-in prices and the gate keeps the fifth home.
	PunisherPushCut bool
	// PushReadsPunisherGain has the all-in kill count the life the
	// defender's own attack-count trigger gains it (#3615 bot315,
	// push_punisher_gain.go): five attackers at Aurelia's controller on 6
	// must deal 9. Needs AttackPunishers. Off (the zero value) the push
	// reads the life as it is.
	PushReadsPunisherGain bool
	// PriceFinishers prices a cast whose card declares a team pump
	// (Overrun, Craterhoof Behemoth's enters effect) by the attack it
	// makes this turn and by LethalBonus when the whole team pumped makes
	// an all-in swing lethal, and an X drain (Exsanguinate) by the life
	// it drains and LethalBonus for each seat it kills (finisher.go,
	// #6594). Off, Overrun and Exsanguinate were the mana-value proxy and
	// Craterhoof a 5/5 body. On in DefaultConfig;
	// off in BaselineConfig and the arena's `heuristic-nofinishers`.
	PriceFinishers bool
	// FinishersCountPayment prices a team pump cast once it is paid for
	// (#7697, finisher_payment.go): the mana creatures that must tap to
	// pay it, when the other untapped sources can't, are left out of the
	// attack it adds and of its lethal check, and a team-pump instant or
	// sorcery declaring nothing else whose pump adds no attack and no kill
	// is worth nothing in place of the mana-value proxy. Overrun was cast with no attack
	// after it in 7 of 29 casts in data59's Standard games. On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-without:FinishersCountPayment`.
	FinishersCountPayment bool
	// PriceKickedDamage prices a kicked cast's pick by the damage its
	// target entry declares for the kicker (#7780, kicked_damage.go):
	// Burst Lightning kicked deals 4, so its kicker is paid for a pick
	// that needs the 4. Off, a kicked cast is priced at the unkicked
	// damage and the kicker is never worth its mana. On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-without:PriceKickedDamage`.
	PriceKickedDamage bool
	// SearchLethal looks, in the bot's own main phase before combat (or
	// after it, for burn alone), for a set of its castable spells whose
	// burn, drains, cast triggers and team pumps kill an opponent this
	// turn together with an all-in attack, within its mana, and casts
	// that line's first spell; and sends the spare attackers at a seat
	// already dead when the swing kills every opponent left
	// (lethal_search.go, #6610). Combat counts double strike and
	// protection from a blocker's colours. On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-nolethalsearch`.
	SearchLethal bool
	// KillPaysAttackTax counts, in an all-in swing at a seat with an
	// attack tax (Propaganda, Ghostly Prison, Sphere of Safety), only the
	// attackers the bot's mana pays the tax for: lethalPush and the kill
	// search's swing, which counts the mana its line leaves (kill_tax.go,
	// #7121). On in DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-killfreetax`.
	KillPaysAttackTax bool
	// PingKills counts the bot's free ping rows (Walking Ballista's
	// counters, a tap pinger, an outlet that pings) as damage toward a
	// kill: it pings an opponent its pings finish now, the kill search
	// counts them for the seat closest to dead, and a drain line counts
	// a pinging outlet's damage per sacrifice (pinger.go, #6610). On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-nopings`.
	PingKills bool
	// PingsKeepTheBody holds a ping at a player paid with the +1/+1
	// counters of the bot's own creature unless it is part of a kill
	// (PingKills' pingFinish) or the creature is dying anyway
	// (DoomedCounters): Walking Ballista's seven counters are not fired
	// at a seat on 8 (ping_body.go, #7362). On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-pingsspendbody`.
	PingsKeepTheBody bool
	// ActivationKills takes an activation on offer whose declared damage
	// or life loss, counted from the board where the row declares a count
	// (Ishkanah's 1 for each Spider), reaches an opponent's life, before
	// anything a plan or a price prefers (activation_kill.go, #6610). On
	// in DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-without:ActivationKills`.
	ActivationKills bool
	// RepeatedActivationKills lets ActivationKills count the same row as
	// many times as the open mana pays it, plus its copies already on the
	// stack at that seat, when it costs only mana (Ishkanah's {6}{B}
	// twice: activation_kill.go, #6610). On in DefaultConfig; off in
	// BaselineConfig and the arena's
	// `heuristic-without:RepeatedActivationKills`.
	RepeatedActivationKills bool
	// DamageAmplifiers counts a damage amplifier's declared bonus
	// (Purpose.DamageBonus: Torbran's +2 for a red source, Fiery
	// Emancipation's triple) in every check that asks what a swing or a
	// kill line deals, and prices its cast by the bot's damage sources it
	// adds to (damage_bonus.go, #6638). On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-noamplifiers`, where the
	// bonus is unseen as before.
	DamageAmplifiers bool
	// TrampleAssignsBeforeAmps reads a blocked trampler's overflow under
	// its controller's amplifiers as the engine deals it: lethal damage
	// is assigned to the blockers out of the trampler's own power, and
	// only what is left over is doubled on its way to the player
	// (trample_amps.go, #10229). Off, the amplified power less the
	// blockers' toughness goes over, so a 5/5 trampler under Angrath's
	// Marauders reads 2 past an 8/8. Needs DamageAmplifiers. On in
	// DefaultConfig; off in BaselineConfig and
	// `heuristic-without:TrampleAssignsBeforeAmps`.
	TrampleAssignsBeforeAmps bool
	// CantBlockSpells makes a spell that leaves the opponents no blockers
	// this turn (Purpose.OpponentsCantBlock: Taunt from the Rampart) a
	// piece of the kill search, its line's attack meeting no blocks
	// (lethal_search.go, #6610). On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-nocantblock`.
	CantBlockSpells bool
	// KillRemovesBlockers makes a cast that removes an opposing
	// creature (removalPick: damage that kills it, an exile, a declared
	// removal; never an indestructible one) a piece of the kill search
	// before combat: the line's attack meets the defender's blockers
	// without it (lethal_search.go, #6699: Withering Torment on
	// Trostani leaves one blocker against a lethal swing). On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-noblockerremoval`.
	KillRemovesBlockers bool
	// KillCountsRemovalLife adds the life a blocker's removal hands its
	// controller (Swords to Plowshares: life equal to the creature's
	// power) to what the kill search's line must deal that seat
	// (lethal_search.go, #7059, #7062). On in DefaultConfig; off in
	// BaselineConfig.
	KillCountsRemovalLife bool
	// KillPicksBestTarget casts a kill line's first piece at its card's
	// best-priced target among those that make the same kill, not the
	// first one the move list offered (lethal_free_pick.go, bot321's
	// removal-target audit: Mortify at a Plant token over Avenger of
	// Zendikar). On in DefaultConfig; off in BaselineConfig.
	KillPicksBestTarget bool
	// KillEquipsHaste lets the kill search give haste from an Equipment
	// (Swiftfoot Boots, Lightning Greaves): cast from hand and equipped,
	// or equipped from the battlefield, onto a creature that cannot
	// attack yet, which then joins the line's attack at the size its
	// entry counters make it (lethal_equip_haste.go, #7736,
	// judged-bbcc57bb-1742-s3). On in DefaultConfig; off in
	// BaselineConfig.
	KillEquipsHaste bool
	// KillEquipMoveUnhastes keeps out of the kill search's attack the
	// creature a haste Equipment's equip moves it off, when that creature
	// entered this turn: without the Equipment it is summoning-sick again
	// (CR 302.6, CR 702.10b), so the line that moves Lightning Greaves
	// from one sick creature to another gains one attacker and loses the
	// other (lethal_equip_leaves.go, #10434: seed 26123605 moved Greaves
	// back and forth 27 times). On in DefaultConfig; off in
	// BaselineConfig.
	KillEquipMoveUnhastes bool
	// KillCountsFaceDown keeps a blocker in the kill search's count when
	// its removal hands its controller a face-down 2/2 (Returns.FaceDown:
	// Reality Shift's manifest, Unwanted Remake's manifest dread), as
	// Pongify's Ape already is (lethal_search.go, #6724,
	// judged-554ab998-1244-s0). On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-nofacedownblocker`.
	KillCountsFaceDown bool
	// SweepAfterKill keeps a sweep for the second main phase when the
	// bot's all-in swing already kills a seat this turn and the sweep's
	// line kills no more (sweep_after_kill.go, #6724). On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-sweepfirst`.
	SweepAfterKill bool
	// SwingBeforeSweep keeps a sorcery-speed sweep for the second main
	// phase when it removes every creature of the bot's that can attack
	// this turn and those are sure of 3 or more damage, sends them to
	// attack first, and then casts the sweep (swing_before_sweep.go,
	// #8117). On in DefaultConfig; off in BaselineConfig and as the
	// arena's `heuristic-without:SwingBeforeSweep`.
	SwingBeforeSweep bool
	// SweepAfterKillTokens has SweepAfterKill's after-the-sweep swing
	// meet the creature tokens the sweep's deaths make for each defender
	// (a Hangarback Walker's Thopters, Wurmcoil's Wurms) as blockers
	// (sweep_after_kill.go, #7738). On in DefaultConfig; off in
	// BaselineConfig and as the arena's
	// `heuristic-without:SweepAfterKillTokens`.
	SweepAfterKillTokens bool
	// SweepAfterKillActivated has SweepAfterKill wait for a sweep an
	// activated row of the bot's own permanent declares, too (Nevinyrral's
	// Disk; sweep_after_kill.go, #9042). On in DefaultConfig; off in
	// BaselineConfig and as the arena's
	// `heuristic-without:SweepAfterKillActivated`.
	SweepAfterKillActivated bool
	// OpensCommanderTrack has a removal or can't-block pick that leaves
	// the bot's commander with no blocker at a seat open the hit a chump
	// would have stopped, priced on the commander-damage track
	// (cmdr_track_opened.go, #7715). On in DefaultConfig; off in
	// BaselineConfig and as the arena's
	// `heuristic-without:OpensCommanderTrack`.
	OpensCommanderTrack bool
	// OpenedTrackMeetsReserve has OpensCommanderTrack open nothing for a
	// commander the attack reserve keeps home (cmdr_track_reserve.go,
	// #3615 judged159). On in DefaultConfig; off in BaselineConfig and as
	// the arena's `heuristic-without:OpenedTrackMeetsReserve`.
	OpenedTrackMeetsReserve bool
	// KillWipeLast casts a kill line's sweep of the bot's own creatures
	// after its other spells, and counts no cast payoff of a creature it
	// removes for a spell after it (lethal_search.go, #6610: closeout1's
	// seed 124402, "Damnation, then Austere Command" counted Y'shtola's
	// trigger for both, and Damnation killed Y'shtola first). On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-killwipefirst`.
	KillWipeLast bool
	// KillYieldsToWipe lets a kill line that leaves the game going give
	// way to a castable wipe worth more than the kill, which the same
	// mana can't also pay for (kill_yields_wipe.go, #10083: seed 3222002,
	// a Y'shtola line killed a seat at 3 life over Farewell against 33
	// power, and the bot died the next round). On in DefaultConfig; off
	// in BaselineConfig and as `heuristic-without:KillYieldsToWipe`.
	KillYieldsToWipe bool
	// ForcedDrawKills counts, in a kill line, the life the draw punishers
	// on the battlefield take from an opponent a cast makes draw
	// (forced_draw_kill.go, #6610: Blood Pact at 4 life under Spiteful
	// Visions). On in DefaultConfig; off in BaselineConfig.
	ForcedDrawKills bool
	// SpellKillFirst ranks, among kill lines that kill as many seats, one
	// whose cards kill without the attack above one that needs it
	// (forced_draw_kill.go, #6610). On in DefaultConfig; off in
	// BaselineConfig.
	SpellKillFirst bool
	// ReflectedDamageKills counts, in what the bot's swing deals, the
	// damage its blocked creatures are dealt and deal on (Wrathful
	// Raptors), and aims it at the seat it finishes (reflected_damage.go,
	// #6610). On in DefaultConfig; off in BaselineConfig.
	ReflectedDamageKills bool
	// AttackDeathDrainKills counts, in what the bot's swing deals, the
	// death drains its blocked attackers set off as they die (Falkenrath
	// Noble doubled by Teysa Karlov), so a swing the other side can
	// only chump is lethal (attack_death_drains.go, judged106). On in
	// DefaultConfig; off in BaselineConfig.
	AttackDeathDrainKills bool
	// KillKeepsSpareInstants leaves an instant the kill does not need out
	// of a kill line (lethal_spare.go, #7631: Boros Charm at the face of a
	// seat Akroma's Will already kills). On in DefaultConfig; off in
	// BaselineConfig and the arena's
	// `heuristic-without:KillKeepsSpareInstants`.
	KillKeepsSpareInstants bool
	// DevelopAfterKill keeps a cast that is no piece of any kill line
	// (killPieceOf nil: a creature without haste, a draw or ramp spell)
	// for the second main phase when the bot's all-in swing already
	// kills a seat this turn (develop_after_kill.go, #6724). On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-nokillorder`.
	DevelopAfterKill bool
	// DeferCastsKillPiece makes, when DevelopAfterKill defers the
	// window's cast, the best other cast on offer that is a piece of a
	// kill line (killPieceOf: a haste body, burn, a pump) instead of the
	// land or the pass, when the deferred card can still be paid for
	// after it (kill_piece_first.go, #7576: Thundermaw Hellkite waited
	// behind Disrupt Decorum). On in DefaultConfig; off in BaselineConfig
	// (`heuristic-without:DeferCastsKillPiece`).
	DeferCastsKillPiece bool
	// KillCountsEnterTokens counts a cast's creature tokens against the
	// bot's own creature-enter damage payoffs (Purphoros, Impact
	// Tremors) in the kill search, each token as a creature cast's body
	// is counted, and makes such a cast a kill piece (lethal_search.go,
	// #7576: Krenko's Command under Purphoros). On in DefaultConfig; off
	// in BaselineConfig (`heuristic-without:KillCountsEnterTokens`).
	KillCountsEnterTokens bool
	// HoldTaxedKillMana keeps, in the bot's precombat main phase, a cast
	// or activation whose mana would leave too little to pay the attack
	// tax of a swing that kills the taxed seat this turn
	// (taxed_kill_hold.go, #7210). Needs KillPaysAttackTax. On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-spendsbeforetax`.
	HoldTaxedKillMana bool
	// HoldTaxedSwingMana keeps, in the bot's precombat main phase, a cast
	// or activation whose mana pays the attack tax of the last opponent
	// left, when attacking first and casting with what is left is worth
	// more than spending first, though the swing does not kill
	// (taxed_swing_hold.go, #7210). Needs KillPaysAttackTax. On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-spendsbeforeswing`.
	HoldTaxedSwingMana bool
	// LandBeforeKill plays the turn's untapped land drop before a kill
	// line's cast (develop_after_kill.go, #6724): the line made its
	// first move before any land-drop rule ran. On in DefaultConfig; off
	// in BaselineConfig and the arena's `heuristic-nokillorder`.
	LandBeforeKill bool
	// ActivatedPumpsInKill counts the bot's own repeatable activated
	// team pump (Purphoros, God of the Forge's {2}{R}: +1/+0), as many
	// times as its untapped mana pays for it, in the all-in kill check
	// and the declared attackers' kill, from the beginning of combat to
	// the declare-blockers step (activated_pumps_kill.go, #7058). On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-noactivatedpumps`.
	ActivatedPumpsInKill bool
	// ActivatedSelfPumps counts a creature's own repeatable activated
	// pump paid with mana alone (Shivan Dragon's {R}: +1/+0) in the
	// all-in kill check and the declared attackers' kill, in
	// ActivatedPumpsInKill's window, and in the crack-back as an
	// opponent's growth row (self_pumps.go, #9101). On in DefaultConfig;
	// off in BaselineConfig and the arena's
	// `heuristic-without:ActivatedSelfPumps`.
	ActivatedSelfPumps bool
	// KillTracksNow counts a kill this turn by commander damage or
	// poison in the all-in push, the trim and the winning swing
	// (kill_tracks.go, #6728). On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-nokilltracks`.
	KillTracksNow bool
	// AttackTokensInKill counts the creature tokens a "whenever you
	// attack" row makes attacking each opponent (Adeline's) in the
	// all-in kill check (attack_tokens.go, #6723). On in DefaultConfig;
	// off in BaselineConfig and the arena's `heuristic-noattacktokens`.
	AttackTokensInKill bool
	// SelfAttackTokensInKill counts the creature tokens a creature's own
	// attack makes attacking each opponent (Fires "self_attacks" with
	// CreatureTokens and PerOpponent: Ainok Strike Leader's Goblins) in
	// the all-in kill check, when that creature is in the swing
	// (self_attack_tokens.go, #7205). On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-noselfattacktokens`.
	SelfAttackTokensInKill bool
	// PushByKill prices an attacker at a seat in the all-in push by
	// LethalBonus and the damage it adds past the seat's blocks, not by
	// what blocking it saves a seat that dies anyway (push_value.go,
	// #6726). On in DefaultConfig; off in BaselineConfig and the
	// arena's `heuristic-nopushbykill`.
	PushByKill bool
	// LethalHitByLife counts an opposing commander whose combat power
	// reaches the bot's life total as one hit from lethal, as
	// RemovalByThreat counts commander damage (removal_threat.go,
	// #6771). On in DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-nolifelethal`.
	LethalHitByLife bool
	// CommanderSwingLethal counts an opposing commander as one hit from
	// lethal when its controller's next all-in swing at the bot (every
	// creature it has and its declared attack tokens, against the bot's
	// blockers, crackBackPower) reaches the bot's life with the
	// commander and not without it:
	// Adeline, 19/4 beside fifteen Humans at a bot on 32
	// (judged-c3ad5edc-1189-s2, removal_threat.go, #6660). On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-noswinglethal`.
	CommanderSwingLethal bool
	// LethalClockFloor is the least a removal pick of an opposing
	// commander one hit from lethal commander damage is worth
	// (RemovalByThreat).
	LethalClockFloor float64
	// OneDrawFromLethal prices removal of an opposing creature without
	// which its controller's next all-in swing at the bot (as
	// CommanderSwingLethal counts it) is no longer lethal now, or no
	// longer one card short of lethal (one_draw_lethal.go, #8587, ADR
	// 0247 §3). Lethal now is priced at least LethalClockFloor; one card
	// short at LethalClockFloor times min(1, chance / OneDrawLethalShare),
	// where the chance that seat holds or draws a burn spell, pump or
	// hasty body by its next turn is read from public information only:
	// a card the bot has seen in its hand, its commanders' colours, its
	// hand and library counts, and Commander base rates. Off (the
	// baseline and `heuristic-without:OneDrawFromLethal`) only a
	// commander was priced for making a swing lethal.
	OneDrawFromLethal bool
	// OneDrawLethalShare is the chance of the card that makes a swing
	// lethal that OneDrawFromLethal prices at the full lethal-threat
	// level.
	OneDrawLethalShare float64
	// OneDrawFromTrackLethal is OneDrawFromLethal on the other two ways
	// the bot dies (one_draw_tracks.go, #8923): an opposing commander
	// whose next hit past the bot's blockers reaches lethal commander
	// damage, and a creature without which its seat's infect and toxic
	// swing no longer reaches the poison limit, are priced at least
	// LethalClockFloor; one pump short, at LethalClockFloor times
	// min(1, chance / OneDrawLethalShare), with the chance of a pump read
	// from public information only. Off (the baseline and
	// `heuristic-without:OneDrawFromTrackLethal`) a commander was priced
	// only once its unblocked hit was lethal, and poison not at all.
	OneDrawFromTrackLethal bool
	// TrimLethalPush aims an all-in swing at one seat and stops adding
	// attackers once the ones declared at it kill it on their own
	// (lethal_push.go, #3615): the bot sent its whole team at a seat
	// its fliers already killed, and died to the crack-back. On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-nolethaltrim`.
	TrimLethalPush bool
	// PushStarvesLifelink asks a push that does not kill again without the
	// undeclared attackers one of the seat's lifelink blockers could
	// block (Wurmcoil Engine), and sends those attackers elsewhere when
	// the rest kill (lifelink_starve.go, look25). Needs SearchLethal. On
	// in DefaultConfig; off in BaselineConfig.
	PushStarvesLifelink bool
	// PushLeastPower credits an attacker in the push only with the
	// damage the seat still needs, less PushOverkill per point past it,
	// and gives it no focus bonus, so the smallest attacker that makes
	// the kill goes and the bigger ones are left for a second kill this
	// turn (push_least.go, #6773). Needs PushByKill. Off sent a 15/13 at
	// a seat on 2 that a 2/2 killed, and the open seat on 24 the rest
	// would have killed lived. On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-pushbiggest`.
	PushLeastPower bool
	// PushOverkill is what PushLeastPower charges per point of an
	// attacker's damage past what the seat still needs.
	PushOverkill float64
	// PushOverkillCapped caps PushLeastPower's overkill charge at half of
	// LethalBonus (push_value.go, #3615 judged38), so an attacker that
	// makes the kill is still priced well above passing however far past
	// the kill it hits. Uncapped, a 1535/1535 trample menace Mossborn
	// Hydra, the only attacker that got through a seat's four blockers on
	// 26, was charged 1509 points × 0.05 and priced below passing, and
	// the bot declared three non-trample attackers into the blockers and
	// kept the Hydra home. On in DefaultConfig; off in BaselineConfig and
	// the arena's `heuristic-overkilluncapped`.
	PushOverkillCapped bool
	// PushSparesPower charges an attacker in the push PushOverkill for
	// each point of its power the kill does not use, a body the seat's
	// blockers soak up included, so its chump fodder is the smallest
	// attackers and the bigger ones are left for a second kill this turn
	// (push_fodder.go, #8500). Needs PushLeastPower. Off, at a seat on 1
	// behind three chump blockers, Deekah (3/3) went where a 1/1 would
	// do, and the seat on 8 the rest would have killed lived. On in DefaultConfig; off in BaselineConfig.
	PushSparesPower bool
	// PushSparesHome keeps home a creature with a {T} ability that the
	// all-in kill doesn't need: with it and the other such creatures
	// tapped, lethalPush still kills the seat. Such a spare is priced at
	// its push price less LethalBonus, less its crack-back and mana
	// charges (push_spares.go, #8733). Off, a Delighted Halfling went into
	// six blockers at +25.00 beside the swing that killed the seat. On in
	// DefaultConfig; off in BaselineConfig.
	PushSparesHome bool
	// DrainLoopLethal reads an opponent holding both halves of a life
	// drain loop (Sanguine Bond and Exquisite Blood, drain_loop.go,
	// #8011): a sweep whose deaths make anyone but that seat lose life
	// is refused, and removal at a half, or a counter at the second, is
	// priced at least LethalClockFloor. On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-without:DrainLoopLethal`.
	DrainLoopLethal bool
	// OneDrawFromLoop prices an opponent one piece from a drain loop
	// (one_draw_win.go, #8587, ADR 0247 amendment 5): it holds one half
	// on the battlefield, and the chance it draws or holds the other by
	// its next turn is read from public information only (a half the bot
	// has seen in its hand, its colours, its hand and library counts,
	// the halves it has already lost, and oneDrawLoopDeckShare). Removal
	// at the lone half, and a counter at it as a spell, are priced at
	// LethalClockFloor times min(1, chance / OneDrawWinShare). Needs
	// DrainLoopLethal. Off (the baseline and
	// `heuristic-without:OneDrawFromLoop`) a lone Sanguine Bond is an
	// enchantment of no special worth, whatever the bot has seen.
	OneDrawFromLoop bool
	// OneDrawReadsKnownTop has the one-draw estimates (oneDrawLethalChance,
	// oneDrawPumpChance, oneDrawLoopChance) read an opponent's next draw
	// when its view shows it: the one library card marked LibraryTop, the
	// top that CR 401.5's standing visibility shows this seat
	// (known_top_draw.go, #9263, ADR 0247 amendment 6). A top that finishes
	// the swing or the loop counts as a card seen in hand; one that does
	// not leaves the unseen hand alone to find it. Off (DefaultConfig, the
	// baseline and `heuristic-with:OneDrawReadsKnownTop` to try it), that
	// draw is a base-rate card like any other, as before. Off by default
	// until the owner rules on #9263's question (1).
	OneDrawReadsKnownTop bool
	// OneDrawWinShare is the chance of completing a win by the next turn
	// that OneDrawFromLoop prices at the full lethal-threat level.
	OneDrawWinShare float64
	// PriceAltWins reads a card's declared alternate win
	// (Purpose.WinsGame, alt_win.go, #8277): removal at an opposing
	// permanent whose win holds now is priced at least AltWinMetFloor
	// times LethalClockFloor, and one a step away at least
	// LethalClockFloor; a counter at an opposing spell whose win holds
	// as it enters (Thassa's Oracle on a small library, a second
	// Approach of the Second Sun) or one step from it, the same. Off (the
	// baseline and `heuristic-without:PriceAltWins`) an opponent's
	// Felidar Sovereign at 44 life is priced as a 4/6.
	PriceAltWins bool
	// AltWinNearShare is how far from its threshold an alternate win is
	// still "one step away", as a share of the threshold, at least 1:
	// 0.1 is Felidar Sovereign at 36 life, Simic Ascendancy at 18.
	AltWinNearShare float64
	// AltWinMetFloor is the removal and counter floor of an alternate
	// win that holds now, in LethalClockFloors: it wins at its
	// controller's next check against every seat, not only the bot.
	AltWinMetFloor float64
	// SweepStopsNextKill gives a cast sweep LethalBonus at
	// Weights.DangerLife or less when the creatures it removes are what
	// makes the next opponent's lethal attack lethal (sweep_stops_kill.go,
	// #8077, bot88). Off (the baseline and
	// `heuristic-without:SweepStopsNextKill`) a wipe at low life is priced
	// by the board it takes, as at any life.
	SweepStopsNextKill bool
	// ActivatedSweepStopsNextKill gives an activated sweep (Oblivion
	// Stone's wipe, a planeswalker's minus) SweepStopsNextKill's bonus,
	// as a cast one gets it (sweep_stops_kill.go, #8368, bot149). Off
	// (the baseline and `heuristic-without:ActivatedSweepStopsNextKill`)
	// only a cast sweep is priced by the lethal attack it stops.
	ActivatedSweepStopsNextKill bool
	// SweepKeepsDeclaredKill charges a sweep cast in the bot's own
	// combat, after its attack is declared and before damage,
	// LethalBonus for each seat the declared attack kills as the board
	// stands and no longer kills once the sweep's deaths are gone
	// (sweep_breaks_kill.go, #9876, data145). Off (the baseline and
	// `heuristic-without:SweepKeepsDeclaredKill`) such a sweep is priced
	// by the boards it takes alone.
	SweepKeepsDeclaredKill bool
	// SweepKeepsTeamKill charges a sweep at a team table that takes the
	// creatures the team's next swing needs to kill the last opposing
	// team (an emperor, or a player of a team that shares its life): its
	// sweepValue, when positive, plus LethalBonus (sweep_team_kill.go,
	// #10054). Off (the baseline and `heuristic-without:SweepKeepsTeamKill`)
	// such a sweep is priced by the boards it takes, at EmperorWeight for
	// an emperor's.
	SweepKeepsTeamKill bool
	// SweepStopsKillAnyLife lifts SweepStopsNextKill's DangerLife gate
	// (sweep_stops_kill.go, #9910, bot287): the bonus goes to a sweep
	// that stops the next lethal attack at any life that attack is
	// lethal to, since stopsNextKill already asks that. Off (the baseline
	// and `heuristic-without:SweepStopsKillAnyLife`), at 14 life against
	// 16 flying power, Cataclysmic Prospecting for 8 (−0.77) was held for
	// a commander cast and the bot died that round.
	SweepStopsKillAnyLife bool
	// SweepStopsKillKeepsBlockers reads each seat stopsNextKill passes
	// before the first killing one against the blockers a sweep leaves
	// (sweep_kill_blockers.go, #10079, judged134): a sweep that takes the
	// bot's own blockers and opens an earlier seat's kill stops nothing.
	// Off (the baseline and
	// `heuristic-without:SweepStopsKillKeepsBlockers`), at 8 life
	// Starstorm for 8 took the bot's two chump blockers to stop a later
	// seat's swing, and the next seat's 9/9 eliminated it.
	SweepStopsKillKeepsBlockers bool
	// DrainBeforeSwing starts a drain kill from the fodder's deaths
	// alone (creatures with no drain row, not the commander) when it
	// kills at least one seat and as many as the all-in swing alone,
	// rather than only when it kills more (death_drain.go,
	// fodderDrainKill, #6724). On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-swingbeforedrain`.
	DrainBeforeSwing bool
	// DrainWinsNow sacrifices to a free outlet at any priority window,
	// not only in the bot's empty-stack main phase, when the deaths
	// drain out every opponent left, counting the creature tokens those
	// deaths make and the counters they add (Elenda, the Dusk Rose:
	// drain_win.go, #6610). On in DefaultConfig; off in BaselineConfig
	// and the arena's `heuristic-without:DrainWinsNow`.
	DrainWinsNow bool
	// DrainWinCountsStack, with DrainWinsNow, makes no drain-win
	// sacrifice while the bot's own death drains on the stack, or waiting
	// to go on it, already drain out every opponent left
	// (drain_win_stack.go, #10358). Before, each window counted from the
	// life totals as they stood, so the bot kept sacrificing into a stack
	// that had already won: Wurmcoil Engine and its commander in seed
	// 19100100. On in DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-without:DrainWinCountsStack`.
	DrainWinCountsStack bool

	DamageByKills bool
	// KillReadsAbilityThreat adds, to a blocker a division of the bot's
	// combat damage kills, part of the best permanent of the bot's its own
	// activated ability could destroy (kill_ability_threat.go, #7641). Off
	// (the baseline) Cathar Commando is worth no more than another 3/1.
	KillReadsAbilityThreat bool
	// PriceKillDrains charges a kill of one opposing creature (a removal
	// or damage pick, a fight, a trigger's ping) what the opponents'
	// declared death drains take from the bot when it dies, and refuses
	// the pick when that is the bot's life (kill_drains.go, #6917): #6712's
	// sweep price for one death. Off, the arena's `heuristic-nokilldrains`,
	// a kill is priced as before. On in DefaultConfig; off in
	// BaselineConfig.
	PriceKillDrains bool
	// ReserveYieldsToWalkerKill lets the attack reserve's last body attack
	// an opponent's planeswalker it certainly kills
	// (attack_reserve_walker.go, #7284, #3615 judged32): its power is the
	// planeswalker's whole loyalty, nothing untapped there could block it,
	// and no opponent comes close to killing the bot without it at home.
	// Needs AttackKeepsBlockers. At 11 life Malcolm, the bot's only
	// creature, left Elspeth, Sun's Champion alive on 1 loyalty behind a
	// tapped board. Off (the baseline and the arena's
	// `heuristic-reserveoverwalkerkill`) the reserve comes first.
	ReserveYieldsToWalkerKill bool
	// KillPricesManaCreatures adds a mana creature's mana to the price
	// of killing it in a fight (kill_mana_creature.go,
	// #6763): a fight took a tapped 1/1 Thopter over Palladium Myr. On
	// in DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-nokillmana`.
	KillPricesManaCreatures bool
	// MarginAtAnswerableKill sends the spare attackers of a swing at the
	// seat it already kills, for margin, when that seat has open mana and
	// a card in hand and less damage to spare than one attacker carries
	// (lethal_push.go, #6970). Off, the arena's `heuristic-nokillmargin`,
	// they are priced on their own and may go at another seat. On in
	// DefaultConfig; off in BaselineConfig.
	MarginAtAnswerableKill bool
	// AttackReadsSeenFog reads no all-in swing at a seat as a kill when
	// the bot's seat has been shown a fog in that seat's hand (Holy Day,
	// Moment's Peace, Teferi's Protection: a spell that prevents combat
	// damage) that its open mana pays for at instant speed (seen_fog.go,
	// #9262). Off (the baseline and `heuristic-without:AttackReadsSeenFog`)
	// a seen fog is one more unseen card.
	AttackReadsSeenFog bool
	// RaceReadsSeenFog has the two-turn race count no damage this turn at
	// a seat whose hand the bot has seen a castable fog in (seen_fog.go's
	// seenFog, #9457): NOW is zero, nobody dies blocking, and the race has
	// to kill on NEXT alone past the defender's whole board. Off (the
	// baseline and `heuristic-without:RaceReadsSeenFog`) the race banks
	// this turn's damage into the fog.
	RaceReadsSeenFog bool
	// AttackReadsSeenRemoval prices an all-in swing at a seat without the
	// attackers that seat's seen instant removal takes out of it
	// (seen_attack.go, #9457): a Swords to Plowshares or a Lightning Bolt
	// the bot has seen in that hand, with its mana open, takes the biggest
	// attacker it can hit out of the kill. Off (the baseline and
	// `heuristic-without:AttackReadsSeenRemoval`) every attacker counts.
	AttackReadsSeenRemoval bool
	// AttackPlansReadSeenRemoval has the two-turn race, the attrition
	// search's first exchange and the wide swing read a seat's seen
	// instant removal too (seen_attack.go, #9967): the attackers it takes
	// connect for nothing and are not home for the crack-back. Off (the
	// baseline and `heuristic-without:AttackPlansReadSeenRemoval`) every
	// attacker counts.
	AttackPlansReadSeenRemoval bool
	// AttackPriceReadsSeenFog prices an ordinary attack at a seat whose
	// hand the bot has seen a castable fog in as damage that never lands
	// (seen_fog_attack.go, #9967): no gain from the damage or from what
	// rides on it connecting, its cost at home still counted, and no wide
	// swing at that seat. Off (the baseline and
	// `heuristic-without:AttackPriceReadsSeenFog`) the attack is priced as
	// connecting.
	AttackPriceReadsSeenFog bool
	// AttackReadsSeenFlash counts a flash creature the bot has seen in a
	// seat's hand, with that seat's open mana paying for it, as one more
	// blocker for the all-in kill and the two-turn race at that seat
	// (seen_attack.go, #9457). Off (the baseline and
	// `heuristic-without:AttackReadsSeenFlash`) the defender blocks with
	// the battlefield only.
	AttackReadsSeenFlash bool
	// OwedJoinsKill sends an attacker a requirement forces into combat
	// (Goblin Rabblemaster's Goblins) at a seat the bot has already
	// declared a killing swing at, before the seat its ordinary price
	// prefers (attack_open_seat.go's killUnderway, #7176). On
	// in DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-owedelsewhere`.
	OwedJoinsKill bool
	// WideFindsGangKill lets AttackWide's model of the defender block an
	// attacker it leaves unblocked with a gang of the blockers still free
	// that kills it, as RaceFindsGangKill's does (attack_wide_gang.go):
	// two first-strike Golems that kill Yuma, Proud Protector for nothing.
	// On in DefaultConfig; off (the baseline and
	// `heuristic-without:WideFindsGangKill`) one blocker answers one
	// attacker.
	WideFindsGangKill bool
	// WideGangBeforeBlocks lets that model also make its gangs that lose
	// no blocker before its one-to-one blocks, and keep whichever answer
	// gains the defender more (attack_wide_regang.go, #8497): a 2/2 first
	// striker put in front of a 1/3 for one point of damage no longer
	// stops the gang that kills Bello, the commander. Needs WideFindsGangKill. On in DefaultConfig;
	// off (the baseline and `heuristic-without:WideGangBeforeBlocks`) the
	// one-to-one blocks always go first.
	WideGangBeforeBlocks bool
	// GangWithoutSurvivor lets WideFindsGangKill's model of the defender
	// block an attacker with a gang in which every blocker dies to it
	// alone: three 2/2 tokens on a 2/4 commander, one of them lost
	// (gang_without_survivor.go, #9786). The race's model is unchanged.
	// On in DefaultConfig; off (the baseline and
	// `heuristic-without:GangWithoutSurvivor`) a gang needs a blocker that
	// lives through the attacker's damage.
	GangWithoutSurvivor bool
	// AssignSeparateKills declares the attackers no blocker can stop as
	// the assignment that kills the most seats this turn, when that is two
	// or more (lethal_assign.go, #3615 judged99): three flying Demons of 29,
	// 28 and 25 power go at seats on 29, 27 and 20, not the 29 at the seat
	// on 27 first. On in DefaultConfig; off (the baseline and
	// `heuristic-without:AssignSeparateKills`) each attacker is priced
	// alone.
	AssignSeparateKills bool
	// AttackCopyKill sends a creature whose attack trigger makes a token
	// copy (Satya, Aetherflux Genius) when the copy's entry deals its power
	// to any target and that kills an opponent (Pyrogoyf's 6 at a seat on
	// 3): attack_copy_kill.go, #7381. Off in BaselineConfig.
	AttackCopyKill bool
	// AttackTowardKill adds NextKillBonus, shared by the gap each
	// attacker closes, to an attack nothing at its seat can block when
	// the attacks on offer bring that seat within what the bot can deal
	// it on its next turn, by life, poison or one commander's damage
	// (attack_next_kill.go, #6609). On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-nonextkill`.
	AttackTowardKill bool
	// NextKillBonus is what setting up next turn's kill is worth.
	NextKillBonus float64
	// CastSetsUpKill adds SetUpKillBonus to a creature cast in the bot's
	// own main phase that turns its next swing (nextSwing, killTracks:
	// life, poison or commander damage, past the seat's best blocks) from
	// short of a live opponent to lethal (set_up_kill_cast.go, #9879: a
	// 5/5 was cast over the 2/2 flier that killed a seat on 4 past its
	// three ground blockers). A board that already kills that seat, or a
	// body that kills nobody more, gets nothing. On in DefaultConfig; off
	// in BaselineConfig and the arena's `heuristic-without:CastSetsUpKill`.
	CastSetsUpKill bool
	// SetUpKillBonus is what such a cast adds.
	SetUpKillBonus float64
	// NextKillFirst keeps NextKillBonus off a seat that an opponent taking
	// a turn before the bot's next can already finish once this attack
	// lands: that kill is the other seat's, not the bot's
	// (attack_next_kill_first.go, #9813). On in DefaultConfig; off in
	// BaselineConfig and `heuristic-without:NextKillFirst`.
	NextKillFirst bool
	// CommanderTrackFocus keeps the bot's commander hitting the open seat
	// that already carries its damage: the attacker's focus bonus goes to
	// the open seat needing the fewest of its hits, and a hit at a seat
	// with its damage earns NextKillBonus by the share of the hits it
	// saves (commander_track.go, #8551). Off (the baseline and
	// `heuristic-without:CommanderTrackFocus`) the seat is the threat
	// weighting's and the table focus's.
	CommanderTrackFocus bool
	// CommanderTrackHits is the most hits a seat can still need for the
	// commander's track there to count: a commander further from the kill
	// than this has no commander-damage plan to keep.
	CommanderTrackHits int
	// CommanderTrackThreat is how close the track seat's threat scale must
	// be to the focus seat's (as a share of it) for the focus to move.
	CommanderTrackThreat float64
	// SwingAtLethalBurn swings at an opponent whose token makers and
	// creature-enter damage kill the bot next turn, when the swing kills
	// that opponent or makes it block with the creatures the tokens are
	// counted by (attack_enter_burn.go, #7640). On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-without:SwingAtLethalBurn`.
	SwingAtLethalBurn bool
	// LethalBonus is the value of a line that would finish a seat
	// outright — an alpha strike the defender cannot absorb, or a
	// spell pointed at a player already inside FinishLife.
	LethalBonus float64
	// FinishLife is the life total at or below which the bot treats
	// "point something at that player" as a kill attempt.
	FinishLife int
	// StarSparesAllyFace, with StarAware, pays neither LethalBonus nor
	// the danger premium for damage or life loss aimed at a Star ally of
	// convenience, and plans no ping kill at one (star_ally_face.go,
	// #9869): taking that ally out wins the bot nothing. A racing ally
	// and every other table are unchanged. On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-without:StarSparesAllyFace`.
	StarSparesAllyFace bool
	// PriceTapXHits prices Myr Battlesphere's "tap X untapped Myr you
	// control" attack pick by the damage and power each tapped Myr adds,
	// less the blocker it costs (tap_x_hit.go, #7365). Off (the baseline and
	// the arena's `heuristic-tapxflat`) every answer is the flat 0.50 and
	// the bot taps none.
	PriceTapXHits bool
	// KillCountsStandingGrants makes a permanent whose static row pumps
	// the bot's team a piece of the kill search (standing_grants.go,
	// #6724): Echoing Assault's "Creature tokens you control have
	// menace", Archetype of Imagination, an anthem. Off (the baseline)
	// only a declared team pump (Overrun, Craterhoof) is read.
	KillCountsStandingGrants bool
	// LethalSwingAimsAtGrant (#10081, grant_swing_pick.go): in an
	// opponent's turn before its attackers are declared, when the creatures
	// that seat could attack with kill the bot and the removal card's pick
	// leaves them lethal, the card goes at the permanent whose keyword
	// grants (Archetype of Imagination's flying) reach that swing, when the
	// swing without it and the keywords only it gives lets less through.
	// Off (the baseline and `heuristic-without:LethalSwingAimsAtGrant`) the
	// pick is the decision's.
	LethalSwingAimsAtGrant bool
	// KillLineTracks lets the kill search count a kill by poison or
	// commander damage (kill_line_tracks.go, #6724): Overrun on an infect
	// creature at an open seat. Off (the baseline) only a life total
	// brought to zero is a kill there.
	KillLineTracks bool
}

// lethalDefaults sets the shipped values.
func lethalDefaults(c *LethalConfig) {
	c.DamageByLethality = true
	c.SweepFinishesDamage = true
	c.PunisherKill = true
	c.PunisherSureCrack = true
	c.PunisherPushCut = true
	c.PushReadsPunisherGain = true
	// #6594: Overrun and Craterhoof are priced by the kill they make.
	c.PriceFinishers = true
	// #7697: a team pump is priced once it is paid for.
	c.FinishersCountPayment = true
	c.PriceKickedDamage = true
	// #6610: a kill this turn across several cards and combat.
	c.SearchLethal = true
	// #7121: the swing at a taxed seat is what the mana pays for.
	c.KillPaysAttackTax = true
	c.PingKills = true
	// #7362: no counter pings at a player short of a kill.
	c.PingsKeepTheBody = true
	// #6610: an activation whose declared loss kills is taken first.
	c.ActivationKills = true
	// #6610: and when the same row, paid again, kills.
	c.RepeatedActivationKills = true
	// #6638: Torbran's bonus counts in the swing and the kill.
	c.DamageAmplifiers = true
	// #10229: a trampler's overflow is doubled, not its power.
	c.TrampleAssignsBeforeAmps = true
	// #6610: Taunt from the Rampart opens a kill.
	c.CantBlockSpells = true
	// #6699: removing a blocker opens a kill.
	c.KillRemovesBlockers = true
	c.KillCountsRemovalLife = true
	c.KillPicksBestTarget = true
	// #7736: Swiftfoot Boots hastes the Kami that makes the kill.
	c.KillEquipsHaste = true
	// #10434: Greaves moved off a sick creature leaves it sick.
	c.KillEquipMoveUnhastes = true
	// #6724: Reality Shift's manifest blocks in its place.
	c.KillCountsFaceDown = true
	// #6724: the swing that kills goes before a sweep.
	c.SweepAfterKill = true
	// #8117: and the creatures a sweep removes attack before it.
	c.SwingBeforeSweep = true
	// #7738: a Hangarback's Thopters block the swing the sweep left.
	c.SweepAfterKillTokens = true
	// #9042: Nevinyrral's Disk waits for the swing that kills, too.
	c.SweepAfterKillActivated = true
	// #7715: removing Aurelia opens Valgavoth's commander hit.
	c.OpensCommanderTrack = true
	// judged159: but not for a commander the reserve keeps home.
	c.OpenedTrackMeetsReserve = true
	// #6610: a kill line's own wipe goes last.
	c.KillWipeLast = true
	// #10083: a kill that leaves the game going yields to a bigger wipe.
	c.KillYieldsToWipe = true
	// #6610: a forced draw's punishers, a blocked team's reflected
	// damage, and the seat an attack-count trigger kills.
	c.ForcedDrawKills = true
	c.SpellKillFirst = true
	c.ReflectedDamageKills = true
	// judged106: a blocked attacker's death drains count in the swing.
	c.AttackDeathDrainKills = true
	// #7631: an instant past the kill stays in hand.
	c.KillKeepsSpareInstants = true
	// #6724: so does a cast that adds nothing to it.
	c.DevelopAfterKill = true
	// #7576: but a kill piece on offer is cast before combat.
	c.DeferCastsKillPiece = true
	// #7576: tokens entering under Purphoros count toward the kill.
	c.KillCountsEnterTokens = true
	// #7210: and so does a spend that leaves the attack tax unpaid.
	c.HoldTaxedKillMana = true
	// #7210: heads-up, though the swing does not kill, when it is
	// worth more than the spend.
	c.HoldTaxedSwingMana = true
	// #6724: and the land drop goes before a kill line's cast.
	c.LandBeforeKill = true
	// #7058: and its activated team pumps its open mana pays for.
	c.ActivatedPumpsInKill = true
	// #9101: and a creature's own pump, both sides of the race.
	c.ActivatedSelfPumps = true
	// #6728, #6726: the all-in push.
	c.KillTracksNow = true
	// #6723: Adeline's Humans count toward an all-in kill.
	c.AttackTokensInKill = true
	// #7205: and so do an attacker's own.
	c.SelfAttackTokensInKill = true
	c.PushByKill = true
	c.LethalClockFloor = lethalClockFloor
	// #6771: a commander whose hit takes the bot's last life.
	c.LethalHitByLife = true
	// #6660: a commander that makes its seat's swing lethal.
	c.CommanderSwingLethal = true
	// #8587: and any creature that makes a swing lethal, now or one
	// card short, from public information.
	c.OneDrawFromLethal = true
	c.OneDrawLethalShare = oneDrawLethalShare
	// #8923: and on the commander-damage and poison tracks.
	c.OneDrawFromTrackLethal = true
	// #6773: the least power that makes the kill.
	c.PushLeastPower = true
	c.PushOverkill = 0.05
	// judged38: the overkill charge never sinks a kill below a pass.
	c.PushOverkillCapped = true
	// #8500: and the fodder for the kill is the least power.
	c.PushSparesPower = true
	// #8733: and the creatures the kill doesn't need stay home.
	c.PushSparesHome = true
	// #3615: one all-in kill at a time, and no overkill.
	c.TrimLethalPush = true
	// look25: and a kill that leaves a lifelink blocker nothing to block.
	c.PushStarvesLifelink = true
	// #8011: an assembled Sanguine Bond loop is the game.
	c.DrainLoopLethal = true
	// #8587: and one piece from it, from public information.
	c.OneDrawFromLoop = true
	c.OneDrawWinShare = oneDrawWinShare
	// #8277: a Felidar Sovereign at 40 life wins at the next upkeep.
	c.PriceAltWins = true
	c.AltWinNearShare = altWinNearShare
	c.AltWinMetFloor = altWinMetFloor
	// #8077: at low life, the wipe that stops the next lethal attack.
	c.SweepStopsNextKill = true
	// #8368: and an activated one.
	c.ActivatedSweepStopsNextKill = true
	// #9876: and no sweep in its own combat that undoes its declared kill.
	c.SweepKeepsDeclaredKill = true
	c.SweepKeepsTeamKill = true
	// #9910: at any life the attack it stops is lethal to.
	c.SweepStopsKillAnyLife = true
	// #10079: and not one that opens an earlier seat's kill.
	c.SweepStopsKillKeepsBlockers = true
	// #6724: a fodder drain kill comes before the swing.
	c.DrainBeforeSwing = true
	// #6610: a drain that wins the game starts at any window.
	c.DrainWinsNow = true
	// #10358: and waits while the stack's drains already win.
	c.DrainWinCountsStack = true
	c.DamageByKills = true
	// #7641: combat choices read the opposing board.
	c.KillReadsAbilityThreat = true
	// #6917: a kill pays the death drains it sets off.
	c.PriceKillDrains = true
	// #7284: but not over a certain planeswalker kill.
	c.ReserveYieldsToWalkerKill = true
	// #6763: a kill takes a mana creature's mana too.
	c.KillPricesManaCreatures = true
	// #6970: an answerable kill keeps its spare attackers.
	c.MarginAtAnswerableKill = true
	// #9262: no kill swings into a fog the bot has seen.
	c.AttackReadsSeenFog = true
	// #9457: nor does the race bank damage into one, and the kill reads
	// seen removal and a seen flash blocker.
	c.RaceReadsSeenFog = true
	c.AttackReadsSeenRemoval = true
	// #9967: and so do the race, attrition and the wide swing.
	c.AttackPlansReadSeenRemoval = true
	// #9967: and so does the ordinary attack price, at a seen fog.
	c.AttackPriceReadsSeenFog = true
	c.AttackReadsSeenFlash = true
	// #7186: a duel's face burn waits for reach.
	c.DuelFaceBurnReach = true
	// #8055: and its opening removal takes the mana creature.
	c.DuelOpeningDorkKill = true
	// #7150: an equip that frees an attacker from a kill, and a counter
	// moved to where it grows.
	c.EquipSplitsKill = true
	// #7150: a double striker's kill is counted when the push is trimmed.
	c.TrimCountsLethalCombat = true
	// look25: and the bot's own Kalonian Hydra doubling in the swing.
	c.OwnAttackDoubling = true
	c.SacrificeKills = true
	// #6719: a commander two or three hits from killing the bot is priced
	// nearer its full value.
	c.PriceCommanderClock = true
	c.OwedJoinsKill = true
	// attack_wide_gang.go: and the defender's gang blocks.
	c.WideFindsGangKill = true
	// #8497: and makes them before a cheap one-to-one block.
	c.WideGangBeforeBlocks = true
	// data143: and gangs whose every member dies to the attacker alone.
	c.GangWithoutSurvivor = true
	c.AssignSeparateKills = true
	// #7381: an attack trigger's token copy whose entry kills a seat.
	c.AttackCopyKill = true
	c.SwingAtLethalBurn = true
	// #6609: damage that sets up next turn's kill.
	c.AttackTowardKill = true
	c.NextKillBonus = 3.0
	// #9879: and the creature cast that completes it.
	c.CastSetsUpKill = true
	c.SetUpKillBonus = 6.0
	// #9813: and not a kill another seat takes first.
	c.NextKillFirst = true
	// #8551: the commander keeps hitting the seat with its damage.
	c.CommanderTrackFocus = true
	c.CommanderTrackHits = 6
	c.CommanderTrackThreat = 0.75
	c.LethalBonus = 25.00
	c.FinishLife = 3
	// #9869: no finishing premium at a Star ally of convenience.
	c.StarSparesAllyFace = true
	// #7365: Myr Battlesphere taps its Myr for the damage.
	c.PriceTapXHits = true
	// #6724: an enchantment that gives the team menace makes the kill.
	c.KillCountsStandingGrants = true
	c.LethalSwingAimsAtGrant = true
	// #6724: Overrun on an infect creature is a kill.
	c.KillLineTracks = true
}

// lethalBaseline turns off what BaselineConfig leaves out.
func lethalBaseline(c *LethalConfig) {
	c.DamageByLethality = false
	c.SweepFinishesDamage = false
	c.OwedJoinsKill = false
	c.WideFindsGangKill = false
	c.WideGangBeforeBlocks = false
	c.GangWithoutSurvivor = false
	c.AssignSeparateKills = false
	c.AttackCopyKill = false
	c.SwingAtLethalBurn = false
	c.AttackTowardKill = false
	c.CastSetsUpKill = false
	c.NextKillFirst = false
	c.CommanderTrackFocus = false
	c.PunisherKill = false
	c.PunisherPushCut = false
	c.PushReadsPunisherGain = false
	c.PriceFinishers = false
	// #7697: a team pump counted the creatures that paid for it.
	c.FinishersCountPayment = false
	c.PriceKickedDamage = false
	c.SearchLethal = false
	c.KillPaysAttackTax = false
	c.PingKills = false
	c.PingsKeepTheBody = false
	c.ActivationKills = false
	c.RepeatedActivationKills = false
	c.DamageAmplifiers = false
	c.TrampleAssignsBeforeAmps = false
	c.CantBlockSpells = false
	c.KillRemovesBlockers = false
	c.KillCountsRemovalLife = false
	c.KillPicksBestTarget = false
	c.KillEquipsHaste = false
	c.KillEquipMoveUnhastes = false
	c.KillCountsFaceDown = false
	c.SweepAfterKill = false
	c.SwingBeforeSweep = false
	c.SweepAfterKillTokens = false
	c.SweepAfterKillActivated = false
	c.OpensCommanderTrack = false
	c.OpenedTrackMeetsReserve = false
	c.KillWipeLast = false
	c.KillYieldsToWipe = false
	c.ForcedDrawKills = false
	c.SpellKillFirst = false
	c.ReflectedDamageKills = false
	c.AttackDeathDrainKills = false
	c.KillKeepsSpareInstants = false
	c.DevelopAfterKill = false
	c.DeferCastsKillPiece = false
	c.KillCountsEnterTokens = false
	c.HoldTaxedKillMana = false
	c.HoldTaxedSwingMana = false
	c.LandBeforeKill = false
	c.ActivatedPumpsInKill = false
	c.ActivatedSelfPumps = false
	c.KillTracksNow = false
	c.AttackTokensInKill = false
	c.SelfAttackTokensInKill = false
	c.PushByKill = false
	c.LethalHitByLife = false
	c.CommanderSwingLethal = false
	c.OneDrawFromLethal = false
	c.OneDrawLethalShare = 0
	c.OneDrawFromTrackLethal = false
	c.TrimLethalPush = false
	c.PushStarvesLifelink = false
	c.PushLeastPower = false
	c.PushOverkill = 0
	c.PushOverkillCapped = false
	c.PushSparesPower = false
	c.PushSparesHome = false
	c.DrainLoopLethal = false
	c.OneDrawFromLoop = false
	c.OneDrawWinShare = 0
	c.PriceAltWins = false
	c.AltWinNearShare = 0
	c.AltWinMetFloor = 0
	c.SweepStopsNextKill = false
	c.ActivatedSweepStopsNextKill = false
	c.SweepKeepsDeclaredKill = false
	c.SweepKeepsTeamKill = false
	c.SweepStopsKillAnyLife = false
	c.SweepStopsKillKeepsBlockers = false
	c.DrainBeforeSwing = false
	c.DrainWinsNow = false
	c.DrainWinCountsStack = false
	c.DamageByKills = false
	c.KillReadsAbilityThreat = false
	c.PriceKillDrains = false
	c.ReserveYieldsToWalkerKill = false
	c.KillPricesManaCreatures = false
	c.MarginAtAnswerableKill = false
	c.AttackReadsSeenFog = false
	c.RaceReadsSeenFog = false
	c.AttackReadsSeenRemoval = false
	c.AttackPlansReadSeenRemoval = false
	c.AttackPriceReadsSeenFog = false
	c.AttackReadsSeenFlash = false
	c.DuelFaceBurnReach = false
	c.DuelOpeningDorkKill = false
	c.EquipSplitsKill = false
	c.TrimCountsLethalCombat = false
	c.OwnAttackDoubling = false
	c.SacrificeKills = false
	c.PriceCommanderClock = false
	c.PriceTapXHits = false
	c.KillCountsStandingGrants = false
	c.LethalSwingAimsAtGrant = false
	c.KillLineTracks = false
	c.StarSparesAllyFace = false
}
