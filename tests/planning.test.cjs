const test = require('node:test');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const vm = require('node:vm');
process.env.TZ = 'Europe/Berlin';
const rules = {};
vm.runInNewContext(fs.readFileSync(require.resolve('../internal/accounts/planning.js'),'utf8'),rules);
const block = (start,minutes,extra={}) => ({task_id:'p',start_at:start/1000,duration_minutes:minutes,...extra});

test('A-08: day, reservation, extension, cancellation and effort changes',()=>{
  const ordered=[{t:{id:'p',wished_day:'2026-03-26',deadline:{value:'2026-03-27T18:00:00+01:00',zone:'Europe/Berlin'}}},
    {t:{id:'c',parent_id:'p'}}];
  const start=Date.parse('2026-03-27T16:00:00+01:00');
  const gaps=(bs,minutes=120,incomplete=false,now=start-86400000)=>rules.planningGaps(ordered,
    new Map([['p',{minutes,incomplete}]]),bs,now).get('p')??0;
  const b=block(start,60);
  assert.equal(gaps([]),120);
  assert.equal(gaps([b]),60);
  assert.equal(gaps([block(start,120)]),0);
  assert.equal(gaps([{...b,cancelled:true}]),120);
  assert.equal(gaps([{...b,confirmed_at:0}]),120);
  assert.equal(gaps([b],90),30);
  assert.equal(gaps([],90,true),0);
  assert.equal(gaps([block(start+1800000,120,{task_id:'c'}),b]),0);
  assert.equal(gaps([b,{...b,task_id:'c'}]),60);
  assert.equal(gaps([block(start,180)],120,false,start+1800000),30);
  assert.equal(gaps([block(start,180)],180),60);
});

test('A-08: date-only deadline uses next midnight on 23/25 hour days',()=>{
  for(const [day,hours] of [['2026-03-29',23],['2026-10-25',25]]) {
    assert.equal(rules.deadlineLimit({value:day})-Date.parse(day+'T00:00'),hours*3600000);
  }
});
