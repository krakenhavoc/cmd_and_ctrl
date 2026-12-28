package effects

import (
	"fmt"
	"reflect"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// emblem.go is the catalog half of CR 114 (#623, ADR 0064).
//
// A card that prints "You get an emblem with [ability]" declares the
// emblem ONCE, on its own Spec, next to the ability that creates it:
//
//	Register(Spec{
//	    OracleID: "05e6b243-…",
//	    Name:     "Elspeth, Sun's Champion",
//	    Emblem: &EmblemSpec{
//	        Label: "Elspeth, Sun's Champion emblem",
//	        Text:  "Creatures you control get +2/+2 and have flying.",
//	        Static: []game.StaticAbility{ … },
//	    },
//	    Activated: []ActivatedAbility{{
//	        Label:  "−7: You get an emblem with …",
//	        Cost:   LoyaltyCost(-7),
//	        Effect: func(g *game.Game, item *game.StackItem) error {
//	            return CreateEmblem{}.Apply(NewContext(g, item))
//	        },
//	    }},
//	})
//
// Register builds a SECOND game.CardDef out of that slot and files it
// in the same `defs` map cards use, keyed game.EmblemKey(OracleID) —
// "emblem:<oracle id>". That is the whole trick: the emblem's
// abilities reach the layer pass and the trigger harvester through
// exactly the CatalogStaticAbilities / CatalogTriggers hooks a
// battlefield permanent's do, so an emblem's abilities are written in
// the same vocabulary and there is no emblem dialect.
//
// It goes into `defs` and NOT into `registry`, which is what All()
// returns. An emblem is not a card (CR 114.4) and must not be counted
// by the card-coverage census.

// EmblemSpec is the emblem a card's ability creates (CR 114.5).
//
// Label and Text are what a player reads: the chip on the board and
// its hover text. They are presentation, looked up fresh on every
// wire projection, so a wording fix in a card file reaches a game
// already in progress.
//
// Static and Triggered are the emblem's abilities, in the same shapes
// a permanent uses. An emblem's static applies from the command zone
// (CR 114.3) and its AppliesTo / Apply receive the emblem object as
// `source`, so "creatures you control" is the same `target.Controller
// == source.Controller` it is on an anthem. An emblem's trigger goes
// on the stack, takes its CR 603.3d target when it is put there, and
// can be responded to, like every other trigger.
type EmblemSpec struct {
	// Label names the emblem on the board and in the log. Convention
	// is "<source card> emblem" — the emblem has no name of its own
	// (CR 114.1), so this is a label, not a characteristic.
	Label string

	// Text is the emblem's printed ability, verbatim, with no
	// surrounding quotes. Shown on hover.
	Text string

	// Static and Triggered are the emblem's abilities.
	Static    []game.StaticAbility
	Triggered []game.TriggeredAbility

	// UntapStep and DrawStep are the emblem's contributions to the
	// two turn-based actions CR 114.3 also runs from the command zone
	// (#1315): "untap all permanents you control during each
	// opponent's untap step" and "you draw a card during each
	// opponent's draw step" (Teferi, Who Slows the Sunset). Neither
	// uses the stack, which is why they are not Triggered entries —
	// see game/untap.go and game/draw_step.go for the argument.
	//
	// At least one ability slot (these two, Static, Triggered,
	// ActivationTimings or one of the rule gates below) must be
	// non-empty — an emblem with no abilities has no characteristics
	// at all and would be an object nothing can observe.
	UntapStep []game.UntapStepPermission
	DrawStep  []game.DrawStepPermission

	// ActivationTimings are the emblem's per-player activation-TIMING
	// statements (#1275, CR 602.5d / CR 606.3 / CR 101.1) — the
	// `Spec.ActivationTimings` slot one zone over. Teferi, Temporal
	// Archmage's −10: "You may activate loyalty abilities of
	// planeswalkers you control on any player's turn any time you
	// could cast an instant."
	//
	// The same `game.ActivationTiming` a permanent declares, built by
	// the same constructors and checked by the same Register guard.
	// `Covers` receives the EMBLEM as `q.Source`, so "you" is
	// `q.Source.Controller` — the emblem's owner, which never changes
	// (CR 114.2) — exactly as it is the permanent's controller on
	// Leonin Shikari.
	ActivationTimings []game.ActivationTiming

	// CastRestrictions, LandPlayRestrictions, GameEndGates and UntapCaps
	// are the emblem's rule gates (ADR 0109 §5, #1899): the Spec slots of
	// the same names one zone over, built by the same constructors and
	// checked by the same Register guards. Each gate that reads the Spec
	// slot also walks every seat's emblems (CR 114.4), with the emblem
	// as the source, so "your opponents" is the emblem's owner's
	// opponents (CR 114.2):
	//
	//	CastRestrictions      Narset Transcendent's "Your opponents can't
	//	                      cast noncreature spells" (the cast gate)
	//	LandPlayRestrictions  the land-play gate; no printed emblem yet
	//	GameEndGates          Gideon of the Trials' "you can't lose the
	//	                      game and your opponents can't win the game"
	//	UntapCaps             Dovin Baan's "Your opponents can't untap
	//	                      more than two permanents during their untap
	//	                      steps"
	CastRestrictions     []game.CastRestriction
	LandPlayRestrictions []game.LandPlayRestriction
	GameEndGates         []game.GameEndGate
	UntapCaps            []game.UntapCap

	// BlockRules are the emblem's CR 509.1b block restrictions with a
	// parameter (ADR 0114 §5): the Spec slot of the same name one zone
	// over, built by the same constructors (block_rules.go). The
	// block-rule walk reads every seat's emblems after the battlefield,
	// with the emblem as the rule's source, so a scope's "your" is the
	// emblem's owner: the Ring's "your Ring-bearer can't be blocked by
	// creatures with greater power".
	BlockRules []game.BlockRule

	// CastPermissions are the emblem's STANDING cast permissions
	// (#2528, CR 114.3): the `Spec.CastPermissions` slot one zone over,
	// built the same way and normalised by the same standingCastPermissions.
	// Wrenn and Six's "Instant and sorcery cards in your graveyard have
	// retrace". Derived from `Player.Emblems` on every query by
	// standingCastPermissionsLocked, so it lasts as long as the emblem —
	// which is as long as the game (CR 114.2).
	CastPermissions []game.CastPermission

	// Boon makes this a one-time boon rather than an emblem (ADR 0099
	// amendment 2026-11-24, #5948): "You get a one-time boon with 'When
	// you cast a creature spell, …'" (Tenacious Pup). It is made by the
	// same CreateEmblem primitive and lives beside the player's emblems,
	// but it has exactly one triggered ability, which triggers only once,
	// and the boon is gone the moment it has (game.EmblemDef.Boon). The
	// guard makes the trigger OnlyOnce for the card file.
	Boon bool

	// BoonTimes makes the boon an N-time boon: "You get a twelve-time boon
	// with '…'" (Mangled Soulrager, S82 GAP7 f094, #6479). Its one trigger
	// triggers N times and the boon is gone once it has. Zero and one are
	// the one-time boon. Only with Boon.
	BoonTimes int

	// Replacements are the emblem's replacement and prevention effects
	// (#4192, CR 114.3, CR 614, CR 615): the `Spec.Replacements` slot one
	// zone over, built with the same constructors. The replacement gather
	// walks every seat's emblems after the battlefield, with the emblem
	// object as the effect's source and its owner as "you" (CR 114.2), and
	// the owner orders it against every other effect (CR 616.1). Ajani
	// Steadfast's "If a source would deal damage to you or a planeswalker
	// you control, prevent all but 1 of that damage."
	//
	// Filed under game.EmblemKey(OracleID), so an emblem's slots are the
	// same budget a card's are (game.MaxCatalogReplacementSlots).
	Replacements []game.ReplacementEffect

	// GameActionReplacements are the emblem's "if you would <game action>,
	// instead …" statics (S82 gap7 batch f041, #6479): Puresteel Angel's
	// "If you would lose the game, instead …". The `Spec.GameActionReplacements`
	// slot one zone over.
	GameActionReplacements []game.GameActionReplacement

	// HandsRevealed is the emblem's "play with their hands revealed" static (ADR 0199, S82 gap7
	// batch f044, #6479): Inzerva's "Your opponents play with their hands revealed". The
	// `Spec.HandsRevealed` slot one zone over, read for the emblem's owner.
	HandsRevealed game.HandRevealScope

	// HandSize are the emblem's maximum-hand-size statics, the
	// `Spec.HandSize` slot one zone over: Wrenn and Seven's "You have no
	// maximum hand size". Folded in CR 613.11's timestamp order with every
	// other effect on the player's maximum hand size
	// (game.Game.EffectiveMaxHandSizeLocked walks the emblems after the
	// battlefield).
	HandSize []game.HandSizeStatic

	// GrantedAlternativeCosts are the emblem's "you may cast spells ...
	// without paying their mana costs" statics (ADR 0118 §3), the
	// `Spec.GrantedAlternativeCosts` slot one zone over, built with the
	// same constructors and checked by the same Register guard: Tamiyo,
	// Field Researcher's "You may cast nonland cards from your hand without
	// paying their mana costs". Offered to the emblem's owner.
	GrantedAlternativeCosts []game.GrantedAlternativeCost

	// CostModifiers are the emblem's cost-changing statics, the
	// `Spec.CostModifiers` slot one zone over: Saheeli, Filigree Master's
	// "Artifact spells you cast cost {1} less to cast." Priced as any
	// cost modifier is (CR 601.2f), with the emblem as the source and its
	// owner as "you".
	CostModifiers []game.CostModifier

	// Lines are the emblem's abilities line by line, each with the
	// count it is gained at, for an emblem whose abilities switch on one
	// by one (the Ring, CR 701.54c). The wire's text for it is derived
	// from the lines it has right now. Empty for every card's emblem.
	Lines []game.EmblemLine

	// Activated are the emblem's activated abilities (#5868, CR 114.4,
	// CR 113.6): Karn, Living Legacy's "Tap an untapped artifact you
	// control: This emblem deals 1 damage to any target." Declared as a
	// card's are; buildEmblemDef files them as functioning from the
	// command zone, which is the only zone an emblem is in (CR 114.2),
	// so a row leaves Zones nil. Its owner activates it through the
	// ordinary activation verb, with the emblem as the source, so the
	// emblem is "this emblem" and its owner is "you".
	//
	// A cost component that only a permanent can pay — {T}, sacrifice
	// this, a loyalty cost — is refused at registration: an emblem is
	// not a permanent (CR 114.5). Tapping OTHER permanents is not {T}
	// (CR 302.6 does not apply), so TapOthers is how "tap an untapped
	// artifact you control" is paid.
	Activated []ActivatedAbility

	// ManaAbilities are the emblem's mana abilities (CR 114.4, CR 605.1a):
	// You Compleat Me's "Pay 2 life: Add one mana of any color". At most
	// one, whose cost is life and nothing else, since an emblem has nothing
	// to tap or sacrifice (CR 114.5). Its owner activates it from the
	// command zone as a player mana ability (game/player_mana_emblem.go),
	// so it uses no stack (CR 605.3b).
	ManaAbilities []ManaAbility
}

// emblemManaShapes projects an emblem's mana abilities, each functioning
// from the command zone (CR 114.4).
func emblemManaShapes(in []ManaAbility) []game.ManaAbilityShape {
	out := manaShapes(in)
	for i := range out {
		out[i].Zones = []game.ZoneKind{game.ZoneCommand}
	}
	return out
}

// emblemActivatedShapes projects an emblem's activated abilities, each
// functioning from the command zone (CR 114.4).
func emblemActivatedShapes(in []ActivatedAbility) []game.ActivatedAbilityShape {
	out := ActivatedShapes(in)
	for i := range out {
		out[i].Zones = []game.ZoneKind{game.ZoneCommand}
	}
	return out
}

// buildEmblemDef projects an EmblemSpec into the CardDef the engine
// reads for the emblem object. Deliberately narrow: an emblem has no
// cost, no targets of its own, no printed keywords and no resolve
// hook, so the slots it does not fill stay nil rather than being
// copied from the card that made it.
func buildEmblemDef(e EmblemSpec) *game.CardDef {
	return &game.CardDef{
		Static:            e.Static,
		Triggered:         boonTriggers(e),
		UntapStep:         e.UntapStep,
		DrawStep:          e.DrawStep,
		ActivationTimings: e.ActivationTimings,
		// ADR 0109 §5: the rule gates, which the gates read off this def
		// through the same catalog hooks a permanent's go through.
		CastRestrictions:     e.CastRestrictions,
		LandPlayRestrictions: e.LandPlayRestrictions,
		GameEndGates:         e.GameEndGates,
		UntapCaps:            e.UntapCaps,
		// ADR 0114 §5: read through CatalogBlockRules by the
		// block-rule walk's emblem half.
		BlockRules: e.BlockRules,
		// #2528: standing permissions an emblem grants its owner.
		CastPermissions: standingCastPermissions(e.CastPermissions),
		// #4192: read through CatalogReplacements by the gather's emblem walk.
		Replacements:            game.WithPreventionReach(e.Replacements),
		GameActionReplacements:  e.GameActionReplacements,
		HandsRevealed:           e.HandsRevealed,
		HandSize:                e.HandSize,
		GrantedAlternativeCosts: e.GrantedAlternativeCosts,
		CostModifiers:           e.CostModifiers,
		// #5868: activated from the command zone by the emblem's owner.
		Activated: emblemActivatedShapes(e.Activated),
		// You Compleat Me: a life-only mana ability, read by
		// game.PlayerManaAbilitiesLocked off the owner's emblems.
		ManaAbilities: emblemManaShapes(e.ManaAbilities),
		Emblem:        &game.EmblemDef{Label: e.Label, Text: e.Text, Lines: e.Lines, Boon: e.Boon},
	}
}

// boonTriggers is a boon's one triggered ability made "triggers only
// once" (EmblemSpec.Boon): the record the engine reads to use the boon
// up.
func boonTriggers(e EmblemSpec) []game.TriggeredAbility {
	if !e.Boon {
		return e.Triggered
	}
	out := make([]game.TriggeredAbility, len(e.Triggered))
	for i, t := range e.Triggered {
		out[i] = TriggersOnlyOnce(t)
		if e.BoonTimes > 1 {
			out[i].OnlyTimes = e.BoonTimes
		}
	}
	return out
}

// checkEmblemSpec is the registration guard. Every failure here is a
// card file that is wrong in a way no test of the card would catch,
// so it fails at boot.
func CheckEmblemSpec(name string, e *EmblemSpec) {
	if e == nil {
		return
	}
	if e.Label == "" {
		panic("effects.Register: " + name + " declares an Emblem with no Label — the board has nothing to call it")
	}
	if e.Text == "" {
		panic("effects.Register: " + name + " declares an Emblem with no Text — a player reading the chip learns nothing")
	}
	if len(e.Static) == 0 && len(e.Triggered) == 0 && len(e.UntapStep) == 0 && len(e.DrawStep) == 0 &&
		len(e.ActivationTimings) == 0 && len(e.CastRestrictions) == 0 && len(e.LandPlayRestrictions) == 0 &&
		len(e.GameEndGates) == 0 && len(e.UntapCaps) == 0 && len(e.BlockRules) == 0 && len(e.CastPermissions) == 0 &&
		len(e.Replacements) == 0 && len(e.GameActionReplacements) == 0 && e.HandsRevealed == game.HandRevealNone && len(e.HandSize) == 0 && len(e.GrantedAlternativeCosts) == 0 && len(e.CostModifiers) == 0 && len(e.Activated) == 0 && len(e.ManaAbilities) == 0 {
		panic("effects.Register: " + name + " declares an Emblem with no abilities — CR 114.1 says an emblem has nothing else")
	}
	if e.BoonTimes != 0 && (!e.Boon || e.BoonTimes < 1) {
		panic("effects.Register: " + name + " declares BoonTimes without a Boon, or below 1")
	}
	if e.Boon {
		// A boon is one triggered ability and nothing else (Alchemy's
		// "one-time boon with '<trigger>'").
		if len(e.Triggered) != 1 || len(e.Static) != 0 || len(e.Activated) != 0 || len(e.ManaAbilities) != 0 || len(e.Replacements) != 0 ||
			len(e.CastPermissions) != 0 || len(e.CostModifiers) != 0 || len(e.Lines) != 0 {
			panic("effects.Register: " + name + " declares a Boon that is not exactly one triggered ability")
		}
		if e.Triggered[0].Key == "" || e.Triggered[0].State != "" {
			panic("effects.Register: " + name + " declares a Boon whose trigger has no Key or is a state trigger")
		}
	}
	checkActivationTimings(name+" emblem", e.ActivationTimings)
	checkEmblemActivated(name, e.Activated)
	checkEmblemManaAbilities(name, e.ManaAbilities)
	checkCastRestrictions(name+" emblem", e.CastRestrictions)
	checkLandPlayRestrictions(name+" emblem", e.LandPlayRestrictions)
	checkGrantedAlternativeCosts(name+" emblem", e.GrantedAlternativeCosts)
	// #4192: the same slot budget and Then/Prevention rule as a Spec's.
	if n := len(e.Replacements); n > game.MaxCatalogReplacementSlots {
		panic(fmt.Sprintf("effects.Register: %s declares an Emblem with %d replacement effects — the ID scheme reserves %d slots per object (game.MaxCatalogReplacementSlots)",
			name, n, game.MaxCatalogReplacementSlots))
	}
	for i, r := range e.Replacements {
		if problem := replacementThenProblem(r); problem != "" {
			panic(fmt.Sprintf("effects.Register: %s emblem replacement %d: %s", name, i, problem))
		}
	}
	// ADR 0107 §3: the stack step gathers statics over spells from the
	// battlefield only, so one on an emblem would be dead text.
	for i, s := range e.Static {
		if s.AffectsSpells {
			panic(fmt.Sprintf("effects.Register: %s emblem static %d affects spells — only a battlefield permanent's static over spells is applied", name, i))
		}
		// #3862: likewise the zone layer step.
		if len(s.AffectsZones) > 0 {
			panic(fmt.Sprintf("effects.Register: %s emblem static %d affects objects off the battlefield — only a battlefield permanent's static over them is applied", name, i))
		}
	}
}

// checkEmblemActivated refuses an emblem's activated ability that could
// never be activated or that names a zone of its own (#5868). An emblem
// is not a permanent (CR 114.5), so {T}, sacrifice-this and the other
// components game.AbilityNeedsPermanentSource names cannot be paid by
// it, and it is only ever in the command zone (CR 114.2).
func checkEmblemActivated(name string, abilities []ActivatedAbility) {
	for i, ab := range abilities {
		if ab.Label == "" {
			panic(fmt.Sprintf("effects.Register: %s emblem activated ability %d has no Label", name, i))
		}
		if ab.Effect == nil {
			panic(fmt.Sprintf("effects.Register: %s emblem activated ability %d has no Effect", name, i))
		}
		if len(ab.Zones) > 0 {
			panic(fmt.Sprintf("effects.Register: %s emblem activated ability %d declares Zones — an emblem's ability functions from the command zone, which is filed for it", name, i))
		}
		if what := game.AbilityNeedsPermanentSource(ab.Cost); what != "" {
			panic(fmt.Sprintf("effects.Register: %s emblem activated ability %d declares %s — an emblem is not a permanent (CR 114.5)", name, i, what))
		}
		if ab.Cost.ExileSelf || ab.Cost.BottomSelf {
			panic(fmt.Sprintf("effects.Register: %s emblem activated ability %d moves its source as a cost — nothing can move an emblem (CR 114.5)", name, i))
		}
	}
}

// checkEmblemManaAbilities holds an emblem's mana abilities to what the
// engine offers from the command zone: at most one, a Label, an output, and
// a cost of life alone (CR 114.5: an emblem has nothing else to pay with).
func checkEmblemManaAbilities(name string, abilities []ManaAbility) {
	if len(abilities) > 1 {
		panic(fmt.Sprintf("effects.Register: %s emblem declares %d mana abilities — one is offered per emblem", name, len(abilities)))
	}
	for i, ma := range abilities {
		if ma.Label == "" || ma.Produced == "" {
			panic(fmt.Sprintf("effects.Register: %s emblem mana ability %d has no Label or no Produced", name, i))
		}
		if len(ma.Zones) > 0 {
			panic(fmt.Sprintf("effects.Register: %s emblem mana ability %d declares Zones — it functions from the command zone, which is filed for it", name, i))
		}
		lifeOnly := ManaAbility{Cost: ManaAbilityCost{Life: ma.Cost.Life}, Produced: ma.Produced, Label: ma.Label}
		if ma.Cost.Life <= 0 || !reflect.DeepEqual(ma, lifeOnly) {
			panic(fmt.Sprintf("effects.Register: %s emblem mana ability %d costs something other than life, or carries a rider — an emblem has nothing else to pay with (CR 114.5)", name, i))
		}
		if slots, err := game.ParseProducedMana(ma.Produced); err != nil || len(slots) != 1 || slots[0].DifferentColors() {
			panic(fmt.Sprintf("effects.Register: %s emblem mana ability %d produces %q — one slot, fixed or a pick, is what the engine offers", name, i, ma.Produced))
		}
	}
}

// CreateEmblem is CR 114.5's "you get an emblem". The emblem is the
// one the SOURCE card declares, so there is nothing to pass: the zero
// value creates the resolving card's emblem for the item's
// controller, which is what every printed emblem clause says.
//
// A GRANTED ability's emblem is the grantor's (ADR 0109 §2, owner
// decision 2). Teferi's Talent gives the planeswalker it enchants
// "[−12]: You get an emblem with '…'"; the walker is the ability's
// source and pays the 12, but the emblem's text is printed on the
// Talent, so the zero value files it under the Talent's key
// (Context.Grantor) and the Talent's Spec declares the emblem (CR
// 114.2).
//
// Player and Source override those defaults for the case that does
// not exist yet — an effect that hands somebody else's emblem to
// somebody else — and are here so the primitive does not have to grow
// a second constructor the day one is printed.
type CreateEmblem struct {
	Player uuid.UUID
	Source uuid.UUID
	// Variant is which of the card's emblems: 0 or 1 its Spec.Emblem, n
	// its Spec.MoreEmblems[n-2] (game.EmblemVariantKey).
	Variant int
}

func (c CreateEmblem) Apply(ctx *Context) error {
	player := c.Player
	if player == uuid.Nil {
		player = ctx.Controller()
	}
	source := c.Source
	if source == uuid.Nil {
		source = ctx.Grantor()
	}
	if source == uuid.Nil {
		source = ctx.Source()
	}
	if c.Variant > 1 {
		return ctx.Game.CreateEmblemVariantForEffect(player, source, c.Variant)
	}
	return ctx.Game.CreateEmblemForEffect(player, source)
}
