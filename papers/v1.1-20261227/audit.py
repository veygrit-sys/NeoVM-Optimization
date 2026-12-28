"""Validate paired manuscripts, rendered pages, formulas, numbers and citations."""
import re, sys, fitz, numpy as np
from pathlib import Path
p=Path(sys.argv[1]) if len(sys.argv)>1 else Path('.')
def norm(s):return re.sub(r'\s+','',s)
def inspect(lang):
 f=next(p.glob(f'*_{lang}_*tex')); s=f.read_text()
 l=f.with_suffix('.log').read_text()
 assert not any(x in l for x in ['Overfull','Missing character','Undefined control','LaTeX Error','undefined references'])
 d=fitz.open(f.with_suffix('.pdf'))
 math=[norm(x) for x in re.findall(r'\\begin\{equation\}(.*?)\\end\{equation\}',s,re.S)]
 refs=set(re.findall(r'\\href\{([^}]+)\}',s))
 texts='\n'.join(x.get_text() for x in d)
 for i,page in enumerate(d):
  t=page.get_text(); assert len(t)>100 and '\ufffd' not in t and '\x00' not in t
  img=page.get_pixmap(alpha=False,colorspace=fitz.csRGB)
  a=np.frombuffer(img.samples,dtype=np.uint8).reshape(img.height,img.width,3)
  y,x=np.where(a[:,:,0]<175)
  assert min(x)>15 and max(x)<img.width-14 and min(y)>14 and max(y)<img.height-10
  assert np.array_equal(a[:,:,0],a[:,:,1]) and np.array_equal(a[:,:,1],a[:,:,2])
  assert np.mean(a[:,:,0]==255)>.66
 keys=(['780,520','2.06','0.54','17152','9320','500'] if 'NeoVM' in f.name else ['247,376','3.06','106.0','34.66','2420','2,420','86'])
 for k in keys:
  assert k in norm(s), (lang,k)
  assert k in norm(texts), (lang,k)
 assert refs == {x['uri'] for page in d for x in page.get_links() if 'uri' in x}
 print(lang,len(d),'pages;',len(math),'equations;',len(refs),'reference links; numeric anchors and rendering OK')
 return math,refs
a,b=inspect('JA'),inspect('EN')
assert a==b
print('Both languages: equation bodies and reference URIs match.')
