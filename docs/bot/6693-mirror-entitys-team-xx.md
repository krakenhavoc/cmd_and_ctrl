# Mirror Entity's team X/X (#6693, S75)

Mirror Entity's "{X}: Until end of turn, creatures you control have base
power and toughness X/X" declared only the `pump` answer, so it was priced
by the {X} proxy (`ActivateBase + SpellPerMana × X`) as a mana sink. In 48
decision-logged games it was activated before blockers in every game it
was out, and once for X=1 on a team an earlier activation had made 9/9,
which turned Baneslayer Angel and the rest into 1/1s for the attack (the
later effect wins, CR 613.7). The row now declares `TeamBaseX`, and with
`Config.PriceTeamBaseX` (on, `team_base_x.go`) it is priced by the combat it
changes once blocks are made, the way #6598 prices a team pump: each of
the bot's creatures in combat becomes X/X, so an attacker's damage through,
the blockers it now kills or no longer kills, its own death or survival, a
blocker's kill and its survival, and `LethalBonus` when the damage now
reaches a defender's life. A creature bigger than X shrinks, priced as a
loss. In the bot's declare attackers step with no attacker its defender
can block it is priced the same; anywhere else it is worth nothing, and
X=0 is every creature of the bot's. X/X is read as the power and
toughness, so an anthem or a counter on top is not counted.
`BaselineConfig()` turns it off; `heuristic-nobasex` seats today's
heuristic without it.

Jolrael, Mwonvuli Recluse's "{4}{G}{G}: Until end of turn, creatures you
control have base power and toughness X/X, where X is the number of cards
in your hand" was offered in 52 windows of #3615's judged13 games and
taken in none (#6665): it declared only the `pump` answer, so it kept the
flat activation price less its six mana. It now declares `team_base_x`
with `team_base_x_hand`, and with `Config.PriceTeamBaseXHand` it is
priced as Mirror Entity's row, X the cards in the bot's hand (the
activation moves no card). Off, the row keeps the flat price;
`BaselineConfig()` and `heuristic-nohandx` turn it off.
