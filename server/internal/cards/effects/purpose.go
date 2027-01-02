package effects

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// purpose.go — ADR 0126 §6: the registration guard for a declared
// Purpose. The type and what each field means are game/purpose.go.
//
// A card file declares a purpose in one of five slots:
//
//	Spec.Purpose                              the spell, or a permanent's enters effect
//	Spec.Modes.Options[i].Purpose             one bullet of a modal spell
//	Spec.AlternativeCosts[i].Purpose          the spell cast for that cost (overload)
//	Spec.Activated[i].Purpose                 an activated ability
//	Spec.Triggered[i].Purpose                 a triggered ability
//
// plus the modes of an activated or triggered ability. Like
// Completeness it is written by hand from the printed text, and the
// engine never reads it: it rides the wire for the bot (ADR 0033 §3).
//
// The guard refuses what nothing would read or what cannot be true,
// each at boot rather than as a bot that quietly misprices a card:
//
//   - a negative amount;
//   - more LandsUntapped than Lands (ADR 0136 §2);
//   - TutorsOntoBattlefield below zero or more than Tutors (#6665);
//   - TutorsLandToHand below zero, or with TutorsOntoBattlefield more
//     than Tutors (#7632);
//   - TutorsAnyCard below zero, or with TutorsOntoBattlefield and
//     TutorsLandToHand more than Tutors (#8588);
//   - ControllerLosesLife anywhere but an any-player activated row,
//     where the activator and the controller differ (ADR 0106), an
//     activated row of the controller's own, where it is the life one
//     activation loses its activator (#10344, Professor Onyx's +1), or a
//     your_first_main or your_upkeep trigger, where it is the life the
//     engine costs each turn (#7654, #8168), or a nontoken_creature_dies
//     trigger, where it is what one death costs (#8441), or a
//     you_attack_player trigger, where it is what one firing costs and
//     the bot keeps it from killing its own attacker's controller
//     (#10396, Demonic Covenant);
//   - DeathPayoff anywhere but a triggered row;
//   - a DiscardPayoff anywhere but a triggered row, or one that names
//     no cards, names them two ways, or pays nothing (ADR 0126's
//     amendment of 2026-10-06);
//   - a LandfallPayoff anywhere but a triggered row, or one that pays
//     nothing (a Cost or LandSubtype alone) or a negative amount
//     (#3072, #7135); a LandSubtype on any other payoff; a
//     CreatureSubtype off a CreatureEnterPayoff, or alone on one whose
//     row declares no Targets (#7317);
//   - a LifeGainPayoff anywhere but a triggered row, one that pays
//     nothing or a negative amount, or one that gains life (#4979);
//   - a TargetPunish anywhere but a triggered row, one that takes nothing
//     or more than one kind of amount, or an unknown Hits or Watches
//     (#9045); a CountersManaValue anywhere but a triggered row that
//     counters the spell it triggers on, or an unknown one (#9047);
//   - a Pump or PreventCombatDamageToSelf anywhere but a triggered or
//     activated row, or a Pump that gives nothing (ADR 0130's
//     amendment of 2026-10-07);
//   - PreventsCombatDamageOnly without AnswerPrevent (#7251), or
//     PreventsOnlyDamageToYou without it (#7313);
//   - BlockersFromCombat without AnswerMakesBlocker (#8052);
//   - GrowsFromPreventedDamage off the card or without ShieldsController
//     (#10373);
//   - DamagesUntargetedPlayer anywhere but the card, a spell's mode, or an
//     activated or triggered row (#7313);
//   - TapsCreature anywhere but an activated row, or beside Answers other
//     than AnswerRestrict (#8258);
//   - EdictPlayer off a triggered row, or without AnswerRemove (#7595);
//   - NeedsExiledCard off an activated row (#7459), or ExiledCardForToken
//     without it (#6665);
//   - SelfReturn off a triggered or activated row, to a zone other than
//     hand or battlefield, or with a negative life; and on an activated
//     row, a mana price that is not the row's own mana cost (#7242);
//   - NeedsAttackers off an activated row (#7573);
//   - RemovesAttacker off an activated row (#8302);
//   - EmptyWhen or TargetMills off an activated row of the controller's
//     own, an EmptyWhen that is no known case, a negative TargetMills, or
//     MillPlan anywhere but the card (#7613); EmptyWhen "without_targets"
//     anywhere but the card, or on a card with a clause that must pick a
//     target or with none (#8414);
//   - EachOpponentMills or EachOpponentMillsCounted anywhere but the card
//     or an activated row, or both at once, or Sweep.DamagesOpponents on
//     a sweep that deals no damage or a printed amount (#7655);
//   - SelfMillsCounted anywhere but a self_attacks row, of a count other
//     than source_power, or beside SelfMills (#8706); twice_cast_x is
//     allowed on an enters row instead (#10208);
//   - DeclineEmptiesLibrary off a triggered row, or (checked with the
//     row) on one that isn't a cumulative upkeep (#9312);
//   - ManaOnly anywhere but the card, or without exactly AnswerValue
//     (#7417);
//   - CountsFightCreatures anywhere but a spell or its modes, or without
//     exactly AnswerValue (#7816);
//   - ManaCounted without ManaOnly, or a ManaCountSubtype that does not
//     match its count (#7242);
//   - AwakenLand anywhere but an alternative cost (ADR 0135 §3);
//   - YesSpellTax off a triggered row, or not positive (#7574);
//   - Aura anywhere but the card, or a value other than benefit or
//     harm (#3309);
//   - EnchantedPlayerDraws below zero or without Aura (#9072);
//   - EnchantedPlayerUpkeeps below zero or without AuraBenefit (#9157);
//   - FaceDown below zero or on a you_cast row, or FaceDownFromHand
//     without it (#7916);
//   - ExtraLandDrops anywhere but the card, or on a card whose
//     AdditionalLandPlays says a different number (#2678);
//   - LandfallExtraTriggers anywhere but the card, or on a card with
//     no TriggerDoubler (#3146);
//   - UntapsTappedEntries permanents off a triggered row, or lands off
//     the card or on a card with no Replacement (#7631);
//   - ExtraLoyaltyActivations anywhere but the card or an activated
//     row of the controller's own (#4191);
//   - SourceCounters anywhere but an activated row of the controller's
//     own or a triggered row (#5083, #7141, #7477, judged58);
//   - a CastPayoff anywhere but a triggered row, one that pays nothing,
//     or one that names an unknown kind of spell (#6610);
//   - InstantSorceryExtraTriggers or WizardExtraTriggers anywhere but the
//     card, or on a card with no TriggerDoubler (#6610, #10226);
//   - ControlPassesEachUpkeep anywhere but the card (#6924);
//   - CopiesOwnAbilities anywhere but a triggered row (#6999);
//   - EntryPowerDamage anywhere but a triggered row without Fires, and
//     CopiesCreature anywhere but a self_attacks trigger, or a Subtype of
//     either that is not one lowercase word (#7381);
//   - DeathExtraTriggers anywhere but the card, or on a card with no
//     TriggerDoubler (#6610);
//   - a GraveyardLeavePayoff anywhere but a triggered row, or one that
//     does nothing, and ExilesTargetGraveyard anywhere but a triggered
//     row or an activated row of the controller's own (#6767), or on a
//     row with no target;
//   - DeathPayoffAnyCreature without DeathPayoff (#6595), or
//     DeathPayoffOthersOnly, DeathPayoffCreatureCards,
//     DeathPayoffTokensOnly or TokenDeathLoseLifeEachOpponent without it
//     (#6918, #7566, #9480, #10411);
//   - SizeCounts off the card or naming none of game.SizeCounts*, and
//     TargetsSpell at all, which is derived (#6699);
//   - EntersDrawsWith or EntersTreasuresPer off the card, or naming a
//     condition or kind that is not declared (#6655);
//   - PlayerSacrifices off an upkeep trigger, and SacrificedWithout off a
//     triggered row (#7617);
//   - EachPlayerSacrificesX off a triggered row or without AnswerRemove,
//     and CountersPerSacrificed without it (#8951);
//   - CommanderGrant off the card, giving nothing, or with a Does that
//     does not say when it fires (#8402, ADR 0251);
//   - NeedsLandTypes off the card, or naming a word that is no land type
//     (#7442);
//   - LandsBecomeCopies off the card (#9174);
//   - EachPlayerReanimates off the card or below one, or
//     EachPlayerReanimatesMaxMV without it (#7579);
//   - SurveilsThenReturnsCreature off the card (#7331);
//   - ReturnsTopCreatureForTurn off the card (#8541);
//   - ReturnsGraveyardCreatures off the card, or without a Sweep that
//     sacrifices every creature (#6923);
//   - ReturnsOwnGraveyard off the card (#7709), and a returned size or
//     keywords without ReturnsOwnGraveyard "creatures" (#8012), and
//     DoublesTeamCounters anywhere but an activated row of the
//     controller's own or a self_attacks trigger (#6595, #6921);
//   - TokensCounted of an unknown count, anywhere but an activated row
//     of the controller's own or a self_dies, self_attacks or
//     your_upkeep trigger (#6917, #7381, #7618), beside a printed
//     Tokens, or without the token's size (#6917), the count x
//     anywhere but the card (#8015), paid_x anywhere but a CycledPayoff
//     row (#8753), and lands_you_control anywhere but
//     an activated row of the controller's own or the card itself, a
//     permanent's enters effect (#7912, #8079), and
//     target_opponents_creatures anywhere but the card (#10117);
//   - TeamCounters below zero or anywhere but an activated row of the
//     controller's own, a DeathPayoff trigger or a your_combat,
//     life_gain or you_cast trigger (#6665, #6899, #6809, #7080), and
//     TeamSubtype without TeamCounters (#6899);
//   - TeamCountersSourcePower off a your_combat trigger or beside
//     TeamCounters (#7692);
//   - DamageEachOpponentCastMV off a you_cast row, TargetCounters without
//     Fires, GraveyardReturn (of an unknown kind or of no card) or
//     CopiesToken off a becomes_level row, or TreasureExtraMana at all,
//     which only a Class's LevelStatic says (#7080); a GraveyardReturn
//     may also be on a self_leaves or a self_dies row (#7737, #7615);
//   - LandsFromGraveyard anywhere but an activated row of the
//     controller's own (#6809);
//   - ReturnsLandsToHand below zero or off the card (#6764);
//   - EachOpponentDiscards below zero or anywhere but an activated row
//     of the controller's own (#6665);
//   - SearchesLibrary or SearchesForX anywhere but the card (#6696,
//     #8076);
//   - MoreAtX below zero or anywhere but the card (#9783);
//   - NextSpellForLife anywhere but an activated row of the
//     controller's own (#6665);
//   - NextSpellReduces or NextSpellReducesPer anywhere but an activated
//     row of the controller's own, NextSpellReduces below zero, and
//     NextSpellReducesInstantSorcery without either (#7896);
//   - TeamBaseX anywhere but an activated row of the controller's own,
//     or beside a TeamPump (#6693), and TeamBaseXHand without it
//     (#6665);
//   - LoseLifeEachOpponent anywhere but a triggered row that says what
//     one death (DeathPayoff) or one firing (Fires) does (#6610);
//   - TeamPump anywhere but an activated row of the controller's own,
//     the card (a spell's effect or a permanent's enters effect, #6594)
//     or a spell's mode (Akroma's Will, #6610), or a triggered row that
//     fires as its source attacks (Goreclaw, #6608),
//     one that gives nothing, or one that takes power or toughness away
//     (#4320); TeamPumpPerCreature or TeamPumpMinPower without a TeamPump;
//   - AttackerPump anywhere but a triggered row whose Fires is
//     host_attacks, or one that takes power or toughness away, and
//     AttackerPumpPerEnergy without it (#10293);
//   - Ventures below zero or anywhere but the card, its activated
//     rows and a triggered row that fires on its source attacking,
//     dealing combat damage to a player or dying (#8338);
//   - LoseLifeEachOpponentX anywhere but the card (#6594), GainLifeX
//     anywhere but the card (#7087), HalvesX anywhere but the card or
//     without DrawsIsX or GainLifeX (#7138),
//     DevotionDrain anywhere but the card, beside it, or
//     naming a letter outside WUBRG (#6724), SubtypeDrain anywhere but
//     the card or beside DevotionDrain or LoseLifeEachOpponentX (#8385),
//     EachPlayerLosesLifeShare
//     anywhere but the card or below 2 (#8333), DamageEachPlayer
//     anywhere but inside FaceUp or below 0, DoublesTurnedFaceUpTriggers
//     anywhere but the card (#10078), WinsGame anywhere but
//     the card, of an unknown kind or without what its kind counts
//     (#8277), a DamageBonus anywhere
//     but the card, adding nothing or naming a letter outside WUBRG
//     (#6638), OpponentsCreaturesShrink anywhere but the card, below
//     zero or on a card with no Static (#7150), OpponentsCantBlock
//     anywhere but the card (#6610),
//     ForcesOpponentsAttack anywhere but an activated row (#7041),
//     CastBan without AnswerRestrict (#10011),
//     GoadsOpponents anywhere but the card (#7154),
//     ReturnsGoadedToOpponent anywhere but the card (#7939), and
//     CounterRefundsMana anywhere but the card (#6657),
//     CounterUnlessPays anywhere but the card or a spell's mode (#6717,
//     #9119), and a CounterUnlessPays below zero;
//   - ResolutionMana anywhere but an activated row of the controller's
//     own, or one with no resolution or no fixed mana (#4980);
//   - a Sweep with an unknown class or verb, an amount on a verb that
//     has none, or none on a verb that needs one;
//   - a target entry (Purpose.Targets, ADR 0126's amendment of
//     2026-10-08) that names no clause of its statement, names one
//     twice, says nothing, or says what the clause's pick cannot be
//     given (checkTargetPurposes).
//   - Answers (ADR 0142) anywhere but an activated row, the card, a
//     spell's mode or an alternative cost (#2877, ADR 0142's amendment
//     of 2026-10-30), other than AnswerRemove on a triggered one (an
//     edict, #3882); inside Kicked or FaceUp; or a declaration
//     answers.go refuses (checkActivatedAnswers, checkManaAnswers,
//     checkSpellAnswers).
//   - Kicked or FaceUp (ADR 0126's amendment of 2026-10-15, #3762) off
//     the card, on a card with no single kicker / no face-down cast
//     offer, or whose inner purpose is empty, nests another, or
//     declares what only the card's own slot may (checkConditionalPurposes).
//   - a negative rider, or one on a triggered row (checkRiders, #4978).
//   - Fires (#6595) off a triggered row, of an unknown frequency, beside
//     a payoff that already says when it pays, or on a row that declares
//     nothing one firing does; EnteringCounters, EnteringDamage or
//     DrawsAtPower off a creature_enters row, DrawsAtPower without Draws and
//     EnteringCounters, LoseLifeThatMuch off a life_gain row;
//     DoublesPlusOneCounters, DoublesTokens, DoublesDamageToChosen (#8217) or ExtraPlusOneCounters off the card or on
//     one with no Replacement, a declared EquipCost (#7736),
//     CreatureEntryCounters off the card or on one with no Static or
//     Replacement; EntersTriggerXCounters off the card or on one with no
//     enters trigger (#8455).

// purposeSlot says where a Purpose was declared, for the guard's rules.
type PurposeSlot int

const (
	PurposeOnCard PurposeSlot = iota
	// purposeOnMode is a bullet of an activated or triggered ability's
	// mode clause.
	PurposeOnMode
	// purposeOnSpellMode is a bullet of a modal spell (Spec.Modes). It
	// may declare Answers, which a cast choosing it reads (#2877); an
	// ability's bullet may not, since its row declares for it.
	PurposeOnSpellMode
	PurposeOnAltCost
	PurposeOnActivated
	PurposeOnAnyPlayerActivated
	PurposeOnTriggered
	// purposeOnFaceUp is the inner purpose of Purpose.FaceUp (#3776): the
	// card's own slot, plus the one-turn pump a turn-face-up trigger gives
	// its source ("it gets +6/+6 and gains trample until end of turn").
	PurposeOnFaceUp
)

// checkPurpose panics when p is not a legal declaration for its slot.
// `where` names the slot for the message ("mode 2", "ability 0").
func CheckPurpose(name, where string, slot PurposeSlot, p game.Purpose) {
	if p.IsZero() {
		return
	}
	fail := func(why string) {
		panic(fmt.Sprintf("effects.Register: %q %s declares a Purpose that %s (ADR 0126 §6)", name, where, why))
	}
	if p.LandEntry != "" {
		fail("sets LandEntry by hand; the catalog replacement projection owns it (#4317)")
	}
	if p.ReturnsLandOnEntry && slot != PurposeOnCard {
		fail("sets ReturnsLandOnEntry off the card (#4317)")
	}
	if p.Draws < 0 || p.ControllerLosesLife < 0 || p.Discards < 0 || p.Lands < 0 ||
		p.Tutors < 0 || p.SelfMillTutor < 0 || p.Tokens < 0 || p.Energy < 0 || p.Sweep.Amount < 0 ||
		p.ExtraCombat < 0 || p.ExtraTurns < 0 || p.SkipsTurns < 0 || p.DamageToCreature < 0 || p.DamageEachOpponent < 0 || p.LifeGain < 0 ||
		p.AwakenLand < 0 || p.ExtraLandDrops < 0 || p.LandfallExtraTriggers < 0 || p.InstantSorceryExtraTriggers < 0 || p.WizardExtraTriggers < 0 || p.DeathExtraTriggers < 0 || p.LoseLifeEachOpponent < 0 || p.ExtraLoyaltyActivations < 0 || p.LandsUntapped < 0 || p.RefundsLands < 0 || p.Impulse < 0 || p.CreatureTokens < 0 || p.SourceCounters < 0 {
		fail("has a negative amount")
	}
	if p.PileSplit < 0 {
		fail("has a negative amount")
	}
	drawSlot := slot == PurposeOnCard || slot == PurposeOnSpellMode
	if p.PileSplit != 0 && !drawSlot {
		fail("sets PileSplit off the card or a spell's mode — it is what a spell draws (#6593)")
	}
	// #8946: an activated row's announced X draws too (Sphinx of the
	// Revelation's "Pay X {E}: Draw X cards.").
	if p.DrawsIsX && !drawSlot && slot != PurposeOnActivated {
		fail("sets DrawsIsX off the card, a spell's mode or an activated row (#6593, #8946)")
	}
	if p.DrawsCounted != "" && !drawSlot && slot != PurposeOnActivated {
		fail("sets DrawsCounted off the card, a spell's mode or an activated row (#6593, #6790)")
	}
	if p.DrawsIsX && p.DrawsCounted != "" {
		fail("sets both DrawsIsX and DrawsCounted (#6593)")
	}
	if p.EachPlayerDrawsX && (p.Draws != 0 || p.DrawsIsX || p.DrawsCounted != "") {
		fail("sets EachPlayerDrawsX beside another draw of its controller's — the X it draws is the draw (#6714)")
	}
	if (p.EachPlayerReanimates != 0 || p.EachPlayerReanimatesMaxMV != 0) &&
		(slot != PurposeOnCard || p.EachPlayerReanimates <= 0 || p.EachPlayerReanimatesMaxMV < 0) {
		fail("sets EachPlayerReanimates off the card or below one, or EachPlayerReanimatesMaxMV below zero or without it (#7579)")
	}
	if p.EachPlayerDraws < 0 || p.EachPlayerDraws > 0 && (p.EachPlayerDrawsX || p.Draws != 0 || p.DrawsIsX || p.DrawsCounted != "") {
		fail("sets EachPlayerDraws below zero or beside another draw of its controller's — the cards each player draws are the draw (#7764)")
	}
	if (p.DrawsIsX || p.DrawsCounted != "") && p.Draws != 0 {
		fail("sets Draws beside DrawsIsX or DrawsCounted — a counted or X draw has no printed number (#6593)")
	}
	if c := p.DrawsCounted; c != "" && c != game.DrawCountCreatures && c != game.DrawCountGreatestPowerNonHuman && c != game.DrawCountGreatestPower && c != game.DrawCountSacrificedPower && c != game.DrawCountCreaturesWithPlusOneCounter && c != game.DrawCountOpponentsLostLife && c != game.DrawCountSubtypeYouControl && c != game.DrawCountOneAndOtherInstantsSorceries {
		fail("names a DrawsCounted other than creatures, greatest_power_non_human, greatest_power, sacrificed_power, creatures_with_plus_one_counter, opponents_lost_life, subtype_you_control or one_and_other_instants_sorceries (#6593, #6790, #6655, #7620, #8385, #10226)")
	}
	if (p.DrawsCounted == game.DrawCountSubtypeYouControl) != (p.DrawCountSubtype != "") {
		fail("sets DrawCountSubtype without DrawsCounted subtype_you_control, or that count without a subtype (#8385)")
	}
	if p.DrawLosesLife && p.Draws == 0 && !p.DrawsIsX && p.DrawsCounted == "" {
		fail("sets DrawLosesLife without a draw of its controller's — the life lost is one for each card drawn (#8385)")
	}
	if p.TutorsOntoBattlefield < 0 || p.TutorsOntoBattlefield > p.Tutors {
		fail("says more cards searched out go onto the battlefield (TutorsOntoBattlefield) than it searches out (Tutors), or below zero (#6665)")
	}
	if p.TutorsLandToHand < 0 || p.TutorsLandToHand > 0 && p.TutorsLandToHand+max(p.TutorsOntoBattlefield, 0) > p.Tutors {
		fail("says more cards searched out are lands put into the hand (TutorsLandToHand) than it searches out (Tutors) and does not put onto the battlefield, or below zero (#7632)")
	}
	if p.TutorsAnyCard < 0 || p.TutorsAnyCard > 0 && p.TutorsAnyCard+max(p.TutorsOntoBattlefield, 0)+max(p.TutorsLandToHand, 0) > p.Tutors {
		fail("says more cards searched out can be any card (TutorsAnyCard) than it searches out (Tutors) to the hand or the top as other than a land, or below zero (#8588)")
	}
	if p.RevealsLandsToHand < 0 {
		fail("reveals fewer than zero cards for their lands (RevealsLandsToHand, #8056)")
	}
	if p.LandsFromHand && p.Lands == 0 {
		fail("puts lands from the hand (LandsFromHand) but declares no Lands (#7081)")
	}
	if p.FaceDown < 0 || p.FaceDownFromHand && p.FaceDown == 0 {
		fail("sets FaceDown below zero, or takes face-down cards from the hand (FaceDownFromHand) but declares no FaceDown (#7916)")
	}
	if p.FaceDown != 0 && p.Fires == game.FiresYouCast {
		fail("sets FaceDown on a you_cast row — what one such firing manifests is Manifests (#7331, #7916)")
	}
	if p.StunsTarget < 0 || (p.StunsTarget > 0 && slot != PurposeOnActivated) {
		fail("stuns its target (StunsTarget) off an activated row, or below zero (#7620)")
	}
	if p.ExilesHost && slot != PurposeOnActivated {
		fail("exiles its host (ExilesHost) off an activated row (#7081)")
	}
	if p.RevealsTopDrains && slot != PurposeOnTriggered {
		fail("declares RevealsTopDrains off a triggered row (#7953)")
	}
	if p.FreeCastTopCount < 0 || (p.FreeCastTopCount > 0 && p.FreeCastTop != "") {
		fail("sets FreeCastTopCount below zero or beside FreeCastTop (#7941)")
	}
	if p.FreeCastTopCount == 0 && (p.FreeCastTop == "") != (p.FreeCastMaxManaValue <= 0) {
		fail("sets only one of FreeCastTop and FreeCastMaxManaValue (#7041)")
	}
	if p.FreeCastFromHandMaxMV < 0 || slot != PurposeOnCard && (p.FreeCastFromHandMaxMV != 0 || p.FreeWithCommander) {
		fail("sets FreeCastFromHandMaxMV below zero, or it or FreeWithCommander off the card (#7974)")
	}
	if p.DrawStepDraws < 0 || p.DrawStepDraws != 0 && (slot != PurposeOnTriggered || p.Fires != "") {
		fail("sets DrawStepDraws below zero, off a triggered row or beside Fires, since it says when it fires (#7974)")
	}
	if slot == PurposeOnCard && (p.FreeCastTop != "" || p.FreeCastTopCount > 0 || p.FreePlayExiled != "" || p.PutsCreatureFromHandOrTop) {
		fail("declares on the card a free cast off the library, a free play from exile or a creature put onto the battlefield, which only an activated row's reader prices (#7041, #6665)")
	}
	if p.LandsUntapped > p.Lands {
		fail("says more lands enter untapped (LandsUntapped) than it puts onto the battlefield (Lands) (ADR 0136 §2)")
	}
	if p.LandsUntappedAtLands < 0 || p.LandsUntappedAtLands > 0 && p.Lands <= p.LandsUntapped {
		fail("sets LandsUntappedAtLands below zero, or with no land that enters tapped (Lands not above LandsUntapped) (#8482)")
	}
	if p.Aura != "" && slot != PurposeOnCard {
		fail("sets Aura off the card — whether an Aura helps or hurts its host is the card's own (#3309)")
	}
	if p.Aura != "" && p.Aura != game.AuraBenefit && p.Aura != game.AuraHarm {
		fail("sets an Aura other than benefit or harm (#3309)")
	}
	if p.EnchantedPlayerDraws < 0 || p.EnchantedPlayerDraws > 0 && p.Aura == "" {
		fail("sets EnchantedPlayerDraws below zero or without Aura — it is what an Aura on a player gives that player (#9072)")
	}
	if p.EnchantedPlayerUpkeeps < 0 || p.EnchantedPlayerUpkeeps > 0 && p.Aura != game.AuraBenefit {
		fail("sets EnchantedPlayerUpkeeps below zero or without AuraBenefit — it is what an Aura on a player gives that player (#9157)")
	}
	if p.LandfallExtraTriggers != 0 && slot != PurposeOnCard {
		fail("sets LandfallExtraTriggers off the card — a landfall doubler is the card's own static (#3146)")
	}
	switch p.UntapsTappedEntries {
	case "":
	case game.TappedEntriesPermanents:
		if slot != PurposeOnTriggered {
			fail("sets UntapsTappedEntries permanents off a triggered row — it is what the trigger untaps (#7631)")
		}
	case game.TappedEntriesLands:
		if slot != PurposeOnCard {
			fail("sets UntapsTappedEntries lands off the card — it is the card's own replacement (#7631)")
		}
	default:
		fail(fmt.Sprintf("names an UntapsTappedEntries %q other than permanents or lands (#7631)", p.UntapsTappedEntries))
	}
	if p.InstantSorceryExtraTriggers != 0 && slot != PurposeOnCard {
		fail("sets InstantSorceryExtraTriggers off the card — a cast-trigger doubler is the card's own static (#6610)")
	}
	if p.WizardExtraTriggers != 0 && slot != PurposeOnCard {
		fail("sets WizardExtraTriggers off the card — a trigger doubler is the card's own static (#10226)")
	}
	if p.ControlPassesEachUpkeep && slot != PurposeOnCard {
		fail("sets ControlPassesEachUpkeep off the card — who holds the permanent is the card's own fact (#6924)")
	}
	if p.DeathExtraTriggers != 0 && slot != PurposeOnCard {
		fail("sets DeathExtraTriggers off the card — a death-trigger doubler is the card's own static (#6610)")
	}
	if p.LoseLifeEachOpponent != 0 && slot != PurposeOnMode && (slot != PurposeOnTriggered || (!p.DeathPayoff && p.Fires == "")) {
		fail("sets LoseLifeEachOpponent off a mode (#6665) or a triggered row that says what one death or one firing does (#6610)")
	}
	if p.ExtraLoyaltyActivations != 0 && slot != PurposeOnCard && slot != PurposeOnActivated {
		fail("sets ExtraLoyaltyActivations off the card or an activated row of its controller's own — it grants the planeswalkers of whoever resolves it (#4191)")
	}
	if p.SourceCounters != 0 && slot != PurposeOnActivated && slot != PurposeOnTriggered {
		fail("sets SourceCounters off an activated row of its controller's own or a triggered row — it is the +1/+1 counters a row puts on its own source, and an any-player row grows another player's permanent (#5083, #7141, #7477, judged58)")
	}
	if p.ExtraLandDrops != 0 && slot != PurposeOnCard {
		fail("sets ExtraLandDrops off the card — an additional land drop is the card's own static or its spell's effect (#2678)")
	}
	if p.ControllerLosesLife != 0 && slot != PurposeOnAnyPlayerActivated && slot != PurposeOnActivated && !(slot == PurposeOnTriggered && (p.Fires == game.FiresYourFirstMain || p.Fires == game.FiresYourUpkeep || p.Fires == game.FiresNontokenCreatureDies || p.Fires == game.FiresYouAttackPlayer)) {
		fail("names ControllerLosesLife off an activated row or a your_first_main, your_upkeep, nontoken_creature_dies or you_attack_player trigger — elsewhere nothing reads whose life it is (#7654, #8168, #8441, #10344, #10396)")
	}
	if (p.ExtraTurns != 0 || p.SkipsTurns != 0) && slot == PurposeOnAnyPlayerActivated {
		fail("sets ExtraTurns or SkipsTurns on an any-player activated row — the activator is not the controller, so the caster's own turns would be the wrong player's, and a bot must never activate another player's copy (ADR 0106 decision 2, ADR 0188 Decision 10)")
	}
	if p.DeathPayoff && slot != PurposeOnTriggered {
		fail("sets DeathPayoff off a triggered row")
	}
	if p.CopiesOwnAbilities && slot != PurposeOnTriggered {
		fail("sets CopiesOwnAbilities off a triggered row — it says what the trigger copies when it resolves (#6999)")
	}
	if gl := p.GraveyardLeavePayoff; gl != nil {
		if slot != PurposeOnTriggered {
			fail("sets GraveyardLeavePayoff off a triggered row — it is a \"whenever cards leave your graveyard\" trigger (#6767)")
		}
		if gl.DamageEachOpponent < 0 || gl.LoseLifeEachOpponent < 0 || gl.DamageEachOpponent+gl.LoseLifeEachOpponent == 0 {
			fail("declares a GraveyardLeavePayoff that does nothing to an opponent, or gives life back (#6767)")
		}
	}
	if p.ExilesTargetGraveyard && slot != PurposeOnTriggered && slot != PurposeOnActivated {
		fail("sets ExilesTargetGraveyard off a triggered row or an activated row of the controller's own (#6767)")
	}
	if p.DeathPayoffAnyCreature && !p.DeathPayoff {
		fail("sets DeathPayoffAnyCreature without DeathPayoff — it widens a death payoff to every creature's death (#6595)")
	}
	if p.DeathPayoffOthersOnly && !p.DeathPayoff {
		fail("sets DeathPayoffOthersOnly without DeathPayoff — it says a death payoff does not see its own death (#6918)")
	}
	if p.DeathPayoffTokensOnly && !p.DeathPayoff {
		fail("sets DeathPayoffTokensOnly without DeathPayoff — it narrows a death payoff to a token's death (#9480)")
	}
	if p.DeathPayoffCreatureCards && !p.DeathPayoff {
		fail("sets DeathPayoffCreatureCards without DeathPayoff — it widens a death payoff to creature cards put into a graveyard (#7566)")
	}
	if p.TokenDeathLoseLifeEachOpponent != 0 && (!p.DeathPayoff || p.TokenDeathLoseLifeEachOpponent < 0) {
		fail("sets TokenDeathLoseLifeEachOpponent without DeathPayoff, or below 0 — it is what one token's firing of a death payoff drains (#10411)")
	}
	if p.SizeCounts != "" && (slot != PurposeOnCard || (p.SizeCounts != game.SizeCountsLands && p.SizeCounts != game.SizeCountsArtifacts && p.SizeCounts != game.SizeCountsGraveyardCreatures && p.SizeCounts != game.SizeCountsAllGraveyardCreatures && p.SizeCounts != game.SizeCountsHand && p.SizeCounts != game.SizeCountsLandsAndGraveyardLands)) {
		fail(fmt.Sprintf("sets SizeCounts %q off the card, or naming none of lands, artifacts, graveyard creature cards and the hand (#6699, #7730, #7617)", p.SizeCounts))
	}
	if w := p.EntersDrawsWith; w != "" && (slot != PurposeOnCard || (w != game.EntersDrawsWithPower4 && w != game.EntersDrawsWithArtifact)) {
		fail(fmt.Sprintf("sets EntersDrawsWith %q off the card, or naming an unknown condition (#6655)", w))
	}
	if k := p.EntersTreasuresPer; k != "" && (slot != PurposeOnCard || (k != game.EntersTreasuresPerArtifactOrEnchantment && k != game.EntersTreasuresPerArtifact)) {
		fail(fmt.Sprintf("sets EntersTreasuresPer %q off the card, or naming an unknown kind (#6655)", k))
	}
	if p.DamageSacrificesPermanents && slot != PurposeOnCard {
		fail("sets DamageSacrificesPermanents off the card — it says what damage to the creature does (#7727)")
	}
	if p.NeedsLandTypes != "" && slot != PurposeOnCard {
		fail("sets NeedsLandTypes off the card — it says when the whole spell does nothing (#7442)")
	}
	if p.LandsBecomeCopies && slot != PurposeOnCard {
		fail("sets LandsBecomeCopies off the card — it is what the whole spell does to its controller's lands (#9174)")
	}
	if p.EachPlayerLosesHand && !drawSlot {
		fail("sets EachPlayerLosesHand off the card or a spell's mode — it is what a spell's resolution does to every hand (#10247)")
	}
	if p.DiscardsHand && (!drawSlot || p.Discards != 0) {
		fail("sets DiscardsHand off the card or a spell's mode, or beside Discards — the whole hand has no printed number (#7634)")
	}
	for _, t := range strings.Fields(p.NeedsLandTypes) {
		if !game.IsLandType(t) {
			fail(fmt.Sprintf("names %q in NeedsLandTypes, which is no land type (CR 205.3i, #7442)", t))
		}
	}
	if p.TargetsSpell {
		fail("declares TargetsSpell, which is read off the card's target statement (#6699)")
	}
	if p.ReturnsOwnGraveyard != "" && slot != PurposeOnCard {
		fail("sets ReturnsOwnGraveyard off the card — it is a spell's return of its controller's graveyard (#7709)")
	}
	if (p.ReturnedPower != 0 || p.ReturnedToughness != 0 || p.ReturnedKeywords != "") &&
		(p.ReturnsOwnGraveyard != game.SweepCreatures || p.ReturnedPower < 0 || p.ReturnedToughness <= 0 ||
			p.ReturnedKeywords != strings.ToLower(p.ReturnedKeywords) || strings.Contains(p.ReturnedKeywords, " ")) {
		fail("sets ReturnedPower, ReturnedToughness or ReturnedKeywords without ReturnsOwnGraveyard \"creatures\" and a ReturnedToughness, or not as lowercase comma-separated keywords (#8012)")
	}
	if p.ReturnsGraveyardCreatures && (slot != PurposeOnCard || p.Sweep.How != game.SweepSacrifice || p.Sweep.Matches != game.SweepCreatures || p.Sweep.Partial) {
		fail("sets ReturnsGraveyardCreatures off the card or without a Sweep that sacrifices every creature — it is the second half of Living Death's swap (#6923)")
	}
	// #6921: Kalonian Hydra's attack trigger doubles them too, on its
	// triggered row, which says it fires on the attack.
	if p.SurveilsThenReturnsCreature && slot != PurposeOnCard {
		fail("sets SurveilsThenReturnsCreature off the card — it is what a spell does as it resolves (#7331)")
	}
	if p.ReturnsTopCreatureForTurn && slot != PurposeOnCard {
		fail("sets ReturnsTopCreatureForTurn off the card — it is what a spell does as it resolves (#8541)")
	}
	if p.DoublesTeamCounters && slot != PurposeOnActivated && !(slot == PurposeOnTriggered && p.Fires == game.FiresSelfAttacks) {
		fail("sets DoublesTeamCounters off an activated row of its controller's own or a self_attacks trigger — it doubles the counters on the activator's creatures (#6595, #6921)")
	}
	if p.TeamCounters < 0 || (p.TeamCounters != 0 && slot != PurposeOnActivated && !(slot == PurposeOnTriggered && (p.DeathPayoff || p.Fires == game.FiresYourCombat || p.Fires == game.FiresLifeGain || p.Fires == game.FiresYouCast))) {
		fail("sets TeamCounters off an activated row of its controller's own, a death_payoff trigger or a your_combat, life_gain or you_cast trigger, or below zero — it is the counters a row puts on its controller's creatures (#6665, #6899, #6809, #7080)")
	}
	if p.TeamCountersSourcePower && (slot != PurposeOnTriggered || p.Fires != game.FiresYourCombat || p.TeamCounters != 0) {
		fail("sets TeamCountersSourcePower off a your_combat trigger or beside TeamCounters — it is the counters equal to its source's power a row puts on its controller's creatures at the beginning of combat (#7692)")
	}
	if p.TeamSubtype != "" && p.TeamCounters == 0 {
		fail("sets TeamSubtype without TeamCounters — it narrows the creatures a team counter reaches (#6899)")
	}
	if p.EachOpponentDiscards < 0 || (p.EachOpponentDiscards != 0 && slot != PurposeOnActivated) {
		fail("sets EachOpponentDiscards off an activated row of its controller's own, or below zero — it is what the activator's opponents discard (#6665)")
	}
	if p.SearchesLibrary && slot != PurposeOnCard {
		fail("sets SearchesLibrary off the card — it is an instant's or sorcery's own instruction (#6696)")
	}
	if p.SearchesForX && slot != PurposeOnCard {
		fail("sets SearchesForX off the card — it is a spell's own X search (#8076)")
	}
	if p.MoreAtX < 0 || p.MoreAtX > 0 && slot != PurposeOnCard {
		fail("sets MoreAtX below zero or off the card — it is a spell's own \"if X is N or more\" (#9783)")
	}
	if p.NextSpellForLife && slot != PurposeOnActivated {
		fail("sets NextSpellForLife off an activated row of its controller's own — it lets the activator pay life for their next spell (#6665)")
	}
	if reduces := p.NextSpellReduces != 0 || p.NextSpellReducesPer != ""; p.NextSpellReduces < 0 || (reduces && slot != PurposeOnActivated) || (p.NextSpellReducesInstantSorcery && !reduces) {
		fail("sets NextSpellReduces off an activated row of its controller's own, below zero, or NextSpellReducesInstantSorcery without a reduction — it is what the activator's next spell costs less (#7896)")
	}
	switch p.ReturnsSource {
	case "":
	case game.ReturnsSourceBattlefield, game.ReturnsSourceUnearth, game.ReturnsSourceEncore:
		if slot != PurposeOnActivated && !(slot == PurposeOnTriggered && p.ReturnsSource == game.ReturnsSourceBattlefield) {
			fail("sets ReturnsSource off an activated row or, for battlefield, a triggered one — it returns the row's own card from its controller's graveyard (#7009, #7637)")
		}
	case game.ReturnsSourceNoncreature:
		if slot != PurposeOnTriggered || p.Fires != game.FiresSelfDies {
			fail("sets ReturnsSource noncreature off a self_dies trigger — it is what the source's own death brings back (#7141)")
		}
	default:
		fail(fmt.Sprintf("names a ReturnsSource %q other than battlefield, unearth, encore or noncreature (#7009, #7141)", p.ReturnsSource))
	}
	if p.ReturnsDying != "" && (p.ReturnsDying != game.ReturnsDyingNonflying || slot != PurposeOnTriggered) {
		fail(fmt.Sprintf("names a ReturnsDying %q other than nonflying, or off a triggered row — it is which of its controller's dying creatures a permanent returns (#8176)", p.ReturnsDying))
	}
	if p.DamageEachOpponentPower && (slot != PurposeOnTriggered || (p.Fires != game.FiresSelfDies && p.Fires != game.FiresSelfAttacks) || p.DamageEachOpponent != 0) {
		fail("sets DamageEachOpponentPower off a self_dies or self_attacks trigger, or beside a printed DamageEachOpponent — it is the source's power as it died (#7141) or attacks (#7638)")
	}
	if l := p.GraveyardTeamWith; l != "" && (slot != PurposeOnCard || l != strings.ToLower(l) || !game.IsLandType(l)) {
		fail(fmt.Sprintf("sets GraveyardTeamWith %q off the card, or to no lowercase land type — it is the land a card's graveyard clause needs (#7141)", l))
	}
	if k := p.GraveyardTeamKeyword; k != "" && (p.GraveyardTeamWith == "" || k != strings.ToLower(k)) {
		fail(fmt.Sprintf("sets GraveyardTeamKeyword %q without GraveyardTeamWith, or not in lower case — it is the keyword a card's graveyard clause gives (#8057)", k))
	}
	if p.DiscardsUnlessNonbasic < 0 || p.DiscardsUnlessNonbasic > 0 && slot != PurposeOnActivated {
		fail("sets DiscardsUnlessNonbasic below zero or off an activated row (#8057)")
	}
	switch p.ExilesDiscard {
	case "":
	case game.ExilesDiscardMay, game.ExilesDiscardAlways:
		if slot != PurposeOnTriggered {
			fail("sets ExilesDiscard off a triggered row — it exiles what its controller discards (#7242)")
		}
	default:
		fail(fmt.Sprintf("names an ExilesDiscard %q other than may or always (#7242)", p.ExilesDiscard))
	}
	if p.LandsFromGraveyard && slot != PurposeOnActivated {
		fail("sets LandsFromGraveyard off an activated row of its controller's own — it returns the activator's own lands (#6809)")
	}
	if p.ReturnsLandsToHand < 0 || (p.ReturnsLandsToHand != 0 && slot != PurposeOnCard) {
		fail("sets ReturnsLandsToHand below zero or off the card — it is how many land cards the spell takes back (#6764)")
	}
	if p.TeamBaseX && slot != PurposeOnActivated {
		fail("sets TeamBaseX off an activated row of its controller's own — it sets the activator's creatures to X/X (#6693)")
	}
	if p.TeamBaseXHand && !p.TeamBaseX {
		fail("sets TeamBaseXHand without TeamBaseX — it says what a team X/X row's X counts (#6665)")
	}
	if p.TeamBaseX && p.TeamPump != nil {
		fail("sets TeamBaseX beside a TeamPump — X/X replaces base power and toughness, a TeamPump adds to them (#6693)")
	}
	if d := p.DiscardPayoff; d != nil && slot != PurposeOnTriggered {
		// #7242: or on an activated row that discards, for the cards that
		// row draws on a matching discard and nothing else.
		if slot != PurposeOnActivated || p.Discards == 0 || d.Draws == 0 || d.Tokens != 0 || d.Counters != 0 || d.DamageEachOpponent != 0 {
			fail("sets DiscardPayoff off a triggered row, and not as the Draws of an activated row that discards")
		}
	} else if d != nil && d.Draws != 0 {
		fail("sets DiscardPayoff.Draws on a triggered row — it is what an activated row that discards draws (#7242)")
	}
	if p.OnOpponentDiscard != nil && slot != PurposeOnTriggered {
		fail("sets OnOpponentDiscard off a triggered row")
	}
	if p.LandfallPayoff != nil && slot != PurposeOnTriggered {
		fail("sets LandfallPayoff off a triggered row — a landfall payoff is a \"whenever a land you control enters\" trigger (#3072)")
	}
	if p.CreatureEnterPayoff != nil && slot != PurposeOnTriggered {
		fail("sets CreatureEnterPayoff off a triggered row — it is a \"whenever a creature you control enters\" trigger (#3165)")
	}
	if p.LifeGainPayoff != nil && slot != PurposeOnTriggered {
		fail("sets LifeGainPayoff off a triggered row — it is a \"whenever you gain life\" trigger (#4979)")
	}
	if p.CastPayoff != nil && slot != PurposeOnTriggered {
		fail("sets CastPayoff off a triggered row — it is a \"whenever you cast\" trigger (#6610)")
	}
	checkCastPayoff(p.CastPayoff, fail)
	if e := p.EntryPowerDamage; e != nil && (slot != PurposeOnTriggered || p.Fires != "" || !oneLowerWord(e.Subtype)) {
		fail("sets EntryPowerDamage off a triggered row, beside Fires, or with a Subtype that is not one lowercase word — it is itself a \"whenever a creature you control enters\" trigger (#7381)")
	}
	if cc := p.CopiesCreature; cc != nil && (slot != PurposeOnTriggered || p.Fires != game.FiresSelfAttacks || !oneLowerWord(cc.Subtype)) {
		fail("sets CopiesCreature off a self_attacks trigger, or with a Subtype that is not one lowercase word (#7381)")
	}
	if p.CreatureTokens > p.Tokens {
		fail("declares more CreatureTokens than Tokens (#3165)")
	}
	if p.TokensPerControlled != "" && !onActivated(slot) && slot != PurposeOnTriggered {
		fail("sets TokensPerControlled off a triggered or activated row — it counts at resolution (#3165)")
	}
	if t := p.TokensPerControlled; t != strings.ToLower(t) || strings.ContainsAny(t, " \t—") {
		fail("names a TokensPerControlled subtype that is not one lowercase word (#3165)")
	}
	if c := p.TokensCounted; c != "" {
		if !c.Known() {
			fail(fmt.Sprintf("names a TokensCounted %q other than source_plus_one_counters, source_counters, source_power, lands_you_control, x, paid_x or target_opponents_creatures (#6917, #7912, #8015, #8753, #10117)", c))
		}
		if c == game.TokenCountLandsYouControl && slot != PurposeOnActivated && slot != PurposeOnCard {
			fail("sets TokensCounted lands_you_control off an activated row of its controller's own or the card itself (#7912, #8079)")
		}
		if c == game.TokenCountX && slot != PurposeOnCard && !(slot == PurposeOnActivated && p.CycledPayoff) {
			fail("sets TokensCounted x off the card or a CycledPayoff row — only a spell has a cast X, and a cycle trigger its cycling's (#8015, #8705)")
		}
		if c == game.TokenCountPaidX && !(slot == PurposeOnActivated && p.CycledPayoff) {
			fail("sets TokensCounted paid_x off a CycledPayoff row — only a cycle trigger's payment is priced by the mana left (#8753)")
		}
		if c == game.TokenCountTargetOpponentsCreatures && slot != PurposeOnCard {
			fail("sets TokensCounted target_opponents_creatures off the card — only a spell has target opponents to count (#10117)")
		}
		if slot == PurposeOnCard && c != game.TokenCountX && c != game.TokenCountLandsYouControl && c != game.TokenCountTargetOpponentsCreatures {
			fail("sets the card's TokensCounted to anything but x, lands_you_control or target_opponents_creatures — the card counts only its cast X, its controller's lands or its target opponents' creatures (#8015, #8079, #10117)")
		}
		if c != game.TokenCountX && slot != PurposeOnActivated && !(slot == PurposeOnCard && (c == game.TokenCountLandsYouControl || c == game.TokenCountTargetOpponentsCreatures)) && !(slot == PurposeOnTriggered && (p.Fires == game.FiresSelfDies || p.Fires == game.FiresSelfAttacks || p.Fires == game.FiresYourUpkeep)) {
			fail("sets TokensCounted off an activated row of its controller's own, a self_dies, a self_attacks or a your_upkeep trigger — it counts its source's own state (#6917, #7381, #7618)")
		}
		if p.Tokens != 0 || p.CreatureTokens != 0 || p.TokensPerControlled != "" || p.CreatureTokenToughness <= 0 || p.CreatureTokenPower < 0 {
			fail("sets TokensCounted beside Tokens, CreatureTokens or TokensPerControlled, or without each token's CreatureTokenPower/CreatureTokenToughness (#6917)")
		}
	}
	if p.CycledPayoff && slot != PurposeOnActivated {
		fail("sets CycledPayoff off an activated row — it says what a cycling row's own cycle trigger does (#8705)")
	}
	if p.CreatureTokenSizeX && (!p.CycledPayoff || p.Tokens != 0 || p.CreatureTokens != 0 || p.CreatureTokenPower != 0 || p.CreatureTokenToughness != 0 || p.TokensCounted != "") {
		fail("sets CreatureTokenSizeX off a CycledPayoff row, or beside Tokens, CreatureTokens, a printed size or TokensCounted: the one X/X token has no printed number (#8705)")
	}
	if p.CreatureTokenKeywords != "" && ((p.CreatureTokenToughness <= 0 && !p.CreatureTokenSizeX) || p.CreatureTokenKeywords != strings.ToLower(p.CreatureTokenKeywords) || strings.Contains(p.CreatureTokenKeywords, " ")) {
		fail("sets CreatureTokenKeywords without each token's CreatureTokenToughness, or not as lowercase comma-separated keywords (#7011)")
	}
	onSource := slot == PurposeOnTriggered || slot == PurposeOnFaceUp || slot == PurposeOnActivated || slot == PurposeOnAnyPlayerActivated
	if p.Pump != nil && !onSource {
		fail("sets Pump off a triggered or activated row — a pump is what an ability gives its own source")
	}
	if p.AttackerPump != nil && (slot != PurposeOnTriggered || p.Fires != game.FiresHostAttacks) {
		fail("sets AttackerPump off a triggered row whose Fires is host_attacks — it is what an Equipment's attack trigger gives the creature that attacked (#10293)")
	}
	if p.AttackerPump != nil && (p.AttackerPump.CantBlock || p.AttackerPump.Power < 0 || p.AttackerPump.Toughness < 0) {
		fail("sets an AttackerPump that takes power or toughness away or says can't block — it is a benefit to the attacker (#10293)")
	}
	if p.AttackerPumpPerEnergy && p.AttackerPump == nil {
		fail("sets AttackerPumpPerEnergy without an AttackerPump — it says that pump also counts its controller's energy (#10293)")
	}
	if p.Pump != nil && p.Pump.CantBlock {
		fail("sets CantBlock on a row's pump of its own source — \"can't block\" is a harm, declared on a target's entry (#4977)")
	}
	if p.PreventCombatDamageToSelf && !onSource {
		fail("sets PreventCombatDamageToSelf off a triggered or activated row")
	}
	if p.Answers != 0 && !answersSlot(slot) && !(slot == PurposeOnTriggered && p.Answers == game.AnswerRemove) {
		fail("declares Answers off an activated row, the card, a spell's mode or an alternative cost, other than AnswerRemove (an edict) on a triggered one — nothing reads it there (ADR 0142 §2 and its amendment of 2026-10-30, ADR 0009 #3882)")
	}
	switch p.EdictPlayer {
	case "":
	case game.EdictEventActor, game.EdictEventTarget, game.EdictOpponents:
		if slot != PurposeOnTriggered || !p.Answers.Has(game.AnswerRemove) {
			fail("sets EdictPlayer off a triggered row or without AnswerRemove — it says whose permanents a triggered edict takes (#7595)")
		}
	default:
		fail("names an EdictPlayer this build does not know (#7595)")
	}
	if p.EachPlayerSacrificesX != "" && (p.EachPlayerSacrificesX != game.SacrificesCreature || slot != PurposeOnTriggered || !p.Answers.Has(game.AnswerRemove)) {
		fail("sets EachPlayerSacrificesX off a triggered row, without AnswerRemove, or to an unknown kind of permanent — it is what a cast trigger takes for the spell's X (#8951)")
	}
	if p.CountersPerSacrificed < 0 || p.CountersPerSacrificed > 0 && p.EachPlayerSacrificesX == "" {
		fail("sets CountersPerSacrificed below zero or without EachPlayerSacrificesX — it is what each permanent so sacrificed adds to the source (#8951)")
	}
	if p.PreventsCombatDamageOnly && !p.Answers.Has(game.AnswerPrevent) {
		fail("sets PreventsCombatDamageOnly without AnswerPrevent — it narrows the prevent answer it sits beside (#7251)")
	}
	if p.BlockersFromCombat && !p.Answers.Has(game.AnswerMakesBlocker) {
		fail("sets BlockersFromCombat without AnswerMakesBlocker — it narrows the makes_blocker answer it sits beside (#8052)")
	}
	if p.PreventsOnlyDamageToYou && !p.Answers.Has(game.AnswerPrevent) {
		fail("sets PreventsOnlyDamageToYou without AnswerPrevent — it narrows the prevent answer it sits beside (#7313)")
	}
	if p.GrowsFromPreventedDamage && (slot != PurposeOnCard || !p.ShieldsController) {
		fail("sets GrowsFromPreventedDamage off the card or without ShieldsController — it sizes the flash shield's body (#10373)")
	}
	if p.DamagesUntargetedPlayer && slot != PurposeOnCard && slot != PurposeOnSpellMode && slot != PurposeOnActivated &&
		slot != PurposeOnAnyPlayerActivated && slot != PurposeOnTriggered {
		fail("sets DamagesUntargetedPlayer off the card, a spell's mode, or an activated or triggered row — nothing reads it there (#7313)")
	}
	if p.TapsCreature && (!onActivated(slot) || p.Answers&^game.AnswerRestrict != 0) {
		fail("sets TapsCreature off an activated row or beside Answers other than AnswerRestrict — it says that tapping its target creature is all the row does, which has its own windows (#8258)")
	}
	if p.HitsUntargetedPermanents && slot != PurposeOnCard && slot != PurposeOnSpellMode && slot != PurposeOnActivated &&
		slot != PurposeOnAnyPlayerActivated && slot != PurposeOnTriggered {
		fail("sets HitsUntargetedPermanents off the card, a spell's mode, or an activated or triggered row — nothing reads it there (#8243)")
	}
	if p.NeedsExiledCard && slot != PurposeOnActivated {
		fail("sets NeedsExiledCard off an activated row — it says the row does nothing while no card is exiled with its source (#7459)")
	}
	if r := p.SelfReturn; r != nil {
		if slot != PurposeOnTriggered && slot != PurposeOnActivated {
			fail("sets SelfReturn off a triggered or activated row — it says that row returns its own card from the graveyard (#7242)")
		}
		if r.To != game.ZoneHand && r.To != game.ZoneBattlefield || r.Life < 0 {
			fail("sets a SelfReturn that goes to neither hand nor battlefield, or costs negative life (#7242)")
		}
	}
	if p.ExiledCardForToken && !p.NeedsExiledCard {
		fail("sets ExiledCardForToken without NeedsExiledCard — the card it trades for a token is one exiled with its source (#6665)")
	}
	if p.NeedsAttackers && slot != PurposeOnActivated {
		fail("sets NeedsAttackers off an activated row — it says the row does nothing while no creature is attacking (#7573)")
	}
	if p.RemovesAttacker && slot != PurposeOnActivated {
		fail("sets RemovesAttacker off an activated row — it says the row takes its target attacker out of combat (#8302)")
	}
	if (p.EmptyWhen != "" && !p.EmptyWhen.Known()) || p.TargetMills < 0 {
		fail("sets an EmptyWhen that is no known case, or a negative TargetMills (#7613)")
	}
	if p.EmptyWhen == game.EmptyWithoutTargets {
		if slot != PurposeOnCard {
			fail("sets EmptyWhen \"without_targets\" off the card — it says a spell cast with no target does nothing (#8414)")
		}
	} else if (p.EmptyWhen != "" || p.TargetMills != 0) && slot != PurposeOnActivated {
		fail("sets EmptyWhen or TargetMills off an activated row — they say what one activation does (#7613)")
	}
	if (p.EachOpponentMills != 0 || p.EachOpponentMillsCounted != "") && slot != PurposeOnCard && slot != PurposeOnActivated {
		fail("sets EachOpponentMills off the card or an activated row — nothing reads it there (#7655)")
	}
	if c := p.SelfMillsCounted; c != "" && (slot != PurposeOnTriggered || p.SelfMills != 0 ||
		(c != game.MillCountSourcePower || p.Fires != game.FiresSelfAttacks) && (c != game.MillCountTwiceCastX || p.Fires != "")) {
		fail("sets SelfMillsCounted off a triggered row, beside SelfMills, or to a count its row can't have: source_power on a self_attacks row (#8706), twice_cast_x on an enters row (#10208); a counted mill has no printed number")
	}
	if p.DeclineEmptiesLibrary && slot != PurposeOnTriggered {
		fail("sets DeclineEmptiesLibrary off a triggered row — it says what declining a cumulative upkeep does (#9312)")
	}
	if p.EachOpponentMills < 0 || (p.EachOpponentMills != 0 && p.EachOpponentMillsCounted != "") {
		fail("sets EachOpponentMills below zero, or beside EachOpponentMillsCounted: a counted mill has no printed number (#7655)")
	}
	if c := p.EachOpponentMillsCounted; c != "" && c != game.MillCountTheirHand && c != game.MillCountYourHand {
		fail("names an EachOpponentMillsCounted other than cards_in_their_hand or cards_in_your_hand (#7655)")
	}
	if p.Sweep.DamagesOpponents && p.Sweep.How != game.SweepDamage {
		fail("sets Sweep.DamagesOpponents on a sweep that deals no damage (#7655)")
	}
	if p.Sweep.DamagesOpponents && p.Sweep.Amount != 0 {
		fail("sets Sweep.DamagesOpponents beside a printed amount — that is DamageEachOpponent (#7655)")
	}
	if p.MillPlan && slot != PurposeOnCard {
		fail("sets MillPlan off the card — it says what the card wants, not what a row does (#7613)")
	}
	if p.ManaOnly && (slot != PurposeOnCard || p.Answers != game.AnswerValue) {
		fail("sets ManaOnly off the card, or beside anything but AnswerValue: it says the spell does nothing but add mana (#7417)")
	}
	if p.CountsFightCreatures && ((slot != PurposeOnCard && slot != PurposeOnSpellMode) || p.Answers != game.AnswerValue) {
		fail("sets CountsFightCreatures off a spell or its modes, or beside anything but AnswerValue (#7816)")
	}
	switch p.ManaCounted {
	case "", game.ManaCountCreatures, game.ManaCountCreatureCardsInYourGraveyard, game.ManaCountCreaturesOfSubtype:
	default:
		fail("names a ManaCounted other than creatures, creature_cards_in_your_graveyard or creatures_of_subtype (#7242)")
	}
	if p.ManaCounted != "" && !p.ManaOnly {
		fail("sets ManaCounted without ManaOnly: with nothing to count, the spell must do nothing (#7242)")
	}
	if (p.ManaCounted == game.ManaCountCreaturesOfSubtype) != (p.ManaCountSubtype != "") {
		fail("sets ManaCountSubtype without ManaCounted creatures_of_subtype, or that count without a subtype (#7242)")
	}
	if p.YesSpellTax < 0 || (p.YesSpellTax != 0 && slot != PurposeOnTriggered) {
		fail("sets YesSpellTax off a triggered row or below zero — it is the spell tax an optional trigger's yes takes on (#7574)")
	}
	checkAnswerBits(p.Answers, fail)
	checkSaves(p, slot, fail)
	checkSurvivesSourceOnly(p, slot, fail)
	if p.AwakenLand != 0 && slot != PurposeOnAltCost {
		fail("sets AwakenLand off an alternative cost — it is what an awaken offer adds (ADR 0135 §3)")
	}
	checkPump(p.Pump, fail)
	checkTeamPump(p, slot, fail)
	if p.Ventures < 0 || p.Ventures != 0 && slot != PurposeOnCard && slot != PurposeOnSpellMode && slot != PurposeOnActivated && !(slot == PurposeOnTriggered && (venturesFire(p.Fires) || venturesFireCounted(p))) {
		fail("sets Ventures below zero, or off the card, a spell's mode, its activated rows and a triggered row that fires on its source attacking, dealing combat damage to a player or dying — it is what the spell, the mode, the enters effect, the row or one firing does (#8338)")
	}
	checkFiresIf(p, fail)
	if p.LoseLifeEachOpponentX && slot != PurposeOnCard {
		fail("sets LoseLifeEachOpponentX off the card — it is the announced X of a spell (#6594)")
	}
	if p.GainLifeX && slot != PurposeOnCard {
		fail("sets GainLifeX off the card — it is the announced X of a spell (#7087)")
	}
	if p.EntersTriggerXCounters && slot != PurposeOnCard {
		fail("sets EntersTriggerXCounters off the card — it is the creature's own enters trigger putting the announced X counters on it (#8455)")
	}
	if p.HalvesX && (slot != PurposeOnCard || !p.DrawsIsX && !p.GainLifeX) {
		fail("sets HalvesX off the card or without DrawsIsX or GainLifeX — it halves the announced X they read (#7138)")
	}
	if d := p.DevotionDrain; d != "" {
		if slot != PurposeOnCard {
			fail("sets DevotionDrain off the card — it is a permanent's enters drain (#6724)")
		}
		if strings.Trim(d, "WUBRG") != "" {
			fail("names a DevotionDrain colour outside WUBRG (#6724)")
		}
		if p.LoseLifeEachOpponentX {
			fail("sets both LoseLifeEachOpponentX and DevotionDrain (#6724)")
		}
	}
	if p.SubtypeDrain != "" && (slot != PurposeOnCard || p.DevotionDrain != "" || p.LoseLifeEachOpponentX) {
		fail("sets SubtypeDrain off the card, or beside DevotionDrain or LoseLifeEachOpponentX — it is a permanent's enters drain counted by one subtype (#8385)")
	}
	if n := p.EachPlayerLosesLifeShare; n != 0 && (slot != PurposeOnCard || n < 2) {
		fail("sets EachPlayerLosesLifeShare off the card or below 2 — it is a permanent's enters loss of 1/N of each player's life (#8333)")
	}
	if n := p.DamageEachPlayer; n != 0 && (slot != PurposeOnFaceUp || n < 0) {
		fail("sets DamageEachPlayer outside Purpose.FaceUp or below 0 — it is a turned-face-up trigger's damage to each player (#10078)")
	}
	if p.DoublesTurnedFaceUpTriggers && slot != PurposeOnCard {
		fail("sets DoublesTurnedFaceUpTriggers off the card — it is a permanent's static (#10078)")
	}
	if w := p.WinsGame; w != nil {
		if slot != PurposeOnCard {
			fail("sets WinsGame off the card — it is the card's alternate win (#8277)")
		}
		if msg := WinConditionProblem(*w); msg != "" {
			fail(msg)
		}
	}
	if db := p.DamageBonus; db != nil {
		if slot != PurposeOnCard {
			fail("sets DamageBonus off the card — it is a permanent's static amplifier (#6638)")
		}
		if db.Plus < 0 || db.Times < 0 || (db.Plus == 0 && db.Times < 2 && !db.HalvesTaken) {
			fail("declares a DamageBonus that adds nothing, or takes damage away (#6638)")
		}
		if strings.Trim(db.Colors, "WUBRG") != "" {
			fail("names a DamageBonus colour outside WUBRG (#6638)")
		}
		if db.OpponentsLifeOnOwnTurn && (db.HalvesTaken || db.PlusOneCounterSources) {
			fail("sets OpponentsLifeOnOwnTurn beside HalvesTaken or PlusOneCounterSources: a life-loss bonus changes no damage (#7841)")
		}
	}
	if p.OpponentsCreaturesShrink != 0 {
		if slot != PurposeOnCard {
			fail("sets OpponentsCreaturesShrink off the card — it is a permanent's static ability (#7150)")
		}
		if p.OpponentsCreaturesShrink < 0 {
			fail("declares a negative OpponentsCreaturesShrink — it is the toughness taken away (#7150)")
		}
	}
	if p.OpponentsCantBlock && slot != PurposeOnCard {
		fail("sets OpponentsCantBlock off the card — it is a spell's effect on the opponents' blockers (#6610)")
	}
	if p.GoadsOpponents && slot != PurposeOnCard {
		fail("sets GoadsOpponents off the card — it is a spell's goad of the opponents' creatures (#7154)")
	}
	if p.ReturnsGoadedToOpponent && slot != PurposeOnCard {
		fail("sets ReturnsGoadedToOpponent off the card — it is a spell's return of an opponent's creature to them, goaded (#7939)")
	}
	if p.CastBan && !p.Answers.Has(game.AnswerRestrict) {
		fail("sets CastBan without AnswerRestrict — it narrows where a restrict row's cast ban matches (#10011)")
	}
	if p.ForcesOpponentsAttack && slot != PurposeOnActivated {
		fail("sets ForcesOpponentsAttack off an activated row — it is Bident of Thassa's row's requirement on the opponents' creatures (#7041)")
	}
	if p.CounterRefundsMana && slot != PurposeOnCard {
		fail("sets CounterRefundsMana off the card — it is the refund of a counterspell (#6657)")
	}
	if p.CounterUnlessPays != 0 && slot != PurposeOnCard && slot != PurposeOnSpellMode {
		fail("sets CounterUnlessPays off the card or a spell's mode — it is the tax of a pay-unless counterspell (#6717, #9119)")
	}
	if p.CounterUnlessPays < 0 {
		fail("sets CounterUnlessPays below zero — it is the generic mana the countered spell's controller pays (#6717)")
	}
	if sg := p.StandingGrant; sg != nil {
		if slot != PurposeOnCard {
			fail("sets StandingGrant off the card — it is what a permanent's static abilities give the team (#6724)")
		}
		if sg.Pump.Power < 0 || sg.Pump.Toughness < 0 || (sg.Pump.Power == 0 && sg.Pump.Toughness == 0 && len(sg.Pump.Keywords) == 0) {
			fail("sets StandingGrant without a pump that only adds (#6724)")
		}
	}
	if an := p.OwnTurnAnimates; an != nil {
		if slot != PurposeOnCard {
			fail("sets OwnTurnAnimates off the card — it is what a permanent's static abilities make of its controller's other permanents on that controller's turn (#10156)")
		}
		if an.MinManaValue < 0 || an.Power <= 0 || an.Toughness <= 0 {
			fail("sets OwnTurnAnimates without a positive base power and toughness (#10156)")
		}
	}
	if cg := p.CommanderGrant; cg != nil {
		checkCommanderGrant(name, where, slot, cg, fail)
	}
	if p.TeamPumpPerCreature && p.TeamPump == nil {
		fail("sets TeamPumpPerCreature without a TeamPump — it says the TeamPump's amounts are per creature (#6594)")
	}
	if p.TeamPumpMinPower != 0 && p.TeamPump == nil {
		fail("sets TeamPumpMinPower without a TeamPump — it says which creatures the TeamPump reaches (#6608)")
	}
	if p.TeamPumpMinPower < 0 {
		fail("has a negative amount")
	}
	if p.TeamPumpExceptSubtype != "" && p.TeamPump == nil {
		fail("sets TeamPumpExceptSubtype without a TeamPump — it says which creatures the TeamPump leaves out (#7155)")
	}
	if p.TeamPumpOthers && p.TeamPump == nil {
		fail("sets TeamPumpOthers without a TeamPump — it says the TeamPump leaves out its own source (#8217)")
	}
	if p.TeamPumpExceptSubtype != "" && p.TeamPumpSubtype != "" {
		fail("sets TeamPumpExceptSubtype beside a TeamPumpSubtype — a pump reaches one subtype or every creature but one (#7155)")
	}
	if p.TreasureExtraMana != 0 {
		fail("sets TreasureExtraMana on a purpose — it is what a Class's level turns on, declared by LevelUpWithStatic (#7080)")
	}
	if (p.EntersSteals != "" && slot != PurposeOnCard) || (p.EntersStealsUpToX && p.EntersSteals == "") {
		fail("sets EntersSteals off the card, or EntersStealsUpToX without it (#7654)")
	}
	if p.CantLoseAtLife < 0 || (p.CantLoseAtLife != 0 && slot != PurposeOnCard) {
		fail("sets CantLoseAtLife below zero or off the card — it is the spell's own fateful hour (#8286)")
	}
	checkFires(p, slot, fail)
	checkDiscardPayoff(p.DiscardPayoff, fail)
	checkDiscardPayoff(p.OnOpponentDiscard, fail)
	checkLandfallPayoff(p.LandfallPayoff, fail)
	if l := p.LandfallPayoff; l != nil && l.CreatureSubtype != "" {
		fail("is a landfall payoff with a creature subtype — CreatureSubtype is a creature-enter row's (#7317)")
	}
	if c := p.CreatureEnterPayoff; c != nil {
		l := game.LandfallPayoff(*c)
		// #7317: a typed row's own target entries can be all it pays
		// (Coercive Recruiter's steal).
		if l.CreatureSubtype == "" || l != (game.LandfallPayoff{CreatureSubtype: l.CreatureSubtype}) || p.Targets == nil {
			checkLandfallPayoff(&l, fail)
		}
		if l.LandSubtype != "" {
			fail("is a creature-enter payoff with a land subtype — LandSubtype is a landfall row's (#7135)")
		}
	}
	checkLifeGainPayoff(p.LifeGainPayoff, fail)
	checkTargetPunish(p.TargetPunish, slot, fail)
	if c := p.CountersManaValue; c != "" && (slot != PurposeOnTriggered || c != game.CountersMVChargeCounters) {
		fail("sets CountersManaValue off a triggered row, or to a count other than source_charge_counters (#9047)")
	}
	checkSweep(p.Sweep, fail)
	checkPickedRemoval(p.PickedRemoval, slot, fail)
	checkSacrificePayoff(p.SacrificePayoff, slot, fail)
	checkRiders(p, slot, fail)
	checkResolutionMana(p.ResolutionMana, slot, fail)
	if (p.Kicked != nil || p.FaceUp != nil) && slot != PurposeOnCard {
		fail("sets Kicked or FaceUp off the card — what a kicker or a turn face up adds is the card's own (#3762)")
	}
}

// checkCommanderGrant is the guard for Purpose.CommanderGrant (#8402, ADR
// 0251): the card's own, saying something, its firing a triggered row's
// legal declaration that also says when it fires.
func checkCommanderGrant(name, where string, slot PurposeSlot, cg *game.CommanderGrant, fail func(string)) {
	if slot != PurposeOnCard {
		fail("sets CommanderGrant off the card — it is what a Background gives a commander creature (#8402)")
	}
	pumps := cg.Pump.Power != 0 || cg.Pump.Toughness != 0 || len(cg.Pump.Keywords) > 0
	if cg.Pump.Power < 0 || cg.Pump.Toughness < 0 || cg.Pump.CantBeBlocked || cg.Pump.CantBlock || len(cg.Pump.OneOf) > 0 {
		fail("sets a CommanderGrant whose Pump is not a lasting one that only adds (#8402)")
	}
	if cg.Team != nil {
		CheckPurpose(name, where+" commander grant", PurposeOnCard, game.Purpose{StandingGrant: cg.Team})
	}
	if cg.Does == nil {
		if cg.AsItEnters {
			fail("sets CommanderGrant.AsItEnters without Does — it says when Does fires (#8402)")
		}
		if !pumps && cg.Team == nil {
			fail("sets a CommanderGrant that gives nothing — leave it nil (#8402)")
		}
		return
	}
	switch d := cg.Does; {
	case d.IsZero():
		fail("sets a CommanderGrant.Does that says nothing — leave it nil (#8402)")
	case d.Fires == "" && !cg.AsItEnters:
		fail("sets CommanderGrant.Does without Fires or AsItEnters — a reader must know how often it fires (#8402)")
	case d.Kicked != nil || d.FaceUp != nil || d.Targets != nil || d.Answers != 0:
		fail("sets a CommanderGrant.Does with Kicked, FaceUp, Targets or Answers (#8402)")
	}
	CheckPurpose(name, where+" commander grant", PurposeOnTriggered, *cg.Does)
}

// venturesFire reports whether a triggered row of frequency f may
// declare Ventures beside it (#8338): one firing on its source attacking
// (Triumphant Adventurer), dealing combat damage to a player (Yuan-Ti
// Malison) or dying (Clattering Skeletons) ventures that many times, and
// so does one on its controller casting a spell (Varis, Silverymoon
// Ranger, once a turn) or a creature entering under its control
// (Radiant Solar's other nontoken creatures).
func venturesFire(f game.TriggerFrequency) bool {
	switch f {
	case game.FiresSelfAttacks, game.FiresCombatDamageToPlayer, game.FiresSelfDies, game.FiresYouCast, game.FiresCreatureEnters:
		return true
	}
	return false
}

// checkFires is the guard for Purpose.Fires and the fields that ride on
// it (#6595). Fires is a triggered row's, needs something one firing
// does, and is refused beside a payoff that already says when it pays.
// EnteringCounters and DrawsAtPower are a creature_enters row's,
// LoseLifeThatMuch a life_gain row's. DoublesPlusOneCounters and
// CreatureEntryCounters are the card's own statics.
func checkFires(p game.Purpose, slot PurposeSlot, fail func(string)) {
	if p.EnteringCounters < 0 || p.EnteringDamage < 0 || p.DrawsAtPower < 0 || p.CreatureEntryCounters < 0 || p.DrawerLosesLife < 0 || p.EntererLosesLife < 0 || p.CasterLosesLife < 0 || p.ActivatorLosesLife < 0 || p.SacrificerPoison < 0 || p.DamageDefender < 0 || p.AttackersAtLeast < 0 {
		fail("has a negative amount")
	}
	if p.UnlocksAtPower < 0 || (p.UnlocksAtPower > 0 && slot != PurposeOnTriggered) {
		fail("sets UnlocksAtPower below 0 or off a triggered row — it is the power checked after the row's +1/+1 counter (#7380)")
	}
	if p.DrawerAnyPlayer && p.DrawerLosesLife == 0 {
		fail("sets DrawerAnyPlayer without DrawerLosesLife — it widens a draw punisher to every player's draw (#6610)")
	}
	if p.EntererAnyPlayer && p.EntererLosesLife == 0 {
		fail("sets EntererAnyPlayer without EntererLosesLife — it widens an entry punisher to every player's creature (#9415)")
	}
	if p.ReflectsDamageOf != "" && (slot != PurposeOnTriggered || p.ReflectsDamageOf != strings.ToLower(p.ReflectsDamageOf)) {
		fail("sets ReflectsDamageOf off a triggered row or not in lowercase — it is the subtype whose damage the trigger deals on (#6610)")
	}
	if p.DoublesTokens && slot != PurposeOnCard {
		fail("sets DoublesTokens off the card — it is the card's own static (#7654)")
	}
	if p.DoublesDamageToChosen && slot != PurposeOnCard {
		fail("sets DoublesDamageToChosen off the card — it is the card's own replacement (#8217)")
	}
	if (p.DoublesPlusOneCounters || p.CreatureEntryCounters != 0 || p.ExtraPlusOneCounters != 0) && slot != PurposeOnCard {
		fail("sets DoublesPlusOneCounters, ExtraPlusOneCounters or CreatureEntryCounters off the card — each is the card's own static (#6595, #7736)")
	}
	if p.ExtraPlusOneCounters < 0 {
		fail("has a negative ExtraPlusOneCounters")
	}
	if p.GraveyardCount != nil {
		fail("declares GraveyardCount — it is projected from the card's own graveyard-count static, never declared (#9163)")
	}
	if p.TopOfLibraryPlay != nil {
		fail("declares TopOfLibraryPlay — it is projected from the card's top-of-library permission, never declared (#8393)")
	}
	if p.EquipCost != "" {
		fail("declares EquipCost — it is projected from the card's equip ability, never declared (#7736)")
	}
	if p.DamageEachOpponentPerType != "" {
		if slot != PurposeOnTriggered || p.Fires != game.FiresSelfAttacks {
			fail("sets DamageEachOpponentPerType on a row that does not fire on its source attacking (#7638)")
		}
		if p.DamageEachOpponent != 0 || p.DamageEachOpponentPower {
			fail("counts the damage to each opponent beside a printed DamageEachOpponent, or two ways (#7638)")
		}
		if t := p.DamageEachOpponentPerType; t != strings.ToLower(t) || strings.ContainsAny(t, " \t—") {
			fail("names a DamageEachOpponentPerType subtype that is not one lowercase word (#7638)")
		}
	}
	if p.DamageAnyTargetPerType != "" {
		if slot != PurposeOnTriggered || p.Fires != game.FiresSelfAttacks {
			fail("sets DamageAnyTargetPerType on a row that does not fire on its source attacking (#10156)")
		}
		if p.DamageEachOpponent != 0 || p.DamageEachOpponentPower || p.DamageEachOpponentPerType != "" || p.DamageDefenderPerType != "" || p.DamageDefender != 0 {
			fail("counts the damage to any target beside a printed or another counted attack damage (#10156)")
		}
		if t := p.DamageAnyTargetPerType; t != strings.ToLower(t) || strings.ContainsAny(t, " \t—") {
			fail("names a DamageAnyTargetPerType subtype that is not one lowercase word (#10156)")
		}
	}
	if p.DamageDefenderPerType != "" {
		if slot != PurposeOnTriggered || p.Fires != game.FiresSelfAttacks {
			fail("sets DamageDefenderPerType on a row that does not fire on its source attacking (#8234)")
		}
		if p.DamageEachOpponent != 0 || p.DamageEachOpponentPower || p.DamageEachOpponentPerType != "" {
			fail("counts the defending player's damage beside a damage to each opponent (#8234)")
		}
		if t := p.DamageDefenderPerType; t != strings.ToLower(t) || strings.ContainsAny(t, " \t—") {
			fail("names a DamageDefenderPerType type that is not one lowercase word (#8234)")
		}
	}
	if p.SacrificedWithout != "" && (slot != PurposeOnTriggered || p.SacrificedWithout != strings.ToLower(p.SacrificedWithout)) {
		fail("sets SacrificedWithout off a triggered row or not in lowercase — it is what a state trigger's source needs to stay (#7617)")
	}
	if p.Fires == "" {
		if p.AttackerMinPower != 0 {
			fail("sets AttackerMinPower without Fires — it is the power an attacker needs to fire the row (#7638)")
		}
		if p.PlayerSacrifices != "" {
			fail("sets PlayerSacrifices without Fires — it is what one firing of an upkeep trigger takes (#7617)")
		}
		if p.PerOpponent {
			fail("sets PerOpponent without Fires — it says one firing repeats for each opponent (#6659)")
		}
		if p.OncePerTurn {
			fail("sets OncePerTurn without Fires — it caps how often the row fires (#7080)")
		}
		if p.AttackersAtLeast != 0 {
			fail("sets AttackersAtLeast without Fires player_attacks (#6922)")
		}
		if p.EnteringCounters != 0 || p.EnteringDamage != 0 || p.DrawsAtPower != 0 || p.LoseLifeThatMuch || p.GainLifeThatMuch || p.DrawerLosesLife != 0 || p.EntererLosesLife != 0 {
			fail("sets EnteringCounters, EnteringDamage, DrawsAtPower, LoseLifeThatMuch, GainLifeThatMuch, DrawerLosesLife or EntererLosesLife without Fires — each says what one firing does (#6595, #7183)")
		}
		if p.SacrificerPoison != 0 || p.SacrificedNoncreatureToken {
			fail("sets SacrificerPoison or SacrificedNoncreatureToken without Fires opponent_sacrifice (#7023)")
		}
		if p.OwnReturnDraws != 0 {
			fail("sets OwnReturnDraws without Fires — it is what one firing's optional return pays (#7952)")
		}
		if p.CastSpells != "" {
			fail("sets CastSpells without Fires you_cast (#7080)")
		}
		if p.CasterLosesLife != 0 || p.CasterHitAtPower {
			fail("sets CasterLosesLife or CasterHitAtPower without Fires opponent_cast (#10362)")
		}
		if p.ActivatorLosesLife != 0 {
			fail("sets ActivatorLosesLife without Fires opponent_activates (#10397)")
		}
		// #7975: a turned-face-up trigger's return rides Purpose.FaceUp,
		// which fires once, as the permanent turns up.
		if p.DamageEachOpponentCastMV || p.TargetCounters != 0 || (p.GraveyardReturn != nil && slot != PurposeOnFaceUp) || p.CopiesToken {
			fail("sets DamageEachOpponentCastMV, TargetCounters, GraveyardReturn or CopiesToken without Fires — each is what one firing does (#7080)")
		}
		if p.Manifests != 0 {
			fail("sets Manifests without Fires — it is what one firing manifests (#7331)")
		}
		if p.DamageDefender != 0 {
			fail("sets DamageDefender without Fires — it is what one firing of a creature_attacks row deals (#6724)")
		}
		if p.CounterAnthem != nil {
			fail("sets CounterAnthem without Fires — it is what one firing of a creature_attacks row builds toward (#6724)")
		}
		if p.HalvesLife {
			fail("sets HalvesLife without Fires — it is what one firing of a combat_damage_to_player row does (#6791)")
		}
		if p.AttackerCounters != 0 {
			fail("sets AttackerCounters without Fires — it is what one firing of a combat_damage_to_player row does (#6724)")
		}
		if p.LoseLifeEachOpponentCounted != "" {
			fail("sets LoseLifeEachOpponentCounted without Fires — it is what one firing of a combat_damage_to_player row does (#7631)")
		}
		return
	}
	if slot != PurposeOnTriggered {
		fail("sets Fires off a triggered row — it is how often a trigger fires (#6595)")
	}
	if !p.Fires.Known() {
		fail(fmt.Sprintf("sets Fires to %q, which is not a known frequency (#6595)", p.Fires))
	}
	if p.DeathPayoff || p.DiscardPayoff != nil || p.LandfallPayoff != nil || p.CreatureEnterPayoff != nil || p.LifeGainPayoff != nil {
		fail("sets Fires beside a payoff that already says when it pays (#6595)")
	}
	if (p.EnteringCounters != 0 || p.EnteringDamage != 0 || p.DrawsAtPower != 0) && p.Fires != game.FiresCreatureEnters {
		fail("sets EnteringCounters, EnteringDamage or DrawsAtPower on a row that does not fire on a creature entering (#6595, #7183)")
	}
	if p.DrawsAtPower != 0 && p.Draws == 0 {
		fail("sets DrawsAtPower without Draws — it is the power a creature needs for the row's draw (#6595, #6719)")
	}
	if p.LoseLifeThatMuch && p.Fires != game.FiresLifeGain {
		fail("sets LoseLifeThatMuch on a row that does not fire on its controller gaining life (#6595)")
	}
	if p.GainLifeThatMuch && p.Fires != game.FiresOpponentLosesLife {
		fail("sets GainLifeThatMuch on a row that does not fire on an opponent losing life (#8011)")
	}
	if p.DrawerLosesLife != 0 && p.Fires != game.FiresOpponentDraw {
		fail("sets DrawerLosesLife on a row that does not fire on an opponent drawing (#6626)")
	}
	if p.EntererLosesLife != 0 && p.Fires != game.FiresOpponentCreatureEnters {
		fail("sets EntererLosesLife on a row that does not fire on an opponent's creature entering (#9415)")
	}
	if (p.CasterLosesLife != 0 || p.CasterHitAtPower) && p.Fires != game.FiresOpponentCast {
		fail("sets CasterLosesLife or CasterHitAtPower on a row that does not fire on an opponent casting a spell (#10362)")
	}
	if (p.ActivatorLosesLife != 0) != (p.Fires == game.FiresOpponentActivates) {
		fail("sets ActivatorLosesLife without Fires opponent_activates, or opponent_activates without ActivatorLosesLife — one firing hits the activator (#10397)")
	}
	if (p.ActivatorSourceTypes != "" || p.ActivatorAnyPlayer) && p.ActivatorLosesLife == 0 {
		fail("sets ActivatorSourceTypes or ActivatorAnyPlayer without ActivatorLosesLife (#10397)")
	}
	if p.ActivatorSourceTypes != "" {
		for _, t := range strings.Split(p.ActivatorSourceTypes, ",") {
			switch t {
			case "artifact", "creature", "land", "enchantment", "planeswalker":
			default:
				fail("sets ActivatorSourceTypes to an unknown card type " + strconv.Quote(t) + " (#10397)")
			}
		}
	}
	if p.CasterLosesLife != 0 && p.CasterHitAtPower {
		fail("sets both CasterLosesLife and CasterHitAtPower — one firing hits the caster once (#10362)")
	}
	if p.SparesDrawStepDraw && p.Fires != game.FiresOpponentDraw {
		fail("sets SparesDrawStepDraw on a row that does not fire on an opponent drawing (#7747)")
	}
	if p.PlayerSacrifices != "" && p.PlayerSacrifices != game.SacrificesCreature {
		fail("sets PlayerSacrifices to an unknown kind of permanent " + strconv.Quote(p.PlayerSacrifices) + " (#7617)")
	}
	if p.PlayerSacrifices != "" && p.Fires != game.FiresOpponentUpkeep && p.Fires != game.FiresEachUpkeep {
		fail("sets PlayerSacrifices on a row that does not fire on another player's upkeep (#7617)")
	}
	if (p.SacrificerPoison != 0 || p.SacrificedNoncreatureToken) && p.Fires != game.FiresOpponentSacrifice {
		fail("sets SacrificerPoison or SacrificedNoncreatureToken on a row that does not fire on an opponent sacrificing (#7023)")
	}
	// #10362: an opponent_cast punisher's filter is noncreature or creature.
	punisher := p.Fires == game.FiresOpponentCast && (p.CasterLosesLife != 0 || p.CasterHitAtPower) &&
		(p.CastSpells == game.CastPayoffNoncreature || p.CastSpells == game.CastSpellsCreature)
	if p.CastSpells != "" && p.Fires != game.FiresYouCast && !punisher {
		fail("sets CastSpells on a row that does not fire on its controller casting a spell (#7080)")
	}
	switch p.CastSpells {
	case "", game.CastPayoffNoncreature, game.CastPayoffInstantOrSorcery, game.CastSpellsLegendary, game.CastSpellsTreasurePaid,
		game.CastSpellsArtifact, game.CastSpellsCreature, game.CastSpellsEnchantment, game.CastSpellsHistoric,
		game.CastSpellsColorlessCreature:
	default:
		fail("sets CastSpells to an unknown kind of spell " + strconv.Quote(p.CastSpells) + " (#7080)")
	}
	if p.FiresSubtype != "" && p.Fires != game.FiresYouCast && p.Fires != game.FiresCreatureAttacks && p.Fires != game.FiresYouAttackPlayer && p.Fires != game.FiresYourCardBinned && !p.DeathPayoff {
		fail("sets FiresSubtype on a row that fires neither on its controller casting a spell, nor on each creature its controller attacks with (#8385) or on a player its creatures of the subtype attack (#10396), nor on a card put into its controller's graveyard (#8698), and is no death payoff (#9281)")
	}
	if p.Fires == game.FiresYourCardBinned && p.FiresSubtype == "" {
		fail("fires on a card put into its controller's graveyard without the FiresSubtype it must have (#8698)")
	}
	if sp := p.SacrificePayoff; sp != nil && !sp.Of.Known() {
		fail(fmt.Sprintf("sets Fires on an optional sacrifice whose Of is %q — name the class given up, so the bot can price the firing before the prompt (#8698)", sp.Of))
	}
	if p.DamageEachOpponentCastMV && p.Fires != game.FiresYouCast {
		fail("sets DamageEachOpponentCastMV on a row that does not fire on its controller casting a spell (#7080)")
	}
	if p.TargetCounters < 0 || p.OwnReturnDraws < 0 || p.Manifests < 0 {
		fail("has a negative amount")
	}
	if p.CopiesToken && p.Fires != game.FiresBecomesLevel {
		fail("sets CopiesToken on a row that does not fire on its Class becoming a level (#7080)")
	}
	if p.GraveyardReturn != nil && slot != PurposeOnFaceUp && p.Fires != game.FiresBecomesLevel && p.Fires != game.FiresSelfLeaves && p.Fires != game.FiresSelfDies {
		fail("sets GraveyardReturn on a row that does not fire on its Class becoming a level or on its source leaving or dying (#7080, #7737, #7615)")
	}
	if r := p.GraveyardReturn; r != nil {
		switch r.Kind {
		case game.ReturnsCreature, game.ReturnsArtifact, game.ReturnsInstantOrSorcery, game.ReturnsNoncreaturePermanent:
		case game.ReturnsAnyCard:
			if slot != PurposeOnFaceUp || !r.ToHand {
				fail("sets GraveyardReturn of any card off a turned-face-up return to hand (#7975: Den Protector)")
			}
		default:
			fail("sets GraveyardReturn to an unknown kind of card " + strconv.Quote(r.Kind) + " (#7080)")
		}
		if r.Cards < 1 {
			fail("sets GraveyardReturn without a card to return (#7080)")
		}
		if r.MaxPower < 0 || (r.MaxPower > 0 && r.Kind != game.ReturnsCreature) {
			fail("sets GraveyardReturn's MaxPower below 0 or on a return of no creature card (#7737)")
		}
	}
	if p.DamageDefender != 0 && p.Fires != game.FiresCreatureAttacks {
		fail("sets DamageDefender on a row that does not fire on each creature its controller attacks with (#6724)")
	}
	if ca := p.CounterAnthem; ca != nil {
		if p.Fires != game.FiresCreatureAttacks {
			fail("sets CounterAnthem on a row that does not fire on each creature its controller attacks with (#6724)")
		}
		if ca.Kind == "" || ca.Threshold < 1 || ca.Pump.Power < 0 || ca.Pump.Toughness < 0 || (ca.Pump.Power == 0 && ca.Pump.Toughness == 0 && len(ca.Pump.Keywords) == 0) {
			fail("sets CounterAnthem without a counter kind, a threshold of at least 1 and a pump that only adds (#6724)")
		}
	}
	if p.AttackerMinPower < 0 || (p.AttackerMinPower != 0 && p.Fires != game.FiresYouAttack && p.Fires != game.FiresYouAttackPlayer) {
		fail("sets AttackerMinPower below 0, or on a row that does not fire on its controller attacking — it is the power an attacker needs to fire it (#7638)")
	}
	if p.HalvesLife && p.Fires != game.FiresCombatDamageToPlayer {
		fail("sets HalvesLife on a row that does not fire on its source dealing combat damage to a player (#6791)")
	}
	if p.AttackerCounters < 0 || (p.AttackerCounters != 0 && p.Fires != game.FiresCombatDamageToPlayer) {
		fail("sets AttackerCounters below 0, or on a row that does not fire on its source dealing combat damage to a player (#6724)")
	}
	if n := p.LoseLifeEachOpponentCounted; n != "" {
		if p.Fires != game.FiresCombatDamageToPlayer {
			fail("sets LoseLifeEachOpponentCounted on a row that does not fire on its source dealing combat damage to a player (#7631)")
		}
		if !n.Known() {
			fail(fmt.Sprintf("sets LoseLifeEachOpponentCounted to %q, which is not a known count (#7631)", n))
		}
		if p.LoseLifeEachOpponent != 0 {
			fail("sets LoseLifeEachOpponentCounted beside a printed LoseLifeEachOpponent (#7631)")
		}
	}
	if (p.AttackersAtLeast > 0) != (p.Fires == game.FiresPlayerAttacks) {
		fail("sets AttackersAtLeast without Fires player_attacks, or player_attacks without AttackersAtLeast — the row fires on an attack of that many creatures (#6922)")
	}
	once := p
	once.Fires, once.Answers, once.PerOpponent, once.AttackersAtLeast, once.OncePerTurn = "", 0, false, 0, false
	once.EnteringCounters, once.DrawsAtPower, once.LoseLifeThatMuch, once.DrawerLosesLife = 0, 0, false, 0
	once.EnteringDamage, once.AttackerMinPower = 0, 0
	once.EntererLosesLife = 0
	once.CasterLosesLife, once.CasterHitAtPower = 0, false
	once.ActivatorLosesLife, once.ActivatorSourceTypes, once.ActivatorAnyPlayer = 0, "", false
	once.FiresIf = ""
	once.GainLifeThatMuch = false
	once.SacrificerPoison, once.SacrificedNoncreatureToken, once.CastSpells = 0, false, ""
	if once.IsZero() && p.EnteringCounters == 0 && p.EnteringDamage == 0 && !p.LoseLifeThatMuch && !p.GainLifeThatMuch && p.DrawerLosesLife == 0 && p.EntererLosesLife == 0 && p.CasterLosesLife == 0 && !p.CasterHitAtPower && p.ActivatorLosesLife == 0 && p.SacrificerPoison == 0 {
		fail("sets Fires on a row that declares nothing one firing does (#6595)")
	}
}

// checkResolutionMana is the guard for Purpose.ResolutionMana (#4980):
// the mana an activated row of its controller's own adds on one
// numbered resolution of it in a turn (Soulbright Seeker's third). It is
// refused off such a row, on a resolution before the first, and on mana
// that is not one or more fixed symbols ({W}{U}{B}{R}{G}{C}): a generic
// number, an X, a hybrid or a Phyrexian symbol would let the reader
// count mana the card does not add.
func checkResolutionMana(rm *game.ResolutionMana, slot PurposeSlot, fail func(string)) {
	if rm == nil {
		return
	}
	if slot != PurposeOnActivated {
		fail("sets ResolutionMana off an activated row of its controller's own — it is the mana a row adds on its nth resolution in a turn (#4980)")
	}
	if rm.Resolution < 1 {
		fail("sets ResolutionMana with a resolution before the first (#4980)")
	}
	notFixed := fmt.Sprintf("sets ResolutionMana's mana to %q, which is not one or more fixed mana symbols (#4980)", rm.Mana)
	c, err := game.ParseCost(rm.Mana)
	if err != nil || len(c.Required) == 0 || c.Generic != 0 || c.XSlots != 0 {
		fail(notFixed)
	}
	for _, r := range c.Required {
		if len(r.Options) != 1 || r.Snow || r.Phyrexian || r.HasNumericAlt {
			fail(notFixed)
		}
	}
}

// checkRiders is the guard for the riders (#4978, ADR 0126's amendment
// of 2026-11-05): scry, learn, discover, amass and the Ring tempting
// its controller. None may be negative, and none is declared on a
// triggered row, which nothing prices by them: a permanent's enters
// trigger declares its rider on the card, as Mulldrifter's draws are,
// and a modal trigger's bullet on that bullet. The one exception is a
// discover on a row that fires at its controller's end step, which the
// bot prices per firing (Chimil, the Inner Sun, #8388), or on its source's
// death, which it takes off a kill of that source (Dinosaur Egg, #8831).
func checkRiders(p game.Purpose, slot PurposeSlot, fail func(string)) {
	if p.Scry < 0 || p.Learn < 0 || p.Discover < 0 || p.Amass < 0 || p.RingTempts < 0 || p.Populate < 0 || p.Proliferate < 0 {
		fail("has a negative rider (#4978)")
	}
	if p.Surveil < 0 || (p.Surveil != 0 && slot != PurposeOnCard && slot != PurposeOnActivated) {
		fail("sets Surveil below 0 or on a triggered row — it is what a spell or an activation surveils as it resolves (#7150, #6699)")
	}
	pricedDiscover := p.Discover != 0 && (p.Fires == game.FiresYourEndStep || p.Fires == game.FiresSelfDies)
	if c := p.DiscoverCounted; c != "" && (c != game.DiscoverCountSourceToughness || slot != PurposeOnTriggered || p.Fires != game.FiresSelfDies || p.Discover != 0) {
		fail("sets DiscoverCounted off a self_dies row, to a count other than source_toughness, or beside Discover: a counted discover has no printed number (#8831)")
	}
	if slot == PurposeOnTriggered && (p.Scry != 0 || p.Learn != 0 || (p.Discover != 0 && !pricedDiscover) || p.Amass != 0 || p.RingTempts != 0 || p.Populate != 0 || p.Proliferate != 0) {
		fail("declares a rider (scry, learn, discover, amass, the Ring tempting, populate, proliferate) on a triggered row, which nothing reads — an enters trigger's rider is the card's own purpose (#4978); only a your_end_step or a self_dies row may declare a discover (#8388, #8831)")
	}
}

// onActivated reports whether a slot is an activated row.
func onActivated(slot PurposeSlot) bool {
	return slot == PurposeOnActivated || slot == PurposeOnAnyPlayerActivated
}

// answersSlot reports whether Answers may be declared in a slot: an
// activated row (ADR 0142 §2), and since #2877 the card, a spell's mode
// and an alternative cost, which a cast reads (ADR 0142's amendment of
// 2026-10-30; internal/legal's castAnswersOf).
func answersSlot(slot PurposeSlot) bool {
	switch slot {
	case PurposeOnCard, PurposeOnSpellMode, PurposeOnAltCost:
		return true
	}
	return onActivated(slot)
}

// checkSaves is checkPurpose's half for a declared Saves (#2939 gap 3):
// on an activated row that declares survive or protect, naming one of
// the sweep classes.
func checkSaves(p game.Purpose, slot PurposeSlot, fail func(string)) {
	s := p.Saves
	if s == nil {
		return
	}
	if !onActivated(slot) {
		fail("sets Saves off an activated row — it is what a survive or protect row covers")
	}
	if !p.Answers.HasAny(game.AnswerSurvive | game.AnswerProtect) {
		fail("sets Saves on a row that declares neither survive nor protect")
	}
	if !slices.Contains(game.SweepMatches, s.Matches) {
		fail(fmt.Sprintf("sets Saves to the unknown class %q", s.Matches))
	}
}

// checkSurvivesSourceOnly is checkPurpose's half for SurvivesSourceOnly
// (#8243): an activated survive or protect row that names no class of its
// own.
func checkSurvivesSourceOnly(p game.Purpose, slot PurposeSlot, fail func(string)) {
	if !p.SurvivesSourceOnly {
		return
	}
	if !onActivated(slot) {
		fail("sets SurvivesSourceOnly off an activated row — it narrows a row's save to its source (#8243)")
	}
	if !p.Answers.HasAny(game.AnswerSurvive | game.AnswerProtect) {
		fail("sets SurvivesSourceOnly without AnswerSurvive or AnswerProtect — it narrows the save it sits beside (#8243)")
	}
	if p.Saves != nil {
		fail("sets SurvivesSourceOnly beside Saves — a row covers its source alone or a class, not both (#8243)")
	}
}

// checkPump is checkPurpose's half for a declared Pump (ADR 0130's
// amendment of 2026-10-07): it gives something, and each keyword is one
// lowercase word, as the wire's `abilities` spells it.
func checkPump(pm *game.Pump, fail func(string)) {
	if pm == nil {
		return
	}
	if pm.Power == 0 && pm.Toughness == 0 && len(pm.Keywords) == 0 && !pm.CantBeBlocked && !pm.CantBlock && len(pm.OneOf) == 0 {
		fail("is a pump that gives nothing — set Power, Toughness, Keywords, CantBeBlocked, CantBlock or OneOf")
	}
	if len(pm.OneOf) == 1 {
		fail("sets a pump's OneOf to one keyword — with nothing to choose from it is Keywords (#7554)")
	}
	for _, k := range slices.Concat(pm.Keywords, pm.OneOf) {
		if k == "" || k != strings.ToLower(k) || strings.ContainsAny(k, "\t—") {
			fail(fmt.Sprintf("names a pump keyword %q that is not lowercase", k))
		}
	}
}

// checkTeamPump is checkPurpose's half for a declared TeamPump (#4320):
// on an activated row of the controller's own or on the card (#6594: a
// spell's effect, Overrun, or a permanent's enters effect, Craterhoof
// Behemoth), or on a triggered row that fires as its source attacks
// (#6608: Goreclaw) or as its controller attacks (#8217: Salvation
// Colossus), a pump that gives something (checkPump) and takes
// nothing away. A row that shrinks the team is not the benefit the bot prices
// it as.
func checkTeamPump(p game.Purpose, slot PurposeSlot, fail func(string)) {
	pm := p.TeamPump
	if pm == nil {
		return
	}
	// #6608: an attack trigger's pump ("whenever Goreclaw attacks, each
	// creature you control with power 4 or greater gets +1/+1") rides on
	// its triggered row, which says it fires on the attack.
	// #8217: so does a "whenever you attack" pump (Salvation Colossus).
	attackRow := slot == PurposeOnTriggered && (p.Fires == game.FiresSelfAttacks || p.Fires == game.FiresYouAttack)
	if slot != PurposeOnActivated && slot != PurposeOnCard && slot != PurposeOnSpellMode && !attackRow {
		fail("sets TeamPump off an activated row of its controller's own, the card or a spell's mode — it is what a row, a spell or an enters effect gives the creatures its controller controls, and an any-player row pumps another player's (#4320, #6594, #6610)")
	}
	if pm.Power < 0 || pm.Toughness < 0 {
		fail("sets a TeamPump that takes power or toughness away — it is a benefit (#4320)")
	}
	if len(pm.OneOf) > 0 {
		fail("sets OneOf on a TeamPump — no reader prices a team's keyword of choice (#7554)")
	}
	checkPump(pm, fail)
}

// checkDiscardPayoff is checkPurpose's half for a declared
// DiscardPayoff: it names the cards it pays on one way (Any, or a
// non-empty list of lowercase types), and it pays something.
func checkDiscardPayoff(d *game.DiscardPayoff, fail func(string)) {
	if d == nil {
		return
	}
	switch {
	case d.Any && len(d.Types) > 0:
		fail("pays on discards both as Any and by Types — pick one")
	case !d.Any && len(d.Types) == 0:
		fail("pays on no discarded card — set Any, or name the Types")
	}
	for _, t := range d.Types {
		if t == "" || t != strings.ToLower(t) || strings.ContainsAny(t, " \t—") {
			fail(fmt.Sprintf("names a discard payoff type %q that is not one lowercase word", t))
		}
	}
	if d.Tokens < 0 || d.Counters < 0 || d.DamageEachOpponent < 0 || d.Draws < 0 {
		fail("has a negative amount")
	}
	if d.Tokens == 0 && d.Counters == 0 && d.DamageEachOpponent == 0 && d.Draws == 0 {
		fail("is a discard payoff that pays nothing — set Tokens, Counters, DamageEachOpponent or Draws")
	}
}

// checkSacrificePayoff is checkPurpose's half for a declared
// SacrificePayoff (#6984): on a triggered or activated row only (#7081),
// no negative amount,
// an anthem subtype with its counters and only then, and it pays
// something.
func checkSacrificePayoff(s *game.SacrificePayoff, slot PurposeSlot, fail func(string)) {
	if s == nil {
		return
	}
	if slot != PurposeOnTriggered && slot != PurposeOnActivated {
		fail("sets SacrificePayoff off a triggered or activated row — it is what a resolving ability's optional sacrifice buys (#6984, #7081)")
	}
	if s.Tokens < 0 || s.Populate < 0 || s.Draws < 0 || s.SubtypeAnthemCounters < 0 || s.Damage < 0 || s.Counters < 0 || s.TokenPower < 0 || s.TokenToughness < 0 {
		fail("has a negative amount")
	}
	// #9900: a token body describes the tokens it makes, so it needs them
	// and a toughness.
	if (s.TokenPower != 0 || s.TokenToughness != 0 || s.TokenKeywords != "") && (s.Tokens == 0 || s.TokenToughness == 0) {
		fail("declares a token body with no tokens or no toughness (#9900)")
	}
	if k := s.TokenKeywords; k != strings.ToLower(k) || strings.ContainsAny(k, " \t") {
		fail(fmt.Sprintf("names token keywords %q that are not lowercase and comma separated (#9900)", k))
	}
	if (s.SubtypeAnthemCounters != 0) != (s.AnthemSubtype != "") {
		fail("sets SubtypeAnthemCounters without AnthemSubtype, or the other way round (#6984)")
	}
	if t := s.AnthemSubtype; t != strings.ToLower(t) || strings.ContainsAny(t, " \t—") {
		fail(fmt.Sprintf("names an anthem subtype %q that is not one lowercase word", t))
	}
	if s.Damage != 0 && s.DamageAtPower {
		fail("sets both Damage and DamageAtPower (#7668)")
	}
	switch s.DamageTo {
	case "":
	case game.SacrificeDamageToCreature, game.SacrificeDamageToOpponentOrPlaneswalker:
		if s.Damage == 0 && !s.DamageAtPower {
			fail("sets DamageTo with no damage (#7668)")
		}
	default:
		fail("deals sacrifice damage to an unknown class " + strconv.Quote(string(s.DamageTo)) + " (#7668)")
	}
	if s.Of != "" && !s.Of.Known() {
		fail("gives up an unknown class " + strconv.Quote(string(s.Of)) + " (#8698)")
	}
	pays := *s
	pays.Each = false
	if pays == (game.SacrificePayoff{Of: s.Of}) {
		fail("is a sacrifice payoff that pays nothing (#6984)")
	}
}

// checkLandfallPayoff is checkPurpose's half for a declared
// LandfallPayoff (#3072): no negative amount, and it pays something.
func checkLandfallPayoff(l *game.LandfallPayoff, fail func(string)) {
	if l == nil {
		return
	}
	if l.Draws < 0 || l.LifeGain < 0 || l.Tokens < 0 || l.Mana < 0 || l.Counters < 0 || l.Energy < 0 || l.DamageEachOpponent < 0 || l.Mills < 0 || l.MillsOthers < 0 || l.Cost < 0 || l.TargetCounters < 0 || l.QuestCounters < 0 || l.Proliferate < 0 {
		fail("has a negative landfall amount")
	}
	// #8005: a threshold says when the quest counters pay, so one goes
	// with the other.
	if (l.QuestCounters > 0) != (l.QuestThreshold > 0) {
		fail("sets QuestCounters without a QuestThreshold, or a QuestThreshold without QuestCounters (#8005)")
	}
	// #7684: the token's body, which describes the tokens it declares.
	if l.TokenPower < 0 || l.TokenToughness < 0 || (l.TokenToughness > 0 && l.Tokens <= 0) ||
		(l.TokenToughness == 0 && (l.TokenPower != 0 || l.TokenKeywords != "")) {
		fail("declares a landfall token's body without Tokens or a TokenToughness, or with a negative one (#7684)")
	}
	if l.TokenKeywords != strings.ToLower(l.TokenKeywords) || strings.Contains(l.TokenKeywords, " ") {
		fail("sets TokenKeywords not as lowercase comma-separated keywords (#7684)")
	}
	// #7135, #7317: a cost and a subtype say when it pays, not what.
	pays := *l
	pays.Cost, pays.LandSubtype, pays.CreatureSubtype, pays.QuestThreshold = 0, "", "", 0
	if pays == (game.LandfallPayoff{}) {
		fail("is a landfall payoff that pays nothing — leave it nil, or set what each land pays")
	}
}

// checkCastPayoff is checkPurpose's half for a declared CastPayoff
// (#6610): it names a known kind of spell, a mana value that is not
// negative, and pays something.
func checkCastPayoff(c *game.CastPayoff, fail func(string)) {
	if c == nil {
		return
	}
	switch c.Spells {
	case "", game.CastPayoffNoncreature, game.CastPayoffInstantOrSorcery:
	default:
		fail("is a cast payoff on an unknown kind of spell " + strconv.Quote(c.Spells) + " (#6610)")
	}
	if c.MinManaValue < 0 || c.DamageEachOpponent < 0 || c.LoseLifeEachOpponent < 0 || c.Copies < 0 {
		fail("has a negative amount")
	}
	if c.Copies > 0 && c.CopiesEarlierCasts {
		fail("copies the spell both a set number of times and once per earlier cast — pick one (#9665)")
	}
	if c.DamageEachOpponent == 0 && c.LoseLifeEachOpponent == 0 && !c.FreeCast && !c.GraveyardCopy && c.Copies == 0 && !c.CopiesEarlierCasts {
		fail("is a cast payoff that pays nothing — leave it nil, or set what each cast pays")
	}
}

// checkLifeGainPayoff is checkPurpose's half for a declared
// LifeGainPayoff (#4979): checkLandfallPayoff's rules, and no LifeGain,
// which would be the row paying for its own payout.
func checkLifeGainPayoff(g *game.LifeGainPayoff, fail func(string)) {
	if g == nil {
		return
	}
	l := game.LandfallPayoff(*g)
	checkLandfallPayoff(&l, fail)
	if l.LandSubtype != "" {
		fail("is a lifegain payoff with a land subtype — LandSubtype is a landfall row's (#7135)")
	}
	if l.CreatureSubtype != "" {
		fail("is a lifegain payoff with a creature subtype — CreatureSubtype is a creature-enter row's (#7317)")
	}
	if g.LifeGain != 0 {
		fail("is a lifegain payoff that gains life — it would trigger itself; leave LifeGain out (#4979)")
	}
}

// checkTargetPunish is checkPurpose's half for a declared TargetPunish
// (#9045): on a triggered row only, one kind of amount, and known words.
func checkTargetPunish(t *game.TargetPunish, slot PurposeSlot, fail func(string)) {
	if t == nil {
		return
	}
	if slot != PurposeOnTriggered {
		fail("sets TargetPunish off a triggered row — it is a \"becomes the target\" trigger (#9045)")
	}
	kinds := 0
	for _, set := range []bool{t.Damage != 0, t.DamageSourcePower, t.LifeLoss != 0} {
		if set {
			kinds++
		}
	}
	if kinds != 1 || t.Damage < 0 || t.LifeLoss < 0 {
		fail("is a TargetPunish that takes nothing, a negative amount or more than one kind — set one of Damage, DamageSourcePower and LifeLoss (#9045)")
	}
	switch t.Hits {
	case game.PunishTargeter, game.PunishEachOpponent, game.PunishAnyTarget, game.PunishController:
	default:
		fail("is a TargetPunish with no known Hits (#9045)")
	}
	switch t.Watches {
	case "", game.PunishWatchesDragons, game.PunishWatchesYours:
	default:
		fail("is a TargetPunish with an unknown Watches (#9045)")
	}
}

// checkPickedRemoval is checkPurpose's half for a declared
// PickedRemoval (#6921): on the card only, a known class, a way that
// takes no amount, and who picks.
func checkPickedRemoval(r game.PickedRemoval, slot PurposeSlot, fail func(string)) {
	if r.IsZero() {
		return
	}
	if slot != PurposeOnCard {
		fail("sets PickedRemoval off the card — it is what a spell removes as it resolves (#6921)")
	}
	if !slices.Contains(game.SweepMatches, r.Matches) {
		fail(fmt.Sprintf("picks from an unknown class %q", r.Matches))
	}
	if !slices.Contains(game.SweepHows, r.How) || r.How == game.SweepDamage || r.How == game.SweepMinus {
		fail(fmt.Sprintf("removes its pick in a way %q that is not destroy, exile, bounce or sacrifice", r.How))
	}
	if !slices.Contains(game.PickedBys, r.By) {
		fail(fmt.Sprintf("names an unknown picker %q", r.By))
	}
}

// checkSweep is checkPurpose's half for a declared Sweep.
func checkSweep(s game.Sweep, fail func(string)) {
	if s.IsZero() {
		return
	}
	if !slices.Contains(game.SweepMatches, s.Matches) {
		fail(fmt.Sprintf("sweeps an unknown class %q", s.Matches))
	}
	if !slices.Contains(game.SweepHows, s.How) {
		fail(fmt.Sprintf("sweeps in an unknown way %q", s.How))
	}
	sized := s.How == game.SweepDamage || s.How == game.SweepMinus
	counted := s.AmountCounted != ""
	switch {
	case sized && s.Amount == 0 && !s.AmountIsX && !counted:
		fail(fmt.Sprintf("sweeps by %s with no amount — set Amount, AmountIsX for an X, or AmountCounted for a count", s.How))
	case sized && s.Amount != 0 && s.AmountIsX:
		fail("sets both Amount and AmountIsX")
	case !sized && (s.Amount != 0 || s.AmountIsX || counted):
		fail(fmt.Sprintf("gives an amount to a %s sweep, which has none", s.How))
	}
	// #6703: a counted amount is not an X, and names a count the reader
	// knows; only the subtype count names a subtype.
	if counted && s.AmountIsX {
		fail("sets both AmountIsX and AmountCounted — a counted sweep announces no X (#6703)")
	}
	if counted && !slices.Contains(game.SweepCounts, s.AmountCounted) {
		fail(fmt.Sprintf("counts an unknown amount %q (#6703)", s.AmountCounted))
	}
	if (s.AmountCounted == game.SweepCountSubtypeYouControl) != (s.CountSubtype != "") {
		fail("sets CountSubtype without AmountCounted subtype_you_control, or that count without a subtype (#6703)")
	}
	if strings.Contains(s.CountSubtype+s.SparesSubtype, ", ") {
		fail("separates the subtypes of CountSubtype or SparesSubtype with a comma and a space, want a comma alone (#7974)")
	}
	// judged37: a keep-one-of-each sweep is a sacrifice of everything
	// but the kept set, declared as its upper bound.
	if s.KeepsOneOfEachType && (s.How != game.SweepSacrifice || s.Matches != game.SweepAllPermanents || !s.Partial) {
		fail("sets KeepsOneOfEachType without How sacrifice, Matches all_permanents and Partial — the kept set is the condition Partial names")
	}
	checkSweepReturn(s, fail)
}

// checkSweepReturn is checkSweep's half for what the sweep gives back
// (#7682): printed amounts, a token with a size or the counters that give
// it one, and Oversimplify's counters only on its own shape.
func checkSweepReturn(s game.Sweep, fail func(string)) {
	r := s.Returns
	if r.IsZero() {
		return
	}
	if r.CreatureTokens < 0 || r.TokenPower < 0 || r.TokenToughness < 0 || r.Draws < 0 || r.Lands < 0 {
		fail("has a negative sweep return (#7682)")
	}
	if r.CreatureTokens == 0 && r.Draws == 0 && r.Lands == 0 {
		fail("sets a sweep return with nothing in it (#7682)")
	}
	if r.TotalPowerCounters {
		if !r.PerPlayer || r.CreatureTokens != 1 || r.TokenPower != 0 || r.TokenToughness != 0 {
			fail("sets TotalPowerCounters without PerPlayer and one 0/0 token (#7682)")
		}
	} else if (r.CreatureTokens > 0) != (r.TokenToughness > 0) || (r.TokenPower > 0 && r.CreatureTokens == 0) {
		fail("returns creature tokens from a sweep without a printed toughness, or a token size with no tokens (#7682)")
	}
	if k := r.TokenKeywords; k != "" && (r.CreatureTokens == 0 || k != strings.ToLower(k) || strings.Contains(k, " ")) {
		fail("sets TokenKeywords without a token, or not as lowercase comma-separated keywords (#7682)")
	}
}

// checkModePurposes checks every bullet of a mode clause. A bullet is
// a mode slot whatever owns it: a spell (purposeOnSpellMode), an
// activated or a triggered ability (purposeOnMode).
func checkModePurposes(name, where string, slot PurposeSlot, m *game.ModeSpec) {
	if m == nil {
		return
	}
	for i, o := range m.Options {
		mw := fmt.Sprintf("%s mode %d", where, i)
		CheckPurpose(name, mw, slot, o.Purpose)
		checkTargetPurposes(name, mw, o.Purpose, o.Targets, true)
	}
}

// checkSpecPurposes is Register's purpose guard over a whole Spec.
func CheckSpecPurposes(spec Spec) {
	name := spec.Name
	CheckPurpose(name, "card", PurposeOnCard, spec.Purpose)
	if n := spec.Purpose.ExtraLandDrops; n != 0 && spec.AdditionalLandPlays != 0 && n != spec.AdditionalLandPlays {
		panic(fmt.Sprintf("effects.Register: %q declares ExtraLandDrops %d but AdditionalLandPlays %d: the purpose says what the static does (#2678)",
			name, n, spec.AdditionalLandPlays))
	}
	if spec.Purpose.InstantSorceryExtraTriggers != 0 && len(spec.TriggerDoublers) == 0 {
		panic(fmt.Sprintf("effects.Register: %q declares InstantSorceryExtraTriggers but has no TriggerDoubler: the purpose says what the static does (#6610)", name))
	}
	if spec.Purpose.WizardExtraTriggers != 0 && len(spec.TriggerDoublers) == 0 {
		panic(fmt.Sprintf("effects.Register: %q declares WizardExtraTriggers but has no TriggerDoubler: the purpose says what the static does (#10226)", name))
	}
	if spec.Purpose.DeathExtraTriggers != 0 && len(spec.TriggerDoublers) == 0 {
		panic(fmt.Sprintf("effects.Register: %q declares DeathExtraTriggers but has no TriggerDoubler: the purpose says what the static does (#6610)", name))
	}
	if spec.Purpose.LandfallExtraTriggers != 0 && len(spec.TriggerDoublers) == 0 {
		panic(fmt.Sprintf("effects.Register: %q declares LandfallExtraTriggers but has no TriggerDoubler: the purpose says what the static does (#3146)", name))
	}
	if spec.Purpose.UntapsTappedEntries != "" && len(spec.Replacements) == 0 {
		panic(fmt.Sprintf("effects.Register: %q declares UntapsTappedEntries but has no Replacement: the purpose says what the replacement does (#7631)", name))
	}
	if spec.Purpose.ExtraPlusOneCounters != 0 && len(spec.Replacements) == 0 {
		panic(fmt.Sprintf("effects.Register: %q declares ExtraPlusOneCounters but has no Replacement: the purpose says what the replacement does (#7736)", name))
	}
	if spec.Purpose.DoublesPlusOneCounters && len(spec.Replacements) == 0 {
		panic(fmt.Sprintf("effects.Register: %q declares DoublesPlusOneCounters but has no Replacement: the purpose says what the replacement does (#6595)", name))
	}
	if spec.Purpose.OpponentsCreaturesShrink != 0 && len(spec.Static) == 0 {
		panic(fmt.Sprintf("effects.Register: %q declares OpponentsCreaturesShrink but has no Static: the purpose says what the static does (#7150)", name))
	}
	if spec.Purpose.DoublesTokens && len(spec.Replacements) == 0 {
		panic(fmt.Sprintf("effects.Register: %q declares DoublesTokens but has no Replacement: the purpose says what the replacement does (#7654)", name))
	}
	if spec.Purpose.DoublesDamageToChosen && len(spec.Replacements) == 0 {
		panic(fmt.Sprintf("effects.Register: %q declares DoublesDamageToChosen but has no Replacement: the purpose says what the replacement does (#8217)", name))
	}
	if spec.Purpose.EntersTriggerXCounters && !hasEntersTrigger(spec) {
		panic(fmt.Sprintf("effects.Register: %q declares EntersTriggerXCounters but has no enters trigger: the purpose says what that trigger does (#8455)", name))
	}
	for i := range spec.Triggered {
		// #10208: twice the cast's X is what an enters row mills.
		if t := &spec.Triggered[i]; t.Purpose.SelfMillsCounted == game.MillCountTwiceCastX && !slices.Contains(t.Watches, game.EventETB) {
			panic(fmt.Sprintf("effects.Register: %q declares SelfMillsCounted twice_cast_x on a row that doesn't watch its entry (#10208)", name))
		}
	}
	if spec.Purpose.CreatureEntryCounters != 0 && len(spec.Static) == 0 && len(spec.Replacements) == 0 {
		panic(fmt.Sprintf("effects.Register: %q declares CreatureEntryCounters but has no Static or Replacement: the purpose says what the static does (#6595, #6655)", name))
	}
	if spec.Purpose.EmptyWhen == game.EmptyWithoutTargets {
		// #8414: a spell that does nothing with no target has target
		// clauses, and every one of them may pick none.
		if spec.Targets.ClauseCount() == 0 {
			panic(fmt.Sprintf("effects.Register: %q declares EmptyWhen \"without_targets\" but has no target clause (#8414)", name))
		}
		for i := 0; i < spec.Targets.ClauseCount(); i++ {
			if spec.Targets.Clause(i).Min != 0 {
				panic(fmt.Sprintf("effects.Register: %q declares EmptyWhen \"without_targets\" but its clause %d must pick a target: only an \"up to\" clause can pick none (#8414)", name, i))
			}
		}
	}
	checkExileLendsBorrow(spec)
	checkTargetPurposes(name, "card", spec.Purpose, spec.Targets, true)
	CheckConditionalPurposes(spec)
	checkModePurposes(name, "spell", PurposeOnSpellMode, spec.Modes)
	CheckSpellAnswers(spec)
	for _, a := range spec.AlternativeCosts {
		where := fmt.Sprintf("alternative cost %q", a.Key)
		CheckPurpose(name, where, PurposeOnAltCost, a.Purpose)
		// The statement a cast for this cost announces: its own clause
		// list when it replaces the card's, none when it clears it
		// (overload), else the card's.
		stmt := spec.Targets
		switch {
		case a.Targets != nil:
			stmt = a.Targets
		case a.ClearsTargets:
			stmt = nil
		}
		checkTargetPurposes(name, where, a.Purpose, stmt, true)
	}
	instantLoyalty := OwnLoyaltyAtInstant(spec.ActivationTimings)
	for i, a := range spec.Activated {
		checkActivatedPurpose(name, fmt.Sprintf("ability %d", i), a, instantLoyalty)
	}
	for i, t := range spec.Triggered {
		checkTriggeredPurpose(name, fmt.Sprintf("triggered ability %d", i), t)
	}
	checkManaAbilitiesAnswers(name, "card", spec.ManaAbilities)
}

// checkConditionalPurposes is the guard for Purpose.Kicked and
// Purpose.FaceUp (ADR 0126's amendment of 2026-10-15, #3762). Each is
// read only when its condition holds, so it must be one a reader can
// recognise:
//
//   - Kicked on a card with exactly one optional cost, which is a
//     (single) kicker. With two kickers ("Kicker {R} and/or {W}") the
//     view cannot say which was paid, and a multikicker's amounts are
//     counted at resolution; both keep their old, unconditional silence.
//   - FaceUp on a card with a face-down cast offer (morph, megamorph,
//     disguise), the only way the special action exists to price.
//
// The inner purpose says something, and is a plain one: no further
// Kicked or FaceUp, no Targets (the clauses it would index belong to
// the statement the cast announces), and nothing that is the card
// slot's own static (Aura, ExtraLandDrops, LandfallExtraTriggers) or
// the view's own stamp (FlashCleanupSacrifice).
func CheckConditionalPurposes(spec Spec) {
	name := spec.Name
	inner := func(which string, p *game.Purpose) {
		if p == nil {
			return
		}
		where := "card " + which
		fail := func(why string) {
			panic(fmt.Sprintf("effects.Register: %q %s declares a Purpose that %s (#3762)", name, where, why))
		}
		switch {
		case p.IsZero():
			fail("says nothing — leave it nil")
		case p.Kicked != nil || p.FaceUp != nil:
			fail("nests Kicked or FaceUp")
		case p.Targets != nil:
			fail("declares Targets — a conditional purpose has no clause list of its own")
		case p.Aura != "" || p.ExtraLandDrops != 0 || p.LandfallExtraTriggers != 0 || p.InstantSorceryExtraTriggers != 0 || p.WizardExtraTriggers != 0 || p.DeathExtraTriggers != 0 || p.UntapsTappedEntries != "" || p.FlashCleanupSacrifice:
			fail("declares Aura, ExtraLandDrops, LandfallExtraTriggers, UntapsTappedEntries or FlashCleanupSacrifice, which are the card's own")
		case p.DamagesUntargetedPlayer:
			// #7313: nothing reads it here, like the answers below.
			fail("declares DamagesUntargetedPlayer — declare it on the card")
		case p.HitsUntargetedPermanents:
			// #8243: nor this.
			fail("declares HitsUntargetedPermanents — declare it on the card")
		case p.Answers != 0:
			// #2877: what a spell answers is declared on the card, as the
			// union of everything it can do (ADR 0142 sweep ruling 4), so
			// a kicked cast is read like any other. A turn face up is a
			// special action, which nothing asks.
			fail("declares Answers — declare what the card answers on the card, the union of its kicked and unkicked effect (ADR 0142's amendment of 2026-10-30)")
		}
		slot := PurposeOnCard
		if which == "face up" {
			slot = PurposeOnFaceUp
		}
		CheckPurpose(name, where, slot, *p)
	}
	for _, e := range spec.Purpose.Targets.List() {
		if e.DamageKicked != 0 && (len(spec.OptionalCosts) != 1 || spec.OptionalCosts[0].Key != game.KickerKey) {
			panic(fmt.Sprintf("effects.Register: %q declares DamageKicked but not exactly one kicker optional cost — "+
				"with two kickers the view cannot say which was paid (#7780)", spec.Name))
		}
	}
	for _, e := range spec.Purpose.Targets.List() {
		if rt := e.ReturnTerms; rt != nil && rt.KickedGainsLife && (len(spec.OptionalCosts) != 1 || spec.OptionalCosts[0].Key != game.KickerKey) {
			panic(fmt.Sprintf("effects.Register: %q declares ReturnTerms.KickedGainsLife but not exactly one kicker optional cost (#8543)", spec.Name))
		}
	}
	if spec.Purpose.KickedEach {
		// #7823: what each kick of a multikicker does.
		if spec.Purpose.Kicked == nil || len(spec.OptionalCosts) != 1 || spec.OptionalCosts[0].Key != game.MultikickerKey {
			panic(fmt.Sprintf("effects.Register: %q declares Purpose.KickedEach without Purpose.Kicked on a card whose one optional cost is a multikicker (#7823)", spec.Name))
		}
	}
	if spec.Purpose.Kicked != nil {
		key := game.KickerKey
		if spec.Purpose.KickedEach {
			key = game.MultikickerKey
		}
		if len(spec.OptionalCosts) != 1 || spec.OptionalCosts[0].Key != key {
			panic(fmt.Sprintf("effects.Register: %q declares Purpose.Kicked but not exactly one kicker optional cost — "+
				"with two kickers the view cannot say which was paid (#3762); a multikicker's needs KickedEach (#7823)", spec.Name))
		}
		kicked := *spec.Purpose.Kicked
		if r := kicked.GraveyardReturn; r != nil {
			// #7823: Marshal's Anthem's "return up to X target creature
			// cards from your graveyard, where X is the number of times it
			// was kicked" is what its enters trigger does for each kick,
			// the same return a Class level declares (#7080).
			if !spec.Purpose.KickedEach || r.ToHand || r.Cards != 1 || r.Kind != game.ReturnsCreature {
				panic(fmt.Sprintf("effects.Register: %q declares a kicked GraveyardReturn that is not one creature card to the battlefield for each kick of a multikicker (#7823)", spec.Name))
			}
			kicked.GraveyardReturn = nil
		}
		if !kicked.IsZero() || kicked == *spec.Purpose.Kicked {
			inner("kicked", &kicked)
		}
	}
	if spec.Purpose.FaceUp != nil {
		offered := false
		for _, a := range spec.AlternativeCosts {
			offered = offered || a.FaceDown != nil
		}
		if !offered {
			panic(fmt.Sprintf("effects.Register: %q declares Purpose.FaceUp but has no face-down cast offer (Morph, Megamorph, Disguise) (#3762)", spec.Name))
		}
		inner("face up", spec.Purpose.FaceUp)
	}
}

// checkActivatedPurpose checks one activated row's purpose and its
// modes'. Shared with the ability-grant guard, because a granted row
// is declared exactly as a card's own is. instantLoyalty is
// checkActivatedAnswers'.
func checkActivatedPurpose(name, where string, a ActivatedAbility, instantLoyalty bool) {
	slot := PurposeOnActivated
	if a.AnyPlayer {
		slot = PurposeOnAnyPlayerActivated
	}
	CheckPurpose(name, where, slot, a.Purpose)
	CheckActivatedAnswers(name, where, ActivatedShapeOf(a), instantLoyalty)
	if r := a.Purpose.SelfReturn; r != nil && r.Mana != a.Cost.Mana {
		panic(fmt.Sprintf("effects: %s: %s declares a SelfReturn for %q, but the row costs %q (#7242)", name, where, r.Mana, a.Cost.Mana))
	}
	checkTargetPurposes(name, where, a.Purpose, a.Targets, true)
	checkModePurposes(name, where, PurposeOnMode, a.Modes)
	// #6665: "mana value X or less" needs an X its cost announces.
	if a.Purpose.Sweep.Matches == game.SweepColoredManaValueXOrLess && !a.Cost.LoyaltyX && a.Cost.XSlots() == 0 {
		panic(fmt.Sprintf("effects.Register: %q %s declares a sweep of mana value X or less but its cost announces no X (#6665)", name, where))
	}
}

// checkTriggeredPurpose checks one triggered row's purpose and its
// modes'. Shared with the ability-grant guard. A row whose clause list
// is built at trigger time (TargetsFrom) has no statement to check a
// target entry against, so it may not declare one.
func checkTriggeredPurpose(name, where string, t game.TriggeredAbility) {
	CheckPurpose(name, where, PurposeOnTriggered, t.Purpose)
	if t.Purpose.CountersManaValue != "" && !t.CountersEventSpell {
		panic(fmt.Sprintf("effects.Register: %q %s declares CountersManaValue on a row that doesn't counter the spell it triggers on (#9047)", name, where))
	}
	if t.Purpose.DeclineEmptiesLibrary && t.Keyword != game.KeywordCumulativeUpkeep {
		panic(fmt.Sprintf("effects.Register: %q %s declares DeclineEmptiesLibrary on a row that isn't a cumulative upkeep (#9312)", name, where))
	}
	if t.Purpose.TargetPunish != nil && !slices.Contains(t.Watches, game.EventBecomesTarget) {
		panic(fmt.Sprintf("effects.Register: %q %s declares TargetPunish on a row that doesn't watch EventBecomesTarget (#9045)", name, where))
	}
	checkTargetPurposes(name, where, t.Purpose, t.Targets, t.Targets != nil || t.TargetsFrom == nil)
	checkModePurposes(name, where, PurposeOnMode, t.Modes)
}

// checkReturnTerms refuses a TargetPurpose.ReturnTerms (#8543) that
// nothing can read: one that says nothing or a negative amount, one
// without Reanimates or beside another return's own flag, a Cards that is
// not the clause's exact count, SacrificesCreature or an OffMainBlight on
// a statement with a second clause (whose effect would hang on it too), a
// KickedGainsLife off the card or without the loss it replaces, and a
// SpentColor that is not one colour letter on the card (#8937).
func checkReturnTerms(e game.TargetPurpose, clause *game.TargetSpec, clauses int, losesLife bool, where string, fail func(string)) {
	rt := e.ReturnTerms
	if rt == nil {
		return
	}
	switch {
	case *rt == game.ReturnTerms{}:
		fail(fmt.Sprintf("sets ReturnTerms that say nothing on slot %d — leave them nil (#8543)", e.Slot))
	case !e.Reanimates || e.ReanimatesForTurn || e.LesserPower:
		fail(fmt.Sprintf("sets ReturnTerms on slot %d without a plain Reanimates (#8543)", e.Slot))
	case rt.Cards < 0 || rt.OffMainBlight < 0 || rt.MaxManaValue < 0:
		fail(fmt.Sprintf("has a negative ReturnTerms amount on slot %d (#8543)", e.Slot))
	case rt.Cards != 0 && (rt.Cards == 1 || clause.Min != rt.Cards || clause.Max != rt.Cards):
		fail(fmt.Sprintf("sets ReturnTerms.Cards %d on slot %d, whose clause %q does not name exactly that many (#8543)", rt.Cards, e.Slot, clause.Label))
	case rt.Cards == 0 && clause.Min > 1:
		fail(fmt.Sprintf("leaves ReturnTerms.Cards out on slot %d, whose clause %q names at least %d (#8543)", e.Slot, clause.Label, clause.Min))
	case (rt.SacrificesCreature || rt.OffMainBlight != 0) && clauses != 1:
		fail(fmt.Sprintf("sets a ReturnTerms condition on slot %d of a statement with another clause (#8543)", e.Slot))
	case rt.KickedGainsLife && (where != "card" || !losesLife):
		fail(fmt.Sprintf("sets ReturnTerms.KickedGainsLife on slot %d off the card or without LosesLifeTargetManaValue (#8543)", e.Slot))
	case rt.SpentColor != "" && (where != "card" || len(rt.SpentColor) != 1 || !strings.Contains("WUBRG", rt.SpentColor)):
		fail(fmt.Sprintf("sets ReturnTerms.SpentColor %q on slot %d: want one colour letter on the card's own statement (#8937)", rt.SpentColor, e.Slot))
	}
}

// checkTargetPurposes is the guard for Purpose.Targets (ADR 0126's
// amendment of 2026-10-08): each entry names a target clause of the
// statement it is declared on, once, and says something that clause's
// pick can be given. `stmt` is that statement's clause list; `known`
// is false when the list is only built at run time.
//
// It refuses:
//
//   - an empty list (declare nil instead);
//   - a slot that is not a clause of the statement, or one named twice;
//   - an entry that says nothing, or has a negative amount;
//   - a player amount (draws, discards, tokens, life gained or lost)
//     on a clause that cannot target a player;
//   - damage on a clause that can target neither a player nor a
//     permanent;
//   - a return to the target's controller (#2679) on a clause that
//     cannot target a permanent or a spell (#7977), a negative one, creature tokens with
//     no printed toughness or a size with no tokens, or more untapped
//     lands than lands. The clause's card predicate is a closure, so "target
//     artifact" is a permanent clause to this check; the card's text
//     is the rest of the review;
//   - a change until end of turn (#4302) that is neither benefit nor
//     harm, on a clause that cannot target a permanent, or whose Pump
//     points the other way (checkUntilEndOfTurn); a pump of the
//     announced X (#4976) on a harm, or beside a printed amount on the
//     same side (checkPumpX);
//   - an exile from a graveyard (#4559) on a clause that cannot target
//     a graveyard card, beside a reanimation, or an ExileGrows that is
//     not "permanent" or "creature" or has no Exiles beside it;
//   - an ExileLends (#7588) with no Exiles beside it, or one that names no
//     such cards or permanents.
func checkTargetPurposes(name, where string, p game.Purpose, stmt *game.TargetSpec, known bool) {
	if p.ExilesTargetGraveyard && known && (stmt.ClauseCount() == 0 || !stmt.Clause(0).Players) {
		panic(fmt.Sprintf("effects.Register: %q %s declares ExilesTargetGraveyard but its first target clause cannot target a player (#6767)", name, where))
	}
	if p.Targets == nil {
		return
	}
	fail := func(why string) {
		panic(fmt.Sprintf("effects.Register: %q %s declares a target purpose that %s (ADR 0126, amendment of 2026-10-08)", name, where, why))
	}
	entries := p.Targets.List()
	if len(entries) == 0 {
		fail("is an empty list — leave Targets nil")
	}
	if !known {
		// #7071: a clause that says only that its graveyard card goes to
		// hand is read off the pick the prompt offers, and a slot the built
		// statement lacks is never asked about (Nantuko Slicer's kicker).
		if !slices.ContainsFunc(entries, func(e game.TargetPurpose) bool {
			// #6699: and one that is cast (Diluvian Primordial). #7627: and
			// one that is only tapped, as classifyTapTriggers already
			// declares on such rows by their label (Aetherstorm Roc's, whose
			// label names its payment instead).
			return e != game.TargetPurpose{Slot: e.Slot, ToHand: true} && e != game.TargetPurpose{Slot: e.Slot, CastsFree: true} &&
				// #9417: and one held until end of turn (Hideous Taskmaster).
				e != ThreatensTarget(e.Slot) &&
				(e.Taps == "" || e != game.TargetPurpose{Slot: e.Slot, Taps: e.Taps})
		}) {
			return
		}
		fail("is declared on a row whose target clauses are built when it triggers (TargetsFrom), so no slot can be checked")
	}
	seen := map[int]bool{}
	for _, e := range entries {
		if e.Slot < 0 || e.Slot >= stmt.ClauseCount() {
			fail(fmt.Sprintf("names slot %d, which is not one of the statement's %d target clause(s)", e.Slot, stmt.ClauseCount()))
		}
		if seen[e.Slot] {
			fail(fmt.Sprintf("names slot %d twice", e.Slot))
		}
		seen[e.Slot] = true
		if e.Draws < 0 || e.Discards < 0 || e.ExtraTurns < 0 || e.Tokens < 0 || e.LifeGain < 0 || e.LifeLoss < 0 || e.Damage < 0 || e.DamagePerTapped < 0 {
			fail(fmt.Sprintf("has a negative amount on slot %d", e.Slot))
		}
		if e.IsZero() {
			fail(fmt.Sprintf("says nothing about slot %d", e.Slot))
		}
		clause := stmt.Clause(e.Slot)
		if e.HasPlayerAmount() && !clause.Players {
			fail(fmt.Sprintf("gives a player amount to slot %d, whose clause %q cannot target a player", e.Slot, clause.Label))
		}
		if sub := e.LifeLossPerControlled; sub != "" {
			if e.LifeLoss != 0 {
				fail(fmt.Sprintf("sets both LifeLoss and LifeLossPerControlled on slot %d (#7584)", e.Slot))
			}
			if sub != strings.ToLower(sub) || strings.ContainsAny(sub, " \t—") {
				fail(fmt.Sprintf("names a LifeLossPerControlled subtype on slot %d that is not one lowercase word (#7584)", e.Slot))
			}
		}
		if sub := e.CountersPerControlled; sub != "" {
			if e.Lasting != game.TargetBenefit {
				fail(fmt.Sprintf("sets CountersPerControlled on slot %d without a Lasting benefit (#8447)", e.Slot))
			}
			if sub != strings.ToLower(sub) || strings.ContainsAny(sub, " \t—") {
				fail(fmt.Sprintf("names a CountersPerControlled type on slot %d that is not one lowercase word (#8447)", e.Slot))
			}
		}
		if e.DamageIsEventAmount && (e.Damage != 0 || e.DamageIsX || e.DamagePerTapped != 0 || e.DamageIsCastMV || e.DamageIsEnteredPower) {
			fail(fmt.Sprintf("sets DamageIsEventAmount beside another damage on slot %d (#9418)", e.Slot))
		}
		if e.DamageIsX && e.Damage != 0 {
			fail(fmt.Sprintf("sets both Damage and DamageIsX on slot %d", e.Slot))
		}
		if e.DrawsIsX && e.Draws != 0 {
			fail(fmt.Sprintf("sets both Draws and DrawsIsX on slot %d (#7959)", e.Slot))
		}
		if e.LifeGainPerX < 0 || e.LifeGainPerCreature < 0 {
			fail(fmt.Sprintf("sets a LifeGainPerX or LifeGainPerCreature below zero on slot %d (#9157)", e.Slot))
		}
		if e.LifeGain != 0 && (e.LifeGainPerX != 0 || e.LifeGainPerCreature != 0) || e.LifeGainPerX != 0 && e.LifeGainPerCreature != 0 {
			fail(fmt.Sprintf("sets more than one of LifeGain, LifeGainPerX and LifeGainPerCreature on slot %d (#9157)", e.Slot))
		}
		if e.DamageDividedEvenly && !e.DamageIsX {
			fail(fmt.Sprintf("sets DamageDividedEvenly without DamageIsX on slot %d (#7960)", e.Slot))
		}
		if e.DamageKicked != 0 && where != "card" {
			fail(fmt.Sprintf("sets DamageKicked on slot %d outside the card's own purpose: only a cast pays a kicker (#7780)", e.Slot))
		}
		if e.DamageKicked != 0 && (e.DamageKicked <= e.Damage || e.Damage <= 0) {
			fail(fmt.Sprintf("sets DamageKicked %d on slot %d without a smaller Damage beside it (#7780)", e.DamageKicked, e.Slot))
		}
		if e.DamagePerTapped != 0 && (e.Damage != 0 || e.DamageIsX) {
			fail(fmt.Sprintf("sets DamagePerTapped beside Damage or DamageIsX on slot %d", e.Slot))
		}
		if (e.Damage != 0 || e.DamageIsX || e.DamagePerTapped != 0 || e.DamageIsEventAmount) && !clause.Players && !slices.Contains(clause.Zones, game.ZoneBattlefield) {
			fail(fmt.Sprintf("deals damage to slot %d, whose clause %q can target neither a player nor a permanent", e.Slot, clause.Label))
		}
		if e.Reanimates && !slices.Contains(clause.Zones, game.ZoneGraveyard) {
			fail(fmt.Sprintf("reanimates slot %d, whose clause %q cannot target a card in a graveyard", e.Slot, clause.Label))
		}
		if e.LesserPower && !e.Reanimates {
			fail(fmt.Sprintf("sets LesserPower on slot %d without Reanimates (#7331)", e.Slot))
		}
		if e.Exiles && !slices.Contains(clause.Zones, game.ZoneGraveyard) {
			fail(fmt.Sprintf("exiles slot %d from a graveyard, whose clause %q cannot target a card in a graveyard (#4559)", e.Slot, clause.Label))
		}
		if e.ToHand && !slices.Contains(clause.Zones, game.ZoneGraveyard) {
			fail(fmt.Sprintf("puts slot %d into a hand from a graveyard, whose clause %q cannot target a card in a graveyard (#7071)", e.Slot, clause.Label))
		}
		if e.MovesGraveyardCard() && !slices.Contains(clause.Zones, game.ZoneGraveyard) {
			fail(fmt.Sprintf("returns or casts slot %d from a graveyard, whose clause %q cannot target a card in a graveyard (#6699)", e.Slot, clause.Label))
		}
		if e.ReanimatesForTurn && !e.Reanimates {
			fail(fmt.Sprintf("reanimates slot %d for the turn without reanimating it (#7901)", e.Slot))
		}
		checkReturnTerms(e, clause, stmt.ClauseCount(), p.LosesLifeTargetManaValue, where, fail)
		if e.Exiles && e.Reanimates {
			fail(fmt.Sprintf("both exiles and reanimates slot %d (#4559)", e.Slot))
		}
		switch e.ExileGrows {
		case "":
		case game.ExileGrowsPermanent, game.ExileGrowsCreature:
			if !e.Exiles {
				fail(fmt.Sprintf("sets ExileGrows on slot %d without Exiles (#4559)", e.Slot))
			}
		default:
			fail(fmt.Sprintf("sets ExileGrows %q on slot %d, which is neither %q nor %q (#4559)", e.ExileGrows, e.Slot, game.ExileGrowsPermanent, game.ExileGrowsCreature))
		}
		checkExileLends(e, fail)
		checkUntilEndOfTurn(e, clause, fail)
		checkLasting(e, clause, fail)
		checkBites(e, clause, stmt.ClauseCount(), fail)
		if e.PhasesOut && !slices.Contains(clause.Zones, game.ZoneBattlefield) {
			fail(fmt.Sprintf("phases out slot %d, whose clause %q cannot target a permanent (#6788)", e.Slot, clause.Label))
		}
		if e.PhasesOut && (e.UntilEndOfTurn != "" || e.Lasting != "" || e.Bites || e.Damage != 0 || e.DamageIsX || e.DamagePerTapped != 0 || !e.Returns.IsZero()) {
			fail(fmt.Sprintf("phases out slot %d beside another change to the same pick (#6788)", e.Slot))
		}
		if e.Flickers && !slices.Contains(clause.Zones, game.ZoneBattlefield) {
			fail(fmt.Sprintf("flickers slot %d, whose clause %q cannot target a permanent (#7086)", e.Slot, clause.Label))
		}
		if e.Flickers && (e.HasPlayerAmount() || e.UntilEndOfTurn != "" || e.Lasting != "" || e.Bites || e.PhasesOut || e.Damage != 0 || e.DamageIsX || e.DamagePerTapped != 0 || !e.Returns.IsZero()) {
			fail(fmt.Sprintf("flickers slot %d beside another change to the same pick (#7086)", e.Slot))
		}
		if e.MakesTokenCopy && !slices.Contains(clause.Zones, game.ZoneBattlefield) {
			fail(fmt.Sprintf("makes a token copy of slot %d, whose clause %q cannot target a permanent (#7575)", e.Slot, clause.Label))
		}
		if e.MakesTokenCopy && e != (game.TargetPurpose{Slot: e.Slot, MakesTokenCopy: true}) {
			fail(fmt.Sprintf("makes a token copy of slot %d beside another change to the same pick (#7575)", e.Slot))
		}
		if e.Taps != "" && e.Taps != game.TapEffectTap && e.Taps != game.TapEffectTapOrUntap {
			fail(fmt.Sprintf("taps slot %d with an unknown effect %q (#7627)", e.Slot, e.Taps))
		}
		if e.Taps != "" && !slices.Contains(clause.Zones, game.ZoneBattlefield) {
			fail(fmt.Sprintf("taps slot %d, whose clause %q cannot target a permanent (#7627)", e.Slot, clause.Label))
		}
		if e.Taps != "" && e != (game.TargetPurpose{Slot: e.Slot, Taps: e.Taps}) {
			fail(fmt.Sprintf("taps slot %d beside another change to the same pick (#7627)", e.Slot))
		}
		if e.Sacrifices != "" && !clause.Players {
			fail(fmt.Sprintf("takes a sacrifice from slot %d, whose clause %q cannot target a player (#7629)", e.Slot, clause.Label))
		}
		if e.FlickersLater && !slices.Contains(clause.Zones, game.ZoneBattlefield) {
			fail(fmt.Sprintf("flickers later slot %d, whose clause %q cannot target a permanent (#7877)", e.Slot, clause.Label))
		}
		if e.FlickersLater && (e.HasPlayerAmount() || e.UntilEndOfTurn != "" || e.Lasting != "" || e.Bites || e.PhasesOut || e.Flickers || e.Damage != 0 || e.DamageIsX || e.DamagePerTapped != 0 || !e.Returns.IsZero()) {
			fail(fmt.Sprintf("flickers later slot %d beside another change to the same pick (#7877)", e.Slot))
		}
		if e.Copies && !clause.Abilities && !slices.Contains(clause.Zones, game.ZoneStack) {
			fail(fmt.Sprintf("copies slot %d, whose clause %q cannot target a spell or an ability on the stack (#6758)", e.Slot, clause.Label))
		}
		if e.Copies && (e.HasPlayerAmount() || e.Damage != 0 || e.DamageIsX || e.UntilEndOfTurn != "" || e.Lasting != "" || e.Bites || e.PhasesOut || !e.Returns.IsZero()) {
			fail(fmt.Sprintf("copies slot %d beside another change to the same pick (#6758)", e.Slot))
		}
		if e.Animates && (!slices.Contains(clause.Zones, game.ZoneBattlefield) || e.UntilEndOfTurn != game.TargetBenefit ||
			e.Pump == nil || e.Pump.Power <= 0 || e.Pump.Toughness <= 0 || e.PumpPowerIsX || e.PumpToughnessIsX) {
			fail(fmt.Sprintf("animates slot %d without a permanent clause, a benefit until end of turn and a pump that sizes the creature (#6665)", e.Slot))
		}
		if e.Redirects && !clause.Abilities && !slices.Contains(clause.Zones, game.ZoneStack) {
			fail(fmt.Sprintf("redirects slot %d, whose clause %q cannot target a spell or an ability on the stack (#6764)", e.Slot, clause.Label))
		}
		if e.Redirects && (e.HasPlayerAmount() || e.Damage != 0 || e.DamageIsX || e.UntilEndOfTurn != "" || e.Lasting != "" || e.Bites || e.PhasesOut || e.Copies || !e.Returns.IsZero()) {
			fail(fmt.Sprintf("redirects slot %d beside another change to the same pick (#6764)", e.Slot))
		}
		if e.Counters && !clause.Abilities && !slices.Contains(clause.Zones, game.ZoneStack) {
			fail(fmt.Sprintf("counters slot %d, whose clause %q cannot target a spell or an ability on the stack (#7787)", e.Slot, clause.Label))
		}
		if e.Counters && (e.Copies || e.Redirects || e.Exiles || e.HasPlayerAmount()) {
			fail(fmt.Sprintf("counters slot %d beside another change to the same pick (#7787)", e.Slot))
		}
		if r := e.Returns; !r.IsZero() {
			// #7977: a counter's clause picks a spell, and pays its
			// controller (Swan Song's Bird, Arcane Denial's cards).
			if !slices.Contains(clause.Zones, game.ZoneBattlefield) && !slices.Contains(clause.Zones, game.ZoneStack) {
				fail(fmt.Sprintf("returns something to the controller of slot %d, whose clause %q cannot target a permanent or a spell", e.Slot, clause.Label))
			}
			if r.CreatureTokens < 0 || r.TokenPower < 0 || r.TokenToughness < 0 || r.Lands < 0 || r.LandsUntapped < 0 || r.Draws < 0 || r.Treasures < 0 {
				fail(fmt.Sprintf("has a negative return on slot %d", e.Slot))
			}
			if (r.CreatureTokens == 0) != (r.TokenPower == 0 && r.TokenToughness == 0) || (r.CreatureTokens > 0 && r.TokenToughness == 0) {
				fail(fmt.Sprintf("returns creature tokens on slot %d without a printed toughness, or a token size with no tokens", e.Slot))
			}
			if r.LandsUntapped > r.Lands {
				fail(fmt.Sprintf("returns more untapped lands than lands on slot %d", e.Slot))
			}
		}
	}
}

// checkExileLends is checkTargetPurposes' half for an exile whose pick
// lends its activated abilities (#7588).
func checkExileLends(e game.TargetPurpose, fail func(string)) {
	l := e.ExileLends
	if l == nil {
		return
	}
	if !e.Exiles {
		fail(fmt.Sprintf("sets ExileLends on slot %d without Exiles (#7588)", e.Slot))
	}
	switch l.Cards {
	case "", "creature", "land":
	default:
		fail(fmt.Sprintf("lends from %q cards on slot %d, which is not \"creature\", \"land\" or \"\" (#7588)", l.Cards, e.Slot))
	}
	switch l.To {
	case game.ExileLendsToSource, game.ExileLendsToFoods, game.ExileLendsToCreatures, game.ExileLendsToCountered:
	default:
		fail(fmt.Sprintf("lends to %q on slot %d, which no reader knows (#7588)", l.To, e.Slot))
	}
	if l.New < 0 || (l.New > 0 && l.To == game.ExileLendsToSource) {
		fail(fmt.Sprintf("lends to %d new permanents on slot %d (#7588)", l.New, e.Slot))
	}
}

// checkExileLendsBorrow refuses an ExileLends on a card with no borrowing
// Static: the purpose says what the borrow does (#7588).
func checkExileLendsBorrow(spec Spec) {
	if slices.ContainsFunc(spec.Static, func(s game.StaticAbility) bool { return s.Borrows != nil }) {
		return
	}
	lends := func(p game.Purpose) bool {
		return slices.ContainsFunc(p.Targets.List(), func(t game.TargetPurpose) bool { return t.ExileLends != nil })
	}
	if lends(spec.Purpose) ||
		slices.ContainsFunc(spec.Activated, func(a ActivatedAbility) bool { return lends(a.Purpose) }) ||
		slices.ContainsFunc(spec.Triggered, func(t game.TriggeredAbility) bool { return lends(t.Purpose) }) {
		panic(fmt.Sprintf("effects.Register: %q declares ExileLends but has no Static that borrows: the purpose says what the borrow does (#7588)", spec.Name))
	}
}

// checkUntilEndOfTurn is checkTargetPurposes' half for a change that
// ends with the turn (#4302): a direction of benefit or harm, on a
// clause that can pick a permanent; a Pump only beside one, that says
// something, adds nothing negative to a benefit and no toughness, no
// keyword and no power without a toughness loss to a harm (a harm's
// keywords are lost, which a Pump cannot say).
func checkUntilEndOfTurn(e game.TargetPurpose, clause *game.TargetClause, fail func(string)) {
	checkPumpX(e, fail)
	switch e.UntilEndOfTurn {
	case "":
		// #8250: a lasting benefit's counters (checkLasting).
		if e.Pump != nil && e.Lasting == "" {
			fail(fmt.Sprintf("sets a Pump on slot %d without UntilEndOfTurn or Lasting — say whether it helps or hurts (#4302, #8250)", e.Slot))
		}
		return
	case game.TargetBenefit, game.TargetHarm:
	default:
		fail(fmt.Sprintf("sets UntilEndOfTurn %q on slot %d, which is neither benefit nor harm (#4302)", e.UntilEndOfTurn, e.Slot))
	}
	if !slices.Contains(clause.Zones, game.ZoneBattlefield) {
		fail(fmt.Sprintf("changes slot %d until end of turn, whose clause %q cannot target a permanent (#4302)", e.Slot, clause.Label))
	}
	pm := e.Pump
	if pm == nil {
		return
	}
	checkPump(pm, fail)
	if e.UntilEndOfTurn == game.TargetBenefit && (pm.Power < 0 || pm.Toughness < 0) {
		fail(fmt.Sprintf("declares a benefit on slot %d that takes power or toughness — that is a harm (#4302)", e.Slot))
	}
	// #7086: a harm may add power when it also takes toughness, which is
	// its point (Eldrazi Confluence's "+3/-3").
	if e.UntilEndOfTurn == game.TargetHarm && ((pm.Power > 0 && pm.Toughness >= 0) || pm.Toughness > 0 || len(pm.Keywords) > 0 || len(pm.OneOf) > 0 || pm.CantBeBlocked) {
		fail(fmt.Sprintf("declares a harm on slot %d that adds power, toughness, a keyword or unblockability (#4302)", e.Slot))
	}
	if e.UntilEndOfTurn == game.TargetBenefit && pm.CantBlock {
		fail(fmt.Sprintf("declares a benefit on slot %d that says it can't block — that is a harm (#4977)", e.Slot))
	}
}

// checkLasting is checkTargetPurposes' half for a lasting change
// (#6757): a direction of benefit or harm, on a clause that can pick a
// permanent, and not beside a removal of the same target (damage, an
// exile, a gift back to its controller).
func checkLasting(e game.TargetPurpose, clause *game.TargetClause, fail func(string)) {
	switch e.Lasting {
	case "":
		return
	case game.TargetBenefit, game.TargetHarm:
	default:
		fail(fmt.Sprintf("sets Lasting %q on slot %d, which is neither benefit nor harm (#6757)", e.Lasting, e.Slot))
	}
	if !slices.Contains(clause.Zones, game.ZoneBattlefield) {
		fail(fmt.Sprintf("changes slot %d lastingly, whose clause %q cannot target a permanent (#6757)", e.Slot, clause.Label))
	}
	if e.Damage != 0 || e.DamageIsX || e.DamagePerTapped != 0 || e.Exiles || !e.Returns.IsZero() {
		fail(fmt.Sprintf("declares a lasting change on slot %d beside a removal of it (#6757)", e.Slot))
	}
	// #8250: the counters a lasting benefit puts on its pick; #8557: the
	// -1/-1 counters a lasting harm does. Beside UntilEndOfTurn the Pump
	// is that change's.
	if pm := e.Pump; pm != nil && e.UntilEndOfTurn == "" {
		checkPump(pm, fail)
		if e.Lasting == game.TargetHarm {
			if pm.Power > 0 || pm.Toughness >= 0 || pm.Power != pm.Toughness || len(pm.Keywords) > 0 || pm.CantBeBlocked || pm.CantBlock || len(pm.OneOf) > 0 {
				fail(fmt.Sprintf("declares a lasting harm's Pump on slot %d that is not the -1/-1 counters it puts there (#8557)", e.Slot))
			}
		} else if pm.Power < 0 || pm.Toughness < 0 || pm.CantBeBlocked || pm.CantBlock || len(pm.OneOf) > 0 {
			fail(fmt.Sprintf("declares a lasting Pump on slot %d that is not the +1/+1 and keyword counters it puts there (#8250)", e.Slot))
		}
	}
}

// checkBites is checkTargetPurposes' half for a biter (#6700): a clause
// that picks a permanent, in a statement with another clause for the
// damage to go to, and no other amount of its own on the slot.
func checkBites(e game.TargetPurpose, clause *game.TargetClause, clauses int, fail func(string)) {
	if !e.Bites {
		if e.BiterCounters != 0 {
			fail(fmt.Sprintf("declares BiterCounters without Bites on slot %d (#8308)", e.Slot))
		}
		return
	}
	if e.BiterCounters < 0 {
		fail(fmt.Sprintf("declares negative BiterCounters on slot %d (#8308)", e.Slot))
	}
	if !slices.Contains(clause.Zones, game.ZoneBattlefield) {
		fail(fmt.Sprintf("bites with slot %d, whose clause %q cannot target a permanent (#6700)", e.Slot, clause.Label))
	}
	if clauses < 2 {
		fail(fmt.Sprintf("bites with slot %d, but the statement has no other clause to take the damage (#6700)", e.Slot))
	}
	plain := e
	plain.Bites = false
	plain.BiterCounters = 0
	plain.Slot = 0
	if !plain.IsZero() {
		fail(fmt.Sprintf("declares Bites beside another amount on slot %d (#6700)", e.Slot))
	}
}

// checkPumpX is checkUntilEndOfTurn's half for a pump of the announced X
// (#4976): only on a benefit, and with no printed amount on the side the
// X fills, as DamageIsX is refused beside Damage.
func checkPumpX(e game.TargetPurpose, fail func(string)) {
	if !e.PumpPowerIsX && !e.PumpToughnessIsX && !e.PumpToughnessIsMinusX {
		return
	}
	// #10157: a toughness of minus X, beside no other X on that side.
	if e.PumpToughnessIsMinusX && (e.PumpToughnessIsX || e.Pump != nil && e.Pump.Toughness != 0) {
		fail(fmt.Sprintf("declares a toughness of minus X on slot %d beside another toughness (#10157)", e.Slot))
	}
	if e.UntilEndOfTurn != game.TargetBenefit {
		fail(fmt.Sprintf("declares a pump of X on slot %d that is not a benefit until end of turn (#4976)", e.Slot))
	}
	if pm := e.Pump; pm != nil && ((e.PumpPowerIsX && pm.Power != 0) || (e.PumpToughnessIsX && pm.Toughness != 0)) {
		fail(fmt.Sprintf("sets both a printed amount and X on the same side of slot %d's pump (#4976)", e.Slot))
	}
}

// PumpXUntilEOT is BenefitUntilEOT for "+X/+X until end of turn", where
// X is the spell's or ability's announced X (#4976): Tyvar's Stand's
// "target creature you control gets +X/+X and gains hexproof and
// indestructible until end of turn" is PumpXUntilEOT(0, "hexproof",
// "indestructible"). The bot reads the X the move names.
func PumpXUntilEOT(slot int, keywords ...string) game.TargetPurpose {
	e := BenefitUntilEOT(slot, 0, 0, keywords...)
	e.PumpPowerIsX, e.PumpToughnessIsX = true, true
	return e
}

// PowerXUntilEOT is PumpXUntilEOT for "+X/+0" (#4976): Hatred's "target
// creature gets +X/+0 until end of turn" is PowerXUntilEOT(0), and Kessig
// Wolf Run's "+X/+0 and gains trample" PowerXUntilEOT(0, "trample").
func PowerXUntilEOT(slot int, keywords ...string) game.TargetPurpose {
	e := BenefitUntilEOT(slot, 0, 0, keywords...)
	e.PumpPowerIsX = true
	return e
}

// PowerXMinusXUntilEOT is PowerXUntilEOT for "+X/-X" (#10157):
// Chatterfang, Squirrel General's "target creature gets +X/-X until end
// of turn" is PowerXMinusXUntilEOT(0). It stays a benefit, as its +X side
// is; the bot reads a pick the -X kills as a harm.
func PowerXMinusXUntilEOT(slot int) game.TargetPurpose {
	e := PowerXUntilEOT(slot)
	e.PumpToughnessIsMinusX = true
	return e
}

// BenefitUntilEOT is the target entry for a clause that helps its pick
// until end of turn (#4302): Heliod, Sun-Crowned's "another target
// creature gains lifelink until end of turn" is
// ForTargets(BenefitUntilEOT(0, 0, 0, "lifelink")), and "target creature
// gets +2/+2 until end of turn" BenefitUntilEOT(0, 2, 2). With no amount
// and no keyword (+X/+X where X is counted at resolution, "can't be
// blocked this turn") it declares only the direction; an announced X is
// PumpXUntilEOT or PowerXUntilEOT (#4976).
func BenefitUntilEOT(slot, power, toughness int, keywords ...string) game.TargetPurpose {
	e := game.TargetPurpose{Slot: slot, UntilEndOfTurn: game.TargetBenefit}
	if power != 0 || toughness != 0 || len(keywords) > 0 {
		e.Pump = &game.Pump{Power: power, Toughness: toughness, Keywords: keywords}
	}
	return e
}

// LastingBenefit is the target entry for a clause that puts counters on
// its pick to stay (#8250): the power and toughness its +1/+1 counters add
// and the keywords its keyword counters give (CR 122.1b). Gift of the
// Viper's "+1/+1 counter, a reach counter, and a deathtouch counter" is
// ForTargets(LastingBenefit(0, 1, 1, "reach", "deathtouch")).
func LastingBenefit(slot, power, toughness int, keywords ...string) game.TargetPurpose {
	e := game.TargetPurpose{Slot: slot, Lasting: game.TargetBenefit}
	if power != 0 || toughness != 0 || len(keywords) > 0 {
		e.Pump = &game.Pump{Power: power, Toughness: toughness, Keywords: keywords}
	}
	return e
}

// OneOfUntilEOT is BenefitUntilEOT for a clause whose pick gains its
// controller's choice of one of the keywords (#7554): Golem Artisan's
// "target artifact creature gains your choice of flying, trample, or haste
// until end of turn" is OneOfUntilEOT(0, "flying", "trample", "haste").
func OneOfUntilEOT(slot int, keywords ...string) game.TargetPurpose {
	return game.TargetPurpose{Slot: slot, UntilEndOfTurn: game.TargetBenefit, Pump: &game.Pump{OneOf: keywords}}
}

// GrantsOneOf is purpose p for an ability that gives its own source its
// controller's choice of one of the keywords until end of turn, and
// power/toughness beside it (#7554): Shifting Ceratops', Argivian
// Avenger's -1/-1.
func GrantsOneOf(p game.Purpose, power, toughness int, keywords ...string) game.Purpose {
	p.Pump = &game.Pump{Power: power, Toughness: toughness, OneOf: keywords}
	return p
}

// CantBeBlockedUntilEOT is BenefitUntilEOT for a clause that also makes
// its pick unblockable this turn (#4312): Rogue's Passage's "target
// creature can't be blocked this turn" is CantBeBlockedUntilEOT(0, 0, 0),
// and Taigam's Strike's "+2/+0 until end of turn and can't be blocked this
// turn" CantBeBlockedUntilEOT(0, 2, 0).
func CantBeBlockedUntilEOT(slot, power, toughness int, keywords ...string) game.TargetPurpose {
	e := BenefitUntilEOT(slot, power, toughness, keywords...)
	if e.Pump == nil {
		e.Pump = &game.Pump{}
	}
	e.Pump.CantBeBlocked = true
	return e
}

// LastingShrink is the target entry for a clause that puts n -1/-1
// counters on its pick (#8557): a lasting harm whose Pump is -n/-n, so a
// reader can tell the creature the counters kill (toughness n or less,
// CR 704.5f) from the one they only shrink. Yawgmoth, Thran Physician's
// "put a -1/-1 counter on up to one target creature" is
// ForTargets(LastingShrink(0, 1)).
func LastingShrink(slot, n int) game.TargetPurpose {
	return game.TargetPurpose{Slot: slot, Lasting: game.TargetHarm, Pump: &game.Pump{Power: -n, Toughness: -n}}
}

// HarmUntilEOT is the target entry for a clause that hurts its pick until
// end of turn (#4302), with the printed change as signed amounts: "target
// creature gets -2/-1 until end of turn" is HarmUntilEOT(0, -2, -1). With
// no amount (-X/-X) it declares only the direction. "Can't block this
// turn" is CantBlockUntilEOT (#4977).
func HarmUntilEOT(slot, power, toughness int) game.TargetPurpose {
	e := game.TargetPurpose{Slot: slot, UntilEndOfTurn: game.TargetHarm}
	if power != 0 || toughness != 0 {
		e.Pump = &game.Pump{Power: power, Toughness: toughness}
	}
	return e
}

// CantBlockUntilEOT is HarmUntilEOT for a clause that also says its pick
// can't block this turn (#4977): Daring Discovery's "up to three target
// creatures can't block this turn" is CantBlockUntilEOT(0, 0, 0), and
// "target creature gets -2/-0 and can't block this turn"
// CantBlockUntilEOT(0, -2, 0). With Config.PriceCantBlock on the bot
// prices it by the attack it opens before the defender's blocks, not as
// removal.
func CantBlockUntilEOT(slot, power, toughness int) game.TargetPurpose {
	e := HarmUntilEOT(slot, power, toughness)
	if e.Pump == nil {
		e.Pump = &game.Pump{}
	}
	e.Pump.CantBlock = true
	return e
}

// FlickersTarget is the target entry for a clause that exiles its pick
// and returns it to the battlefield (#7086): Eldrazi Confluence's "Exile
// target nonland permanent, then return it to the battlefield tapped
// under its owner's control" is ForTargets(FlickersTarget(0)). The bot
// prices the pick as removal only on a token (CR 111.7).
func FlickersTarget(slot int) game.TargetPurpose {
	return game.TargetPurpose{Slot: slot, Flickers: true}
}

// TokenCopyTarget is the target entry for a clause that creates a token
// that's a plain copy of its pick (#7575): Stolen Identity's "Create a
// token that's a copy of target artifact or creature" is
// ForTargets(TokenCopyTarget(0)), and so is a copy whose exception only
// adds haste, an end-step sacrifice or exile, or the artifact type
// (Electroduplicate, #8072), or gives the copy one more ability
// (Aggressive Biomancy). The bot prices the pick by what the legend
// rule leaves when it already has that legend.
func TokenCopyTarget(slot int) game.TargetPurpose {
	return game.TargetPurpose{Slot: slot, MakesTokenCopy: true}
}

// TapsTarget is the target entry for a clause that only taps its pick
// (#7627): Gustcloak Cavalier's "you may tap target creature" is
// ForTargets(TapsTarget(0)). The bot prices the pick by the block or the
// attack the tap stops.
func TapsTarget(slot int) game.TargetPurpose {
	return game.TargetPurpose{Slot: slot, Taps: game.TapEffectTap}
}

// TapsCreature is the purpose of an activated row whose whole effect is to
// tap the creature it targets (#8258): "{T}: Tap target creature." Smart
// auto-pass stops for it only while the tap can keep the target out of a
// combat (game.Purpose.TapsCreature). A row that stuns, holds its target
// tapped, or can tap an artifact or a land does not declare it.
func TapsCreature() game.Purpose { return game.Purpose{TapsCreature: true} }

// TapsOrUntapsTarget is TapsTarget for "you may tap or untap target
// permanent" (Merrow Reejerey, #7627).
func TapsOrUntapsTarget(slot int) game.TargetPurpose {
	return game.TargetPurpose{Slot: slot, Taps: game.TapEffectTapOrUntap}
}

// FlickersLaterTarget is the target entry for a clause that exiles its
// pick and returns it at a later step (#7877): The Eternal Wanderer's +1,
// "Return that card to the battlefield under its owner's control at the
// beginning of that player's next end step", is
// ForTargets(FlickersLaterTarget(0)). The bot prices the pick by the
// turns it is gone, and a token, which never comes back (CR 111.7), as
// removal.
func FlickersLaterTarget(slot int) game.TargetPurpose {
	return game.TargetPurpose{Slot: slot, FlickersLater: true}
}

// PhasesOutTarget is the target entry for a clause that phases its pick
// out (CR 702.26, #6788): Teferi, Master of Time's "−3: Target creature
// you don't control phases out." is ForTargets(PhasesOutTarget(0)). The
// bot prices the pick by the turns it is gone, not as removal.
func PhasesOutTarget(slot int) game.TargetPurpose {
	return game.TargetPurpose{Slot: slot, PhasesOut: true}
}

// CopiesTarget is the target entry for a clause that copies its pick on
// the stack for the row's controller (CR 707.10, #6758): Stella Lee's
// "Copy target instant or sorcery spell you control" is
// ForTargets(CopiesTarget(0)). The bot prices the pick by what the copy
// does, not as a counter of the bot's own spell.
func CopiesTarget(slot int) game.TargetPurpose {
	return game.TargetPurpose{Slot: slot, Copies: true}
}

// CountersTarget is the target entry for a clause that counters its pick
// on the stack and does nothing else to it (CR 701.6a, #7787):
// Counterspell's "counter target spell". Smart auto-pass reads it: a
// counter whose every pick can't be countered answers nothing. Not for a
// clause that returns, exiles, copies or redirects its pick.
func CountersTarget(slot int) game.TargetPurpose {
	return game.TargetPurpose{Slot: slot, Counters: true}
}

// RedirectsTarget is the target entry for a clause that changes the
// targets of its pick on the stack (CR 115.7, #6764): Deflecting Swat's
// "you may choose new targets for target spell or ability". The bot
// prices the pick by what moving its targets is worth, not as a counter
// of it.
func RedirectsTarget(slot int) game.TargetPurpose {
	return game.TargetPurpose{Slot: slot, Redirects: true}
}

// GoadsTarget is the target entry for a clause whose whole effect on its
// pick is to goad it, suspect it, or both (CR 701.15, 701.60; #9789):
// Nelly Borca's "suspect target creature, then goad all suspected
// creatures". The pick is not removal.
func GoadsTarget(slot int) game.TargetPurpose {
	return game.TargetPurpose{Slot: slot, Goads: true}
}

// ForTargets is a Purpose that declares only what happens to the
// statement's targets (ADR 0126's amendment of 2026-10-08), one entry
// per target clause:
//
//	Purpose: ForTargets(game.TargetPurpose{Slot: 0, Draws: 2, LifeLoss: 2}),
func ForTargets(entries ...game.TargetPurpose) game.Purpose {
	return game.Purpose{Targets: game.ForTargets(entries...)}
}

// RemovalReturning is the target entry for a removal whose target's
// controller is given something back (#2679): Rapid Hybridization is
// ForTargets(RemovalReturning(0, game.TargetReturn{CreatureTokens: 1,
// TokenPower: 3, TokenToughness: 3})).
func RemovalReturning(slot int, r game.TargetReturn) game.TargetPurpose {
	return game.TargetPurpose{Slot: slot, Returns: r}
}

// DamageToTarget is the target entry for "deals n damage to" the pick
// of clause `slot`: Lightning Bolt is ForTargets(DamageToTarget(0, 3)).
func DamageToTarget(slot, n int) game.TargetPurpose {
	return game.TargetPurpose{Slot: slot, Damage: n}
}

// DamageXToTarget is the target entry for "deals X damage to" the pick
// of clause `slot`, where X is the announced X (#1944): Chandra,
// Awakened Inferno's −X is ForTargets(DamageXToTarget(0)).
func DamageXToTarget(slot int) game.TargetPurpose {
	return game.TargetPurpose{Slot: slot, DamageIsX: true}
}

// ThatMuchDamageToTarget is the target entry for "deals that much damage
// to" the pick of clause `slot`, on a trigger whose event carries the
// amount (#9418): Boros Reckoner's "whenever this creature is dealt damage,
// it deals that much damage to any target" is
// ForTargets(ThatMuchDamageToTarget(0)). The bot reads the amount off the
// prompt for the target.
func ThatMuchDamageToTarget(slot int) game.TargetPurpose {
	return game.TargetPurpose{Slot: slot, DamageIsEventAmount: true}
}

// DamageOrKickedToTarget is the target entry for "deals n damage to" the
// pick of clause `slot`, "or kicked damage instead if this spell was
// kicked" (#7780): Burst Lightning is ForTargets(DamageOrKickedToTarget(0,
// 2, 4)). Only on a card with exactly one optional cost, a kicker.
func DamageOrKickedToTarget(slot, n, kicked int) game.TargetPurpose {
	return game.TargetPurpose{Slot: slot, Damage: n, DamageKicked: kicked}
}

// DamagePerTappedToTarget is the target entry for "deals damage to" the
// pick of clause `slot` equal to `per` times the number of creatures the
// spell's "tap any number" cost tapped (#3961): Burn at the Stake is
// ForTargets(DamagePerTappedToTarget(0, 3)). The bot reads the count the
// move names, so tapping more is worth what the damage buys.
func DamagePerTappedToTarget(slot, per int) game.TargetPurpose {
	return game.TargetPurpose{Slot: slot, DamagePerTapped: per}
}

// Reanimates is the target entry for a spell that puts the graveyard
// card picked for clause `slot` onto the battlefield under its caster's
// control (#3161): Reanimate is ForTargets(Reanimates(0)). The bot prices
// the pick by the permanent it becomes, whoever owns the graveyard.
func Reanimates(slot int) game.TargetPurpose {
	return game.TargetPurpose{Slot: slot, Reanimates: true}
}

// ReanimatesLesserPower is Reanimates for a clause whose pick must have
// less power than the row's source (#7331): Mirko, Obsessive Theorist.
func ReanimatesLesserPower(slot int) game.TargetPurpose {
	return game.TargetPurpose{Slot: slot, Reanimates: true, LesserPower: true}
}

// ReanimatesUnder is Reanimates for a return with a condition or a charge
// (#8543): Victimize is ForTargets(ReanimatesUnder(0, game.ReturnTerms{
// Cards: 2, SacrificesCreature: true, Tapped: true})).
func ReanimatesUnder(slot int, terms game.ReturnTerms) game.TargetPurpose {
	return game.TargetPurpose{Slot: slot, Reanimates: true, ReturnTerms: &terms}
}

// ReanimatesForTurn is Reanimates for a return that gains haste and is
// exiled at the beginning of the next end step (#7901): Whip of Erebos's
// activation is ForTargets(ReanimatesForTurn(0)). The bot prices the pick
// as the creature it is for one turn, as unearth is priced.
func ReanimatesForTurn(slot int) game.TargetPurpose {
	return game.TargetPurpose{Slot: slot, Reanimates: true, ReanimatesForTurn: true}
}

// ToHandTarget is the target entry for an effect that puts the graveyard
// card picked for clause `slot`, or a duplicate of it, into its
// controller's hand (#7071): Bind to Secrecy's second mode. The bot prices
// the pick by what the card is worth in its hand, whoever owns the
// graveyard, not at the flat price of an opponent's graveyard card.
func ToHandTarget(slot int) game.TargetPurpose {
	return game.TargetPurpose{Slot: slot, ToHand: true}
}

// ReturnsWithinExperienceTarget is the target entry for "return [the pick
// of clause `slot`] to the battlefield if its mana value is at most your
// experience counters, otherwise to your hand" (#6699): Meren of Clan Nel
// Toth.
func ReturnsWithinExperienceTarget(slot int) game.TargetPurpose {
	return game.TargetPurpose{Slot: slot, ReturnsWithinExperience: true}
}

// CastsFreeTarget is the target entry for "you may cast [the graveyard
// card picked for clause `slot`] without paying its mana cost" (#6699):
// Diluvian Primordial. The bot prices the pick by what the spell does.
func CastsFreeTarget(slot int) game.TargetPurpose {
	return game.TargetPurpose{Slot: slot, CastsFree: true}
}

// CastsThisTurnTarget is the target entry for "you may cast [the graveyard
// card picked for clause `slot`] this turn", paying for it (#6699): Dire
// Fleet Daredevil.
func CastsThisTurnTarget(slot int) game.TargetPurpose {
	return game.TargetPurpose{Slot: slot, CastsThisTurn: true}
}

// ThreatensTarget is the target entry for "gain control of [the pick of
// clause `slot`] until end of turn. Untap it. It gains haste until end of
// turn." (#7025): Act of Treason is ForTargets(ThreatensTarget(0)). The bot
// prices the pick by what it does for the bot this turn, not as removal.
func ThreatensTarget(slot int) game.TargetPurpose {
	return game.TargetPurpose{Slot: slot, Threatens: true}
}

// ExilesFromGraveyard is the target entry for an effect that exiles the
// graveyard card picked for clause `slot` (#4559). `grows` is the card
// type whose exile puts a +1/+1 counter on the source
// (game.ExileGrowsPermanent or game.ExileGrowsCreature), or "" when it
// puts none: Lion Sash is
// ForTargets(ExilesFromGraveyard(0, game.ExileGrowsPermanent)). The bot
// prices the pick by what the exile denies an opponent or costs the bot,
// plus the counter, rather than as a card it could use.
func ExilesFromGraveyard(slot int, grows string) game.TargetPurpose {
	return game.TargetPurpose{Slot: slot, Exiles: true, ExileGrows: grows}
}

// ExilesAndLends is ExilesFromGraveyard for a card whose Static borrows the
// activated abilities of what it exiled (#7588): Hazel's Brewmaster is
// ForTargets(ExilesAndLends(0, "", game.ExileLends{Cards: "creature",
// To: game.ExileLendsToFoods, New: 1})). The bot adds what the pick's
// activated abilities are worth on the permanents that gain them.
func ExilesAndLends(slot int, grows string, lends game.ExileLends) game.TargetPurpose {
	e := ExilesFromGraveyard(slot, grows)
	e.ExileLends = &lends
	return e
}

// ModeWithPurpose is a mode bullet with its declared purpose: the
// modal form of Spec.Purpose (ADR 0126 §6). Wrap the bullet the mode
// helpers build:
//
//	Modes: ChooseN("Choose one or more", 1, 4,
//		ModeWithPurpose(Mode("Exile all creatures."), game.Purpose{Sweep: ...}),
//		...
func ModeWithPurpose(o game.ModeOption, p game.Purpose) game.ModeOption {
	o.Purpose = p
	return o
}

// WithRiders is p with the riders r declares added (#4978): scry,
// learn, discover, amass and the Ring tempting its controller, for a
// purpose a constructor builds, and what r declares the spell answers
// (#4734: Collateral Damage declared sac_outlet here, and it was dropped).
// So is a free cast from hand (#7974). Only r's riders and Answers are
// read.
//
//	Purpose: WithRiders(ForTargets(DamageToTarget(0, 4)), game.Purpose{Scry: 1}),
func WithRiders(p, r game.Purpose) game.Purpose {
	p.Scry += r.Scry
	p.Learn += r.Learn
	p.Amass += r.Amass
	p.RingTempts += r.RingTempts
	p.Populate += r.Populate
	p.Proliferate += r.Proliferate
	p.Answers |= r.Answers
	p.FreeCastFromHandMaxMV = max(p.FreeCastFromHandMaxMV, r.FreeCastFromHandMaxMV)
	if r.Discover != 0 {
		p.Discover = r.Discover
	}
	return p
}

// CostWithPurpose is an alternative cost with what the spell does when
// cast for it (ADR 0126 §6): overload's "each" turns a removal spell
// into a sweep, so the purpose rides on the overload offer rather than
// on the card.
//
//	AlternativeCosts: []game.AlternativeCost{
//		CostWithPurpose(Overload("{6}{U}"), game.Purpose{Sweep: ...}),
//	},
func CostWithPurpose(ac game.AlternativeCost, p game.Purpose) game.AlternativeCost {
	ac.Purpose = p
	return ac
}

// TriggerWithPurpose is a triggered row with its declared purpose
// (ADR 0126 §6): DeathPayoff on "whenever a creature you control
// dies", a Sweep on a chapter that destroys all creatures. Wrap the row
// the trigger helpers build:
//
//	WheneverACreatureYouControlDies(...) becomes
//	TriggerWithPurpose(WheneverACreatureYouControlDies(...), game.Purpose{DeathPayoff: true})
//
// A discard payoff is declared the same way:
//
//	TriggerWithPurpose(On(game.EventDiscardCard, ...), game.Purpose{
//		DiscardPayoff: &game.DiscardPayoff{Any: true, Counters: 1}})
func TriggerWithPurpose(t game.TriggeredAbility, p game.Purpose) game.TriggeredAbility {
	t.Purpose = p
	return t
}

// FlickersItsTarget declares a triggered row that exiles its one target and
// returns it to the battlefield at once (#8223): Restoration Angel's,
// Soulherder's. The rest of the row's purpose stays as it is. A return at a
// later step is FlickersLaterTarget's.
func FlickersItsTarget(t game.TriggeredAbility) game.TriggeredAbility {
	t.Purpose.Targets = game.ForTargets(FlickersTarget(0))
	return t
}

// TapsItsTargets declares a triggered row whose effect does nothing to its
// targets but tap them (#7627): "Whenever this creature attacks, tap target
// creature". The rest of the row's purpose stays as it is.
func TapsItsTargets(t game.TriggeredAbility) game.TriggeredAbility {
	return triggerTaps(t, game.TapEffectTap)
}

// TapsOrUntapsItsTargets is TapsItsTargets for "tap or untap target
// permanent" (Merrow Reejerey, #7627).
func TapsOrUntapsItsTargets(t game.TriggeredAbility) game.TriggeredAbility {
	return triggerTaps(t, game.TapEffectTapOrUntap)
}

func triggerTaps(t game.TriggeredAbility, e game.TapEffect) game.TriggeredAbility {
	t.Purpose.Targets = game.ForTargets(game.TargetPurpose{Taps: e})
	return t
}

// TriggerWithSweep declares on a triggered row the sweep its effect
// does, leaving the rest of the row's purpose as it is (#8082). A plane's
// or phenomenon's sweep goes on the row that does it, not on the card's
// Spec.Purpose: a planar card is never cast, and smart auto-pass reads an
// ability's sweep from its row (StackItem.AbilityPurpose), so a sweep
// declared only on the card matched no held answer.
//
//	TriggerWithSweep(WheneverChaosEnsues("Astral Arena — 2 damage to each creature", ...),
//		game.Sweep{Matches: game.SweepCreatures, How: game.SweepDamage, Amount: 2})
func TriggerWithSweep(t game.TriggeredAbility, s game.Sweep) game.TriggeredAbility {
	t.Purpose.Sweep = s
	return t
}

// DiesReturningACreature declares on a dies trigger that it returns one
// creature card from its controller's graveyard to their hand, other than
// the dying card (#7615): Undead Butler, Dutiful Attendant. A trigger that
// asks for more than an exile of its own card first is left undeclared.
func DiesReturningACreature(t game.TriggeredAbility) game.TriggeredAbility {
	t.Purpose.Fires = game.FiresSelfDies
	t.Purpose.GraveyardReturn = &game.GraveyardReturn{Kind: game.ReturnsCreature, Cards: 1, ToHand: true}
	return t
}

// DamagingUntargetedPlayer is p with DamagesUntargetedPlayer set (#7313),
// for a purpose a constructor builds.
func DamagingUntargetedPlayer(p game.Purpose) game.Purpose {
	p.DamagesUntargetedPlayer = true
	return p
}

// TriggerDamagingUntargetedPlayer is a triggered row that also deals
// damage to a player it doesn't target (#7313), its other declarations
// kept.
func TriggerDamagingUntargetedPlayer(t game.TriggeredAbility) game.TriggeredAbility {
	t.Purpose = DamagingUntargetedPlayer(t.Purpose)
	return t
}

// HittingUntargetedPermanents is p with HitsUntargetedPermanents set
// (#8243), for a purpose a constructor builds.
func HittingUntargetedPermanents(p game.Purpose) game.Purpose {
	p.HitsUntargetedPermanents = true
	return p
}

// TriggerHittingUntargetedPermanents is a triggered row that also takes
// permanents it doesn't target (#8243), its other declarations kept.
func TriggerHittingUntargetedPermanents(t game.TriggeredAbility) game.TriggeredAbility {
	t.Purpose = HittingUntargetedPermanents(t.Purpose)
	return t
}

// DiesDamageByPower declares a "when this creature dies, it deals damage
// equal to its power to each opponent" row (#7141).
func DiesDamageByPower(t game.TriggeredAbility) game.TriggeredAbility {
	return TriggerWithPurpose(t, game.Purpose{Fires: game.FiresSelfDies, DamageEachOpponentPower: true})
}

// ReturnsSelfToHand is the purpose of a row that returns its own card from
// the graveyard to its owner's hand for that much mana and life
// (Purpose.SelfReturn, #7242).
func ReturnsSelfToHand(mana string, life int) game.Purpose {
	return game.Purpose{SelfReturn: &game.SelfReturn{To: game.ZoneHand, Mana: mana, Life: life}}
}

// ReturnsSelfToBattlefield is ReturnsSelfToHand for a row that puts the
// card onto the battlefield.
func ReturnsSelfToBattlefield(mana string) game.Purpose {
	return game.Purpose{SelfReturn: &game.SelfReturn{To: game.ZoneBattlefield, Mana: mana}}
}

// TriggerEdict declares a triggered row an untargeted edict ("each
// opponent sacrifices a creature"): it sets AnswerRemove on the row's
// Purpose, keeping what it already declares. Smart autopass reads it,
// with a declared Sweep, when an opponent's trigger is on the stack
// (ADR 0009's #3882 amendment). A sweep needs no wrapper: its
// Purpose.Sweep is read as it stands.
//
//	TriggerEdict(WhenThisEnters("Fleshbag Marauder — each player sacrifices a creature", ...))
func TriggerEdict(t game.TriggeredAbility) game.TriggeredAbility {
	t.Purpose.Answers |= game.AnswerRemove
	return t
}

// TriggerEdictOf is TriggerEdict for an edict on one player the
// triggering event names ("at the beginning of each player's upkeep, that
// player sacrifices a creature"), so that smart autopass reads it as a
// threat to that player alone (#7595).
//
//	TriggerEdictOf(game.EdictEventActor, AtEachUpkeep("Molder Slug — that player sacrifices an artifact", ...))
func TriggerEdictOf(who game.EdictPlayer, t game.TriggeredAbility) game.TriggeredAbility {
	t = TriggerEdict(t)
	t.Purpose.EdictPlayer = who
	return t
}

// TriggerUpkeepEdict is TriggerEdictOf for "at the beginning of <whose>
// upkeep, that player sacrifices a creature", with how often it fires
// declared (#7617), so a bot counts the creature its next upkeep takes.
// fires is opponent_upkeep or each_upkeep. An edict on a narrower class
// ("a non-Elf creature") is a plain TriggerEdictOf: "a creature" would
// not be true of it.
//
//	TriggerUpkeepEdict(game.FiresOpponentUpkeep, AtEachOpponentsUpkeep("Sheoldred — that player sacrifices a creature", ...))
func TriggerUpkeepEdict(fires game.TriggerFrequency, t game.TriggeredAbility) game.TriggeredAbility {
	t = TriggerEdictOf(game.EdictEventActor, t)
	t.Purpose.Fires, t.Purpose.PlayerSacrifices = fires, game.SacrificesCreature
	return t
}

// TriggerCastEdictX is TriggerEdict for "when you cast this spell, each
// player sacrifices X creatures. This creature enters with <n> +1/+1
// counters on it for each creature sacrificed this way" (#8951), with what
// it takes and what the source gains declared, so a bot prices the X it
// announces. perSacrificed is n, 0 when the source gains nothing.
//
//	TriggerCastEdictX(2, WhenYouCastThisSpell("Gluttonous Hellkite — each player sacrifices X creatures; ...", ...))
func TriggerCastEdictX(perSacrificed int, t game.TriggeredAbility) game.TriggeredAbility {
	t = TriggerEdict(t)
	t.Purpose.EachPlayerSacrificesX, t.Purpose.CountersPerSacrificed = game.SacrificesCreature, perSacrificed
	return t
}

// LandfallPaying is Landfall with what the row pays for each land
// declared (#3072): the purpose the heuristic reads when it prices a
// land the bot puts onto the battlefield. Tatyova is
//
//	LandfallPaying("Tatyova — gain 1 life and draw a card (landfall)",
//		game.LandfallPayoff{Draws: 1, LifeGain: 1}, effect)
//
// A row whose payoff is counted at resolution or depends on the board
// (Avenger of Zendikar's counters, Field of the Dead's Zombie) is a
// plain Landfall: no printed amount would be true.
func LandfallPaying(label string, pays game.LandfallPayoff, effect Effect) game.TriggeredAbility {
	return TriggerWithPurpose(Landfall(label, effect), game.Purpose{LandfallPayoff: &pays})
}

// CreatureEnterPaying is a triggered row with what it pays for each
// creature that enters under its controller's control declared (#3165):
// the purpose the heuristic reads when it prices a token maker.
// Purphoros is
//
//	CreatureEnterPaying(WheneverAnotherCreatureEntersUnderYourControl(...),
//		game.CreatureEnterPayoff{DamageEachOpponent: 2})
//
// Target entries the row already declares are kept, so Coercive Recruiter
// is a ForTargets(ThreatensTarget(0)) row wrapped with {CreatureSubtype:
// "Pirate"} (#7317).
func CreatureEnterPaying(t game.TriggeredAbility, pays game.CreatureEnterPayoff) game.TriggeredAbility {
	return TriggerWithPurpose(t, game.Purpose{CreatureEnterPayoff: &pays, Targets: t.Purpose.Targets})
}

// CastPaying is a "whenever you cast" row with what it pays for each
// spell of its kind declared (#6610): the purpose the heuristic reads
// when it looks for a kill this turn. Kessig Flamebreather is
//
//	CastPaying(WheneverYouCast(Noncreature(), ...), game.CastPayoff{
//		Spells: game.CastPayoffNoncreature, DamageEachOpponent: 1})
func CastPaying(t game.TriggeredAbility, pays game.CastPayoff) game.TriggeredAbility {
	return TriggerWithPurpose(t, game.Purpose{CastPayoff: &pays})
}

// LifeGainPaying is a "whenever you gain life" row with what it pays for
// each life-gain event declared (#4979): the purpose the heuristic reads
// when it prices a lifelink attack. Ajani's Pridemate is
//
//	LifeGainPaying(WheneverYouGainLife(...), game.LifeGainPayoff{Counters: 1})
func LifeGainPaying(t game.TriggeredAbility, pays game.LifeGainPayoff) game.TriggeredAbility {
	return TriggerWithPurpose(t, game.Purpose{LifeGainPayoff: &pays})
}

// oneLowerWord reports whether s is empty or a single lowercase word, the
// form a declared creature type takes.
func oneLowerWord(s string) bool {
	return s == strings.ToLower(s) && !strings.ContainsAny(s, " \t—")
}

// WinConditionProblem is why a WinsGame declaration is refused, or ""
// (#8277).
func WinConditionProblem(w game.WinCondition) string {
	switch w.Kind {
	case game.WinLifeAtLeast, game.WinGraveyardCreaturesAtLeast, game.WinControlsNamedAtLeast, game.WinHandExactly, game.WinPowerAtLeast:
		if w.N <= 0 {
			return "declares a WinsGame " + string(w.Kind) + " without its number (#8277)"
		}
	case game.WinSelfCountersAtLeast:
		if w.N <= 0 || w.Counter == "" {
			return "declares a WinsGame self_counters_at_least without its number or counter kind (#8277)"
		}
	case game.WinControlsAtLeast:
		if w.N <= 0 || w.Type == "" {
			return "declares a WinsGame controls_at_least without its number or type (#8277)"
		}
	case game.WinDevotionCoversLibrary:
		if w.Color == "" || strings.Trim(w.Color, "WUBRG") != "" {
			return "declares a WinsGame devotion_covers_library without a WUBRG colour (#8277)"
		}
	case game.WinDrawFromEmptyLibrary, game.WinSecondCast:
	default:
		return "declares a WinsGame of unknown kind " + string(w.Kind) + " (#8277)"
	}
	return ""
}

// hasEntersTrigger reports whether spec has a triggered ability that
// watches an enters-the-battlefield event (#8455).
func hasEntersTrigger(spec Spec) bool {
	for i := range spec.Triggered {
		for _, k := range spec.Triggered[i].Watches {
			if k == game.EventETB {
				return true
			}
		}
	}
	return false
}
