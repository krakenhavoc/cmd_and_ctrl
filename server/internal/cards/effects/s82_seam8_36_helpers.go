package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_seam8_36_helpers.go — helpers the S8-36 cards share (#6479).

// EntersOrFirstUpkeepAsYourCommander is the two conditions of a "When ~
// enters and at the beginning of the first upkeep in a game where it's your
// commander" trigger (The Highland Runner, The Gunky Runner): this
// permanent entered, or the game's first upkeep (the first turn's, whoever's
// it is) began while this card is its owner's commander in the command zone.
// The trigger watches EventETB and EventBeginUpkeep from the battlefield and
// the command zone.
func EntersOrFirstUpkeepAsYourCommander(ev game.Event, source *game.Card, lki game.Characteristic, g *game.Game) bool {
	switch ev.Kind {
	case game.EventETB:
		return Self(ev, source, lki, g) && g.Battlefield.Contains(source.InstanceID)
	case game.EventBeginUpkeep:
		if g.Turn.Seq != 1 || !source.IsCommander || source.CommanderPlayer() != source.Controller {
			return false
		}
		z := g.FindCardZoneForEffect(source.InstanceID)
		return z != nil && z.Kind == game.ZoneCommand
	}
	return false
}

// ShuffleGunkInto makes n Gunk token cards (DefineGunk) owned by `player`,
// shuffled into that player's library, for the effect in ctx.
func ShuffleGunkInto(ctx *Context, player uuid.UUID, n int) error {
	if n <= 0 || ctx.Game.PlayerByIDForEffect(player) == nil {
		return nil
	}
	names := make([]string, n)
	for i := range names {
		names[i] = GunkName
	}
	if _, err := ctx.Game.ConjureForEffect(game.ConjureSpec{
		Player:    player,
		By:        ctx.Controller(),
		Source:    ctx.Source(),
		Names:     names,
		Zone:      game.ZoneLibrary,
		TokenCard: true,
	}); err != nil {
		return err
	}
	return ctx.Game.ShuffleLibraryForEffect(player)
}

// DifferentlyNamedTokensOf is the number of differently named tokens
// `player` controls (Grek the Ogre): game.DifferentNameCount over them (CR
// 201.2b, a name set included, S11-14).
func DifferentlyNamedTokensOf(g *game.Game, player uuid.UUID) int {
	var toks []game.Card
	for i := range g.Battlefield.Cards {
		c := &g.Battlefield.Cards[i]
		if c.Controller == player && c.IsToken() {
			toks = append(toks, *c)
		}
	}
	return game.DifferentNameCount(toks)
}

// controlsTokenNamed reports whether `player` controls a token with the name
// `name` (CR 201.2a, a name set included).
func controlsTokenNamed(g *game.Game, player uuid.UUID, name string) bool {
	for i := range g.Battlefield.Cards {
		c := &g.Battlefield.Cards[i]
		if c.Controller == player && c.IsToken() && game.PermanentHasName(*c, name) {
			return true
		}
	}
	return false
}

// CreateOneTokenAtRandomYouDontControl is "create one of the following at
// random you don't already control: <Options>" (Grek the Ogre): the options
// whose name no token the item's controller controls has, one of them from
// the keyed random stream, through the effect's text; nothing when every
// one is controlled. Its footprint reads the board (which tokens you
// control) and declares every option's token step, the conservative
// reading of "one of".
type CreateOneTokenAtRandomYouDontControl struct {
	Options []game.Card
}

func (s CreateOneTokenAtRandomYouDontControl) Apply(ctx *Context) error {
	var avail []game.Card
	for _, o := range s.Options {
		if !controlsTokenNamed(ctx.Game, ctx.Controller(), o.Name) {
			avail = append(avail, o)
		}
	}
	if len(avail) == 0 {
		return nil
	}
	pick := avail[ctx.Game.ChooseIndexAtRandomForEffect(RandomDraw(ctx), len(avail))]
	return CreateToken{Template: pick, N: 1}.Apply(ctx)
}

func (s CreateOneTokenAtRandomYouDontControl) footprints() ([]game.FootprintStep, bool) {
	if len(s.Options) == 0 {
		return nil, false
	}
	steps := []game.FootprintStep{CondStep(game.FootprintCondBoard, 0)}
	for _, o := range s.Options {
		key, manual, keywords := game.FootprintTokenOf(o)
		steps = append(steps, game.FootprintStep{Kind: game.FootprintCreateToken, N: 1, TokenKey: key, TokenManual: manual, TokenKeywords: keywords})
	}
	return steps, true
}
