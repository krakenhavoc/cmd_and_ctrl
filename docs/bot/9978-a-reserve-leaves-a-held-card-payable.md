# A mana reserve leaves a held card payable (#9978, #10000, S75)

The mana keep (`keep_mana.go`) and the turn plan's reserve (`plan_keep.go`, #8821) take a
reserve's sources from the least flexible ones. Where the reserve and the cast together
spend every source, those narrow sources go to the reserve, and the cast taps the
flexible ones a held card needed:

- **#10000** (seed 15110601, T6): Kamber, the Plunderer `{3}{B}`, with the plan's
  Predators' Hour `{1}{B}` next. Two Swamps were reserved, so Kamber tapped Spectator
  Seating and Isolated Chapel, and the held Thrilling Discovery `{R}{W}` was stranded.
  A reserve of Seating and Chapel pays Predators' Hour too, four Swamps pay Kamber, and
  the two lands left pay Predators' Hour **or** Thrilling Discovery.
- **#9978** (seed 15130201, T7): Killer Service reserved Plains, Island, Plains for
  Final-Word Phantom `{2}{U}` and tapped Command Tower, which stranded Mission Briefing
  `{U}{U}`. Island, Command Tower and Plains pay the Phantom or the Briefing. In seed
  15110400, T6, Infernal Grasp spent both Swamps beside Garruk's Uprising's reserve, and
  Deadly Dispute was stranded.

With `Config.ReserveKeepsHeldCard`, `sparePick` (`keep_mana_held_spare.go`) scores a
reserve by how many other held cards the sources left after the cast still pay, each on
its own. The held cards are instants and flash cards, plus the rest of the hand in the
bot's own main phase, but not the spell being paid or the plan's members. When no pick
leaves any held card payable, the score is how many of their colours the sources left
make. A pick of no more sources that scores higher replaces the first pick. The first
pick wins every tie, so a board where no other pick does better is paid as before.

Between two picks that each leave one held card payable, the first is kept. A
hand-labelled position (`tap-reserve-26fa5367-1044-s0`) keeps both blue duals for
Counterspell rather than Path of Ancestry, which makes one more colour.

`heuristic-without:ReserveKeepsHeldCard` turns it off; `BaselineConfig` leaves it off.
[Measurement](../bot-measurements/9978-a-reserve-leaves-a-held-card-payable.md).
