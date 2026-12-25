# A draw each player gets (#6714, S75)

Folio of Fancies' "{X}{X}, {T}: Each player draws X cards" declared only
`value`, so it took the flat activation price whatever its X and whoever
drew. In #3615's round 9 the group-hug seat activated it in its own
upkeep at 6 and 7 life (X=5, X=8), holding Supreme Verdict, Propaganda
and Ghostly Prison and a hand of 11 to 35 cards: each opponent drew as
many as it did, and the main phase's mana was gone (five windows, judged
wrong blind). The row now declares `each_player_draws_x`, and with
`Config.PriceSymmetricDraws` (on, `symmetric_draw.go`) the bot's own X
is priced as `draw_value.go` prices a draw, by the room in its hand (with
no maximum hand size, Folio's own static, the room of a seven-card
hand), and each live opponent's X is a gift priced by `giftsValue` at
the opposition weights, as a draw given to a targeted opponent is. At a
four-seat table that is never worth it, and the bot holds its mana for
the main phase. `BaselineConfig()` turns it off; `heuristic-freedraws`
seats today's heuristic without it.

Folio's other row mills each opponent for the cards in their hand. A card or
an activated row declares that as `each_opponent_mills` (Fractured Sanity 14)
or `each_opponent_mills_counted` (#7655). With `Config.PriceDeckingMills`
(on, `decking_mill.go`) each live opponent whose whole library it takes adds
`LethalBonus`, since they lose at their next draw (CR 704.5b). Any other
mill adds nothing and the move keeps its flat price. With
`Config.DeckingMillBeforeMain` (on) an activation that decks an opponent
also goes in the bot's own upkeep or draw step, past
`ActivationsWaitForMain`: only another kill is a better use of the mana, and
waiting lets the opponents spend the hand it counts or remove its source.
A replacement of the mill and a graveyard that shuffles back are not read.
Both are off in `BaselineConfig()`, and `heuristic-without:<switch>` seats
today's heuristic without one.
[Measurement](../bot-measurements/7655-a-decking-mill-and-a-sweeps-damage.md).

A printed number each player draws is priced the same way with
`Config.PriceFixedSymmetricDraws` (on, #7764, #3615 data62). The purpose
declares it as `each_player_draws`: Temple Bell's "{T}: Each player draws a
card" 1, Vision Skeins 2. Before, the Bell got the flat activation price
and was tapped at 7 and 3 life with three opponents (seed 7930800), and in
a duel on five turns running (seed 7930705). It now prices below passing in
both. With the bot's own draw punisher out (`ownPunisherDrain`), it is
tapped when the drain pays. Faerie Mastermind's `{3}{U}` row declares
nothing: its own trigger pays the bot for the opponent's second card, which
this price can't see. `heuristic-without:PriceFixedSymmetricDraws` turns it
off; `BaselineConfig` leaves it off.

**The bot's own triggers on a card it hands an opponent** (#7681,
`Config.CreditOwnDrawTriggers`, on, `own_draw_triggers.go`). Loran of the
Third Path's "You and target opponent each draw a card" was the bot's card
less the opponent's, even with Consecrated Sphinx and Smothering Tithe on
the bot's side. Wherever `giftsValue` prices cards an opponent draws, each
of the bot's triggered rows that declares `fires: opponent_draw` now adds
its `draws` for each of those cards, in the hand room left after the cards
the same move draws the bot, and its `tokens` at `TokenWeight`. A token
counts half while that opponent has open mana, since the only such row, the
Tithe's, lets them pay {2} instead. With the Sphinx out and four cards in
hand the bot draws with Loran; with nine in hand it still passes, because
most of the cards would be discarded (`judged-ef3707ec-1685-s2`, a known
miss). `BaselineConfig()` turns it off;
`heuristic-without:CreditOwnDrawTriggers` seats today's heuristic without
it. [Measurement](../bot-measurements/7681-own-triggers-on-a-given-draw.md).

**An each-player draw under the bot's own draw punisher** (#6724,
`Config.PriceOwnDrawPunishers`, on, `symmetric_draw.go`). Scrawling
Crawler's "Whenever an opponent draws a card, that player loses 1 life"
now declares `fires: opponent_draw` with `drawer_loses_life: 1`, as
Sheoldred's and Nekusar's rows do, so an opponent's heuristic charges its
own draws under the bot's Crawler (#6920). From the bot's side, an
each-player draw of X now also adds what its own punishers take: X times
their life at each live opponent, at `DamageToOpponent` a point, and
`LethalBonus` for each seat it kills, as `xDrainCastValue` prices
Exsanguinate. Folio of Fancies for X=1 with the Crawler out kills a seat
on 1; priced as a gift of a card to each opponent it was −0.60, and the
bot passed (`judged-ca6e3e44-1248-s0`, whose frozen view now carries the
Crawler's declaration, as #6655's and #6696's refreshes did; it leaves
`known-misses/`).
`BaselineConfig()` turns it off; `heuristic-blindpunishers` seats today's
heuristic without it.
