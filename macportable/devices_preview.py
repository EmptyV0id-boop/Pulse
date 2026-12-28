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
    assert not errors,errors
