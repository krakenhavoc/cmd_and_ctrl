package heuristic

// StackConfig holds the switches and numbers for counterspells, and
// reading what is on the stack. Config embeds it.
type StackConfig struct {
	// HoldRemovalThroughStack keeps held instant removal held through an
	// opponent's spell or ability on the stack unless that item targets
	// the removal's pick (stack_hold.go, #6691). Off releases it for
	// anything of an opponent's on the stack, as #6596 did. On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-removalonstack`.
	HoldRemovalThroughStack bool
	// CastPunisherReleasesHold lets held instant removal go at an opposing
	// cast payoff that hurts the bot, or a doubler of one, while its
	// trigger is on the stack in its controller's turn
	// (cast_punisher_hold.go, #8506). On in DefaultConfig; off in
	// BaselineConfig and the arena's
	// `heuristic-without:CastPunisherReleasesHold`.
	CastPunisherReleasesHold bool
	// DrainReleasesHold widens CastPunisherReleasesHold to a death-payoff
	// drain (drain_punisher_hold.go, #10375): in an opponent's turn, with
	// that opponent's drain trigger reaching the bot on the stack, held
	// instant removal at that drain payoff or at its controller's
	// sacrifice outlet is let go. Off (the baseline and
	// `heuristic-without:DrainReleasesHold`) Cyclonic Rift stayed held
	// through a Woe Strider loop into Cruel Celebrant, 19 life to 6.
	DrainReleasesHold bool
	// StackFightReflectAnswer credits removal at a fighter in an
	// opponent's fight on the stack with the damage the fight would
	// reflect at the bot (Brash Taunter), lets the hold go and keeps
	// KeepBestPick from moving it to a pick worth less than
	// InCombatPickRatio times as much (stack_fight_reflect.go, #10060). On
	// in DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-without:StackFightReflectAnswer`.
	StackFightReflectAnswer bool
	// ReadsManaValueCounters declines a cast that a permanent on the
	// battlefield counters for its mana value, whoever controls it
	// (Chalice of the Void), and charges a Chalice's X the bot's own cards
	// at that mana value, in hand and in the command zone
	// (chalice_counters.go, #9047). On in DefaultConfig; off in
	// BaselineConfig and the arena's
	// `heuristic-without:ReadsManaValueCounters`.
	ReadsManaValueCounters bool
	// CounterGuardsKill holds a counterspell at KillGuardValue, at the
	// chance an opponent facing its death casts an answer, while the
	// bot's next swing already kills the one opponent left
	// (kill_guard.go, #6770): Swan Song kept up over Courser of Kruphix.
	// On in DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-nokillguard`.
	CounterGuardsKill bool
	// KillGuardValue is what a counterspell guarding that kill is worth
	// when it is cast (CounterGuardsKill).
	KillGuardValue float64
	// CounterGuardsLife holds a counterspell at KillGuardValue while an
	// opponent with cards in hand has creature-enter payoffs (Impact
	// Tremors, Purphoros) that deal at least the bot's life, at the
	// chance that opponent casts a creature (life_guard.go, #6770): Arcane
	// Denial kept up over an equip at 1 life. On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-nolifeguard`.
	CounterGuardsLife bool
	// CounterGuardsSignature holds a counterspell at KillGuardValue while
	// an opponent's castable team-pump signature spell (Overrun in its
	// command zone, its Oathbreaker on the battlefield) turns that
	// opponent's next attack into the bot's death (signature_guard.go,
	// #10179): Swan Song kept up over Hangarback Walker. On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-without:CounterGuardsSignature`.
	CounterGuardsSignature bool
	// CounterReanimations prices a counter at an opponent's spell with a
	// declared reanimation (Dread Return, Reanimate) at no less than the
	// body it returns, times the leader boost (counter_puts.go, #7203).
	// On in DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-pumpcountersflat`.
	CounterReanimations bool
	// SalvageYieldsToOwnAnswer keeps SalvageDoomedOwn's price off the
	// bot's own commander while the bot itself can cast a counter at the
	// removal that dooms it: the counter keeps the commander, the salvage
	// turns it into a token and a tax step (salvage_answer.go, #7324). On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-salvageoveranswer`.
	SalvageYieldsToOwnAnswer bool
	// CounterOpposingShields prices a counter at the spell that saves an
	// opposing permanent from the bot's own spell by that permanent
	// (counter_shield.go, #7629). On in DefaultConfig; off in
	// BaselineConfig and the arena's
	// `heuristic-without:CounterOpposingShields`.
	CounterOpposingShields bool
	// LifeSaveReadsStack adds the damage and life loss opponents' items
	// on the stack declare at the bot (a burn spell, a targeted drain) to
	// the loss DrawSavesFromLethal's life gain must outlive
	// (stack_life_save.go, #7087). On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-nostacklifesave`.
	LifeSaveReadsStack bool
	// StackRowsLoseEachOpponent counts the damage and life loss to each
	// opponent that an opponent's triggered or activated item on the
	// stack declares (Aurelia, the Law Above's 3 at five attackers) in
	// the life the stack takes from the bot, as a spell's already is
	// (stack_row_loss.go, #10030). On in DefaultConfig; off in
	// BaselineConfig and the arena's
	// `heuristic-without:StackRowsLoseEachOpponent`.
	StackRowsLoseEachOpponent bool
	// PriceStackDoom prices removal at a permanent the stack already
	// removes at nothing, and counts damage already on its way toward a
	// damage pick's kill (stack_doom.go, #3615): the second Lightning
	// Bolt at a Bear another seat has just Bolted. On in DefaultConfig;
	// off in BaselineConfig and the arena's `heuristic-nostackdoom`.
	PriceStackDoom bool
	// PriceStackSweeps scales removal at a permanent by what a declared
	// sweep already on the stack leaves of it, from either side, and
	// prices one the sweep takes whole at nothing (stack_sweep.go,
	// #7070): Mortify at a creature under the bot's own Wrath of God.
	// On in DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-nostacksweeps`.
	PriceStackSweeps bool
	// SweepCountsCreatures reads a sweep whose amount is the number of
	// creatures on the battlefield (game.SweepCountCreaturesOnBattlefield,
	// Chain Reaction) at that count, for its cast and on the stack
	// (sweep_count_creatures.go, #9934). Off, it is read as the partial
	// destroy the card declared before: half of every creature. On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-without:SweepCountsCreatures`.
	SweepCountsCreatures bool
	// PriceCounterRelevance prices countering an opponent's spell at
	// nothing when a counter from another seat already targets it, or
	// when its every target belongs to a seat that is neither the bot
	// nor its caster (counter_relevance.go, #3615): Mana Drain and then
	// Counterspell on one Anguished Unmaking at a third seat's creature.
	// On in DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-nocounterrelevance`.
	PriceCounterRelevance bool
	// PriceCounterThreat prices a counter on an opponent's spell by what
	// the spell would do to the bot (counter_threat.go, #6657): a sweep by
	// what it removes from each seat, a spell at the bot's permanents by
	// what it removes, a permanent by its body, anything else by its size,
	// instead of the flat CounterValue; and keeps a counter for a spell
	// priced at KeepCounterThreat or more, shared among the counters the
	// bot can point at it. On in DefaultConfig; off in BaselineConfig and
	// the arena's `heuristic-nocounterthreat`.
	PriceCounterThreat bool
	// CounterPricesAuraGrant prices countering an opponent's Aura spell
	// cast on its own creature by what the Aura gives that creature
	// (double strike, a power bonus, evasion) when the creature can then
	// attack the bot with no creature of the bot's able to block it
	// (aura_grant.go, #7072): Battle Mastery on Aurelia. Needs
	// PriceCounterThreat. On in DefaultConfig; off in BaselineConfig and
	// the arena's `heuristic-auraasbody`.
	CounterPricesAuraGrant bool
	// KeepCounterThreat is the price a spell needs for the bot's only
	// counter (counter_threat.go).
	KeepCounterThreat float64
	// PriceCounterSaves prices a counter by what it saves (#6717,
	// counter_saves.go): a target of the bot's that another opponent's
	// pending removal takes anyway is saved by nothing; a mana rock for a
	// caster who already has the mana it wants is priced at the ramp a
	// late rock is; the kept counter's reserve still applies when the
	// opponents' hands are empty, at the share their next draws are; and
	// a pay-unless counter (Purpose.CounterUnlessPays) is not kept while
	// its target's controller cannot pay. On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-flatcounters`.
	PriceCounterSaves bool
	// PriceUncounterable prices a counter at a spell or ability that
	// can't be countered (cant_be_countered on its stack item) at
	// nothing, and declines a cast whose every pick is one
	// (uncounterable.go, #7027). On in DefaultConfig.
	PriceUncounterable bool
	// CounterBarAtMe lets a counter whose every target is an opponent's
	// spell aimed at the bot (a sweep that costs it, a spell at it or its
	// permanents or spells) clear PassThreshold instead of
	// InstantThreshold (counter_bar.go, #6657): that spell has no later
	// window, and keepsCounter already prices the wait for a bigger
	// threat. On in DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-instantcounterbar`.
	CounterBarAtMe bool
	// StackShrinkPicks sums the toughness that several picks of one move
	// take from the same opposing creature until end of turn, and prices
	// the creature once, as removed when the sum kills it
	// (stacked_shrinks.go, #7086): Eldrazi Confluence's +3/-3 three times
	// on one creature. On in DefaultConfig; off in BaselineConfig and the
	// arena's `heuristic-nostackshrinks`.
	StackShrinkPicks bool
	// CounterOfferBarsAttacks charges an opponent's counter offer whose
	// rider bars the accepting player's attacks at that opponent (Orzhov
	// Advokist, Noble Heritage) the attacks it gives up: one hit of each
	// creature that could attack that seat, divided among the live
	// opponents (counter_offer_bar.go, #7208). On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-counteroffersfree`.
	CounterOfferBarsAttacks bool
	// PriceStackRemoval extends PriceStackDoom to undeclared removal: a
	// pending instant or sorcery that declares it removes
	// (AnswerRemove) and declares nothing else for its pick takes that
	// permanent (stack_doom.go, #3615), so the bot adds no Doom Blade
	// to its own Anguished Unmaking. On in DefaultConfig; off in
	// BaselineConfig and the arena's `heuristic-nostackremoval`.
	PriceStackRemoval bool
	// AbilitiesOnStack reads what an activated ability already on the
	// stack does to its pick (own_stack.go, #6750): a graveyard exile at a
	// card the bot's own stack item already targets is worth nothing, and
	// stack_doom.go counts a pending activation's declared damage or
	// exile as it counts a spell's. Off stacked Scavenging Ooze's exile
	// at one card 27 times in one upkeep and four Walking Ballista pings
	// at a 2/1. A Ninja's ninjutsu is not activated again while its
	// first activation is on the stack (#6998). On in DefaultConfig; off
	// in BaselineConfig and the arena's `heuristic-restack`.
	AbilitiesOnStack bool
	// GrantsOnStack prices a second activation of a row with no picks that
	// declares only a combat grant (Aethersphere Harvester's "Pay {E}: This
	// Vehicle gains lifelink until end of turn") below a pass while the
	// bot's own activation of it is still on the stack (own_stack.go,
	// #7353, data36): the keyword does not stack. Off, the row went 26 times in
	// one declare-attackers step and the CR 732 breaker stopped the table.
	// On in DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-restackgrants`.
	GrantsOnStack bool
	// RestacksAcrossCopies extends AbilitiesOnStack's restack refusal to an
	// activation of the same row from another permanent the bot controls,
	// and to a pick the row only restricts until end of turn (own_stack.go,
	// #8376): three Endbringers' "can't attack or block" at one Ancient
	// Stone Idol. On in DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-without:RestacksAcrossCopies`.
	RestacksAcrossCopies bool
	// StackDestroyRows extends PriceStackDoom's read of the stack to two
	// destroys it missed (stack_destroy_rows.go, #7831): an opponent's
	// activated row that declares destroys_target (Ugin, the Ineffable's
	// −3) and an enters trigger whose source declares
	// enters_removes_creature or enters_destroys (Lamentation). Pongify
	// went at a creature Lamentation's trigger was already destroying.
	// Needs PriceStackRemoval and AbilitiesOnStack. On in DefaultConfig;
	// off in BaselineConfig and the arena's
	// `heuristic-without:StackDestroyRows`.
	StackDestroyRows bool
	// StackDoomReadsEachExile extends it to an enters trigger that exiles
	// up to one permanent of each opponent (doomed_twice.go, #9182):
	// Bronzebeak Foragers, Grasp of Fate. Off (the baseline and
	// `heuristic-without:StackDoomReadsEachExile`), the bot aimed Path to
	// Exile at a creature its own Foragers trigger was exiling.
	StackDoomReadsEachExile bool
	// EachExileWaitsForWard has that read wait, as DoomWaitsForWard does
	// for the rest (doom_ward.go), while a ward trigger above the item may
	// counter it (doomed_twice.go, #9971): Bronzebeak Foragers' trigger at
	// the bot's Felix Five-Boots, with Felix's ward {2} above it, no longer
	// reads Felix as lost, so the bot does not exile Felix itself with
	// Reality Shift for a face-down 2/2. On in DefaultConfig; off in
	// BaselineConfig.
	EachExileWaitsForWard bool
	// StackActivatedRemoval extends it to an activated ability that
	// declares it removes its target by exile or by destroying it
	// (activated_removal_doom.go, #9574): Soul Snare, Stalking Leonin. Off
	// (the baseline and `heuristic-without:StackActivatedRemoval`), Path
	// to Exile went at the creature the Leonin was already exiling. Needs
	// PriceStackRemoval and AbilitiesOnStack.
	StackActivatedRemoval bool
	// CreditUndoneExiles adds, to removal at the source of an opponent's
	// pending "exile … until this leaves the battlefield", what that keeps
	// of the bot's side, lets held removal go for it, and reads the bot's
	// commander as not lost while such a move is on offer
	// (undone_exiles.go, #9449): Pongify at Bronzebeak Foragers, not at the
	// Omo its trigger exiles. On in DefaultConfig; off in BaselineConfig
	// and the arena's `heuristic-without:CreditUndoneExiles`.
	CreditUndoneExiles bool
	// ReadsPendingAnswers counts a token that a pending item returns to its
	// owner's hand as removed, whichever mode or trigger does it, and prices
	// a bounce or a flicker at the permanent a teammate's pending Aura
	// targets less what the Aura does (pending_answers.go, #9690): Putrefy
	// at a Hullbreaker Horror's pick, Ephara's Dispersal under a teammate's
	// Darksteel Mutation. The first needs PriceStackRemoval and
	// AbilitiesOnStack. On in DefaultConfig; off in BaselineConfig and the
	// arena's `heuristic-without:ReadsPendingAnswers`.
	ReadsPendingAnswers bool
	// MateCombatRemoval has PendingCombatRemoval read a teammate's pending
	// Labyrinth of Skophos too (combat_removal_pending.go, #9574). Changes
	// nothing without a teammate. On in DefaultConfig; off in
	// BaselineConfig and `heuristic-without:MateCombatRemoval`.
	MateCombatRemoval bool
	// StackSelfSacrifice extends PriceStackDoom's read of the stack to a
	// permanent's own trigger that sacrifices it because its controller
	// can't pay (self_sacrifice_doom.go, #7963): Eldrazi Monument's
	// upkeep "sacrifice a creature. If you can't, sacrifice this
	// artifact" with no creature on its side, or Fading with no fade
	// counter left. Assassin's Trophy went at such a Monument. On in
	// DefaultConfig; off in BaselineConfig and the arena's
	// `heuristic-without:StackSelfSacrifice`.
	StackSelfSacrifice bool
	// DoomSkipsCounteredSpells leaves out of the doom read (dyingAnyway,
	// itemDooms) a spell that a pending trigger above it will counter
	// (its counters_spell names it: Chalice of the Void, #7855), unless
	// the spell can't be countered. Off (the baseline and
	// `heuristic-without:DoomSkipsCounteredSpells`) Swords to Plowshares
	// under a Chalice trigger dooms its target, and the bot sacrificed
	// Drowner of Hope "dying anyway" to a Swords the Chalice countered.
	DoomSkipsCounteredSpells bool
	// DoomWaitsForWard leaves out of the same read a spell or ability that
	// a ward trigger still above it may counter (its counters_item names
	// it), until that trigger has left the stack (doom_ward.go, #9176).
	// On in DefaultConfig; off in BaselineConfig and as the arena's
	// `heuristic-without:DoomWaitsForWard`.
	DoomWaitsForWard bool
	// DoomReadsTargetedCounters extends DoomSkipsCounteredSpells to a
	// targeted counterspell already on the stack (doom_targeted_counter.go,
	// bot241): a spell that an opponent's counterspell above it targets,
	// and that no counter in turn targets, takes nothing in stackHarmTo
	// and OwnSpellTakesPick. Access Denied at the bot's Baleful Mastery
	// left Beast Within off Ms. Bumbleflower, the pick the Mastery was
	// "already" exiling. Off (the baseline and
	// `heuristic-without:DoomReadsTargetedCounters`) a countered spell
	// still takes its pick.
	DoomReadsTargetedCounters bool
	// DoomReadsOwnPasser counts the bot's own items on the stack in
	// stackHarmTo for a permanent it controls whose control passes on at
	// the next upkeep (passesAway, #6924): removal it has already cast at
	// its Alexios dooms it, so a second removal at it is priced at nothing
	// (salvage_pending.go, #10085: Path to Exile, then Swords to
	// Plowshares, at one Alexios). On in DefaultConfig; off in
	// BaselineConfig and `heuristic-without:DoomReadsOwnPasser`.
	DoomReadsOwnPasser bool
	// RemovalPastCounter casts held removal while its pick's controller
	// can't pay for a counter ability it has on the battlefield.
	RemovalPastCounter bool
	// AnswerWaitsForOwnCopy holds a targeted activation while only the
	// bot's own items are on the stack and one is a permanent spell with
	// the same ability at another cost (answer_own_stack.go, #7587,
	// judged50: Steelbane Hydra's {2}{G} destroy with Wickerbough Elder's
	// {G} one about to arrive). Off (the baseline and
	// `heuristic-without:AnswerWaitsForOwnCopy`) it is activated at once.
	AnswerWaitsForOwnCopy bool
	// CounterReadsYield adds, to what countering a spell is worth, what
	// the declared rows (ADR 0241's `fires`, ADR 0243) of the permanent at
	// stake will yield its controller: the bot's own engine a removal
	// spell is aimed at, or the engine an opponent is casting
	// (counter_threat.go, opposing_yield.go's yieldFor, #7204). Off (the
	// baseline and the arena's `heuristic-counterbodyonly`) each is its
	// board value alone, and Consecrated Sphinx was a 4/6 flier not worth
	// a pitched Force of Negation.
	CounterReadsYield bool
	// CounterCommanderAtTax prices a counter at an opposing commander spell
	// as the bot's removal prices that commander once landed: its body
	// capped by commanderRemovalValue (counter_commander_tax.go, #9128).
	// Off in DefaultConfig and BaselineConfig: 48 blue-table games against
	// it off were 23 / 48 (docs/bot-measurements/9128-counter-commander-at-tax.md).
	CounterCommanderAtTax bool
	// CounterOneShotByEffect prices a noncreature permanent spell whose
	// every ability row is activated and sacrifices it (the row's
	// `sacrifice_self`) as a counter target like a nonpermanent spell of
	// its mana value, not by its body (counter_one_shot.go, #8495): a free
	// Fierce Guardianship no longer goes at a Wayfarer's Bauble. Off (the
	// baseline and `heuristic-without:CounterOneShotByEffect`) it is
	// priced as any utility permanent.
	CounterOneShotByEffect bool
	// CounterPlayerTargetByHarm prices an opponent's nonpermanent spell
	// whose only claim on the bot is a player target, and which declares
	// no purpose, like any other spell of its mana value
	// (counter_player_target.go, #8571): Negate no longer goes at a
	// Gitaxian Probe naming the bot. Off (the baseline and
	// `heuristic-without:CounterPlayerTargetByHarm`) every player target
	// of the bot is priced at CounterValue.
	CounterPlayerTargetByHarm bool
	// CounterPricesLifeLoss adds, to what countering an opponent's spell
	// is worth, the life it declares the bot loses (damage or life loss
	// to each opponent or at the bot, at its X) on the life curve, and
	// CrackBackDeath when that loss kills the bot; such a counter is never
	// kept (counter_life_loss.go, #8141). Off (the baseline and the
	// arena's `heuristic-without:CounterPricesLifeLoss`) Exsanguinate for
	// more than the bot's life was a sorcery priced by its mana value.
	CounterPricesLifeLoss bool
	// CounterProxyByManaPaid prices a counterspell cast for an
	// alternative cost by the mana that cost pays, not its printed mana
	// value, when the window also offers another card's cast for its
	// mana cost at the same spell. The mana-value proxy stands for the
	// spell, and a counterspell's spell is its target, priced on top, so
	// the proxy only ranked a pitched Force of Negation over a {U}
	// counter by the {1}{U}{U} it did not pay (counter_paid_proxy.go,
	// #8613). A pitch that is the only counter on offer keeps it. Off
	// (the baseline and `heuristic-without:CounterProxyByManaPaid`) the
	// bot pitched An Offer You Can't Refuse to Force at a Lightning
	// Strike the Offer alone would have countered.
	CounterProxyByManaPaid bool
	// StackTriggerSweeps reads a triggered stack item's declared sweep
	// (aiseat.TriggeredItemSweep: its row's, or its source's card-level
	// sweep when that is its only triggered row) wherever a spell's is
	// read: the "dying anyway" share of a sacrifice (stackSweepShare)
	// and the doom a permanent is first seen under (itemDooms). Off (the
	// baseline) only a spell's sweep counts, and the bot let Bane of
	// Progress's trigger take the Forger's Foundry it could have
	// sacrificed to Lobelia's drain (trigger_sweep.go, #7803, judged56).
	StackTriggerSweeps bool
	// StackExileIgnoresIndestructible reads a removal spell on the stack
	// that declares RemovesByExile as taking an indestructible permanent
	// too (stack_doom.go, data70): Anguished Unmaking exiles Thassa, God
	// of the Sea, so the bot does not spend Endbringer's "can't attack or
	// block" on the god its own spell is already exiling. A destroy still
	// leaves an indestructible permanent where it is. On in
	// DefaultConfig; off in BaselineConfig and
	// `heuristic-without:StackExileIgnoresIndestructible`.
	StackExileIgnoresIndestructible bool
	// CounterSavesCommander credits a counter at an opponent's removal
	// aimed at the bot's own commander with the commander's loss as
	// sacrificeLoss prices it: the untapped body, CommanderBonus and the
	// recast's tax (counter_commander.go, #8568, judged98). Off (the
	// baseline and `heuristic-without:CounterSavesCommander`) the save is
	// the commander's board price alone, and the bot held Swan Song while
	// Infernal Grasp took its attacking Veyran (−0.10).
	CounterSavesCommander bool
	// PayUnlessReadsOpenMana declines a pay-unless counter
	// (Purpose.CounterUnlessPays) whose every pick is an opponent's
	// spell whose controller has the tax in open or floating mana
	// (payable_tax.go, #9114, judged113). Off (the baseline and
	// `heuristic-without:PayUnlessReadsOpenMana`) such a pick is priced
	// as a hard counter, and the bot cast Spell Pierce at a Treasure
	// Cruise whose caster had 16 mana open.
	PayUnlessReadsOpenMana bool
	// PayUnlessModeReadsOpenMana reads a modal spell's pay-unless counter
	// mode (a mode's Purpose.CounterUnlessPays) the same way: a pick of
	// that mode at an opponent's spell whose controller can pay every
	// such tax aimed at their spells is priced at nothing, and a cast
	// whose every mode is such a counter at such a caster is declined
	// (payable_tax.go, #9119, judged113). Off (the baseline and
	// `heuristic-without:PayUnlessModeReadsOpenMana`) the pick is priced
	// as a hard counter, and Mystic Confluence countered a spell whose
	// caster had three open and paid.
	PayUnlessModeReadsOpenMana bool
	// CounterNetsRemovalGift credits a counter at an opponent's removal
	// aimed at a permanent of the bot's with the save less what the
	// removal's declared `returns` would give the bot: Pongify's 3/3 Ape,
	// Stroke of Midnight's 1/1, Path to Exile's land
	// (counter_forgone_gift.go, #9102, bot253). Off (the baseline and
	// `heuristic-without:CounterNetsRemovalGift`) the save is the
	// permanent's whole price, and Force of Negation kept Baleful Strix
	// from Pongify (+1.03).
	CounterNetsRemovalGift bool
	// PunisherNeedsCasts narrows CastPunisherReleasesHold to a punisher
	// whose controller has a card in hand or in the command zone
	// (cast_punisher_hold.go, #10369). Off (the baseline and
	// `heuristic-without:PunisherNeedsCasts`) a seat with nothing left to
	// cast let a Cyclonic Rift go at its Firebrand Archer (seed 484801204).
	PunisherNeedsCasts bool
}

// stackDefaults sets the shipped values.
func stackDefaults(c *StackConfig) {
	c.PriceStackDoom = true
	// #3615: no counter for a spell that spares the bot.
	c.PriceCounterRelevance = true
	c.PriceCounterThreat = true
	c.KeepCounterThreat = keepCounterThreat
	// #6717: a counter by what it saves.
	c.PriceCounterSaves = true
	// #7027: no counter at a spell that can't be countered.
	c.PriceUncounterable = true
	// #6657: a counter at a spell aimed at the bot takes the pass bar.
	c.CounterBarAtMe = true
	// #7086: shrinks on one creature add up.
	c.StackShrinkPicks = true
	c.CounterOfferBarsAttacks = true
	// #7070: removal skips what a sweep on the stack already takes.
	c.PriceStackSweeps = true
	// #9934: Chain Reaction at the number of creatures it counts.
	c.SweepCountsCreatures = true
	// #7072: an Aura spell is countered by what it gives its host.
	c.CounterPricesAuraGrant = true
	// #6750: an activation is not stacked on one that already takes
	// its pick.
	c.AbilitiesOnStack = true
	c.GrantsOnStack = true
	// #8376: nor on another copy's, nor at a pick it only restricts.
	c.RestacksAcrossCopies = true
	// #7831: a loyalty destroy and an enters destroy on the stack.
	c.StackDestroyRows = true
	// #9182: and an enters exile of each opponent's permanent.
	c.StackDoomReadsEachExile = true
	// #9971: and waits for a ward above it.
	c.EachExileWaitsForWard = true
	// #9574: and an activated destroy or exile, and a teammate's Labyrinth.
	c.StackActivatedRemoval = true
	c.CreditUndoneExiles = true
	// #9690: a bounced token is gone, and a teammate's Aura needs its host.
	c.ReadsPendingAnswers = true
	c.MateCombatRemoval = true
	// #7963: a permanent its own upkeep trigger sacrifices.
	c.StackSelfSacrifice = true
	// #3615: undeclared removal on the stack counts.
	c.PriceStackRemoval = true
	// #7855: a spell a Chalice trigger counters dooms nothing.
	c.DoomSkipsCounteredSpells = true
	// #9176: nor, for now, one a ward trigger may counter.
	c.DoomWaitsForWard = true
	c.DoomReadsTargetedCounters = true
	// #10085: and its own removal at an Alexios it holds.
	c.DoomReadsOwnPasser = true
	// #6691: an opponent's stack item releases it only when the item
	// targets its pick.
	c.HoldRemovalThroughStack = true
	// #8506: not from Guttersnipe pinging the bot in its own turn.
	c.CastPunisherReleasesHold = true
	// #10375: and a death-payoff drain looping on the stack.
	c.DrainReleasesHold = true
	// #10060: nor from an opponent's Brash Taunter fight aimed back at it.
	c.StackFightReflectAnswer = true
	// #9047: a one-drop under a Chalice of the Void on one is countered.
	c.ReadsManaValueCounters = true
	// #6770: a counterspell guards a kill set up for next turn.
	c.CounterGuardsKill = true
	c.KillGuardValue = 8.0
	// #6770: and against a creature whose enter payoffs kill it.
	c.CounterGuardsLife = true
	// #10179: and against an opponent's signature Overrun.
	c.CounterGuardsSignature = true
	c.CounterReanimations = true
	// data31: not while its own counter keeps the permanent.
	c.SalvageYieldsToOwnAnswer = true
	// #7629: a counter keeps the bot's own spell doing its work.
	c.CounterOpposingShields = true
	// #7087: and against a burn spell or drain on the stack.
	c.LifeSaveReadsStack = true
	// #10030: and a trigger's damage to each opponent.
	c.StackRowsLoseEachOpponent = true
	c.RemovalPastCounter = true
	// #7587: an activation waits for the bot's own cheaper copy of it.
	c.AnswerWaitsForOwnCopy = true
	// #7204: a counter saves an engine's yield, not its body alone.
	c.CounterReadsYield = true
	// #9128: off until the owner decides; `heuristic-with:CounterCommanderAtTax`.
	c.CounterCommanderAtTax = false
	// #8495: a one-shot "sacrifice this" permanent by what it does.
	c.CounterOneShotByEffect = true
	// #8571: and a Gitaxian Probe naming the bot by its mana value.
	c.CounterPlayerTargetByHarm = true
	// #8141: and the life a spell takes from the bot.
	c.CounterPricesLifeLoss = true
	c.CounterProxyByManaPaid = true
	// #7803: a triggered sweep dooms what it takes.
	c.StackTriggerSweeps = true
	// data70: an exile on the stack takes an indestructible pick.
	c.StackExileIgnoresIndestructible = true
	// #8568: a counter saves the commander's tax, not its body alone.
	c.CounterSavesCommander = true
	// #9114: no pay-unless counter at a caster who can pay.
	c.PayUnlessReadsOpenMana = true
	// #9119: nor a pay-unless counter mode at one.
	c.PayUnlessModeReadsOpenMana = true
	// #9102: less the token the removal would give the bot.
	c.CounterNetsRemovalGift = true
	// #10369: and only while its controller has something to cast.
	c.PunisherNeedsCasts = true
}

// stackBaseline turns off what BaselineConfig leaves out.
func stackBaseline(c *StackConfig) {
	c.PriceStackDoom = false
	c.PriceCounterRelevance = false
	c.PriceCounterThreat = false
	c.PriceCounterSaves = false
	c.PriceUncounterable = false
	c.CounterBarAtMe = false
	c.StackShrinkPicks = false
	c.CounterOfferBarsAttacks = false
	c.PriceStackSweeps = false
	c.SweepCountsCreatures = false
	c.CounterPricesAuraGrant = false
	c.PriceStackRemoval = false
	c.AbilitiesOnStack = false
	c.GrantsOnStack = false
	c.RestacksAcrossCopies = false
	c.StackDestroyRows = false
	c.StackDoomReadsEachExile = false
	c.EachExileWaitsForWard = false
	c.StackActivatedRemoval = false
	c.CreditUndoneExiles = false
	c.ReadsPendingAnswers = false
	c.MateCombatRemoval = false
	c.StackSelfSacrifice = false
	c.DoomSkipsCounteredSpells = false
	c.DoomWaitsForWard = false
	c.DoomReadsTargetedCounters = false
	c.DoomReadsOwnPasser = false
	c.HoldRemovalThroughStack = false
	c.CastPunisherReleasesHold = false
	c.DrainReleasesHold = false
	c.StackFightReflectAnswer = false
	c.ReadsManaValueCounters = false
	c.CounterGuardsKill = false
	c.CounterGuardsLife = false
	c.CounterGuardsSignature = false
	c.CounterReanimations = false
	c.SalvageYieldsToOwnAnswer = false
	c.CounterOpposingShields = false
	c.LifeSaveReadsStack = false
	c.StackRowsLoseEachOpponent = false
	c.RemovalPastCounter = false
	c.AnswerWaitsForOwnCopy = false
	c.CounterReadsYield = false
	c.CounterCommanderAtTax = false
	c.CounterOneShotByEffect = false
	c.CounterPlayerTargetByHarm = false
	c.CounterPricesLifeLoss = false
	c.CounterProxyByManaPaid = false
	c.StackTriggerSweeps = false
	c.StackExileIgnoresIndestructible = false
	c.CounterSavesCommander = false
	c.PayUnlessReadsOpenMana = false
	c.PayUnlessModeReadsOpenMana = false
	c.CounterNetsRemovalGift = false
	c.PunisherNeedsCasts = false
}
