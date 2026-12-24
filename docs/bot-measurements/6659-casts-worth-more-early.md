# Casts that are worth more the earlier they go (#6659)

Two switches, both in `plan_early.go` and described in the 2026-12-24
amendment for #6659 in [ADR 0136](../decisions/0136-planning-the-turns-mana.md):

- `Config.PlanDiscountTwoTurns`: the two-turn comparison weighs a permanent
  that makes a card the bot holds cheaper, so Goreclaw, Terror of Qal Sisma goes
  before Phyrexian Hydra. It reads the declarations of `PlanCostCuts` (#7614).
- `Config.PlanLandfallTwoTurns`: the two-turn comparison weighs a landfall payoff
  that would miss this turn's land, so Tatyova, Benthic Druid goes first.

**Strength suite.** Two judged positions pass that missed before, each only with
its switch on, and no position newly misses: `judged-29aa56f7-757-s1` and
`judged-7797184a-450-s0`. No view or label changed.

**The Tatyova window live.** The frozen view of `judged-29aa56f7-757-s1` predates
Frantic Search's `refunds_lands` (#6767). With today's declarations stamped on a copy,
the bot does not open with the judged move: it casts Frantic Search, then Tatyova, then
has the land left. Before this change it cast the Search and then Wurmcoil Engine. The
lands that pay for the Search untap, so Tatyova is still cast before the land drop, and
the bot sees two more cards first. The price is the Search itself and two discards.
`TestTatyovaBeforeWurmcoilWithTheSearchStamped` pins that line and the window after the
Search, with the two looted cards left out. The label accepts only the judged opening,
so a view re-captured today would not count as agreement.

The first version of the rule put off a Bite Down for Goreclaw in
`judged-c3ad5edc-1189-s2`; the rule that keeps removal in this turn came from that
miss.

**Games.** These are of the first version, on develop `639a9ca08`. It had its own
same-turn discount rule, which #7614 has since replaced, beside the two-turn one.
Today's bot against that version's two switches off, two seats each,
`boteval strength`, lockstep, turn budget 60, chairs swapped on every deal. Decks:
mono-green-stompy (Goreclaw), simic-ramp (Tatyova), izzet-spellslinger and
mono-blue-artifacts. The two switches were not measured apart.

| seeds | games | wins with the switches | without | share | 95% CI |
|---|---:|---:|---:|---:|---|
| 6659000–6659007 | 16 | 6 | 10 | 37.5% | 18.5%–61.4% |
| 6659008–6659015 | 16 | 8 | 8 | 50.0% | 28.0%–72.0% |
| 6659016–6659023 | 16 | 9 | 7 | 56.2% | 33.2%–76.9% |
| all | 48 | 23 | 25 | 47.9% | 34.5%–61.7% |

No stalls and no draws.

The version merged was then played for 16 games on develop `bb5e82b69`, seeds
6659100–6659107, same decks, against
`heuristic-without:PlanDiscountTwoTurns+PlanLandfallTwoTurns`: 8 wins each, every
deal split, no stalls.

**What the games cannot show.** 48 games cannot tell a small gain from a small
loss; this result is even within its noise and is not evidence that the bot wins
more. Kept for the plays it corrects, not for the games: Goreclaw first in
one window, and Tatyova ahead of Wurmcoil Engine and the land in the third.
