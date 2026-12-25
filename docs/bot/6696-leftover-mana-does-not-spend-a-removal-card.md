# Leftover mana does not spend a removal card (#6696, S75)

ADR 0126 §5's leftover bar lets a move under `PassThreshold` go when all
it spends is mana that would empty anyway. A removal spell also spends
the card, and a card in hand keeps. In `judged-5b100a3a-218-s3` (#3615
round 9) the bot, on 40 life with Lightning Bolt, Lightning Strike and
Incinerate in hand, fired the Bolt at a lone 1/1 Carrion Feeder (+0.58)
in the end step before its turn because its one Mountain was untapped;
the blind judge kept it. With `Config.LeftoverKeepsAnswers` (on,
`leftover_answers.go`) a cast that aims removal at an opposing permanent
(`removalPick`: declared damage, an exile, or a statement that declares
`remove`) is not leftover-eligible and must clear `PassThreshold` on its
own price. It still is against an opponent's item on the stack and for a
pick in combat with the bot. `BaselineConfig()` turns it off;
`heuristic-leftoveranswers` seats today's heuristic without it. The
measurement is in
[the measurement](../bot-measurements/6696-leftover-mana-and-a-removal-card.md).
