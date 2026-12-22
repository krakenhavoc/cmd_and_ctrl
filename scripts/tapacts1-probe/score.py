import json,re,sys
cards={}
for c in json.load(open(sys.argv[1])):
    cards.setdefault(c['name'],c)
act=re.compile(r'(?m)^[^"\n]*\{[0-9XWUBRGC][^:\n]*\}[^:"\n]*:')
rows=[]
for l in open(sys.argv[2]):
    if not l.startswith('DECK\t'): continue
    _,did,names=l.rstrip('\n').split('\t')
    x=eq=ab=inst=0
    for n in names.split('|'):
        c=cards.get(n)
        if not c or 'Land' in c.get('type_line',''): continue
        o=c.get('oracle_text','') or ''
        if 'X' in (c.get('mana_cost') or ''): x+=1
        if 'Equip' in o: eq+=1
        if any('Add {' not in m.group(0) and 'Equip' not in m.group(0) for m in act.finditer(o)): ab+=1
        if 'Instant' in c['type_line'] or 'Flash' in o: inst+=1
    rows.append((2*x+2*eq+ab+inst,did,x,eq,ab,inst))
for r in sorted(rows,reverse=True): print(*r)
