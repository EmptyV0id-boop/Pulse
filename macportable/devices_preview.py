from pathlib import Path
from playwright.sync_api import sync_playwright

with sync_playwright() as pw:
    browser = pw.chromium.launch(executable_path='/usr/bin/google-chrome',args=['--no-sandbox'])
    page = browser.new_page(viewport=dict(width=930,height=650),device_scale_factor=2,reduced_motion='reduce')
    page.set_default_timeout(3500)
    errors=[]
    page.on('pageerror',lambda error:errors.append(str(error)))
    page.add_init_script('window.events=[];window.webkit={messageHandlers:{pulse:{postMessage:v=>events.push(v)}}}')
    page.goto(Path('dashboard.html').resolve().as_uri())
    def click(selector):
        page.locator(selector).click()
    def status(**data):
        page.evaluate('(data)=>phoneStatus(data)',data)
    def preview(name):
        assert page.locator('dialog[open]').evaluate('el=>el.scrollWidth<=el.clientWidth && el.scrollHeight<=el.clientHeight')
        page.locator('dialog[open]').screenshot(path=name+'.png')
    for width in (930, 760, 440):
        page.set_viewport_size(dict(width=width,height=650))
        assert page.locator('#settingsBtn svg').evaluate('s=>s.getBoundingClientRect().width===17 && s.getBoundingClientRect().height===17')
        assert page.locator('header button').evaluate_all('buttons=>buttons.every(b=>b.offsetHeight===32)')
    page.set_viewport_size(dict(width=930,height=650))
    page.locator('header').screenshot(path='toolbar.png')
    click('#devicesBtn')
    status(on=False)
    preview('disabled')
    click('[data-phone=on]')
    assert 'phone:on' in page.evaluate('events')
    active=dict(on=True,url="https://my-mac.example.com:8443/",notice="Private link ready",paired=True,viewer="Dashboard")
    status(**active)
    assert page.inner_text('#pairLabel')=='Replace paired phone'
    assert 'existing dashboard' in page.inner_text('#addMac')
    preview('mobile')
    click('#newPhone')
    status(**active,code="012345")
    assert page.inner_text('#pin')=='012345'
    click('#pairBack')
    click('#addMac')
    status(**active,code="012345")
    assert not page.is_visible('#pin')
    click('[data-phone=viewer-code]')
    status(**active,viewerCode="123456")
    assert page.inner_text('#pin')=='123456'
    preview('add')
    click('#pairBack')
    click('#grant summary')
    status(**active,folder="Example")
    assert page.is_visible('[data-phone=clear]')
    click('#linkOptions summary')
    click('[data-phone=off]')
    click('#cancelPhone')
    assert 'phone:off' not in page.evaluate('events')
    assert not page.is_visible('#bgPane')
    click('#mobileDone')
    click('#settingsBtn')
    assert not page.is_visible('#dashPane')
    assert page.is_visible('#bgPane')
    status(**active,login=True,background=True)
    preview('background')
    status(**active,pending=True)
    click('[data-phone=login]')
    assert 'phone:login' in page.evaluate('events')
    click('#settingsDone')
    page.evaluate('openPulseSettings()')
    click('[data-phone=background]')
    assert 'phone:background' in page.evaluate('events')
    page.keyboard.press('Escape')
    click('#devicesBtn')
    assert not page.is_visible('#pairStep') and not page.is_visible('#pin')
    click('#mobileDone')
    click('#settingsBtn')
    click('#compactToggle')
    assert page.get_attribute('#compactToggle','aria-checked')=='true'
    assert 'display:compact' in page.evaluate('events')
    click('#settingsDone')

    # Exercise real rendering with deterministic samples and no hardware identifiers.
    page.evaluate("""() => {
        document.activeElement.blur()
        for(let i=0;i<65;i++)update({
            chip:'Apple silicon',cores:10,thermal:0,focus:'Preview',
            cpu:35+Math.sin(i*.37)*10+Math.sin(i*.9)*6,
            gpu:17+Math.sin(i*.25)*9+Math.cos(i*.69)*4,
            total:16*2**30,memory:7.8*2**30,compressed:2**29,
            down:4e6,up:225000,read:1980000,write:685000,
            extra:{cpuTemp:56,gpuTemp:46,fanCount:2,fan0:1150,fan1:1180,
                battery:{level:80,state:'On battery',watts:-12,health:94,cycles:41,temp:30}}
        })
    }""")
    assert page.evaluate('series.cpu.length===60 && series.gpu.length===60')
    assert set(page.locator('.sensorTitle em').all_text_contents())=={'CPU','GPU'}
    assert 'Peak' in page.inner_text('#cpuStat') and page.get_attribute('#gpuArea','d')
    assert page.evaluate('document.documentElement.classList.contains("compact")')
    compact_height=page.locator('#grid').bounding_box()['height']
    page.screenshot(path='compact.png',full_page=True)
    page.keyboard.press('Space')
    assert page.inner_text('#pause')=='Resume'
    page.keyboard.press('Space')
    assert page.inner_text('#pause')=='Pause'
    click('#topApps')
    assert page.evaluate("""() => {
        const notes={PID:21,Name:'Notes',Bytes:780*2**20}
        const other={PID:22,Name:'Preview',Bytes:500*2**20}
        updateApps([notes,other])
        const button=document.querySelector('#apps button')
        button.focus()
        updateApps([{...other,Bytes:2**30},notes])
        return document.activeElement===button && button.getAttribute('aria-label')==='Quit Notes'
    }""")
    click('#topApps')
    click('#settingsBtn')
    click('#compactToggle')
    assert 'display:standard' in page.evaluate('events')
    click('#settingsDone')
    assert page.locator('#grid').bounding_box()['height']>compact_height
    page.mouse.move(0, 0)
    page.screenshot(path='dashboard.png',full_page=True)
    # Real pointer interaction and a long history dialog, without native services.
    page.evaluate("""() => {
        const now=Date.now,start=now()-32000
        samples.length=0
        try{
            for(let i=0;i<30;i++){
                Date.now=()=>start+i*1000
                update({chip:'Apple silicon',cores:10,thermal:0,focus:'Preview',
                    cpu:35+i%9,gpu:17+i%5,total:16*2**30,memory:7.8*2**30,
                    down:4e6+i*1e5,up:225000,received:4e6*i,sent:225000*i,
                    links:Array.from({length:22},(_,j)=>({Name:'en'+j,Download:4e6,Upload:225000}))})
            }
        }finally{Date.now=now}
    }""")
    click('[data-panel="net"]')
    labels=page.locator('#activityTiles button small')
    assert labels.all_text_contents()==['Download (Mbps)','Upload (Mbps)','Combined','Download (MB/s)','Upload (MB/s)','Stream bitrate']
    assert page.locator('#activityTiles button b').nth(0).inner_text()=='55.20 Mbps'
    assert page.locator('#activityTiles button b').nth(3).inner_text()=='6.90 MB/s'
    page.locator('#activityTiles button').nth(3).click()
    assert page.inner_text('#seriesName')=='Download (MB/s)'
    assert page.inner_text('#seriesValue')=='6.90 MB/s'
    click('#saveActivity')
    assert page.evaluate("events.filter(e=>e.startsWith('csv:')).at(-1).split('\\r\\n')[0]")== 'csv:Time UTC,Download (Mbps),Upload (Mbps),Combined (Mbps),Download (MB/s),Upload (MB/s),Stream bitrate (Mbps)'
    page.locator('#activityTiles button').first.click()
    assert page.inner_text('#seriesName')=='Download (Mbps)'
    print('Verified distinct network history labels, unchanged rates and CSV headers')
    slider=page.locator('#seriesSlider')
    rect=slider.bounding_box()
    slider.click(position=dict(x=rect['width']*.4,y=rect['height']*.5))
    assert page.evaluate('document.activeElement.id')=='seriesSlider'
    held=page.evaluate('cursorTime')
    assert held
    page.keyboard.press('ArrowRight')
    assert page.evaluate('cursorTime')==held+1000
    page.mouse.move(rect['x']+rect['width']*.4,rect['y']+rect['height']*.5)
    page.mouse.down()
    page.mouse.move(rect['x']+rect['width']*.65,rect['y']+rect['height']*.5,steps=8)
    page.mouse.up()
    assert page.evaluate('document.activeElement.id')=='seriesSlider'
    held=page.evaluate('cursorTime')
    page.keyboard.press('ArrowLeft')
    assert page.evaluate('cursorTime')==held-1000
    page.keyboard.press('Home')
    assert page.evaluate('cursorTime===heldRows[0].stamp')
    page.keyboard.press('PageUp')
    assert page.evaluate('cursorTime===heldRows[10].stamp')
    page.keyboard.press('End')
    assert page.evaluate('cursorTime===heldRows.at(-1).stamp')
    click('#seriesLive')
    assert page.evaluate('!cursorTime && !heldRows')
    page.locator('#activityTiles button').nth(5).click()
    assert slider.is_disabled()
    page.locator('#activityTiles button').first.click()
    assert not slider.is_disabled()
    for width,height in ((930,650),(430,440)):
        page.set_viewport_size(dict(width=width,height=height))
        page.locator('#activity').evaluate('el=>el.scrollTop=el.scrollHeight')
        page.wait_for_function("""() => {
            const d=document.getElementById('activity'),b=document.getElementById('activityClose')
            const r=d.getBoundingClientRect(),q=b.getBoundingClientRect()
            return d.scrollTop>0 && q.top>=r.top && q.bottom<=r.bottom &&
                q.top>=0 && q.bottom<=innerHeight &&
                b.contains(document.elementFromPoint(q.x+q.width/2,q.y+q.height/2))
        }""")
    click('#activityClose')
    assert not page.locator('#activity').evaluate('el=>el.open')
    page.set_viewport_size(dict(width=930,height=650))
    click('#pause')
    click('[data-panel="net"]')
    page.evaluate('holdMoment(historyWindow(), 5, true)')
    click('#seriesLive')
    assert page.evaluate('paused && !heldRows && !cursorTime')
    click('#activityClose')
    click('#pause')
    print('Verified desktop history focus, navigation, disabled/paused states and sticky Done')

    # Compare two real recorded periods using synthetic native timestamps.
    page.evaluate("""() => {
        const now=Date.now,end=now()-1000
        samples.length=0
        try {
            for(let i=0;i<=30;i++){
                const t=end-30000+i*1000
                Date.now=()=>t
                update({sampledAt:t,chip:'Preview',cores:8,thermal:0,
                    cpu:i<=15?30:80,gpu:40,total:16*2**30,memory:8*2**30,
                    up:0,down:i<=15?1e6:2e6,read:1e6})
            }
        } finally {Date.now=now}
    }""")
    click('[data-panel="cpu"]')
    click('#comparePeriods')
    assert page.locator('#periodComparison').is_visible()
    assert page.locator('#comparePeriods').get_attribute('aria-expanded')=='true'
    assert page.evaluate('cursorTime===heldRows.at(-1).stamp')
    assert page.inner_text('#periodCompareSummary')=='Largest measured utilization change: CPU load rose from 30.0% to 80.0%. 3 of 3 CPU, GPU and memory metrics had enough readings in both periods.'
    assert page.locator('#periodCompareRows tr').first.locator('b').all_text_contents()==['30.0%','80.0%']
    assert page.locator('#periodCompareRows tr').nth(4).locator('b').all_text_contents()==['0.0 Mbps','0.0 Mbps']
    assert page.locator('#periodCompareRows tr').nth(6).locator('b').all_text_contents()==['Not enough data','Not enough data']
    assert page.locator('#periodCompareRows tr').nth(6).locator('small').all_text_contents()==['0 distinct readings; longest gap 15.000 s']*2
    assert page.locator('#periodCompareRows tr').first.locator('small').all_text_contents()==['15 distinct readings; longest gap 1.000 s']*2
    # A user-requested report uses the held comparison, not incoming readings.
    click('#saveComparisonReport')
    assert page.locator('#saveComparisonReport').is_disabled()
    report=page.evaluate("events.filter(e=>e.startsWith('report:')).at(-1).slice(7)")
    assert report==page.evaluate("comparisonReport(visibleComparison,'macOS')")
    assert 'CPU load: 30.0% (15 distinct readings; longest gap 1.000 s) -> 80.0%' in report
    assert 'Upload: 0.0 Mbps (15 distinct readings;' in report
    assert 'Disk write: Not enough data (0 distinct readings; longest gap 15.000 s)' in report
    assert 'not evidence of causation' in report
    lines=[line.split('\t') for line in report.splitlines() if line.startswith(('Earlier\t','Selected\t'))]
    assert len(lines)==180
    assert all(len(line)==7 and line[3]==line[5]==line[6] for line in lines)
    assert 'Held chart moment UTC: '+page.evaluate('new Date(visibleComparison.anchorStamp).toISOString()') in report
    assert [line[4] for line in lines if line[:2]==['Earlier','CPU load']]==['30']*15
    assert [line[4] for line in lines if line[:2]==['Selected','CPU load']]==['80']*15
    assert not any(line[1]=='Disk write' for line in lines)
    # Native save results are mocked here; no macOS save dialog or file I/O is exercised.
    page.evaluate("savedComparisonReport('canceled')")
    assert page.inner_text('#periodReportStatus')=='Save canceled'
    assert page.locator('#saveComparisonReport').is_enabled()
    click('#saveComparisonReport')
    page.evaluate("savedComparisonReport('failed')")
    assert page.inner_text('#periodReportStatus')=='Could not save report'
    click('#saveComparisonReport')
    page.evaluate("savedComparisonReport('saved')")
    assert page.inner_text('#periodReportStatus')=='Report saved'
    page.locator('#area').select_option('net')
    assert 'CPU load rose' in page.inner_text('#periodCompareSummary')
    page.set_viewport_size(dict(width=430,height=500))
    assert page.locator('#periodComparison').evaluate('el=>el.scrollWidth<=el.clientWidth+1')
    page.set_viewport_size(dict(width=930,height=650))
    click('#saveComparisonReport')
    page.locator('#seriesSlider').focus()
    page.keyboard.press('Home')
    assert 'Not enough comparable' in page.inner_text('#periodCompareSummary')
    # Ignore a late acknowledgement for the previous moment.
    page.evaluate("savedComparisonReport('saved')")
    assert page.inner_text('#periodReportStatus')==''
    assert page.locator('#saveComparisonReport').is_enabled()
    click('#saveComparisonReport')
    report=page.evaluate("events.filter(e=>e.startsWith('report:')).at(-1).slice(7)")
    assert 'Not enough comparable' in report
    assert report==page.evaluate("comparisonReport(visibleComparison,'macOS')")
    # The ending sample is eligible even though coverage is too low for any average.
    lines=[line.split('\t') for line in report.splitlines() if line.startswith(('Earlier\t','Selected\t'))]
    assert len(lines)==6 and all(line[0]=='Selected' for line in lines)
    assert all(line[3]==page.evaluate("new Date(visibleComparison.end).toISOString()") for line in lines)
    assert 'CPU load: Not enough data (0 distinct readings; longest gap 15.000 s) -> Not enough data (1 distinct reading' in report
    page.evaluate("savedComparisonReport('canceled')")
    click('#seriesLive')
    assert page.locator('#periodComparison').is_hidden()
    assert page.locator('#saveComparisonReport').is_disabled()
    assert not page.evaluate('heldRows || cursorTime')
    click('#activityClose')
    assert page.evaluate("""() => {
        const end=40000,rows=Array.from({length:31},(_,i)=>{
            const t=end-30000+i*1000
            return {stamp:t,sourceStamp:t,gpuStamp:t,cpu:i<=15?30:80,load:40,ramLoad:50,up:0}
        })
        const target=rows.at(-1),result=compareHistoryPeriods(rows,target)
        const byKey=(r,k)=>r.fields.find(x=>x.def[0]===k)
        const cpu=byKey(result,'cpu'),up=byKey(result,'up')
        if(cpu.earlier.value!==30||cpu.recent.value!==80||cpu.earlier.count!==15||cpu.recent.count!==15||up.recent.value!==0)return false
        const duplicate=compareHistoryPeriods([...rows,...rows],target)
        if(byKey(duplicate,'cpu').recent.count!==15)return false
        const gap=compareHistoryPeriods(rows.filter((_,i)=>i<19||i>25),target)
        if(byKey(gap,'cpu').recent.value!==null)return false
        const bad=rows.map((r,i)=>i>15?{...r,stamp:r.sourceStamp+5000}:r)
        if(byKey(compareHistoryPeriods(bad,target),'cpu').recent.value!==null)return false
        const gpuStale=rows.map(r=>({...r,gpuStamp:r.sourceStamp-7000}))
        if(byKey(compareHistoryPeriods(gpuStale,target),'load').recent.value!==null)return false
        const gpuDuplicate=rows.map(r=>({...r,gpuStamp:20000}))
        if(byKey(compareHistoryPeriods(gpuDuplicate,target),'load').recent.value!==null)return false
        // A GPU sample received across the boundary still belongs to its source period.
        const lagged=rows.map(r=>({...r,gpuStamp:r.sourceStamp-1000}))
        const shifted=compareHistoryPeriods(lagged,target),gpu=byKey(shifted,'load')
        if(gpu.earlier.count!==15||gpu.recent.count!==14||gpu.earlier.value!==40)return false
        const boundary=gpu.earlier.points.at(-1)
        if(boundary[0]!==end-15000||boundary[2]!==end-14000||boundary[3]!==end-14000)return false
        if(gpu.recent.points.some(p=>p[0]===boundary[0]))return false
        if(!comparisonReport(shifted,'Test').includes(boundary.map((v,i)=>i===1?v:new Date(v).toISOString()).join('\t')))return false
        // A later observation of the same collector timestamp must not change the held result.
        const anchor={...target,load:undefined}
        const later={...target,stamp:end+1000,load:99}
        const cutoff=compareHistoryPeriods([...rows.slice(0,-1),anchor,later],anchor)
        if(byKey(cutoff,'load').recent.count!==14||byKey(cutoff,'load').recent.points.some(p=>p[3]>anchor.stamp))return false
        // Eight readings and a four-second gap are inclusive; 4.001 seconds is not.
        const edge=offsets=>offsets.map(offset=>{const t=end-15000+offset;return {stamp:t,sourceStamp:t,cpu:50}})
        const limit=edge([1000,2000,3000,7000,8000,10000,12000,15000])
        const over=edge([1000,2000,3000,7001,8000,10000,12000,15000])
        const pass=byKey(compareHistoryPeriods(limit,limit.at(-1)),'cpu').recent
        const fail=byKey(compareHistoryPeriods(over,over.at(-1)),'cpu').recent
        if(pass.count!==8||pass.maxGapMs!==4000||pass.value!==50||fail.count!==8||fail.maxGapMs!==4001||fail.value!==null)return false
        const partial=rows.map(r=>({...r,ramLoad:undefined,load:undefined}))
        if(!periodSummary(compareHistoryPeriods(partial,target).fields).includes('1 of 3 CPU, GPU and memory metrics'))return false
        const tied=rows.map((r,i)=>({...r,cpu:i<=15?0.1:0.3,load:i<=15?0.2:0.4,ramLoad:50}))
        if(!periodSummary(compareHistoryPeriods(tied,target).fields).startsWith('One of the largest'))return false
        if(compareHistoryPeriods(rows,{...target,sourceStamp:undefined})!==null)return false
        const missing=rows.map(r=>({...r,ramLoad:undefined,load:undefined,cpu:undefined}))
        if(!periodSummary(compareHistoryPeriods(missing,target).fields).startsWith('Not enough'))return false
        return true
    }""")
    print('Verified period comparison, shared evidence, source freshness, gaps and missing data')

    # The previous storage accessibility change also ships with this branch.
    click('#storage')
    root='/Users/Preview/Library/Application Support'
    long_rel='Games/'+'Nested folder/'*12+'Saves'
    folders=[dict(Path=root+'/'+long_rel,Size=2000),dict(Path=root+'/Apps/Editor',Size=700),dict(Path=root,Size=300)]
    page.evaluate('data=>storage(data)',dict(Drive=root,Running=True,Count=10,Bytes=3000,Skipped=0,
        Categories=dict(Games=2000,Apps=1000),Folders=dict(All=folders,Games=folders[:1],Apps=folders[1:])))
    paths=page.locator('#places .row span')
    assert paths.all_text_contents()==[long_rel,'Apps/Editor','Selected folder']
    assert paths.first.get_attribute('title')==folders[0]['Path']
    assert page.inner_text('#where')==root
    assert page.locator('#places .row b').all_text_contents()==['2 KB','700 B','300 B']
    assert page.evaluate("folderLabel('/','/Users/Preview')")=='Users/Preview'
    assert page.evaluate("folderLabel('/Users/Preview/','/Users/Preview/Documents')")=='Documents'
    assert page.evaluate("folderLabel('/Users/Preview','/Users/PreviewBackup/Documents')")=='/Users/PreviewBackup/Documents'
    page.set_viewport_size(dict(width=430,height=650))
    page.wait_for_function("""() => {
        const row=document.querySelector('#places .row'),label=row.querySelector('span'),size=row.querySelector('b')
        return label.scrollWidth>label.clientWidth && getComputedStyle(label).textOverflow==='ellipsis' &&
            size.getBoundingClientRect().right<=row.getBoundingClientRect().right+1 && row.scrollWidth<=row.clientWidth+1
    }""")
    page.set_viewport_size(dict(width=930,height=650))
    print('Verified relative storage paths, full path titles and bounded row layout')
    games=page.locator('#legend button[data-name="Games"]')
    games.focus()
    page.keyboard.press('Space')
    assert games.get_attribute('aria-pressed')=='true'
    assert paths.all_text_contents()==[long_rel]
    page.evaluate("""storage({Drive:'Preview',Running:true,Count:20,Bytes:6000,Skipped:0,
        Categories:{Games:2000,Apps:4000},Folders:{All:[],Games:[],Apps:[]}})""")
    assert page.evaluate('document.activeElement.dataset.name')=='Games'
    assert games.get_attribute('aria-pressed')=='true'
    page.keyboard.press('Enter')
    assert games.get_attribute('aria-pressed')=='false'
    print('Verified storage legend focus and selection across updates')
    assert not errors,errors
