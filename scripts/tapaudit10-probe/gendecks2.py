import json,random,re,sys
S=sys.argv[1]
d=json.load(open(S+'/cards.json'))
cat={l.split('\t')[0] for l in open(S+'/catalog.tsv')}
std={}
for c in d:
    if c.get('legalities',{}).get('standard')=='legal' and c['oracle_id'] in cat and c.get('layout') not in ('token','emblem','art_series'):
        std.setdefault(c['name'],c)
std=list(std.values())
def ci(c): return set(c.get('color_identity',[]))
def mv(c): return c.get('cmc',0)
BASIC={'W':'Plains','U':'Island','B':'Swamp','R':'Mountain','G':'Forest'}
combos=['WU','UB','BR','RG','GW','WB','UR','BG','RW','GU','WUB','UBR','BRG','RGW','GWU','WBG','URW','BGU','RWB','GUR']
out=[]
for k,col in enumerate(combos):
    rng=random.Random(42000+k)
    C=set(col)
    lands=[c for c in std if 'Land' in c['type_line'] and 'Basic' not in c['type_line'] and ci(c)<=C]
    multi=[c for c in lands if len(ci(c))>=2]
    rng.shuffle(multi)
    # prefer lands producing >=2 of our colours
    nl=[]; cnt=0
    for c in multi:
        if cnt>=(18 if len(col)==2 else 20): break
        n=min(4,(18 if len(col)==2 else 20)-cnt); nl.append((c,n)); cnt+=n
    util=[c for c in lands if len(ci(c))<=1 and 'Add {C}' in c.get('oracle_text','')]
    rng.shuffle(util)
    for c in util[:2]: nl.append((c,2)); cnt+=2
    nonland=[c for c in std if 'Land' not in c['type_line'] and ci(c)<=C and ci(c) and mv(c)<=6 and 'X' not in c.get('mana_cost','')]
    gold=[c for c in nonland if len(ci(c))>=2]
    ramp=[c for c in nonland if mv(c)<=3 and ('Add {' in c.get('oracle_text','') or 'Treasure' in c.get('oracle_text',''))]
    rng.shuffle(gold); rng.shuffle(ramp)
    rest=[c for c in nonland if c not in gold]; rng.shuffle(rest)
    picks=[]
    picks+=ramp[:3]
    picks+=[c for c in gold if c not in picks][:4]
    # ensure each colour has single-colour cards with double pips
    for x in col:
        mono=[c for c in rest if ci(c)=={x} and c not in picks]
        picks+=mono[:2 if len(col)==3 else 3]
    pool=[c for c in rest if c not in picks]
    while len(picks)<9: picks.append(pool.pop())
    picks=picks[:9]
    spells=[(c,4) for c in picks]
    ns=sum(n for _,n in spells)  # 36
    nland=60-ns
    basics=nland-cnt
    per=basics//len(col); extra=basics-per*len(col)
    bl=[(BASIC[x],per+(1 if i<extra else 0)) for i,x in enumerate(col)]
    out.append((col,k,nl,spells,bl))
def gq(s): return json.dumps(s)
with open(sys.argv[2],'w') as f:
    f.write('package botarena\n\nimport (\n\t"github.com/krakenhavoc/cmd_and_ctrl/server/internal/decks"\n\t"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"\n)\n\n// Probe only (tapaudit10): Standard audit decks. Never merge.\n\nfunc init() {\n\twideDecks = append(wideDecks')
    for col,k,_,_,_ in out: f.write(', ta10bDeck%02d'%k)
    f.write(')\n}\n\n')
    for col,k,nl,spells,bl in out:
        f.write('var ta10bDeck%02d = decks.Deck{\n\tFormat: game.FormatStandard, ID: "ta10b-%02d-%s", Name: "ta10b-%02d-%s", Archetype: "audit", Identity: %s, Summary: "tapaudit10 Standard audit deck.",\n\tMainboard: []decks.Card{\n'%(k,k,col.lower(),k,col.lower(),gq(''.join(x for x in 'WUBRG' if x in col))))
        for c,n in nl+spells:
            idn=''.join(x for x in 'WUBRG' if x in ci(c))
            f.write('\t\t{Name: %s, OracleID: %s, Identity: %s, Count: %d},\n'%(gq(c['name'].split(' // ')[0]),gq(c['oracle_id']),gq(idn),n))
        for b,n in bl:
            f.write('\t\t{Name: %s, Identity: %s, Count: %d, Basic: true},\n'%(gq(b),gq([x for x,v in BASIC.items() if v==b][0]),n))
        f.write('\t},\n}\n\n')
for col,k,nl,spells,bl in out:
    print(k,col,'| lands:',', '.join('%dx %s'%(n,c['name']) for c,n in nl),'| spells:',', '.join(c['name'] for c,_ in spells),'| basics',bl)
