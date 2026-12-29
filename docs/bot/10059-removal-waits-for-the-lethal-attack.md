# Removal waits for the lethal attack (#10059, S75)

In seed 2727403 (precon table 4), round 8, dsc-endless-punishment was on 7
life in its neighbour's precombat main phase, holding Bedevil with its mana
open. That seat's creatures able to attack were a face-down 2/2, Gnarlwood
Dryad and another face-down 2/2: 7 power, and the bot had no untapped
creature. The seat then cast Winter, Cynical Opportunist and Yedora, Grave
Gardener, both summoning sick. The bot cast Bedevil at Winter, `atBestPick`
(#6767) moved it to Yedora, and the three creatures attacked for exactly 7.
Bedevil at the Dryad once attackers were declared would have left it on 3.

Before combat, nothing tied the cast to the attack that was coming.
`AttackKeepsShield` (#8197) reads an attack only once it is declared, and
`bestPickOf` compares an attacker with the card's best pick only in combat.

With `Config.LethalSwingKeepsRemoval` (`lethal_swing_hold.go`), the bot
passes instead of casting when all of these hold:

- it's an opponent's turn, before that seat's attackers are declared;
- the cast is an instant, not a permanent spell, and all its targets are
  opposing permanents that can't join the attack;
- every creature on that side able to attack (untapped, not summoning sick,
  with power, without defender or "can't attack") kills the bot through its
  untapped creatures, read by `crackBackPower`, which errs toward lethal. It
  still kills with the targets gone;
- the window offers the same card at one of those creatures, and that
  creature gone, the attack falls short of the bot's life.

An opponent's spell on the stack, or an ability aimed at the bot, its
permanents or one of the attackers to come, sets the hold aside: the cast
may be answering it. Once attackers are declared, the hold no longer applies.
`bestPickOf` keeps a lethal attack's answer on the attacker.

It is part of the #8362 look-ahead series (look27). `BaselineConfig()` turns
it off, and `heuristic-without:LethalSwingKeepsRemoval` seats today's
heuristic without it.
