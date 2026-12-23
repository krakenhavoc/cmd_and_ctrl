package botarena_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/tiers"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/botarena"
)

// measurement_test.go pins ADR 0126 §1, the measurement PR: the
// per-contestant Play table, the Cards section, and the arena-only
// `heuristic-baseline` contestant.

func TestParseContestant(t *testing.T) {
	for in, want := range map[string]botarena.SeatSpec{
		"heuristic-copyasremoval":    {Tier: tiers.Heuristic, Variant: botarena.VariantCopyAsRemoval},
		"heuristic-commanderkillcap": {Tier: tiers.Heuristic, Variant: botarena.VariantCommanderKillCap},

		"heuristic":                 {Tier: tiers.Heuristic},
		"random":                    {Tier: tiers.Random},
		"heuristic-baseline":        {Tier: tiers.Heuristic, Variant: botarena.VariantBaseline},
		"heuristic-rampcurve":       {Tier: tiers.Heuristic, Variant: botarena.VariantRampCurve},
		"heuristic-noplan":          {Tier: tiers.Heuristic, Variant: botarena.VariantNoPlan},
		"heuristic-notemporary":     {Tier: tiers.Heuristic, Variant: botarena.VariantNoTemporary},
		"heuristic-noreconfigure":   {Tier: tiers.Heuristic, Variant: botarena.VariantNoReconfigure},
		"heuristic-noidleanswers":   {Tier: tiers.Heuristic, Variant: botarena.VariantNoIdleAnswers},
		"heuristic-noentrycounters": {Tier: tiers.Heuristic, Variant: botarena.VariantNoEntryCounters},
		"heuristic-nomodepicks":     {Tier: tiers.Heuristic, Variant: botarena.VariantNoModePicks},
		"heuristic-nolandorder":     {Tier: tiers.Heuristic, Variant: botarena.VariantNoLandOrder},
		"heuristic-nooutnumber":     {Tier: tiers.Heuristic, Variant: botarena.VariantNoOutnumber},
		"heuristic-nogrants":        {Tier: tiers.Heuristic, Variant: botarena.VariantNoGrants},
		"heuristic-nomanasink":      {Tier: tiers.Heuristic, Variant: botarena.VariantNoManaSink},
		"heuristic-sparetokens":     {Tier: tiers.Heuristic, Variant: botarena.VariantSpareTokens},
		"heuristic-nosparemana":     {Tier: tiers.Heuristic, Variant: botarena.VariantNoSpareMana},
		"heuristic-noriders":        {Tier: tiers.Heuristic, Variant: botarena.VariantNoRiders},
		"heuristic-xpumps":          {Tier: tiers.Heuristic, Variant: botarena.VariantXPumps},
		"heuristic-maxxlife":        {Tier: tiers.Heuristic, Variant: botarena.VariantMaxXLife},
		"heuristic-restack":         {Tier: tiers.Heuristic, Variant: botarena.VariantReStack},
		"heuristic-noteampumps":     {Tier: tiers.Heuristic, Variant: botarena.VariantNoTeamPumps},
		// #3615.
		"heuristic-nostackdoom":             {Tier: tiers.Heuristic, Variant: botarena.VariantNoStackDoom},
		"heuristic-noidlepumps":             {Tier: tiers.Heuristic, Variant: botarena.VariantNoIdlePumps},
		"heuristic-noutilitybodies":         {Tier: tiers.Heuristic, Variant: botarena.VariantNoUtilityBodies},
		"heuristic-nolethaltrim":            {Tier: tiers.Heuristic, Variant: botarena.VariantNoLethalTrim},
		"heuristic-nocounterrelevance":      {Tier: tiers.Heuristic, Variant: botarena.VariantNoCounterRelevance},
		"heuristic-noattackersweeps":        {Tier: tiers.Heuristic, Variant: botarena.VariantNoAttackerSweeps},
		"heuristic-pinned":                  {Tier: tiers.Heuristic, Variant: botarena.VariantPinned},
		"heuristic-noexileindestructible":   {Tier: tiers.Heuristic, Variant: botarena.VariantNoExileIndestructible},
		"heuristic-nobounceindestructible":  {Tier: tiers.Heuristic, Variant: botarena.VariantNoBounceIndestructible},
		"heuristic-nobouncemodes":           {Tier: tiers.Heuristic, Variant: botarena.VariantNoBounceModes},
		"heuristic-nopopulate":              {Tier: tiers.Heuristic, Variant: botarena.VariantNoPopulate},
		"heuristic-noforcedattacks":         {Tier: tiers.Heuristic, Variant: botarena.VariantNoForcedAttacks},
		"heuristic-riderlifeproxy":          {Tier: tiers.Heuristic, Variant: botarena.VariantRiderLifeProxy},
		"heuristic-nomassgoad":              {Tier: tiers.Heuristic, Variant: botarena.VariantNoMassGoad},
		"heuristic-nostackshrinks":          {Tier: tiers.Heuristic, Variant: botarena.VariantNoStackShrinks},
		"heuristic-noflickers":              {Tier: tiers.Heuristic, Variant: botarena.VariantNoFlickers},
		"heuristic-noremovalpicks":          {Tier: tiers.Heuristic, Variant: botarena.VariantNoRemovalPicks},
		"heuristic-loyaltyaftercast":        {Tier: tiers.Heuristic, Variant: botarena.VariantLoyaltyAfterCast},
		"heuristic-loyaltyflat":             {Tier: tiers.Heuristic, Variant: botarena.VariantLoyaltyFlat},
		"heuristic-noforeignpicks":          {Tier: tiers.Heuristic, Variant: botarena.VariantNoForeignPicks},
		"heuristic-noactivatedsweepdrains":  {Tier: tiers.Heuristic, Variant: botarena.VariantNoActivatedSweepDrains},
		"heuristic-nosweepaftermath":        {Tier: tiers.Heuristic, Variant: botarena.VariantNoSweepAftermath},
		"heuristic-nocopysweeps":            {Tier: tiers.Heuristic, Variant: botarena.VariantNoCopySweeps},
		"heuristic-nowastedtargets":         {Tier: tiers.Heuristic, Variant: botarena.VariantNoWastedTargets},
		"heuristic-emptyedicts":             {Tier: tiers.Heuristic, Variant: botarena.VariantEmptyEdicts},
		"heuristic-nostackremoval":          {Tier: tiers.Heuristic, Variant: botarena.VariantNoStackRemoval},
		"heuristic-noownremoval":            {Tier: tiers.Heuristic, Variant: botarena.VariantNoOwnRemoval},
		"heuristic-notokenremoval":          {Tier: tiers.Heuristic, Variant: botarena.VariantNoTokenRemoval},
		"heuristic-nobeneficialpicks":       {Tier: tiers.Heuristic, Variant: botarena.VariantNoBeneficialPicks},
		"heuristic-noothersonly":            {Tier: tiers.Heuristic, Variant: botarena.VariantNoOthersOnly},
		"heuristic-swingbeforedrain":        {Tier: tiers.Heuristic, Variant: botarena.VariantSwingBeforeDrain},
		"heuristic-blindsacgain":            {Tier: tiers.Heuristic, Variant: botarena.VariantBlindSacrificeGain},
		"heuristic-nodestroyindestructible": {Tier: tiers.Heuristic, Variant: botarena.VariantNoDestroyIndestructible},
		"heuristic-nokilldrains":            {Tier: tiers.Heuristic, Variant: botarena.VariantNoKillDrains},
		"heuristic-novictimdies":            {Tier: tiers.Heuristic, Variant: botarena.VariantNoVictimDies},
		"heuristic-nobeneficialrows":        {Tier: tiers.Heuristic, Variant: botarena.VariantNoBeneficialRows},
		"heuristic-norummagedraws":          {Tier: tiers.Heuristic, Variant: botarena.VariantNoRummageDraws},
		"heuristic-nopassingcontrol":        {Tier: tiers.Heuristic, Variant: botarena.VariantNoPassingControl},
		"heuristic-holdspendscolours":       {Tier: tiers.Heuristic, Variant: botarena.VariantHoldSpendsColours},
		"heuristic-rockwaitsforhold":        {Tier: tiers.Heuristic, Variant: botarena.VariantRockWaitsForHold},
		"heuristic-rockholdcount":           {Tier: tiers.Heuristic, Variant: botarena.VariantRockHoldCount},
		"heuristic-nosweeppassing":          {Tier: tiers.Heuristic, Variant: botarena.VariantNoSweepPassing},
		"heuristic-nopassingkeep":           {Tier: tiers.Heuristic, Variant: botarena.VariantNoPassingKeep},
		"heuristic-noadapt":                 {Tier: tiers.Heuristic, Variant: botarena.VariantNoAdapt},
		"heuristic-nonextlife":              {Tier: tiers.Heuristic, Variant: botarena.VariantNoNextLife},
		"heuristic-nofieldtutors":           {Tier: tiers.Heuristic, Variant: botarena.VariantNoFieldTutors},
		"heuristic-nofreechoicevalue":       {Tier: tiers.Heuristic, Variant: botarena.VariantNoFreeChoiceValue},
		"heuristic-nomassreturns":           {Tier: tiers.Heuristic, Variant: botarena.VariantNoMassReturns},
		"heuristic-walkersolo":              {Tier: tiers.Heuristic, Variant: botarena.VariantWalkerSolo},
		"heuristic-nospreadtriggers":        {Tier: tiers.Heuristic, Variant: botarena.VariantNoSpreadTriggers},
		"heuristic-noenterseen":             {Tier: tiers.Heuristic, Variant: botarena.VariantNoEnterSeen},
		"heuristic-notargetoutcomes":        {Tier: tiers.Heuristic, Variant: botarena.VariantNoTargetOutcomes},
		"heuristic-nokillmana":              {Tier: tiers.Heuristic, Variant: botarena.VariantNoKillMana},
		"heuristic-nosurplusrocks":          {Tier: tiers.Heuristic, Variant: botarena.VariantNoSurplusRocks},
		"heuristic-noidleequipment":         {Tier: tiers.Heuristic, Variant: botarena.VariantNoIdleEquipment},
		"heuristic-notaxrelief":             {Tier: tiers.Heuristic, Variant: botarena.VariantNoTaxRelief},
		"heuristic-noenteredcounters":       {Tier: tiers.Heuristic, Variant: botarena.VariantNoEnteredCounters},
		"heuristic-noattackpunishers":       {Tier: tiers.Heuristic, Variant: botarena.VariantNoAttackPunishers},
		"heuristic-nopunisherkill":          {Tier: tiers.Heuristic, Variant: botarena.VariantNoPunisherKill},
		"heuristic-nopickedremoval":         {Tier: tiers.Heuristic, Variant: botarena.VariantNoPickedRemoval},
		"heuristic-nosacrificepayoffs":      {Tier: tiers.Heuristic, Variant: botarena.VariantNoSacrificePayoffs},
		"heuristic-sisterreturnfree":        {Tier: tiers.Heuristic, Variant: botarena.VariantSisterReturnFree},
		"heuristic-nopressleader":           {Tier: tiers.Heuristic, Variant: botarena.VariantNoPressLeader},
		"heuristic-discardmissesgraveyard":  {Tier: tiers.Heuristic, Variant: botarena.VariantDiscardMissesGraveyard},
		"heuristic-nodrawpunishers":         {Tier: tiers.Heuristic, Variant: botarena.VariantNoDrawPunishers},
		"heuristic-nosacpunishers":          {Tier: tiers.Heuristic, Variant: botarena.VariantNoSacrificePunishers},
		"heuristic-nolifelinkdrain":         {Tier: tiers.Heuristic, Variant: botarena.VariantNoLifelinkDrain},
		"heuristic-noblockdrains":           {Tier: tiers.Heuristic, Variant: botarena.VariantNoBlockDrains},
		"heuristic-noblocktargetdrains":     {Tier: tiers.Heuristic, Variant: botarena.VariantNoBlockTargetDrains},
		"heuristic-noshrinkpicks":           {Tier: tiers.Heuristic, Variant: botarena.VariantNoShrinkPicks},
		"heuristic-notappicks":              {Tier: tiers.Heuristic, Variant: botarena.VariantNoTapPicks},
		"heuristic-landaurashare":           {Tier: tiers.Heuristic, Variant: botarena.VariantLandAuraShare},
		"heuristic-holdthroughcleanup":      {Tier: tiers.Heuristic, Variant: botarena.VariantHoldThroughCleanup},
		"heuristic-nokillmargin":            {Tier: tiers.Heuristic, Variant: botarena.VariantNoKillMargin},
		"heuristic-tutorweight1":            {Tier: tiers.Heuristic, Variant: botarena.VariantTutorWeight1},
		"heuristic-nountappicks":            {Tier: tiers.Heuristic, Variant: botarena.VariantNoUntapPicks},
		"heuristic-nopiles":                 {Tier: tiers.Heuristic, Variant: botarena.VariantNoPiles},
		"heuristic-nosurveil":               {Tier: tiers.Heuristic, Variant: botarena.VariantNoSurveil},
		"heuristic-nosacrificeloss":         {Tier: tiers.Heuristic, Variant: botarena.VariantNoSacrificeLoss},
		"heuristic-nodoomedlife":            {Tier: tiers.Heuristic, Variant: botarena.VariantNoDoomedLife},
		"heuristic-noscrysources":           {Tier: tiers.Heuristic, Variant: botarena.VariantNoScrySources},
		"heuristic-rockvetoed":              {Tier: tiers.Heuristic, Variant: botarena.VariantRockVetoed},
		"heuristic-noselection":             {Tier: tiers.Heuristic, Variant: botarena.VariantNoSelection},
		"heuristic-nochoicepicks":           {Tier: tiers.Heuristic, Variant: botarena.VariantNoChoicePicks},
		"heuristic-notaxbeforemain":         {Tier: tiers.Heuristic, Variant: botarena.VariantNoTaxBeforeMain},
		"heuristic-taxflat":                 {Tier: tiers.Heuristic, Variant: botarena.VariantTaxFlat},
		"heuristic-nolifelethal":            {Tier: tiers.Heuristic, Variant: botarena.VariantNoLifeLethal},
		"heuristic-noswinglethal":           {Tier: tiers.Heuristic, Variant: botarena.VariantNoSwingLethal},
		"heuristic-nocardtax":               {Tier: tiers.Heuristic, Variant: botarena.VariantNoCardTax},
		"heuristic-nodiscardsources":        {Tier: tiers.Heuristic, Variant: botarena.VariantNoDiscardSources},
		"heuristic-nothreatdamage":          {Tier: tiers.Heuristic, Variant: botarena.VariantNoThreatDamage},
		"heuristic-nocommanderfirst":        {Tier: tiers.Heuristic, Variant: botarena.VariantNoCommanderFirst},
		"heuristic-nocommanderrows":         {Tier: tiers.Heuristic, Variant: botarena.VariantNoCommanderRows},
		"heuristic-nogoddevotion":           {Tier: tiers.Heuristic, Variant: botarena.VariantNoGodDevotion},
		"heuristic-noblockcurve":            {Tier: tiers.Heuristic, Variant: botarena.VariantNoBlockCurve},
		"heuristic-nostrikeorder":           {Tier: tiers.Heuristic, Variant: botarena.VariantNoStrikeOrder},
		"heuristic-nogiftprice":             {Tier: tiers.Heuristic, Variant: botarena.VariantNoGiftPrice},
		"heuristic-racefreekills":           {Tier: tiers.Heuristic, Variant: botarena.VariantRaceFreeKills},
		"heuristic-racespendsfree":          {Tier: tiers.Heuristic, Variant: botarena.VariantRaceSpendsFree},
		"heuristic-pumpsearly":              {Tier: tiers.Heuristic, Variant: botarena.VariantPumpsEarly},
		"heuristic-blockbodies":             {Tier: tiers.Heuristic, Variant: botarena.VariantBlockBodies},
		"heuristic-attackblocked":           {Tier: tiers.Heuristic, Variant: botarena.VariantAttackBlocked},
		"heuristic-attacklocked":            {Tier: tiers.Heuristic, Variant: botarena.VariantAttackLocked},
		"heuristic-noblockersathome":        {Tier: tiers.Heuristic, Variant: botarena.VariantNoBlockersAtHome},
		"heuristic-lookahead":               {Tier: tiers.Heuristic, Variant: botarena.VariantLookahead},
		"heuristic-noplayerchoices":         {Tier: tiers.Heuristic, Variant: botarena.VariantNoPlayerChoices},
		"heuristic-nodrawcount":             {Tier: tiers.Heuristic, Variant: botarena.VariantNoDrawCount},
		"heuristic-freedraws":               {Tier: tiers.Heuristic, Variant: botarena.VariantFreeDraws},
		"heuristic-noengines":               {Tier: tiers.Heuristic, Variant: botarena.VariantNoEngines},
		"heuristic-noyield":                 {Tier: tiers.Heuristic, Variant: botarena.VariantNoYield},
		"heuristic-nofinishers":             {Tier: tiers.Heuristic, Variant: botarena.VariantNoFinishers},
		"heuristic-nodevotiondrains":        {Tier: tiers.Heuristic, Variant: botarena.VariantNoDevotionDrains},
		"heuristic-noamplifiers":            {Tier: tiers.Heuristic, Variant: botarena.VariantNoAmplifiers},
		"heuristic-nocantblock":             {Tier: tiers.Heuristic, Variant: botarena.VariantNoCantBlock},
		"heuristic-noblockerremoval":        {Tier: tiers.Heuristic, Variant: botarena.VariantNoBlockerRemoval},
		"heuristic-nofacedownblocker":       {Tier: tiers.Heuristic, Variant: botarena.VariantNoFaceDownBlocker},
		"heuristic-sweepfirst":              {Tier: tiers.Heuristic, Variant: botarena.VariantSweepFirst},
		"heuristic-nokillorder":             {Tier: tiers.Heuristic, Variant: botarena.VariantNoKillOrder},
		"heuristic-nodeadanyway":            {Tier: tiers.Heuristic, Variant: botarena.VariantNoDeadAnyway},
		"heuristic-nomenaceblocks":          {Tier: tiers.Heuristic, Variant: botarena.VariantNoMenaceBlocks},
		"heuristic-nopayoffmana":            {Tier: tiers.Heuristic, Variant: botarena.VariantNoPayoffMana},
		"heuristic-noownattackpumps":        {Tier: tiers.Heuristic, Variant: botarena.VariantNoOwnAttackPumps},
		"heuristic-noattackpings":           {Tier: tiers.Heuristic, Variant: botarena.VariantNoAttackPings},
		"heuristic-noselfattackdamage":      {Tier: tiers.Heuristic, Variant: botarena.VariantNoSelfAttackDamage},
		"heuristic-nocounteranthems":        {Tier: tiers.Heuristic, Variant: botarena.VariantNoCounterAnthems},
		"heuristic-nofirststrikecounters":   {Tier: tiers.Heuristic, Variant: botarena.VariantNoFirstStrikeCounters},
		"heuristic-nohalvinghits":           {Tier: tiers.Heuristic, Variant: botarena.VariantNoHalvingHits},
		"heuristic-chumpunderfog":           {Tier: tiers.Heuristic, Variant: botarena.VariantChumpUnderFog},
		"heuristic-fogignorescantcast":      {Tier: tiers.Heuristic, Variant: botarena.VariantFogIgnoresCantCast},
		"heuristic-blockonehit":             {Tier: tiers.Heuristic, Variant: botarena.VariantBlockOneHit},
		"heuristic-blockignorespoison":      {Tier: tiers.Heuristic, Variant: botarena.VariantBlockIgnoresPoison},
		"heuristic-blockexactkills":         {Tier: tiers.Heuristic, Variant: botarena.VariantBlockExactKills},
		"heuristic-blockspendsany":          {Tier: tiers.Heuristic, Variant: botarena.VariantBlockSpendsAny},
		"heuristic-blocktrickanyway":        {Tier: tiers.Heuristic, Variant: botarena.VariantBlockTrickAnyway},
		"heuristic-blockownamps":            {Tier: tiers.Heuristic, Variant: botarena.VariantBlockOwnAmps},
		"heuristic-blockfreegang":           {Tier: tiers.Heuristic, Variant: botarena.VariantBlockFreeGang},
		"heuristic-nosourcegrowth":          {Tier: tiers.Heuristic, Variant: botarena.VariantNoSourceGrowth},
		"heuristic-blockignoresselfsave":    {Tier: tiers.Heuristic, Variant: botarena.VariantBlockIgnoresSelfSave},
		"heuristic-fixedlife":               {Tier: tiers.Heuristic, Variant: botarena.VariantFixedLife},
		"heuristic-fixedreserve":            {Tier: tiers.Heuristic, Variant: botarena.VariantFixedReserve},
		"heuristic-fullaurahost":            {Tier: tiers.Heuristic, Variant: botarena.VariantFullAuraHost},
		"heuristic-blindtheircards":         {Tier: tiers.Heuristic, Variant: botarena.VariantBlindTheirCards},
		"heuristic-owedelsewhere":           {Tier: tiers.Heuristic, Variant: botarena.VariantOwedElsewhere},
		"heuristic-discardsheld":            {Tier: tiers.Heuristic, Variant: botarena.VariantDiscardsHeld},
		"heuristic-selftargetsac":           {Tier: tiers.Heuristic, Variant: botarena.VariantSelfTargetSac},
		"heuristic-pushbiggest":             {Tier: tiers.Heuristic, Variant: botarena.VariantPushBiggest},
		"heuristic-noholdremoval":           {Tier: tiers.Heuristic, Variant: botarena.VariantNoHoldRemoval},
		"heuristic-holdsonceoffered":        {Tier: tiers.Heuristic, Variant: botarena.VariantHoldsOnceOffered},
		"heuristic-chipopenings":            {Tier: tiers.Heuristic, Variant: botarena.VariantChipOpenings},
		"heuristic-leftoveranswers":         {Tier: tiers.Heuristic, Variant: botarena.VariantLeftoverAnswers},
		"heuristic-benefitthreats":          {Tier: tiers.Heuristic, Variant: botarena.VariantBenefitThreats},
		"heuristic-nobites":                 {Tier: tiers.Heuristic, Variant: botarena.VariantNoBites},
		"heuristic-landfalldecks":           {Tier: tiers.Heuristic, Variant: botarena.VariantLandfallDecks},
		"heuristic-searchdecks":             {Tier: tiers.Heuristic, Variant: botarena.VariantSearchDecks},
		"heuristic-earlydeaths":             {Tier: tiers.Heuristic, Variant: botarena.VariantEarlyDeaths},
		"heuristic-landoneturn":             {Tier: tiers.Heuristic, Variant: botarena.VariantLandOneTurn},
		"heuristic-nowide":                  {Tier: tiers.Heuristic, Variant: botarena.VariantNoWide},
		"heuristic-tappedfetch":             {Tier: tiers.Heuristic, Variant: botarena.VariantTappedFetch},
		"heuristic-searchlandflat":          {Tier: tiers.Heuristic, Variant: botarena.VariantSearchLandFlat},
		"heuristic-searchcolorsnow":         {Tier: tiers.Heuristic, Variant: botarena.VariantSearchColorsNow},
		"heuristic-searchcolorsum":          {Tier: tiers.Heuristic, Variant: botarena.VariantSearchColorSum},
		"heuristic-searchnextuntapped":      {Tier: tiers.Heuristic, Variant: botarena.VariantSearchNextUntapped},
		"heuristic-searchdestblind":         {Tier: tiers.Heuristic, Variant: botarena.VariantSearchDestBlind},
		"heuristic-searchnodrop":            {Tier: tiers.Heuristic, Variant: botarena.VariantSearchNoDrop},
		"heuristic-computedmanablind":       {Tier: tiers.Heuristic, Variant: botarena.VariantComputedManaBlind},
		"heuristic-landgiveupflat":          {Tier: tiers.Heuristic, Variant: botarena.VariantLandGiveUpFlat},
		"heuristic-searchlandfallblind":     {Tier: tiers.Heuristic, Variant: botarena.VariantSearchLandfallBlind},
		"heuristic-searchentryraw":          {Tier: tiers.Heuristic, Variant: botarena.VariantSearchEntryRaw},
		"heuristic-paysupkeep":              {Tier: tiers.Heuristic, Variant: botarena.VariantPaysUpkeep},
		"heuristic-emptyactivations":        {Tier: tiers.Heuristic, Variant: botarena.VariantEmptyActivations},
		"heuristic-copyemptyvat":            {Tier: tiers.Heuristic, Variant: botarena.VariantCopyEmptyVat},
		"heuristic-keepdoomedcounters":      {Tier: tiers.Heuristic, Variant: botarena.VariantKeepDoomedCounters},
		"heuristic-doomedreborn":            {Tier: tiers.Heuristic, Variant: botarena.VariantDoomedReborn},
		"heuristic-keepwipes":               {Tier: tiers.Heuristic, Variant: botarena.VariantKeepWipes},
		"heuristic-nowalkerattacks":         {Tier: tiers.Heuristic, Variant: botarena.VariantNoWalkerAttacks},
		"heuristic-hitblind":                {Tier: tiers.Heuristic, Variant: botarena.VariantHitBlind},
		"heuristic-nofreecounters":          {Tier: tiers.Heuristic, Variant: botarena.VariantNoFreeCounters},
		"heuristic-rowblocker":              {Tier: tiers.Heuristic, Variant: botarena.VariantRowBlocker},
		"heuristic-flattokens":              {Tier: tiers.Heuristic, Variant: botarena.VariantFlatTokens},
		"heuristic-modepumpflat":            {Tier: tiers.Heuristic, Variant: botarena.VariantModePumpFlat},
		"heuristic-dorksattack":             {Tier: tiers.Heuristic, Variant: botarena.VariantDorksAttack},
		"heuristic-saversattack":            {Tier: tiers.Heuristic, Variant: botarena.VariantSaversAttack},
		"heuristic-flatattachhosts":         {Tier: tiers.Heuristic, Variant: botarena.VariantFlatAttachHosts},
		"heuristic-noselfattacktokens":      {Tier: tiers.Heuristic, Variant: botarena.VariantNoSelfAttackTokens},
		"heuristic-noengines7":              {Tier: tiers.Heuristic, Variant: botarena.VariantNoEngines7},
		"heuristic-noengines8":              {Tier: tiers.Heuristic, Variant: botarena.VariantNoEngines8},
		"heuristic-noengines9":              {Tier: tiers.Heuristic, Variant: botarena.VariantNoEngines9},
		"heuristic-noanimateattacks":        {Tier: tiers.Heuristic, Variant: botarena.VariantNoAnimateAttacks},
		"heuristic-delveflat":               {Tier: tiers.Heuristic, Variant: botarena.VariantDelveFlat},
		"heuristic-noengines10":             {Tier: tiers.Heuristic, Variant: botarena.VariantNoEngines10},
		"heuristic-holdland":                {Tier: tiers.Heuristic, Variant: botarena.VariantHoldLand},
		"heuristic-xbeforeland":             {Tier: tiers.Heuristic, Variant: botarena.VariantXBeforeLand},
		"heuristic-landfallplain":           {Tier: tiers.Heuristic, Variant: botarena.VariantLandfallPlain},
		"heuristic-norampfirst":             {Tier: tiers.Heuristic, Variant: botarena.VariantNoRampFirst},
		"heuristic-landbeforepayoff":        {Tier: tiers.Heuristic, Variant: botarena.VariantLandBeforePayoff},
		"heuristic-oldpayofforder":          {Tier: tiers.Heuristic, Variant: botarena.VariantOldPayoffOrder},
		"heuristic-oldbottoms":              {Tier: tiers.Heuristic, Variant: botarena.VariantOldBottoms},
		"heuristic-floodbottoms":            {Tier: tiers.Heuristic, Variant: botarena.VariantFloodBottoms},
		"heuristic-rampnocover":             {Tier: tiers.Heuristic, Variant: botarena.VariantRampNoCover},
		"heuristic-rampflatfloor":           {Tier: tiers.Heuristic, Variant: botarena.VariantRampFlatFloor},
		"heuristic-shipfastmana":            {Tier: tiers.Heuristic, Variant: botarena.VariantShipFastMana},
		"heuristic-castbeforefetch":         {Tier: tiers.Heuristic, Variant: botarena.VariantCastBeforeFetch},
		"heuristic-lateidlerock":            {Tier: tiers.Heuristic, Variant: botarena.VariantLateIdleRock},
		"heuristic-keeponeshots":            {Tier: tiers.Heuristic, Variant: botarena.VariantKeepOneShots},
		"heuristic-noholdup":                {Tier: tiers.Heuristic, Variant: botarena.VariantNoHoldUp},
		"heuristic-noeotdraws":              {Tier: tiers.Heuristic, Variant: botarena.VariantNoEOTDraws},
		"heuristic-noflashhold":             {Tier: tiers.Heuristic, Variant: botarena.VariantNoFlashHold},
		"heuristic-noloyaltyeot":            {Tier: tiers.Heuristic, Variant: botarena.VariantNoLoyaltyEOT},
		"heuristic-removalonstack":          {Tier: tiers.Heuristic, Variant: botarena.VariantRemovalOnStack},
		"heuristic-nobasex":                 {Tier: tiers.Heuristic, Variant: botarena.VariantNoBaseX},
		"heuristic-nohandx":                 {Tier: tiers.Heuristic, Variant: botarena.VariantNoHandX},
		"heuristic-norowsacpayoffs":         {Tier: tiers.Heuristic, Variant: botarena.VariantNoRowSacPayoffs},
		"heuristic-nodiscardorder":          {Tier: tiers.Heuristic, Variant: botarena.VariantNoDiscardOrder},
		"heuristic-nokeepmana":              {Tier: tiers.Heuristic, Variant: botarena.VariantNoKeepMana},
		"heuristic-sinkonstack":             {Tier: tiers.Heuristic, Variant: botarena.VariantSinkOnStack},
		"heuristic-sinkspendsheld":          {Tier: tiers.Heuristic, Variant: botarena.VariantSinkSpendsHeld},
		"heuristic-freerowsinks":            {Tier: tiers.Heuristic, Variant: botarena.VariantFreeRowSinks},
		"heuristic-instantspendsheld":       {Tier: tiers.Heuristic, Variant: botarena.VariantInstantSpendsHeld},
		"heuristic-instantshrinksx":         {Tier: tiers.Heuristic, Variant: botarena.VariantInstantShrinksX},
		"heuristic-freespecials":            {Tier: tiers.Heuristic, Variant: botarena.VariantFreeSpecials},
		"heuristic-shieldlifeonly":          {Tier: tiers.Heuristic, Variant: botarena.VariantShieldLifeOnly},
		"heuristic-millsfree":               {Tier: tiers.Heuristic, Variant: botarena.VariantMillsFree},
		"heuristic-earlyfaceburn":           {Tier: tiers.Heuristic, Variant: botarena.VariantEarlyFaceBurn},
		"heuristic-lifeproxystack":          {Tier: tiers.Heuristic, Variant: botarena.VariantLifeProxyStack},
		"heuristic-threatenremoval":         {Tier: tiers.Heuristic, Variant: botarena.VariantThreatenRemoval},
		"heuristic-blindswap":               {Tier: tiers.Heuristic, Variant: botarena.VariantBlindSwap},
		"heuristic-idlefree":                {Tier: tiers.Heuristic, Variant: botarena.VariantIdleFree},
		"heuristic-noclampdraws":            {Tier: tiers.Heuristic, Variant: botarena.VariantNoClampDraws},
		"heuristic-tappedrocksac":           {Tier: tiers.Heuristic, Variant: botarena.VariantTappedRockSac},
		"heuristic-clampanyhost":            {Tier: tiers.Heuristic, Variant: botarena.VariantClampAnyHost},
		"heuristic-clampequipped":           {Tier: tiers.Heuristic, Variant: botarena.VariantClampEquipped},
		"heuristic-playerpickharm":          {Tier: tiers.Heuristic, Variant: botarena.VariantPlayerPickHarm},
		"heuristic-drawpickharm":            {Tier: tiers.Heuristic, Variant: botarena.VariantDrawPickHarm},
		"heuristic-foodlifenow":             {Tier: tiers.Heuristic, Variant: botarena.VariantFoodLifeNow},
		"heuristic-stealsdoomed":            {Tier: tiers.Heuristic, Variant: botarena.VariantStealsDoomed},
		"heuristic-owncastlifefree":         {Tier: tiers.Heuristic, Variant: botarena.VariantOwnCastLifeFree},
		"heuristic-preconrowsflat":          {Tier: tiers.Heuristic, Variant: botarena.VariantPreconRowsFlat},
		"heuristic-blindpicks":              {Tier: tiers.Heuristic, Variant: botarena.VariantBlindPicks},
		"heuristic-unusedrows":              {Tier: tiers.Heuristic, Variant: botarena.VariantUnusedRows},
		"heuristic-walkershareonly":         {Tier: tiers.Heuristic, Variant: botarena.VariantWalkerShareOnly},
		"heuristic-equipfollowsentry":       {Tier: tiers.Heuristic, Variant: botarena.VariantEquipFollowsEntry},
		"heuristic-doomedtapwaits":          {Tier: tiers.Heuristic, Variant: botarena.VariantDoomedTapWaits},
		"heuristic-deathtokensfree":         {Tier: tiers.Heuristic, Variant: botarena.VariantDeathTokensFree},
		"heuristic-clampdeathblind":         {Tier: tiers.Heuristic, Variant: botarena.VariantClampDeathBlind},
		"heuristic-blocksweepblind":         {Tier: tiers.Heuristic, Variant: botarena.VariantBlockSweepBlind},
		"heuristic-lostkeepscards":          {Tier: tiers.Heuristic, Variant: botarena.VariantLostKeepsCards},
		"heuristic-declinedrawsfree":        {Tier: tiers.Heuristic, Variant: botarena.VariantDeclineDrawsFree},
		"heuristic-walkerlandsflat":         {Tier: tiers.Heuristic, Variant: botarena.VariantWalkerLandsFlat},
		"heuristic-clamptempkept":           {Tier: tiers.Heuristic, Variant: botarena.VariantClampTempKept},
		"heuristic-clampwholeloss":          {Tier: tiers.Heuristic, Variant: botarena.VariantClampWholeLoss},
		"heuristic-clampdeathsfree":         {Tier: tiers.Heuristic, Variant: botarena.VariantClampDeathsFree},
		"heuristic-impulsenomana":           {Tier: tiers.Heuristic, Variant: botarena.VariantImpulseNoMana},
		"heuristic-librarypickflat":         {Tier: tiers.Heuristic, Variant: botarena.VariantLibraryPickFlat},
		"heuristic-tutorflat":               {Tier: tiers.Heuristic, Variant: botarena.VariantTutorFlat},
		"heuristic-lookpurposeflat":         {Tier: tiers.Heuristic, Variant: botarena.VariantLookPurposeFlat},
		"heuristic-entombbest":              {Tier: tiers.Heuristic, Variant: botarena.VariantEntombBest},
		"heuristic-bouncelandflat":          {Tier: tiers.Heuristic, Variant: botarena.VariantBounceLandFlat},
		"heuristic-manifestdiscards":        {Tier: tiers.Heuristic, Variant: botarena.VariantManifestDiscards},
		"heuristic-noreturnedcards":         {Tier: tiers.Heuristic, Variant: botarena.VariantNoReturnedCards},
		"heuristic-clockflat":               {Tier: tiers.Heuristic, Variant: botarena.VariantClockFlat},
		"heuristic-tokenengineflat":         {Tier: tiers.Heuristic, Variant: botarena.VariantTokenEngineFlat},
		"heuristic-copylandflat":            {Tier: tiers.Heuristic, Variant: botarena.VariantCopyLandFlat},
		"heuristic-giftatthreat":            {Tier: tiers.Heuristic, Variant: botarena.VariantGiftAtThreat},
		"heuristic-sylvanflat":              {Tier: tiers.Heuristic, Variant: botarena.VariantSylvanFlat},
		"heuristic-noattackersave":          {Tier: tiers.Heuristic, Variant: botarena.VariantNoAttackerSave},
		"heuristic-nofogsave":               {Tier: tiers.Heuristic, Variant: botarena.VariantNoFogSave},
		"heuristic-nolifesave":              {Tier: tiers.Heuristic, Variant: botarena.VariantNoLifeSave},
		"heuristic-noevasivesave":           {Tier: tiers.Heuristic, Variant: botarena.VariantNoEvasiveSave},
		"heuristic-nostacklifesave":         {Tier: tiers.Heuristic, Variant: botarena.VariantNoStackLifeSave},
		"heuristic-noidlecrew":              {Tier: tiers.Heuristic, Variant: botarena.VariantNoIdleCrew},
		"heuristic-nolandtempo":             {Tier: tiers.Heuristic, Variant: botarena.VariantNoLandTempo},
		"heuristic-keepscrewed":             {Tier: tiers.Heuristic, Variant: botarena.VariantKeepScrewed},
		"heuristic-keepflood":               {Tier: tiers.Heuristic, Variant: botarena.VariantKeepFlood},
		"heuristic-oldkeeps":                {Tier: tiers.Heuristic, Variant: botarena.VariantOldKeeps},
		"heuristic-shiptwolands":            {Tier: tiers.Heuristic, Variant: botarena.VariantShipTwoLands},
		"heuristic-nolandcolours":           {Tier: tiers.Heuristic, Variant: botarena.VariantNoLandColours},
		"heuristic-nocheckland":             {Tier: tiers.Heuristic, Variant: botarena.VariantNoCheckLand},
		"heuristic-shockfirst":              {Tier: tiers.Heuristic, Variant: botarena.VariantShockFirst},
		"heuristic-landspendoff":            {Tier: tiers.Heuristic, Variant: botarena.VariantLandSpendOff},
		"heuristic-nolandfacts":             {Tier: tiers.Heuristic, Variant: botarena.VariantNoLandFacts},
		"heuristic-powerunlockflat":         {Tier: tiers.Heuristic, Variant: botarena.VariantPowerUnlockFlat},
		"heuristic-landbeforebestpayoff":    {Tier: tiers.Heuristic, Variant: botarena.VariantLandBeforeBestPayoff},
		"heuristic-attacktokensflat":        {Tier: tiers.Heuristic, Variant: botarena.VariantAttackTokensFlat},
		"heuristic-nocommanderengine":       {Tier: tiers.Heuristic, Variant: botarena.VariantNoCommanderEngine},
		"heuristic-nocounteddrawslast":      {Tier: tiers.Heuristic, Variant: botarena.VariantNoCountedDrawsLast},
		"heuristic-nolandspendrocks":        {Tier: tiers.Heuristic, Variant: botarena.VariantNoLandSpendRocks},
		"heuristic-keeponeland":             {Tier: tiers.Heuristic, Variant: botarena.VariantKeepOneLand},
		"heuristic-nohandflashback":         {Tier: tiers.Heuristic, Variant: botarena.VariantNoHandFlashback},
		"heuristic-nohandrecast":            {Tier: tiers.Heuristic, Variant: botarena.VariantNoHandRecast},
		"heuristic-nobogdredge":             {Tier: tiers.Heuristic, Variant: botarena.VariantNoBogDredge},
		"heuristic-nokeepanswers":           {Tier: tiers.Heuristic, Variant: botarena.VariantNoKeepAnswers},
		"heuristic-nowipereserve":           {Tier: tiers.Heuristic, Variant: botarena.VariantNoWipeReserve},
		"heuristic-nocounterthreat":         {Tier: tiers.Heuristic, Variant: botarena.VariantNoCounterThreat},
		"heuristic-notriggerorder":          {Tier: tiers.Heuristic, Variant: botarena.VariantNoTriggerOrder},
		"heuristic-notriggertargets":        {Tier: tiers.Heuristic, Variant: botarena.VariantNoTriggerTargets},
		"heuristic-freexlife":               {Tier: tiers.Heuristic, Variant: botarena.VariantFreeXLife},
		"heuristic-freelife":                {Tier: tiers.Heuristic, Variant: botarena.VariantFreeLife},
		"heuristic-freeresolutionlife":      {Tier: tiers.Heuristic, Variant: botarena.VariantFreeResolutionLife},
		"heuristic-nofreebeforehold":        {Tier: tiers.Heuristic, Variant: botarena.VariantNoFreeBeforeHold},
		"heuristic-noenterremoval":          {Tier: tiers.Heuristic, Variant: botarena.VariantNoEnterRemoval},
		"heuristic-blindpunishers":          {Tier: tiers.Heuristic, Variant: botarena.VariantBlindPunishers},
		"heuristic-noactivatedpumps":        {Tier: tiers.Heuristic, Variant: botarena.VariantNoActivatedPumps},
		"heuristic-flatclasslevels":         {Tier: tiers.Heuristic, Variant: botarena.VariantFlatClassLevels},
		"heuristic-noclasseffects":          {Tier: tiers.Heuristic, Variant: botarena.VariantNoClassEffects},
		"heuristic-noclasscasts":            {Tier: tiers.Heuristic, Variant: botarena.VariantNoClassCasts},
		"heuristic-freedamage":              {Tier: tiers.Heuristic, Variant: botarena.VariantFreeDamage},
		"heuristic-nogrowth":                {Tier: tiers.Heuristic, Variant: botarena.VariantNoGrowth},
		"heuristic-noopposingyield":         {Tier: tiers.Heuristic, Variant: botarena.VariantNoOpposingYield},
		"heuristic-blockkillbody":           {Tier: tiers.Heuristic, Variant: botarena.VariantBlockKillBody},
		"heuristic-nodrawengines":           {Tier: tiers.Heuristic, Variant: botarena.VariantNoDrawEngines},
		"heuristic-keepdescent":             {Tier: tiers.Heuristic, Variant: botarena.VariantKeepDescent},
		"heuristic-noprotectionevasion":     {Tier: tiers.Heuristic, Variant: botarena.VariantNoProtectionEvasion},
		"heuristic-nolibraryclock":          {Tier: tiers.Heuristic, Variant: botarena.VariantNoLibraryClock},
		"heuristic-nopowersweeps":           {Tier: tiers.Heuristic, Variant: botarena.VariantNoPowerSweeps},
		"heuristic-nooneshotcasts":          {Tier: tiers.Heuristic, Variant: botarena.VariantNoOneShotCasts},
		"heuristic-walkermisuse":            {Tier: tiers.Heuristic, Variant: botarena.VariantWalkerMisuse},
		"heuristic-nocopies":                {Tier: tiers.Heuristic, Variant: botarena.VariantNoCopies},
		"heuristic-fullsurvive":             {Tier: tiers.Heuristic, Variant: botarena.VariantFullSurvive},
		"heuristic-flatchoices":             {Tier: tiers.Heuristic, Variant: botarena.VariantFlatChoices},
		"heuristic-landtypefirst":           {Tier: tiers.Heuristic, Variant: botarena.VariantLandTypeFirst},
		"heuristic-noblockgrowth":           {Tier: tiers.Heuristic, Variant: botarena.VariantNoBlockGrowth},
		"heuristic-flatdefenders":           {Tier: tiers.Heuristic, Variant: botarena.VariantFlatDefenders},
		"heuristic-ignoreward":              {Tier: tiers.Heuristic, Variant: botarena.VariantIgnoreWard},
		"heuristic-wardfloor":               {Tier: tiers.Heuristic, Variant: botarena.VariantWardFloor},
		"heuristic-pureshields":             {Tier: tiers.Heuristic, Variant: botarena.VariantPureShields},
		"heuristic-blindfacedownward":       {Tier: tiers.Heuristic, Variant: botarena.VariantBlindFaceDownWard},
		"heuristic-flatownpicks":            {Tier: tiers.Heuristic, Variant: botarena.VariantFlatOwnPicks},
		"heuristic-ownseatfirst":            {Tier: tiers.Heuristic, Variant: botarena.VariantOwnSeatFirst},
		"heuristic-baremodes":               {Tier: tiers.Heuristic, Variant: botarena.VariantBareModes},
		"heuristic-noexiledsacrifice":       {Tier: tiers.Heuristic, Variant: botarena.VariantNoExiledSacrifice},
		"heuristic-noexiledtriggers":        {Tier: tiers.Heuristic, Variant: botarena.VariantNoExiledTriggers},
		"heuristic-nopingprice":             {Tier: tiers.Heuristic, Variant: botarena.VariantNoPingPrice},
		"heuristic-nosaddleattacks":         {Tier: tiers.Heuristic, Variant: botarena.VariantNoSaddleAttacks},
		"heuristic-noblocksaves":            {Tier: tiers.Heuristic, Variant: botarena.VariantNoBlockSaves},
		"heuristic-nodrawladder":            {Tier: tiers.Heuristic, Variant: botarena.VariantNoDrawLadder},
		"heuristic-noeotdrawroom":           {Tier: tiers.Heuristic, Variant: botarena.VariantNoEOTDrawRoom},
		"heuristic-noattackbouncehold":      {Tier: tiers.Heuristic, Variant: botarena.VariantNoAttackBounceHold},
		"heuristic-nokillguard":             {Tier: tiers.Heuristic, Variant: botarena.VariantNoKillGuard},
		"heuristic-nolifeguard":             {Tier: tiers.Heuristic, Variant: botarena.VariantNoLifeGuard},
		"heuristic-noedictengines":          {Tier: tiers.Heuristic, Variant: botarena.VariantNoEdictEngines},
		"heuristic-pumpcountersflat":        {Tier: tiers.Heuristic, Variant: botarena.VariantPumpCountersFlat},
		"heuristic-nosalvage":               {Tier: tiers.Heuristic, Variant: botarena.VariantNoSalvage},
		"heuristic-salvageoveranswer":       {Tier: tiers.Heuristic, Variant: botarena.VariantSalvageOverAnswer},
		"heuristic-rocksnoland":             {Tier: tiers.Heuristic, Variant: botarena.VariantRocksNoLand},
		"heuristic-noopenfree":              {Tier: tiers.Heuristic, Variant: botarena.VariantNoOpenFree},
		"heuristic-nobounceoff":             {Tier: tiers.Heuristic, Variant: botarena.VariantNoBounceOff},
		"heuristic-crownblind":              {Tier: tiers.Heuristic, Variant: botarena.VariantCrownBlind},
		"heuristic-crownunguarded":          {Tier: tiers.Heuristic, Variant: botarena.VariantCrownUnguarded},
		"heuristic-instantcounterbar":       {Tier: tiers.Heuristic, Variant: botarena.VariantInstantCounterBar},
		"heuristic-noninjutsu":              {Tier: tiers.Heuristic, Variant: botarena.VariantNoNinjutsu},
		"heuristic-flatgraveyard":           {Tier: tiers.Heuristic, Variant: botarena.VariantFlatGraveyard},
		"heuristic-nofreefaceup":            {Tier: tiers.Heuristic, Variant: botarena.VariantNoFreeFaceUp},
		"heuristic-flatredirects":           {Tier: tiers.Heuristic, Variant: botarena.VariantFlatRedirects},
		"heuristic-noplayfree":              {Tier: tiers.Heuristic, Variant: botarena.VariantNoPlayFree},
		"heuristic-hideawaysearch":          {Tier: tiers.Heuristic, Variant: botarena.VariantHideawaySearch},
		"heuristic-exileputflat":            {Tier: tiers.Heuristic, Variant: botarena.VariantExilePutFlat},
		"heuristic-freefights":              {Tier: tiers.Heuristic, Variant: botarena.VariantFreeFights},
		"heuristic-idlefreevalue":           {Tier: tiers.Heuristic, Variant: botarena.VariantIdleFreeValue},
		"heuristic-foreignexileflat":        {Tier: tiers.Heuristic, Variant: botarena.VariantForeignExileFlat},
		"heuristic-convertflat":             {Tier: tiers.Heuristic, Variant: botarena.VariantConvertFlat},
		"heuristic-filterlandsnone":         {Tier: tiers.Heuristic, Variant: botarena.VariantFilterLandsNone},
		"heuristic-pingsspendbody":          {Tier: tiers.Heuristic, Variant: botarena.VariantPingsSpendBody},
		"heuristic-copypickflat":            {Tier: tiers.Heuristic, Variant: botarena.VariantCopyPickFlat},
		"heuristic-walkerkillnet":           {Tier: tiers.Heuristic, Variant: botarena.VariantWalkerKillNet},
		"heuristic-switchpickflat":          {Tier: tiers.Heuristic, Variant: botarena.VariantSwitchPickFlat},
		"heuristic-impulsepickraw":          {Tier: tiers.Heuristic, Variant: botarena.VariantImpulsePickRaw},
		"heuristic-activatenow":             {Tier: tiers.Heuristic, Variant: botarena.VariantActivateNow},
		"heuristic-modebulletsblind":        {Tier: tiers.Heuristic, Variant: botarena.VariantModeBulletsBlind},
		"heuristic-tapkeepsattacker":        {Tier: tiers.Heuristic, Variant: botarena.VariantTapKeepsAttacker},
		"heuristic-destroyanotherflat":      {Tier: tiers.Heuristic, Variant: botarena.VariantDestroyAnotherFlat},
		"heuristic-sacpickflat":             {Tier: tiers.Heuristic, Variant: botarena.VariantSacPickFlat},
		"heuristic-sacengineflat":           {Tier: tiers.Heuristic, Variant: botarena.VariantSacEngineFlat},
		"heuristic-leftovertreasures":       {Tier: tiers.Heuristic, Variant: botarena.VariantLeftoverTreasures},
		"heuristic-targetloops":             {Tier: tiers.Heuristic, Variant: botarena.VariantTargetLoops},
		"heuristic-sparerockcapped":         {Tier: tiers.Heuristic, Variant: botarena.VariantSpareRockCapped},
		"heuristic-reservebyattackers":      {Tier: tiers.Heuristic, Variant: botarena.VariantReserveByAttackers},
		"heuristic-restackgrants":           {Tier: tiers.Heuristic, Variant: botarena.VariantReStackGrants},
		"heuristic-paysfromtarget":          {Tier: tiers.Heuristic, Variant: botarena.VariantPaysFromTarget},
		"heuristic-ownremovalflat":          {Tier: tiers.Heuristic, Variant: botarena.VariantOwnRemovalFlat},
		"heuristic-castignoresward":         {Tier: tiers.Heuristic, Variant: botarena.VariantCastIgnoresWard},
		"heuristic-ownfightflat":            {Tier: tiers.Heuristic, Variant: botarena.VariantOwnFightFlat},
		"heuristic-enrageunread":            {Tier: tiers.Heuristic, Variant: botarena.VariantEnrageUnread},
		"heuristic-ownflickerflat":          {Tier: tiers.Heuristic, Variant: botarena.VariantOwnFlickerFlat},
		"heuristic-idlekeywordgrant":        {Tier: tiers.Heuristic, Variant: botarena.VariantIdleKeywordGrant},
		"heuristic-sparerockdearest":        {Tier: tiers.Heuristic, Variant: botarena.VariantSpareRockDearest},
		"heuristic-handrockanycast":         {Tier: tiers.Heuristic, Variant: botarena.VariantHandRockAnyCast},
		"heuristic-crackanswers":            {Tier: tiers.Heuristic, Variant: botarena.VariantCrackAnswers},
		"heuristic-noblockershields":        {Tier: tiers.Heuristic, Variant: botarena.VariantNoBlockerShields},
		"heuristic-attackbouncelethal":      {Tier: tiers.Heuristic, Variant: botarena.VariantAttackBounceLethal},
		"heuristic-copyzerobody":            {Tier: tiers.Heuristic, Variant: botarena.VariantCopyZeroBody},
		"heuristic-landlesscasts":           {Tier: tiers.Heuristic, Variant: botarena.VariantLandlessCasts},
		"heuristic-treasurekeptfromramp":    {Tier: tiers.Heuristic, Variant: botarena.VariantTreasureKeptFromRamp},
		"heuristic-rampsacscreatures":       {Tier: tiers.Heuristic, Variant: botarena.VariantRampSacsCreatures},
		"heuristic-flatprecons3":            {Tier: tiers.Heuristic, Variant: botarena.VariantFlatPrecons3},
		"heuristic-freegrantedsacrifice":    {Tier: tiers.Heuristic, Variant: botarena.VariantFreeGrantedSacrifice},
		"heuristic-castninjas":              {Tier: tiers.Heuristic, Variant: botarena.VariantCastNinjas},
		"heuristic-ninjutsubar":             {Tier: tiers.Heuristic, Variant: botarena.VariantNinjutsuBar},
		"heuristic-noeotedge":               {Tier: tiers.Heuristic, Variant: botarena.VariantNoEOTEdge},
		"heuristic-castonownstack":          {Tier: tiers.Heuristic, Variant: botarena.VariantCastOnOwnStack},
		"heuristic-castonownfetch":          {Tier: tiers.Heuristic, Variant: botarena.VariantCastOnOwnFetch},
		"heuristic-undeclaredcounters":      {Tier: tiers.Heuristic, Variant: botarena.VariantUndeclaredCounters},
		"heuristic-landpickcreatures":       {Tier: tiers.Heuristic, Variant: botarena.VariantLandPickCreatures},
		"heuristic-restun":                  {Tier: tiers.Heuristic, Variant: botarena.VariantRestun},
		"heuristic-nocopyretargets":         {Tier: tiers.Heuristic, Variant: botarena.VariantNoCopyRetargets},
		"heuristic-killfreetax":             {Tier: tiers.Heuristic, Variant: botarena.VariantKillFreeTax},
		"heuristic-spendsbeforetax":         {Tier: tiers.Heuristic, Variant: botarena.VariantSpendsBeforeTax},
		"heuristic-spendsbeforeswing":       {Tier: tiers.Heuristic, Variant: botarena.VariantSpendsBeforeSwing},
		"heuristic-sweepsfreesaves":         {Tier: tiers.Heuristic, Variant: botarena.VariantSweepsFreeSaves},
		"heuristic-drawspastnextturn":       {Tier: tiers.Heuristic, Variant: botarena.VariantDrawsPastNextTurn},
		"heuristic-hastestays":              {Tier: tiers.Heuristic, Variant: botarena.VariantHasteStays},
		"heuristic-hastecommanderflat":      {Tier: tiers.Heuristic, Variant: botarena.VariantHasteCommanderFlat},
		"heuristic-noshrinkdeaths":          {Tier: tiers.Heuristic, Variant: botarena.VariantNoShrinkDeaths},
		"heuristic-hastemovefree":           {Tier: tiers.Heuristic, Variant: botarena.VariantHasteMoveFree},
		"heuristic-nocombatdoom":            {Tier: tiers.Heuristic, Variant: botarena.VariantNoCombatDoom},
		"heuristic-doomblockers":            {Tier: tiers.Heuristic, Variant: botarena.VariantDoomBlockers},
		"heuristic-wholesagas":              {Tier: tiers.Heuristic, Variant: botarena.VariantWholeSagas},
		"heuristic-drawspasthorizon":        {Tier: tiers.Heuristic, Variant: botarena.VariantDrawsPastHorizon},
		"heuristic-exileplaysflat":          {Tier: tiers.Heuristic, Variant: botarena.VariantExilePlaysFlat},
		"heuristic-killwipefirst":           {Tier: tiers.Heuristic, Variant: botarena.VariantKillWipeFirst},
		"heuristic-krasisbody":              {Tier: tiers.Heuristic, Variant: botarena.VariantKrasisBody},
		"heuristic-flatleaderboost":         {Tier: tiers.Heuristic, Variant: botarena.VariantFlatLeaderBoost},
		"heuristic-nolordanthems":           {Tier: tiers.Heuristic, Variant: botarena.VariantNoLordAnthems},
		"heuristic-castmvflat":              {Tier: tiers.Heuristic, Variant: botarena.VariantCastMVFlat},
		"heuristic-notieboost":              {Tier: tiers.Heuristic, Variant: botarena.VariantNoTieBoost},
		"heuristic-landuntapsasremoval":     {Tier: tiers.Heuristic, Variant: botarena.VariantLandUntapsAsRemoval},
		"heuristic-nolandrefunds":           {Tier: tiers.Heuristic, Variant: botarena.VariantNoLandRefunds},
		"heuristic-nopayoffengines":         {Tier: tiers.Heuristic, Variant: botarena.VariantNoPayoffEngines},
		"heuristic-commandercap":            {Tier: tiers.Heuristic, Variant: botarena.VariantCommanderCap},
		"heuristic-counteroffersfree":       {Tier: tiers.Heuristic, Variant: botarena.VariantCounterOffersFree},
		"heuristic-grantsanywhere":          {Tier: tiers.Heuristic, Variant: botarena.VariantGrantsAnywhere},
		"heuristic-flatcounters":            {Tier: tiers.Heuristic, Variant: botarena.VariantFlatCounters},
		"heuristic-upkeepactivations":       {Tier: tiers.Heuristic, Variant: botarena.VariantUpkeepActivations},
		"heuristic-answerstriggers":         {Tier: tiers.Heuristic, Variant: botarena.VariantAnswersTriggers},
		"heuristic-nostacksweeps":           {Tier: tiers.Heuristic, Variant: botarena.VariantNoStackSweeps},
		"heuristic-noopponentamps":          {Tier: tiers.Heuristic, Variant: botarena.VariantNoOpponentAmps},
		"heuristic-noreanimateblocker":      {Tier: tiers.Heuristic, Variant: botarena.VariantNoReanimateBlocker},
		"heuristic-auraasbody":              {Tier: tiers.Heuristic, Variant: botarena.VariantAuraAsBody},
		"heuristic-nosweepplan":             {Tier: tiers.Heuristic, Variant: botarena.VariantNoSweepPlan},
		"heuristic-rampbeforesweep":         {Tier: tiers.Heuristic, Variant: botarena.VariantRampBeforeSweep},
		"heuristic-singletargets":           {Tier: tiers.Heuristic, Variant: botarena.VariantSingleTargets},
		"heuristic-nosweepdrains":           {Tier: tiers.Heuristic, Variant: botarena.VariantNoSweepDrains},
		"heuristic-nosweepcounts":           {Tier: tiers.Heuristic, Variant: botarena.VariantNoSweepCounts},
		"heuristic-noattackpumps":           {Tier: tiers.Heuristic, Variant: botarena.VariantNoAttackPumps},
		"heuristic-nocrackbacktrample":      {Tier: tiers.Heuristic, Variant: botarena.VariantNoCrackBackTrample},
		"heuristic-blindgoad":               {Tier: tiers.Heuristic, Variant: botarena.VariantBlindGoad},
		"heuristic-regoad":                  {Tier: tiers.Heuristic, Variant: botarena.VariantReGoad},
		"heuristic-nonextkill":              {Tier: tiers.Heuristic, Variant: botarena.VariantNoNextKill},
		"heuristic-racefocusfirst":          {Tier: tiers.Heuristic, Variant: botarena.VariantRaceFocusFirst},
		"heuristic-flatfocus":               {Tier: tiers.Heuristic, Variant: botarena.VariantFlatFocus},
		"heuristic-nofreeblocks":            {Tier: tiers.Heuristic, Variant: botarena.VariantNoFreeBlocks},
		"heuristic-nodeathattacks":          {Tier: tiers.Heuristic, Variant: botarena.VariantNoDeathAttacks},
		"heuristic-notokentrades":           {Tier: tiers.Heuristic, Variant: botarena.VariantNoTokenTrades},
		"heuristic-attritionfocus":          {Tier: tiers.Heuristic, Variant: botarena.VariantAttritionFocus},
		"heuristic-noround6attacks":         {Tier: tiers.Heuristic, Variant: botarena.VariantNoRound6Attacks},
		"heuristic-noleftoverdiscards":      {Tier: tiers.Heuristic, Variant: botarena.VariantNoLeftoverDiscards},
		"heuristic-reshield":                {Tier: tiers.Heuristic, Variant: botarena.VariantReshield},
		"heuristic-fuelprintedonly":         {Tier: tiers.Heuristic, Variant: botarena.VariantFuelPrintedOnly},
		"heuristic-counterbodyonly":         {Tier: tiers.Heuristic, Variant: botarena.VariantCounterBodyOnly},
		"heuristic-foodlifeblind":           {Tier: tiers.Heuristic, Variant: botarena.VariantFoodLifeBlind},
		"heuristic-chumpovertrade":          {Tier: tiers.Heuristic, Variant: botarena.VariantChumpOverTrade},
		"heuristic-sacgrantblind":           {Tier: tiers.Heuristic, Variant: botarena.VariantSacGrantBlind},
		"heuristic-attackersweepblind":      {Tier: tiers.Heuristic, Variant: botarena.VariantAttackerSweepBlind},
		"heuristic-lowlifepickblind":        {Tier: tiers.Heuristic, Variant: botarena.VariantLowLifePickBlind},
		"heuristic-overkilluncapped":        {Tier: tiers.Heuristic, Variant: botarena.VariantOverkillUncapped},
		"heuristic-opptopflat":              {Tier: tiers.Heuristic, Variant: botarena.VariantOppTopFlat},
		"heuristic-lookattopflat":           {Tier: tiers.Heuristic, Variant: botarena.VariantLookAtTopFlat},
		"heuristic-countersummaryblind":     {Tier: tiers.Heuristic, Variant: botarena.VariantCounterSummaryBlind},
		"heuristic-countereachblind":        {Tier: tiers.Heuristic, Variant: botarena.VariantCounterEachBlind},
		"heuristic-becomecopyflat":          {Tier: tiers.Heuristic, Variant: botarena.VariantBecomeCopyFlat},
		"heuristic-mvanimateflat":           {Tier: tiers.Heuristic, Variant: botarena.VariantMVAnimateFlat},
		"heuristic-putzerobody":             {Tier: tiers.Heuristic, Variant: botarena.VariantPutZeroBody},
		"heuristic-noshroudwindow":          {Tier: tiers.Heuristic, Variant: botarena.VariantNoShroudWindow},
		"heuristic-equipleavesfresh":        {Tier: tiers.Heuristic, Variant: botarena.VariantEquipLeavesFresh},
		"heuristic-ninjaholdopen":           {Tier: tiers.Heuristic, Variant: botarena.VariantNinjaHoldOpen},
		"heuristic-destroyreadscost":        {Tier: tiers.Heuristic, Variant: botarena.VariantDestroyReadsCost},
		"heuristic-freecreaturesac":         {Tier: tiers.Heuristic, Variant: botarena.VariantFreeCreatureSac},
		"heuristic-preventshieldharm":       {Tier: tiers.Heuristic, Variant: botarena.VariantPreventShieldHarm},
		"heuristic-freeexileself":           {Tier: tiers.Heuristic, Variant: botarena.VariantFreeExileSelf},
		"heuristic-counterbulletflat":       {Tier: tiers.Heuristic, Variant: botarena.VariantCounterBulletFlat},
		"heuristic-clamptokenbody":          {Tier: tiers.Heuristic, Variant: botarena.VariantClampTokenBody},
		"heuristic-playerbulletdamage":      {Tier: tiers.Heuristic, Variant: botarena.VariantPlayerBulletDamage},
		"heuristic-tapxflat":                {Tier: tiers.Heuristic, Variant: botarena.VariantTapXFlat},
		"heuristic-shockpaysblind":          {Tier: tiers.Heuristic, Variant: botarena.VariantShockPaysBlind},
		"heuristic-replacementlisted":       {Tier: tiers.Heuristic, Variant: botarena.VariantReplacementListed},
		"heuristic-keeponeflat":             {Tier: tiers.Heuristic, Variant: botarena.VariantKeepOneFlat},
		"heuristic-equipascreature":         {Tier: tiers.Heuristic, Variant: botarena.VariantEquipAsCreature},
		"heuristic-racekeepsextras":         {Tier: tiers.Heuristic, Variant: botarena.VariantRaceKeepsExtras},
		"heuristic-zeroxdamage":             {Tier: tiers.Heuristic, Variant: botarena.VariantZeroXDamage},
		"heuristic-doomedcastbody":          {Tier: tiers.Heuristic, Variant: botarena.VariantDoomedCastBody},
		"heuristic-untapuntapped":           {Tier: tiers.Heuristic, Variant: botarena.VariantUntapUntapped},
		"heuristic-countpickflat":           {Tier: tiers.Heuristic, Variant: botarena.VariantCountPickFlat},
		"heuristic-modepickdamage":          {Tier: tiers.Heuristic, Variant: botarena.VariantModePickDamage},
		"heuristic-payuntapped":             {Tier: tiers.Heuristic, Variant: botarena.VariantPayUntapped},
		"heuristic-strandpick":              {Tier: tiers.Heuristic, Variant: botarena.VariantStrandPick},
		"heuristic-idlecostskept":           {Tier: tiers.Heuristic, Variant: botarena.VariantIdleCostsKept},
		"heuristic-fightbulletflat":         {Tier: tiers.Heuristic, Variant: botarena.VariantFightBulletFlat},
		"heuristic-putlandshare":            {Tier: tiers.Heuristic, Variant: botarena.VariantPutLandShare},
		"heuristic-topuncastable":           {Tier: tiers.Heuristic, Variant: botarena.VariantTopUncastable},
		"heuristic-landbeforediscard":       {Tier: tiers.Heuristic, Variant: botarena.VariantLandBeforeDiscard},
		"heuristic-oldlandchoice":           {Tier: tiers.Heuristic, Variant: botarena.VariantOldLandChoice},
		"heuristic-nodraingain":             {Tier: tiers.Heuristic, Variant: botarena.VariantNoDrainGain},
		"heuristic-freereturnlife":          {Tier: tiers.Heuristic, Variant: botarena.VariantFreeReturnLife},
		"heuristic-takesreanimationtarget":  {Tier: tiers.Heuristic, Variant: botarena.VariantTakesReanimationTarget},
		"heuristic-noreturnaftermath":       {Tier: tiers.Heuristic, Variant: botarena.VariantNoReturnAftermath},
		"heuristic-specialoverramp":         {Tier: tiers.Heuristic, Variant: botarena.VariantSpecialOverRamp},
		"heuristic-clashtop":                {Tier: tiers.Heuristic, Variant: botarena.VariantClashTop},
		"heuristic-destroyrestnone":         {Tier: tiers.Heuristic, Variant: botarena.VariantDestroyRestNone},
		"heuristic-rockfundsnothing":        {Tier: tiers.Heuristic, Variant: botarena.VariantRockFundsNothing},
		"heuristic-racekeepsforcers":        {Tier: tiers.Heuristic, Variant: botarena.VariantRaceKeepsForcers},
	} {
		got, err := botarena.ParseContestant(in)
		if err != nil {
			t.Fatalf("ParseContestant(%q): %v", in, err)
		}
		if got != want {
			t.Errorf("ParseContestant(%q) = %+v, want %+v", in, got, want)
		}
		if got.Contestant() != in || got.Label() != in {
			t.Errorf("%q round-trips as contestant %q, label %q", in, got.Contestant(), got.Label())
		}
		// #4978: a contestant that parses is one Validate seats.
		if err := (botarena.Config{Seats: []botarena.SeatSpec{got, {Tier: tiers.Heuristic}}, Games: 1}).Validate(); err != nil {
			t.Errorf("%q parses but Validate refuses it: %v", in, err)
		}
	}
	_, err := botarena.ParseContestant("assisted-baseline")
	if err == nil || !strings.Contains(err.Error(), "heuristic-baseline") {
		t.Errorf("an unknown contestant was accepted, or the error does not name the arena-only one: %v", err)
	}
}

// heuristic-baseline is an ARENA name, not a tier: tiers.Parse, which
// the lobby and GET /bot/options read, must not know it.
func TestBaselineIsNotATier(t *testing.T) {
	for _, name := range []string{botarena.RampCurveContestant,
		botarena.BaselineContestant, botarena.NoPlanContestant, botarena.NoTemporaryContestant, botarena.NoGrantsContestant, botarena.NoIdleAnswersContestant, botarena.NoReconfigureContestant, botarena.NoOutnumberContestant, botarena.NoLandOrderContestant, botarena.NoEntryCountersContestant, botarena.NoModePicksContestant, botarena.SpareTokensContestant, botarena.NoRidersContestant,
		botarena.NoStackDoomContestant, botarena.NoIdlePumpsContestant, botarena.NoUtilityBodiesContestant} {
		if _, err := tiers.Parse(name); err == nil {
			t.Fatalf("tiers.Parse accepts %q; it would be offered in the lobby", name)
		}
		for _, tier := range tiers.All() {
			if string(tier) == name {
				t.Fatalf("tiers.All lists %q", tier)
			}
		}
	}
}

func TestValidateRefusesAVariantOfTheWrongTier(t *testing.T) {
	cfg := botarena.Config{
		Seats: []botarena.SeatSpec{{Tier: tiers.Random, Variant: botarena.VariantBaseline}, {Tier: tiers.Heuristic}},
		Games: 1,
	}
	if err := cfg.Validate(); err == nil {
		t.Error("a random-baseline seat was accepted")
	}
	cfg.Seats[0] = botarena.SeatSpec{Tier: tiers.Heuristic, Variant: "frozen"}
	if err := cfg.Validate(); err == nil {
		t.Error("an unknown variant was accepted")
	}
	cfg.Seats[0] = botarena.SeatSpec{Tier: tiers.Heuristic, Variant: botarena.VariantBaseline}
	if err := cfg.Validate(); err != nil {
		t.Errorf("heuristic-baseline refused: %v", err)
	}
}

// A short real run fills the per-contestant Play table and the Cards
// section, in the Summary and in the Markdown.
func TestRunReportsContestantsAndCards(t *testing.T) {
	cfg := botarena.Config{
		Seats: []botarena.SeatSpec{
			{Tier: tiers.Heuristic},
			{Tier: tiers.Heuristic, Variant: botarena.VariantBaseline},
		},
		Games: 2, Seed: 66, TurnBudget: 5, Wall: 2 * time.Minute, Lockstep: true, Rotate: true,
	}
	sum, err := botarena.Run(context.Background(), cfg, nil)
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if len(sum.PerContestant) != 2 {
		t.Fatalf("PerContestant has %d rows, want 2: %+v", len(sum.PerContestant), sum.PerContestant)
	}
	for _, row := range sum.PerContestant {
		pol := sum.PerPolicy[row.Policy]
		if pol == nil {
			t.Fatalf("contestant %q has no per-policy row", row.Policy)
		}
		// One deck per policy here, so the two tables agree.
		if row.Games != pol.Games || row.Wins != pol.Wins || row.Decided != pol.Decided {
			t.Errorf("%s: contestant row %+v disagrees with policy row %+v", row.Policy, row, pol)
		}
	}
	if len(sum.Cards) != 2 {
		t.Fatalf("Cards has %d contestants, want 2", len(sum.Cards))
	}
	casts := 0
	for _, cc := range sum.Cards {
		if cc.SeatGames != 2 {
			t.Errorf("%s played %d seat-games, want 2", cc.Contestant(), cc.SeatGames)
		}
		for _, c := range cc.Cards {
			if c.Taken > c.Windows || c.GamesUsed > c.GamesOffered || c.GamesOffered > cc.SeatGames {
				t.Errorf("%s: impossible tally %+v", cc.Contestant(), c)
			}
			if c.Action == botarena.ActionCast {
				casts += c.Taken
			}
		}
	}
	if casts == 0 {
		t.Error("five turns of the battle deck cast nothing, or the Cards section did not see it")
	}
	for _, row := range sum.PerContestant {
		tm := row.TurnMana
		if tm.Turns == 0 || tm.Stranded > tm.Idle || tm.Idle > tm.Turns {
			t.Errorf("%s: impossible or empty turn-mana tally %+v", row.Policy, tm)
		}
		// ADR 0136 PR 4: a plan miss is a checked window, and a checked
		// window follows a planned one.
		if tm.Misses > tm.Checked || tm.Checked > tm.Planned {
			t.Errorf("%s: impossible plan numbers: %+v", row.Policy, tm)
		}
	}
	md := sum.Markdown()
	for _, want := range []string{"### Play by contestant", "### Cards", "#### Acceptance-bar cards", "| A3 | Sol Ring |", "not offered", "### Turn mana (ADR 0136 §8)"} {
		if !strings.Contains(md, want) {
			t.Errorf("Markdown() is missing %q:\n%s", want, md)
		}
	}
}
