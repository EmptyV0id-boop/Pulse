// Pulse for Scriptable. Run once in the app before adding a widget.
// This private setup ticket expires in five minutes and works once.
const site = "__SITE__"
const ticket = "__TICKET__"
const slot = "Pulse.widget." + site + "." + ticket.slice(0,12)
const family = config.widgetFamily || "medium"
const accessory = family.startsWith("accessory")
const widget = new ListWidget()
let stats, problem = "Check PC and Tailscale"
async function request(path, key, method) {
  const r = new Request(site + "/widget/" + path)
  r.method = method
  r.headers = {"X-Pulse-Widget":key}
  r.onRedirect = () => null
  r.timeoutInterval = 8
  const body = await r.loadString()
  if (r.response.statusCode === 401) problem = "Copy a new setup script"
  if (r.response.statusCode !== 200) throw Error("Unavailable")
  return JSON.parse(body)
}
try {
  if (!Keychain.contains(slot) && config.runsInApp) {
    const auth = await request("activate", ticket, "POST")
    Keychain.set(slot, auth.key)
  }
  if (Keychain.contains(slot)) stats = await request("stats", Keychain.get(slot), "GET")
  else problem = "Run Pulse in Scriptable"
} catch {}
const now = new Date()
widget.refreshAfterDate = new Date(now.getTime()+15*60000)
const num = (x,suffix="") => Number.isFinite(x) ? Math.round(x)+suffix : "—"
const pct = (x,total) => Number.isFinite(x)&&total>0 ? num(x/total*100,"%") : "—"
const s = stats || {}
const fps = s.mac ? num(s.batterylevel,"% battery") : num(s.fps," FPS"), gpu = num(s.load,"%"), cpu = num(s.cpu,"%")
const ram = pct(s.ram,s.memory), vram = pct(s.vram,s.total)
const clock = now.toLocaleTimeString([], {hour:"2-digit",minute:"2-digit"})
function label(parent,text,size,color,bold=true){
  const l = parent.addText(text)
  l.font = bold ? Font.boldSystemFont(size) : Font.mediumSystemFont(size)
  l.lineLimit = 1
  l.minimumScaleFactor = 0.68
  if(!accessory) l.textColor = new Color(color || "#f5f4ff")
  return l
}
if (accessory) {
  if (family === "accessoryInline") {
    widget.addText(stats ? "Pulse · "+fps+" · "+clock : "Pulse · Offline")
  } else if (family === "accessoryCircular") {
    label(widget,stats ? (s.mac?num(s.cpu,"%"):num(s.fps)) : "—",19).centerAlignText()
    label(widget,stats ? clock : "Offline",9).centerAlignText()
  } else {
    label(widget,stats ? "Pulse  ·  "+clock : "Pulse offline",12)
    label(widget,stats ? fps+"   GPU "+gpu : problem,14)
    if(stats) label(widget,"CPU "+cpu+"   RAM "+ram,12)
  }
} else {
  const small = family==="small"
  const gradient = new LinearGradient()
  gradient.colors = [new Color("#29213f"),new Color("#10111a")]
  gradient.locations = [0,1]
  widget.backgroundGradient = gradient
  widget.setPadding(13,14,13,14)
  const top=widget.addStack()
  top.centerAlignContent()
  label(top,"Pulse",16,"#c5aeff")
  top.addSpacer()
  if(stats){
    const age=top.addDate(now)
    age.applyRelativeStyle()
    age.font=Font.mediumSystemFont(11)
    age.textColor=new Color("#c8c5db")
  }
  widget.addSpacer()
  if(!stats){
    label(widget,"Offline",21)
    const msg=label(widget,problem,13,"#d1cce2",false)
    msg.lineLimit=2
  } else {
    label(widget,s.mac?(Number.isFinite(s.batterylevel)?fps:"Apple silicon"):Number.isFinite(s.fps)?fps:"No frames",small?22:26)
    widget.addSpacer()
    for(const [name,value,temp,color] of [["GPU",gpu,s.gt,"#67dfca"],["CPU",cpu,s.ct,"#ffb47c"]]){
      const row=widget.addStack()
      label(row,name+"  "+value,14,color)
      row.addSpacer()
      label(row,num(temp,"°C"),13)
      if(!small) row.addSpacer()
      if(!small){
        const video=name==="GPU"
        if(s.mac&&video){label(row,"Mac",13,"#c5aeff");continue}
        label(row,(video?"VRAM   ":"RAM   ")+(video?vram:ram),13,"#c5aeff")
      }
      widget.addSpacer(3)
    }
  }
}
Script.setWidget(widget)
if(config.runsInApp) await widget.presentMedium()
Script.complete()
