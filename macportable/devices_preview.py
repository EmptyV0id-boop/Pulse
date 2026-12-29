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

    # The previous storage accessibility change also ships with this branch.
    click('#storage')
    page.evaluate("""storage({Drive:'Preview',Running:true,Count:10,Bytes:3000,Skipped:0,
        Categories:{Games:2000,Apps:1000},Folders:{All:[],Games:[],Apps:[]}})""")
    games=page.locator('#legend button[data-name="Games"]')
    games.focus()
    page.keyboard.press('Space')
    assert games.get_attribute('aria-pressed')=='true'
    page.evaluate("""storage({Drive:'Preview',Running:true,Count:20,Bytes:6000,Skipped:0,
        Categories:{Games:2000,Apps:4000},Folders:{All:[],Games:[],Apps:[]}})""")
    assert page.evaluate('document.activeElement.dataset.name')=='Games'
    assert games.get_attribute('aria-pressed')=='true'
    page.keyboard.press('Enter')
    assert games.get_attribute('aria-pressed')=='false'
    print('Verified storage legend focus and selection across updates')
    assert not errors,errors
