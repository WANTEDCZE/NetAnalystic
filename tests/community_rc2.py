"""Linux integration: local HTTP API, plus GUI navigation using its actual demo data."""
from pathlib import Path
from playwright.sync_api import sync_playwright
from urllib.request import Request, urlopen
import io, json, os, subprocess, tempfile, zipfile
root=Path(__file__).resolve().parents[1]
with tempfile.TemporaryDirectory() as tmp:
    binary=Path(tmp)/'netanalystic'
    subprocess.run(['go','build','-o',str(binary),'.'],cwd=root,check=True)
    proc=subprocess.Popen([str(binary)],env={**os.environ,'XDG_CONFIG_HOME':tmp},stdout=subprocess.PIPE,stderr=subprocess.PIPE,text=True)
    try:
        url=proc.stdout.readline().strip()
        assert url.startswith('http://127.0.0.1:'),url
        origin=url.split('/',3)[0]+'//'+url.split('/',3)[2]
        def get(path):
            with urlopen(url+path,timeout=10) as r:return r.read()
        def post(path,body=None):
            with urlopen(Request(url+path,data=json.dumps(body or {}).encode(),headers={'Origin':origin,'Content-Type':'application/json'},method='POST'),timeout=10) as r:assert r.status==204
        post('demo');state=json.loads(get('state'));assert state['demo'] and any(e.get('target_id') for e in state['events'])
        histories={t['id']:json.loads(get('history?id='+t['id']+'&ttl=0')) for t in state['targets']}
        post('archive-save');archives=json.loads(get('archives'));assert len(archives)==1 and archives[0]['demo'] and not archives[0].get('recovered')
        if os.getenv('NETANALYSTIC_EXPORT_DEMO'):
            d=root/'docs';z=zipfile.ZipFile(io.BytesIO(get('export')))
            for name in z.namelist():
                if name.endswith(('.json','.csv','.txt')): (d/'examples'/Path(name).name).write_bytes(z.read(name))
            (d/'examples'/'private-summary.json').write_bytes(get('private-summary'))
            (d/'sample-report.pdf').write_bytes(get('pdf'))
        html=(root/'ui.html').read_text(encoding='utf-8')
        fixture=json.dumps({'state':state,'histories':histories,'archives':archives},ensure_ascii=False).replace('</','<\\/')
        mock="<script>const rc2fixture="+fixture+";window.fetch=async (url)=>{if(url==='state')return {ok:true,json:async()=>rc2fixture.state};if(url==='archives')return {ok:true,json:async()=>rc2fixture.archives};if(url.startsWith('history?'))return {ok:true,json:async()=>rc2fixture.histories[new URLSearchParams(url.split('?')[1]).get('id')]};return {ok:false,status:404}}</script>"
        with sync_playwright() as p:
            browser=p.chromium.launch(executable_path=os.getenv('CHROMIUM_PATH') or None,args=['--no-sandbox','--disable-dev-shm-usage'])
            page=browser.new_page(viewport={'width':1280,'height':900});errors=[];page.on('pageerror',lambda e:errors.append(str(e)))
            page.set_content(html.replace('<script>',mock+'<script>',1));page.wait_for_function('state!==null')
            assert not page.locator('#autoArchive').is_checked()
            assert page.locator('#minutes option[value="1440"]').count()==1
            page.locator('button.side-link[data-screen=eventsScreen]').click()
            while not page.locator('#eventRows button:visible').count():page.locator('#appNext').click()
            event=page.locator('#eventRows button:visible').first
            if os.getenv('NETANALYSTIC_SCREENSHOT_DIR'):
                page.screenshot(path=str(Path(os.environ['NETANALYSTIC_SCREENSHOT_DIR'])/'community-events-rc2.png'))
            event.click();page.wait_for_function('hdata!==null && hselected!==null && hpoints.length>0')
            assert not page.locator('#historyLive').is_checked()
            assert page.locator('#historyRange').input_value()=='30'
            assert page.evaluate('hpoints.some(p=>pointKey(p)===hselected)')
            if os.getenv('NETANALYSTIC_SCREENSHOT_DIR'):
                page.screenshot(path=str(Path(os.environ['NETANALYSTIC_SCREENSHOT_DIR'])/'community-event-graph-rc2.png'))
            page.locator('#historyClose').click()
            assert not errors,errors
            browser.close()
        print('PASS: actual API demo and manual archive; GUI event jump using API data; default opt-out')
    finally:
        proc.terminate();proc.wait(timeout=10)
