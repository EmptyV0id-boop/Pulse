// Only the static HTML shell is cached. No pairing or sensor responses.
const shell='pulse-shell-1' // Preserve offline fallback during the layout upgrade.
async function remember(response){
 if(!response.ok||response.headers.get('X-Pulse-Page')!=='mobile')return
 try{const cache=await caches.open(shell);await cache.put('/',response.clone())}catch{}
}
self.addEventListener('install',event=>event.waitUntil((async()=>{
 await self.skipWaiting()
 try{await remember(await fetch('/',{cache:'no-store',signal:AbortSignal.timeout(5000)}))}catch{}
})()))
self.addEventListener('activate',event=>event.waitUntil(self.clients.claim()))
self.addEventListener('fetch',event=>{
 const r=event.request,url=new URL(r.url)
 if(r.mode!=='navigate'||r.method!=='GET'||url.origin!==self.location.origin||url.pathname!=='/')return
 event.respondWith(openPulse(r))
})
async function openPulse(request){
 const controller=new AbortController()
 const deadline=setTimeout(()=>controller.abort(),5000)
 try{
  const response=await fetch(request,{signal:controller.signal})
  if(response.ok&&response.headers.get('X-Pulse-Page')==='mobile'){await remember(response);return response}
 }catch{}finally{clearTimeout(deadline)}
 try{const cached=await (await caches.open(shell)).match('/');if(cached)return cached}catch{}
 return new Response(`<!doctype html><html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>Pulse</title><style>
body{background:#090a10;color:#faf9ff;margin:0;min-height:100dvh;display:grid;place-items:center;text-align:center;font:16px -apple-system,system-ui,sans-serif}
main{max-width:340px;padding:26px}strong{font-size:25px;color:#bda6ff}h1{font-size:23px}p{color:#c2c2d2;line-height:1.5}button{font:inherit;background:#b59cff;color:#141021;border:none;border-radius:12px;padding:12px 22px}</style>
<main><strong>Pulse</strong><h1>Waiting for your computer</h1><p>Keep Pulse running on your Mac or PC and check Tailscale on both devices. To check the link, open Devices on Mac or Settings → Devices on Windows.</p><button>Try again</button><p id="status" role="status">Reconnecting automatically…</p></main>
<script>
let busy=false
async function retry(){
 if(busy||document.hidden)return
 busy=true
 const ctrl=new AbortController(),timer=setTimeout(()=>ctrl.abort(),4000)
 try{
 const res=await fetch('/ready',{cache:'no-store',signal:ctrl.signal})
 if(res.status===204&&res.headers.get('X-Pulse-Page')==='mobile'){location.reload();return}
 }catch{}finally{clearTimeout(timer);busy=false}
}
document.querySelector('button').onclick=()=>location.reload()
document.addEventListener('visibilitychange',retry)
setInterval(retry,3000)
<\/script></html>`,{headers:{'Content-Type':'text/html; charset=utf-8','Cache-Control':'no-store','Content-Security-Policy':"default-src 'none'; style-src 'unsafe-inline'; script-src 'unsafe-inline'; connect-src 'self'; frame-ancestors 'none'"}})
}

