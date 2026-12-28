package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// role_tokens.go — Role tokens (CR 111.10, 303.7), #1945.
//
// A Role is a token Aura: "Token Enchantment — Aura Role" with an
// implicit "enchant creature". It is created already attached
// (CR 303.7), and a player controlling two Roles on one permanent
// keeps only the newest (CR 303.7a, enforced by the CR 704.5z branch
// of game.attachmentSBALocked). The Role subtype, the attach and the
// state-based action are engine; this file is the printed token
// definitions and the CreateRoleToken primitive that makes one.
//
// Declared here: Monster, Cursed, Royal, Wicked, Sorcerer, Young Hero,
// Virtuous and Chef. Monster, Cursed, Royal and Wicked are a static
// (+P/+T, a base-P/T set, trample) or a ward, plus Wicked's own "put
// into a graveyard" trigger. Sorcerer, Young Hero and Chef give the
// enchanted creature a TRIGGERED ability whose source is the creature,
// not the Role ("Whenever this creature attacks, scry 1."): each is a
// layer-6 grant of a bundle the token template declares in Grants
// (ADR 0093, amended 2026-10-08), so "this creature" is the host by
// construction and the trigger is the creature's own, controlled by
// the creature's controller. Virtuous is a layer 7c count of the
// enchantments the Role's controller controls.
//
// Questing ("has all the abilities of Questing Beast") is not
// declared: Questing Beast's block restriction and its combat-damage
// prevention rule are card slots (BlockRules, DamageCantBePrevented),
// and an ability bundle has neither.
//
// # A Role is not created when it has nowhere legal to go
//
// CR 303.4f / 303.7: a Role token created attached to a permanent
// that is not a creature on the battlefield, or that it can't enchant
// (CR 303.4i), is not created, rather than entering and being put into the graveyard a beat later. The
// player sees the same board either way; the difference is a Wicked
// Role's graveyard trigger, which must not drain anyone for a token
// that never existed.

// RoleKind names a Role token definition.
type RoleKind string

const (
	RoleMonster RoleKind = "monster"
	RoleCursed  RoleKind = "cursed"
	RoleRoyal   RoleKind = "royal"
	RoleWicked  RoleKind = "wicked"

	RoleSorcerer  RoleKind = "sorcerer"
	RoleYoungHero RoleKind = "young-hero"
	RoleVirtuous  RoleKind = "virtuous"
	RoleChef      RoleKind = "chef"

	// RoleQuesting is Questing Cosplayer's Questing Role (a Mystery
	// Booster 2 playtest card, S82 #5465): "Enchanted creature has all
	// the abilities of Questing Beast."
	RoleQuesting RoleKind = "questing"

	// RoleHuntsman is Garruk's Lost Wolf's Huntsman Role (Unknown Event,
	// S82 gap7 batch f058, #6479): "Enchanted creature gets +1/+1 and has
	// '{T}: Add {G}.'" No token card was printed for it.
	RoleHuntsman RoleKind = "huntsman"
)

func roleBuilder(k RoleKind) tokenTemplateBuilder {
	switch k {
	case RoleMonster:
		return printedMonsterRoleToken
	case RoleCursed:
		return printedCursedRoleToken
	case RoleRoyal:
		return printedRoyalRoleToken
	case RoleWicked:
		return printedWickedRoleToken
	case RoleSorcerer:
		return printedSorcererRoleToken
	case RoleYoungHero:
		return printedYoungHeroRoleToken
	case RoleVirtuous:
		return printedVirtuousRoleToken
	case RoleChef:
		return printedChefRoleToken
	case RoleQuesting:
		return printedQuestingRoleToken
	case RoleHuntsman:
		return printedHuntsmanRoleToken
	}
	panic("effects.CreateRoleToken: unknown role " + string(k))
}

func roleCard(name string, colors ...string) game.Card {
	return game.Card{
		Name:     name,
		TypeLine: "Token Enchantment — Aura Role",
		Colors:   colors,
	}
}

func printedMonsterRoleToken() TokenTemplate {
	return TokenTemplate{
		Slug:    "monster-role",
		Card:    roleCard("Monster Role", "R"),
		Enchant: EnchantCreature(),
		Static:  []game.StaticAbility{PumpAttached(1, 1), GrantToAttached("trample")},
		Text:    "Enchant creature\nEnchanted creature gets +1/+1 and has trample.",
	}
}

func printedCursedRoleToken() TokenTemplate {
	return TokenTemplate{
		Slug:    "cursed-role",
		Card:    roleCard("Cursed Role", "B"),
		Enchant: EnchantCreature(),
		Static:  []game.StaticAbility{SetAttachedBasePT(1, 1)},
		Text:    "Enchant creature\nEnchanted creature is 1/1.",
	}
}

func printedRoyalRoleToken() TokenTemplate {
	return TokenTemplate{
		Slug:    "royal-role",
		Card:    roleCard("Royal Role", "W"),
		Enchant: EnchantCreature(),
		Static:  []game.StaticAbility{PumpAttached(1, 1)},
		Triggered: []game.TriggeredAbility{
			WardGranted(WardMana("{1}"), "Royal Role — ward {1}", AttachedToSource),
		},
		Text: "Enchant creature\nEnchanted creature gets +1/+1 and has ward {1}.",
	}
}

func printedWickedRoleToken() TokenTemplate {
	return TokenTemplate{
		Slug:    "wicked-role",
		Card:    roleCard("Wicked Role", "B"),
		Enchant: EnchantCreature(),
		Static:  []game.StaticAbility{PumpAttached(1, 1)},
		Triggered: []game.TriggeredAbility{
			WhenThisDies("Wicked Role — each opponent loses 1 life", func(g *game.Game, item *game.StackItem) error {
				return EachOpponentLosesLifeNow(g, item, 1)
			}),
		},
		Text: "Enchant creature\nEnchanted creature gets +1/+1.\nWhen this token is put into a graveyard, each opponent loses 1 life.",
	}
}

const (
	sorcererRoleGrant  = "sorcerer-role/scry"
	youngHeroRoleGrant = "young-hero-role/counter"
	chefRoleGrant      = "chef-role/food"
)

func printedSorcererRoleToken() TokenTemplate {
	return TokenTemplate{
		Slug:    "sorcerer-role",
		Card:    roleCard("Sorcerer Role", "U"),
		Enchant: EnchantCreature(),
		Static:  []game.StaticAbility{PumpAttached(1, 1), GrantAbilitiesToAttached(sorcererRoleGrant)},
		Grants: []AbilityGrant{{
			Key: sorcererRoleGrant,
			Triggered: []game.TriggeredAbility{
				On(game.EventAttack, func(ev game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) bool {
					return AttackDeclared(ev, source)
				}, "Sorcerer Role — scry 1", func(g *game.Game, item *game.StackItem) error {
					return Scry{Player: item.Controller, N: 1}.Apply(NewContext(g, item))
				}),
			},
			Text: "Whenever this creature attacks, scry 1.",
		}},
		Text: "Enchant creature\nEnchanted creature gets +1/+1 and has \"Whenever this creature attacks, scry 1.\"",
	}
}

func printedYoungHeroRoleToken() TokenTemplate {
	return TokenTemplate{
		Slug:    "young-hero-role",
		Card:    roleCard("Young Hero Role", "W"),
		Enchant: EnchantCreature(),
		Static:  []game.StaticAbility{GrantAbilitiesToAttached(youngHeroRoleGrant)},
		Grants: []AbilityGrant{{
			Key: youngHeroRoleGrant,
			Triggered: []game.TriggeredAbility{
				On(game.EventAttack, func(ev game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) bool {
					// Intervening-if, first check (CR 603.4).
					return AttackDeclared(ev, source) && source.CurrentToughness() <= 3
				}, "Young Hero Role — a +1/+1 counter on it", func(g *game.Game, item *game.StackItem) error {
					// Second check, on resolution: a pump in response
					// that lifts the toughness past 3 stops the counter.
					c, ok := g.LookupCardForEffect(item.SourceCardID)
					if !ok || c.CurrentToughness() > 3 {
						return nil
					}
					return AddCounter{Target: item.SourceCardID, Kind: game.CounterPlusOne, N: 1}.Apply(NewContext(g, item))
				}),
			},
			Text: "Whenever this creature attacks, if its toughness is 3 or less, put a +1/+1 counter on it.",
		}},
		Text: "Enchant creature\nEnchanted creature has \"Whenever this creature attacks, if its toughness is 3 or less, put a +1/+1 counter on it.\"",
	}
}

func printedVirtuousRoleToken() TokenTemplate {
	return TokenTemplate{
		Slug:    "virtuous-role",
		Card:    roleCard("Virtuous Role", "W"),
		Enchant: EnchantCreature(),
		Static:  []game.StaticAbility{PumpAttachedPer(1, 1, EnchantmentsControlledBy)},
		Text:    "Enchant creature\nEnchanted creature gets +1/+1 for each enchantment you control.",
	}
}

func printedChefRoleToken() TokenTemplate {
	return TokenTemplate{
		Slug:    "chef-role",
		Card:    roleCard("Chef Role", "G"),
		Enchant: EnchantCreature(),
		Static:  []game.StaticAbility{PumpAttached(1, 1), GrantAbilitiesToAttached(chefRoleGrant)},
		Grants: []AbilityGrant{{
			Key: chefRoleGrant,
			Triggered: []game.TriggeredAbility{
				On(game.EventAttack, func(ev game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) bool {
					return AttackDeclared(ev, source)
				}, "Chef Role — create a Food token", func(g *game.Game, item *game.StackItem) error {
					return CreateToken{Controller: item.Controller, Template: FoodToken(), N: 1}.Apply(NewContext(g, item))
				}),
			},
			Text: "Whenever this creature attacks, create a Food token.",
		}},
		Text: "Enchant creature\nEnchanted creature gets +1/+1 and has \"Whenever this creature attacks, create a Food token.\"",
	}
}

const huntsmanRoleGrant = "huntsman-role/tap-for-green"

// printedHuntsmanRoleToken is the Huntsman Role: a green Aura Role whose
// enchanted creature gets +1/+1 and has "{T}: Add {G}." (a granted mana
// ability, the ability's source the creature, as Jaheira's).
func printedHuntsmanRoleToken() TokenTemplate {
	return TokenTemplate{
		Slug:    "huntsman-role",
		Card:    roleCard("Huntsman Role", "G"),
		Enchant: EnchantCreature(),
		Static:  []game.StaticAbility{PumpAttached(1, 1), GrantAbilitiesToAttached(huntsmanRoleGrant)},
		Grants:  []AbilityGrant{TapForManaGrant(huntsmanRoleGrant, "{G}", "Add {G}", "{T}: Add {G}.")},
		Text:    "Enchant creature\nEnchanted creature gets +1/+1 and has \"{T}: Add {G}.\"",
	}
}

// RoleToken is the named Role's template, for a test or a card that
// needs the card value rather than the primitive.
func RoleToken(k RoleKind) game.Card { return TokenFromCatalog(roleBuilder(k)) }

// CreateRoleToken is "create a <Role> token attached to <Host>".
// Controller defaults to the ability's controller. A Host that is not
// a creature on the battlefield creates nothing (see the file
// comment). The Role enters attached and takes a fresh attach
// timestamp, so it is the newest Role on the host (CR 303.7a) and any
// older Role the same player controls there is put into the graveyard
// by the next state-based check.
type CreateRoleToken struct {
	Role       RoleKind
	Host       uuid.UUID
	Controller uuid.UUID
}

func (r CreateRoleToken) Apply(ctx *Context) error {
	g := ctx.Game
	z := g.FindCardZoneForEffect(r.Host)
	if r.Host == uuid.Nil || z == nil || z.Kind != game.ZoneBattlefield {
		return nil
	}
	creature := false
	for i := range z.Cards {
		if z.Cards[i].InstanceID == r.Host {
			creature = z.Cards[i].IsCreature()
		}
	}
	if !creature {
		return nil
	}
	controller := r.Controller
	if controller == uuid.Nil {
		controller = ctx.Controller()
	}
	return createRoleAttachedTo(ctx, controller, TokenFromCatalog(roleBuilder(r.Role)), r.Host)
}

// createRoleAttachedTo creates one Role token that enters attached to
// `host`. The creation names the host, so one the Role can't enchant
// (protection from its color, "can't be enchanted") means the token isn't
// created (CR 303.4i), and no trigger of its own ever sees it.
func createRoleAttachedTo(ctx *Context, controller uuid.UUID, role game.Card, host uuid.UUID) error {
	return ctx.Game.CreateTokensKeyedForEffect(game.TokenCreation{
		Controller: controller,
		Source:     ctx.Source(),
		Groups: []game.TokenGroup{{
			Template: RuleDefinedToken(role),
			Count:    1,
			Entry:    game.TokenEntryOptions{AttachedTo: game.TargetRef{Kind: game.TargetCard, ID: host}},
		}},
	}, game.KeyedTail{})
}

// roleAttachToHost is "attach it to <Host>" as a keyed tail (#4253 slice 6):
// the token enters, then attaches to the host that rides the tail as its
// Carry (createTokenAttachedToSource). Role tokens used it until they
// entered attached; a game saved then still names it. An on-disk key.
var roleAttachToHost = CardTail("role-tokens/attach-to-host", func(ctx *Context, o game.TailOutcome) error {
	if len(o.Tail.Carry) == 0 {
		return nil
	}
	host := game.TargetRef{Kind: game.TargetCard, ID: o.Tail.Carry[0]}
	for _, id := range o.IDs {
		if err := ctx.Game.AttachForEffect(id, host); err != nil {
			return err
		}
	}
	return nil
})

// AttachedToThis is the sacrifice-cost clause "an Aura attached to
// this creature" (Faunsbane Troll): the activator's own permanents that
// match `preds`, restricted to those attached to the paying permanent.
func AttachedToThis(label string, preds ...CardPredicate) *game.TargetSpec {
	spec := SacrificeSpec(label, preds...)
	spec.AttachedToSource = true
	return spec
}

const questingRoleGrant = "questing-role/questing-beast"

// printedQuestingRoleToken is the Questing Role: a colorless Aura Role
// enchantment token, as every Role of CR 111.10 is, whose enchanted
// creature has all the abilities of Questing Beast. No token card was
// printed for it; the abilities are Questing Beast's own
// (QuestingBeastAbilities), granted as one bundle, so "Questing Beast"
// in them is the enchanted creature and "you" its controller.
func printedQuestingRoleToken() TokenTemplate {
	return TokenTemplate{
		Slug:    "questing-role",
		Card:    roleCard("Questing Role"),
		Enchant: EnchantCreature(),
		Static:  []game.StaticAbility{GrantToAttached(QuestingBeastKeywords...), GrantAbilitiesToAttached(questingRoleGrant)},
		Grants:  []AbilityGrant{QuestingBeastAbilities(questingRoleGrant)},
		Text:    "Enchant creature\nEnchanted creature has all the abilities of Questing Beast.",
	}
}
