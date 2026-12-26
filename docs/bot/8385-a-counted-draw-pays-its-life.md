# A counted draw pays the life it loses (#8385, S75)

`Config.PriceDrawLife` (`draw_life.go`, in `config_cards.go`; off in
`BaselineConfig` and as `heuristic-without:PriceDrawLife`).

**What was wrong.** Champion of Dusk ("you draw X cards and you lose X life,
where X is the number of Vampires you control") prices its X cards by the tribe
since `PriceSubtypeCountedDraws`, but the X life was free. Beside eight Vampires
the bot paid 8 life for nothing it could see, and at 4 life beside three it would
cast the Champion and lose the game to its own trigger.

**What it does now.** `game.Purpose.DrawLosesLife` (additive, `draw_loses_life`
on the wire) says that a declared draw's controller also loses 1 life for each
card it draws, from the same count. `effects.CheckPurpose` refuses it without a
draw. Champion of Dusk declares it beside its counted draw. With the switch on,
the cast is charged that life at `LifeCostValue` (small at Commander totals,
steeper in the danger zone), and a draw that would take the bot to 0 or less is
priced as the loss of the game (CR 704.5a). `TestChampionOfDuskPaysTheLifeItLoses`
pins it: less at 40 life than free, more at 8 than at 40, and the loss of the
game at 4 beside three Vampires. With the switch off it is free.

**The strength-suite position.** `tribe-drain-90a3b57d-1883-s1` (gated on
`heuristic`) comes from seed 8386000's table, turn 11
(`lcc-blood-rites, mardu-vampires, lcc-blood-rites, mardu-vampires`, every seat
`heuristic-without:PriceSubtypeCountedDraws+PriceSubtypeDrains`). The mardu-vampires
seat has 12 mana, no Vampire out, six castable Vampires in hand and Edgar Markov
in the command zone. Leading with Malakir Bloodwitch drains each opponent 1, and
the seat did that. Today's bot casts Falkenrath Noble first, then Welcoming Vampire,
then the Bloodwitch. `TestMalakirBloodwitchGoesLastOnItsWindow` shows it leads
with the Bloodwitch again with `PriceSubtypeDrains` off.

In 104 four-seat games (seeds 8385900–8386051) no window had Champion of Dusk and a Vampire castable on
the same turn with the switch-off bot leading with the Champion. When the
Champion was held, it was behind non-Vampires, for the draw room. So the
position is the Bloodwitch's, the other half of the done-when's "Champion of
Dusk or Malakir Bloodwitch".

Measured in [../bot-measurements/8385-a-counted-draw-pays-its-life.md](../bot-measurements/8385-a-counted-draw-pays-its-life.md).
