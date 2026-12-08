from playwright.sync_api import sync_playwright
from pathlib import Path
from datetime import datetime, timezone, timedelta
import json, os
html=(Path(__file__).resolve().parents[1]/'ui.html').read_text(encoding='utf-8')
start=datetime(2026,12,1,8,0,tzinfo=timezone.utc)
def iso(t):return t.isoformat().replace('+00:00','Z')
t={'id':'cf4','label':'Cloudflare DNS IPv4','ip':'1.1.1.1'}
pts=[]
for i in range(160):
 ok=i%17!=0; ms=8+i%8+(80 if 80<i<88 else 0); ip='2001:4860:4860::8888' if i>110 else '192.168.1.1'
 pts.append({'time':iso(start+timedelta(seconds=i*3)), 'round':i+1,'rtt':ms if ok else None,'sent':3,'replies':3 if ok else 0,'addresses':[ip] if ok else [],'probes':[{'from':ip,'status':11013,'ms':ms} if ok else {'error':'timeout'} for _ in range(3)]})
state={'started':iso(start),'ended':'0001-01-01T00:00:00Z','running':True,'phase':'Probíhá monitoring','targets':[t],'stats':[{'id':'cf4','sent':160,'received':150,'loss':6.25,'min':8,'avg':14,'max':100,'jitter':4,'jitter_pairs':140,'p50':12,'p95':88,'p99':98,'tcp_sent':160,'tcp_received':155,'tcp_measured':155,'tcp_avg':15.3}],'samples':[{'time':p['time'],'values':{'cf4':{'ok':p['rtt'] is not None,'ms':p['rtt'] or 0}}} for p in pts],'dns_traces':[{'target':t,'round':160,'completed':159,'status':'running','last_status':'reached','changes':1,'hops':[{'ttl':i,'addresses':['2001:4860:4860::8888' if i==3 else '192.168.1.'+str(i)],'round':160,'avg_ms':10+i,'replies':3,'reached':i==6,'probes':[]} for i in range(1,7)],'aggregates':[{'ttl':i,'min_ms':1,'avg_ms':12.5,'max_ms':128,'jitter_ms':1.2,'sent':480,'replies':460,'trend':[10,11,8,None,40,60,8,9,10]} for i in range(1,7)]}],'settings':{'trace':True},'config':{'interfaces':[]},'checks':[{'id':'speed-preflight','label':'Podmínky měření · Ethernet','status':'info','detail':'Linka 1 Gb/s; před měřením příjem 0.1 Mb/s.'}],'speed_observations':[{'id':'speed-observed-cf4','label':'Nezávislá odezva při Ookla · Cloudflare','status':'info','detail':'před: 3/3 odp., medián 10 ms; upload: 5/5 odp., medián 80 ms (změna +70 ms).'}],'findings':[]}
with sync_playwright() as p:
 b=p.chromium.launch(executable_path=os.getenv('CHROMIUM_PATH') or None,args=['--no-sandbox','--disable-dev-shm-usage'],headless=True)
 page=b.new_page(viewport={'width':1280,'height':900});errors=[];page.on('pageerror',lambda e:errors.append(str(e)))
 fixture=json.dumps({'state':state,'points':pts,'target':t},ensure_ascii=False)
 mock="<script>const fixture="+fixture+";window.fetch=async (url)=>{if(url==='state')return {ok:true,json:async()=>fixture.state};if(url.startsWith('history?')){const ttl=Number(new URLSearchParams(url.split('?')[1]).get('ttl'));const points=ttl?fixture.points:fixture.points.map(pt=>({...pt,round:0,sent:1,replies:Number(pt.rtt!==null),probes:[{ok:pt.rtt!==null,ms:pt.rtt||0}]}));return {ok:true,json:async()=>({started:fixture.state.started,running:fixture.state.running,target:fixture.target,ttl,points,limit:ttl?240:10000})}};return {ok:false,status:404}}</script>"
 page.set_content(html.replace('<script>',mock+'<script>',1));page.wait_for_function("document.getElementById('count').textContent==='160'")
 assert page.locator("#stats").inner_text().find("12 / 88 / 98 ms")>=0
 assert page.locator("#speedQuality").inner_text().find("+70 ms")>=0
 assert page.locator("#reference").count()==1
 def walk(select,view,prev,nxt):
  for option in page.locator('#'+select+' option').all():
   value=option.get_attribute('value');page.locator(f'button.side-link[data-screen={value}]').click();assert page.locator(f'button.side-link[data-screen={value}]').get_attribute('aria-current')=='page'
   count=0
   while True:
    count+=1
    assert count<500,(value,'too many pages')
    v=page.locator('#'+view).evaluate("el=>({w:el.clientWidth,sw:el.scrollWidth,h:el.clientHeight,sh:el.scrollHeight,overflow:el.dataset.overflow,screen:[...el.children].find(x=>!x.hidden)?.id})")
    assert v['sw']<=v['w']+1 and v['sh']<=v['h']+1 and int(v['overflow'] or 0)<=1,(value,count,v)
    if page.locator('#'+nxt).is_disabled():break
    page.locator('#'+nxt).click()
   print(value,count,'pages OK')
 for w,h in [(420,550),(560,500),(640,600),(820,600),(1280,720),(1920,1080)]:
  page.set_viewport_size({'width':w,'height':h});page.wait_for_timeout(100)
  print('viewport',w,h)
  walk('screenSelect','appViewport','appPrev','appNext')
  page.locator('button.side-link[data-screen=routesScreen]').click()
  while not page.locator('#dnsRoutes .history-btn:visible').count():page.locator('#appNext').click()
  page.locator('#dnsRoutes .history-btn:visible').first.click();page.wait_for_function("document.getElementById('historyRows').rows.length === 30")
  walk('historySelect','historyViewport','detailPrev','detailNext')
  page.locator('#historyClose').click()
 # Ookla progress and final result, checked independently of the overview.
 page.set_viewport_size({'width':1280,'height':720})
 page.locator('button.side-link[data-screen=speedScreen]').click()
 page.evaluate("fixture.state.speed_progress={stage:'download',fraction:0.6,download_mbps:321.5,ping_ms:8.2,jitter_ms:1.1,server:'Example – Praha',isp:'Example ISP'};render(fixture.state)")
 assert page.locator('#speedStage').inner_text()=='Měření downloadu'
 assert page.locator('#speedPercent').inner_text()=='60 % fáze'
 assert page.locator('#speedTabDL').inner_text()=='321,5'
 assert page.locator('#speedTabUL').inner_text()=='—'
 page.evaluate("fixture.state.speed_progress={...fixture.state.speed_progress,stage:'upload',fraction:0.25,upload_mbps:90.2};render(fixture.state)")
 assert page.locator('#speedStage').inner_text()=='Měření uploadu'
 assert page.locator('#speedTabUL').inner_text()=='90,2'
 page.screenshot(path=str(Path(os.getenv('NETANALYSTIC_SCREENSHOT_DIR', '.'))/'NetAnalystic-2.1-ookla-prubeh.png'))
 page.evaluate("delete fixture.state.speed_progress;fixture.state.running=false;fixture.state.speed={provider:'ookla-cli',source:'Ookla CLI',at:fixture.state.started,download:{mbps:500,bytes:1000,loaded_ms:22},upload:{mbps:100,bytes:1000,loaded_ms:50},idle_ms:8.2,jitter_ms:1.1,packet_loss:0,server:'Example – Praha',isp:'Example ISP',result_url:'https://www.speedtest.net/result/c/example'};render(fixture.state)")
 assert page.locator('#speedTabStatus').inner_text()=='Dokončeno'
 assert page.locator('#speedTabDL').inner_text()=='500,0' and page.locator('#dl').inner_text()=='500,0'
 assert page.locator('#speedTabLoss').inner_text()=='0,0'
 page.screenshot(path=str(Path(os.getenv('NETANALYSTIC_SCREENSHOT_DIR', '.'))/'NetAnalystic-2.1-ookla-vysledek.png'))
 for w,h in [(420,550),(560,500),(640,600),(820,600),(1280,720),(1920,1080)]:
  page.set_viewport_size({'width':w,'height':h});page.wait_for_timeout(80);page.locator('button.side-link[data-screen=speedScreen]').click()
  while True:
   v=page.locator('#appViewport').evaluate("el=>({w:el.clientWidth,sw:el.scrollWidth,h:el.clientHeight,sh:el.scrollHeight,overflow:el.dataset.overflow})")
   assert v['sw']<=v['w']+1 and v['sh']<=v['h']+1 and int(v['overflow'] or 0)<=1,(w,h,v)
   if page.locator('#appNext').is_disabled():break
   page.locator('#appNext').click()
 page.evaluate("fixture.state.speed.download.error='Test interrupted';fixture.state.cancelled=true;render(fixture.state)")
 assert page.locator('#speedTabStatus').inner_text()=='Přerušeno' and page.locator('#speedTabDL').inner_text()=='—'
 page.evaluate("delete fixture.state.speed;fixture.state.running=true;fixture.state.cancelled=false;render(fixture.state)")
 # Additional data: long IPv6 addresses, long checks and many hops, enabled automatic Ookla.
 page.set_viewport_size({'width':420,'height':550});page.locator('button.side-link[data-screen=setupScreen]').click()
 page.evaluate("document.getElementById('speed').disabled=false; document.getElementById('speed').checked=true; document.getElementById('speed').dispatchEvent(new Event('change'))")
 walk('screenSelect','appViewport','appPrev','appNext')
 page.evaluate("fixture.state.dns_traces[0].hops=Array.from({length:30},(_,i)=>({...fixture.state.dns_traces[0].hops[0],ttl:i+1,addresses:['2001:4860:4860::8888','2001:4860:4860::8844','fe80::abcd:1234:ffff:ffff']})); fixture.state.dns_traces[0].aggregates=Array.from({length:30},(_,i)=>({...fixture.state.dns_traces[0].aggregates[0],ttl:i+1})); fixture.state.checks=Array.from({length:25},(_,i)=>({id:'c'+i,label:'Kontrola DNS IPv6 '+i,status:'info',detail:'2001:4860:4860::8888 / 2001:4860:4860::8844 / fe80::abcd:1234:ffff:ffff'}));fixture.state.config={interfaces:Array.from({length:8},(_,i)=>({name:'Adapter '+i,addresses:['fe80::abcd:1234:ffff:ffff','2001:4860:4860::8888']})),wifi:'Rozhraní Wi-Fi\\n'+('Připojeno k síti '.repeat(25))};")
 page.wait_for_timeout(1200)
 walk('screenSelect','appViewport','appPrev','appNext')
 page.set_viewport_size({'width':1280,'height':800});page.locator('button.side-link[data-screen=routesScreen]').click();page.wait_for_timeout(100);page.screenshot(path=str(Path(os.getenv('NETANALYSTIC_SCREENSHOT_DIR', '.'))/'NetAnalystic-2.1-nahled.png'));page.locator('#dnsRoutes .history-btn:visible').first.click();page.wait_for_function("document.getElementById('historyRows').rows.length === 30");page.locator('button.side-link[data-screen=historyGraphScreen]').click();page.wait_for_timeout(100);page.screenshot(path=str(Path(os.getenv('NETANALYSTIC_SCREENSHOT_DIR', '.'))/'NetAnalystic-2.1-historie.png'));page.locator('#historyRange').select_option('all');assert '160 / 160' in page.locator('#historyStatus').inner_text();page.locator('#historyEnd').evaluate("el=>{el.value='45';el.dispatchEvent(new Event('input'))}");assert '46 / 160' in page.locator('#historyStatus').inner_text();page.locator('#historyLive').check();page.locator('button.side-link[data-screen=historySamplesScreen]').click();page.locator('#historyPrev').click();assert '2 / 6' in page.locator('#historyPage').inner_text();page.keyboard.press('Escape');assert not page.locator('#historyPanel').is_visible()
 # New overview: a warning is not a proven fault; metrics remain consistent with the target.
 page.set_viewport_size({'width':1280,'height':800});page.evaluate("fixture.state.findings=[{id:'reach4',label:'Výpadky dosažitelnosti IPv4',status:'warn',detail:'Dvě sondy bez odpovědi. Přesný bod závady nelze potvrdit.'}];fixture.state.running=false;fixture.state.phase='Ukončeno';fixture.state.ended=fixture.points.at(-1).time;render(fixture.state)")
 page.locator('button.side-link[data-screen=overviewScreen]').click()
 assert page.locator('#healthTitle').inner_text()=='Byla zjištěna odchylka'
 assert page.locator('#overviewMin').inner_text()=='8,0 ms' and page.locator('#overviewJitter').inner_text()=='4,0 ms'
 page.screenshot(path=str(Path(os.getenv('NETANALYSTIC_SCREENSHOT_DIR', '.'))/'NetAnalystic-2.1.1-prehled.png'))
 page.locator('button.side-link[data-screen=setupScreen]').click();assert page.locator('#start').is_visible();page.screenshot(path=str(Path(os.getenv('NETANALYSTIC_SCREENSHOT_DIR', '.'))/'NetAnalystic-2.1.1-nastaveni.png'))
 page.locator('button.side-link[data-screen=reportsScreen]').click();assert page.locator('#pdf').is_visible() and page.locator('#export').is_visible()
 print('errors',errors);assert not errors,errors
 b.close()
