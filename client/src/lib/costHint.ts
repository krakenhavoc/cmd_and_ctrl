// costHint.ts — #8889: the sentence over a cost picker (the sacrifice
// sheet and its other verbs), written for the label the server sent.
//
// The two kinds of cost send two kinds of label. An ability's is the
// noun ("a creature", "an untapped creature you control"); a spell's is
// the printed clause ("Sacrifice a creature", "Buyback—Sacrifice a
// land"), which already has its verb.

// A clause that opens the label, or follows a keyword or another part of
// the cost: "Kicker—Forage: sacrifice a Food".
const CLAUSE =
  /(?:^|[—:,]\s*)((?:sacrifice|exile|return|tap|untap|reveal|behold|blight|unattach)\b.*)$/i;

// A keyword with no clause of its own ("Casualty 1", "Bargain"), and not
// a noun: those start small, or with a number or an X.
const KEYWORD_ONLY = /^[A-Z][a-z]/;

// costPickHint is "Sacrifice a creature to cast Village Rites." for a
// spell, and "Sacrifice a creature to pay for this ability." with no
// castName.
export function costPickHint(verb: string, label: string, castName?: string): string {
  const pays = castName ? `to cast ${castName}.` : "to pay for this ability.";
  const clause = CLAUSE.exec(label)?.[1];
  if (clause) return `${clause.charAt(0).toUpperCase()}${clause.slice(1)} ${pays}`;
  if (castName && KEYWORD_ONLY.test(label)) {
    return `${label}: choose what to ${verb.toLowerCase()} ${pays}`;
  }
  return `${verb} ${label} ${pays}`;
}
