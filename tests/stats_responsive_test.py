"""Regression: stats use the content area and all rows survive pagination/resizing."""
from pathlib import Path
from playwright.sync_api import sync_playwright
import json, os
root=Path(__file__).resolve().parents[1]
html=(root/'ui.html').read_text(encoding='utf-8')
state=json.loads((root/'docs/examples/report.json').read_text(encoding='utf-8'))
# Use application's demo export and expand to include long labels and IPv6 addresses.
assert state['stats']
state['running']=False
base=state['stats'][0]
state['targets']=[{'id':f't{i}','label':f'Ukazkovy cil {i} - dlouhy nazev DNS serveru','ip':f'2001:db8:abcd:1234:5678:90ab:cdef:{i+1:x}'} for i in range(12)]
state['stats']=[{**base,'id':t['id']} for t in state['targets']]
state['samples']=[]
mock='<script>const statFixture='+json.dumps(state,ensure_ascii=False).replace('</','<\\/')+';let statsResponse={...statFixture,targets:[],stats:[],started:"0001-01-01T00:00:00Z",ended:"0001-01-01T00:00:00Z",demo:false};window.fetch=async u=>u==="state"?{ok:true,json:async()=>statsResponse}:{ok:false,status:404};</script>'
with sync_playwright() as p:
    browser=p.chromium.launch(executable_path=os.getenv('CHROMIUM_PATH') or None,args=['--no-sandbox','--disable-dev-shm-usage'])
    page=browser.new_page(viewport={'width':1266,'height':862});errors=[];page.on('pageerror',lambda e:errors.append(str(e)))
    page.set_content(html.replace('<script>',mock+'<script>',1));page.wait_for_function('state!==null')
    page.locator('button.side-link[data-screen=statsScreen]').click()
    assert page.locator('#statsEmpty').is_visible() and not page.locator('#statsTable').is_visible()
    if os.getenv('NETANALYSTIC_SCREENSHOT_DIR'):page.screenshot(path=str(Path(os.environ['NETANALYSTIC_SCREENSHOT_DIR'])/'stats-empty.png'))
    page.evaluate('statsResponse={...statsResponse,running:true};render(statsResponse)')
    assert 'první výsledky' in page.locator('#statsEmptyTitle').inner_text()
    page.evaluate('statsResponse=statFixture;render(statsResponse)')
    assert not page.locator('#statsEmpty').is_visible()
    for w,h in [(1266,862),(1280,720),(1366,768),(1536,864),(900,640),(640,600),(420,550),(1920,1080)]:
        page.set_viewport_size({'width':w,'height':h});page.wait_for_timeout(100)
        seen=set();pages=0
        while True:
            pages+=1;assert pages<30
            info=page.evaluate('''()=>{const v=$('appViewport');return {width:v.clientWidth,sw:v.scrollWidth,height:v.clientHeight,sh:v.scrollHeight,overflow:+v.dataset.overflow,compact:$('statsScreen').classList.contains('compact-stats'),rows:[...$('stats').rows].filter(r=>r.getBoundingClientRect().height>0).map(r=>({name:r.cells[0].textContent,display:getComputedStyle(r).display,bounds:r.getBoundingClientRect().bottom,viewport:v.getBoundingClientRect().bottom,history:!!r.querySelector('button').getBoundingClientRect().height}))}}''')
            assert info['sw']<=info['width']+1 and info['sh']<=info['height']+1 and info['overflow']<=1,(w,h,info)
            assert info['compact']==(info['width']<1150),info
            for row in info['rows']:
                assert row['history'] and row['bounds']<=row['viewport']+1,(w,h,row)
                assert row['display']==('grid' if info['compact'] else 'table-row'),row
                assert row['name'] not in seen,(w,h,row)
                seen.add(row['name'])
            if w==1266 and pages==1 and os.getenv('NETANALYSTIC_SCREENSHOT_DIR'):page.screenshot(path=str(Path(os.environ['NETANALYSTIC_SCREENSHOT_DIR'])/'stats-1266.png'))
            if page.locator('#appNext').is_disabled():break
            page.locator('#appNext').click()
        assert len(seen)==12,(w,h,seen)
        print(w,h,'all 12 targets visible across',pages,'pages',flush=True)
    page.evaluate('statsResponse={...statFixture,stats:[],targets:[]};render(statsResponse)')
    assert page.locator('#statsEmpty').is_visible() and not page.locator('#statsTable').is_visible()
    assert not errors,errors
    browser.close()
