package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_f004_helpers.go — the shapes the S82 gap7 batch f004 planes
// (March of the Machine Commander, #6479) share or keep out of their card
// files: The Aether Flues' "you may sacrifice a creature. If you do,
// reveal …", The Wilds' sacrifice-then-Food, The Western Cloud's
// prevention and Treasure damage, The Pit's per-player token choice and
// The Great Aerie's toughness exchange. Every continuation is keyed (an
// on-disk identity: never renamed, never reused).

// --- The Aether Flues ---------------------------------------------------

var f004AetherFluesSacrifice = SacrificePayment(1, "creature", "creatures", QueryType("creature"))

// F004AetherFluesOffer is "you may sacrifice a creature. If you do, reveal
// cards from the top of your library until you reveal a creature card, put
// that card onto the battlefield, then shuffle all other cards revealed this
// way into your library." The planar controller is asked; one with no
// creature to sacrifice is not (CR 118.3), and a "no" does nothing.
func F004AetherFluesOffer(g *game.Game, item *game.StackItem) error {
	ctx := NewContext(g, item)
	cost, action := f004AetherFluesSacrifice.Prompt()
	if !g.PayActionCanPayForEffect(ctx.Controller(), action) {
		return nil
	}
	a := *action
	return UpkeepPayUnless{
		Chooser:  ctx.Controller(),
		Cost:     cost,
		Action:   &a,
		Question: "The Aether Flues — sacrifice a creature to reveal cards until a creature card and put it onto the battlefield?",
		Else:     f004AetherFluesBranches,
	}.Apply(ctx)
}

var f004AetherFluesBranches = PayUnlessBranches("pay-unless/s82-old-f004-the-aether-flues",
	func(ctx *Context, _ game.PayUnlessAnswer) error {
		return OldB471RevealUntilPutOntoBattlefield(ctx, ctx.Controller(), func(c game.Card) bool { return c.IsCreature() },
			"The Aether Flues — reveal until a creature card")
	}, nil)

// --- The Wilds -----------------------------------------------------------

// F004WildsChaos is "target player sacrifices a creature of their choice.
// If they do, you create a Food token. You create two Food tokens instead
// if the sacrificed creature's toughness was 4 or greater." The toughness
// is the creature's as it last existed on the battlefield (CR 608.2h).
func F004WildsChaos(g *game.Game, item *game.StackItem) error {
	ctx := NewContext(g, item)
	victim, ok := FirstLegalPlayerTarget(ctx)
	if !ok {
		return nil
	}
	return g.PlayerSacrificesThenKeyedForEffect(ctx.Source(), victim,
		SacrificeSpec("a creature", Creature()), "The Wilds — sacrifice a creature", 1,
		f004WildsFood, []uuid.UUID{ctx.Controller(), victim})
}

var f004WildsFood = game.RegisterPromptRunThen("prompt-run/s82-old-f004-the-wilds-food", func(g *game.Game, r game.RunDone) error {
	if len(r.Carry) < 2 {
		return nil
	}
	me, victim := r.Carry[0], r.Carry[1]
	ids := r.Sacrifices().By(victim)
	if len(ids) == 0 {
		return nil
	}
	n := 1
	if info, ok := g.LastKnownPermanentForEffect(ids[0]); ok && info.Toughness >= 4 {
		n = 2
	}
	return CreateToken{Controller: me, Template: FoodToken(), N: n}.Apply(KeyedContext(g, me, r.Source))
})

// --- The Western Cloud ---------------------------------------------------

// F004PreventDamageToCreaturesAndPlaneswalkersYouControl is "Prevent all
// damage that would be dealt to creatures and planeswalkers you control."
// (CR 615): any source, combat or not, to a creature or a planeswalker on
// the battlefield the static's controller controls, read as the damage
// would be dealt.
func F004PreventDamageToCreaturesAndPlaneswalkersYouControl(label string) game.ReplacementEffect {
	return game.ReplacementEffect{
		Watches:         []game.EventKind{game.EventDealDamage},
		Prevention:      true,
		PreventionNames: game.PreventionNamesRecipient, // CR 801.13b
		PreventsAll:     true,
		AppliesTo: func(ev *game.ReplacementEvent, g *game.Game, src *game.Card) bool {
			if src == nil || ev.Kind != game.RepEventDamage || ev.DamageAmount <= 0 {
				return false
			}
			c, ok := g.LookupCardForEffect(ev.DamageTarget)
			return ok && (c.IsCreature() || c.IsPlaneswalker()) && c.Controller == src.Controller && g.Battlefield.Contains(ev.DamageTarget)
		},
		Replace: func(ev *game.ReplacementEvent, _ *game.Game, _ *game.Card) error {
			ev.Cancel()
			return nil
		},
		Controller: func(_ *game.ReplacementEvent, _ *game.Game, src *game.Card) uuid.UUID { return src.Controller },
		Label:      label,
		RowLabel:   "Prevent all damage that would be dealt to creatures and planeswalkers you control.",
	}
}

// F004WesternCloudChaos is "create three tapped Treasure tokens. They each
// deal 1 damage to each creature and each planeswalker." The Treasures are
// the sources (each deals its own 1 damage), and the damage waits for the
// creation, so the Treasures that really arrived are the ones that deal it.
func F004WesternCloudChaos(g *game.Game, item *game.StackItem) error {
	ctx := NewContext(g, item)
	return g.CreateTokensKeyedForEffect(game.TokenCreation{
		Controller: ctx.Controller(),
		Source:     ctx.Source(),
		Groups:     []game.TokenGroup{{Template: ctx.TextToken(TappedTreasureToken()), Count: 3}},
	}, ctx.ItemTail(f004WesternCloudTreasuresDeal))
}

var f004WesternCloudTreasuresDeal = CardTail("s82-old-f004/the-western-cloud-treasures-deal", func(ctx *Context, o game.TailOutcome) error {
	if len(o.IDs) == 0 {
		return nil
	}
	targets := MatchingBattlefield(ctx, Or(Creature(), Planeswalker()))
	return ctx.Game.DamageInstanceForEffect(func() error {
		for _, src := range o.IDs {
			for _, c := range targets {
				if err := (DealDamage{Source: src, Target: c.InstanceID, Amount: 1}).Apply(ctx); err != nil {
					return err
				}
			}
		}
		return nil
	})
})

// --- The Pit -------------------------------------------------------------

// F004PitTokens is "each player creates their choice of a 3/3 white Angel
// creature token with flying or a 6/6 black Demon creature token with
// flying, trample, and "At the beginning of your upkeep, sacrifice another
// creature. If you can't, this token deals 6 damage to you."" Each player
// chooses in turn order from the active player (CR 101.4), and then every
// token is created at once.
func F004PitTokens(g *game.Game, item *game.StackItem) error {
	ctx := NewContext(g, item)
	active := g.Seats[g.Turn.ActiveSeat].ID
	return f004PitAsk(ctx, SeatsStartingWith(g, active), nil)
}

// f004PitAsk asks the next player who has not chosen; after the last it
// creates the tokens. picks[i] is players[i]'s answer (0 Angel, 1 Demon,
// game.NoChoiceIndex for a player who left before answering).
func f004PitAsk(ctx *Context, players []uuid.UUID, picks []int) error {
	if len(picks) >= len(players) {
		return f004PitCreate(ctx, players, picks)
	}
	return PickOption{
		Player:   players[len(picks)],
		Question: "The Pit — create your choice of token",
		Options: []game.ChoiceOption{
			{Label: "A 3/3 white Angel creature token with flying"},
			{Label: "A 6/6 black Demon creature token with flying, trample, and an upkeep sacrifice"},
		},
		ThenKey: f004PitThens["pit"],
		Carry:   players,
		Nums:    picks,
	}.Apply(ctx)
}

// The Pit's continuation records one player's answer and asks the next. Its body
// asks again through f004PitAsk, which reads the continuation back out of
// f004PitThens rather than naming this variable, so the two do not form an
// initialization cycle.
var _ = f004PitRegister(OptionPickThen("option-pick/s82-old-f004-the-pit-token", func(ctx *Context, r game.OptionPicked) error {
	picks := append(append([]int(nil), r.Nums...), r.Index)
	return f004PitAsk(ctx, r.Carry, picks)
}))

// f004PitThens holds that continuation once registered.
var f004PitThens = map[string]game.OptionPickThen{}

func f004PitRegister(then game.OptionPickThen) game.OptionPickThen {
	f004PitThens["pit"] = then
	return then
}

func f004PitCreate(ctx *Context, players []uuid.UUID, picks []int) error {
	var specs []game.TokenCreation
	for i, p := range players {
		if i >= len(picks) || picks[i] < 0 {
			continue
		}
		if pl := ctx.Game.PlayerByIDForEffect(p); pl == nil || pl.Eliminated {
			continue
		}
		tmpl := TokenCard("3/3 white Angel with flying")
		if picks[i] == 1 {
			tmpl = OldB207BelzenlokDemonToken()
		}
		specs = append(specs, game.TokenCreation{
			Controller: p,
			Source:     ctx.Source(),
			Groups:     []game.TokenGroup{{Template: ctx.TextToken(tmpl), Count: 1}},
		})
	}
	if len(specs) == 0 {
		return nil
	}
	return ctx.Game.CreateTokensForPlayersTogetherForEffect(specs)
}

// --- The Great Aerie -----------------------------------------------------

// F004EachDealsToughnessToTheOther is "Each of those creatures deals damage
// equal to its toughness to the other." over the two clause targets (slot 0
// and slot 1): both creatures deal their damage at once (CR 120.3), each
// reading its own toughness as the ability resolves. With either target
// unchosen or no longer legal (CR 608.2b) there is no "other", and nothing
// is dealt.
func F004EachDealsToughnessToTheOther(g *game.Game, item *game.StackItem) error {
	ctx := NewContext(g, item)
	var ids [2]uuid.UUID
	var tough [2]int
	for slot := range 2 {
		t, ok := ctx.ClauseTarget(slot)
		if !ok || t.Kind != game.TargetCard {
			return nil
		}
		c, ok := g.LookupCardForEffect(t.ID)
		if !ok {
			return nil
		}
		ids[slot], tough[slot] = t.ID, max(c.CurrentToughness(), 0)
	}
	return g.DamageInstanceForEffect(func() error {
		for i := range 2 {
			if err := (DealDamage{Source: ids[i], Target: ids[1-i], Amount: tough[i]}).Apply(ctx); err != nil {
				return err
			}
		}
		return nil
	})
}
