import json,gzip,sys
d=json.load(gzip.open(sys.argv[1]))
n=0
for c in d:
    if c.get('layout')=='reversible_card' and c.get('card_faces'):
        f=c['card_faces'][0]
        for k in ('name','mana_cost','type_line','oracle_text','power','toughness','loyalty','colors','oracle_id','image_uris','cmc'):
            if k in f and f[k] is not None: c[k]=f[k]
        c['layout']='normal'; c.pop('card_faces',None); n+=1
json.dump(d,open(sys.argv[2],'w'))
print(n,len(d))
