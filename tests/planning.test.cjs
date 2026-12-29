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

test('A-07/A-18: group once per task, including midnight and DST',()=>{
  for(const date of ['2026-03-30','2026-10-26']) {
    const day=Date.parse(date+'T00:00');
    const tasks=[{id:'p'},{id:'q',completed:true}];
    const bs=[block(day-3600000,60),block(day-7200000,30),
      block(day-3600000,61),block(day-7200000,30,{confirmed_at:1}),
      block(day-7200000,30,{cancelled:true}),block(day-7200000,30,{task_id:'q'})];
    assert.equal(rules.unresolvedBlocks(bs,tasks,day-1).size,0);
    for(let i=0;i<2;i++) {
      const groups=rules.unresolvedBlocks(bs,tasks,day);
      assert.equal(groups.size,1);
      assert.deepEqual([...groups.get('p')],bs.slice(0,2));
    }
  }
});

test('A-19: late confirmation, undo and reconfirmation count by planned Monday week',()=>{
  const sunday=Date.parse('2026-03-29T23:30');
  const b=block(sunday,120,{id:'b',confirmed_at:sunday/1000+86400});
  const next=block(sunday+1800000,30,{id:'c',confirmed_at:1});
  const bs=[b,next,block(sunday,120,{id:'open'}),b];
  const week=()=>rules.confirmedWeek(bs,sunday);
  assert.equal(week().minutes,120);
  assert.equal(week().items.length,1);
  b.confirmed_at=null;
  assert.equal(week().minutes,0);
  b.confirmed_at=1;
  assert.equal(week().minutes,120);
  assert.equal(rules.confirmedWeek(bs,sunday+1800000).minutes,30);
});

test('midnight DST transition does not shift Monday or date-only cutoff',()=>{
  process.env.TZ='America/Santiago';
  try {
    const monday=Date.parse('2026-09-07T00:00');
    assert.equal(rules.deadlineLimit({value:'2026-09-06'}),monday);
    const week=rules.confirmedWeek([],monday-3600000);
    assert.equal(week.start.getHours(),0);
    assert.equal(week.end.getTime(),monday);
  } finally { process.env.TZ='Europe/Berlin'; }
});

test('A-20: exact threshold, changes, late catch-up and independent completion',()=>{
  const due={value:'2026-11-27T18:00:00+01:00',zone:'Europe/Berlin'};
  const task={id:'a',deadline:due,parent_id:'done'};
  const other={id:'b',deadline:{value:'2026-11-25'}};
  const items=[{id:'done',deadline:due,completed:true},{id:'wish',wished_day:'2026-11-26'},task,other];
  const instant=Date.parse(due.value), start=instant-86400000;
  const at=(now,hours=24)=>rules.deadlineReminders(items,now,hours,1);
  assert.equal(at(start-1).next,start);
  assert.equal(at(start-1).active.length,1);
  assert.equal(at(start,1).active.length,1);
  assert.deepEqual(Array.from(at(start).active,r=>r.task.id),['a','b']);
  assert.equal(at(start).next,instant);
  assert.equal(at(instant-1).active[0].late,false);
  assert.equal(at(instant).active[0].late,true);
  assert.equal(at(instant).next,Infinity);
  task.completed=true;
  assert.equal(at(instant).active.length,1);
  task.completed=false;
  task.deadline={value:'2026-12-10'};
  assert.equal(at(instant).active.length,1);
  task.deadline=null;
  other.completed=true;
  assert.equal(at(instant).active.length,0);
});

test('A-20: date-only alerts stay at local 09:00 across both DST changes',()=>{
  for(const [date,day] of [['2026-03-30','2026-03-28'],['2026-10-26','2026-10-24']]) {
    const due={value:date}, start=Date.parse(day+'T09:00');
    const at=now=>rules.deadlineReminders([{id:'d',deadline:due}],now,24,2);
    assert.equal(at(start-1).active.length,0);
    assert.equal(at(start-1).next,start);
    assert.equal(at(start).active.length,1);
    assert.equal(at(start).next,rules.deadlineLimit(due));
    assert.equal(at(rules.deadlineLimit(due)).active[0].late,true);
  }
});
