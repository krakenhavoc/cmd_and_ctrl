# A mana reserve takes no mana its cost does not need (#9907, S75)

The mana keep (`keep_mana.go`) prices the sources a cast should leave untapped, and
#8821 (`plan_keep.go`) reserves the turn plan's next member first. A reserve's generic
mana is picked from the least flexible sources first, whatever each makes, so Sol Ring
taken last could pay one more mana than the cost needed. In seed 14711702, round 9, the
plan was Tributary Instructor {3}{G} → Curious Altisaur {3}{G} from four Forests, two
Plains and Sol Ring. Altisaur's reserve took a Forest, both Plains and Sol Ring (five
mana for four), which left three Forests that couldn't pay the Instructor, so the plan
reserved nothing. The auto-tapper then paid the Instructor with all four Forests, and
Altisaur was stranded for Mavren Fein.

With `Config.KeepReserveNoSpill` a reserve gives back each generic pick that the spill
covers, latest first. Altisaur keeps a Forest, a Plains and Sol Ring, and the Instructor
is paid with three Forests and a Plains.

Two of #9907's boards need more than this: a reserve through a Signet, and Sol Ring's
second mana floated to the next cast. They are #9941.

`heuristic-without:KeepReserveNoSpill` turns it off; `BaselineConfig` leaves it off.
[Measurement](../bot-measurements/9907-a-reserve-takes-no-mana-its-cost-does-not-need.md).
