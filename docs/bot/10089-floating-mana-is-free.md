# Floating mana nothing else can spend is free (#10089, S75)

Mana already in the bot's pool empties at the end of the step (CR 500.4). The heuristic
still priced spending it as if it cost something, so in tap112's audit it let floating
mana empty twice where a move on offer would have spent it:

- **Wayfarer's Bauble** (seed 11210101, T5): Thran Dynamo paid the Bauble's `{1}` and
  `{C}{C}` floated. The Bauble's `{2}, {T}, Sacrifice` priced −0.60, below passing, and
  the mana emptied. `floating_crack.go` (roll-up 166, bot323) cracks a one-shot source
  whose row the floating mana pays entirely.
- **Thieving Skydiver** (seed 11210108, T4): kicked for X=1 (`{2}{U}`) from an Island and
  Thran Dynamo, which floats a `{C}`. X=2 (`{3}{U}`) taps the same two sources and also
  reaches Simic Signet. `stealXWaste` (`enter_steal_x.go`, #8259) charged X=2 0.01 for the
  mana of X its steal didn't need. `payment_float.go` works out what the cheapest payment
  of a cost taps (a source adds all its mana at once, so Thran Dynamo is three mana or
  none), and `stealXWaste` charges an X by the mana it taps past the smallest X that taps
  as much. X=2 then costs no more than X=1 and is taken. With four one-mana lands, X=2
  taps one more land and X=1 is still taken.

`Config.FloatingManaIsFree` (`config_mana.go`) switches both. Before it, the Bauble half
rode on `IdleManaNow`. `heuristic-without:FloatingManaIsFree` turns it off;
`BaselineConfig` leaves it off. The patch is bot323's, posted on #10089.
[Measurement](../bot-measurements/10089-floating-mana-is-free.md).
