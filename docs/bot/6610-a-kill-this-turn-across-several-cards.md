# A kill this turn across several cards (#6610, S75)

Judged positions (#3615) showed the bot missing kills that no single
card makes and casting a value spell instead: Exsanguinate for 8 with
Y'shtola's cast trigger, then 12 power into an empty board; Kessig
Flamebreather and Firebrand Archer, then Lightning Strike doubled by
Veyran; Akroma's Will making three angels lethal through the one
blocker. With `Config.SearchLethal` (on), in the bot's own main phase
with an empty stack, `lethal_search.go` looks for a set of the casts on
offer (mana-only costs, `planEligible`) that kills an opponent this
turn, and casts its first piece with the reason `lethal line: <cards>
kills <seat> (<n> to spare)`:

- burn and life loss a target entry deals an opponent, `damage_each_opponent`
  and an X drain (`lose_life_each_opponent_x`);
- the bot's cast payoffs (`purpose.cast_payoff` on a "whenever you cast"
  row: Kessig Flamebreather, Firebrand Archer, Guttersnipe, Y'shtola),
  on the battlefield or cast first in the line, once per spell of their
  kind and once more per `instant_sorcery_extra_triggers` (Veyran) for
  an instant or sorcery; a creature cast pays the bot's
  `creature_enter_payoff` rows (Purphoros);
- before combat, an all-in swing of the whole team at the seat, pumped by
  the set's team pumps (`team_pump`, now also on a spell's mode: Akroma's
  Will) and target pumps, with hasty creatures it casts, against the
  seat's best blocks. That swing counts double strike twice and lets no
  blocker stop an attacker with protection from one of its colours
  (`lethalCombat`), which `lethalPush` and the finisher price
  (`teamLethal`) now also use.

The set must be payable from the bot's sources in the turn plan's mana
model; a line that needs a mana creature's mana counts that creature
tapped, not attacking. A sweep of the bot's own creatures in a line
leaves it no attack, a move aimed at the bot's own permanent (other
than a pump) is no piece, nor is any move the scorer prices below
nothing unless it is the damage itself, and infect counts no life. Among the sets that kill, the one that kills the most seats wins,
then the one with the most damage to spare (Akroma's Will with both
modes over Boros Charm's 4 to the face), then the fewest cards. A seat
the attack alone kills is left to the attack. The search is bounded: it
runs only when every piece together could kill some seat, over at most
8 cards, 4 moves a card and sets of 4 cards.

In the declare-attackers step, when the attackers already declared kill
every opponent still in the game (`TrimLethalPush` has secured them all),
the swing wins the game, and each spare attacker that adds damage
through the seat's best blocks joins it at the seat with the least to
spare, with the reason `attack: the swing wins the game, margin at the
thinnest kill`. `BaselineConfig()` turns both off;
`heuristic-nolethalsearch` seats today's heuristic without them. The
measurement is in
[the measurement](../bot-measurements/6610-a-kill-this-turn-across-several-cards.md).

With `Config.MarginAtAnswerableKill` (#6970), when no seat is left in
the push and the attackers already declared kill a seat whose defender
has an untapped mana source and a card in hand (a flash blocker, removal,
a fog), with less damage to spare than the most one of those attackers
puts through, each spare attacker that adds damage through the seat's
best blocks joins that kill (`marginAttack`) before any goes elsewhere,
with the reason `attack: margin at a kill its defender can still
answer`. The reserve kept home at low life still stays home. Before, two
Human tokens went at another seat for chip damage, and a flashed-in
Shimmer Myr left the target on exactly 2. `heuristic-nokillmargin` turns
it off; `BaselineConfig` leaves it off.
With `Config.MarginReadsAnswerMana` (#7150) a defender whose untapped
permanents make one colourless mana at most can't answer: nearly no answer is
cast for {C}. Off in `BaselineConfig`.
