# Kwain's tap is a card for each player (#8310, S75)

Kwain, Itinerant Meddler's "{T}: Each player may draw a card, then each player
who drew a card this way gains 1 life" declared only `value`, so it took the
flat activation price (+0.50). The group-hug seat tapped it in an opponent's
end step whenever it had nothing better to do, which gave a card to each of
three opponents for its own one: four times in two of bot135's games (seed
13500000's rounds 4, 5 and 6, and seed 13500200's round 10). Temple Bell's
"{T}: Each player draws a card" had the same gap until #7764.

The row now declares `EachPlayerDraws: 1`, so `Config.PriceFixedSymmetricDraws`
(`symmetric_draw.go`) prices it as it prices the Bell: the bot's own card by
the room in its hand, and each live opponent's card as a gift at the
opposition weights. Each opponent is taken to draw, because each one may and
a card is worth more than declining. The life each drawer gains is not priced.
With its own draw punisher out (`ownPunisherDrain`), the bot taps Kwain when
the drain pays. Pinned by `judged-1ba17e34-508-s3`, whose frozen view carries
the declaration.
[Measurement](../bot-measurements/8310-kwains-tap.md).
