# An attack that bounces off a blocker (#6795, S75)

An attack **bounces off** when the defender can block it with a creature
that survives the block and does not kill the attacker: nothing dies and
no damage gets through. `Config.AttackFreeBlocks` prices it at nothing,
so Y'shtola 2/4 into a lone 2/3 was passed (#6795's w112). The owner
decided on 2026-12-21 to narrow that without removing it:

- **Vigilance and no downside: attack.** It costs no blocker, the
  defender may choose not to block, and it has to respect a trick.
- **Attack triggers with value: count that value.**
- **Neither: no value.** Without vigilance it only costs a blocker.

With `Config.AttackBounceOff` (on, `attack_bounce_off.go`):

- A bounce-off needs a free blocker that survives without killing the
  attacker, and no blocker that kills it, alone or with every other
  blocker at the seat (a double block). A menace attacker is never one.
- A vigilant bounce-off with no downside is worth 0.10. A downside is any
  cost on the attack move (a tax, life, an exert), an opponent's
  attack-count trigger that fires (Aurelia), an opponent's trigger
  labelled for a creature that "attacks you", or a "sacrifice" trigger
  on the attacker itself (Runaway Carriage, Morkrut Necropod, Rotting
  Giant). The last two are read off the row's label, because the wire
  declares no purpose for them.
- The bot's attack triggers are priced on every attack it prices one at
  a time, a bounce-off or not, because they fire whichever seat is
  attacked: the attacker's `self_attacks` rows, a saddled Mount's
  `saddled_attacks` rows, the bot's `creature_attacks` rows, its
  `you_attack` rows on the first attacker and its own `player_attacks`
  rows at their count, one firing each (`firingValue` and the bodies of
  declared tokens, as a saddle prices its payoff). Nothing is counted
  twice: Hellrider's `damage_defender` stays `pingPrice`'s, and a team
  pump stays the kill and crack-back checks'.
- Like an attack at an open seat, the best bounce-off attack above zero
  with no downside is sent when no attack clears `PassThreshold`.

A vigilant bounce-off at an opponent's planeswalker is priced the same way
(`Config.WalkerBounceOff`, #7611, on; off in `BaselineConfig`;
`attack_walker_bounce.go`). The walker price had the defender's best block
keep the whole loyalty, so an attack every block stops was worth exactly
nothing there, and the bounce-off went at a player. In
`judged-41b97135-1738-s3` the vigilant 1/5 Ms. Bumbleflower attacked a
player on 37 for 1 beside that player's Garruk, Cursed Huntsman on 2
loyalty, though the same blockers stopped it either way. Now such an
attack, under the same checks, is worth 0.10 plus 0.10 times the share of
the loyalty it takes unblocked, so it outbids the player's bounce-off and
still no attack that deals damage, and it is sent as the attack with
nothing to lose. `heuristic-without:WalkerBounceOff` seats today's
heuristic with it off. The games are in
[the measurement](../bot-measurements/7611-a-vigilant-bounce-off-at-a-planeswalker.md).

A row that counts its tokens off its source as it fires
(`tokens_counted`, as Elenda's dies trigger does, #6917) is priced with
`Config.AttackCountedTokens` (#7381, on; off in `BaselineConfig` and the
arena's `heuristic-attacktokensflat`). Jacked Rabbit's attack trigger
now declares `{fires: self_attacks, tokens_counted: source_power}` with
1/1 tokens: a 2/3 Rabbit's attack makes two 1/1 Rabbits. On
blc-peace-offering's round 4 (`judged-20d9b08a-650-s0`, judged36's seed
951706) the Rabbit stayed home with two seats whose blockers could not
kill it, where the pin attacked. With the tokens priced it attacks one
of them. Neither the attack reserve (#7284) nor the crack-back kept it
home: the trigger was unpriced.

An attack trigger that makes a token copy can kill a seat no combat damage
reaches (`Config.AttackCopyKill`, #7381, on; off in `BaselineConfig`;
`attack_copy_kill.go`). Satya, Aetherflux Genius declares `copies_creature`
and Pyrogoyf `entry_power_damage`, so with a tapped Pyrogoyf 6/7 and an
opponent on 3 life behind five blockers, Satya attacks that opponent and the
copy's entry deals it 6 before blocks (`judged-64736e7c-1923-s1`). The kill is
claimed only when one firing covers the opponent's life. The copy's power is
read without counters, and a legendary creature is no candidate. The
damage itself is priced as the entering creature's power
(`Config.PriceEntryPowerDamage`, #7381, on; off in `BaselineConfig`;
`entry_power_damage.go`): it was priced as removal of whatever it named, so
with an opponent on 6 both 6s went at a 10/10 that neither kills. The games are in
[the measurement](../bot-measurements/7381-an-attack-triggers-copy-that-kills.md).

The keep-home price is unchanged (#6652). `BaselineConfig()` turns it
off; `heuristic-nobounceoff` seats today's heuristic with it off. The
measurement is in
[the measurement](../bot-measurements/6795-attacks-that-bounce-off-a-blocker.md).
