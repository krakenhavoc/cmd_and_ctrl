# No tie-break for removal in the discard (#6768, S75)

Nothing changed in the bot. Two keep floors for removal were dropped before
(45.8% and 48.6% head to head). What was left to try was smaller: when a
removal spell the bot can cast and a card that is no answer keep the same
price, the other card goes. This is why that rule was not built, and what each
remaining window of [the replay](6768-a-cheaper-flashback-in-the-discard.md)
is.

The five games were played again on `98c3df32e`, and the bot at `765f2e0939`
was asked every window its seat had in the rounds up to the discard, in order.
The old views lack wire fields added since.

| window | today | is it a mistake? |
|---|---|---|
| B 11022, seq 920 | **no longer reached** | In the end step just before, the bot now casts Lightning Bolt at Emeria Angel with its one open Mountain (`ReleaseBeforeCleanup`, #6969; with that switch off it passes as it did). Seven cards are left and nothing is discarded. |
| B 11037, seq 300 | Path to Exile over Boros Signet, 1.00 each | No. Round 2, two lands, a five-colour deck with four-drops in hand. The Signet was cast the next turn and Silverquill the turn after. |
| B 11023, seq 637 | Path to Exile (0.60) under Loxodon Warhammer (0.75) | Yes, a small one: a three-mana Equipment with no creature out does less. The seat never found a white source and died on two lands, so it changed nothing. |
| A 11013, seq 1153 | Pongify (1.00) under Rhystic Study (2.10) and Divination (3.00) | Yes. Divination is the weakest card in a hand led by Tatyova, and Consecrated Sphinx came down on the next opponent's turn. Today that turn opens with other casts, so this exact hand may not come up. |
| A 11037, seq 743 | Pongify (1.00) under Rampaging Baloths (1.33) | Yes. Two lands, none in hand: the Baloths are four mana short and Pongify is castable. The bot kept Rapid Hybridization and cast it at Consecrated Sphinx. |
| seed 123160, the London mulligan's bottom | Path to Exile (1.00) under Wrath of God (1.44) and Amulet of Vigor (1.80), again on this build | Yes. The judge puts Amulet or Wrath on the bottom. |

Only the first two are ties, and the rule is wrong in both. In B 11037 it
throws away the ramp. In B 11022 it is worse than doing nothing: with Fellwar
Stone going first, Bolt is no longer the card the cleanup would take, so the
end step holds it, Emeria Angel stays, and a card is still discarded.

The rule was tried in a scratch build (a castable instant answer, as
`instantAnswer` reads one, wins a tie) to check that, and to see how often it
would fire:

| run | hand-size discards | an instant answer among the discarded | tied with a kept card that is no answer |
|---|---:|---:|---:|
| the strength suite, 2751 positions | 24 | 2 | 0 |
| 24 games (12 deals, both seatings), curated A–C, seeds 676840–676843, today's bot in all four seats, two of them without `CompanionWaits` | 46 | 13 | 3 |

The three are two different hands, one of them seen in both seatings: Beast
Within against Kodama's Reach at 24 mana sources, where the rule would be
right, and Swan Song against Mind Stone on three sources, where it would not.
The suite passes 2405 of 2751 (the pin 821) with the rule and without it, and
no answer differs. No head to head was played: at three windows in 24
games it could not show anything.

What is left is a price gap, not a tie. A 11013, A 11037 and B 11023 would need
removal priced above its mana value, which is the floor that measured worse
twice, or a steeper discount for a card several mana away with no land in
hand, which nobody has measured. Seed 123160 needs the catalog to declare what
Amulet of Vigor's trigger wants, since its row says only "Untap it".
