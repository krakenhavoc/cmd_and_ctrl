# Judged games, judged102: late game, commanders and Oathbreaker (#3615, S75)

24 all-heuristic four-seat games on develop `831d5b612` (roll-up 123). They
were judged on the bot's late-game and commander decisions: when it recasts a
commander, whether it holds Mother of Runes back unless the attack is lethal,
what its tutors and Entomb take, and, at the Oathbreaker table (ADR 0249,
#8522), when it casts its signature spell. Table *t* (1–3) played 8 games at
seeds 10200000 + 100·*t* + *g*, *g* = 0–7 (`--rotate --lockstep --block-grace
0 --decision-log --decision-log-mode all --oracle-text`, turn budget 40). T3
was played with `--format oathbreaker`. Decks came from the `work/s82-cards`
dump. Its 35 `reversible_card` printings were flattened to their front face,
its art-series rows dropped and its doubled `X // X` names cut. There were 0
stalls and 0 draws. Commander games ran 7 to 17 rounds and Oathbreaker games
6 to 8.

| table | decks |
|---|---|
| T1 | boros-voltron, mono-white-weenie, mono-black-aristocrats, esper-control |
| T2 | golgari-reanimator, mono-black-aristocrats, atraxa-superfriends, wubrg-dragons |
| T3 (Oathbreaker) | oathbreaker-chandra-bolt, oathbreaker-garruk-overrun, oathbreaker-chandra-bolt, oathbreaker-garruk-overrun |

## The scans

- **Mother of Runes.** I read all 5 of her activations and her 3 casts.
  - 3 activations answered something on the stack. Two saved Danitha: one
    in the bot's end step and one in an opponent's main phase, where she
    gave protection from black against a black trigger. The third saved
    an Elephant from Y'shtola's 2 damage to each opponent.
  - Each of the 3 casts came after a bigger play in the same mana.
  - **The other 2 activations are #8610.** Both times she was tapped in
    the bot's own declare-attackers step to give a 1/1 Human protection
    from the one colour that could block it. That was 1 damage at a seat
    on 40 (+0.50, #4302's "spare mana in combat"). She then stayed tapped
    through every opponent's turn. In 10200102, round 8, Adeline was a
    19/4 at home, and Feed the Swarm was in the only opponent's hand.
- **Tutors and Entomb.** I read 5 tutor picks and 1 Entomb.
  - Demonic Tutor took Reanimate with Wurmcoil Engine already binned
    (10200102). Zombify and Dread Return were tied, and Reanimate is the
    cheapest of the three.
  - Diabolic Tutor took Sheoldred, the Apocalypse heads-up, and Rise of
    the Dark Realms with 9 lands, Cabal Coffers among them.
  - Twice the tutor took Wurmcoil Engine.
  - Entomb, in an opponent's end step on round 2, put Wurmcoil Engine in
    the graveyard for the deck's reanimation.
  - None of these is a clear miss.
- **Commander recasts.** Seats that left a commander in the command zone
  for 3 or more rounds with a cast on offer each spent the mana on a bigger
  play:
  - Adeline lost to Baneslayer Angel, Elspeth, Archangel of Thune and
    Emeria Angel.
  - Atraxa lost to four planeswalkers.
  - Meren lost to Noxious Gearhulk, Sheoldred and Avenger of Zendikar.
  - Twice Meren lost to removal held up instead (#6596's hold). That is
    the hold-or-develop question #8348 asks, which my prompt excluded.

  Every "put it into the command zone?" answer was yes.
- **Oathbreaker signature spells.**
  - Lightning Bolt was cast 16 times. 9 were at Garruk, the opposing
    Oathbreaker, 5 were lethal at a player, 1 was at a Legion Warboss in
    an opponent's turn, and 1 was at a player's face in the bot's own main
    phase. That last cast (10200305, round 6) went in response to an
    opponent's Rancor return trigger. `SignatureSpellWaits` doesn't hold a
    cast while an opponent's item is on the stack. Chandra was on 1
    loyalty, so the end-step window might not have come, and I filed
    nothing.
  - Overrun was cast 6 times. 4 were lethal. One in 10200307 killed
    Chandra (5 loyalty). **One is #8615**: in 10200302, round 4, it was
    cast for +3 on a lone 1/1 Arbor Elf at a seat on 15.

| window | kind | seed, table, round | issue |
|---|---|---|---|
| `judged-d034b373-1715-s3` | saver tap | 10200102, T1, round 8 (mono-white-weenie) | #8610 (fixed) |
| `judged-0b2042b5-571-s0` | saver tap | 10200107, T1, round 4 (mono-white-weenie) | #8610 (fixed) |
| `judged-31a08980-656-s1` | signature spell | 10200302, T3, round 4 (oathbreaker-garruk-overrun) | #8615 (fixed) |
| `judged-31a08980-1064-s1` | signature spell, lethal | 10200302, T3, round 7 (oathbreaker-garruk-overrun) | #8615 (kept) |

## #8610: a saver's evasion grant waits for a kill

`Config.SaverEvasionNeedsKill` (`saver_evasion_kill.go`, branch
`feat/bot-r11-judged102-1`). Before it, #8454's idle-tap gate
(`saver_idle_tap.go`) counted any protection evasion as a gain. Now the grant
counts as evasion only when the attack it joins could kill:

- every attacker at that player connecting (double strike counted) reaches
  the player's life;
- or the pick's own commander damage reaches the limit;
- or the attackers at a planeswalker reach its loyalty.

Poison attacks are left as before.

| measurement | result |
|---|---|
| the two windows | develop taps Mother. The branch passes. `TestSaverKeepsHerTapShortOfAKill8610` checks both with the switch on and off |
| the kill side | `TestSaverEvasionCountsAtAKill8610`: the same window with the defender on 1 life still counts the grant as evasion |
| head to head, two chairs on against two off, both seatings, lockstep, turn budget 40: T1 (above) at 10210000–015, and mono-white-weenie, golgari-reanimator, boros-voltron, atraxa-superfriends at 10210100–115 | 32 / 64, 50.0% (Wilson 38.1–61.9%). Each policy won both seatings of 1 deal, and the other 30 deals split. 0 stalls |
| `boteval strength --seeds 4 --seed 10220000` against the pin `7f9090ce8b6f` | identical to develop `831d5b612` game for game (24 of 24): 16 / 24, 66.7% (46.7–82.0%), Elo +120, pairs 5 / 1 / 6. The suite has 2756 of 2952 on the branch and 2754 on develop with the two positions in the tree (pin 908). The two #8610 windows pass, and nothing else changes |

## #8615: a signature spell's team pump is priced at its attack

`Config.SignaturePumpAtItsAttack` (`signature_spell_pump.go`, branch
`feat/bot-r11-judged102-2`). It applies to a cast from the command zone of
the bot's own team-pump signature spell, declaring nothing else priced. Such
a cast now leaves out the mana-value proxy unless `finisherCastValue` prices
it as lethal. In the window the proxy was 4.30 of Overrun's +5.50, beside
1.20 of attack. #7697 keeps the proxy beside a Commander deck's Overrun,
which a kill the lethal check misses needs
(`finisher-lethal-d97e91d9-1266-s0`). A signature spell spends no card,
though, and each cast adds {2} to the next.

| measurement | result |
|---|---|
| the windows | `judged-31a08980-656-s1`: develop casts Overrun. The branch casts something else. `judged-31a08980-1064-s1`: the lethal Overrun is still cast. Both are in `TestSignaturePumpAtItsAttack8615` and `TestSignaturePumpKeepsItsKill8615` |
| Oathbreaker head to head: decks garruk, garruk, chandra, chandra, with each policy on one Garruk and one Chandra deck; both seatings, lockstep, turn budget 40, seeds 10215000–031 | 30 / 64, 46.9% (Wilson 35.2–58.9%). Each policy won both seatings of 0 deals (on) and 2 deals (off), and the other 30 split. Both of off's deals were won by its Chandra seat, which never casts Overrun. The Garruk seats cast Overrun 16 times with the switch (92 offers) and 30 times without (77 offers). They won 10 and 11 games of 64. 0 stalls |
| `boteval strength --seeds 4 --seed 10220000` against the pin | identical to develop `831d5b612` game for game (24 of 24): 16 / 24, 66.7% (46.7–82.0%), Elo +120, pairs 5 / 1 / 6. The suite has 2756 of 2952 on the branch and 2755 on develop with its two positions in the tree (pin 909). `judged-31a08980-656-s1` passes, and nothing else changes |
