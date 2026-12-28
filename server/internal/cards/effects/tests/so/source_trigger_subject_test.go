package testsso

import (
	"go/ast"
	"regexp"
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
)

// source_trigger_subject_test.go is the scan for "that creature", "it" and
// "that permanent" in a triggered ability: the permanent the triggering
// event names. Once it leaves the battlefield and comes back it is a new
// object, and the ability can no longer find it (CR 400.7). The guarded
// primitives ask that themselves for the event's card (Context.
// guardsSourceObject, ADR 0018 Decision 17 as amended). The scan finds the
// acts that get round them: an engine call made directly, damage, an ID
// carried to a later ability or read in a Match, and the event's Source or
// Target, for which a trigger records no object.
//
// To fix a hit, act through a guarded primitive on Trigger.Event.CardID, or
// ask TriggeringPermanentHere or ctx.TriggerSubjectHere first.

// Why an act on the event's subject needs no question. An entry has been
// read against the printed card.
const (
	thePlayer        = "the subject is a player"
	theCardElsewhere = "the text follows the card into another zone (CR 400.7e, 603.6c), and the act reaches it only there"
	theEventsCard    = "this event names the same permanent as its card, so the primitive asks"
)

var subjectChecked = map[string]string{
	"avacyn_angel_of_horror.go:avacynScheduleReturn ScheduleDelayedTrigger.Cards":                                 theCardElsewhere,
	"beastmasters_magemark.go:init BoostUntilEOT of Event.Source/Target":                                          theEventsCard,
	"bringer_of_green_zeniths_twilight.go:init ShuffleGraveyardCardsIn":                                           theCardElsewhere,
	"cmdr2_b09_helpers.go:Cmdr2B09ReturnTheEventCardUnderYourControl ReturnToBattlefieldForEffect":                theCardElsewhere,
	"containment_construct.go:init ExileCardWithPermissionForEffect":                                              theCardElsewhere,
	"daretti_scrap_savant.go:darettiScrapSavantScheduleReturn ScheduleDelayedTrigger.Cards":                       theCardElsewhere,
	"darigaaz_the_igniter.go:var DealDamage":                                                                      thePlayer,
	"darigaazs_whelp.go:init PerpetuallyModifyForEffect":                                                          theCardElsewhere,
	"desert_warfare.go:desertWarfareSchedule ScheduleDelayedTrigger.Cards":                                        theCardElsewhere,
	"dingus_egg.go:init DealDamage":                                                                               thePlayer,
	"effluence_devourer.go:init PerpetuallyModifyForEffect":                                                       theCardElsewhere,
	"forgeborn_phoenix.go:init PerpetuallyModifyForEffect":                                                        theCardElsewhere,
	"furnace_scamp.go:var DealDamage":                                                                             thePlayer,
	"goldengrave.go:init BoostUntilEOT.Match":                                                                     thePlayer,
	"grave_betrayal.go:graveBetrayalSchedule ScheduleDelayedTrigger.Cards":                                        theCardElsewhere,
	"helpers.go:ReturnDiedCardToBattlefieldTapped ReturnToBattlefieldForEffect":                                   theCardElsewhere,
	"impending_doom.go:init DealDamage":                                                                           thePlayer,
	"invader_parasite.go:init DealDamage":                                                                         thePlayer,
	"kibos_bananamobile.go:init DealDamageToCreatureForEffect":                                                    `"the Banana deals 2 damage": it was sacrificed, and deals it as it last existed`,
	"liliana_heretical_healer.go:init ScheduleDelayedTrigger.Cards":                                               theCardElsewhere,
	"lynde_cheerful_tormentor.go:lyndeScheduleReturn ScheduleDelayedTrigger.Cards":                                theCardElsewhere,
	"marchesa_the_black_rose.go:marchesaScheduleReturn ScheduleDelayedTrigger.Cards":                              theCardElsewhere,
	"minus_counter_payment.go:ChantLandPunisher DealDamage":                                                       thePlayer,
	"moonstone_harsh_mistress.go:init ExileCardWithPermissionForEffect":                                           theCardElsewhere,
	"nazgul_battle_mace.go:nazgulBattleMaceTakeIt PutCardsFromZoneTogether":                                       theCardElsewhere,
	"necrogen_communion.go:init ReturnToBattlefieldForEffect":                                                     theCardElsewhere,
	"necropotence.go:init ExileCardForEffect":                                                                     theCardElsewhere,
	"nine_lives_familiar.go:nineLivesScheduleReturn ScheduleDelayedTrigger.Cards":                                 theCardElsewhere,
	"oglor_devoted_assistant.go:oglorGrant PerpetuallyModifyForEffect":                                            theCardElsewhere,
	"resurrection_orb.go:init ScheduleDelayedTrigger.Cards":                                                       theCardElsewhere,
	"rivaz_of_the_claw.go:rivazThatSpellGainsDiesExile RegisterScopedEffectForEffect":                             `"that spell gains": a spell still on the stack`,
	"s82_old_b579_helpers.go:OldB579EyeOfTheStormResolve ExileLinkedKeyedForEffect":                               theCardElsewhere,
	"s82_old_b734_helpers.go:S82OldB734ShuffleDiedCardIntoLibrary TuckCardsToLibraryKeyedForEffect":               theCardElsewhere,
	"s82_old_b814_helpers.go:OldB814ReturnItAtTheNextEndStepAndSkipYourNextDrawStep ScheduleDelayedTrigger.Cards": theCardElsewhere,
	"s82_old_b869_helpers.go:OldB869PuppetMasterReturn ReturnToHandThen":                                          theCardElsewhere,
	"s82_old_d115_helpers.go:OathkeeperReturnIfSamurai ReturnToBattlefieldForEffect":                              theCardElsewhere,
	"shirei_shizos_caretaker.go:shireiScheduleReturn ScheduleDelayedTrigger.Cards":                                theCardElsewhere,
	"skullpiercer_gnat.go:init PerpetuallyModifyForEffect":                                                        `a random card in the damaged player's hand`,
	"storm_cauldron.go:init BounceToHand of Event.Source/Target":                                                  theEventsCard,
	"sword_of_fire_and_ice_and_war_and_peace.go:swordOfFireAndIceAndWarAndPeaceResolve DealDamage":                thePlayer,
	"sword_of_war_and_peace.go:swordOfWarAndPeaceResolve DealDamage":                                              thePlayer,
	"the_scorpion_god.go:init ScheduleDelayedTrigger.Cards":                                                       theCardElsewhere,
	"tiana_ships_caretaker.go:init ScheduleDelayedTrigger.Cards":                                                  theCardElsewhere,
	"volrath_vanguard.go:var TuckToLibraryForEffect":                                                              theCardElsewhere,
	"vorinclex_voice_of_hunger.go:init DoesntUntapNextUntapStep of Event.Source/Target":                           theEventsCard,
	"wagon_wrecker.go:init PerpetuallyModifyForEffect":                                                            `a random card in the damaged player's hand`,
}

// Why an act on the event's subject still reaches one that came back.
const (
	damage         = "DealDamage does not ask (ADR 0018); the card has to"
	byID           = "acts on the ID through a call that does not ask"
	laterByID      = "hands the ID to a later ability, which cannot tell the object"
	sourceOrTarget = "the event names it as its Source or Target, and the trigger records no object for that"
)

// subjectNotAskedYet is the known remainder. It may only shrink: take the
// entry out as its card is fixed, and lower subjectNotAskedYetMax with it.
// Never add to it; a new card asks.
var subjectNotAskedYet = map[string]string{
	"ancestral_katana.go:ancestralKatanaOffer ReflexiveTrigger.Cards":                                   laterByID,
	"anointer_of_valor.go:init ReflexiveTrigger.Cards":                                                  laterByID,
	"aragorn_hornburg_hero.go:aragornDouble AddCounter of Event.Source/Target":                          sourceOrTarget,
	"assaultron_dominator.go:var AddCounterByForEffect":                                                 byID,
	"assimilation_aegis.go:assimilationAegisCopy BecomeCopyOfExiledWith of Event.Source/Target":         sourceOrTarget,
	"baron_strucker_hydra_overlord.go:baronStruckerConnive ConniveEach":                                 byID,
	"batch13_helpers.go:DestroyTheCreatureThatDealtTheDamage DestroyTarget of Event.Source/Target":      sourceOrTarget,
	"battle_myrsphere.go:var DealDamage":                                                                sourceOrTarget,
	"blade_of_shared_souls.go:bladeOfSharedSoulsCopy BecomeCopy of Event.Source/Target":                 sourceOrTarget,
	"bobby_another_dwarf.go:var AttachForEffect":                                                        byID,
	"breath_of_fury.go:init SacrificePermanent of Event.Source/Target":                                  sourceOrTarget,
	"brimaz_king_of_oreskos.go:init CreateTokensBlockingForEffect":                                      byID,
	"burning_cinder_fury_of_crimson_chaos_fire.go:init ScheduleDelayedTrigger.Cards":                    laterByID,
	"circle_of_flame.go:init DealDamage":                                                                damage,
	"cracked_skull.go:CrackedSkullDestroy DestroyTarget of Event.Source/Target":                         sourceOrTarget,
	"cryoshatter.go:init DestroyTarget of Event.Source/Target":                                          sourceOrTarget,
	"curse_of_stalked_prey.go:init AddCounter of Event.Source/Target":                                   sourceOrTarget,
	"denry_klin_editor_in_chief.go:init AddCounterByForEffect":                                          byID,
	"dissipation_field.go:init BounceToHand of Event.Source/Target":                                     sourceOrTarget,
	"emperor_apatzec_intli_iv.go:Gap7F128ApatzecBody GainKeywordPerpetuallyForEffect":                   byID,
	"enormous_energy_blade.go:init TapTarget of Event.Source/Target":                                    sourceOrTarget,
	"eriette_the_beguiler.go:init GainControl of Event.Source/Target":                                   sourceOrTarget,
	"experimental_lab_staff_room.go:staffRoomTurnUpOrCounter AddCounter of Event.Source/Target":         sourceOrTarget,
	"eye_of_singularity.go:eyeOfSingularityOnEntry DestroyAllMatching.Match":                            byID,
	"fighter_class.go:fighterClassForceBlock BlocksAttackerThisCombat.Attacker":                         byID,
	"flame_kin_war_scout.go:var DealDamage":                                                             damage,
	"foe_razer_regent.go:init ScheduleDelayedTrigger.Cards":                                             laterByID,
	"gitrog_horror_of_zhava.go:init PerpetuallyModifyForEffect":                                         byID,
	"gorbag_of_minas_morgul.go:var SacrificePermanent of Event.Source/Target":                           sourceOrTarget,
	"gylwain_casting_director.go:init CreateRoleToken":                                                  byID,
	"halana_kessig_ranger.go:init ReflexiveTrigger.Cards":                                               laterByID,
	"hixus_prison_warden.go:hixusExile ExileUntil of Event.Source/Target":                               sourceOrTarget,
	"holy_avenger.go:init ZoneEntryOptions.AttachedTo":                                                  sourceOrTarget,
	"hooded_blightfang.go:hoodedBlightfangDestroy DestroyTarget of Event.Source/Target":                 sourceOrTarget,
	"ib_halfheart_goblin_tactician.go:ibHalfheartBlocked SacrificeAllKeyedForEffect":                    byID,
	"jugan_defends_the_temple.go:remnantOfTheRisingStarEnters ReflexiveTrigger.Cards":                   laterByID,
	"mangaras_equity.go:init DealDamage":                                                                sourceOrTarget,
	"marcus_mutant_mayor.go:init AddCounter of Event.Source/Target":                                     sourceOrTarget,
	"martial_impetus.go:martialImpetusPump BoostUntilEOT.Match":                                         byID,
	"matsu_tribe_sniper.go:init TapAndFreeze of Event.Source/Target":                                    sourceOrTarget,
	"maular_the_next_evolution.go:init DoublePowerAndToughnessOfEachUntilEOT":                           byID,
	"myr_battlesphere.go:myrBattlesphereTapAndHit DealDamage":                                           sourceOrTarget,
	"nature_shields_its_own.go:init CreateTokensBlockingForEffect":                                      byID,
	"necropolis_regent.go:init AddCounter of Event.Source/Target":                                       sourceOrTarget,
	"neko_te.go:init DoesntUntapWhile of Event.Source/Target":                                           sourceOrTarget,
	"neko_te.go:init TapTargetForEffect":                                                                sourceOrTarget,
	"powerstone_minefield.go:powerstoneMinefieldDamage DealDamage":                                      damage,
	"reality_fracture_fra_creature_c_helpers.go:RfCreatureCJiangAloneEffect AddCounterForEffect":        byID,
	"rikku_resourceful_guardian.go:init CantBeBlockedThisTurnByPlayer of Event.Source/Target":           sourceOrTarget,
	"rite_of_passage.go:init AddCounter of Event.Source/Target":                                         sourceOrTarget,
	"s82_bns_b44_helpers.go:SmokeShroudReturn ReturnFromGraveyardTogether.AttachedTo":                   byID,
	"s82_gap7_f115_helpers.go:Gap7F115BlockerPerpetuallyShrinks PerpetuallyModifyForEffect":             byID,
	"s82_gap7_f117_helpers.go:Gap7F117LeafLeapGrow PerpetuallyModifyForEffect":                          byID,
	"s82_gap_b194_helpers.go:GapB194DealTwoToTheDamaged DealDamage":                                     sourceOrTarget,
	"s82_mom_b09_helpers.go:S82Mom09CounterOnThatCreature AddCounter of Event.Source/Target":            sourceOrTarget,
	"s82_old_b007_a_helpers.go:printedOldB007AAssassinToken DestroyTarget of Event.Source/Target":       sourceOrTarget,
	"s82_old_b082_helpers.go:S82OldB082DamageAttackedPlayerPerArtifact DealDamage":                      sourceOrTarget,
	"s82_old_b091_helpers.go:S82OldB091DestroyTheDamagedPermanent DestroyTarget of Event.Source/Target": sourceOrTarget,
	"s82_old_b153_helpers.go:var DestroyTarget of Event.Source/Target":                                  sourceOrTarget,
	"s82_old_b175_helpers.go:OldB175HitTheAttackedPlayerOrPlaneswalker DealDamage":                      sourceOrTarget,
	"s82_old_b443_helpers.go:OldB443LostInTheWoods RemoveFromCombatForEffect":                           byID,
	"s82_old_b501_helpers.go:S82OldB501SovereignsSearch SearchLibrary.AttachedTo":                       byID,
	"s82_old_b725_helpers.go:S82OldB725DestroyTheOtherCreature DestroyTarget of Event.Source/Target":    sourceOrTarget,
	"s82_old_b771_helpers.go:S82OldB771DamageTheEnteredCreature DealDamage":                             damage,
	"s82_old_b778_helpers.go:S82OldB778PhaseOutTheAttackerAtEndOfCombat ScheduleDelayedTrigger.Cards":   laterByID,
	"s82_old_b795_helpers.go:var DestroyTarget of Event.Source/Target":                                  sourceOrTarget,
	"s82_old_b895_helpers.go:S82OldB895Kudzu DestroyPermanentsKeyedForEffect":                           byID,
	"s82_old_d022_helpers.go:OldD022SteamVines DestroyPermanentsKeyedForEffect":                         byID,
	"s82_old_d052_helpers.go:DamageBackToTheCreatureThatDealtIt DealDamage":                             sourceOrTarget,
	"s82_seam9_18_helpers.go:battlebondPairEntered battlebondAsk":                                       byID,
	"s82_snc_b04_helpers.go:TheEquippedCreatureConnivesForDamage ConniveX":                              sourceOrTarget,
	"shaman_of_the_great_hunt.go:init AddCounter of Event.Source/Target":                                sourceOrTarget,
	"shield_source_filters.go:preventedBackAtTheSource DealDamageToCreatureForEffect":                   sourceOrTarget,
	"shield_source_filters.go:preventedCommandersStrikeTrigger ReflexiveTrigger.Cards":                  sourceOrTarget,
	"soulbond.go:soulbondPairEntered soulbondAsk":                                                       byID,
	"sphere_grid.go:init AddCounterByForEffect":                                                         sourceOrTarget,
	"stalwart_successor.go:init AddCounter of Event.Source/Target":                                      sourceOrTarget,
	"storm_queen_of_wakanda.go:stormDamageFlyer DealDamage":                                             damage,
	"super_soldier_serum.go:init AttachForEffect":                                                       byID,
	"sword_of_the_meek.go:swordOfTheMeekReturn AttachForEffect":                                         byID,
	"swordsman_sharp_scoundrel.go:init ConniveEach":                                                     byID,
	"tamiyo_upriser_crowned.go:rfCreatureETapAndStunTheDamager AddCounter of Event.Source/Target":       sourceOrTarget,
	"tamiyo_upriser_crowned.go:rfCreatureETapAndStunTheDamager TapTarget of Event.Source/Target":        sourceOrTarget,
	"the_dogronmaster.go:init TokenEntryOptions.AttachedTo":                                             byID,
	"vraska_swarms_eminence.go:init AddCounter of Event.Source/Target":                                  sourceOrTarget,
	"wand_of_orcus.go:init GrantKeywordUntilEOT.Match":                                                  byID,
	"white_widow_yelena_belova.go:init AddCounter of Event.Source/Target":                               sourceOrTarget,
}

const subjectNotAskedYetMax = 87

// The acts on one permanent an effect can make on the engine directly.
var actsOnAPermanent = regexp.MustCompile(`^(AddCounter|TapTarget|UntapTarget|Sacrifice(Permanent|All)|Destroy|ExileCard|ExileLinked|ExileAndReturn|Bounce|Tuck|Unattach|Goad|GainControl|Transform|Convert|Flip(Permanent)|PhaseOut|Regenerate|BecomeCopy|RegisterScopedEffect|Suspect|Saddle|Connive|Explore|RemoveFromCombat|PerpetuallyModify|GainKeywordPerpetually|Monstrosity|BecomePrepared|Awaken|Fight|Pair|TurnFace|DealDamageToCreature|DealMarkedDamage|MustAttack|ReturnToBattlefield|MoveCounter|PutIntoGraveyard|Intensify|SetClassLevel|SolveCase|Harness|Specialize|SkipNextUntap|CreateTokensBlocking|PutChosen)[A-Za-z]*ForEffect$|^AttachForEffect$`)

// The acts that reach a card in another zone too: not a hit in a body that
// names one.
var followsTheCard = regexp.MustCompile(`^(Exile|Return|Tuck|Bounce|PutInto|Perpetually|GainKeywordPerp|AddCounter)`)

// TestEveryActOnTheTriggersSubjectKnowsItsObject follows the event's
// CardID, Source and Target through variables, helpers and the Carry of a
// prompt, from every effect body in the catalog, and lists each act they
// reach without a question about the object.
//
// It reads a whole body as asking when any part of it asks, and does not
// follow an ID through a loop or into a list built elsewhere.
func TestEveryActOnTheTriggersSubjectKnowsItsObject(t *testing.T) {
	found := unaskedSubjectActs(newGroupScan(t))
	if len(found) < len(subjectChecked) {
		t.Fatalf("the scan found only %d acts; it no longer reads the catalog", len(found))
	}
	for key := range found {
		if subjectChecked[key] == "" && subjectNotAskedYet[key] == "" {
			t.Errorf("%s: acts on the trigger's subject without asking whether it is still the same object (CR 400.7)", key)
		}
		if subjectChecked[key] != "" && subjectNotAskedYet[key] != "" {
			t.Errorf("%s: in both tables", key)
		}
	}
	for _, table := range []map[string]string{subjectChecked, subjectNotAskedYet} {
		for key := range table {
			if !found[key] {
				t.Errorf("%s: no longer found; take its entry out", key)
			}
		}
	}
	if len(subjectNotAskedYet) != subjectNotAskedYetMax {
		t.Errorf("subjectNotAskedYet has %d entries, want %d; it may only shrink, so lower the count", len(subjectNotAskedYet), subjectNotAskedYetMax)
	}
}

// asksAboutTheSubject are the calls that compare objects, or read the one the
// trigger recorded.
var asksAboutTheSubject = map[string]bool{
	"TriggeringPermanentHere": true, "TriggerSubjectHere": true, "IsNewTriggerSubject": true,
	"TriggeringPermanent": true, "TriggerSubjectInfo": true, "BlockFoeHere": true,
	"PermanentForEffect": true, "ObjectEpochForEffect": true,
}

var otherZones = map[string]bool{
	"ZoneGraveyard": true, "ZoneExile": true, "ZoneHand": true, "ZoneLibrary": true, "ZoneCommand": true,
}

var namesTheSubject = regexp.MustCompile(`Event\.(CardID|Source|Target)$|Trigger(\(\))?\.Object\.ID$`)

// subjectScan is one walk of the catalog.
type subjectScan struct {
	*groupScan
	// readers are the functions that return the subject's ID or card.
	readers map[string]bool
	// handlers are the bodies registered under a variable: what a prompt or a
	// later step runs with the Carry it was given.
	handlers map[string][]*ast.BlockStmt
	followed map[string]bool
	found    map[string]bool
}

// subjectBody is one body being read: which of its variables hold the
// subject, the event, and the event's Source or Target.
type subjectBody struct {
	*subjectScan
	key                      string
	code                     *ast.BlockStmt
	subjects, events, others map[string]bool
	depth                    int
}

// unaskedSubjectActs is the scan: "file.go:function act" for each hit.
func unaskedSubjectActs(sc *groupScan) map[string]bool {
	s := &subjectScan{groupScan: sc, readers: map[string]bool{}, handlers: map[string][]*ast.BlockStmt{}, followed: map[string]bool{}, found: map[string]bool{}}
	for name, fd := range sc.funcs {
		b := &subjectBody{subjectScan: s, code: fd.Body, subjects: map[string]bool{}}
		b.assign()
		if returnsACard(fd) && !mentionsAny(fd.Body, asksAboutTheSubject) && b.names(fd.Body) {
			s.readers[name] = true
		}
	}
	for _, d := range sc.decls {
		s.registered(d)
	}
	for _, file := range sc.files {
		base := sc.fset.Position(file.Pos()).Filename
		for _, d := range file.Decls {
			where := base + ":var"
			if fd, ok := d.(*ast.FuncDecl); ok && fd.Body != nil {
				where = base + ":" + fd.Name.Name
				if fd.Recv == nil && fd.Name.Name != "init" {
					s.judge(where, fd.Body, map[string]bool{}, 3)
					continue
				}
			}
			ast.Inspect(d, func(n ast.Node) bool {
				if l, ok := n.(*ast.FuncLit); ok {
					s.judge(where, l.Body, map[string]bool{}, 3)
				}
				return true
			})
		}
	}
	return s.found
}

// registered notes the bodies each package variable or init assignment
// registers.
func (s *subjectScan) registered(d ast.Decl) {
	add := func(name string, v ast.Expr) {
		call, ok := v.(*ast.CallExpr)
		if !ok {
			return
		}
		for _, a := range call.Args {
			ast.Inspect(a, func(n ast.Node) bool {
				switch x := n.(type) {
				case *ast.FuncLit:
					s.handlers[name] = append(s.handlers[name], x.Body)
					return false
				case *ast.Ident:
					if fd := s.funcs[x.Name]; fd != nil && !returnsACard(fd) {
						s.handlers[name] = append(s.handlers[name], fd.Body)
					}
				}
				return true
			})
		}
	}
	fd, isFunc := d.(*ast.FuncDecl)
	ast.Inspect(d, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.FuncLit:
			return false
		case *ast.ValueSpec:
			for i, v := range x.Values {
				if i < len(x.Names) {
					add(x.Names[i].Name, v)
				}
			}
		case *ast.AssignStmt:
			if isFunc && fd.Name.Name == "init" && len(x.Lhs) == len(x.Rhs) {
				for i := range x.Lhs {
					if id, ok := x.Lhs[i].(*ast.Ident); ok {
						add(id.Name, x.Rhs[i])
					}
				}
			}
		}
		return true
	})
}

// judge reads one body, following calls and carried IDs `depth` deep. The key
// is "file.go:function", then ">" and each body it went through.
func (s *subjectScan) judge(key string, code *ast.BlockStmt, subjects map[string]bool, depth int) {
	if mentionsAny(code, asksAboutTheSubject) {
		return
	}
	b := &subjectBody{subjectScan: s, key: key, code: code, subjects: subjects, depth: depth}
	b.assign()
	ast.Inspect(code, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.AssignStmt:
			if len(x.Lhs) == 1 && len(x.Rhs) == 1 {
				if l, ok := x.Lhs[0].(*ast.SelectorExpr); ok && l.Sel.Name == "Carry" && b.carries(x.Rhs[0]) {
					b.follow(code)
				}
			}
		case *ast.CompositeLit:
			b.literal(x)
		case *ast.CallExpr:
			b.call(x)
		}
		return true
	})
}

func (b *subjectBody) hit(act string) {
	where, _, _ := strings.Cut(b.key, ">")
	b.found[where+" "+act] = true
}

// assign fills the body's variables, until another pass adds none.
func (b *subjectBody) assign() {
	b.events, b.others = map[string]bool{}, map[string]bool{}
	for more := true; more; {
		more = false
		note := func(in map[string]bool, name string) {
			more = more || !in[name]
			in[name] = true
		}
		ast.Inspect(b.code, func(n ast.Node) bool {
			as, ok := n.(*ast.AssignStmt)
			if !ok {
				return true
			}
			for i, r := range as.Rhs {
				l, ok := as.Lhs[0].(*ast.Ident)
				if len(as.Lhs) == len(as.Rhs) {
					l, ok = as.Lhs[i].(*ast.Ident)
				}
				if !ok || l.Name == "_" || l.Name == "err" {
					continue
				}
				if e := effectstest.ExprString(r); strings.HasSuffix(e, "Trigger.Event") || strings.HasSuffix(e, "Trigger().Event") {
					note(b.events, l.Name)
					continue
				}
				if c, ok := r.(*ast.CallExpr); ok && !b.readers[lastName(c.Fun)] && !looksUpACard[lastName(c.Fun)] {
					continue
				}
				if b.namesSourceOrTarget(r) {
					note(b.others, l.Name)
				}
				if b.carries(r) {
					note(b.subjects, l.Name)
				}
			}
			return true
		})
	}
}

var looksUpACard = map[string]bool{"LookupCardForEffect": true, "PermanentRefForEffect": true, "BattlefieldCardForEffect": true}

// names reports whether an expression spells the event's CardID, Source or
// Target out, outside any function literal.
func (b *subjectBody) names(e ast.Node) bool {
	found := false
	ast.Inspect(e, func(n ast.Node) bool {
		if _, ok := n.(*ast.FuncLit); ok {
			return false
		}
		if s, ok := n.(*ast.SelectorExpr); ok {
			field := s.Sel.Name == "CardID" || s.Sel.Name == "Source" || s.Sel.Name == "Target"
			found = found || namesTheSubject.MatchString(effectstest.ExprString(s)) || (field && b.events[lastName(s.X)])
		}
		return !found
	})
	return found
}

// carries reports whether an expression holds the subject: spelled out, in a
// variable, or from a reader.
func (b *subjectBody) carries(e ast.Expr) bool {
	if e == nil {
		return false
	}
	found := b.names(e)
	ast.Inspect(e, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.FuncLit:
			return false
		case *ast.SelectorExpr:
			found = found || (x.Sel.Name == "Carry" && b.subjects["Carry"])
			// Another field of the subject's card is a fact about it.
			if id, ok := x.X.(*ast.Ident); ok && b.subjects[id.Name] && x.Sel.Name != "InstanceID" && x.Sel.Name != "ID" {
				return false
			}
		case *ast.Ident:
			found = found || b.subjects[x.Name] || b.readers[x.Name]
		}
		return !found
	})
	return found
}

func (b *subjectBody) namesSourceOrTarget(e ast.Expr) bool {
	if e == nil {
		return false
	}
	found := false
	ast.Inspect(e, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.Ident:
			found = found || b.others[x.Name]
		case *ast.SelectorExpr:
			found = found || ((x.Sel.Name == "Source" || x.Sel.Name == "Target") && (b.events[lastName(x.X)] || lastName(x.X) == "Event"))
		}
		return !found
	})
	return found
}

// follow reads the handlers `e` names, which get the subject in their Carry.
func (b *subjectBody) follow(e ast.Node) {
	if b.depth == 0 {
		return
	}
	ast.Inspect(e, func(n ast.Node) bool {
		if id, ok := n.(*ast.Ident); ok && !b.followed[id.Name+b.key] {
			for _, h := range b.handlers[id.Name] {
				b.followed[id.Name+b.key] = true
				b.judge(b.key+">"+id.Name, h, map[string]bool{"Carry": true, "carry": true, "carried": true}, b.depth-1)
			}
		}
		return true
	})
}

// literal is the acts a struct describes, whatever applies it.
func (b *subjectBody) literal(cl *ast.CompositeLit) {
	typ := lastName(cl.Type)
	if b.ps.guarded[typ] {
		for _, f := range []string{"Target", "Targets", "Card"} {
			if b.namesSourceOrTarget(fieldOf(cl, f)) {
				b.hit(typ + " of Event.Source/Target")
			}
		}
	}
	if b.carries(fieldOf(cl, "AttachedTo")) || b.carries(fieldOf(cl, "EntersAttachedTo")) {
		b.hit(typ + ".AttachedTo")
	}
	if b.carries(fieldOf(cl, "Attacker")) {
		b.hit(typ + ".Attacker")
	}
	if m, ok := fieldOf(cl, "Match").(*ast.FuncLit); ok {
		ast.Inspect(m.Body, func(n ast.Node) bool {
			if x, ok := n.(*ast.BinaryExpr); ok && (b.carries(x.X) || b.carries(x.Y)) {
				b.hit(typ + ".Match")
			}
			return true
		})
	}
	if (typ == "ScheduleDelayedTrigger" || typ == "ReflexiveTrigger") && b.carries(fieldOf(cl, "Cards")) {
		b.hit(typ + ".Cards")
	}
	if b.carries(fieldOf(cl, "Carry")) {
		b.follow(cl)
	}
}

func (b *subjectBody) call(call *ast.CallExpr) {
	name := lastName(call.Fun)
	if name == "Apply" {
		b.unguardedPrimitive(call)
		return
	}
	fd := b.funcs[name]
	for _, a := range call.Args {
		if cl, ok := a.(*ast.CompositeLit); ok && effectstest.ExprString(cl.Type) == "[]uuid.UUID" && b.carries(cl) && b.depth > 0 {
			if fd != nil {
				b.hit(name)
			}
			b.follow(call)
		}
	}
	if actsOnAPermanent.MatchString(name) && name != "TurnFaceUpForbiddenForEffect" &&
		(!followsTheCard.MatchString(name) || !mentionsAny(b.code, otherZones)) {
		for _, a := range call.Args {
			if b.carries(a) {
				b.hit(name)
			}
		}
		return
	}
	if fd == nil || b.depth == 0 {
		return
	}
	params, passed := paramNames(fd), map[string]bool{}
	for i, a := range call.Args {
		if i < len(params) && (paramType(fd, i) == "uuid.UUID" || paramType(fd, i) == "game.Card") && b.carries(a) {
			passed[params[i]] = true
		}
	}
	if len(passed) > 0 {
		b.judge(b.key+">"+name, fd.Body, passed, b.depth-1)
	}
}

// unguardedPrimitive is a primitive applied to the subject that doesn't ask.
func (b *subjectBody) unguardedPrimitive(call *ast.CallExpr) {
	x := call.Fun.(*ast.SelectorExpr).X
	if p, ok := x.(*ast.ParenExpr); ok {
		x = p.X
	}
	cl, ok := x.(*ast.CompositeLit)
	if !ok {
		return
	}
	name := lastName(cl.Type)
	if _, isPrimitive := b.ps.applies[name]; !isPrimitive || b.ps.guarded[name] || strings.HasPrefix(name, "ReturnFrom") {
		return
	}
	for _, f := range []string{"Target", "Targets", "Card", "AttachedTo", "To", "Host", "Creature", "Creatures"} {
		if b.carries(fieldOf(cl, f)) {
			b.hit(name)
		}
	}
}

func returnsACard(fd *ast.FuncDecl) bool {
	if fd.Type.Results == nil {
		return false
	}
	for _, r := range fd.Type.Results.List {
		if s := effectstest.ExprString(r.Type); s == "uuid.UUID" || s == "game.Card" || s == "Card" {
			return true
		}
	}
	return false
}

func mentionsAny(n ast.Node, names map[string]bool) bool {
	found := false
	ast.Inspect(n, func(n ast.Node) bool {
		if id, ok := n.(*ast.Ident); ok && names[id.Name] {
			found = true
		}
		return !found
	})
	return found
}
