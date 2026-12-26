package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// convert_pick.go is Config.PriceConvertPicks (#6764): a choose_cards
// prompt whose named card, one exiled with the asking permanent, goes to
// its owner's graveyard and makes a token for it.
//
// Currency Converter's "{T}: Put a card exiled with this artifact into its
// owner's graveyard. If it's a land card, create a Treasure token. If it's
// a nonland card, create a 2/2 black Rogue creature token." asks for the
// card only after the tap is paid. The prompt said nothing about what the
// pick does, so every answer took choose_cards' flat 0.5, and the
// enumerator's first, the empty answer, won: "choose nothing" 12 of 12 in
// #3615's round 12 and judged22's `judged-edc8a9d9-2098-s0`. The prompt now
// declares `choose_destination: "graveyard_for_token"`
// (game.ChooseGraveyardForToken), and each pick is priced as its token:
//
//   - a land card is a Treasure, foodTreasureValue's price: a mana
//     source's worth while the hand holds a card the bot's sources cannot
//     yet cast, half that otherwise;
//   - any other card is a 2/2 creature token, priced as the body it is.
//
// Choosing nothing is 0: the card stays exiled, and the activation that
// asked is already spent.

// chooseGraveyardForToken is game.ChooseGraveyardForToken on the wire.
const chooseGraveyardForToken = "graveyard_for_token"

// convertTokenPower and convertTokenToughness are the 2/2 a nonland card
// makes.
const convertTokenPower, convertTokenToughness = 2, 2

// valueConvertPick scores one answer to a graveyard_for_token pick by the
// tokens its named cards make. The second return is false when the rule
// has no opinion: the Config is off, or the prompt declares another
// destination.
func (p *Policy) valueConvertPick(st *state, ch *protocol.PendingChoiceView, named []string) (float64, bool) {
	if !p.cfg.PriceConvertPicks || ch == nil || ch.ChooseDestination != chooseGraveyardForToken {
		return 0, false
	}
	opts := make(map[string]*protocol.CardView, len(ch.Options))
	for i := range ch.Options {
		opts[ch.Options[i].InstanceID] = &ch.Options[i]
	}
	var v float64
	for _, id := range named {
		c := opts[id]
		if c == nil {
			continue
		}
		v += st.convertTokenValue(p.cfg, isLand(c))
	}
	return v, true
}

// convertTokenValue is the token a converted card makes: a Treasure for a
// land card, a 2/2 creature token for any other.
func (st *state) convertTokenValue(cfg Config, land bool) float64 {
	if land {
		// #8389 (convert_treasure_cast.go): or one that casts a hand
		// card this main phase.
		if st.handNeedsMana() || st.treasureCompletesCast(cfg) {
			return st.w.ManaSource
		}
		return st.w.ManaSource / 2
	}
	token := protocol.CardView{Power: convertTokenPower, Toughness: convertTokenToughness, IsToken: true, Controller: st.me, TypeLine: "Token Creature — Rogue"}
	return st.w.CreatureValue(&token)
}
