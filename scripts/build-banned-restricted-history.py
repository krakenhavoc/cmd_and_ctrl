#!/usr/bin/env python3
"""Build server/internal/cards/banned_restricted_history.json (S82, #6479, Q33 (a)).

Every card ever banned or restricted in a sanctioned Constructed format, keyed
by Scryfall oracle_id, one entry per announcement that banned or restricted it.

Usage (from the repository root):

  python3 -I scripts/build-banned-restricted-history.py \
      <magic-search-engine checkout> <scryfall default-cards.json> <out.json> [as-of date]

Sources, in order (see server/internal/cards/banned_restricted_history.md):
  1. the announcement history kept by mtg.wtf (github.com/taw/magic-search-engine,
     MIT), exported by its bin/export_banlist_history to index/banlist_history.json:
     one record per Wizards banned-and-restricted announcement with its date and
     the announcement URL on magic.wizards.com (or its archive);
  2. Scryfall's current legalities in the bulk file, as a floor: a card banned or
     restricted now in a listed format but absent from (1) is added, dated as of
     the bulk file.
"""
import json
import re
import subprocess
import sys
from collections import defaultdict

# magic-search-engine format name -> our key. Only formats Wizards sanctions or
# runs (paper DCI / Wizards Play Network formats, MTG Arena and MTGO formats,
# and Commander, whose list Wizards has managed since 2024 and announces with
# the others). Community formats (Duel Commander, Premodern, Penny Dreadful,
# Old School, PreDH, Oathbreaker, Gladiator, Pauper Commander) are left out.
TAW_FORMATS = {
    "standard": "standard",
    "pioneer": "pioneer",
    "modern": "modern",
    "legacy": "legacy",
    "vintage": "vintage",
    "pauper": "pauper",
    "extended": "extended",
    "historic": "historic",
    "timeless": "timeless",
    "alchemy": "alchemy",
    "brawl": "brawl",
    "standard brawl": "standardbrawl",
    "competitive brawl": "competitivebrawl",
    "commander": "commander",
    "ice age block": "iceageblock",
    "mirage block": "mirageblock",
    "tempest block": "tempestblock",
    "urza block": "urzablock",
    "masques block": "masquesblock",
    "mirrodin block": "mirrodinblock",
    "innistrad block": "innistradblock",
}
SKIPPED_TAW = {"duel commander", "premodern", "unsets"}

# Scryfall legality key -> our key, for the floor.
SCRYFALL_FORMATS = {
    "standard": "standard",
    "pioneer": "pioneer",
    "modern": "modern",
    "legacy": "legacy",
    "vintage": "vintage",
    "pauper": "pauper",
    "historic": "historic",
    "timeless": "timeless",
    "alchemy": "alchemy",
    "brawl": "brawl",
    "standardbrawl": "standardbrawl",
    "competitivebrawl": "competitivebrawl",
    "commander": "commander",
}

# A status that bans or restricts the card. "banned_as_commander" (Commander's
# old "banned as a general" list, e.g. Braids, Cabal Minion) and
# "banned_as_companion" (Lutri) are bans in that format, kept with their
# qualifier. "conjurable" and "specialized" (Alchemy-only rules) and "legal"
# (an unban) are not.
BANS = {"banned", "restricted", "banned_as_commander", "banned_as_companion"}

NOT_GAME = {"token", "double_faced_token", "emblem", "art_series", "vanguard", "scheme", "planar"}


def main():
    taw, dump, out = sys.argv[1], sys.argv[2], sys.argv[3]
    as_of = sys.argv[4] if len(sys.argv) > 4 else "2026-11-23"
    sha = subprocess.run(["git", "-C", taw, "rev-parse", "HEAD"], capture_output=True, text=True, check=True).stdout.strip()
    commit_date = subprocess.run(["git", "-C", taw, "log", "-1", "--format=%cs"], capture_output=True, text=True, check=True).stdout.strip()
    with open(f"{taw}/index/banlist_history.json") as f:
        history = json.load(f)
    with open(dump) as f:
        cards = json.load(f)

    card_list = []  # reversible printings, rewritten with their face's identity
    by_name = {}  # full card name -> oracle ids
    by_face = {}  # a face's name -> oracle ids, used only when no card has the full name
    names_of = {}
    for c in cards:
        if c.get("layout") in NOT_GAME or c.get("set_type") == "token":
            continue
        if not c.get("oracle_id") and c.get("layout") == "reversible_card":
            # A reversible printing (Secret Lair) carries its oracle id and
            # name on each face; both faces are the same card.
            face = c["card_faces"][0]
            c = dict(c, oracle_id=face.get("oracle_id"), name=face["name"], type_line=face.get("type_line", ""))
            card_list.append(c)
        if not c.get("oracle_id"):
            continue
        if c.get("type_line", "").startswith("Token"):
            continue
        oid = c["oracle_id"]
        names_of[oid] = c["name"]
        by_name.setdefault(c["name"].lower(), set()).add(oid)
        for face in c.get("card_faces") or []:
            by_face.setdefault(face["name"].lower(), set()).add(oid)

    unknown = set(history) - set(TAW_FORMATS) - SKIPPED_TAW
    if unknown:
        sys.exit(f"unclassified magic-search-engine formats: {sorted(unknown)}")

    entries = defaultdict(list)
    unmatched = set()
    for tf, key in TAW_FORMATS.items():
        file_url = f"https://github.com/taw/magic-search-engine/blob/{sha}/search-engine/lib/ban_list/{tf.replace(' ', '_')}.rb"
        for ann in history.get(tf, []):
            for name, status in ann["changes"].items():
                if status not in BANS:
                    continue
                oids = by_name.get(name.lower()) or by_face.get(name.lower())
                if not oids and re.fullmatch(r".+ \([a-f]\)", name):
                    # Unfinity's lettered variants ("Scavenger Hunt (a)"): the
                    # history names each; every variant of the name is listed,
                    # so each letter lists them all.
                    oids = by_name.get(name[:-4].lower())
                if not oids:
                    unmatched.add((tf, name))
                    continue
                if len(oids) > 1 and not name.endswith(")"):
                    sys.exit(f"{name} names {len(oids)} oracle ids")
                e = {
                    "format": key,
                    "status": status,
                    "date": ann.get("date") or "",
                    "source": ann.get("url") or file_url,
                }
                if not ann.get("date"):
                    e["note"] = "on the format's first list; the start date is not recorded"
                if ann.get("comment"):
                    e["note"] = ann["comment"]
                for oid in oids:
                    entries[oid].append(dict(e))
    if unmatched:
        sys.exit("names not in the dump: " + "; ".join(f"{f}: {n}" for f, n in sorted(unmatched)))

    floor = 0
    for c in cards + card_list:
        oid = c.get("oracle_id")
        if oid not in names_of:
            continue
        for sf, key in SCRYFALL_FORMATS.items():
            st = c.get("legalities", {}).get(sf)
            if st not in ("banned", "restricted"):
                continue
            if any(e["format"] == key and (e["status"] == st or e["status"].startswith("banned")) for e in entries[oid]):
                continue
            entries[oid].append({
                "format": key,
                "status": st,
                "date": as_of,
                "source": "https://magic.wizards.com/en/banned-restricted-list",
                "note": f"current status in Scryfall's bulk data of {as_of}; the announcement that made it is not in the history",
            })
            floor += 1

    out_cards = []
    for oid in sorted(entries, key=lambda o: (names_of[o], o)):
        es = sorted({json.dumps(e, sort_keys=True) for e in entries[oid]})
        es = sorted((json.loads(e) for e in es), key=lambda e: (e["format"], e["date"], e["status"]))
        if not es:
            continue
        out_cards.append({"oracle_id": oid, "name": names_of[oid], "entries": es})

    doc = {
        "about": "Every card ever banned or restricted in a sanctioned Constructed format (S82 S11-15, #6479, owner answer Q33 (a)): the pool of Spike, Tournament Grinder's \"a card you own from outside the game that has been banned or restricted in a Constructed format\". One entry per announcement that banned or restricted the card in a format, with its date and source URL. See banned_restricted_history.md for sources, coverage and how to rebuild it.",
        "built": as_of,
        "history_source": f"https://github.com/taw/magic-search-engine/blob/{sha}/index/banlist_history.json",
        "history_commit_date": commit_date,
        "floor_source": f"Scryfall bulk data of {as_of} (current legalities)",
        "formats": sorted(set(TAW_FORMATS.values())),
        "cards": out_cards,
    }
    with open(out, "w") as f:
        json.dump(doc, f, indent=1, ensure_ascii=False)
        f.write("\n")
    n = sum(len(c["entries"]) for c in out_cards)
    print(f"{len(out_cards)} cards, {n} entries ({floor} from the Scryfall floor)", file=sys.stderr)


if __name__ == "__main__":
    main()
