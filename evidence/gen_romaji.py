"""Folder-name Hepburn parity from the pinned production Pykakasi version.

Generator of testdata/golden/romaji.json, moved out with the package (2026-12-17). Run it from this
checkout against an interpreter that carries Pykakasi 2.3.0 (the app container on javrename, or any venv
with the pinned version): python evidence/gen_romaji.py - root=parents[1], so the fixture lands in
testdata/golden/. The References block records each source module's hash, so romaji_test.go refuses to
replay cases against a stale reference tree beside it (evidence/pykakasi/ must be refreshed together).
"""
import hashlib,json,random,re
from pathlib import Path
import pykakasi
root=Path(__file__).resolve().parents[1];rng=random.Random(20261202);converter=pykakasi.Kakasi()
texts=['','投稿','写真','音楽','動画','テスト','漢字','東京都','髙橋','ヴァイオリン','ｶﾞｯﾂﾎﾟｰｽﾞ','スーパー','Hello  World!!','ABC😀DEF','AéB','投稿2026年12月','Hello\x1cWorld','𠀋','神社','人々','一日中','a\\b/c']
texts += [chr(c) for a,b in [(0,0x200),(0x300,0x530),(0x2000,0x2070),(0x3000,0x3100),(0xff00,0xfff0),(0x1b150,0x1b168)] for c in range(a,b)]
texts += [chr(c)+suffix for c in [0x3400,0x4e00,0x9fff,0xe000,0xf000,0xffff,0x10000,0x10fffd,0xe0100,0xfe00,0xfe01,0xfe02] for suffix in ['','a','漢字']]
kanwa=converter._jconv._kanwa._jisyo_table
words=[word for table in kanwa.values() for word in table]
texts += rng.sample(words,1500)
conditions=[before+word for table in kanwa.values() for word,values in table.items() for _,con in values if con for before in con]
texts += rng.sample(conditions,min(150,len(conditions)))
kana='あいうえおかきくけこさしすせそたちつてとなにぬねのはひふへほまみむめもやゆよらりるれろわをんゃゅょっぁぃぅぇぉがぎぐげごヴーｶﾞﾂｯｰ'
texts += [''.join(rng.choices(kana,k=rng.randrange(1,30))) for _ in range(1000)]
for _ in range(1500):
 text=''
 for _ in range(rng.randrange(1,8)):
  c=rng.randrange(0x110000)
  if not 0xd800<=c<=0xdfff:text+=chr(c)
 texts.append(text)
texts += ["漢"+selector*n+suffix for selector in ["\ufe00","\ufe01","\U000e0100","\U000e0101"] for n in range(1,5) for suffix in ["","a","字"]]
cases=[]
for text in texts:
 c=dict(text=text)
 try:
  segments=[row['hepburn'] for row in converter.convert(text)];safe=re.sub(r'\s+','-',' '.join(segments)).lower();safe=re.sub(r'[^a-z0-9-]','',safe);safe=re.sub(r'-+','-',safe).strip('-');c.update(segments=segments,safe=safe)
 except Exception as e:c['exception']=type(e).__name__
 cases.append(c)
base=Path(pykakasi.__file__).parent
(root/'testdata/golden/romaji.json').write_text(json.dumps(dict(references={name:hashlib.sha256((base/name).read_bytes()).hexdigest() for name in ['kakasi.py','kanji.py','scripts.py','properties.py']},cases=cases),ensure_ascii=False,indent=2)+'\n',encoding='utf-8')
print('Generated',len(cases),'romaji cases')
