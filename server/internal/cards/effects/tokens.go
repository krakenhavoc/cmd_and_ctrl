package effects

import (
	"fmt"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// tokens.go holds token templates used by CreateToken primitives.
// Each helper returns a game.Card with the "printed" fields set;
// CreateTokenForEffect stamps fresh InstanceID / Owner / Controller
// / KnownBy at creation time.
//
// Tokens have an empty ScryfallID because they're not a Scryfall
// printing. The client renders them via the name-fallback path
// (no image lookup). A future extension could key tokens by a
// synthetic Scryfall-like ID to wire up art lookup — deferred.
//
// S21 sub-PR 1 put a token's abilities on the template itself, and
// #521 moved the ability half into the catalog. `Keywords` are
// printed keyword abilities (flying, deathtouch) and stay here: they
// are plain data, they always survived a snapshot, and
// printedCharacteristic folds them into the layer engine. The mana
// and activated abilities are now catalog entries under a synthetic
// token key (token_catalog.go), so ManaAbilitiesForCard and
// ActivatedAbilitiesForCard find them the ordinary way — by catalog
// key, exactly as they do for a printed card.

// FaerieRogueToken is kept as a function because a card passes it as a value; the data lives in tokens_table.go.
func FaerieRogueToken() game.Card { return TokenCard("1/1 black Faerie Rogue with flying") }

// EldraziSpawnToken returns a template for Awakening Zone's 0/1
// colorless Eldrazi Spawn token with "Sacrifice this creature: Add
// {C}". Added in S19 sub-PR 5; the mana ability went live in S21
// sub-PR 1 (no tap in the cost — a Spawn can be cracked the turn it
// arrives).
func EldraziSpawnToken() game.Card { return TokenFromCatalog(printedEldraziSpawnToken) }

// printedEldraziSpawnToken is the Eldrazi Spawn as PRINTED — the abilities
// included. It is the catalog's entry for this token
// (token_catalog.go): the abilities are registered from here at boot,
// and the template that reaches the battlefield carries the key that
// finds them rather than the closures themselves.
func printedEldraziSpawnToken() TokenTemplate {
	return TokenTemplate{
		Slug: "eldrazi-spawn",
		Card: game.Card{
			Name:      "Eldrazi Spawn",
			TypeLine:  "Token Creature — Eldrazi Spawn",
			Power:     0,
			Toughness: 1,
		},
		Mana: []game.ManaAbilityShape{{
			SacrificeCost: true,
			Produced:      "{C}",
			Label:         "Sacrifice this creature: Add {C}",
		}},
		Text: "Sacrifice this token: Add {C}.",
	}
}

// PhyrexianWurmDeathtouchToken / PhyrexianWurmLifelinkToken are
// Wurmcoil Engine's two halves (CR: the dies-trigger makes one of
// each, not two of the same). Added in S21 sub-PR 1.
func PhyrexianWurmDeathtouchToken() game.Card {
	t := TokenCard("3/3 colorless Phyrexian Wurm artifact")
	t.Keywords = []string{"deathtouch"}
	return t
}

func PhyrexianWurmLifelinkToken() game.Card {
	t := TokenCard("3/3 colorless Phyrexian Wurm artifact")
	t.Keywords = []string{"lifelink"}
	return t
}

// --- the artifact token cycle ------------------------------------
//
// Treasure, Food, Clue and Blood are defined entirely by the ability
// printed on them — strip it and they're blank artifacts. Added
// across S21 sub-PRs 1 and 4, when the ability rode the template as
// a closure because the catalog's hooks keyed on oracle ID and a
// token hasn't got one.
//
// #521 gave them one: each is registered in the catalog under a
// synthetic token key ("token:treasure"), and the constructor hands
// out a template carrying that key. The ability is catalog data like
// a printed card's, which is what lets a snapshot write a board with
// a Treasure on it — before this, one live Treasure meant no restore
// point was written at all until it was spent.

// TreasureToken returns a template for the Treasure artifact token
// ("{T}, Sacrifice this artifact: Add one mana of any color").
// Added in S19 sub-PR 6 for Smothering Tithe; the sac-for-mana
// ability went live in S21 sub-PR 1, closing the S19 deferral.
//
// The five-colour pipe offers all five colours, the commander's
// identity listed first, so cracking a Treasure in a mono-red deck
// offers {R} first and the other four after it, as printed.
func TreasureToken() game.Card { return TokenFromCatalog(printedTreasureToken) }

// printedTreasureToken is the Treasure as PRINTED — the abilities
// included. It is the catalog's entry for this token
// (token_catalog.go): the abilities are registered from here at boot,
// and the template that reaches the battlefield carries the key that
// finds them rather than the closures themselves.
func printedTreasureToken() TokenTemplate {
	return TokenTemplate{
		Slug: "treasure",
		Card: game.Card{
			Name:     "Treasure",
			TypeLine: "Token Artifact — Treasure",
		},
		Mana: []game.ManaAbilityShape{{
			TapCost:       true,
			SacrificeCost: true,
			Produced:      "{W|U|B|R|G}",
			Label:         "{T}, Sacrifice: Add one mana of any color",
		}},
		Text: "{T}, Sacrifice this token: Add one mana of any color.",
	}
}

// GoldToken returns a template for the Gold artifact token
// ("Sacrifice this token: Add one mana of any color"). Treasure
// without the tap — a Gold can be cracked the turn it is made, which
// is the whole point of Curse of Opulence handing them out in the
// middle of somebody else's attack.
//
// Same five-colour pipe as Treasure: all five colours, commander
// identity first.
//
// Cheaper than a Treasure by a tap: the printed cost is the sacrifice
// alone, so a Gold made this turn is spendable this turn and a tapped
// Gold is still spendable. Both fall out of leaving TapCost false.
func GoldToken() game.Card { return TokenFromCatalog(printedGoldToken) }

// printedGoldToken is the Gold as PRINTED — the abilities
// included. It is the catalog's entry for this token
// (token_catalog.go): the abilities are registered from here at boot,
// and the template that reaches the battlefield carries the key that
// finds them rather than the closures themselves.
func printedGoldToken() TokenTemplate {
	return TokenTemplate{
		Slug: "gold",
		Card: game.Card{
			Name:     "Gold",
			TypeLine: "Token Artifact — Gold",
		},
		Mana: []game.ManaAbilityShape{{
			SacrificeCost: true,
			Produced:      "{W|U|B|R|G}",
			Label:         "Sacrifice: Add one mana of any color",
		}},
		Text: "Sacrifice this token: Add one mana of any color.",
	}
}

// FoodToken — "{2}, {T}, Sacrifice this artifact: You gain 3 life."
func FoodToken() game.Card { return TokenFromCatalog(printedFoodToken) }

// printedFoodToken is the Food as PRINTED — the abilities
// included. It is the catalog's entry for this token
// (token_catalog.go): the abilities are registered from here at boot,
// and the template that reaches the battlefield carries the key that
// finds them rather than the closures themselves.
func printedFoodToken() TokenTemplate {
	return TokenTemplate{
		Slug: "food",
		Card: game.Card{
			Name:     "Food",
			TypeLine: "Token Artifact — Food",
		},
		Text: "{2}, {T}, Sacrifice this token: You gain 3 life.",
		Activated: []game.ActivatedAbilityShape{{
			Label: "{2}, {T}, Sacrifice this artifact: You gain 3 life",
			Cost: game.AbilityCost{
				Tap:           true,
				SacrificeSelf: true,
				Mana:          "{2}",
			},
			Purpose: game.Purpose{Answers: game.AnswerValue, LifeGain: 3},
			Effect: func(g *game.Game, item *game.StackItem) error {
				return GainLife{Player: item.Controller, Amount: 3}.Apply(NewContext(g, item))
			},
		}},
	}
}

// ClueToken — "{2}, Sacrifice this artifact: Draw a card." No tap in
// the cost, so a Clue can be cracked the turn it's made.
func ClueToken() game.Card { return TokenFromCatalog(printedClueToken) }

// printedClueToken is the Clue as PRINTED — the abilities
// included. It is the catalog's entry for this token
// (token_catalog.go): the abilities are registered from here at boot,
// and the template that reaches the battlefield carries the key that
// finds them rather than the closures themselves.
func printedClueToken() TokenTemplate {
	return TokenTemplate{
		Slug: "clue",
		Card: game.Card{
			Name:     "Clue",
			TypeLine: "Token Artifact — Clue",
		},
		Text: "{2}, Sacrifice this token: Draw a card.",
		Activated: []game.ActivatedAbilityShape{{
			Label: "{2}, Sacrifice this artifact: Draw a card",
			Cost: game.AbilityCost{
				SacrificeSelf: true,
				Mana:          "{2}",
			},
			// #7914: the card it draws is declared, as #7051 did for
			// every catalog "Draw a card." row, so the bot prices a
			// crack as a draw and not at the flat activation price.
			Purpose: game.Purpose{Answers: game.AnswerValue, Draws: 1},
			Effect: func(g *game.Game, item *game.StackItem) error {
				return DrawCards{Player: item.Controller, N: 1}.Apply(NewContext(g, item))
			},
		}},
	}
}

// ShardToken — CR 111.10e: "A Shard token is a colorless Shard
// enchantment token with “{2}, Sacrifice this token: Scry 1, then draw
// a card.”" Like a Clue, no tap in the cost.
//
// The draw is the scry's ThenTail: the scry only queues a prompt, so a
// draw written after it would take the card the player is still
// deciding about (see Preordain).
func ShardToken() game.Card { return TokenFromCatalog(printedShardToken) }

// printedShardToken is the Shard as PRINTED — the abilities included.
// It is the catalog's entry for this token (token_catalog.go).
func printedShardToken() TokenTemplate {
	return TokenTemplate{
		Slug: "shard",
		Card: game.Card{
			Name:     "Shard",
			TypeLine: "Token Enchantment — Shard",
		},
		Text: "{2}, Sacrifice this token: Scry 1, then draw a card.",
		Activated: []game.ActivatedAbilityShape{{
			Label: "{2}, Sacrifice this enchantment: Scry 1, then draw a card",
			Cost: game.AbilityCost{
				SacrificeSelf: true,
				Mana:          "{2}",
			},
			// #7914: the scry and the draw are declared, as on the Clue.
			Purpose: game.Purpose{Answers: game.AnswerValue, Draws: 1, Scry: 1},
			Effect: func(g *game.Game, item *game.StackItem) error {
				c := item.Controller
				return Scry{Player: c, N: 1, ThenTail: game.KeyedTail{Ref: ThenDrawACard, Player: c}}.Apply(NewContext(g, item))
			},
		}},
	}
}

// JunkToken — CR 111.10t: "A Junk token is a colorless Junk artifact
// token with “{T}, Sacrifice this token: Exile the top card of your
// library. You may play that card this turn. Activate only as a
// sorcery.”"
func JunkToken() game.Card { return TokenFromCatalog(printedJunkToken) }

// printedJunkToken is the Junk as PRINTED — the abilities included. It
// is the catalog's entry for this token (token_catalog.go).
func printedJunkToken() TokenTemplate {
	return TokenTemplate{
		Slug: "junk",
		Card: game.Card{
			Name:     "Junk",
			TypeLine: "Token Artifact — Junk",
		},
		Text: "{T}, Sacrifice this token: Exile the top card of your library. You may play that card this turn. Activate only as a sorcery.",
		Activated: []game.ActivatedAbilityShape{{
			Label: "{T}, Sacrifice this artifact: Exile the top card of your library. You may play that card this turn",
			Cost: game.AbilityCost{
				Tap:           true,
				SacrificeSelf: true,
			},
			SorcerySpeed: true,
			Effect: func(g *game.Game, item *game.StackItem) error {
				_, err := B12ImpulseExileForTurn(g, item, 1)
				return err
			},
		}},
	}
}

// BloodToken — "{1}, {T}, Discard a card, Sacrifice this artifact:
// Draw a card."
//
// The discard is AbilityCost.DiscardCards, paid from hand at announce
// as Cryptbreaker's is (CR 602.2b). Before #7799 it was left out and
// the token drew for free, even from an empty hand.
func BloodToken() game.Card { return TokenFromCatalog(printedBloodToken) }

// printedBloodToken is the Blood as PRINTED — the abilities
// included. It is the catalog's entry for this token
// (token_catalog.go): the abilities are registered from here at boot,
// and the template that reaches the battlefield carries the key that
// finds them rather than the closures themselves.
func printedBloodToken() TokenTemplate {
	return TokenTemplate{
		Slug: "blood",
		Card: game.Card{
			Name:     "Blood",
			TypeLine: "Token Artifact — Blood",
		},
		Text: "{1}, {T}, Discard a card, Sacrifice this token: Draw a card.",
		Activated: []game.ActivatedAbilityShape{{
			Label: "{1}, {T}, Discard a card, Sacrifice this artifact: Draw a card",
			Cost: game.AbilityCost{
				Tap:           true,
				SacrificeSelf: true,
				Mana:          "{1}",
				DiscardCards:  &game.DiscardCost{N: 1, Label: "a card"},
			},
			// #7914: the draw is declared, as on the Clue; the discard
			// is the cost's, priced where the cost is.
			Purpose: game.Purpose{Answers: game.AnswerValue, Draws: 1},
			Effect: func(g *game.Game, item *game.StackItem) error {
				return DrawCards{Player: item.Controller, N: 1}.Apply(NewContext(g, item))
			},
		}},
	}
}

// PowerstoneToken — "{T}: Add {C}. This mana can't be spent to cast
// a nonartifact spell."
//
// The restriction is the negative tag ManaRestrictNotNonartifactSpell
// (#1727): the mana pays for an artifact spell and for any activated
// ability, and is refused for every other spell. Auto-pay plans it for
// the artifact spells and the abilities alike (ADR 0040, #3874, #7847).
func PowerstoneToken() game.Card { return TokenFromCatalog(printedPowerstoneToken) }

// printedPowerstoneToken is the Powerstone as PRINTED — the abilities
// included. It is the catalog's entry for this token
// (token_catalog.go): the abilities are registered from here at boot,
// and the template that reaches the battlefield carries the key that
// finds them rather than the closures themselves.
func printedPowerstoneToken() TokenTemplate {
	return TokenTemplate{
		Slug: "powerstone",
		Card: game.Card{
			Name:     "Powerstone",
			TypeLine: "Token Artifact — Powerstone",
		},
		Mana: []game.ManaAbilityShape{{
			TapCost:      true,
			Produced:     "{C}",
			Label:        "{T}: Add {C} (can't be spent to cast a nonartifact spell)",
			Restrictions: []string{ManaRestrictNotNonartifactSpell},
		}},
		Text: "{T}: Add {C}. This mana can't be spent to cast a nonartifact spell.",
	}
}

// HeartwoodToken is the red and green Heartwood artifact token of
// Reality Fracture ("{T}: Add {R} or {G}."). Both colours are offered;
// unlike a Signet-style source it is not narrowed to a commander's
// identity because the printed text does not say so.
func HeartwoodToken() game.Card { return TokenFromCatalog(printedHeartwoodToken) }

func printedHeartwoodToken() TokenTemplate {
	return TokenTemplate{
		Slug: "heartwood",
		Card: game.Card{
			Name:     "Heartwood",
			TypeLine: "Token Artifact — Heartwood",
			Colors:   []string{"R", "G"},
		},
		Mana: []game.ManaAbilityShape{{
			TapCost:  true,
			Produced: "{R|G}",
			Label:    "{T}: Add {R} or {G}",
		}},
		Text: "{T}: Add {R} or {G}.",
	}
}

// RedGoblinToken is kept as a function because a card passes it as a value; the data lives in tokens_table.go.
func RedGoblinToken() game.Card { return TokenCard("1/1 red Goblin") }

// BlackZombieToken is kept as a function because a card passes it as a value; the data lives in tokens_table.go.
func BlackZombieToken() game.Card { return TokenCard("2/2 black Zombie") }

// --- S27 templates ---------------------------------------------

// --- S27 Vehicle templates -------------------------------------

// BlueShapeshifterToken is Maskwood Nexus' 2/2 blue Shapeshifter with
// changeling, and ColorlessShapeshifterToken is Irregular Cohort's
// colourless one. Two constructors for what is otherwise the same
// 2/2, because the printed colour is the only difference and a shared
// helper named for neither would make the next reader check.
//
// The changeling keyword on a TOKEN is why Card.Keywords exists: a
// token has no oracle ID, so the catalog hook can never find it, and
// without the keyword on the template these would be Shapeshifters
// and nothing else â which is the whole of what they are for.
func BlueShapeshifterToken() game.Card {
	return game.Card{
		Name:      "Shapeshifter",
		TypeLine:  "Token Creature — Shapeshifter",
		Power:     2,
		Toughness: 2,
		Colors:    []string{"U"},
		Keywords:  []string{game.KeywordChangeling},
	}
}

// ColorlessShapeshifterToken is Irregular Cohort's 2/2 colourless
// Shapeshifter with changeling.
func ColorlessShapeshifterToken() game.Card {
	return game.Card{
		Name:      "Shapeshifter",
		TypeLine:  "Token Creature — Shapeshifter",
		Power:     2,
		Toughness: 2,
		Keywords:  []string{game.KeywordChangeling},
	}
}

// --- tokens that print an ability of their own (ADR 0083) --------
//
// A token with a TRIGGER is a catalog template like Treasure and
// Food, for the same reason and through the same key: the ability is
// registered under game.TokenKey(slug) and the template that reaches
// the battlefield carries only the key. What #521 could not do, and
// ADR 0083 does, is declare the trigger at all — a game.Card has no
// slot for one, and putting a closure back on the instance is exactly
// what the token key exists to prevent.
//
// The two below live here rather than beside a card file because each
// is printed by more than one card, and it is the same token object
// whichever card made it.

// PestToken is Beledros Witherbloom's and Sedgemoor Witch's 1/1 black
// and green Pest with "When this token dies, you gain 1 life." — the
// example the "Triggered and static abilities on non-copy tokens" row
// of docs/engine-seams.md was written around, and the first token in
// the catalog to carry a triggered ability.
func PestToken() game.Card { return TokenFromCatalog(printedPestToken) }

// printedPestToken is the Pest as PRINTED — the trigger included. It
// is the catalog's entry for this token (token_catalog.go): the
// ability is registered from here at boot, and the template that
// reaches the battlefield carries the key that finds it.
//
// "You" in a token's own trigger is the TOKEN's controller, which is
// item.Controller on the triggered ability's stack item — the same
// read a printed card's trigger makes, because a token's trigger is a
// printed ability and uses the stack like any other (CR 603.3). It is
// emphatically not the controller of whatever created the token: a
// Pest that changes hands gains life for its new controller.
func printedPestToken() TokenTemplate {
	return TokenTemplate{
		Slug: "pest",
		Card: game.Card{
			Name:      "Pest",
			TypeLine:  "Token Creature — Pest",
			Power:     1,
			Toughness: 1,
			Colors:    []string{"B", "G"},
		},
		Triggered: []game.TriggeredAbility{
			WhenThisDies("Pest — you gain 1 life", Do(GainLife{Amount: 1})),
		},
		Text: "When this token dies, you gain 1 life.",
	}
}

// NoncreatureCastWizardToken is Cornered by Black Mages', Mysidian
// Elder's and Circle of Power's 0/1 black Wizard with "Whenever you
// cast a noncreature spell, this token deals 1 damage to each
// opponent."
//
// The damage's SOURCE is the token, which is why the ability has to
// live on the token: Cornered by Black Mages is a sorcery and is in
// the graveyard by the time anything else is cast, so there is
// nothing for it to carry the trigger on behalf of — the card file
// said exactly that before this shipped.
func NoncreatureCastWizardToken() game.Card {
	return TokenFromCatalog(printedNoncreatureCastWizardToken)
}

// printedNoncreatureCastWizardToken is that Wizard as PRINTED.
func printedNoncreatureCastWizardToken() TokenTemplate {
	return TokenTemplate{
		Slug: "wizard",
		Card: game.Card{
			Name:      "Wizard",
			TypeLine:  "Token Creature — Wizard",
			Power:     0,
			Toughness: 1,
			Colors:    []string{"B"},
		},
		Triggered: []game.TriggeredAbility{
			WheneverYouCast(Noncreature(), "Wizard — 1 damage to each opponent",
				func(g *game.Game, item *game.StackItem) error {
					return DamageToEachOpponent(g, item, 1)
				}),
		},
		Text: "Whenever you cast a noncreature spell, this token deals 1 damage to each opponent.",
	}
}

// SmaugToken is There and Back Again's chapter III token: Smaug, a
// legendary 6/6 red Dragon with flying, haste, and "When Smaug dies,
// create fourteen Treasure tokens."
func SmaugToken() game.Card { return TokenFromCatalog(printedSmaugToken) }

// printedSmaugToken is Smaug as PRINTED. Its trigger looks back (CR
// 603.10a): the Treasures are its controller's as it died, which is
// item.Controller.
func printedSmaugToken() TokenTemplate {
	return TokenTemplate{
		Slug: "smaug",
		Card: game.Card{
			Name:      "Smaug",
			TypeLine:  "Token Legendary Creature — Dragon",
			Power:     6,
			Toughness: 6,
			Colors:    []string{"R"},
			Keywords:  []string{"flying", "haste"},
		},
		Triggered: []game.TriggeredAbility{
			// #8834: what the death leaves.
			TriggerWithPurpose(WhenThisDies("Smaug — create fourteen Treasure tokens", Do(CreateToken{Template: TreasureToken(), N: 14})),
				game.Purpose{Fires: game.FiresSelfDies, Tokens: 14}),
		},
		Text: "Flying, haste\nWhen this creature dies, create fourteen Treasure tokens.",
	}
}

// MunitionsToken is Weapons Manufacturing's colorless artifact token
// named Munitions, with "When this token leaves the battlefield, it
// deals 2 damage to any target."
//
// The ability lives on the token (ADR 0083) and not on the enchantment
// that made it: the Manufacturing can be destroyed or bounced in the
// meantime, and a Munitions an opponent steals still shoots for its
// new controller. "Leaves the battlefield" is any exit, so a sacrifice,
// a bounce and a destroy all fire it, and the 2 damage is dealt BY the
// token (a colorless source), which is item.SourceCardID.
func MunitionsToken() game.Card { return TokenFromCatalog(printedMunitionsToken) }

// printedMunitionsToken is the Munitions as PRINTED.
func printedMunitionsToken() TokenTemplate {
	return TokenTemplate{
		Slug: "munitions",
		Card: game.Card{Name: "Munitions", TypeLine: "Token Artifact"},
		Triggered: []game.TriggeredAbility{
			Targeting(WhenThisLeaves("Munitions — 2 damage to any target", SourceDealsDamageToEachLegalTarget(2)),
				TargetAny()),
		},
		Text: "When this token leaves the battlefield, it deals 2 damage to any target.",
	}
}

// PilotToken is the 1/1 colorless Pilot creature token with "This token
// saddles Mounts and crews Vehicles as though its power were 2 greater."
// that Cloudspire Coordinator, Defend the Rider, Valor's Flagship, Back
// on Track, Roadside Assistance and the Roads make (ADR 0186 §5, #2705).
// Its power stays 1: only the crew and saddle payment counts it as 3.
func PilotToken() game.Card { return TokenFromCatalog(printedPilotToken) }

// printedPilotToken is that Pilot as PRINTED. The ability is a layer 6
// self-only static registered under the token key, so it survives a
// snapshot round trip as the key alone and a Pilot that loses all
// abilities counts its plain power again (CR 613.1f).
//
// The slug is an on-disk identity (a snapshot carries the token key) and
// is never renamed.
func printedPilotToken() TokenTemplate {
	return TokenTemplate{
		Slug: "pilot-saddles-and-crews",
		Card: game.Card{
			Name:      "Pilot",
			TypeLine:  "Token Creature — Pilot",
			Power:     1,
			Toughness: 1,
		},
		Static: []game.StaticAbility{
			CrewsAsThoughPowerGreater(2, game.CostPowerCrew|game.CostPowerSaddle),
		},
		Text: "This token saddles Mounts and crews Vehicles as though its power were 2 greater.",
	}
}

// CrewPilotToken is the crew-only Pilot: Shorikai, Genesis Engine,
// Prodigy's Prototype and Born to Drive make a 1/1 colorless Pilot with
// "This token crews Vehicles as though its power were 2 greater." It
// does not count extra for a Mount, so a saddle cost counts it as 1.
func CrewPilotToken() game.Card { return TokenFromCatalog(printedCrewPilotToken) }

// printedCrewPilotToken is that Pilot as PRINTED. Its slug is an on-disk
// identity and is never renamed.
func printedCrewPilotToken() TokenTemplate {
	return TokenTemplate{
		Slug: "pilot-crews",
		Card: game.Card{
			Name:      "Pilot",
			TypeLine:  "Token Creature — Pilot",
			Power:     1,
			Toughness: 1,
		},
		Static: []game.StaticAbility{
			CrewsAsThoughPowerGreater(2, game.CostPowerCrew),
		},
		Text: "This token crews Vehicles as though its power were 2 greater.",
	}
}

// --- Vehicle tokens (#3767) -----------------------------------------
//
// A Vehicle token is a Vehicle like any other (CR 301.7): an artifact
// with a printed power and toughness and a crew ability, and a creature
// only while crewed. Its crew ability is the same CR 602 activated
// ability a printed Vehicle declares (CrewCost, CrewEffect), registered
// under the token's key because a token has no oracle ID to find it by.

// crewTokenAbility is a Vehicle token's "Crew N" for a token named name.
func crewTokenAbility(name string, n int) game.ActivatedAbilityShape {
	return game.ActivatedAbilityShape{
		Label:   fmt.Sprintf("Crew %d", n),
		Cost:    CrewCost(n),
		Purpose: game.Purpose{Answers: game.AnswerAnimate},
		Effect:  CrewEffect(name),
	}
}

// BlackjackToken is Setzer, Wandering Gambler's The Blackjack, a
// legendary 3/3 colorless Vehicle artifact token with flying and crew 2.
// Legendary, so a second Setzer's Blackjack puts its controller to the
// legend rule (CR 704.5j).
func BlackjackToken() game.Card { return TokenFromCatalog(printedBlackjackToken) }

// printedBlackjackToken is The Blackjack as PRINTED. Its slug is an
// on-disk identity and is never renamed.
func printedBlackjackToken() TokenTemplate {
	return TokenTemplate{
		Slug: "the-blackjack",
		Card: game.Card{
			Name:      "The Blackjack",
			TypeLine:  "Token Legendary Artifact — Vehicle",
			Power:     3,
			Toughness: 3,
			Keywords:  []string{"flying"},
		},
		Activated: []game.ActivatedAbilityShape{crewTokenAbility("The Blackjack", 2)},
		Text:      "Flying\nCrew 2",
	}
}

// VehicleCrew1Token is Mu Yanling, Wind Rider's 3/2 colorless Vehicle
// artifact token with crew 1.
func VehicleCrew1Token() game.Card { return TokenFromCatalog(printedVehicleCrew1Token) }

// printedVehicleCrew1Token is that Vehicle as PRINTED. Its slug is an
// on-disk identity and is never renamed.
func printedVehicleCrew1Token() TokenTemplate {
	return TokenTemplate{
		Slug: "vehicle-crew-1",
		Card: game.Card{
			Name:      "Vehicle",
			TypeLine:  "Token Artifact — Vehicle",
			Power:     3,
			Toughness: 2,
		},
		Activated: []game.ActivatedAbilityShape{crewTokenAbility("Vehicle", 1)},
		Text:      "Crew 1",
	}
}
