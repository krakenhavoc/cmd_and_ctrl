# #7553: Stalking Leonin's secret choice of an opponent

**What changed.** "Secretly choose an opponent" was answered with the first
opponent listed. The prompt now says what the card does with that player, and
for Stalking Leonin and Guardian Archon the bot names the opponent with the most
power to attack with. Emissary of Grudges' choice is priced by the existing
`PricePlayerChoices`. The bot no longer narrates its answer to a secret prompt.

**Switch.** `Config.PriceDefensePicks`; off with
`heuristic-without:PriceDefensePicks`. The narration fix has no switch.

**Games.** Four seats, two chairs a side, lockstep, each deal played twice with
the chairs swapped, six deals a table, seeds 7553000 to 7553005, no stalls.
Tables: mkc-deadly-disguise (it holds the Leonin), blc-animated-army,
otc-most-wanted, m3c-creative-energy; and mkc-deadly-disguise, dsc-jump-scare,
blc-peace-offering, otc-quick-draw.

| current side | against | games | wins | share (95% Wilson) |
|---|---|---:|---:|---|
| with the change | the switch off | 24 | 12 | 50.0% (31.4% to 68.6%) |
| with the change | `heuristic-pinned` | 24 | 20 | 83.3% (64.1% to 93.3%) |
| develop `2b256bb622` | `heuristic-pinned` | 24 | 20 | 83.3% (64.1% to 93.3%) |

**Suite.** 2092 of 2549 before (develop `2b256bb622`) and after, no new misses.
"After" is the branch with #7548 and #7552 too, as are the games.

**Why it is kept.** The unit test shows the biggest attacker named where the old
rule took the first in the list. Nothing measured got worse.

**What the games cannot show.** Any gain. The two seatings of a deal ended on
different turns in 1 of the 12 deals and had the same winning seat in all 12:
one card in a 99-card deck is seldom cast. The lead over the pin is develop's
own. 24 games would not see a change of a few points.
