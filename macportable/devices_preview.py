from pathlib import Path
from playwright.sync_api import sync_playwright

with sync_playwright() as pw:
    browser = pw.chromium.launch(executable_path='/usr/bin/google-chrome',args=['--no-sandbox'])
    page = browser.new_page(viewport=dict(width=930,height=650),reduced_motion='reduce')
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
        assert page.locator('#mobile').evaluate('el=>el.scrollWidth<=el.clientWidth && el.scrollHeight<=el.clientHeight')
        page.locator('#mobile').screenshot(path=name+'.png')
    click('#devicesBtn')
    status(on=False)
    preview('disabled')
    click('[data-phone=on]')
    assert 'phone:on' in page.evaluate('events')
    active=dict(on=True,url="https://my-mac.example.com:8443/",notice="Private link ready",paired=True,viewer="Dashboard")
    status(**active)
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
    click('#bgTab')
    status(**active,login=True,background=True)
    preview('background')
    status(**active,pending=True)
    click('[data-phone=login]')
    assert 'phone:login' in page.evaluate('events')
    click('#mobileDone')
    click('#devicesBtn')
    assert not page.is_visible('#pairStep') and not page.is_visible('#pin')
    assert not errors,errors
