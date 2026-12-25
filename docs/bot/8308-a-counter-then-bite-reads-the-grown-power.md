# A counter-then-bite reads the grown power (#8308, S75)

Archdruid's Charm's second bullet ("put a +1/+1 counter on target creature
you control. It deals damage equal to its power to target creature you
don't control") declared only `remove`, so the heuristic priced every
recipient as removed, whatever bit it. In bot136's counters audit (seed
1361006, turn 8, selesnya-tokens) the bot cast it at a 4/4 Beast (+7.26),
with Trostani (2/5, 3 after the counter) as the biggest biter, and the
Beast lived. Grumgully, the Generous (3/3) on the same board would have
died. #6700's `bites` couldn't be declared, since the biter's power as it
stands is one short.

A bite's target entry now declares the counters its biter gets first,
`biter_counters`, only beside `bites`
([ADR 0126](../decisions/0126-bots-that-play-their-decks.md), amendment of
2026-12-25). Archdruid's Charm declares 1 on its second bullet, and Felling
Blow and Domri's Ambush declare 1 through `effects.CounterThenBitePurpose`.
With `Config.PriceBiterCounters` (on, `bites.go`'s `biterCounters`, one line
in `target_purpose.go`), the recipient is priced by `damageCardValue` at the
biter's power plus those counters, unless the biter can't have counters. A
recipient that power doesn't kill is a chip. On the audit's board the
charm at Grumgully is priced 4.02, and at the Beast −1.20. Off
(`heuristic-without:PriceBiterCounters`, and `BaselineConfig()`) the bite
reads the biter's power as it stands, and the charm kills neither.

Hunt the Weak, Outmuscle, Struggle for Skemfar, Colossal Collision and
Vigorbloom Charm declare nothing yet. Some of them fight, which `bites`
doesn't say. Measured in
[8308-a-counter-then-bite-reads-the-grown-power](../bot-measurements/8308-a-counter-then-bite-reads-the-grown-power.md).
