"""Regression: native controls must not be hidden during automatic refresh."""
from pathlib import Path
from playwright.sync_api import sync_playwright
import os

html = (Path(__file__).resolve().parents[1] / 'ui.html').read_text(encoding='utf-8')
mock = '''<script>
const fixture = {started:'0001-01-01T00:00:00Z',ended:'0001-01-01T00:00:00Z',running:false,phase:'Připraveno',samples:[],targets:[],stats:[],findings:[],checks:[],config:{},dns_traces:[]};
let polls=0, historyPolls=0, submitted=[];
window.fetch=async (url, opts)=>{
 if(url==='state'){polls++;return {ok:true,json:async()=>structuredClone(fixture)}}
 if(url==='start'){submitted.push(JSON.parse(opts.body));fixture.running=true;fixture.started='2026-12-08T17:00:00Z';return {ok:true}}
 if(url.startsWith('history?')){historyPolls++;return {ok:true,json:async()=>({started:fixture.started,running:true,target:{id:'cf4',label:'Test',ip:'1.1.1.1'},ttl:0,limit:10000,points:Array.from({length:historyPolls},(_,i)=>({time:new Date(Date.parse(fixture.started)+i*1000).toISOString(),rtt:8,sent:1,replies:1,addresses:[],probes:[{ok:true,ms:8}]}))})}}
 return {ok:false,status:404,text:async()=> 'Unexpected endpoint'};
};
</script>'''

with sync_playwright() as p:
    browser = p.chromium.launch(executable_path=os.getenv('CHROMIUM_PATH') or None, args=['--no-sandbox','--disable-dev-shm-usage'], headless=True)
    page = browser.new_page(viewport={'width':1280,'height':900})
    errors=[]
    page.on('pageerror', lambda e: errors.append(str(e)))
    page.set_content(html.replace('<script>',mock+'<script>',1))
    page.wait_for_function('polls>=1 && state!==null')
    for id, value in [('minutes','15'),('interval','5')]:
        page.locator('#'+id).focus()
        page.evaluate('''id=>{
          window.hides=0;window.beforePolls=polls;
          window.observer=new MutationObserver(records=>{
            for(const r of records){if(r.attributeName==='class' && (r.oldValue||'').split(/\\s+/).includes('page-off'))hides++;
              if(r.attributeName==='hidden'||r.attributeName==='disabled')hides++;
            }
          });
          for(let n=document.getElementById(id);n;n=n.parentElement){observer.observe(n,{attributes:true,attributeOldValue:true,attributeFilter:['class','hidden','disabled']});if(n.id==='appViewport')break}
        }''',id)
        # Leave focus on the control across several live state polls. Headless Chromium
        # does not expose the native popup; ancestor hide/show mutations are the regression signal.
        page.wait_for_function('polls>=beforePolls+3',timeout=6000)
        assert page.evaluate('hides')==0,(id,page.evaluate('hides'))
        assert page.evaluate('document.activeElement.id')==id
        page.evaluate('observer.disconnect()')
        page.locator('#'+id).select_option(value)
        assert page.locator('#'+id).input_value()==value
        assert page.locator('#'+id).is_visible()
    page.wait_for_timeout(1200)
    assert page.locator('#minutes').input_value()=='15'
    assert page.locator('#interval').input_value()=='5'
    assert '15 minut' in page.locator('#setupSummary').inner_text()
    page.locator('#start').click()
    page.wait_for_function('submitted.length===1 && document.getElementById("screenSelect").value==="overviewScreen"')
    assert page.evaluate('submitted[0].minutes')==15
    assert page.evaluate('submitted[0].interval')==5
    page.evaluate("openHistory('cf4',0)")
    page.wait_for_function('hdata!==null && hpoints.length>0')
    page.locator('#historyRange').focus()
    page.evaluate('window.historyBefore=historyPolls;window.pointsBefore=hpoints.length')
    page.wait_for_function('historyPolls>=historyBefore+2 && historyDeferred',timeout=8000)
    assert page.evaluate('document.activeElement.id')=='historyRange'
    assert page.evaluate('hpoints.length===pointsBefore')
    page.locator('#historyRange').select_option('all')
    page.wait_for_function('hpoints.length>pointsBefore && !historyDeferred')
    assert not errors,errors
    print('PASS: duration and interval preserved across polls and submitted correctly; history selection remains stable during refresh')
    browser.close()
