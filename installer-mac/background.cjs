// Generate the Finder backdrop in Finder points with extra edge coverage. Finder supplies both real icons.
const fs = require('node:fs')
const { Resvg } = require('@resvg/resvg-js')
let svg = `<svg xmlns="http://www.w3.org/2000/svg" width="740" height="500">
<defs>
 <linearGradient id="line"><stop stop-color="#ac78ff"/><stop offset="0.5" stop-color="#8341ff" stop-opacity=".13"/><stop offset="1" stop-color="#b38bff"/></linearGradient>
 <radialGradient id="light"><stop stop-color="#6230c6" stop-opacity=".32"/><stop offset="1" stop-color="#6536b7" stop-opacity="0"/></radialGradient>
 <radialGradient id="orb" cx="55%" cy="57%" r="58%"><stop stop-color="#0b0815"/><stop offset=".55" stop-color="#20133b"/><stop offset=".86" stop-color="#713dca"/><stop offset="1" stop-color="#e5d7ff"/></radialGradient>
 <!-- Blend Finder's black captions into the canvas if it enforces a minimum size. -->
 <linearGradient id="shade" x1="0" y1="0" x2="0" y2="1">
  <stop stop-color="#000" stop-opacity="0"/><stop offset=".44" stop-color="#000"/>
  <stop offset=".67" stop-color="#000"/><stop offset="1" stop-color="#000" stop-opacity="0"/>
 </linearGradient>
</defs>
<rect width="740" height="500" fill="#08070e"/>
<ellipse cx="330" cy="390" rx="440" ry="270" fill="url(#light)"/>
<ellipse cx="330" cy="-25" rx="295" ry="150" fill="url(#light)"/>
<rect y="167" width="740" height="167" fill="url(#shade)"/>
<rect y="242" width="740" height="36" fill="#000"/>`
for (let i=0;i<10;i++){
 const f=i/9
 svg+=`<path d="M-5 ${307+80*f} C130 ${465-176*f} 172 ${254+98*f} 330 ${363+22*f} S540 ${260+188*f} 666 ${346-70*f}" stroke="url(#line)" stroke-width="2.6" stroke-opacity=".42" fill="none"/>`
}
for(const [x,y,r] of [[63,76,15],[107,115,5],[588,101,21],[614,64,6],[44,292,7],[592,377,10]]){
 svg+=`<circle cx="${x}" cy="${y}" r="${r}" fill="url(#orb)"/><ellipse cx="${x-r*.34}" cy="${y-r*.67}" rx="${r*.23}" ry="${r*.09}" fill="#f1eaff" opacity=".64"/>`
}
svg+=`<path d="M273 188h24l10-24 16 49 13-36 6 11h45m-15-15 15 15-15 15" stroke="#b69aff" stroke-width="4.5" fill="none" stroke-linecap="round" stroke-linejoin="round"/>
</svg>`
// No @2x suffix, resolution tags or multiple frames for Finder to rescale.
fs.writeFileSync('backdrop.png',new Resvg(svg).render().asPng())
