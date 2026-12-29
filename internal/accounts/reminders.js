const reminderDialog=el('reminders'), reminderHours=el('reminder-hours'), reminderDays=el('reminder-days');
let reminderTimer, reminderSignature;
let visibleDeadlines=new Set();
function reminderKey() { return 'reminder-lead:'+workspaceAccount; }

function loadReminderSettings() {
  let prefs;
  try { prefs=JSON.parse(localStorage.getItem(reminderKey())); } catch {}
  for(const [select,value] of [[reminderHours,prefs?.hours],[reminderDays,prefs?.days]]) {
    select.value=value;
    if(select.selectedIndex<0) select.value=select.querySelector('[selected]').value;
  }
  el('reminder-saved').textContent='Gilt für dein Konto in diesem Browser.';
}
window.addEventListener('storage',event=>{
  if(!el('workspace').hidden && (event.key===reminderKey() || event.key===null)) {
    loadReminderSettings();
    renderReminders();
  }
});
for(const select of [reminderHours,reminderDays]) {
  select.onchange=()=>{
    try {
      localStorage.setItem(reminderKey(),JSON.stringify({hours:reminderHours.value,days:reminderDays.value}));
      el('reminder-saved').textContent='Für dein Konto in diesem Browser gespeichert.';
    } catch { el('reminder-saved').textContent='Nur für diese Sitzung übernommen.'; }
    renderReminders();
  };
}

function reminderDate({task,late}) {
  const due=task.deadline;
  const [year,month,day]=due.value.slice(0,10).split('-');
  let label=day+'.'+month+'.'+year;
  if(due.zone) {
    const time=due.value.slice(11,19);
    label+=' · '+(time.endsWith(':00')?time.slice(0,5):time)+' Uhr';
    if(due.zone!==blockZone) label+=' ('+due.zone+')';
  }
  return (late?'Überfällig seit ':'Fällig am ')+label;
}

function openReminderTask(id) {
  const task=tasks.find(t=>t.id===id);
  if(!task || task.completed || !task.deadline) return;
  reminderDialog.close();
  openPlanEditor(task);
}
function showReminders() {
  closeMobileNav();
  renderReminders();
  reminderDialog.showModal();
}
el('open-reminders').onclick=el('reminder-all').onclick=showReminders;
reminderDialog.querySelector('header button').onclick=()=>reminderDialog.close();

function clearReminders() {
  clearTimeout(reminderTimer);
  reminderSignature=undefined;
  visibleDeadlines.clear();
  reminderDialog.close();
  el('reminder-settings').open=false;
  el('reminder-strip').hidden=true;
  el('reminder-task').onclick=null;
  for(const id of ['reminder-task','reminder-date','reminder-count','reminder-list','reminder-all']) el(id).replaceChildren();
}

function renderReminders() {
  clearTimeout(reminderTimer);
  if(el('workspace').hidden) return;
  const now=Date.now();
  const {active,next}=deadlineReminders(tasks,now,Number(reminderHours.value),Number(reminderDays.value));
  // The existing planning tick covers distant dates and clock changes.
  if(next-now<=60000) reminderTimer=setTimeout(renderReminders,Math.max(1,next-Date.now()));
  const signature=JSON.stringify(active.map(({task,late})=>[task.id,task.title,task.deadline,late]));
  if(signature===reminderSignature) return;
  reminderSignature=signature;
  // A new alert must be visible even when an earlier deadline is still open.
  const key=item=>item.task.id+'@'+item.limit;
  const first=active.find(item=>!visibleDeadlines.has(key(item))) || active[0];
  visibleDeadlines=new Set(active.map(key));
  const list=el('reminder-list');
  list.replaceChildren();
  el('reminder-count').textContent=active.length || '';
  el('reminder-empty').hidden=!!active.length;
  const strip=el('reminder-strip');
  strip.hidden=!active.length;
  if(!active.length) {
    el('reminder-task').onclick=null;
    el('reminder-task').textContent=el('reminder-date').textContent='';
    return;
  }
  strip.classList.toggle('late',first.late);
  el('reminder-task').textContent=first.task.title;
  el('reminder-task').onclick=()=>openReminderTask(first.task.id);
  el('reminder-date').textContent=reminderDate(first);
  el('reminder-all').textContent=active.length===1?'Fristen':'Alle '+active.length;
  for(const item of active) {
    const li=document.createElement('li'), button=document.createElement('button'), date=document.createElement('span');
    date.textContent=reminderDate(item);
    button.classList.toggle('late',item.late);
    button.setAttribute('aria-haspopup','dialog');
    button.append(item.task.title,date);
    button.onclick=()=>openReminderTask(item.task.id);
    li.append(button);
    list.append(li);
  }
}
