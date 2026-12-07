package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// plane_affiliations.go — "each player chooses a <clan / college / role>
// for as long as this plane is face up" (S82 seam S8-13, #6479): the
// choosing half of game/affiliations.go's plane affiliations, shared by
// Goldengrave, Strixhaven Rivalry and Showdown of the Supers.
//
// The choice is asked of every player still in the game, starting with the
// planar controller and going in turn order (CR 101.4). A SECRET choice
// ("each player secretly chooses ... then the choices are revealed") is the
// secret choice round (game.StartSecretChoicesForEffect): nobody sees an
// answer until the last is in, and they are revealed together. An OPEN one
// ("each player enrolls in a college") is a chain of option picks, each
// answer public as it is made. Each answer is stored as the player's
// affiliation of that kind for as long as the plane OBJECT stays face up
// (game.JoinOnPlaneForEffect).

// Tarkir's five clans (Goldengrave), in the order Khans of Tarkir lists them.
var TarkirClans = []string{"Abzan", "Jeskai", "Sultai", "Mardu", "Temur"}

// StrixhavenColleges are the five colleges and their colours.
var StrixhavenColleges = []struct{ Name, Colors string }{
	{"Lorehold", "RW"},
	{"Prismari", "UR"},
	{"Quandrix", "GU"},
	{"Silverquill", "WB"},
	{"Witherbloom", "BG"},
}

// CollegeColors is the colour letters of a Strixhaven college, "" for a
// name that is not one.
func CollegeColors(college string) string {
	for _, c := range StrixhavenColleges {
		if c.Name == college {
			return c.Colors
		}
	}
	return ""
}

// Super roles (Showdown of the Supers).
const (
	SuperHero    = "Super Hero"
	SuperVillain = "Super Villain"
)

// PlaneAffiliationChoice is one plane's "each player chooses" clause.
type PlaneAffiliationChoice struct {
	// Kind is the affiliation kind (game.AffiliationClan, ...).
	Kind string
	// Values are the options, in printed order.
	Values []string
	// Secret is "secretly chooses ... then the choices are revealed".
	Secret bool
	// Question is the prompt's header, written the way the card is.
	Question string
}

// planeAffiliationValues is each kind's options, for the open chain's next
// question.
var planeAffiliationValues = map[string][]string{
	game.AffiliationClan:    TarkirClans,
	game.AffiliationCollege: {"Lorehold", "Prismari", "Quandrix", "Silverquill", "Witherbloom"},
	game.AffiliationSuper:   {SuperHero, SuperVillain},
}

// planeAffiliationVote is the secret round's end, keyed per kind: every
// revealed answer becomes its voter's affiliation. planeAffiliationPick is
// the open chain's step, keyed per kind: the answer becomes the chooser's
// affiliation, and the next player is asked. On-disk keys, never renamed or
// reused.
var (
	planeAffiliationVote = map[string]game.VoteThen{}
	planeAffiliationPick = map[string]game.OptionPickThen{}
	_                    = registerPlaneAffiliations()
)

// registerPlaneAffiliations fills both maps; it runs once, as the package
// is initialised.
func registerPlaneAffiliations() bool {
	votes, picks := planeAffiliationVote, planeAffiliationPick
	for _, kind := range []string{game.AffiliationClan, game.AffiliationCollege, game.AffiliationSuper} {
		votes[kind] = game.RegisterVoteThen("vote/s82-seam8-13-plane-affiliation-"+kind, func(g *game.Game, r game.VoteResult) error {
			if len(r.Carry) == 0 {
				return nil
			}
			for _, b := range r.Ballots {
				if b.Option >= 0 && b.Option < len(r.Options) {
					g.JoinOnPlaneForEffect(b.Voter, kind, r.Options[b.Option].Label, r.Carry[0])
				}
			}
			return nil
		})
		picks[kind] = game.RegisterOptionPickThen("option-pick/s82-seam8-13-plane-affiliation-"+kind, func(g *game.Game, r game.OptionPicked) error {
			if len(r.Carry) == 0 {
				return nil
			}
			plane := r.Carry[0]
			if r.Option != nil {
				g.JoinOnPlaneForEffect(r.Chooser, kind, r.Option.Label, plane)
			}
			askPlaneAffiliationLocked(g, kind, r.Source, plane, r.Carry[1:])
			return nil
		})
	}
	return true
}

// askPlaneAffiliationLocked asks the first of `players` still in the game
// for their affiliation, carrying the rest. Nothing is asked once the plane
// has left the face-up set: an affiliation it can no longer give is not
// chosen.
func askPlaneAffiliationLocked(g *game.Game, kind string, source, plane uuid.UUID, players []uuid.UUID) {
	if _, ok := g.UntilPlaneswalkAwayDuration(plane); !ok {
		return
	}
	values := planeAffiliationValues[kind]
	for i, p := range players {
		if pl := g.PlayerByIDForEffect(p); pl == nil || pl.Eliminated {
			continue
		}
		opts := make([]game.ChoiceOption, 0, len(values))
		for _, v := range values {
			opts = append(opts, game.ChoiceOption{Label: v})
		}
		carry := append([]uuid.UUID{plane}, players[i+1:]...)
		if g.QueueOptionPickForEffect(game.OptionPickPrompt{
			Chooser:  p,
			Source:   source,
			Question: planeAffiliationQuestion(kind),
			Options:  opts,
			ThenKey:  planeAffiliationPick[kind],
			Carry:    carry,
		}) != uuid.Nil {
			return
		}
	}
}

// planeAffiliationQuestion heads each open question.
func planeAffiliationQuestion(kind string) string {
	switch kind {
	case game.AffiliationCollege:
		return "Enroll in a Strixhaven college"
	case game.AffiliationClan:
		return "Choose a Tarkir clan"
	}
	return "Choose"
}

// Apply asks every player, starting with the planar controller, for an
// affiliation the plane that is the item's source gives.
func (c PlaneAffiliationChoice) Apply(ctx *Context) error {
	g := ctx.Game
	plane := ctx.Source()
	if _, ok := g.UntilPlaneswalkAwayDuration(plane); !ok {
		return nil
	}
	players := PlayersInTurnOrderFrom(g, ctx.Controller())
	if len(players) == 0 {
		return nil
	}
	if !c.Secret {
		askPlaneAffiliationLocked(g, c.Kind, plane, plane, players)
		return nil
	}
	opts := make([]game.ChoiceOption, 0, len(c.Values))
	for _, v := range c.Values {
		opts = append(opts, game.ChoiceOption{Label: v})
	}
	asks := make([]game.VoteAsk, 0, len(players))
	for _, p := range players {
		asks = append(asks, game.VoteAsk{Voter: p})
	}
	return g.StartSecretChoicesForEffect(game.SecretChoicePrompt{
		Controller: ctx.Controller(),
		Source:     plane,
		Question:   c.Question,
		Options:    opts,
		Asks:       asks,
		Then:       planeAffiliationVote[c.Kind],
		Carry:      []uuid.UUID{plane},
	})
}
