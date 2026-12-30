package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// carddef.go — builds the engine's view of a Spec once, at Register
// (#622). Everything the twenty-two per-slot hooks used to compute on
// every call is computed here, one time per card: the mana and
// activated ability shapes, the resolve and as-enters wrappers, the
// target-mode hint.

// defs is the engine-facing catalog, keyed exactly as registry is.
// Written only through FileDef and ForgetDef, which keep LookupDef's
// cache current (def_lookup_cache.go, #7006).
var Defs = map[string]*game.CardDef{}

// lookupDef is the game.CatalogLookup implementation. A derived key
// ("all triggered abilities of <card>", #5683) is answered from the card
// it names; every other key is a filed definition. Answered through the
// key-identity cache (def_lookup_cache.go, #7006).
func LookupDef(key string) *game.CardDef {
	return cachedLookupDef(key)
}

// LookupDefUncached is LookupDef without the cache: the map, for the
// tests and the benchmark that compare the two (#7006).
func LookupDefUncached(key string) *game.CardDef {
	if d, ok := Defs[key]; ok {
		return d
	}
	return derivedTriggerDef(key)
}

// ForgetDef removes a filed definition: a test's cleanup of a fixture
// it filed with FileDef.
func ForgetDef(key string) {
	delete(Defs, key)
	defsChanged()
}

// fileDef is the one writer of `defs`: it stamps every triggered row of
// the definition with its catalog identity (the key and its index —
// game.IdentifyCatalogRows, ADR 0041 P9) and files it. A row the engine
// can name is a row whose waiting stack item can be restored. It also
// marks which rows are source-blind (#1968, source_blind.go), on the
// copy IdentifyCatalogRows made, so the card file's slice is untouched.
func FileDef(key string, d *game.CardDef) {
	game.IdentifyCatalogRows(key, d)
	classifySourceBlind(d)
	classifyEdictSacrifices(d)
	classifyTapTriggers(d)
	classifyCombatKeywordGrants(d)
	classifyFootprint(d)
	classifyEnters(d)
	classifyLeaveWatch(d)
	classifyFixedPT(d)
	classifyPerObject(d)
	classifyKeywordBlind(d)
	classifySelfOnly(d)
	classifyEntryWatch(d)
	classifyDamageBySelf(d)
	classifyEntersTreasures(d)
	classifyOwnEntryRows(d)
	Defs[key] = d
	defsChanged()
}

// activatedShapes projects declared activated abilities into the
// engine's shapes. Shared by buildDef and by buildGrantDef, because
// a CR 707.9a granted activated ability is declared exactly as a
// card's own is (ability_grant.go). Nil in, nil out.
func ActivatedShapes(in []ActivatedAbility) []game.ActivatedAbilityShape {
	if len(in) == 0 {
		return nil
	}
	out := make([]game.ActivatedAbilityShape, len(in))
	for i, a := range in {
		out[i] = game.ActivatedAbilityShape{
			Label:                 a.Label,
			Keyword:               a.Keyword,
			Cost:                  a.Cost,
			Targets:               a.Targets,
			Modes:                 a.Modes,
			SorcerySpeed:          a.SorcerySpeed,
			SplitSecond:           a.SplitSecond,
			Zones:                 a.Zones,
			Cycling:               a.Cycling,
			Unearth:               a.Unearth,
			Equip:                 a.Equip,
			Reconfigure:           a.Reconfigure,
			UntapSelf:             a.UntapSelf,
			Condition:             a.Condition,
			ActiveWhen:            a.ActiveWhen,
			Exhaust:               a.Exhaust,
			Boast:                 a.Boast,
			PowerUp:               a.PowerUp,
			ClassLevel:            a.ClassLevel,
			ClassLevelTo:          a.ClassLevelTo,
			LevelStatic:           a.LevelStatic,
			Ninjutsu:              a.Ninjutsu,
			WhileSearchingLibrary: a.WhileSearchingLibrary,
			AnyTime:               a.AnyTime,
			CommanderTax:          a.CommanderTax,
			OnlyOnce:              a.OnlyOnce,
			CostModifiers:         a.CostModifiers,
			Uncopyable:            a.Uncopyable,
			AnyPlayer:             a.AnyPlayer,
			OpponentsOnly:         a.OpponentsOnly,
			OwnerOnly:             a.OwnerOnly,
			GrantorOnly:           a.GrantorOnly,
			DefendingPlayerOnly:   a.DefendingPlayerOnly,
			Purpose:               a.Purpose,
			MayQuestion:           a.May.question(),
			Effect:                a.Effect,
		}
		// #5458 (S82): Merseine's "Only the controller of the enchanted
		// creature may activate this ability".
		out[i].EnchantedControllerOnly = a.EnchantedControllerOnly
		// S82 GAP12: the activation divides the sacrificed creature's
		// keyword abilities.
		out[i].DividesSacrificedKeywords = a.DividesSacrificedKeywords
	}
	return out
}

// manaShapes projects declared mana abilities into the engine's
// shapes. Shared by buildDef and by buildGrantDef, because a granted
// mana ability (ADR 0093 — Cryptolith Rite's "{T}: Add one mana of any
// color") is declared exactly as a card's own is. Nil in, nil out.
func manaShapes(in []ManaAbility) []game.ManaAbilityShape {
	if len(in) == 0 {
		return nil
	}
	out := make([]game.ManaAbilityShape, len(in))
	for i, a := range in {
		out[i] = game.ManaAbilityShape{
			Keyword:                   a.Keyword,
			Zones:                     a.Zones,
			StationNumber:             a.StationNumber,
			ExileSelf:                 a.Cost.ExileSelf,
			ReturnSelf:                a.Cost.ReturnSelf,
			TapCost:                   a.Cost.Tap,
			SacrificeCost:             a.Cost.Sacrifice,
			SacrificeOther:            a.Cost.SacrificeOther,
			UntapCost:                 a.Cost.Untap,
			Answers:                   a.Answers,
			TapOthers:                 a.Cost.TapOthers,
			LifeCost:                  a.Cost.Life,
			EnergyCost:                a.Cost.Energy,
			ExertCost:                 a.Cost.Exert,
			ManaCost:                  a.Cost.Mana,
			RemoveCounters:            a.Cost.RemoveCounters,
			AddCounter:                a.Cost.AddCounter,
			DiscardCards:              a.Cost.DiscardCards,
			ExileCards:                a.Cost.ExileCards,
			RevealCards:               a.Cost.Reveal,
			Either:                    manaForageBranches(a.Cost.Forage),
			Forage:                    a.Cost.Forage,
			ExilePermanents:           a.Cost.ExilePermanents,
			Produced:                  a.Produced,
			Label:                     a.Label,
			Exhaust:                   a.Exhaust,
			OncePerTurn:               a.OncePerTurn,
			AnyPlayer:                 a.AnyPlayer,
			ChosenPlayerAdds:          a.ChosenPlayerAdds,
			Rider:                     manaRider(a),
			RiderSelfDamage:           a.PainToYou,
			RiderSelfLifeGain:         a.GainLife,
			RiderGainLifeX:            a.GainLifeX,
			RiderOpponentLifeGain:     a.OpponentsGainLife,
			RiderSacrificeWhenOutOf:   a.SacrificeWhenOutOf,
			TriggerOpponentDamage:     a.PingOpponentsTrigger,
			TriggerActsOnOpponent:     a.TriggerActsOnOpponent,
			PreRider:                  a.PreRider,
			Random:                    a.Random,
			NarrowToCommanderIdentity: a.NarrowToCommanderIdentity,
			Condition:                 manaAbilityCondition(a),
			ProducedFunc:              FoldProduced(a),
			ProducedReadsBoard:        a.ProducedReadsBoard,
			ProducedForPaid:           a.ProducedForPaid,
			DerivesFromOtherSources:   a.DerivesFromOtherSources,
			DerivedMatch:              a.DerivedMatch,
			DerivedColorsOnly:         a.DerivedColorsOnly,
			Restrictions:              a.Restrictions,
			RestrictionsFunc:          a.RestrictionsFunc,
			SpendRiders:               a.SpendRiders,
		}
		out[i].SourceBecomesProducedColor = a.SourceBecomesProducedColor
		out[i].UnlessAnyPlayerPays = a.UnlessAnyPlayerPays
	}
	return out
}

// manaRider is the built ability's rider: the declared Rider, the
// PainRider a PainToYou declaration stands for (#2392), the
// GainLifeRider a GainLife declaration stands for (#4185), or the
// opponent-facing rider OpponentsGainLife stands for (#4189), or the
// SacrificeWhenOutOfRider a SacrificeWhenOutOf declaration stands for
// (#8134). Register
// refuses a spec that sets two, so at most one is non-zero here.
// PingOpponentsTrigger is not among them: it is a triggered ability
// (CR 605.1b), grown as a Triggered row by manaActivationTriggers.
func manaRider(a ManaAbility) func(g *game.Game, controller, source uuid.UUID) error {
	if a.PainToYou > 0 {
		return PainRider(a.PainToYou)
	}
	if a.GainLife > 0 {
		return GainLifeRider(a.GainLife)
	}
	if a.OpponentsGainLife > 0 {
		return EachOpponentGainsLifeRider(a.OpponentsGainLife)
	}
	if a.SacrificeWhenOutOf != "" {
		return SacrificeWhenOutOfRider(a.SacrificeWhenOutOf)
	}
	return a.Rider
}

// GainLifeRider is the mana-ability rider "You gain N life": the
// ability's controller gains n life once the mana is in the pool
// (CR 605.3b). Declare it with ManaAbility.GainLife, which also tells
// the auto-tapper what it does.
func GainLifeRider(n int) func(g *game.Game, controller, source uuid.UUID) error {
	return func(g *game.Game, controller, source uuid.UUID) error {
		return g.ChangePlayerLifeForEffect(source, controller, n)
	}
}

// manaAbilityCondition is the built ability's whole activation gate:
// the declared Condition, and — for a mana ability that sets
// OncePerTurn — "this object has not activated the ability with this
// label this turn" (#1621).
//
// The declaration and its enforcement are one statement on purpose.
// game.ManaAbilityShape.OncePerTurn is a bit the AUTO-TAPPER reads to
// know a costless ability is bounded; every other reader honours the
// rule through Condition, which it already asks. Setting the bit here
// and the gate here is what keeps "the planner thinks it is bounded"
// and "the engine bounds it" from being two facts that can drift.
//
// The count is the per-turn half of the activation record
// (game.ActivatedThisTurn), keyed by the OBJECT and the LABEL: both
// ActivateManaAbility and the auto-tapper's executor write it for
// every mana activation, before anything is paid.
func manaAbilityCondition(a ManaAbility) ActivationCondition {
	if !a.OncePerTurn {
		return a.Condition
	}
	label := a.Label
	once := func(g *game.Game, _, source uuid.UUID) bool {
		return g.ActivatedThisTurn(source, label) == 0
	}
	if a.Condition == nil {
		return once
	}
	return AllConditions(once, a.Condition)
}

// buildDef projects one Spec into the shape the engine reads.
func BuildDef(spec Spec) *game.CardDef {
	d := &game.CardDef{
		StartingLoyalty:                   spec.StartingLoyalty,
		TargetMode:                        spec.TargetMode,
		Targets:                           spec.Targets,
		ReturnedAura:                      spec.ReturnedAura,
		AttachOnlyTo:                      spec.AttachOnlyTo,
		Modes:                             spec.Modes,
		Purpose:                           declaredPurpose(spec),
		Replacements:                      game.WithPreventionReach(spec.Replacements),
		EntersWithCountersFromCast:        spec.EntersWithCountersFromCast,
		PrintedKeywords:                   spec.PrintedKeywords,
		GraveyardManaValue:                spec.GraveyardManaValue,
		EntryForms:                        spec.EntryForms,
		PrintedColorless:                  spec.PrintedColorless,
		TeachCost:                         spec.TeachCost,
		Triggered:                         spec.Triggered,
		AugmentTrigger:                    spec.AugmentTrigger,
		AugmentText:                       spec.AugmentText,
		ManaTriggers:                      spec.ManaTriggers,
		TriggerDoublers:                   spec.TriggerDoublers,
		TriggerSuppressors:                spec.TriggerSuppressors,
		PrintedAbilityRows:                printedAbilityRowsOf(spec),
		AdditionalCost:                    spec.AdditionalCost,
		OptionalCosts:                     spec.OptionalCosts,
		AlternativeCosts:                  spec.AlternativeCosts,
		TapCost:                           spec.TapCost,
		Delve:                             spec.Delve,
		CantSpendMana:                     spec.CantSpendMana,
		Splice:                            spec.Splice,
		SpendOnly:                         spec.SpendOnly,
		SpendOnlySources:                  spec.SpendOnlySources,
		VariableTargetCounts:              spec.VariableTargetCounts,
		SpellsYouCastHaveDelve:            spec.SpellsYouCastHaveDelve,
		FirstSpellHasAssist:               spec.FirstSpellHasAssist,
		JumpStartSpellsArentExiled:        spec.JumpStartSpellsArentExiled,
		CastableFromLibraryTop:            spec.CastableFromLibraryTop,
		AsYouCascadePutALand:              spec.AsYouCascadePutALand,
		SplitSecondGrants:                 spec.SplitSecondGrants,
		ActivatesOpponentsArtifacts:       spec.ActivatesOpponentsArtifacts,
		SplitSecondIfKicked:               spec.SplitSecondIfKicked,
		PlayersCantCommitCrimes:           spec.PlayersCantCommitCrimes,
		CantAttackWithOddNumber:           spec.CantAttackWithOddNumber,
		GrantedOptionalCosts:              spec.GrantedOptionalCosts,
		GrantedTapCosts:                   spec.GrantedTapCosts,
		CostModifiers:                     spec.CostModifiers,
		SelfCostModifiers:                 spec.SelfCostModifiers,
		SetInMotionChoosesOpponent:        spec.SetInMotionChoosesOpponent,
		ExhaustPermissions:                spec.ExhaustPermissions,
		BoastLimits:                       spec.BoastLimits,
		PowerUpExtras:                     spec.PowerUpExtras,
		AttackTaxes:                       spec.AttackTaxes,
		SingleSourceLethalOnly:            spec.SingleSourceLethalOnly,
		BlockTaxes:                        spec.BlockTaxes,
		EquipCostAlternatives:             spec.EquipCostAlternatives,
		CyclingCostAlternatives:           spec.CyclingCostAlternatives,
		UnearthCostAlternatives:           spec.UnearthCostAlternatives,
		TargetTaxes:                       spec.TargetTaxes,
		LifePerTarget:                     spec.LifePerTarget,
		ImposedSacrifices:                 spec.ImposedSacrifices,
		BlockRules:                        spec.BlockRules,
		AttackLimits:                      spec.AttackLimits,
		ExertOnAttack:                     spec.ExertOnAttack,
		HexproofBypasses:                  spec.HexproofBypasses,
		WardSuppressions:                  spec.WardSuppressions,
		CastableZones:                     spec.CastableZones,
		CastableZonesIf:                   spec.CastableZonesIf,
		LandPlayPaysManaCost:              spec.LandPlayPaysManaCost,
		LandCommander:                     spec.LandCommander,
		CastsOnlyFromGraveyard:            spec.CastsOnlyFromGraveyard,
		CastWhileSearchingLibrary:         spec.CastWhileSearchingLibrary,
		SearchAdmitsSelf:                  spec.SearchAdmitsSelf,
		CantSpendManaToCast:               spec.CantSpendManaToCast,
		CantBecomeNight:                   spec.CantBecomeNight,
		BedtimeStory:                      spec.BedtimeStory,
		SpecialActions:                    spec.SpecialActions,
		SpecialActionGrants:               spec.SpecialActionGrants,
		ChooseOneOrMoreModes:              spec.ChooseOneOrMoreModes,
		UntapStep:                         spec.UntapStep,
		UntapStepRestrictions:             spec.UntapStepRestrictions,
		ForetellOnAnyTurn:                 spec.ForetellOnAnyTurn,
		CounterRemovalLocks:               spec.CounterRemovalLocks,
		UntapCaps:                         spec.UntapCaps,
		UntapOptOuts:                      spec.UntapOptOuts,
		UntapTypeChoices:                  spec.UntapTypeChoices,
		TurnSkipOffers:                    spec.TurnSkipOffers,
		DrawStep:                          spec.DrawStep,
		CantBeCountered:                   spec.CantBeCountered,
		CantBeCopied:                      spec.CantBeCopied,
		FlashWithCleanupSacrifice:         spec.FlashWithCleanupSacrifice,
		FlashIf:                           spec.FlashIf,
		CastTimeValues:                    spec.CastTimeValues,
		ChoosesCreatureTypeAsCast:         spec.ChoosesCreatureTypeAsCast,
		CantBeCounteredIf:                 spec.CantBeCounteredIf,
		SpellDamageCantBePrevented:        spec.SpellDamageCantBePrevented,
		SpellsCantBeCountered:             spec.SpellsCantBeCountered,
		HandSize:                          handSizeStatics(spec),
		PoisonTolerance:                   spec.PoisonTolerance,
		SpeedUncapped:                     spec.SpeedUncapped,
		ManaPool:                          spec.ManaPool,
		PlayerKeywords:                    spec.PlayerKeywords,
		PlayerKeywordsIf:                  spec.PlayerKeywordsIf,
		PlayerLifeTotalLocked:             spec.PlayerLifeTotalLocked,
		PlayerLifeFloorOne:                spec.PlayerLifeFloorOne,
		PlayerLifeFloorOneIfCreature:      spec.PlayerLifeFloorOneIfCreature,
		DamageStaysThroughCleanup:         spec.DamageStaysThroughCleanup,
		CreaturesKeepDamageThroughCleanup: spec.CreaturesKeepDamageThroughCleanup,
		OpponentsCreaturesKeepDamageThroughCleanup: spec.OpponentsCreaturesKeepDamageThroughCleanup,
		LoyaltyTwiceEachTurn:                       spec.LoyaltyTwiceEachTurn,
		ActivateAsThoughHaste:                      spec.ActivateAsThoughHaste,
		ActivateAsThoughHasteOthers:                spec.ActivateAsThoughHasteOthers,
		FullTextOfTopGraveyardCreature:             spec.FullTextOfTopGraveyardCreature,
		EnchantedIsCopyOf:                          spec.EnchantedIsCopyOf,
		ExtraVote:                                  spec.ExtraVote,
		OpponentsFaceVillainousChoicesAgain:        spec.OpponentsFaceVillainousChoicesAgain,
		ChoosesGuessOutcome:                        spec.ChoosesGuessOutcome,
		CastsTogetherWith:                          spec.CastsTogetherWith,
		CastsTogetherTypeLine:                      spec.CastsTogetherTypeLine,
		ControlsOpponentsSearches:                  spec.ControlsOpponentsSearches,
		OpponentsSearchTopN:                        spec.OpponentsSearchTopN,
		OpponentsCantSearchLibraries:               spec.OpponentsCantSearchLibraries,
		PlayersCantSearchLibraries:                 spec.PlayersCantSearchLibraries,
		AttackingPlayerChoosesBlocks:               spec.AttackingPlayerChoosesBlocks,
		OpponentsCantCauseSearch:                   spec.OpponentsCantCauseSearch,
		DrawsFromBottom:                            spec.DrawsFromBottom,
		DrawsFromAnywhere:                          spec.DrawsFromAnywhere,
		DamageCantBePrevented:                      spec.DamageCantBePrevented,
		CantGainLife:                               spec.CantGainLife,
		PlayersCantBecomeMonarch:                   spec.PlayersCantBecomeMonarch,
		DrawLimits:                                 spec.DrawLimits,
		VentureLimits:                              spec.VentureLimits,
		DamageAsThough:                             spec.DamageAsThough,
		AnyColorSpend:                              spec.AnyColorSpend,
		CastAs:                                     spec.CastAs,
		TokenTreatments:                            spec.TokenTreatments,
		LifeForMana:                                spec.LifeForMana,
		LegendRuleExemptions:                       spec.LegendRuleExemptions,
		ZeroLoyaltyExemptions:                      spec.ZeroLoyaltyExemptions,
		DamageLastLoyalty:                          spec.DamageLastLoyalty,
		OpponentEffectProtections:                  spec.OpponentEffectProtections,
		TriggerTokenProtections:                    spec.TriggerTokenProtections,
		GameEndGates:                               spec.GameEndGates,
		GameActionReplacements:                     spec.GameActionReplacements,
		CoinFlipRules:                              spec.CoinFlipRules,
		DiceModifiers:                              spec.DiceModifiers,
		WantsDistinctColors:                        spec.WantsDistinctColors,
		ReadsManaSpent:                             spec.ReadsManaSpent,
		WantsManaFrom:                              spec.WantsManaFrom,
		WantsColors:                                spec.WantsColors,
		WantsColorCount:                            spec.WantsColorCount,
		AdditionalLandPlays:                        unconditionalLandPlays(spec),
		ConditionalLandPlays:                       conditionalLandPlays(spec),
		XMatters:                                   spec.XMatters,
		MadnessLife:                                spec.MadnessLife,
		LoyaltyCostAdd:                             spec.LoyaltyCostAdd,
		LoyaltyCostAddSubtype:                      spec.LoyaltyCostAddSubtype,
		PromotesCommanderPartner:                   spec.PromotesCommanderPartner,
		CommanderTaxInLife:                         spec.CommanderTaxInLife,
		OpponentCommanderDamageMultiplier:          spec.OpponentCommanderDamageMultiplier,
		OldCompanion:                               spec.OldCompanion,
		SecretCommanders:                           spec.SecretCommanders,
		ChosenPlayerCommanderLimit:                 spec.ChosenPlayerCommanderLimit,
		XCeiling:                                   spec.XCeiling,
		DefinedX:                                   spec.DefinedX,
		XFloor:                                     spec.XFloor,
		CastPermissions:                            standingCastPermissions(spec.CastPermissions),
		GatedCastPermissions:                       gatedStandingCastPermissions(spec.GatedCastPermissions),
		CastTimings:                                spec.CastTimings,
		GrantedAlternativeCosts:                    spec.GrantedAlternativeCosts,
		OpeningHand:                                spec.OpeningHand,
		ChoosesCommanderColor:                      spec.ChoosesCommanderColor,
		MulliganExileHand:                          spec.MulliganExileHand,
		MulliganRevealLookTop:                      spec.MulliganRevealLookTop,
		ReverseMiracleCost:                         spec.ReverseMiracleCost,
		ScrycastCost:                               spec.ScrycastCost,
		LibraryTopVisible:                          spec.LibraryTopVisible,
		LibraryTopVisibleWhen:                      spec.LibraryTopVisibleWhen,
		LibraryTopVisibleIf:                        spec.LibraryTopVisibleIf,
		HandsRevealed:                              spec.HandsRevealed,
		RevealsChosenPlayersDraws:                  spec.RevealsChosenPlayersDraws,
		RevealsEveryPlayersDraws:                   spec.RevealsEveryPlayersDraws,
		AttackOnlyNearestOpponentInChosenDirection: spec.AttackOnlyNearestOpponentInChosenDirection,
		LooksAtFaceDownCreatures:                   spec.LooksAtFaceDownCreatures,
		InvertsUntilEndOfTurnPumps:                 spec.InvertsUntilEndOfTurnPumps,
		PowerPerShorterCreature:                    spec.PowerPerShorterCreature,
		OpponentsCantRemovePoisonCounters:          spec.OpponentsCantRemovePoisonCounters,
		DiscardByOpponent:                          spec.DiscardByOpponent,
		DiscardByOpponentForHand:                   spec.DiscardByOpponentForHand,
		CastCondition:                              spec.CastCondition,
		CastConditionLabel:                         spec.CastConditionLabel,
		CastRestrictions:                           spec.CastRestrictions,
		LandPlayRestrictions:                       spec.LandPlayRestrictions,
		TurnFaceUpRestrictions:                     spec.TurnFaceUpRestrictions,
		IgnorableEffect:                            spec.IgnorableEffect,
		EntryRestrictions:                          spec.EntryRestrictions,
		TargetingRestrictions:                      spec.TargetingRestrictions,
		ActivationRestrictions:                     spec.ActivationRestrictions,
		ActivationTimings:                          spec.ActivationTimings,

		// Oath of Teferi (#4184), set apart so the block above keeps its
		// alignment.
		YourPlaneswalkersLoyaltyTwiceEachTurn:             spec.YourPlaneswalkersLoyaltyTwiceEachTurn,
		YourPlaneswalkersLoyaltyTwiceWhileEnteredThisTurn: spec.YourPlaneswalkersLoyaltyTwiceWhileEnteredThisTurn,

		// #6192: who assigns combat damage, and where.
		YouAssignAttackersDamage:    spec.YouAssignAttackersDamage,
		UnblockedAssignsToACreature: spec.UnblockedAssignsToACreature,
		DividesAmongDefender:        spec.DividesAmongDefender,
	}
	if spec.Battle != nil {
		d.BattleDefense = spec.Battle.Defense
	}
	d.HiddenAgenda = spec.HiddenAgenda
	d.DraftPregameExile = spec.DraftPregameExile
	d.StartInOpeningHand = spec.StartInOpeningHand
	d.VanguardRequirement = spec.VanguardRequirement
	d.BeginInGraveyard = spec.BeginInGraveyard
	if spec.StartingIntensity != nil {
		d.HasIntensity, d.StartingIntensity = true, *spec.StartingIntensity
	}
	d.StartingPlayer = spec.StartingPlayer
	d.Pregame = spec.Pregame
	d.DamageCountsAsYourCommanderDamage = spec.DamageCountsAsYourCommanderDamage
	d.Rank = spec.Rank
	// #659 / CR 702.62b: suspend's two triggered abilities are the
	// KEYWORD's, not the card's. Grown here from the declaration so
	// three card files cannot spell them three ways and the fourth
	// cannot forget one, exactly as the Cycling constructor stamps
	// its own zone and discard cost.
	//
	// #990 made it two: the upkeep countdown and "when the last time
	// counter is removed". They are separate abilities in print, they
	// go on the stack at different moments and either can be
	// countered without the other — see game/suspend.go's header.
	for _, sa := range spec.SpecialActions {
		if sa.Kind == game.SpecialActionSuspend {
			d.Triggered = append(append([]game.TriggeredAbility(nil), d.Triggered...),
				game.SuspendUpkeepTrigger(), game.SuspendLastCounterTrigger())
			break
		}
	}
	// #657 / CR 702.35a: madness is a replacement and a trigger, and
	// both belong to the KEYWORD. Grown here from the one-string
	// declaration for the reason suspend's pair is, and appended to
	// whatever the card declares itself — Big Game Hunter has an ETB
	// trigger of its own and keeps it.
	// ADR 0089 / CR 702.174a–b: gift is a cost and a gift, and both
	// belong to the KEYWORD. Grown here from the one declaration for
	// the reason madness's pair is. The cost goes LAST so any printed
	// optional cost keeps its index; the entry trigger is installed on
	// every gift card and fires only for a permanent whose record says
	// the gift was promised, and the resolve wrapper stands aside for a
	// permanent spell — so neither half needs to know the card's type.
	if gift := spec.Gift; gift != nil {
		d.OptionalCosts = append(append([]game.AdditionalCost(nil), d.OptionalCosts...), gift.cost())
		d.Triggered = append(append([]game.TriggeredAbility(nil), d.Triggered...), gift.entryTrigger(spec.Name))
	}
	// #1665 / CR 702.94a: miracle's trigger belongs to the KEYWORD,
	// grown here from the card's Miracle alternative cost for the
	// reason madness's pair is — the cost is the declaration, and the
	// "reveal it as you draw it" half cannot be forgotten.
	for _, ac := range spec.AlternativeCosts {
		if ac.Key == game.AltCostKeyMiracle {
			d.Triggered = append(append([]game.TriggeredAbility(nil), d.Triggered...),
				game.MiracleTrigger(spec.Name, ac.ManaCost))
			break
		}
	}
	// "Nonland cards in your hand have miracle {0}" (Molecule Man): the
	// granted miracle's reveal trigger belongs to the granted keyword, grown
	// from its offer the same way.
	for _, gr := range spec.GrantedAlternativeCosts {
		if gr.Offer.Key == game.AltCostKeyGrantedMiracle {
			d.Triggered = append(append([]game.TriggeredAbility(nil), d.Triggered...),
				game.GrantedMiracleTrigger(gr.Offer.ManaCost))
			break
		}
	}
	if spec.Madness != "" {
		d.Replacements = append(append([]game.ReplacementEffect(nil), d.Replacements...),
			game.MadnessReplacement())
		d.Triggered = append(append([]game.TriggeredAbility(nil), d.Triggered...),
			game.MadnessTrigger(spec.Madness))
	}
	// S20: a structured TargetSpec is the source of truth for the
	// client hint too.
	if spec.Targets != nil {
		d.TargetMode = spec.Targets.Mode
	}
	if onResolve := spec.OnResolve; onResolve != nil {
		d.Resolve = func(g *game.Game, item *game.StackItem) error {
			return onResolve(item, NewContext(g, item))
		}
		// #4019: an OnResolve written as steps can be found again from
		// the spell's key, so its later steps park behind an earlier
		// step's prompt (do_walk.go).
		if steps, ok := resolveStepsOf(onResolve); ok && len(steps) > 0 {
			d.ResumeResolve = resumeResolveSteps(steps)
		}
	}
	// CR 702.174j: an instant or sorcery's gift happens before any of
	// its other spell abilities.
	if spec.Gift != nil {
		d.Resolve = spec.Gift.wrapResolve(spec.OnResolve)
	}
	if asEnters := spec.AsEnters; asEnters != nil {
		d.AsEnters = liveCardHook(asEnters)
	}
	if asEntersOthers := spec.AsEntersOthers; asEntersOthers != nil {
		d.AsEntersOthers = liveCardHook(asEntersOthers)
	}
	if asAnother := spec.AsAnotherEnters; asAnother != nil {
		d.AsAnotherEnters = func(g *game.Game, sourceID, enteringID uuid.UUID) error {
			src, ok := g.LookupCardForEffect(sourceID)
			if !ok {
				return nil
			}
			in, ok := g.LookupCardForEffect(enteringID)
			if !ok {
				return nil
			}
			return asAnother(&src, &in, NewContext(g, nil))
		}
	}
	if asTransforms := spec.AsTransformsInto; asTransforms != nil {
		d.AsTransformsInto = liveCardHook(asTransforms)
	}
	if asAttached := spec.AsAttached; asAttached != nil {
		d.AsAttached = liveCardHook(asAttached)
	}
	d.Activated = ActivatedShapes(spec.Activated)
	if spec.AugmentActivated != nil {
		// S8-24: the incomplete activated ability's cost and timing.
		shape := ActivatedShapes([]ActivatedAbility{*spec.AugmentActivated})[0]
		d.AugmentActivated = &shape
	}
	d.ManaAbilities = manaShapes(spec.ManaAbilities)
	// #4928 / CR 605.1b: a damage trigger printed beside a mana ability
	// is an ordinary triggered ability, grown here as a Triggered row and
	// appended after every other one, so a card's declared rows keep
	// their indexes (ADR 0041 P9).
	if rows := manaActivationTriggers(spec.Name, spec.ManaAbilities); len(rows) > 0 {
		d.Triggered = append(append([]game.TriggeredAbility(nil), d.Triggered...), rows...)
	}
	// #4236: the printed keywords are NOT a static. They are the object's
	// own characteristics, so they are in the baseline the layer pass
	// starts from (CR 613.1; printedInputs.characteristicFrom reads
	// CatalogPrintedKeywords), where every removal, whenever it began,
	// takes them away (CR 613.1f, CR 613.7). They used to be re-applied
	// here as a self-only layer-6 row at the creature's own timestamp,
	// which put a keyword back after any older "loses flying".
	d.Static = spec.Static
	if len(d.Static) == 0 {
		d.Static = nil
	}
	return d
}

// liveCardHook adapts a card-side "as this …" clause (AsEnters,
// AsTransformsInto) to the engine's (game, card ID) hook. It finds the
// live card so the clause reads the current state (post-move, or
// post-transform) rather than a copy captured before it.
func liveCardHook(hook func(card *game.Card, ctx *Context) error) func(g *game.Game, cardID uuid.UUID) error {
	return func(g *game.Game, cardID uuid.UUID) error {
		zone := g.FindCardZoneForEffect(cardID)
		if zone == nil {
			return nil
		}
		for i := range zone.Cards {
			if zone.Cards[i].InstanceID == cardID {
				return hook(&zone.Cards[i], NewContext(g, nil))
			}
		}
		return nil
	}
}

// standingCastPermissions normalises a Spec's declared permissions
// into the shape the engine derives them in (ADR 0066): a permanent's
// static ability is always a STANDING permission and always lasts for
// as long as the permanent remains.
//
// Forced here rather than checked in Register, because there is no
// other thing a card file could have meant: a Spec slot is read off
// the battlefield, and the two fields it would be setting are the two
// the derivation owns. A per-instance permission does not come from a
// Spec at all.
func standingCastPermissions(in []game.CastPermission) []game.CastPermission {
	if len(in) == 0 {
		return nil
	}
	out := make([]game.CastPermission, len(in))
	copy(out, in)
	for i := range out {
		out[i].Scope = game.ScopeStanding
		out[i].Duration = game.WhileInZoneDuration()
	}
	return out
}

// gatedStandingCastPermissions is standingCastPermissions for a
// GATED entry (#1314): the same Scope/Duration normalisation, applied
// to the embedded game.CastPermission of each game.CastPermissionGate
// rather than to the gate wrapper itself, which carries no Scope or
// Duration of its own.
func gatedStandingCastPermissions(in []game.CastPermissionGate) []game.CastPermissionGate {
	if len(in) == 0 {
		return nil
	}
	out := make([]game.CastPermissionGate, len(in))
	copy(out, in)
	for i := range out {
		out[i].Permission.Scope = game.ScopeStanding
		out[i].Permission.Duration = game.WhileInZoneDuration()
	}
	return out
}

// foldProduced is the shape's single produce hook (#3042): the spec's
// string ProducedFunc, or its count-driven ProducedAmount, as one
// func returning a game.ManaOutput. Nil when the spec declares neither.
func FoldProduced(a ManaAbility) func(g *game.Game, controller, source uuid.UUID) game.ManaOutput {
	switch {
	case a.ProducedAmount != nil:
		f := a.ProducedAmount
		return func(g *game.Game, c, s uuid.UUID) game.ManaOutput { return game.ManaOutput{Amount: f(g, c, s)} }
	case a.ProducedFunc != nil:
		f := a.ProducedFunc
		return func(g *game.Game, c, s uuid.UUID) game.ManaOutput { return game.ManaOutput{Text: f(g, c, s)} }
	}
	return nil
}

// unconditionalLandPlays is the Spec's AdditionalLandPlays that count
// always; a Spec with AdditionalLandPlaysNeedsAnother or
// AdditionalLandPlaysForEachPlayer has none of those, its plays are
// ConditionalLandPlays.
func unconditionalLandPlays(spec Spec) int {
	if spec.AdditionalLandPlaysNeedsAnother != "" || spec.AdditionalLandPlaysForEachPlayer || spec.AdditionalLandPlaysAtCharge > 0 || spec.AdditionalLandPlaysAtLevel > 0 ||
		spec.AdditionalLandPlaysForPlanarChoice != "" {
		return 0
	}
	return spec.AdditionalLandPlays
}

// conditionalLandPlays is the Spec's AdditionalLandPlays that count only
// while the controller controls another permanent of a creature type, or
// that count for every player (AdditionalLandPlaysForEachPlayer).
func conditionalLandPlays(spec Spec) game.ConditionalLandPlays {
	if spec.AdditionalLandPlaysForEachPlayer {
		return game.ConditionalLandPlays{Plays: spec.AdditionalLandPlays, EachPlayer: true}
	}
	if spec.AdditionalLandPlaysAtCharge > 0 {
		return game.ConditionalLandPlays{Plays: spec.AdditionalLandPlays, AtCharge: spec.AdditionalLandPlaysAtCharge}
	}
	if spec.AdditionalLandPlaysAtLevel > 0 {
		return game.ConditionalLandPlays{Plays: spec.AdditionalLandPlays, AtLevel: spec.AdditionalLandPlaysAtLevel}
	}
	if spec.AdditionalLandPlaysForPlanarChoice != "" {
		return game.ConditionalLandPlays{Plays: spec.AdditionalLandPlays, PlanarChoice: spec.AdditionalLandPlaysForPlanarChoice}
	}
	if spec.AdditionalLandPlaysNeedsAnother == "" {
		return game.ConditionalLandPlays{}
	}
	return game.ConditionalLandPlays{Plays: spec.AdditionalLandPlays, Another: spec.AdditionalLandPlaysNeedsAnother}
}

// manaForageBranches is a mana ability's either/or cost: forage's two
// branches when the cost forages (#5397, ManaAbilityCost.Forage), nil
// otherwise.
func manaForageBranches(forage bool) []game.AbilityCostBranch {
	if !forage {
		return nil
	}
	return game.ForageAbilityBranches()
}

// declaredPurpose is a Spec's Purpose as its CardDef holds it: a pointer,
// nil for a card that declares none (#7516).
func declaredPurpose(spec Spec) *game.Purpose {
	if spec.Purpose == (game.Purpose{}) {
		return nil
	}
	p := spec.Purpose
	return &p
}
