# Casts that are worth more the earlier they go (#6659)

Two switches, both in `plan_discount.go` and described in the 2026-12-23
amendment for #6659 in [ADR 0136](../decisions/0136-planning-the-turns-mana.md):

- `Config.PlanCastDiscounts`: the turn plan and its two-turn comparison read a
  permanent's declared `cast_discount`, so Goreclaw, Terror of Qal Sisma goes
  before the creatures it makes cheaper. 20 cards declare one.
- `Config.PlanLandfallTwoTurns`: the two-turn comparison weighs a landfall payoff
  that would miss this turn's land, so Tatyova, Benthic Druid goes first.

**Strength suite.** Three judged positions pass that missed before, each only with
its switch on, and no position newly misses: `judged-29aa56f7-757-s1`,
`judged-7797184a-450-s0` and `judged-84c081bf-405-s1`. The two Goreclaw views were
frozen before the declaration existed. `cast_discount` was added to them, and nothing
else in them or their labels changed.

**The Tatyova window live.** The frozen view of `judged-29aa56f7-757-s1` predates
Frantic Search's `refunds_lands` (#6767). With today's declarations stamped on a copy,
the bot does not open with the judged move: it casts Frantic Search, then Tatyova, then
has the land left. Before this change it cast the Search and then Wurmcoil Engine. The
lands that pay for the Search untap, so Tatyova is still cast before the land drop, and
the bot sees two more cards first. The price is the Search itself and two discards.
`TestTatyovaBeforeWurmcoilWithTheSearchStamped` pins that line and the window after the
Search, with the two looted cards left out. The label accepts only the judged opening,
so a view re-captured today would not count as agreement.

As a check, `cast_discount` was also stamped on a copy of all 720 positions that show
one of the cards. The first version of the rule put off a Bite Down for Goreclaw
in `judged-c3ad5edc-1189-s2`; the rule that keeps removal in this turn came from
that miss. After it, the stamped copy had no new miss either.

**Games.** `heuristic` against
`heuristic-without:PlanCastDiscounts+PlanLandfallTwoTurns`, two seats each,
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

**What the games cannot show.** 48 games cannot tell a small gain from a small
loss; this result is even within its noise and is not evidence that the bot wins
more. Kept for the plays it corrects, not for the games: Goreclaw first in
two windows, and Tatyova ahead of Wurmcoil Engine and the land in the third.
