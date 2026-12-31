package heuristic

// AnswerConfig holds the switches and numbers for removal, damage,
// sweeps, edicts, fights, bounce and theft. Config embeds it.
type AnswerConfig struct {
	// HoldInstantRemoval keeps an instant that removes an opposing
	// creature for an opponent's turn when casting it now clears no
	// blocker for this turn's attack (hold_removal.go, #6596): it waits
	// for the end step before the bot's turn, an attack at the bot, or
	// something on the stack. On in DefaultConfig; off in BaselineConfig
	// and the arena's `heuristic-noholdremoval`.
	HoldInstantRemoval bool
	// OwnRemovalKeepsNoProxy prices a spell whose every pick is removal at
	// the bot's own permanent without the mana-value proxy (own_removal.go,
	// #7631: Commit at its own Arcane Signet, +3.80). On in DefaultConfig;
	// off in BaselineConfig and the arena's
	// `heuristic-without:OwnRemovalKeepsNoProxy`.
	OwnRemovalKeepsNoProxy bool
	// OpenedAttackMeetsReturn weighs the attack a held removal's pick opens
	// with the creature the removal gives the pick's controller untapped
	// (opened_attack_return.go, #7631: Beast Within's 3/3 blocks where
	// Master of Death would have). On in DefaultConfig; off in
	// BaselineConfig and the arena's
	// `heuristic-without:OpenedAttackMeetsReturn`.
	OpenedAttackMeetsReturn bool
	// UpToRemovalNeedsPick prices a spell that only removes its "up to"
	// targets, cast at none, without the mana-value proxy
	// (up_to_removal.go, #7631: Unexplained Absence at nothing, +1.20). On
	// in DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-without:UpToRemovalNeedsPick`.
	UpToRemovalNeedsPick bool
	// RestrictRowStopsCombat prices an opposing pick of a "can't attack or
	// block this turn" row by the block or the attack it stops
	// (restrict_rows.go, #9466: Endbringer), not as removal. On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-without:RestrictRowStopsCombat`.
	RestrictRowStopsCombat bool
	// PriceTapSpells prices the picks of a spell that only taps its targets
	// by the block or the attack the tap stops (tap_spells.go, #9479:
	// Pressure Point), not as removal. Off in DefaultConfig and
	// BaselineConfig: measured head to head it lost, 37 of 96 games
	// (docs/bot-measurements/9479-a-tap-spell-is-worth-the-attack-it-stops.md).
	// `heuristic-with:PriceTapSpells` plays it.
	PriceTapSpells bool
	// TargetsPriceLifespan prices an opposing permanent with vanishing or
	// fading, as a target, by the turns its counters leave it
	// (lifespan_target.go, #9465: Ugin, the Ineffable's -3 at a Deep Forest
	// Hermit about to go). On in DefaultConfig; off in BaselineConfig and
	// the arena's `heuristic-without:TargetsPriceLifespan`.
	TargetsPriceLifespan bool
	// OwnPickKeepsHold holds a removal instant that also names a permanent
	// of the bot's own it could have left out as long as the same cast
	// without it, and counts the face-down 2/2 a removal gives back for the
	// bot's own creature (own_pick_hold.go, #9467: Unexplained Absence at
	// its own Swiftfoot Boots and Esix, while Esix alone was held). On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-without:OwnPickKeepsHold`.
	OwnPickKeepsHold bool
	// WeakPickKeepsCard keeps a removal card in hand in the bot's own turn
	// when the only pick free to go now is a noncreature permanent worth no
	// more than holdRemovalShare of the card's best held pick (held_pick.go,
	// #7631: Abrade at Commander's Sphere, +1.20, let it go at Archivist of
	// Oghma, +2.62). KeepBestPick still casts the card at its best pick
	// when the free pick is worth more, or the best one is a real threat
	// (KeepAnswerThreat). On in DefaultConfig; off in
	// BaselineConfig and the arena's
	// `heuristic-without:WeakPickKeepsCard`.
	WeakPickKeepsCard bool
	// LeftoverKeepsAnswers keeps a cast that aims removal at an opposing
	// permanent off the leftover-mana bar (leftover_answers.go, #6696):
	// the mana empties, the card keeps. Not while an opponent's item is on
	// the stack or the pick is in combat with the bot. On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-leftoveranswers`.
	LeftoverKeepsAnswers bool
	// LeftoverReadsBareModes reads a chosen mode that declares no purpose
	// of its own with the card's when LeftoverKeepsAnswers asks whether a
	// pick is removal (leftover_answers.go, #8612), as
	// KeepAnswersReadBareModes does for keepsAnswer. Off (BaselineConfig
	// and `heuristic-without:LeftoverReadsBareModes`) Prismari Command's
	// "Destroy target artifact." at a Mind Stone went on the leftover bar.
	LeftoverReadsBareModes bool
	// LeftoverKeepsWipes keeps a cast whose purpose is a sweep off the
	// leftover-mana bar too (leftover_wipes.go, #9933): a wipe spends the
	// card as well as the mana, and the card keeps. Not while an
	// opponent's item is on the stack. Off (BaselineConfig and
	// `heuristic-without:LeftoverKeepsWipes`) Toxic Deluge went at X=5 on
	// turn 4 for a 1/1, a morph and a commander at +0.10.
	LeftoverKeepsWipes bool
	// SweepWaitsForMyUntap holds an instant-speed sweep that takes an
	// opposing permanent (an overloaded Cyclonic Rift, Evacuation) for
	// the end step before the bot's turn, its mana kept open, unless a
	// creature it takes is in combat with the bot or, before the bot's
	// attack, it opens a lethal swing (sweep_hold.go, #9818). Off
	// (BaselineConfig and `heuristic-without:SweepWaitsForMyUntap`) the
	// Rift went in the bot's own first main phase, tapping out.
	SweepWaitsForMyUntap bool
	// SweepHoldsMinorAttacks narrows SweepWaitsForMyUntap's combat
	// release in an opponent's turn to a significant attack: the combat
	// damage the sweep stops is SweepAttackLifeShare of the bot's life or
	// more, the attack is lethal, or it would remove one of the bot's
	// planeswalkers or battles (sweep_hold.go, the owner's #9818 decision
	// (b)). Off, any attack by a creature the sweep takes let it go.
	SweepHoldsMinorAttacks bool
	// SweepAttackLifeShare is that share of the bot's life.
	SweepAttackLifeShare float64
	// SweepReleasesWhileCountersTapped lets a held instant sweep go in an
	// end step while every opponent that could counter it is tapped out
	// and the next seat to take a turn is one of them (sweep_hold.go, the
	// owner's #9818 decision (a)). Off, it waits for the end step before
	// the bot's turn whoever has blue open then.
	SweepReleasesWhileCountersTapped bool
	// SweepOwnCombatNeedsBlocker narrows SweepWaitsForMyUntap's release
	// in the bot's own combat (#10320, sweep_hold.go): before blocks the
	// sweep goes only when it takes an untapped creature that could block
	// one of the bot's attackers. After that the combat clause (a
	// creature it takes is blocking) and the kill it opens still let it
	// go. Off, every step of the bot's own combat after its attackers are
	// declared let it go: an overloaded Rift at a seat with no untapped
	// creature (seed 44440302).
	SweepOwnCombatNeedsBlocker bool
	// SweepSparesOwnAttackers keeps an instant sweep that takes the bot's
	// own declared attackers for the opponents' combat
	// (sweep_own_attackers.go, #10401: Evacuation cast in the bot's own
	// declare-attackers step after it attacked). A blocker counts for
	// SweepOwnCombatNeedsBlocker's release only if it could block an
	// attacker the sweep leaves in combat, and such a sweep gets no
	// SweepStopsNextKill bonus while nothing on the stack forces it. On
	// in DefaultConfig; off in BaselineConfig.
	SweepSparesOwnAttackers bool
	// KeepAnswers keeps the only instant answers in hand for a real
	// threat (keep_answers.go, #6626): an instant that removes an opposing
	// permanent priced below KeepAnswerThreat, shared among the instant
	// answers held, waits like held removal. WaitForMain also lets the
	// bot's upkeep kill a permanent whose row fires on its draw
	// (Sheoldred) before the draw step. On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-nokeepanswers`.
	KeepAnswers bool
	// KeepSorceryAnswers holds a targeted sorcery that removes an
	// opposing permanent to KeepAnswers' bar too, shared among the
	// instant and sorcery answers in hand (keep_sorcery.go, #8227,
	// bot120). Off (the baseline and
	// `heuristic-without:KeepSorceryAnswers`) only instants are kept.
	KeepSorceryAnswers bool
	// KeepOverloadAnswers holds the single-target cast of a card whose
	// overload declares a sweep (Cyclonic Rift, Vandalblast, Damn) to
	// KeepAnswers' whole bar, not a share of it (keep_overload.go, #8438,
	// bot165). Off (the baseline and
	// `heuristic-without:KeepOverloadAnswers`) the answers beside it share
	// the bar with it.
	KeepOverloadAnswers bool
	// RemovalDropsSpentRows prices a removal pick without the triggered
	// rows the view marks as spent (rowSpent: a "when this enters", cast or
	// turned-face-up trigger that has had its one chance), as blocks and
	// clamps already do (removal_spent_rows.go, #8444, bot165). Off (the
	// baseline and `heuristic-without:RemovalDropsSpentRows`) a spent row
	// adds RowTriggered to what removing its permanent is worth.
	RemovalDropsSpentRows bool
	// KeepAnswerThreat is the removal price a target needs for the bot's
	// only instant answer (keep_answers.go).
	KeepAnswerThreat float64
	// PriceEdictEngines prices a counter at an opponent's permanent
	// spell whose triggered rows make the bot sacrifice a creature for
	// each death on its caster's side (Grave Pact, Dictate of Erebos) by
	// the creatures those edicts take from the bot (edict_engine.go,
	// #6696). On in DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-noedictengines`.
	PriceEdictEngines bool
	// SalvageDoomedOwn prices removal with a declared return (Pongify,
	// Beast Within) at the bot's own permanent that an opponent's item
	// on the stack already removes at the return alone: the permanent is
	// lost either way, and resolving first leaves the bot the token and
	// the opponent's spell without its target (net_removal.go, #7206).
	// On in DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-nosalvage`.
	SalvageDoomedOwn bool
	// SalvageSkipsBounce keeps SalvageDoomedOwn off a nontoken permanent
	// that the stack only returns to its owner's hand (#10366,
	// salvage_bounce.go): the card is not lost, and Rapid Hybridization at
	// the bot's own Craterhoof Behemoth under Cyclonic Rift trades it for a
	// 3/3. Off (the baseline) a bounce dooms it as removal does.
	SalvageSkipsBounce bool
	// SalvageNetsDoomReturn prices SalvageDoomedOwn's salvage at its
	// return less what the dooming spell on the stack would give the bot
	// back: Pongify under Generous Gift swaps an Elephant for an Ape
	// (salvage_doom_return.go, data86). On in DefaultConfig; off in
	// BaselineConfig and `heuristic-without:SalvageNetsDoomReturn`.
	SalvageNetsDoomReturn bool
	// SalvageNetsAbilityReturn extends SalvageNetsDoomReturn to a
	// triggered or activated removal on the stack: its row's declared
	// return is read as a spell's is (salvage_doom_return.go, #9880:
	// Pongify at Gonti fizzled Amphin Mutineer's exile and its 4/3). On
	// in DefaultConfig; off in BaselineConfig and
	// `heuristic-without:SalvageNetsAbilityReturn`.
	SalvageNetsAbilityReturn bool
	// SalvageReadsOwnSalvage prices a removal pick of the bot's own
	// permanent at nothing while a spell of the bot's on the stack already
	// removes it with a declared return: Rapid Hybridization above the
	// bot's own Pongify at the same creature only fizzles the Pongify
	// (salvage_pending.go, #10085). On in DefaultConfig; off in
	// BaselineConfig and `heuristic-without:SalvageReadsOwnSalvage`.
	SalvageReadsOwnSalvage bool
	// OwnLossUntapped charges removal at the bot's own tapped land or rock
	// (a harmful pick, or one with a declared return) what the permanent is
	// worth untapped, since it untaps in the bot's next untap step and the
	// removal takes it for good: Beast Within at its own tapped Forest is
	// not half a land (net_removal.go, #7749). On in DefaultConfig; off in BaselineConfig
	// and `heuristic-without:OwnLossUntapped`.
	OwnLossUntapped bool
	// OpposingLossUntapped prices removal at an opponent's tapped land or
	// mana rock at what it is worth untapped (opposing_loss_untapped.go,
	// data70): it untaps in its controller's next untap step and the
	// removal takes it for good, so a tapped Sol Ring is not worth less
	// than a Wayfarer's Bauble. On in DefaultConfig; off in BaselineConfig
	// and `heuristic-without:OpposingLossUntapped`.
	OpposingLossUntapped bool
	// LaterActivationsKeepAnswer makes an instant-speed mana sink, and an
	// equip after combat, leave a held counterspell's or shield's mana in
	// the bot's own main phase: each can be made later (later_answer.go,
	// #6770). On in DefaultConfig; off in BaselineConfig.
	LaterActivationsKeepAnswer bool
	// LaterCardFlowKeepsAnswer extends that to an activation that taps its
	// source and only scries, surveils, draws or returns a card, which the
	// end step before the bot's turn makes as well (later_answer.go, #6770).
	// On in DefaultConfig; off in BaselineConfig.
	LaterCardFlowKeepsAnswer bool
	// ActivationsKeepAnswer makes an activated ability wait when its mana
	// is what a held counterspell or shield still needs and that hold is
	// worth more, or when the end step before the bot's turn makes the same
	// activation at no loss (activation_answer.go, #6770). On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-without:ActivationsKeepAnswer`.
	ActivationsKeepAnswer bool
	// MarginReadsAnswerMana leaves out of MarginAtAnswerableKill a defender
	// whose untapped permanents make a single colourless mana at most
	// (answerMana, lethal_push.go, #7150). On in DefaultConfig; off in
	// BaselineConfig.
	MarginReadsAnswerMana bool
	// PriceThreatens prices a clause that gains control of its pick until end
	// of turn, untaps it and gives it haste by the swing the pick adds to the
	// bot this turn, not as removal (#7118) (threaten.go, #7025). On in
	// DefaultConfig; off in BaselineConfig and the arena's `heuristic-
	// threatenremoval`.
	PriceThreatens bool
	// ThreatenBoardOutlets has PriceThreatens look for a free sacrifice
	// outlet among the permanents the bot controls, not in its hand
	// (threaten.go, #7712). On in DefaultConfig; off in BaselineConfig and
	// `heuristic-without:ThreatenBoardOutlets`.
	ThreatenBoardOutlets bool
	// DeclaredThreatensAreBrief has StealLeavesWithOwner leave a trigger
	// whose row declares that it holds its pick until end of turn alone,
	// whatever its label says (threaten_declared.go, #9417). On in
	// DefaultConfig; off in BaselineConfig and
	// `heuristic-without:DeclaredThreatensAreBrief`.
	DeclaredThreatensAreBrief bool
	// PriceTriggerDamage prices the target of the bot's own "it deals that
	// much damage" trigger by the damage its prompt says it deals, not as
	// removal (trigger_damage.go, #9418). On in DefaultConfig; off in
	// BaselineConfig and `heuristic-without:PriceTriggerDamage`.
	PriceTriggerDamage bool
	// AimEdictsByLoss prices a "target opponent sacrifices a creature" pick
	// by the permanent that player gives up (edict_aim.go, #7629). On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-without:AimEdictsByLoss`.
	AimEdictsByLoss bool
	// PriceTapEntries prices a pick that a clause declares it only taps
	// (TargetPurpose.Taps: Gustcloak Cavalier, Merrow Reejerey) by the
	// blocker or the attacker the tap stops, and at nothing on a noncreature
	// or a creature already tapped (tap_entries.go, #7627). Off (the
	// baseline and `heuristic-without:PriceTapEntries`) an opposing pick is
	// priced as removal.
	PriceTapEntries bool
	// FreeTapNeedsBlock gives a free trigger tap's share (freeTapValue)
	// during declare attackers only to a creature that could block one of
	// the bot's attackers at its seat: Aetherstorm Roc's tap of a ground
	// Regal Behemoth stops no block of the flying Roc, and took the share
	// over the reach creature that could (tap_entries.go, #7627). Off (the
	// baseline and `heuristic-without:FreeTapNeedsBlock`) the share goes by
	// body.
	FreeTapNeedsBlock bool
	// HeadsUpGoadNeedsHold prices a goad, heads-up, at nothing on a
	// creature none of the bot's untapped creatures holds: with nobody
	// else to attack, its attack comes at the bot (goad_heads_up.go,
	// bot132). Off (the baseline and `heuristic-without:HeadsUpGoadNeedsHold`),
	// such a goad keeps the tap share of the blocker it taps.
	HeadsUpGoadNeedsHold bool
	// HeadsUpGoadPicks reads HeadsUpGoadNeedsHold into a trigger's goad
	// pick: heads-up, a goad-only pick the bot doesn't hold is worth
	// nothing, and a "can't block this turn" rider counts only on a
	// creature that could still block this turn (goad_heads_up.go, #7627).
	// Off (the baseline and `heuristic-without:HeadsUpGoadPicks`), the
	// pick is priced by the whole body it would turn away.
	HeadsUpGoadPicks bool
	// HeadsUpGoadAuraIsGift reads HeadsUpGoadNeedsHold into a goad Aura
	// that declares no purpose (the Impetus cycle): heads-up, cast at the
	// only opponent's creature whose attack the bot doesn't hold, its pump
	// and goad are a gift, priced as judged52's pumps at another player's
	// creature are; at one the bot holds, the pick is worth what the goad
	// stops, as a goad row's is (goad_aura_heads_up.go, judged143). Off
	// (the baseline and `heuristic-without:HeadsUpGoadAuraIsGift`), the
	// Aura is priced at that creature as removal of it.
	HeadsUpGoadAuraIsGift bool
	// GoadSparesTeammate prices a goad or suspect pick at a creature the
	// bot's teammate controls as one at the bot's own (goad_teammate.go,
	// #8731): at a team table it attacks the other team anyway, and a
	// suspected one can't block for the team (CR 701.60c). Off (the
	// baseline and `heuristic-without:GoadSparesTeammate`), the
	// teammate's creature is priced by its whole body, as an opponent's.
	GoadSparesTeammate bool
	// TeamGoadPickCost prices a goad or suspect trigger's pick at a
	// creature of the bot's own team as a cost, its body at home, at a
	// team table (goad_team_cost.go, #10118): a goaded one must attack
	// (CR 701.15b), a suspected one can't block (CR 701.60c). Off (the
	// baseline and `heuristic-without:TeamGoadPickCost`), such a pick
	// pays the flat OwnPermanentTarget, a pump's plus.
	TeamGoadPickCost bool
	// OwnGoadPickCost is TeamGoadPickCost at a free-for-all table
	// (goad_team_cost.go, #10151): a goad or suspect trigger's pick at the
	// bot's own creature costs its body at home there too. It reads only
	// with TeamGoadPickCost on. Off (the baseline and
	// `heuristic-without:OwnGoadPickCost`), a free-for-all pick of the
	// bot's own creature pays the flat OwnPermanentTarget.
	OwnGoadPickCost bool
	// OpenedAttackBeatsOthers counts a tap or a "can't block" before attacks
	// only for what the attack it opens is worth over the best attack the
	// bot already has at another player (cant_block.go, #7627). Off (the
	// baseline), over the attack at the same player alone.
	OpenedAttackBeatsOthers bool
	// PriceEdictEntries reads the edict a trigger declares
	// (TargetPurpose.Sacrifices: Archon of Cruelty) where AimEdictsByLoss
	// reads one from the label, with the cards and life the same player
	// gives up (edict_aim.go, #7629). Needs AimEdictsByLoss. Off (the
	// baseline), such a pick goes to the most feared player.
	PriceEdictEntries bool
	// SealsKeepForCreatures keeps a noncreature permanent that sacrifices
	// itself for damage to any target (Seal of Fire) off the face of a
	// player it doesn't bring into reach (seal_burn.go, #7629). Off in the
	// baseline.
	SealsKeepForCreatures bool
	// DamageFeedsPayoffs prices damage that does not kill an opposing
	// creature as a loss when that creature pays its controller for being
	// dealt damage (damaged_payoff.go, #7099: 1 damage at Boros
	// Reckoner). On in DefaultConfig; off in BaselineConfig and the
	// arena's `heuristic-without:DamageFeedsPayoffs`.
	DamageFeedsPayoffs bool
	// StealLeavesWithOwner prices a steal of a permanent whose owner the
	// attack kills this turn at nothing (owner_leaves.go, #7022). On in
	// DefaultConfig; off in BaselineConfig and the arena's `heuristic-
	// stealsdoomed`.
	StealLeavesWithOwner bool
	// StealOwnDeclined declines a cast that declares Steals and no other
	// answer when every target is a permanent the bot already controls:
	// taking control of its own creature does nothing (own_steal.go,
	// #7782: Connive at its own Mirko). On in DefaultConfig; off in
	// BaselineConfig and `heuristic-without:StealOwnDeclined`.
	StealOwnDeclined bool
	// StealRowOwnDeclined declines an activated row whose label is a
	// lasting steal ("gain control of", not "until end of turn") when every
	// target is a permanent the bot already controls (own_steal.go, #8570:
	// Captivating Vampire at its own Edgar Markov). On in DefaultConfig;
	// off in BaselineConfig and `heuristic-without:StealRowOwnDeclined`.
	StealRowOwnDeclined bool
	// PriceHeldSteals prices removal at an opponent's permanent that holds
	// one of the bot's own cards "for as long as" it stays (Sower of
	// Temptation) with the card that comes back (held_steals.go, #8307:
	// Swords at its own Kamber over the Sower). On in DefaultConfig; off
	// in BaselineConfig and `heuristic-without:PriceHeldSteals`.
	PriceHeldSteals bool
	// PriceOwnHolders prices the death of the bot's own holder (its Sower
	// of Temptation) in combat with the opponent's card it holds, and
	// reads such an attacker as exposed to any free blocker that kills it
	// (held_steals.go, #8317: the Sower at Ugin past Atraxa). On in
	// DefaultConfig; off in BaselineConfig and
	// `heuristic-without:PriceOwnHolders`.
	PriceOwnHolders bool
	// DamagePicksReadCombat prices a trigger's or a copy's target by the
	// damage that lands beside it: a point at a seat the swing kills with none
	// to spare is worth its margin, and a copy counts the copies still to be
	// aimed
	// (combat_picks.go, #7099). On in DefaultConfig; off in BaselineConfig and
	// the arena's `heuristic-blindpicks`.
	DamagePicksReadCombat bool
	// BounceIgnoresIndestructible reads a spell that returns its target to its
	// owner's hand (RemovesByBounce) as one indestructible does not answer: no
	// discount on the target it picks, and no indestructible save against one
	// on the stack (wasted_targets.go, #7088). On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-bounceasdestroy`.
	BounceIgnoresIndestructible bool
	// PriceBounceTempo prices a pick a declared bounce (RemovesByBounce)
	// returns to its owner's hand by what its controller loses: the share
	// of its next turn the recast takes, a turn of attacks, and the
	// counters, Auras and Equipment that don't come back with it, less an
	// enters trigger it gets again (bounce_price.go, #9464, #9477). A
	// token, a land and a clock at the bot keep the removal price. Off (the
	// baseline and the arena's `heuristic-without:PriceBounceTempo`) a
	// bounce is priced as destroying its pick.
	PriceBounceTempo bool
	// ThreatReadsItemRemoval marks a targeted threat on the stack as
	// beyond destroy when its declarations exile or bounce, from a
	// trigger, an activation or a chosen mode as well as a spell's card
	// (item_beyond_destroy.go, #8196), so an indestructible shield or
	// grant isn't priced as saving from it. Off (the baseline and the
	// arena's `heuristic-without:ThreatReadsItemRemoval`) Flawless
	// Maneuver is cast into Bronzebeak Foragers' exile trigger.
	ThreatReadsItemRemoval bool
	// IndestructibleReadsItemText marks an opposing activated or triggered
	// item as beyond destroy when its printed text (AbilityText, else its
	// Label) says neither "destroy" nor "damage": indestructible answers
	// only those (CR 702.12b), so a survive answer, an indestructible grant
	// or shield is not priced as saving from it (item_text_destroy.go,
	// #9886). Off (the baseline and the arena's
	// `heuristic-without:IndestructibleReadsItemText`) an undeclared row
	// is read as a destroy: Yahenni sacrificed a creature for
	// indestructible under Oko's +1.
	IndestructibleReadsItemText bool
	// DamageKillsWalker prices damage that kills an opponent's
	// planeswalker at the whole walker, a commander's included, rather
	// than at what a commander's return leaves (target_purpose.go's
	// damageCardValue, #7296). On in DefaultConfig; off in BaselineConfig
	// and the arena's `heuristic-walkerkillnet`.
	DamageKillsWalker bool
	// DoomedTapRows lets an activated row that taps a permanent the bot is
	// losing anyway (a sweep on the stack, removal aimed at it) be used in
	// response instead of waiting for the stack (doomed_tap.go, #7303:
	// Leyline Dowser left unused under the bot's own Nevinyrral's Disk).
	// Needs PriceAnswers. Off, ADR 0142's declared `value` row waits for
	// the stack whatever it taps. On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-doomedtapwaits`.
	DoomedTapRows bool
	// PriceLethalTokenEngine prices an opposing token maker whose next
	// activation kills the bot through creature-enter damage as what kills it
	// (token_engine_lethal.go, #6719). On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-tokenengineflat`.
	PriceLethalTokenEngine bool
	// PriceLethalDrawPunisher prices an opposing permanent that makes the
	// bot lose life for each card it draws by how soon the draws it can't
	// decline kill it (draw_punisher_lethal.go, #7633). On in DefaultConfig;
	// off in BaselineConfig and the arena's
	// `heuristic-without:PriceLethalDrawPunisher`.
	PriceLethalDrawPunisher bool
	// SeenDrainKills prices an opposing permanent that took the bot's life
	// or more outside combat over the last round, as the log shows, as what
	// kills the bot, and does not hold instant removal at it
	// (seen_drain_lethal.go, #10034). On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-without:SeenDrainKills`.
	SeenDrainKills bool
	// AnswerGraveyardKill prices an opposing permanent that kills the bot as
	// the stack exiles its controller's graveyard (Syr Konrad under a Bojuka
	// Bog trigger) as what kills the bot, and does not hold instant removal
	// at it (stack_graveyard_kill.go, #6767). On in DefaultConfig; off in
	// BaselineConfig.
	AnswerGraveyardKill bool
	// DeclaredRemovalDooms reads a creature that an opponent's spell
	// declaring `remove` targets (no modes, no bounce, no benefit for that
	// target) as lost for certain in dyingAnyway, not at
	// RemovalConfidence (declared_removal_dooms.go, #8054). Off, the
	// arena's `heuristic-without:DeclaredRemovalDooms`, a sacrifice of
	// the target still paid a fifth of its price, and Village Rites
	// passed under Go for the Throat at the creature. On in
	// DefaultConfig; off in BaselineConfig.
	DeclaredRemovalDooms bool
	// EntersRemovalDooms extends DeclaredRemovalDooms to an opposing enters
	// trigger that destroys its target, from a card declaring
	// EntersRemovesCreature (Noxious Gearhulk, Ravenous Chupacabra;
	// enters_removal_dooms.go, #9293). Off (BaselineConfig and
	// `heuristic-without:EntersRemovalDooms`), Gearhulk's trigger took Sun
	// Titan with Viscera Seer on offer.
	EntersRemovalDooms bool
	// SweepOnlyKeyword reads a sweep's declared OnlyKeyword
	// (only_keyword_sweep.go, #8100): Whiptongue Hydra's "destroy all
	// creatures with flying" removes no creature without flying, and
	// takes every creature with it whole, not at the Partial share. Off,
	// the arena's `heuristic-without:SweepOnlyKeyword`, the sweep reads
	// as Partial alone, and Walking Ballista fired its counters into the
	// Hydra as dying anyway. On in DefaultConfig; off in BaselineConfig.
	SweepOnlyKeyword bool
	// SweepSparesKeyword reads a sweep's declared SparesKeyword on any
	// sweep, not only a defending_player one (only_keyword_sweep.go,
	// #8191): Earthquake's "each creature without flying" removes no
	// creature with flying, and takes every other creature whole. Off,
	// the arena's `heuristic-without:SweepSparesKeyword`, only
	// attack_sweep.go reads it and such a sweep reads as Partial alone.
	// On in DefaultConfig; off in BaselineConfig.
	SweepSparesKeyword bool
	// SweepSparesCounter reads a sweep's declared SparesCounter
	// (only_keyword_sweep.go, #8368): Oblivion Stone's wipe removes no
	// permanent with a fate counter, and takes every other nonland
	// permanent whole, so #8077's SweepStopsNextKill counts it too. Off,
	// the arena's `heuristic-without:SweepSparesCounter`, the wipe reads
	// as Partial alone. On in DefaultConfig; off in BaselineConfig.
	SweepSparesCounter bool
	// ChosenTypeSweepPricesPick prices the bot's own cast of a sweep that
	// spares the creature type its caster names (Kindred Dominance,
	// game.Sweep.SparesChosenType) at the type it would name, as
	// ChosenTypeKeepsMost names it on resolution: that type's creatures
	// are spared and every other one is taken whole (chosen_type_sweep.go,
	// #9123, bot254: Fallen Shinobi at +5.46 over a Dominance that kept
	// Yuriko and took three commanders, +3.59). Off, the arena's
	// `heuristic-without:ChosenTypeSweepPricesPick`, the cast reads as
	// Partial alone. On in DefaultConfig; off in BaselineConfig.
	ChosenTypeSweepPricesPick bool
	// DoomedLifeOutlets lets a sacrifice whose only other cost is a
	// little life (Warren Soultrader's "Pay 1 life, Sacrifice another
	// creature") take SacrificeDyingAnyway's bar, as a free outlet's
	// does, while the life it leaves is comfortable
	// (doomed_life_outlet.go). The life is still priced. On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-nodoomedlife`.
	DoomedLifeOutlets bool
	// DoomedAtFirstSight gives SacrificeDyingAnyway's bar only to a
	// permanent the bot already controlled when the opponent's item that
	// dooms it was first seen on the stack (doomed_first_sight.go,
	// #7372). A token made in response is not one the bot was
	// about to lose: Chatterfang's Squirrel from each Pitiless Plunderer
	// Treasure fed Woe Strider 118 times under Calamity of Cinders, and
	// the table ran out its wall clock. Off (BaselineConfig and the
	// arena's `heuristic-doomedreborn`) every doomed permanent takes the
	// bar.
	DoomedAtFirstSight bool
	// DoomedCounters charges counters a cost removes from a permanent
	// the bot is about to lose only for the share it would keep, and
	// gives such a move the dying-anyway bar (doomed_counters.go, #6682):
	// Walking Ballista fires its counters at removal. On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-keepdoomedcounters`.
	DoomedCounters bool
	// DoomedCounterBar is the bar a move that fires those counters at
	// nothing of the bot's own clears: below LeftoverThreshold, because
	// the counters are otherwise lost for nothing (doomed_counters.go).
	DoomedCounterBar float64
	// FuelOrderSeesDoom orders the permanents a cost may sacrifice (the
	// enumerator's OrderCostFuel) by the share of them the bot keeps,
	// as sacrificeCost prices them: a creature an opponent's removal is
	// taking ranks with the cheapest, so an outlet whose candidates pass
	// the per-source cap still offers it (doomed_fuel.go, #8143, bot106).
	// Off (the baseline and `heuristic-without:FuelOrderSeesDoom`) it is
	// ordered by its whole board value and can fall past the cap.
	FuelOrderSeesDoom bool
	// FuelReadsLastingBody prices a permanent the bot gives up (the
	// enumerator's order of payments, an own_permanents pick, a cost's
	// sacrifice) without a shrink that ends this turn, and its commander
	// with the recast (lasting_fuel.go, #9463, data137). Off (the baseline
	// and `heuristic-without:FuelReadsLastingBody`) every pair Annihilator
	// offered held a commander Finality had shrunk.
	FuelReadsLastingBody bool
	// DestroySeesKeptPicks prices a cast's destroy pick at an opposing
	// creature at no more than its controller pays to keep it: its
	// cheapest free save (Yahenni's sacrifice, Selfless Spirit), a share
	// for one that returns by itself, its body for one that returns as a
	// noncreature (destroy_kept_picks.go, #8222, bot120). Off (the
	// baseline and `heuristic-without:DestroySeesKeptPicks`) the pick is
	// priced as removed.
	DestroySeesKeptPicks bool
	// RemovalSeesDeathReturns keeps at most IndestructibleShare of a
	// destroy pick's or a damage kill's price at an opposing creature
	// that comes back after it dies by an ability of its own: undying
	// with no +1/+1 counter, persist with no -1/-1 counter, or a row that
	// declares returns_source (returnsAfterDeath; death_returns.go,
	// #8665). Off (the baseline and
	// `heuristic-without:RemovalSeesDeathReturns`) only a returns_source
	// row is read, and only for a destroy.
	RemovalSeesDeathReturns bool
	// RemovalSeesShields keeps at most IndestructibleShare of a destroy
	// pick's or a damage kill's price at an opposing creature with a
	// shield counter (CR 122.1c) or a live regeneration shield it can use
	// (CR 701.19a): the kill takes the shield, not the creature
	// (kill_shields.go, #8667). Off (the baseline and
	// `heuristic-without:RemovalSeesShields`) the pick is priced as
	// removed.
	RemovalSeesShields bool
	// CombatSeesShields reads a creature with a shield counter (CR
	// 122.1c) or a live regeneration shield (CR 701.19a) as one combat
	// damage doesn't kill, wherever combat asks who dies: its
	// CombatDamageLimit reads as 0 (combat_shields.go, #8670). Off (the
	// baseline and `heuristic-without:CombatSeesShields`) the bot attacks
	// into a shielded blocker expecting a trade.
	CombatSeesShields bool
	// ShieldsSeeUmbraArmor reads CardView.UmbraArmor as a third shield
	// beside the shield counter and the regeneration shield: an Aura with
	// umbra armor (CR 702.89a) replaces the creature's destruction by an
	// effect, by lethal damage or by deathtouch, so RemovalSeesShields and
	// CombatSeesShields treat the creature as shielded (umbra_armor.go,
	// #9010). Off (the baseline and
	// `heuristic-without:ShieldsSeeUmbraArmor`) the view's count is
	// dropped, and Captivating Crew blocks a Snake Umbra'd commander for a
	// kill that only destroys the Aura.
	ShieldsSeeUmbraArmor bool
	// PriceAnswers reads the answers an activated row declares (ADR
	// 0142 decision 6, answers.go). In a window with something on the
	// stack, an untargeted protect, pump or prevent row on a creature
	// an item there would remove is priced by what it saves, and a row
	// declared `value` waits for the stack to resolve. A purpose-priced
	// row that sacrifices its own source, or exiles a creature for a
	// `sac_outlet` row, pays for it by the chance the bot would have
	// kept it (sacrifice.go's dying anyway). It also switches on Layer
	// A's value-only rule for the tier (rules.Options). Off (the zero
	// value) is the heuristic before ADR 0142.
	PriceAnswers bool
	// PriceAnswerOnlyRows holds purely defensive rows with nothing on
	// the stack to answer, and charges their self-sacrifice in response
	// (#4318). Needs PriceAnswers. Off preserves the pre-fix prices.
	PriceAnswerOnlyRows bool
	// PriceTargetPurposes prices a target a declared purpose describes
	// by what happens to it (ADR 0126's amendment of 2026-10-08, A1 and
	// B1; target_purpose.go): a draw, a discard, a token or a life
	// change given to the bot is worth what the same amounts are worth
	// untargeted, and given to an opponent it is that seat's strength
	// change, priced through ScoreEval's opposition weights as §4 prices
	// a sweep. A cast or row whose targets are so priced drops the
	// mana-value proxy and ActivateBase. Off (the zero value) prices
	// every player target as an attack and every permanent as removal,
	// whatever the spell does to it.
	PriceTargetPurposes bool
	// DamageChip is the share of a creature's removal value that damage
	// which does not kill it is worth (owner answer 3: none).
	DamageChip float64
	// NetRemoval prices removal net of what its target's controller
	// gets back (#2679, net_removal.go). An opposing commander is priced
	// at the tax and one turn of its body, never more than its value,
	// because it returns from the command zone (CR 903.8, 903.9a,
	// 903.9b). A target entry's declared `returns` (a creature token,
	// life equal to the target's power, a land) is valued as its
	// controller would value it and taken off the removal's price, on
	// the removal's own scale. Own targets with returns pay for the
	// permanent lost; token bodies replace noncommander creatures only (#4319).
	// Off (the zero value) prices opposing targets as plain
	// removal.
	NetRemoval bool
	// PriceSweeps turns on ADR 0126 §4: a declared sweep is priced as
	// the change in ScoreEval with the permanents it removes taken off
	// the board (sweepValue), so the bot stops casting a wipe onto its
	// own winning board. Off (the zero value) is the pre-S66 proxy.
	PriceSweeps bool
	// PricePickedRemoval prices a cast whose card declares an
	// untargeted pick (Purpose.PickedRemoval, #6921, picked_removal.go)
	// as removal of the best permanent it may pick, and scores an object
	// vote by the same removal price: Council's Judgment. Off (the zero
	// value) leaves such a cast at the cast floor and votes by the
	// permanent's board value.
	PricePickedRemoval bool
	// PricePlusMinusX prices a row that gives its target "+X/-X until end
	// of turn" with X announced (Chatterfang, Squirrel General, #6809,
	// plus_minus_x.go) pick by pick: an opposing creature it kills at its
	// removal price, the bot's own it kills at what it is worth, a
	// survivor at nothing. Off (the zero value) keeps the declared
	// benefit's price, which reads an opposing pick as a gift.
	PricePlusMinusX bool
	// PriceEdictPicks prices a choose_cards pick the engine tags as a
	// sacrifice (game.ChooseSacrifice: an "each player sacrifices"
	// edict's leg, #3664, and since #7551 every effects.SacrificeChoice,
	// such as Rootcast Apprenticeship's "target opponent sacrifices a
	// nontoken artifact of their choice") as the permanents it gives up,
	// so the least is sacrificed. Off (the arena's
	// `heuristic-edictpickflat`) every such pick keeps the enumerator's
	// order, as a pick no rule reads does. On in DefaultConfig and in
	// BaselineConfig, which had #3664's price before the switch existed.
	PriceEdictPicks bool
	// RemovalNetsFaceDown prices removal net of the face-down 2/2 it
	// hands its target's controller (Returns.FaceDown: Reality Shift,
	// Unwanted Remake), as a creature token's return already is
	// (face_down_return.go, #7894, judged-9255e5cd-239-s2). On in
	// DefaultConfig; off in BaselineConfig and
	// `heuristic-without:RemovalNetsFaceDown`.
	RemovalNetsFaceDown bool
	// RemovalByThreat prices a removal pick by the threat its controller
	// poses to the bot (removal_threat.go, #6719, #6660): LeaderBoost
	// goes to the table threat model's leader, and an opposing commander
	// whose next hit kills the bot by commander damage loses #2679's cap
	// and is worth at least LethalClockFloor. On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-noremovalthreat`.
	RemovalByThreat bool
	// PriceCastMVDamage prices a trigger's target whose damage is the cast
	// spell's mana value (Kaervek the Merciless, cast_mv_damage.go, #7213)
	// as that much damage, so only what it kills is priced as removed. Off
	// (the baseline and the arena's `heuristic-castmvflat`) the pick keeps
	// the generic target price.
	PriceCastMVDamage bool
	// EnterDoomSkipsClock drops the commander-lethal removal floor while
	// an opponent's creature spell on the stack sets off creature-enter
	// damage of at least the bot's life (cast_mv_damage.go, #7213): the
	// commander's next hit comes too late. Off (the baseline and the
	// arena's `heuristic-castmvflat`) the floor holds.
	EnterDoomSkipsClock bool
	// PriceLordAnthems adds to removal at an opposing permanent what its
	// declared anthems give the creatures they reach (lord_anthem.go,
	// #7214, CardView.Anthems): Chief of the Foundry is worth its body
	// and the +1/+1 of every Thopter beside it. Off, the arena's
	// `heuristic-nolordanthems`, a lord is priced as its body, as
	// before. On in DefaultConfig; off in BaselineConfig.
	PriceLordAnthems bool
	// LordAnthemTargetOrder ranks an opposing permanent, in the order that
	// decides which candidate targets survive the enumerator's cap
	// (target_order.go), by its board value plus what its declared
	// anthems give the creatures they reach (anthemLoss, #9787). Ranked by
	// board value alone, a 1/4 Stridehangar Automaton fell below each of
	// the four 2/2 Thopters it pumps, so Abrade's destroy-artifact mode
	// was offered the Thopters and never the lord. Needs PriceLordAnthems.
	// On in DefaultConfig; off in BaselineConfig and
	// `heuristic-without:LordAnthemTargetOrder`.
	LordAnthemTargetOrder bool
	// ReleaseMarkedKills casts instant damage now, not held for an
	// opponent's turn, when it kills its pick only with the damage
	// already marked on it, which cleanup removes (marked_damage.go,
	// #6771). On in DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-holdmarked`.
	ReleaseMarkedKills bool
	// HoldRemovalMana makes held instant removal (hold_removal.go) a hold
	// card for HoldUpMana (holdup.go, #6770): in its own main phase the
	// bot weighs keeping the removal's mana open against the development
	// that spends it, instead of tapping out around an answer it then
	// cannot cast. On in DefaultConfig; off in BaselineConfig and the
	// arena's `heuristic-noremovalmana`.
	HoldRemovalMana bool
	// HoldRemovalEveryPick gives held removal with several picks (Curtains'
	// Call: destroy two target creatures) the hold card HoldRemovalMana
	// gives a one-pick cast (hold_removal_picks.go, #8045), so the plan no
	// longer taps out around it. On in DefaultConfig; off in BaselineConfig
	// and the arena's `heuristic-without:HoldRemovalEveryPick`.
	HoldRemovalEveryPick bool
	// HoldRemovalSideCost makes held instant removal whose only cost
	// besides mana is life or a discard (Bitter Triumph) a hold card too
	// (held_removal_side_cost.go, #10312): its mana is what holdUp keeps
	// open. On in DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-without:HoldRemovalSideCost`, which leaves such a cast
	// out, so The Eldest Reborn spent Bitter Triumph's mana.
	HoldRemovalSideCost bool
	// ReleasePunisherKill does not hold instant removal (hold_removal.go)
	// whose pick is an opposing attack-count punisher (Aurelia, the Law
	// Above) whose trigger, with the others an opponent's next attack sets
	// off, kills the bot, and without it doesn't (punisher_kill_hold.go,
	// #10146). On in DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-without:ReleasePunisherKill`.
	ReleasePunisherKill bool
	// HoldTakesCheapestCast keeps, of two casts of one held card worth the
	// same, the one that charges less mana (holdup.go's holdCards, #8230):
	// Deadly Rollick beside the bot's commander costs {0}, and the hold
	// kept {4} open for it. Off (the baseline and
	// `heuristic-without:HoldTakesCheapestCast`) the first cast offered is
	// kept.
	HoldTakesCheapestCast bool
	// HoldLastingExileCasts makes an instant the bot may cast from exile
	// for as long as it stays exiled (Gonti, Canny Acquisitor; Court of
	// Locthwain) a hold card for holdUp, as the same instant in hand is
	// (exile_hold.go, #10351: a held Putrefy's mana went to Phyrexian
	// Arena). On in DefaultConfig; off in BaselineConfig.
	HoldLastingExileCasts bool
	// KeepWipeReserve is what casting a declared sweep spends of the
	// wipe kept for later (wipe_reserve.go, #6658), times the live
	// opponents' mean hand size over four (capped at one). Zero (the
	// baseline and the arena's `heuristic-nowipereserve`) prices a wipe
	// by what it removes now only.
	KeepWipeReserve float64
	// WipeReserveUnderPressure scales KeepWipeReserve by how much of the
	// bot's life the opposing creatures a cast sweep removes could swing
	// for (wipe_reserve_pressure.go, #8130): min(1, 2·(1 − their power over
	// its life)), floored at zero. Off, the arena's
	// `heuristic-without:WipeReserveUnderPressure`, the reserve is whole,
	// and at 16 life Deadly Tempest on five opposing creatures (14 power)
	// was −0.37 beside Necromancy. On in DefaultConfig; off in
	// BaselineConfig.
	WipeReserveUnderPressure bool
	// CounterWaryWipeUnderPressure scales the counter play-around's
	// value-a-turn-later for a cast that declares a sweep by the wipe
	// reserve's pressure share (counter_wary_pressure.go, #9870): a wipe
	// whose opposing board swings for the bot's life doesn't wait for a
	// counter. Off, the arena's
	// `heuristic-without:CounterWaryWipeUnderPressure`, Austere Command
	// (+33.13) waited two turns behind bait against 35 power at 25 life.
	// On in DefaultConfig; off in BaselineConfig.
	CounterWaryWipeUnderPressure bool
	// SweepCommanderRecast prices an opposing commander a declared sweep
	// removes the way removal prices it (sweep_commander.go, #8512): what
	// its owner pays to have it back, min(whole body, max(#2679's tax and a
	// turn, the recast)), because it goes to the command zone and is cast
	// again (CR 903.9a). Off (the baseline and
	// `heuristic-without:SweepCommanderRecast`) a sweep charges it its
	// whole board value.
	SweepCommanderRecast bool
	// WipeReserveThinsOnBoards scales KeepWipeReserve by wipeReserveBoard
	// (20) over the worth of the opposing creatures a cast sweep removes,
	// once that is more (sweep_commander.go, #8512): the reserve keeps the
	// wipe for a board worth wiping, and seven creatures at 26.6 is one.
	// Off (the baseline and
	// `heuristic-without:WipeReserveThinsOnBoards`) the reserve is the
	// same for one creature as for ten.
	WipeReserveThinsOnBoards bool
	// ShieldHoldReadsSeenWipe reads the cards the bot's seat has been
	// shown in an opponent's hand (KnownByYou) for the shield hold's wipe
	// chance (seen_wipe.go, #9262): a wipe seen there that the seat's
	// mana pays for on its turn makes the chance seenWipeShare, and a
	// seen card that is no wipe no longer counts toward holdWipeHand. Off
	// (the baseline and `heuristic-without:ShieldHoldReadsSeenWipe`) the
	// hand count alone sets it.
	ShieldHoldReadsSeenWipe bool
	// CastReadsSeenWipe charges a permanent spell's cast what an
	// opponent's wipe the bot's seat has seen in that hand, and that the
	// seat's mana pays for on its turn, would take of it: seenWipeShare
	// of its board value times the share the sweep removes
	// (seen_wipe.go, #9262). Off (the baseline and
	// `heuristic-without:CastReadsSeenWipe`) only the bot's own wipes
	// (KeepWipeReserve) are read.
	CastReadsSeenWipe bool
	// SeenReadsExilePlay has the seen-wipe and seen-fog readers
	// (ShieldHoldReadsSeenWipe, CastReadsSeenWipe, AttackReadsSeenFog)
	// read an opponent's face-up exiled card that its grant lets that
	// opponent cast (exile_play naming it: an impulse draw, a plotted or
	// foretold card) as they read a card seen in its hand (seen_exile.go,
	// #9263 question (2), ADR 0247 amendment 8). Off (DefaultConfig, the
	// baseline and `heuristic-with:SeenReadsExilePlay` to try it), only
	// hand cards are read, as before. Off by default until the owner
	// rules on #9263.
	SeenReadsExilePlay bool
	// CastReadsReadySweep charges a permanent spell's cast what an
	// opponent's sweep row on the battlefield, ready before the bot's next
	// turn and suiting its controller, would take of it: seenWipeShare of
	// its board value times the share the sweep removes (ready_sweep_cast.go,
	// #9894: Butcher of Malakir was cast into Elspeth, Sun's Champion at 5
	// loyalty). Off (the baseline and
	// `heuristic-without:CastReadsReadySweep`) such a row is read only by
	// removal at its source (RemovalStopsReadySweep).
	CastReadsReadySweep bool
	// VotePlayersByThreat breaks a tie between the options of a ballot
	// over players (Mob Verdict) towards the opponent the threat model
	// reads as closest to winning, below any difference the card's hints
	// make (vote_players.go, #7774). On in DefaultConfig.
	VotePlayersByThreat bool
	// PriceSweepDrains charges a sweep the life the opponents' declared
	// death drains take from the bot when the creatures it kills die,
	// and refuses one whose drains would kill it (sweep_drains.go,
	// #6712). Off (the baseline and the arena's
	// `heuristic-nosweepdrains`) a sweep is priced without them.
	PriceSweepDrains bool
	// FullestTargetSets asks the enumerator to offer a multi-target
	// clause's fullest set on each side of the table, ranked by
	// TargetOrder, ahead of its per-source cap (#6716,
	// legal.Options.FullestTargetSets): Lord Windgrace's −11 names six
	// opposing permanents, not one. Off (the baseline and the arena's
	// `heuristic-singletargets`) the clause is offered as before.
	FullestTargetSets bool
	// PriceXLifeSweeps charges a sweep whose X is paid in life (Toxic
	// Deluge) the life it pays, and refuses one that would leave the bot
	// below LifeFloor (xlife_sweep.go, #6711). Off (the baseline and the
	// arena's `heuristic-freexlife`) the X life is free, as before.
	PriceXLifeSweeps bool
	// PriceEnterRemoval prices a creature whose enters trigger removes a
	// creature an opponent controls (Ravenous Chupacabra, Lamentation)
	// with that removal, on a cast and on an encore or unearth
	// (enter_removal.go, #7040). Off (the baseline and the arena's
	// `heuristic-noenterremoval`) it is left out, as before.
	PriceEnterRemoval bool
	// PriceEnterEdicts prices a creature whose enters trigger makes each
	// player or each opponent sacrifice a creature (Merciless Executioner)
	// with what the opponents lose, less what the bot does (enter_edict.go,
	// #7653). Off (the baseline and the arena's
	// `heuristic-without:PriceEnterEdicts`) it is left out.
	PriceEnterEdicts bool
	// PriceCastEdictX prices a creature whose cast trigger makes each
	// player sacrifice the X it is cast for (Purpose.EachPlayerSacrificesX:
	// Gluttonous Hellkite) with what the opponents lose, less what the bot
	// and its teammates do, plus the counters those creatures put on it,
	// and has the enumerator offer each X that is worth more than every
	// smaller one (cast_edict_x.go, #8951). Off (the baseline and the
	// arena's `heuristic-without:PriceCastEdictX`) every X is the bare
	// body, and only the largest is offered.
	PriceCastEdictX bool
	// PriceEnterDestroys prices a permanent whose enters trigger destroys
	// a target artifact or enchantment (Purpose.EntersDestroys) with the
	// best opposing pick it has (enter_destroy.go, #7716). On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-without:PriceEnterDestroys`.
	PriceEnterDestroys bool
	// PriceEnterSteals prices a permanent whose enters trigger takes control
	// of a target permanent (Purpose.EntersSteals; Thieving Skydiver when
	// kicked) with the best opposing pick, as removed and as the bot's own
	// (enter_steal.go, #7654). On in DefaultConfig; off in BaselineConfig
	// and the arena's `heuristic-without:PriceEnterSteals`.
	PriceEnterSteals bool
	// StealAtCheapestX casts a permanent whose enters steal is bounded by
	// the announced X (Purpose.EntersStealsUpToX; Thieving Skydiver when
	// kicked) for the X that what it takes needs, and lets the turn plan
	// spend the rest of the mana beside it (enter_steal_x.go,
	// aiseat.XOfferer, #8259). Off, the one largest X is offered, as
	// before. Does nothing without PriceEnterSteals. On in DefaultConfig;
	// off in BaselineConfig and the arena's
	// `heuristic-without:StealAtCheapestX`.
	StealAtCheapestX bool
	// PriceSagaChapterSweep prices the cast of a noncreature Saga whose
	// chapter I row declares a sweep (The Night of the Doctor's "Destroy
	// all creatures") with that sweep, which triggers as the Saga enters
	// (saga_chapter_sweep.go, #8140). Off, the arena's
	// `heuristic-without:PriceSagaChapterSweep`, the Saga was priced as
	// its enchantment body alone. On in DefaultConfig; off in
	// BaselineConfig.
	PriceSagaChapterSweep bool
	// KeepAnswersSkipsCounters leaves counterspells out of the instant
	// answers KeepAnswerThreat is shared among (keep_answers_counters.go,
	// #7717): a counter in hand takes no permanent, so it doesn't make
	// removal cheaper to spend. Off (BaselineConfig and
	// `heuristic-without:KeepAnswersSkipsCounters`) each one lowers the bar
	// as a second removal spell does.
	KeepAnswersSkipsCounters bool
	// KeepAnswersThroughStack lets an opponent's stack item release a
	// kept answer (keep_answers.go) only when the item targets one of the
	// answer's picks, as #6691's HoldRemovalThroughStack does for the
	// creature hold (keep_answers_stack.go). Off (BaselineConfig and
	// `heuristic-without:KeepAnswersThroughStack`) anything of an
	// opponent's on the stack released it, so a third player's creature
	// spell let Utter End go at a Thought Vessel.
	KeepAnswersThroughStack bool
	// KeepAnswersForCommanders sets one instant answer aside while a
	// live opponent's commander has never been cast, before
	// KeepAnswerThreat is shared among the rest
	// (keep_answers_commanders.go, #8399): a second answer in hand doesn't
	// make the first one spare while the commanders are still to come.
	// Off (BaselineConfig and
	// `heuristic-without:KeepAnswersForCommanders`) every answer held
	// lowers the bar.
	KeepAnswersForCommanders bool
	// KeepAnswersForLethalCommander sets one instant answer aside while
	// a live opponent's commander in the command zone would deal the bot
	// lethal commander damage with its next hit, and with only that one
	// in hand casts it only at a target priced LethalBonus or more
	// (keep_answers_commanders.go, #10322). Off (the baseline and
	// `heuristic-without:KeepAnswersForLethalCommander`) a commander
	// already cast holds no answer back.
	KeepAnswersForLethalCommander bool
	// KeepAnswersReadBareModes reads a chosen mode that declares no
	// purpose of its own with the card's purpose when keepsAnswer asks
	// whether a pick is removal (keep_answers_modes.go), as
	// BareModesRemove does for the bot's own permanent. Off
	// (BaselineConfig and `heuristic-without:KeepAnswersReadBareModes`)
	// such a mode was never kept: Abrade's "Destroy target artifact." went
	// at a Wayfarer's Bauble on turn 2.
	KeepAnswersReadBareModes bool
	// AnswerSymmetricDamage prices removing a symmetric upkeep damage
	// engine already on the table (Descent into Avernus,
	// symmetric_damage.go, #6793) by the race it would win against the
	// bot: when its growing damage kills the bot no later than some live
	// opponent, taking it off is worth what saving the game is. Off (the
	// baseline and the arena's `heuristic-keepdescent`) it is priced as
	// any enchantment, as before.
	AnswerSymmetricDamage bool
	// AnswerHandMill prices removing an opponent's hand-counted mill
	// (Folio of Fancies, hand_mill_answer.go, #10318) by how soon it
	// decks the bot: within two of its activations it is worth what
	// saving the game is. Off (the baseline and
	// `heuristic-without:AnswerHandMill`) it is priced as any artifact,
	// as before.
	AnswerHandMill bool
	// PricePowerSweeps reads a "power 4 or greater" sweep (Elspeth,
	// Sun's Champion's −3) as the creatures with power 4 or more now
	// (#6788). Off, the arena's `heuristic-nopowersweeps`, it is
	// read as the catalog declared it before: every creature, partially,
	// so the bot spent the −3 on a board with nothing in range. On in
	// DefaultConfig; off in BaselineConfig.
	PricePowerSweeps bool
	// PriceColoredSweeps prices a sweep of the colored permanents with
	// mana value X or less (Ugin, the Spirit Dragon's −X, #7789) by what
	// each X takes from each seat (colored_sweep.go). Off (the baseline
	// and `heuristic-without:PriceColoredSweeps`) the class is read as no
	// sweep, and the −X keeps the flat activate price that grows with X.
	PriceColoredSweeps bool
	// SweepXFloor reads a sweep's declared X floor (#8025, data78,
	// sweep_x_floor.go): Martial Coup's "If X is 5 or more, destroy all
	// other creatures" takes nothing at X = 3 and every creature at X = 5.
	// Off (the baseline and `heuristic-without:SweepXFloor`) the sweep is
	// read at every X, partially, as it was declared before.
	SweepXFloor bool
	// HeldSweepChargesBody charges a permanent cast in the bot's own main
	// phase the share of its body that a sweep in hand would remove, when
	// that sweep is payable now but not beside the body and is worth
	// casting on today's board (held_sweep_body.go, #8078, bot88). Off (the
	// baseline and `heuristic-without:HeldSweepChargesBody`) the body is
	// priced alone, and the bot can cast its commander into its own wipe.
	HeldSweepChargesBody bool
	// ActivatedSweepNetsBoard prices an activated Partial sweep that also
	// takes the bot's permanents (Nevinyrral's Disk) at half of the whole
	// wipe's net board change (activated_sweep_net.go, #9043, judged111).
	// Off (the baseline and `heuristic-without:ActivatedSweepNetsBoard`)
	// half of each permanent is taken, which can read a wipe that loses
	// the bot more than it gains as a gain.
	ActivatedSweepNetsBoard bool
	// RemovalStopsReadySweep prices removal of an opposing permanent whose
	// activated sweep its controller can use before the bot's next turn,
	// but not in response now, at least at what that sweep would cost the
	// bot (ready_sweep_removal.go, #9055, bot247). Off (the baseline and
	// `heuristic-without:RemovalStopsReadySweep`) such a permanent is
	// priced by its body alone.
	RemovalStopsReadySweep bool
	// CommanderWaitsOutStandingSweep charges a cast of the bot's own
	// commander from the command zone for an opponent's activated sweep
	// that would take it and that its controller can activate before the
	// bot's next turn: Nevinyrral's Disk, Oblivion Stone, a walker with the
	// loyalty for its minus (standing_sweep_commander.go, #9035, bot247).
	// Off (the baseline and
	// `heuristic-without:CommanderWaitsOutStandingSweep`) the cast does not
	// read opposing sweeps.
	CommanderWaitsOutStandingSweep bool
	// PriceWastedTargets prices an instant's or a sorcery's pick of an
	// indestructible opposing permanent at a quarter of its removal
	// price, and a second pick of the same opposing permanent or spell
	// at nothing (wasted_targets.go, #3615): Krosan Grip at Purphoros,
	// and Mystic Confluence returning one creature three times. So is a
	// tapped opposing creature picked by a tap-only spell that draws
	// nothing, with PriceTapSpells off (#9479: Downpour). On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-nowastedtargets`.
	PriceWastedTargets bool
	// WasteAtSelfSacrifice extends PriceWastedTargets to a plain removal
	// pick at an opponent's creature that can sacrifice itself in
	// response for value (removal_self_sacrifice.go, #10416: Path to
	// Exile at an attacking Sakura-Tribe Elder). On in DefaultConfig; off
	// in BaselineConfig.
	WasteAtSelfSacrifice bool
	// EmptyEdictBullets prices a modal cast's edict bullet ("Target
	// player sacrifices an enchantment of their choice.", read off the
	// bullet's label) at nothing when the player it targets controls no
	// permanent it could sacrifice (edict_bullets.go, data35: Dromoka's
	// Command's sacrifice at a player with no enchantment beat its
	// +1/+1 counter). On in DefaultConfig; off in BaselineConfig and the
	// arena's `heuristic-emptyedicts`.
	EmptyEdictBullets bool
	// ExileIgnoresIndestructible keeps PriceWastedTargets' whole removal
	// price on a pick of an indestructible opposing permanent by a cast
	// whose purpose declares RemovesByExile (wasted_targets.go, #7088):
	// Anguished Unmaking at Purphoros removes it, Withering Torment does
	// not. On in DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-noexileindestructible`.
	ExileIgnoresIndestructible bool
	// BounceModesIgnoreIndestructible does the same for a pick of a
	// chosen mode whose own purpose declares RemovesByBounce
	// (wasted_targets.go, #7088): Cryptic Command's or Mystic
	// Confluence's bounce at an indestructible Purphoros, where the
	// card's other modes (Crosis's Charm's destroys) still take the
	// discount. On in DefaultConfig; off in BaselineConfig and the
	// arena's `heuristic-nobouncemodes`.
	BounceModesIgnoreIndestructible bool
	// ShrinksAreDeaths reads a pick whose declared -N/-N kills an opposing
	// creature as a death (kill_drains.go, #7086), on its own or summed
	// with the move's other shrinks of the same creature (the sum only
	// with StackShrinkPicks on): it pays the death drains it sets off
	// (PriceKillDrains), is worth less by what the victim's own death
	// makes (PriceVictimDies), and takes an attacker out of combat
	// (CreditAttackerRemoval). A creature several picks kill dies once.
	// On in DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-noshrinkdeaths`.
	ShrinksAreDeaths bool
	// PriceForeignPermanentPicks keeps an own_permanents pick of a
	// permanent the bot does not control from PriceOwnPermanentPicks'
	// give-up price, and prices a prompt that copies what it names by what
	// the named permanents are worth (foreign_picks.go, #7085): Benthic
	// Anomaly copies Omo, not Anger. On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-noforeignpicks`.
	PriceForeignPermanentPicks bool
	// PriceActivatedSweepDrains charges an activated sweep (a
	// planeswalker's minus: Elspeth, Sun's Champion's −3) the death drains
	// it sets off, and refuses one whose drains kill the bot, as
	// PriceSweepDrains charges a cast one (sweep_drains.go, #7090). On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-noactivatedsweepdrains`.
	PriceActivatedSweepDrains bool
	// PriceSweepAftermath gives a sweep's price back the creature tokens
	// its victims' own death rows make, and charges every seat the
	// creatures it sacrifices to the edicts their deaths set off (Dictate
	// of Erebos), each times the dying creatures' controller's
	// death_extra_triggers (sweep_aftermath.go, #7090). On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-nosweepaftermath`.
	PriceSweepAftermath bool
	// PriceSweepOpposingDeathTokens gives each seat a sweep's price the
	// creature tokens its opponent_creature_dies and
	// opponent_nontoken_creature_dies rows make from the sweep's deaths of
	// its opponents' creatures, times its death_extra_triggers (Overseer of
	// the Damned's Zombies; sweep_opposing_tokens.go, #8305). On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-without:PriceSweepOpposingDeathTokens`.
	PriceSweepOpposingDeathTokens bool
	// CountPartialSweepDeaths counts a creature a Partial sweep may kill as
	// partialShare of a death for what the deaths set off: the drains, own
	// death costs, aftermath tokens and edicts, and the refusal of a sweep
	// whose drains would kill the bot. It also spares the cast's own
	// SparesTarget from the drains (sweep_partial_deaths.go, #9144). On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-without:CountPartialSweepDeaths`.
	CountPartialSweepDeaths bool
	// PriceSweepOwnDeathLoss charges a sweep the life the bot's own
	// nontoken_creature_dies rows that declare ControllerLosesLife take
	// from it for the creatures it kills, and refuses one that, with the X
	// paid in life and the opponents' drains, takes the bot below
	// LifeFloor (Life Insurance; sweep_own_death_loss.go, #8441). On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-without:PriceSweepOwnDeathLoss`.
	PriceSweepOwnDeathLoss bool
	// JoinSweepLifeLoss prices the life a sweep costs to cast (an X paid in
	// life, or life in the move's declared cost) and the life its deaths
	// take from the bot (the opponents' declared drains, its own declared
	// death losses) as one loss from its life, and refuses the move when
	// the whole takes the bot below LifeFloor (sweep_life_joined.go,
	// #9044). On in DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-without:JoinSweepLifeLoss`, where each part is priced from
	// the bot's full life.
	JoinSweepLifeLoss bool
	// PriceOwnRemoval prices a pick of the bot's own permanent by a spell
	// that declares it removes ("remove" in its answers) and nothing that
	// helps (protect, survive, pump) at what losing the permanent costs,
	// not at the flat OwnPermanentTarget (own_removal.go, #6566): Go for
	// the Throat at its own Consecrated Sphinx when no opponent had a
	// creature. On in DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-noownremoval`.
	PriceOwnRemoval bool
	// UnknownOwnPickZero prices a pick of the bot's own or its teammate's
	// permanent by an instant or sorcery that declares no purpose, no
	// target entry and no Harmful or Beneficial clause at 0, not the flat
	// OwnPermanentTarget (unknown_own_pick.go, #9989): Pest Infestation
	// at its own team's Fellwar Stone and Lightning Greaves. On in
	// DefaultConfig; off in BaselineConfig and
	// `heuristic-without:UnknownOwnPickZero`.
	UnknownOwnPickZero bool
	// RemovalOrdersOwnLast ranks the bot's own permanents after every
	// opponent's in the target order of a cast that declares removal, so
	// the enumerator's cap keeps opponents' picks (target_order.go,
	// #7781: Decimate's land was always its own). On in DefaultConfig;
	// off in BaselineConfig and `heuristic-without:RemovalOrdersOwnLast`.
	RemovalOrdersOwnLast bool
	// ModeRemovalOrdersOwnLast reads a modal instant's or sorcery's modes
	// for RemovalOrdersOwnLast too: a mode that declares removal ("remove",
	// a bounce or an exile) puts the bot's own permanents last for the
	// card (target_order.go, #10008: Cryptic Command's bounce mode had no
	// card-level purpose, so its capped offers were all at the bot's own
	// biggest creatures). On in DefaultConfig; off in BaselineConfig and
	// `heuristic-without:ModeRemovalOrdersOwnLast`.
	ModeRemovalOrdersOwnLast bool
	// BareModesRemove reads a chosen mode that declares no purpose of its
	// own with the card's purpose when PriceOwnRemoval asks whether a pick
	// of the bot's own permanent removes it (own_removal.go, #6849):
	// Abrade's "Destroy target artifact." at its own Sol Ring. A bullet
	// that aims at "you control" is left alone. Off (the baseline and the
	// arena's `heuristic-baremodes`) such a mode keeps the flat
	// OwnPermanentTarget.
	BareModesRemove bool
	// TokenRemovalShare is the share of its removal price an opposing
	// token keeps when it is the only pick of a spell that declares it
	// removes (token_removal.go, #6568): Mortify at a 1/1 Thopter while
	// the opposing commander was a target. 1 prices a token as any other
	// permanent, as before. DefaultConfig 0.5; BaselineConfig and the
	// arena's `heuristic-notokenremoval` 1.
	TokenRemovalShare float64
	// StunSkipsStunned prices a trigger of the bot's own that taps or
	// stuns its pick (Fear of Sleep Paralysis) at nothing on an opposing
	// creature already tapped with a stun counter (stun_picks.go,
	// #7099). Off, the arena's `heuristic-restun`, the pick is priced as
	// removal of the creature, as before. On in DefaultConfig; off in
	// BaselineConfig.
	StunSkipsStunned bool
	// StunSparesOwn prices a stun-only pick of the bot's own trigger
	// (Fear of Sleep Paralysis) at the bot's own creature as a loss: the
	// creature is tapped and misses its next untap (CR 122.1d), and the
	// bot's own stun lock does not keep it locked. Off, the arena's
	// `heuristic-without:StunSparesOwn`, the own creature fell through to
	// the plain target price, +0.40, above an opposing creature already
	// stunned (data55, 7700200 T10: Aminatou stunned under its own Fear).
	// On in DefaultConfig; off in BaselineConfig.
	StunSparesOwn bool
	// PriceCombatDoom prices a removal or damage pick at an opposing
	// creature that this combat's damage still to come from the bot's
	// creatures already kills at nothing (combat_doom.go, #7099): Boros
	// Reckoner's damage at the Kellogg that Ainok Survivalist's regular
	// damage is about to kill. Off, the arena's `heuristic-nocombatdoom`,
	// the pick is priced as removal of the creature, as before. On in
	// DefaultConfig; off in BaselineConfig.
	PriceCombatDoom bool
	// RemovalSeesLeaving prices a removal, damage or steal pick at an
	// opposing permanent that a waiting delayed trigger takes off the
	// battlefield this turn (delayed_triggers[].removes: a myriad copy,
	// an encore or Echoing Assault token, a Sneak Attack creature) at
	// what it still does before it goes: once its combat has begun, the
	// combat damage it would deal the bot, and nothing else
	// (removal_leaving.go, #8591). Off, the arena's
	// `heuristic-without:RemovalSeesLeaving`, the pick is priced as
	// removal of the whole body, as before. On in DefaultConfig; off in
	// BaselineConfig.
	RemovalSeesLeaving bool
	// DamageLordShrink counts, in DamageByKills's price, a blocker that
	// dies only because the same division kills the anthem lord it
	// shares a controller and a type with: its damage reaches its
	// toughness less the lord's bonus (damage_lord_shrink.go, #8073).
	// Off, the arena's `heuristic-without:DamageLordShrink`, 4 to
	// Squirrel Mob beat 2 to Squirrel Sovereign and 3 to Mob, which
	// kills both. On in DefaultConfig; off in BaselineConfig.
	DamageLordShrink bool
	// DamageReflectBack charges, in DamageByKills's price, the damage an
	// opponent's ReflectsDamageOf row (Wrathful Raptors, Wrathful Red
	// Dragon) hands back to the bot for what a division deals its
	// creatures of that subtype, and refuses a division whose reflection
	// takes the bot's last life (damage_reflect_back.go, #10330). Off,
	// the arena's `heuristic-without:DamageReflectBack`, that damage is
	// free, as before. On in DefaultConfig; off in BaselineConfig.
	DamageReflectBack bool
	// PriceDestroyIndestructible prices the pick of an opposing
	// indestructible permanent by the bot's own trigger or activated row
	// whose text only destroys its target at nothing (destroy_targets.go,
	// #6699): Acidic Slime at Purphoros. Off, the arena's
	// `heuristic-nodestroyindestructible`, the pick is priced as removal.
	// On in DefaultConfig; off in BaselineConfig.
	PriceDestroyIndestructible bool
	// DestroyRowsSeeKeptPicks prices a destroy-only trigger's or
	// activated row's pick at an opposing creature (destroyOnlyLabel:
	// Ravenous Chupacabra, Acidic Slime, a "{T}: Destroy target creature"
	// row) at keptPickPrice, as a cast's destroy is: a free save, an
	// undying or persist return and a shield the destroy only takes
	// (destroy_rows_kept.go, #8669). Off (the baseline and
	// `heuristic-without:DestroyRowsSeeKeptPicks`) only indestructible is
	// read.
	DestroyRowsSeeKeptPicks bool
	// PriceVictimDies prices a kill of one opposing creature less the
	// creature tokens its own declared self_dies rows make for its
	// controller (victim_dies.go, #6917): Wurmcoil Engine's two 3/3s,
	// Hangarback Walker's Thopters, Elenda's Vampires. Off, the arena's
	// `heuristic-novictimdies`, a kill is priced as the body gone. On in
	// DefaultConfig; off in BaselineConfig.
	PriceVictimDies bool
	// PriceVictimSteals prices a kill of one opposing creature less the
	// creature its own declared self_dies steal takes for its controller
	// (victim_steals.go, #7810): Keiga, the Tide Star's "when Keiga
	// dies, gain control of target creature", at the best creature that
	// seat doesn't control. Off, `heuristic-without:PriceVictimSteals`,
	// the steal costs nothing. On in DefaultConfig; off in BaselineConfig.
	PriceVictimSteals bool
	// PriceVictimCards prices a kill of one opposing creature less the
	// cards its own declared self_dies rows give its controller
	// (victim_cards.go, #8831): Dinosaur Egg's "when this creature dies,
	// you may discover X, where X is its toughness", or a printed draw.
	// Off, `heuristic-without:PriceVictimCards`, they cost nothing. On in
	// DefaultConfig; off in BaselineConfig.
	PriceVictimCards bool
	// PriceRedirectChoices prices a "retarget" prompt (Deflecting Swat's
	// new target for an opponent's spell) by what the item does to the
	// target it ends with, and a "tap or untap that permanent" pick
	// (Merrow Reejerey) by whose permanent it is (redirect_choices.go,
	// #6764): every answer scored the same, so the Swat left the target
	// unchanged and the Reejerey always tapped. On in DefaultConfig; off
	// in BaselineConfig and the arena's `heuristic-flatredirects`.
	PriceRedirectChoices bool
	// PriceSweepOpponentDamage prices the damage a sweep declares it deals
	// each opponent too (Chandra's Ignition) as declared damage to them,
	// and counts it in the kill search (sweep_opponent_damage.go, #7655).
	// Off in BaselineConfig.
	PriceSweepOpponentDamage bool
	// SweepEmperorBoardOnce counts the permanents a wipe takes from an
	// emperor once, as a general's are, though ScoreEval counts the
	// emperor's strength EmperorWeight times (sweep_emperor_board.go,
	// #10064). Off (the baseline) a general's wipe traded its own team's
	// board for half as much of the other emperor's.
	SweepEmperorBoardOnce bool
	// DestroyAnotherOnly reads "destroy another target" as a destroy and
	// nothing else (destroy_targets.go, #3615 judged23), so
	// PriceDestroyIndestructible drops an indestructible pick of Noxious
	// Gearhulk's enters trigger as it does Acidic Slime's: Gearhulk went
	// to Heliod, Sun-Crowned. Off (the baseline and the arena's
	// `heuristic-destroyanotherflat`) only "destroy target" and "destroy
	// up to one target" are read that way.
	DestroyAnotherOnly bool
	// RemovalRowsHarmOwn prices an activated row that destroys or exiles
	// its pick, and declares no purpose for it (Seal of Cleansing), at a
	// pick of the bot's own permanent by what losing that permanent
	// costs (own_removal_row.go, #7274, #3615 judged27). Off (the
	// baseline and the arena's `heuristic-ownremovalflat`) such a pick
	// keeps the flat OwnPermanentTarget, so the row is spent on the
	// bot's own Arcane Signet as a mana sink.
	RemovalRowsHarmOwn bool
	// OwnAttachLossAtCard prices the loss of the bot's own Aura or
	// Equipment on another player's permanent at no less than the card
	// unattached (own_attach_loss.go, #10391: Seal of Cleansing at the
	// bot's Martial Impetus on an opponent's Goldvein Hydra, a loss of
	// 0.10). On in DefaultConfig; off in BaselineConfig.
	OwnAttachLossAtCard bool
	// OwnPickCounterRow prices a destroy or exile row whose cost removes a
	// -1/-1 counter from its source (Wickerbough Elder), at a pick of the
	// team's own destructible permanent, at that permanent's loss alone:
	// no ActivateBase and no gain for the counter (own_pick_counter_row.go,
	// #10065). Off (the baseline) the counter and the base outweighed a
	// mana rock, so the bot destroyed its own Signet for one +1/+1.
	OwnPickCounterRow bool
	// WalkerBounceOff prices a vigilant attack at an opponent's
	// planeswalker that bounces off its controller's blockers as
	// AttackBounceOff prices one at a player, plus the share of loyalty it
	// takes when it is not blocked, and lets it be sent as an attack with
	// nothing to lose (attack_walker_bounce.go, #7611,
	// judged-41b97135-1738-s3). Needs AttackBounceOff. Off (the baseline)
	// such an attack is worth nothing and the bounce-off goes at a player.
	WalkerBounceOff bool
	// FightRowsHarmOwn prices an activated fight row whose fight is
	// between two of the bot's own creatures (Wayta, Trainer Prodigy,
	// Ulvenwald Tracker) by what it does to them, below passing, unless
	// a permanent of the bot's pays for its creatures being dealt damage
	// (own_fight_row.go, #7274, #3615 judged27). Off (the baseline and
	// the arena's `heuristic-ownfightflat`) both picks keep the flat
	// OwnPermanentTarget and the row keeps ActivateBase.
	FightRowsHarmOwn bool
	// FightRowsReadEnrage (own_fight_row.go, #3615 data41) reads a
	// keyword-labelled enrage row ("Enrage: draw a card", Ripjaw Raptor)
	// as FightRowsHarmOwn's damage payoff, and with a payoff on the board
	// charges a fight between the bot's own creatures the creature it
	// kills, so Wayta fights the enrage creature without losing another.
	// Off (the baseline and the arena's `heuristic-enrageunread`) only a
	// row that says "is dealt damage" is a payoff, and with one every
	// such fight keeps the flat price.
	FightRowsReadEnrage bool
	// FightRowsReadOutcome prices an activated fight row whose victim is
	// an opponent's creature (Wayta, Trainer Prodigy; Domri, Anarch of
	// Bolas's -2) by what the fight does, fightValue, in place of the
	// victim's removal (own_fight_row.go, #7694, #3615 bot41): a fight
	// that kills nothing and loses the fighter is below passing. A board
	// with a damage payoff, or a fighter whose death pays, keeps the old
	// price. Off (the baseline and `heuristic-without:FightRowsReadOutcome`)
	// the victim is priced as removed whatever the powers.
	FightRowsReadOutcome bool
	// FightPayoffReadsOutcome (#8429, own_fight_row.go) keeps
	// FightRowsReadOutcome's price while the bot has a payoff for its
	// creatures being dealt damage: the fight's outcome plus ActivateBase
	// for the payoff. Off (the baseline and
	// `heuristic-without:FightPayoffReadsOutcome`) any damage payoff on the
	// board priced the victim as removed whatever the powers, so Wayta
	// sent a 13/13 into a 22/22 at +32.31.
	FightPayoffReadsOutcome bool
	// FightDeathReadsOutcome (#8480, own_fight_row.go) keeps
	// FightRowsReadOutcome's price for a fighter whose death pays through
	// a death payoff elsewhere on the bot's board (myDeathValue): the
	// fight's outcome plus what the death pays, and a commander fighter
	// that dies is charged its recast. A fighter with its own dies row
	// (Dinosaur Egg) still keeps the old price. Off (the baseline and
	// `heuristic-without:FightDeathReadsOutcome`) any death payoff priced
	// the victim as removed whatever the powers, so Wayta sent Pantlaza
	// 4/4 into Thassa 5/5 at +13.48 beside Tributary Instructor's draw.
	FightDeathReadsOutcome bool
	// FightReflectsDamage prices an activated fight row whose fighter is
	// the bot's own creature with a damaged_payoff row that deals "that
	// much damage" (Brash Taunter, #7892, #3615 data71): the damage the
	// victim's power deals the fighter comes back at the opponent it
	// hurts most, whoever controls the victim (fight_reflect.go). Off
	// (the baseline and `heuristic-without:FightReflectsDamage`) a fight
	// at the bot's own creature is one with no payoff, and a fight at an
	// opponent's is priced by its kills alone.
	FightReflectsDamage bool
	// OneShotAnswersWait keeps a one-shot permanent whose
	// sacrifice-itself row targets an opponent's permanent (Seal of
	// Cleansing) at its board value in a leftover window, instead of
	// cracking it free as a Wayfarer's Bauble is (one_shot.go, #6719).
	// Off (the baseline and the arena's `heuristic-crackanswers`) the
	// Seal went at a Talisman on turn 2.
	OneShotAnswersWait bool
	// PriceTargetOutcomes prices the pick of the bot's own trigger by
	// what its label says happens to the pick, for five texts no row
	// declares (target_outcomes.go, #6763): a fight by whether the bot's
	// creature kills and survives, a plain "N damage to any target" as
	// its damage, Terastodon's Elephant as given to the permanent's
	// controller, Druid Class's animated land by whether it can attack,
	// and Bojuka Bog by the graveyard's contents; and an activated
	// "+X/+X or -X/-X" (Liliana of the Dark Realms) as removal only where
	// -X/-X kills. It also gives declared damage at an opponent at or
	// under DangerLife the danger premium an undeclared pick gets. Off,
	// the arena's `heuristic-notargetoutcomes`, the picks are priced as
	// before. On in DefaultConfig; off in BaselineConfig.
	PriceTargetOutcomes bool
	// PriceShrinkPicks prices a Harmful pick of the bot's own creature
	// whose label puts -1/-1 counters on it (Plague Belcher) by what the
	// counters cost: the creature when they kill it, else the power and
	// toughness they take (shrink_picks.go, #6699). Off, the arena's
	// `heuristic-noshrinkpicks`, the cheapest creature is given up. On in
	// DefaultConfig; off in BaselineConfig.
	PriceShrinkPicks bool
	// ShrinkPicksCreditDeaths credits a creature PriceShrinkPicks' counters
	// kill with its own "when this dies" row and the death payoffs the bot
	// keeps, as a sacrifice of it is credited (shrink_credit.go, #7615).
	// Off (the baseline), the kill costs the creature's whole worth.
	ShrinkPicksCreditDeaths bool
	// PriceTapPicks prices the pick of an ability of the bot's own whose
	// text only taps its target (Drowner of Hope's "Sacrifice an Eldrazi
	// Scion: Tap target creature.") by what the tap stops: a blocker
	// before the bot's own blocks, an attacker before its controller's
	// attack, nothing on a creature already tapped (tap_targets.go,
	// #6968). Off, the arena's `heuristic-notappicks`, an opposing pick is
	// priced as removal. On in DefaultConfig; off in BaselineConfig.
	PriceTapPicks bool
	// TapPicksReadChosenMode prices the picks of a modal row the way a
	// row that declares it only taps is priced (#7627), when the chosen
	// bullet declares it: TargetPurpose.Taps on the bullet's purpose
	// (tap_mode.go, #9596). Off, Koma, Cosmos Serpent's tap bullet was
	// priced as removal, and the bot sacrificed The Noble Serpent to tap a
	// Giggling Skitterspike that was already tapped (seed 11800201 turn 9,
	// +2.23). On in DefaultConfig; off in BaselineConfig.
	TapPicksReadChosenMode bool
	// PricePassingControl prices a removal pick of a permanent of the
	// bot's whose control passes to the next player each upkeep
	// (ControlPassesEachUpkeep: Alexios, Deimos of Kosmos) as a pick of
	// the opponent's threat it becomes (passing_control.go, #6924). Off,
	// the arena's `heuristic-nopassingcontrol`, it is priced as the
	// bot's own, as before. On in DefaultConfig; off in BaselineConfig.
	PricePassingControl bool
	// SweepPassingControl charges a sweep's loss of such a permanent the
	// bot holds to the opponent who takes it at the next upkeep, not to
	// the bot (passing_control.go, #6924): Kindred Dominance is not the
	// dead wipe to discard while the bot holds Alexios. Needs
	// PricePassingControl. Off, the arena's `heuristic-nosweeppassing`, it
	// is the bot's loss, as before. On in DefaultConfig; off in
	// BaselineConfig.
	SweepPassingControl bool
	// KeepAnswerForPassing keeps an answer in hand that can remove such a
	// permanent the bot holds at the damage it will deal the bot over the
	// opponents' next turns, or at the removal price of the opponent's
	// threat it becomes, whichever is more (passing_damage.go, #6924):
	// the cleanup discard gives up another card before Deadly Rollick
	// while the bot holds Alexios. Needs PricePassingControl. Off, the
	// arena's `heuristic-nopassingkeep`, the answer is kept by its mana
	// value, as before. On in DefaultConfig; off in BaselineConfig.
	KeepAnswerForPassing bool
	// PassingControlSparesOwner leaves a permanent the bot owns out of
	// PricePassingControl, SweepPassingControl and KeepAnswerForPassing
	// (passing_control.go, #7840): Alexios can't attack its owner, so an
	// Alexios of the bot's own that passes on is an attacker at the
	// opponents, never at the bot, and Path to Exile at it removes the
	// bot's own creature. Off, the arena's
	// `heuristic-without:PassingControlSparesOwner`, it is priced as the
	// opponent's threat whoever owns it, as before. On in DefaultConfig;
	// off in BaselineConfig.
	PassingControlSparesOwner bool
	// PriceEdictRows prices an activated row of the bot's own whose
	// effect is "Each opponent sacrifices a creature", read off its label,
	// by what each opponent loses (edict_row.go,
	// #3615): Professor Onyx's −3. Off, the arena's
	// `heuristic-flatprecons3`, the row keeps the flat activation price.
	// On in DefaultConfig; off in BaselineConfig.
	PriceEdictRows bool
	// PriceGreatestPowerEdict prices an edict row whose victim is "a
	// creature with the greatest power among creatures that player
	// controls" by that creature, not by each opponent's least valuable
	// one (edict_row.go, #8187): Professor Onyx's −3 priced +0.15 against
	// a lone 16/16 Bird. Needs PriceEdictRows. On in DefaultConfig; off in
	// BaselineConfig and the arena's
	// `heuristic-without:PriceGreatestPowerEdict`.
	PriceGreatestPowerEdict bool
	// CommanderWaitsOutReadyEdict charges a cast of the bot's own
	// commander from the command zone for an opponent's activated edict
	// row ("Each opponent sacrifices a creature", Professor Onyx's −3)
	// that its controller can activate before the bot's next turn, when
	// nothing else the bot has would be the one sacrificed
	// (ready_edict_commander.go, #9684, bot277). Off (the baseline and
	// `heuristic-without:CommanderWaitsOutReadyEdict`) the cast does not
	// read opposing edict rows.
	CommanderWaitsOutReadyEdict bool
	// SpreadTriggerPicks keeps a trigger of the bot's own off a pick one
	// of its other items, on the stack or announced in the same batch,
	// already takes (#7025, spread_triggers.go): a second bounce or steal
	// of one permanent, a ping at a planeswalker the pending damage
	// already kills. On in DefaultConfig; off in BaselineConfig and the
	// arena's `heuristic-nospreadtriggers`.
	SpreadTriggerPicks bool
	// CountSweeps prices a sweep whose amount the catalog declares as a
	// count (Olivia's Wrath's Vampires, Showstopping Surprise's target's
	// power) by that count on this board (sweep_count.go, #6703). Off,
	// such a sweep reads the X the move announces, which is none, and
	// removes nothing. On in DefaultConfig; off in BaselineConfig and the
	// arena's `heuristic-nosweepcounts`.
	CountSweeps bool
	// PriceBites prices a cast whose target entry declares a biter
	// (bites.go, #6700): the other pick takes damage equal to the
	// biter's power from the biter, so a recipient with protection from
	// creatures takes nothing, and the biter itself is not removed. On
	// in DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-nobites`.
	PriceBites bool
	// PriceBiterCounters prices a bite whose biter gets +1/+1 counters
	// first (`biter_counters`: Archdruid's Charm, Felling Blow) at the
	// biter's grown power (bites.go, #8308). On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-without:PriceBiterCounters`.
	PriceBiterCounters bool
	// PriceFightPrompts answers a "you may have it fight <creature>"
	// trigger prompt of the bot's own creature by what the fight does
	// (fightValue), declining a fight that only loses the creature
	// (fight_prompt.go, #6763: Valgavoth into Grothama's 10/8). Off, the
	// prompt is taken as free value. On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-freefights`.
	PriceFightPrompts bool
	// FightPromptKeepsKill declines such a fight for an attacker the fight
	// kills when the attack at the player it attacks kills that player with
	// it and not without it, against that player's untapped creatures. Off
	// (the baseline and `heuristic-without:FightPromptKeepsKill`) Patron of
	// the Vein, swinging with Cruel Celebrant for exactly a seat's 15,
	// fought Grothama and the seat lived on 4 (fight_keeps_kill.go, #9124).
	FightPromptKeepsKill bool
	// PriceUpkeepEdicts charges a creature cast what an opponent's upkeep
	// edict takes from the bot because of it (doomed_creatures.go, #7617).
	PriceUpkeepEdicts bool
	// RemovalConfidence discounts the assumption that a spell which
	// may legally target an opponent's permanent is removal. It is
	// not always true (an unrestricted "target creature gets +3/+3"
	// may target theirs), and this is the number that says so.
	RemovalConfidence float64
	// DamageToPlayer prices a target pointed at an opponent.
	DamageToPlayer float64
	// PriceStunRows prices the pick of an ability that taps its target and
	// puts stun counters on it by the untaps it misses, not as removal for
	// good (stun_rows.go, #7620). On in DefaultConfig; off in
	// BaselineConfig.
	PriceStunRows bool
	// PriceEntryPowerDamage prices the target of the bot's own "whenever a
	// creature you control enters, it deals damage equal to its power to
	// any target" (Pyrogoyf, Terror of the Peaks, Warstorm Surge) by that
	// damage, not as removal of whatever it is aimed at:
	// entry_power_damage.go, #7381. Off in BaselineConfig.
	PriceEntryPowerDamage bool
	// RemovalBeforeShroud lets an instant-speed move aimed at an
	// opponent's creature that an equip on the stack is about to give
	// shroud or hexproof (Lightning Greaves, Swiftfoot Boots) clear
	// PassThreshold instead of InstantThreshold (shroud_window.go,
	// #3615 judged33): it is the last window to target that creature.
	// Off (the baseline and the arena's `heuristic-noshroudwindow`) it
	// keeps the instant bar.
	RemovalBeforeShroud bool
	// DestroyLabelSkipsCost reads a row's "destroy target" text for
	// PriceDestroyIndestructible without its cost, the words before the
	// first ": " (destroy_targets.go, #3615 judged42). Off (the baseline
	// and the arena's `heuristic-destroyreadscost`) a cost that sacrifices,
	// taps or exiles counts as something the row does to its pick, so Seal
	// of Cleansing's "Sacrifice this enchantment: Destroy target artifact
	// or enchantment." was aimed at an indestructible Thassa, God of the
	// Sea at +10.84.
	DestroyLabelSkipsCost bool
	// ZeroXDamageIsEmpty prices an activated row of the bot's own that
	// only deals X damage, with X paid by removing counters its source
	// holds none of, as an empty activation (empty_activations.go,
	// #3615 judged40: Arcbound Javelineer with no counter left). Off (the
	// baseline and the arena's `heuristic-zeroxdamage`) it is priced as
	// its targets, as before.
	ZeroXDamageIsEmpty bool
	// PriceFightBullets prices a chosen mode's "Target creature you
	// control fights target creature you don't control" bullet as the
	// fight it is (fight_bullets.go, #7456, CR 701.14a): the kill when
	// the bot's fighter's power kills the other creature, less the
	// fighter when the other's power kills it back, after any +1/+1
	// counter bullet the cast puts on either first. Off (the baseline
	// and the arena's `heuristic-fightbulletflat`) the fighter keeps the
	// flat own-permanent price and the other pick is priced as removed,
	// whatever the powers.
	PriceFightBullets bool
	// SweepPicksSeat takes an attacker out of a wide swing under way when
	// the creatures its own attack trigger kills at another seat make that
	// attack worth more than the whole swing (attack_sweep_seat.go,
	// #7638). Off (the baseline and the arena's
	// `heuristic-without:SweepPicksSeat`) a swing under way is finished
	// first.
	SweepPicksSeat bool
	// ReturnRemovalToHand prices a removal spell returned from the
	// graveyard to hand by the creature it kills (returned_card.go, #6699).
	ReturnRemovalToHand bool
	// OwnSweepDrains adds to a sweep's cast what the bot's own death
	// drains make of the creatures it kills (own_sweep_drains.go, #6699).
	OwnSweepDrains bool
	// HeldSweepFeedsDrains counts the deaths of a sweep the bot holds and
	// wants to cast in the yield of a death drain put down before it
	// (own_sweep_drains.go, #6699).
	HeldSweepFeedsDrains bool
	// ShrinkTheFodder puts -1/-1 counters on the creature the bot is
	// about to sacrifice (shrink_picks.go, #6699).
	ShrinkTheFodder bool
	// ManaDenialByHand halves what destroying a land or a mana rock is
	// worth when its controller is flooded, with a card in hand at most
	// (mana_denial.go, #6699).
	ManaDenialByHand bool
	// RemovalPricesRockTurns prices a removal pick at an opposing pure
	// mana rock by its mana over the rounds before round 8, SpellPerMana a
	// mana a round, and charges the bot's own Auras on a pick
	// (rock_removal_turns.go, #8103). Off (the baseline and the arena's
	// `heuristic-without:RemovalPricesRockTurns`) a rock is about one
	// turn's mana, and Summon: Yojimbo exiled a 2/2 over Sol Ring.
	RemovalPricesRockTurns bool
	// DestroyRestKeepsBest prices the bot's own "choose up to one
	// creature; destroy the rest" (Duneblast) by what each answer spares
	// (destroy_rest.go, data51): its own creature at sacrificeLoss, an
	// opponent's below nothing. Off, the arena's `heuristic-destroyrestnone`,
	// every answer is unrecognised and "choose nothing" destroys the bot's
	// whole board. On in DefaultConfig; off in BaselineConfig.
	DestroyRestKeepsBest bool
	// DoomedCastBodies prices a nontoken creature cast whose toughness the
	// bot's own declared entering damage reaches (Marauding Raptor's 2)
	// without its lasting body, keeping its enters effect
	// (doomed_cast_body.go, #7461, #3615 judged44). Off (the baseline and
	// the arena's `heuristic-doomedcastbody`) the body is priced as if it
	// stays, and Malcolm (2/2) is cast into the bot's own Raptor over a
	// Pitiless Plunderer (1/4).
	DoomedCastBodies bool
	// StunReadsModeBullet prices the target of a modal trigger's stun as a
	// stun's target, reading the chosen bullet (stun_mode_bullet.go,
	// #7627). Off (the baseline) the target of Constable Odo's stun is
	// priced as removal.
	StunReadsModeBullet bool
	// DiscountReleasesRemoval lets HoldInstantRemoval's hold go when the
	// removal costs at least {2} less at its pick because the pick is
	// attacking (discounted_removal.go, #7627: Ephara's Dispersal). Off
	// (the baseline) it is held while the pick attacks another player.
	DiscountReleasesRemoval bool
	// CombatOverHoldsRemoval keeps HoldInstantRemoval's combat release
	// (a pick in combat with the bot) from letting the removal go once
	// this combat's damage is dealt: the combat damage and end of combat
	// steps with no damage step to come (combat_over_release.go, #10061).
	// Off (the baseline and `heuristic-without:CombatOverHoldsRemoval`)
	// an attacker still releases it after it has dealt its damage.
	CombatOverHoldsRemoval bool
	// HeldAttackerKeepsRemoval keeps HoldInstantRemoval's combat release
	// from letting the removal go at an attacker the bot's own creature
	// holds: on an opponent's turn, an attacker at the bot that an
	// untapped creature of the bot can block and survive (before blocks),
	// or that only the bot's surviving blockers block (after them), each
	// blocker counted against one attacker (held_attacker_hold.go,
	// #10335). Off (the baseline and the arena's
	// `heuristic-without:HeldAttackerKeepsRemoval`) any attacker at the
	// bot lets it go, as before.
	HeldAttackerKeepsRemoval bool
	// PriceVoteSweeps prices a sweep the votes decide (Mob Verdict,
	// game.Sweep.ByVote) by the votes it expects: each opponent's chance
	// of each number of votes, the creatures and the life that many
	// strikes take, and the caster's draws (vote_sweep.go, #7777: 3 casts
	// in 150 windows at the flat price). Off (the baseline and the arena's
	// `heuristic-without:PriceVoteSweeps`) it is priced as any other
	// Partial sweep.
	PriceVoteSweeps bool
	// PriceSweepReturns counts what a sweep gives the players whose
	// permanents it takes (SweepView.Returns: Oversimplify's Fractals,
	// sweep_returns.go, #7682). Off (the baseline) it is a clean wipe.
	PriceSweepReturns bool
	// PriceKickedEach (#7823, kicked_each.go) reads a multikicker card's
	// kicked_each purpose: Wolfbriar Elemental's Wolf and Marshal's
	// Anthem's graveyard return, once for each paid kick. Off (the
	// baseline) the view loses it, and every kick count of the card is
	// priced the same, so the unkicked cast is the one taken.
	PriceKickedEach bool
	// AnswersByThreat (#9287, answer_threat.go) gives LeaderBoost on a
	// counterspell, a reanimation counter and a Terastodon pick to the
	// seat RemovalByThreat's removal boosts: the table threat model's leader, graded by
	// GradeLeaderBoost. Off (the baseline and
	// `heuristic-without:AnswersByThreat`) they boost Weights.Threat's
	// leader, the seat to point damage at, which counts the life a seat
	// has already lost.
	AnswersByThreat bool
	// LethalSwingKeepsRemoval (#10059, lethal_swing_hold.go) keeps an
	// instant removal card in an opponent's turn, before its attackers are
	// declared, when the creatures that seat could attack with kill the bot
	// and one of them removed would not: the card is not spent at a
	// permanent that can't join that attack. Off (the baseline and
	// `heuristic-without:LethalSwingKeepsRemoval`) it is cast as before.
	LethalSwingKeepsRemoval bool
	// RemovalRowsUpToN (#10345, own_removal_row.go) reads "destroy up to
	// N target" and "exile up to N target" as RemovalRowsHarmOwn's
	// removal text, as it reads "destroy target" and "destroy up to one
	// target": a pick of the team's own permanent costs what losing it
	// does. Off (the baseline and `heuristic-without:RemovalRowsUpToN`)
	// such a row's own and teammate picks keep the flat
	// OwnPermanentTarget, so Lord Windgrace's -11 destroyed the emperor's
	// Yuriko and Cloud of Faeries for +0.40 each (data189).
	RemovalRowsUpToN bool
	// HeldSweepKeepsCard keeps the best-pick swap (KeepBestPick,
	// held_pick.go) off a sweep the sweep hold keeps, and holds the weak
	// pick it would have moved (held_sweep_pick.go, #10369). Off (the
	// baseline and `heuristic-without:HeldSweepKeepsCard`) a single-target
	// Cyclonic Rift that got through its hold was cast as the held overload
	// in a main phase (seeds 484801204, 484801402, 484801105).
	HeldSweepKeepsCard bool
}

// answerDefaults sets the shipped values.
func answerDefaults(c *AnswerConfig) {
	c.PriceTargetPurposes = true
	c.DamageChip = 0.00
	c.NetRemoval = true
	c.PriceSweeps = true
	// #6921: Council's Judgment is removal at its best pick.
	c.PricePickedRemoval = true
	c.PricePlusMinusX = true
	c.PriceEdictPicks = true
	// #7894: and its removal price nets that 2/2.
	c.RemovalNetsFaceDown = true
	// #6719, #6660: removal priced by the threat to the bot.
	c.RemovalByThreat = true
	// #7214: a lord is worth what its anthem gives.
	c.PriceLordAnthems = true
	// #9787: and the target cap keeps the lord.
	c.LordAnthemTargetOrder = true
	// #7213: Kaervek's damage is the cast spell's mana value.
	c.PriceCastMVDamage = true
	c.EnterDoomSkipsClock = true
	// #6771: a kill that needs this turn's marked damage is not held.
	c.ReleaseMarkedKills = true
	// #6770: held removal keeps its mana when that is worth more.
	c.HoldRemovalMana = true
	// #8045: and so does held removal with several picks.
	c.HoldRemovalEveryPick = true
	// #10312: and so does held removal that also costs life or a card.
	c.HoldRemovalSideCost = true
	// #10146: nor removal at an attack trigger that kills the bot.
	c.ReleasePunisherKill = true
	c.HoldTakesCheapestCast = true
	// #10351: and an instant cast from exile while it stays exiled.
	c.HoldLastingExileCasts = true
	c.KeepWipeReserve = keepWipeReserve
	// #8130: the wipe reserve shrinks with the threat it takes.
	c.WipeReserveUnderPressure = true
	// #9870: and a wipe under that pressure doesn't wait for a counter.
	c.CounterWaryWipeUnderPressure = true
	// #8512: a swept commander costs its recast, and a wipe of a real
	// board keeps less in reserve.
	c.SweepCommanderRecast = true
	c.WipeReserveThinsOnBoards = true
	// #9262: the shield hold and a permanent's cast read a seen wipe.
	c.ShieldHoldReadsSeenWipe = true
	c.CastReadsSeenWipe = true
	// #9894: and a wipe ready on an opponent's battlefield.
	c.CastReadsReadySweep = true
	// #7774: a tied player ballot at the opponent closest to winning.
	c.VotePlayersByThreat = true
	// #6712: a wipe into Syr Konrad or Cruel Celebrant pays the drains.
	c.PriceSweepDrains = true
	// #6716: an "up to six targets" clause is offered its six.
	c.FullestTargetSets = true
	// #6711: Toxic Deluge's life is a price.
	c.PriceXLifeSweeps = true
	// #7040: and a creature's enters removal is priced.
	c.PriceEnterRemoval = true
	// #7653: and its edict, its counted size, its offspring copy and the
	// counters its own attack doubles.
	c.PriceEnterEdicts = true
	// #8951: and a cast trigger's, at the X it is cast for.
	c.PriceCastEdictX = true
	// #7716: and Loran's artifact or enchantment.
	c.PriceEnterDestroys = true
	// #7654: enters steals, first-main rows and token doublers.
	c.PriceEnterSteals = true
	// #8259: and the Skydiver kicked for no more than what it takes.
	c.StealAtCheapestX = true
	// #8140: a Saga whose chapter I is a wipe.
	c.PriceSagaChapterSweep = true
	// #7717: a counterspell in hand doesn't make removal spare.
	c.KeepAnswersSkipsCounters = true
	// A kept answer waits through a stack item that doesn't target its pick.
	c.KeepAnswersThroughStack = true
	// #8399: nor does one the uncast commanders will want.
	c.KeepAnswersForCommanders = true
	// #10322: and so does a cast one whose next hit kills.
	c.KeepAnswersForLethalCommander = true
	// A kept answer's bare mode reads the card's "remove".
	c.KeepAnswersReadBareModes = true
	// #6793: a Descent that kills the bot first is worth answering.
	c.AnswerSymmetricDamage = true
	// #10318: and so is a Folio of Fancies that decks it soon.
	c.AnswerHandMill = true
	c.PricePowerSweeps = true
	c.PriceColoredSweeps = true
	c.SweepXFloor = true
	// #8078: a body cast in place of its own castable wipe pays for it.
	c.HeldSweepChargesBody = true
	// #9043: an activated wipe is priced on the whole board it takes.
	c.ActivatedSweepNetsBoard = true
	// #9055: removal at an opponent's ready Disk saves the bot's board.
	c.RemovalStopsReadySweep = true
	// #9035: a commander cast pays for an opponent's standing sweep.
	c.CommanderWaitsOutStandingSweep = true
	// #3615: no removal at what it cannot remove.
	c.PriceWastedTargets = true
	// #10416: Path at a Sakura-Tribe Elder, sacrificed in response.
	c.WasteAtSelfSacrifice = true
	// data35: no edict at a player with nothing to sacrifice.
	c.EmptyEdictBullets = true
	// #7088: exile answers an indestructible permanent.
	c.ExileIgnoresIndestructible = true
	// #7088: so does a bounce.
	c.BounceIgnoresIndestructible = true
	// #9464, #9477: what a bounce takes is a turn, not the permanent.
	c.PriceBounceTempo = true
	// #7088: and a modal spell's bounce mode.
	c.BounceModesIgnoreIndestructible = true
	// #8196: so does a trigger's, an activation's or a mode's.
	c.ThreatReadsItemRemoval = true
	// #9886: and an ability whose text neither destroys nor deals damage.
	c.IndestructibleReadsItemText = true
	// #7086: and a creature a shrink kills has died.
	c.ShrinksAreDeaths = true
	// #7085: what the bot does not control is not its to give up.
	c.PriceForeignPermanentPicks = true
	// #7090: an activated sweep pays its death drains.
	c.PriceActivatedSweepDrains = true
	// #7090: a sweep's deaths make tokens and edicts.
	c.PriceSweepAftermath = true
	// #8305: and the tokens other seats make from their opponents' deaths.
	c.PriceSweepOpposingDeathTokens = true
	// #9144: a partial sweep's deaths count in expectation.
	c.CountPartialSweepDeaths = true
	// #8441: and the life its own death triggers take from the bot.
	c.PriceSweepOwnDeathLoss = true
	// #9044: the X and the drains are one loss.
	c.JoinSweepLifeLoss = true
	// #6566: no removal at its own permanent.
	c.PriceOwnRemoval = true
	// #9989: and an undeclared spell's own-team pick is worth nothing.
	c.UnknownOwnPickZero = true
	// #7781: a removal cast's own picks come after opponents'.
	c.RemovalOrdersOwnLast = true
	// #10008: and a modal cast's removing mode counts.
	c.ModeRemovalOrdersOwnLast = true
	// #6849: and a bare modal mode reads the card's "remove".
	c.BareModesRemove = true
	// #6568: one-for-one removal at a token keeps half its price.
	c.TokenRemovalShare = 0.5
	// #7099: no second stun on a creature already stunned.
	c.StunSkipsStunned = true
	// data55: and no stun on the bot's own creature.
	c.StunSparesOwn = true
	// #7099: and no pick at what this combat already kills.
	c.PriceCombatDoom = true
	// #8591: nor at what a delayed trigger takes away this turn.
	c.RemovalSeesLeaving = true
	// #8073: a lord's death shrinks a damaged blocker into lethal.
	c.DamageLordShrink = true
	// #10330: an opponent's Wrathful Raptors hands the damage back.
	c.DamageReflectBack = true
	// #6699: no destroy at an indestructible permanent.
	c.PriceDestroyIndestructible = true
	// #8669: and what a destroy row's pick's controller keeps.
	c.DestroyRowsSeeKeptPicks = true
	// #6917: and less what its own death makes.
	c.PriceVictimDies = true
	// #7810: and less the creature its death steals.
	c.PriceVictimSteals = true
	// #8831: and less the cards its death gives.
	c.PriceVictimCards = true
	// #6764: Deflecting Swat's new target, Merrow Reejerey's tap.
	c.PriceRedirectChoices = true
	c.PriceSweepOpponentDamage = true
	// #10064: an emperor's swept board counts once.
	c.SweepEmperorBoardOnce = true
	c.DestroyAnotherOnly = true
	c.RemovalRowsHarmOwn = true
	// #10391: the bot's Aura on an opponent's creature is a card lost.
	c.OwnAttachLossAtCard = true
	// #10065: nor for a -1/-1 counter its cost removes.
	c.OwnPickCounterRow = true
	// #7611: a vigilant bounce-off goes at the planeswalker.
	c.WalkerBounceOff = true
	c.FightRowsHarmOwn = true
	c.FightRowsReadEnrage = true
	c.FightRowsReadOutcome = true
	c.FightPayoffReadsOutcome = true
	c.FightDeathReadsOutcome = true
	c.FightReflectsDamage = true
	// #6719: Seal of Cleansing waits for a threat.
	c.OneShotAnswersWait = true
	// #6763: fights, pings, Terastodon, Druid Class and Bojuka Bog.
	c.PriceTargetOutcomes = true
	// #6699: -1/-1 counters on the creature they cost least.
	c.PriceShrinkPicks = true
	// #7615: and a creature they kill pays its death rows.
	c.ShrinkPicksCreditDeaths = true
	// #6968: a tap is worth what it stops.
	c.PriceTapPicks = true
	// #9596: and a modal row's tap bullet.
	c.TapPicksReadChosenMode = true
	// #6924: Alexios is the opponents' even while the bot holds it.
	c.PricePassingControl = true
	// #6924: and a sweep that takes it is the opponents' loss.
	c.SweepPassingControl = true
	// #6924: an answer kept for the Alexios the bot holds.
	c.KeepAnswerForPassing = true
	// #7840: but not for one the bot owns, which can't attack it.
	c.PassingControlSparesOwner = true
	// #3615: an edict row by what the opponents sacrifice.
	c.PriceEdictRows = true
	// #8187: and a greatest-power edict by the creature it takes.
	c.PriceGreatestPowerEdict = true
	// #9684: a commander cast pays for an opponent's ready edict row.
	c.CommanderWaitsOutReadyEdict = true
	// #7025: a trigger does not repeat a pick its batch-mate takes.
	c.SpreadTriggerPicks = true
	// #6703: a counted sweep is priced by its count.
	c.CountSweeps = true
	// #6700: a bite's damage comes from the biter.
	c.PriceBites = true
	// #8308: and a bite after its counter reads the grown power.
	c.PriceBiterCounters = true
	// #6763: a fight prompt and Summoner's Sending's counter.
	c.PriceFightPrompts = true
	// #9124: an attacker in a lethal swing does not fight Grothama.
	c.FightPromptKeepsKill = true
	c.PriceUpkeepEdicts = true
	// #6596: instant removal waits for an opponent's turn.
	c.HoldInstantRemoval = true
	c.OwnRemovalKeepsNoProxy = true
	c.OpenedAttackMeetsReturn = true
	c.UpToRemovalNeedsPick = true
	c.WeakPickKeepsCard = true
	c.OwnPickKeepsHold = true
	c.TargetsPriceLifespan = true
	c.RestrictRowStopsCombat = true
	// #9479: off, the bot won 37 of 96 games with it on
	// (docs/bot-measurements/9479-a-tap-spell-is-worth-the-attack-it-stops.md).
	c.PriceTapSpells = false
	// #6696: leftover mana does not spend a removal card.
	c.LeftoverKeepsAnswers = true
	// #8612: and a bare modal bullet reads the card's "remove".
	c.LeftoverReadsBareModes = true
	// #9933: nor a wipe.
	c.LeftoverKeepsWipes = true
	// #9818: an instant sweep waits for the end step before the bot's turn.
	c.SweepWaitsForMyUntap = true
	// #9818, owner 12-30: a minor attack no longer lets it go, and a
	// tapped-out counter seat does.
	c.SweepHoldsMinorAttacks = true
	c.SweepAttackLifeShare = sweepAttackLifeShare
	c.SweepReleasesWhileCountersTapped = true
	// #10320: in its own combat, only for a blocker it clears.
	c.SweepOwnCombatNeedsBlocker = true
	// #10401: Evacuation waits for the opponents' combat.
	c.SweepSparesOwnAttackers = true
	c.KeepAnswers = true
	c.KeepAnswerThreat = keepAnswerThreat
	// #8227: and a sorcery answer too.
	c.KeepSorceryAnswers = true
	// #8438: and an overload card on its own bar.
	c.KeepOverloadAnswers = true
	// #8444: removal is not priced for a spent enters trigger.
	c.RemovalDropsSpentRows = true
	// #6696: a counter at Grave Pact by the creatures it takes.
	c.PriceEdictEngines = true
	// #7206: Pongify at its own creature the stack already takes.
	c.SalvageDoomedOwn = true
	// #10366: not under a bounce, which keeps the card.
	c.SalvageSkipsBounce = true
	// data86: and not under a removal that gives as much back.
	c.SalvageNetsDoomReturn = true
	// #9880: and not under a trigger or activation that gives as much back.
	c.SalvageNetsAbilityReturn = true
	// #10085: and not a second time over its own salvage on the stack.
	c.SalvageReadsOwnSalvage = true
	// #7749: a tapped land it destroys is lost untapped.
	c.OwnLossUntapped = true
	// data70: an opponent's tapped rock is removed untapped too.
	c.OpposingLossUntapped = true
	// #6770: what the bot can activate later leaves a held answer's mana.
	c.LaterActivationsKeepAnswer = true
	// #6770: nor does a tapped surveil the end step makes as well.
	c.LaterCardFlowKeepsAnswer = true
	// #6770: an activation leaves a held counterspell's mana.
	c.ActivationsKeepAnswer = true
	// #7150: one colourless mana answers no kill.
	c.MarginReadsAnswerMana = true
	// #7025: a threatened creature is worth its attack this turn, not its
	// removal.
	c.PriceThreatens = true
	// #7712: its sacrifice outlet is on the battlefield.
	c.ThreatenBoardOutlets = true
	// #9417: a steal declared until end of turn is no lasting one.
	c.DeclaredThreatensAreBrief = true
	// #9418: "that much damage" is worth what it kills.
	c.PriceTriggerDamage = true
	// #7629: an edict goes where it takes the most.
	c.AimEdictsByLoss = true
	// #7627, #7629: declared taps and edicts, the attack a tap opens, and
	// a Seal kept for a creature.
	c.PriceTapEntries = true
	c.FreeTapNeedsBlock = true
	// bot132: heads-up, a goad only of an attack the bot holds.
	c.HeadsUpGoadNeedsHold = true
	// #7627: and a trigger's goad pick, heads-up, by the same reading.
	c.HeadsUpGoadPicks = true
	// judged143: and a goad Aura's pump and goad, heads-up, by the same
	// reading.
	c.HeadsUpGoadAuraIsGift = true
	// #8731: and never at the teammate's biggest body.
	c.GoadSparesTeammate = true
	// #10118: and a pick of the team's own creature is a cost.
	c.TeamGoadPickCost = true
	// #10151: and at a free-for-all table, of the bot's own creature.
	c.OwnGoadPickCost = true
	c.OpenedAttackBeatsOthers = true
	c.PriceEdictEntries = true
	c.SealsKeepForCreatures = true
	// #7099: a ping that only feeds an enrage creature is a loss.
	c.DamageFeedsPayoffs = true
	// #7022: a stolen permanent leaves with its owner.
	c.StealLeavesWithOwner = true
	c.PriceHeldSteals = true
	c.PriceOwnHolders = true
	// #7782: a steal at its own permanent does nothing.
	c.StealOwnDeclined = true
	// #8570: an activated steal at its own permanent does nothing.
	c.StealRowOwnDeclined = true
	// #7099: a pick in combat reads the damage already coming.
	c.DamagePicksReadCombat = true
	// #7296: damage that kills an opposing walker is worth the walker.
	c.DamageKillsWalker = true
	c.DoomedTapRows = true
	// #6719: Krenko beside Purphoros at 6 life is priced at LethalClockFloor
	// or more.
	c.PriceLethalTokenEngine = true
	// #7633: so is Scrawling Crawler when the next draws kill the bot.
	c.PriceLethalDrawPunisher = true
	// #10034: and Mirkwood Bats when last round's drains were the bot's life.
	c.SeenDrainKills = true
	// #6767: Syr Konrad under a Bojuka Bog trigger at 1 life is answered.
	c.AnswerGraveyardKill = true
	c.RemovalConfidence = 0.80
	c.DamageToPlayer = 1.20
	// #8054: a declared removal spell's target is lost for certain.
	c.DeclaredRemovalDooms = true
	// #9293: and an enters trigger that destroys.
	c.EntersRemovalDooms = true
	// #8100: "destroy all creatures with flying" spares the rest.
	c.SweepOnlyKeyword = true
	// #8191: "each creature without flying" spares the fliers.
	c.SweepSparesKeyword = true
	// #8368: and SparesCounter.
	c.SweepSparesCounter = true
	// #9123: and the type the bot names for Kindred Dominance.
	c.ChosenTypeSweepPricesPick = true
	// The mixed-table study (#3615): Warren Soultrader's 1 life.
	c.DoomedLifeOutlets = true
	// #7372: no dying-anyway bar for a token made in response.
	c.DoomedAtFirstSight = true
	c.DoomedCounters = true
	c.DoomedCounterBar = -1.00
	// #8143: and the outlet offers that payment on a wide board.
	c.FuelOrderSeesDoom = true
	// #9463: nor is a creature shrunk this turn the cheapest to give up.
	c.FuelReadsLastingBody = true
	// #8222: and a destroy sees what its pick's controller keeps.
	c.DestroySeesKeptPicks = true
	// #8665: and the undying and persist creatures that come back.
	c.RemovalSeesDeathReturns = true
	// #8667: and the shield a kill only takes.
	c.RemovalSeesShields = true
	// #8670: and combat sees the same shields.
	c.CombatSeesShields = true
	// #9010: and an Aura's umbra armor.
	c.ShieldsSeeUmbraArmor = true
	c.PriceAnswers = true
	c.PriceAnswerOnlyRows = true
	// #7620: a stun is not removal, a life-loss draw waits for combat,
	// and loyalty is spent before a swing that ends the game.
	c.PriceStunRows = true
	// #7381: an entering creature's power, as the damage it is.
	c.PriceEntryPowerDamage = true
	// judged33: removal before an equip gives its target shroud.
	c.RemovalBeforeShroud = true
	// judged42: a destroy row's cost is not what it does to its pick.
	c.DestroyLabelSkipsCost = true
	// judged40: an X-damage row with no counters to pay X deals 0.
	c.ZeroXDamageIsEmpty = true
	// #7456: a modal fight bullet is priced by who survives.
	c.PriceFightBullets = true
	c.SweepPicksSeat = true
	c.ReturnRemovalToHand = true
	c.OwnSweepDrains = true
	c.HeldSweepFeedsDrains = true
	c.ShrinkTheFodder = true
	c.ManaDenialByHand = true
	// #8103: an opposing rock's mana over the rounds left.
	c.RemovalPricesRockTurns = true
	// data51: Duneblast keeps the bot's best creature.
	c.DestroyRestKeepsBest = true
	// judged44: a creature its own Raptor kills as it enters keeps no body.
	c.DoomedCastBodies = true
	// #7627: a stun, goad, suspect or bounce where it does
	// something.
	c.StunReadsModeBullet = true
	// #7627: removal while its pick makes it cheap.
	c.DiscountReleasesRemoval = true
	c.CombatOverHoldsRemoval = true
	// #10335: nor at an attacker the bot's own creature holds.
	c.HeldAttackerKeepsRemoval = true
	// #7777: Mob Verdict is priced by the votes it expects.
	c.PriceVoteSweeps = true
	// #7682: a sweep is priced net of what it gives back.
	c.PriceSweepReturns = true
	// #7823: a multikicker's payoff once for each kick.
	c.PriceKickedEach = true
	c.AnswersByThreat = true
	c.LethalSwingKeepsRemoval = true
	c.RemovalRowsUpToN = true
	// #10369: and no best-pick swap onto a held sweep.
	c.HeldSweepKeepsCard = true
}

// answerBaseline turns off what BaselineConfig leaves out.
func answerBaseline(c *AnswerConfig) {
	// ADR 0126's amendment of 2026-10-08: a target priced by what the
	// purpose does to it.
	c.PriceTargetPurposes = false
	c.DamageChip = 0
	// #2679: removal net of what its target's controller gets back.
	c.NetRemoval = false
	c.PriceSweeps = false
	c.DeclaredRemovalDooms = false
	c.EntersRemovalDooms = false
	c.SweepOnlyKeyword = false
	c.SweepSparesKeyword = false
	c.SweepSparesCounter = false
	c.ChosenTypeSweepPricesPick = false
	c.DoomedLifeOutlets = false
	c.DoomedAtFirstSight = false
	c.DoomedCounters = false
	c.FuelOrderSeesDoom = false
	c.FuelReadsLastingBody = false
	c.DestroySeesKeptPicks = false
	c.RemovalSeesDeathReturns = false
	c.RemovalSeesShields = false
	c.CombatSeesShields = false
	c.ShieldsSeeUmbraArmor = false
	// ADR 0142 decision 6: declared answers.
	c.PriceAnswers = false
	c.PriceAnswerOnlyRows = false
	// #7620: stuns, life-loss draws and doomed loyalty as before.
	c.PriceStunRows = false
	c.PriceEntryPowerDamage = false
	c.PricePickedRemoval = false
	c.PricePlusMinusX = false
	c.RemovalNetsFaceDown = false
	c.RemovalByThreat = false
	c.PriceLordAnthems = false
	c.LordAnthemTargetOrder = false
	c.PriceCastMVDamage = false
	c.EnterDoomSkipsClock = false
	c.ReleaseMarkedKills = false
	c.HoldRemovalMana = false
	c.HoldRemovalEveryPick = false
	c.HoldRemovalSideCost = false
	c.ReleasePunisherKill = false
	c.HoldTakesCheapestCast = false
	c.HoldLastingExileCasts = false
	c.KeepWipeReserve = 0
	c.WipeReserveUnderPressure = false
	c.CounterWaryWipeUnderPressure = false
	c.SweepCommanderRecast = false
	c.WipeReserveThinsOnBoards = false
	c.ShieldHoldReadsSeenWipe = false
	c.CastReadsSeenWipe = false
	c.CastReadsReadySweep = false
	c.VotePlayersByThreat = false
	c.PriceSweepDrains = false
	c.FullestTargetSets = false
	c.PriceXLifeSweeps = false
	c.PriceEnterRemoval = false
	c.PriceEnterEdicts = false
	c.PriceCastEdictX = false
	c.PriceEnterDestroys = false
	c.PriceEnterSteals = false
	c.StealAtCheapestX = false
	c.PriceSagaChapterSweep = false
	c.KeepAnswersSkipsCounters = false
	c.KeepAnswersThroughStack = false
	c.KeepAnswersForCommanders = false
	c.KeepAnswersForLethalCommander = false
	c.KeepAnswersReadBareModes = false
	c.AnswerSymmetricDamage = false
	c.AnswerHandMill = false
	c.PricePowerSweeps = false
	c.PriceColoredSweeps = false
	c.SweepXFloor = false
	c.HeldSweepChargesBody = false
	c.ActivatedSweepNetsBoard = false
	c.RemovalStopsReadySweep = false
	c.CommanderWaitsOutStandingSweep = false
	c.PriceWastedTargets = false
	c.WasteAtSelfSacrifice = false
	c.EmptyEdictBullets = false
	c.ExileIgnoresIndestructible = false
	c.BounceIgnoresIndestructible = false
	c.PriceBounceTempo = false
	c.BounceModesIgnoreIndestructible = false
	c.ThreatReadsItemRemoval = false
	c.IndestructibleReadsItemText = false
	c.ShrinksAreDeaths = false
	c.PriceForeignPermanentPicks = false
	c.PriceActivatedSweepDrains = false
	c.PriceSweepAftermath = false
	c.PriceSweepOpposingDeathTokens = false
	c.CountPartialSweepDeaths = false
	c.PriceSweepOwnDeathLoss = false
	c.JoinSweepLifeLoss = false
	c.PriceOwnRemoval = false
	c.UnknownOwnPickZero = false
	c.RemovalOrdersOwnLast = false
	c.ModeRemovalOrdersOwnLast = false
	c.BareModesRemove = false
	c.TokenRemovalShare = 1
	c.StunSkipsStunned = false
	c.StunSparesOwn = false
	c.PriceCombatDoom = false
	c.RemovalSeesLeaving = false
	c.DamageLordShrink = false
	c.DamageReflectBack = false
	c.PriceDestroyIndestructible = false
	c.DestroyRowsSeeKeptPicks = false
	c.PriceVictimDies = false
	c.PriceVictimSteals = false
	c.PriceVictimCards = false
	c.PriceRedirectChoices = false
	c.PriceSweepOpponentDamage = false
	c.SweepEmperorBoardOnce = false
	c.DestroyAnotherOnly = false
	c.RemovalRowsHarmOwn = false
	c.OwnAttachLossAtCard = false
	c.OwnPickCounterRow = false
	c.WalkerBounceOff = false
	c.FightRowsHarmOwn = false
	c.FightRowsReadEnrage = false
	c.FightRowsReadOutcome = false
	c.FightPayoffReadsOutcome = false
	c.FightDeathReadsOutcome = false
	c.FightReflectsDamage = false
	c.OneShotAnswersWait = false
	c.PriceTargetOutcomes = false
	c.PriceShrinkPicks = false
	c.ShrinkPicksCreditDeaths = false
	c.PriceTapPicks = false
	c.TapPicksReadChosenMode = false
	c.PricePassingControl = false
	c.SweepPassingControl = false
	c.KeepAnswerForPassing = false
	c.PassingControlSparesOwner = false
	c.PriceEdictRows = false
	c.PriceGreatestPowerEdict = false
	c.CommanderWaitsOutReadyEdict = false
	c.SpreadTriggerPicks = false
	c.CountSweeps = false
	c.PriceBites = false
	c.PriceBiterCounters = false
	c.PriceFightPrompts = false
	c.FightPromptKeepsKill = false
	c.PriceUpkeepEdicts = false
	c.HoldInstantRemoval = false
	c.OwnRemovalKeepsNoProxy = false
	c.OpenedAttackMeetsReturn = false
	c.UpToRemovalNeedsPick = false
	c.WeakPickKeepsCard = false
	c.OwnPickKeepsHold = false
	c.TargetsPriceLifespan = false
	c.RestrictRowStopsCombat = false
	c.PriceTapSpells = false
	c.LeftoverKeepsAnswers = false
	c.LeftoverReadsBareModes = false
	c.LeftoverKeepsWipes = false
	c.SweepWaitsForMyUntap = false
	c.SweepHoldsMinorAttacks = false
	c.SweepAttackLifeShare = sweepAttackLifeShare
	c.SweepReleasesWhileCountersTapped = false
	c.SweepOwnCombatNeedsBlocker = false
	c.SweepSparesOwnAttackers = false
	c.KeepAnswers = false
	c.KeepSorceryAnswers = false
	c.KeepOverloadAnswers = false
	c.RemovalDropsSpentRows = false
	c.PriceEdictEngines = false
	c.SalvageDoomedOwn = false
	c.SalvageSkipsBounce = false
	c.SalvageNetsDoomReturn = false
	c.SalvageNetsAbilityReturn = false
	c.SalvageReadsOwnSalvage = false
	c.OwnLossUntapped = false
	c.OpposingLossUntapped = false
	c.LaterActivationsKeepAnswer = false
	c.LaterCardFlowKeepsAnswer = false
	c.ActivationsKeepAnswer = false
	c.MarginReadsAnswerMana = false
	c.PriceThreatens = false
	c.ThreatenBoardOutlets = false
	c.DeclaredThreatensAreBrief = false
	c.PriceTriggerDamage = false
	c.AimEdictsByLoss = false
	c.PriceTapEntries = false
	c.FreeTapNeedsBlock = false
	c.HeadsUpGoadNeedsHold = false
	c.HeadsUpGoadPicks = false
	c.HeadsUpGoadAuraIsGift = false
	c.GoadSparesTeammate = false
	c.TeamGoadPickCost = false
	c.OwnGoadPickCost = false
	c.OpenedAttackBeatsOthers = false
	c.PriceEdictEntries = false
	c.SealsKeepForCreatures = false
	c.DamageFeedsPayoffs = false
	c.StealLeavesWithOwner = false
	c.PriceHeldSteals = false
	c.PriceOwnHolders = false
	c.StealOwnDeclined = false
	c.StealRowOwnDeclined = false
	c.DamagePicksReadCombat = false
	c.DamageKillsWalker = false
	c.DoomedTapRows = false
	c.PriceLethalTokenEngine = false
	c.PriceLethalDrawPunisher = false
	c.SeenDrainKills = false
	c.AnswerGraveyardKill = false
	c.RemovalBeforeShroud = false
	c.DestroyLabelSkipsCost = false
	c.ZeroXDamageIsEmpty = false
	c.PriceFightBullets = false
	c.SweepPicksSeat = false
	c.ReturnRemovalToHand = false
	c.OwnSweepDrains = false
	c.HeldSweepFeedsDrains = false
	c.ShrinkTheFodder = false
	c.ManaDenialByHand = false
	c.RemovalPricesRockTurns = false
	c.DestroyRestKeepsBest = false
	c.DoomedCastBodies = false
	c.StunReadsModeBullet = false
	c.DiscountReleasesRemoval = false
	c.CombatOverHoldsRemoval = false
	c.HeldAttackerKeepsRemoval = false
	c.PriceVoteSweeps = false
	c.PriceSweepReturns = false
	c.PriceKickedEach = false
	c.AnswersByThreat = false
	c.LethalSwingKeepsRemoval = false
	c.RemovalRowsUpToN = false
	c.HeldSweepKeepsCard = false
}
