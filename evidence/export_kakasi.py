"""Export installed, pinned Pykakasi dictionaries to data for the native Go port.

This is the generator of data.json.gz, moved out together with the package it feeds (2026-12-17). It
reads library assets only, through the application's container (the place the pinned Pykakasi 2.3.0 is
installed); it never imports the backup app or changes its service. Outputs land in the package root
(data.json.gz, COPYING, NOTICE) and beside this script (evidence/pykakasi/data-meta.json). After an
output change: commit the new dictionary, and TestPinnedDictionaryExport keeps embedded bytes and
export_sha256 honest from there on.
"""
import base64,hashlib,json,subprocess,urllib.request
from pathlib import Path
root=Path(__file__).resolve().parents[1]
script='''import base64,gzip,hashlib,json,pathlib,pickle,pykakasi,importlib.metadata
from pykakasi.scripts import Sym2
p=pathlib.Path(pykakasi.__file__).parent/"data"
names=["kanwadict4.db","itaijidict4.db","hepburnhira3.db","halfkana3.db"]
raw={name:(p/name).read_bytes() for name in names};d={name:pickle.loads(data) for name,data in raw.items()}
symbols={str(c):Sym2("a").convert_a(chr(c))[0] for c in range(65536) if Sym2.isRegion(chr(c))}
kanwa={key:[[word,values] for word,values in table.items()] for key,table in d["kanwadict4.db"].items()}
conditions={type(con).__name__:repr(con)[:200] for table in d["kanwadict4.db"].values() for values in table.values() for yomi,con in values if con is not None}
hira_max=d["hepburnhira3.db"].pop("_max_key_len_");d["halfkana3.db"].pop("_max_key_len_",None)
data=dict(hira_max=hira_max,kanwa=kanwa,itaiji=d["itaijidict4.db"],hira=d["hepburnhira3.db"],half=d["halfkana3.db"],symbols=symbols)
compressed=gzip.compress(json.dumps(data,ensure_ascii=False,separators=(",",":")).encode(),mtime=0)
print(json.dumps(dict(version=importlib.metadata.version("pykakasi"),sha256={name:hashlib.sha256(data).hexdigest() for name,data in raw.items()},conditions=conditions,data=base64.b64encode(compressed).decode())))
'''
r=subprocess.run(['ssh','-o','ConnectTimeout=8','javrename','wsl -e docker exec -i github-backup-web python -'],input=script.encode(),capture_output=True,check=True);data=json.loads(r.stdout);payload=base64.b64decode(data.pop('data'));out=root;data['export_sha256']=hashlib.sha256(payload).hexdigest();data['exporter_sha256']=hashlib.sha256(Path(__file__).read_bytes()).hexdigest();(root/'evidence/pykakasi').mkdir(parents=True,exist_ok=True);(out/'data.json.gz').write_bytes(payload);(root/'evidence/pykakasi/data-meta.json').write_text(json.dumps(data,indent=2)+'\n',encoding='utf-8')
license=urllib.request.urlopen('https://raw.githubusercontent.com/miurahr/pykakasi/v2.3.0/COPYING',timeout=30).read();(root/'evidence/pykakasi/COPYING').write_bytes(license);(out/'COPYING').write_bytes(license)
(out/'NOTICE').write_text('Pykakasi 2.3.0 native Go adaptation (2026-12-02).\nOriginal source copyright 2011-2021 Hiroshi Miura <miurahr@linux.com>.\nGPL-3.0-or-later; see COPYING.\nSource: https://codeberg.org/miurahr/pykakasi\nPinned reference source and data hashes: evidence/pykakasi/.\nGo implementation and JSON dictionary representation are modified versions.\nRegenerate data with evidence/export_kakasi.py against the pinned library version, and the case fixture (testdata/golden/romaji.json) with evidence/gen_romaji.py.\n',encoding='utf-8')
print('Exported Pykakasi',data['version'],len(payload),'bytes; conditional readings:',data['conditions'])
