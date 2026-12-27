from playwright.sync_api import sync_playwright
from pathlib import Path
with sync_playwright() as p:
 b=p.chromium.launch(executable_path='/usr/bin/google-chrome',args=['--no-sandbox'])
 page=b.new_page(viewport=dict(width=680,height=422),reduced_motion="reduce")
 page.on("pageerror",lambda ex: print(ex))
 page.goto(Path("setup.html").resolve().as_uri())
 page.evaluate("window.webkit={messageHandlers:{pulse:{postMessage:a=>window.sent=a}}}")
 page.screenshot(path='ready.png')
 page.get_by_text('Just me').click()
 page.get_by_text('Install Pulse →').click()
 page.wait_for_timeout(500)
 assert page.evaluate('window.sent')=='mine'
 for s in ['permission','error','exists','openError','done']:
  page.evaluate("render('%s')"%s)
  assert page.evaluate('document.querySelector(".actions").getBoundingClientRect().bottom < document.querySelector("footer").getBoundingClientRect().top')
 page.screenshot(path='done.png')
 page.get_by_text('Open Pulse').click()
 assert page.evaluate('window.sent')=='open'
