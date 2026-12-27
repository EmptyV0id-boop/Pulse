from pathlib import Path
import base64
Path('brand.png').write_bytes(base64.b64decode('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'))
from playwright.sync_api import sync_playwright
from pathlib import Path
import json
r=dict(ID=2,Title='Geometry Dash',Start='2026-12-23T11:00:00Z',Last='2026-12-23T11:02:00Z',TotalMS=120000,Count=54200,Long=6,Worst=33.21,CPU=68,GPU=65,VRAM=4000,Recording=True,Within={480:37800,280:51602,240:53112,144:54002,120:54125,60:54194},Spikes=[dict(At='2026-12-23T11:01:15Z',MS=33.21,GPU=78,CPU=37,VRAM=3780,Recording=True)])
data=dict(reports=[r,dict(r,ID=1,Title='Bodycam',Long=0,Spikes=None)],active=2)
calls=[]
apps=['Google Chrome','Streamlabs Desktop','Geometry Dash','Discord PTB','Steam','Microsoft Defender','File Explorer','Windows Services']
sample=dict(ram=[dict(Name=n,Bytes=(3750,1812,1021,620,375,290,192,139)[i]*2**20,Processes=[18,6,1,5,9,1,1,12][i]) for i,n in enumerate(apps)],vram=[dict(Name='Geometry Dash',Bytes=2**30,Processes=1)])
def mock(route):
 path=route.request.url.split('/')[-1]
 if not path:return route.fulfill(content_type='text/html',body=Path('index.html').read_text())
 if path=='memory-apps':
  calls.append(path)
  return route.fulfill(json=sample)
 if path=='brand.png':return route.fulfill(path='brand.png')
 if path=='sessions' and route.request.method=='POST':data['reports']=[]
 route.fulfill(json={'sessions':data,'data':{'games':{'Geometry Dash':{'fps':480}},'focused':'Geometry Dash','ram':12*2**30,'memory':32*2**30,'vram':3500,'total':12288}}.get(path,{}))
with sync_playwright() as p:
 b=p.chromium.launch(args=['--no-sandbox'])
 page=b.new_page(viewport=dict(width=1230,height=1110),device_scale_factor=1.5,permissions=['clipboard-write','clipboard-read'])
 errs=[]
 page.on('pageerror',lambda e:errs.append(str(e)))
 page.on('dialog',lambda d:d.accept())
 page.route('**/*',mock)
 page.goto('http://localhost:8301/')

 page.set_default_timeout(3000)

 page.wait_for_timeout(400)
 page.evaluate('''()=>{
 clearInterval(interval);historyData=[];samples=[];alive=true;sampleTime="8:43:07 PM";$('target').value="240";
 let seed=7;const rand=()=>((seed=seed*16807%2147483647)/2147483647)
 for(let i=0;i<121;i++){
 const fps=i===120?284:266+Math.sin(i*.33)*12+Math.sin(i*.8)*6+rand()*23-(i==86?29:0)
 current={stamp:Date.now()-(120-i)*1000,model:'CPU',gpu:'GPU',load:68+Math.sin(i*.5)*10+rand()*19,cpu:24+rand()*25,ct:58+2*Math.sin(i),cw:77,freq:4100,gt:62,watts:255,clock:2100,fan:47,encoder:22,decoder:0,memClock:15001,powerLimit:360,threads:8,ram:11*2**30,memory:24*2**30,vram:5.4*1024,total:12288,read:47200000,write:12600000,busy:16,down:43.7,up:8.42,focused:"Fortnite",games:{Fortnite:{title:"Fortnite",fps,ms:1000/fps,100:228,1000:192}},streamlabs:{State:'live',FPS:60,Kbps:8000,Skipped:0,Dropped:0},sensorSource:'Built-in'};
 for(let i=0;i<8;i++)current['thread'+i]=Math.floor(rand()*74)
 historyData.push(current);recordSample(current)
 }
 render()
 put('v','45% in use');put('m','46% in use')
 
 }''')
 page.wait_for_timeout(580)
 page.locator('main').screenshot(path='/tmp/dash.png')
 page.click('[data-panel=cpu]')
 page.wait_for_timeout(450)
 page.locator('#activity').screenshot(path='/tmp/cpu.png')
 page.click('#activityClose')
 page.get_by_role('button',name='Top apps',exact=True).click(timeout=2100)
 page.wait_for_timeout(850)
 page.locator('#memoryCard').screenshot(path='/tmp/ram.png')
 print(errs)
 b.close()
from playwright.sync_api import sync_playwright
from pathlib import Path
with sync_playwright() as p:
 b=p.chromium.launch(timeout=15000,args=['--no-sandbox','--disable-gpu'])
 page=b.new_page(device_scale_factor=1.5,viewport={'width':930,'height':695})
 errors=[]
 page.on('pageerror',lambda e:errors.append(str(e)))
 page.add_init_script("window.calls=[];window.webkit={messageHandlers:{pulse:{postMessage:v=>calls.push(v)}}}")
 page.set_default_timeout(3500);page.route('**/*',lambda r:r.fulfill(body=Path('macportable/dashboard.html').read_text(),content_type='text/html'));page.goto('http://localhost:8192/');print('loaded',errors)
 page.evaluate("""for(let i=0;i<60;i++)update({cpu:22+10*Math.sin(i)+8*Math.cos(i*0.32),gpu:40+20*Math.sin(i*0.42)+8*Math.sin(i*0.18),cores:8,chip:'',drives:[],focus:'Safari',extra:{cpuTemp:51,gpuTemp:46,fan0:1490,fan1:1540,battery:{level:86,state:'Charging',watts:16,health:97,temp:27,cycles:113}},thermal:0,down:214217,up:117826,read:2567421,write:30045,memory:11711111111,compressed:127623443,total:18900000000})""")

 page.evaluate('''()=>{put('chip','macOS');put('ram','62% in use');$('topApps').closest('section').querySelector('h2').textContent='Unified memory'}''')
 page.screenshot(full_page=True,path='/tmp/mac.png')
 b.close()
from playwright.sync_api import sync_playwright
from urllib.parse import urlparse
with sync_playwright() as p:
 b=p.chromium.launch(args=['--no-sandbox','--disable-gpu'])
 page=b.new_page(device_scale_factor=2,viewport={'width':768,'height':540},is_mobile=True,has_touch=True,service_workers='block')
 errs=[]
 page.on('pageerror',lambda e:print('error',e))
 page.on('console',lambda e:print('console',e.text[:170]) if e.type=="error" else None)
 page.set_default_timeout(4000)
 def waitUntil(expression):
  for i in range(40):
   if page.evaluate(expression):return
   page.wait_for_timeout(100)
  raise Exception(expression)
 home='https://pc.example.ts.net:8443'
 def handle(route):
  req=route.request
  u=urlparse(req.url)
  name=u.hostname.split('.')[0]
  if u.path=='/':return route.fulfill(path='phone.html',content_type='text/html',headers={'Content-Security-Policy':"default-src 'none'; script-src 'unsafe-inline'; style-src 'unsafe-inline'; img-src 'self' blob:; connect-src 'self' https://*.ts.net:8443"})
  if u.path=='/icon.png':return route.fulfill(path='brand.png')
  hdr={'Access-Control-Allow-Origin':home,'Access-Control-Allow-Headers':'X-Pulse, X-Pulse-Viewer','Access-Control-Allow-Methods':'GET, POST'}
  if req.method=='OPTIONS':return route.fulfill(status=204,headers=hdr)
  if u.path=='/viewer/pair':return route.fulfill(json={'token':name[0]*64},headers=hdr)
  if name!='pc':assert req.headers.get('x-pulse-viewer')==name[0]*64,req.headers
  if u.path=='/stats':return route.fulfill(json=dict(cpu={'pc':15,'alpha':27,'beta':40}[name],fps=120,load=30,ram=16*2**30,memory=32*2**30),headers=hdr)
  return route.fulfill(status=404)
 page.route('**/*',handle)
 page.goto(home)
 page.wait_for_selector('#board')

 page.set_viewport_size(dict(width=390,height=844))
 page.evaluate('''()=>{clearTimeout(timer);window.poll=()=>{};points=[];for(let i=0;i<61;i++)render({title:'Fortnite',fps:280+15*Math.sin(i)+6*Math.cos(i*.44),100:228,1000:192,ms:3.52,cpu:31+6*Math.sin(i),ct:59,cw:77,freq:4100,load:82+9*Math.cos(i*.8),gt:62,watts:255,clock:2100,sl:{State:'live',FPS:60,Kbps:8000,Skipped:0,Dropped:0},down:43,up:8.4,read:47200000,write:12500000,busy:16,ram:11*2**30,memory:24*2**30,total:12288,vram:5530,model:'CPU',gpu:'GPU'})}''')
 page.wait_for_timeout(700)
 page.screenshot(path='/tmp/phone.png')
 b.close()
