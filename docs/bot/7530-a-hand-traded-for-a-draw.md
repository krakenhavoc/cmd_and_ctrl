# A hand traded for a draw (#7530, S75)

`Config.PriceHandSwaps` (on, `hand_swap.go`) answers "you may exile your
hand and draw N" (Wheel of Potential asks every player, Herigast, Erupting
Nullkite its caster) by what the hand is worth against the draw: each card
in hand at `cardValue`, each card drawn at `drawValue`, less an opponent's
per-draw punisher. The prompt says what a yes does (`accept_exiles_hand`
and `accept_draws`, from `MayChoice.ExilesHand` and `HandDraws`); the
answer itself is unchanged. Before it the accept branch won at its flat
price, and data54 saw 16 of 16 players say yes, 12 of them giving up four
to six cards for three. `heuristic-handswapblind` seats today's heuristic
without the rule.
