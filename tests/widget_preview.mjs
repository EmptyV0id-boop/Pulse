// Exercise the script Pulse sends to Scriptable, including the ticket exchange.
// Scriptable owns final type sizing, Lock Screen tint and refresh scheduling.
import assert from 'node:assert/strict'
import {readFileSync} from 'node:fs'
import {runInNewContext} from 'node:vm'

const origin='https://computer.example.ts.net:8443',ticket='1'.repeat(64)
const source=readFileSync(new URL('../widget.js',import.meta.url),'utf8')
  .replaceAll('__SITE__',origin).replaceAll('__TICKET__',ticket)
const basic={ram:8*2**30,memory:16*2**30,load:63,cpu:18,ct:42,gt:58}

async function preview(widgetFamily,stats,status=200,runsInApp=false){
  const labels=[],paths=[]
  let key=runsInApp?null:'test-key',widget
  class Request {
    constructor(url){this.url=url}
    async loadString(){
      paths.push(this.url)
      const activate=this.url===origin+'/widget/activate'
      assert.equal(this.method,activate?'POST':'GET')
      assert.equal(this.headers['X-Pulse-Widget'],activate?ticket:key)
      this.response={statusCode:status}
      return JSON.stringify(activate?{key:'test-key'}:stats)
    }
  }
  class ListWidget {
    addText(value){labels.push(value);return {centerAlignText(){}}}
    addStack(){return this}
    addSpacer(){}
    addDate(){return {applyRelativeStyle(){}}}
    setPadding(){}
    centerAlignContent(){}
    presentMedium(){}
  }
  await runInNewContext('(async()=>{'+source+'\n})()',{
    config:{widgetFamily,runsInApp},Request,ListWidget,
    Keychain:{contains:()=>!!key,get:()=>key,set:(_,value)=>{key=value}},
    Font:{mediumSystemFont(){},boldSystemFont(){}},Color:class {},LinearGradient:class {},
    Script:{setWidget(value){widget=value},complete(){}}
  })
  assert.deepEqual(paths,runsInApp?[origin+'/widget/activate',origin+'/widget/stats']:[origin+'/widget/stats'])
  assert.equal(widget.url,origin+'/')
  assert.ok(widget.refreshAfterDate.getTime()>Date.now())
  const text=labels.join(' ')
  assert.doesNotMatch(text,/NaN|undefined|Infinity|test-key|__TICKET__/)
  return text
}

for(const family of ['small','medium','large','accessoryCircular','accessoryInline','accessoryRectangular']){
  assert.match(await preview(family,{...basic,fps:146}),/146 FPS/)
  assert.match(await preview(family,basic),/50% RAM|RAM 50%/)
  assert.match(await preview(family,{...basic,mac:true}),/50% RAM|RAM 50%/)
  assert.match(await preview(family,{...basic,mac:true,batterylevel:85}),/85% bat/)
  assert.match(await preview(family,basic,503),/offline/i)
}
assert.match(await preview('medium',basic,200,true),/8.0 GiB used/)
assert.match(await preview('medium',basic,401),/new setup script/)
assert.match(await preview('medium',{cpu:0}),/0% CPU/)
console.log('Pulse widget checks passed on six layouts.')
