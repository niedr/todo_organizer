package accounts

const planningFields = `<label>Aufwandsschätzung (Minuten) <input name="estimate_minutes" type="number" min="0" max="2147483647" step="1"></label>
<label>Noch benötigte Zeit (Minuten) <input name="remaining_minutes" type="number" min="0" max="2147483647" step="1"></label>
<label>Wunschtag <input name="wished_day" type="date" max="9999-12-31"></label>
<label>Fristdatum <input name="deadline_day" type="date" max="9999-12-31"></label>
<label>Fristuhrzeit (optional) <input name="deadline_time" type="time" step="1"></label>
<label>Zeitzone der Frist <input name="deadline_zone" placeholder="Europe/Budapest" maxlength="255"></label>
<label>UTC-Offset der Frist (z. B. +01:00) <input name="deadline_offset" pattern="(?:\+|-)[0-9]{2}:[0-9]{2}" placeholder="+01:00"></label>`

const planningScript = `
const planningControls=['estimate_minutes','remaining_minutes','wished_day','deadline_day','deadline_time','deadline_zone','deadline_offset'];
const planEditor=el('plan-editor');
let editSession=null;

function localDay(date) {
  const pad=n=>String(n).padStart(2,'0');
  return String(date.getFullYear()).padStart(4,'0')+'-'+pad(date.getMonth()+1)+'-'+pad(date.getDate());
}
function matchesDayView(t,today,mode) {
  if(t.completed) return false;
  const days=[t.wished_day,t.deadline?.value.slice(0,10)];
  return days.some(day=>day && (mode==='today'?day===today:day>today));
}
// orderedTasks returns each parent before its descendants. Accumulate from
// leaves upward, using a manual parent value in place of its child subtotal.
function remainingEffort(ordered) {
  const result=new Map(), children=new Map(), parents=new Set();
  for(const {t} of ordered) if(t.parent_id) parents.add(t.parent_id);
  for(let i=ordered.length-1;i>=0;i--) {
    const {t}=ordered[i], subtotal=children.get(t.id)||{minutes:0,incomplete:false};
    const own=t.remaining_minutes ?? (parents.has(t.id)?null:t.estimate_minutes);
    const effort=own!=null?{minutes:own,incomplete:false}:
      (parents.has(t.id)?subtotal:{minutes:0,incomplete:true});
    result.set(t.id,effort);
    if(!t.completed && t.parent_id) {
      const parent=children.get(t.parent_id)||{minutes:0,incomplete:false};
      children.set(t.parent_id,{minutes:parent.minutes+effort.minutes,incomplete:parent.incomplete||effort.incomplete});
    }
  }
  return result;
}
function updateGaps(ordered,effort) {
  const gaps=planningGaps(ordered,effort,blocks,Date.now());
  for(const node of document.querySelectorAll('.planning-gap')) {
    const minutes=gaps.get(node.dataset.forTask);
    node.textContent=minutes?'Bis zur Frist fehlen '+minutes+' min im Plan.':'';
  }
}
let dueCount=0;
function tickPlanning() {
  if(el('workspace').hidden) return;
  if(renderedDay!==localDay(new Date()) || (viewMode==="board" && dueCount!==tasks.filter(overdue).length)) { renderTasks(); return; }
  const ordered=orderedTasks();
  updateGaps(ordered,remainingEffort(ordered));
}
setInterval(tickPlanning,60000);
document.addEventListener('visibilitychange',()=>{ if(!document.hidden) tickPlanning(); });
function planningSummary(t,effort) {
  const lines=[];
  if(t.estimate_minutes!=null) lines.push('Aufwandsschätzung: '+t.estimate_minutes+' min');
  const remaining=effort.incomplete?(effort.minutes?'mindestens '+effort.minutes+' min (unvollständig)':'unbekannt'):effort.minutes+' min';
  lines.push('Noch benötigte Zeit: '+remaining);
  if(t.wished_day) lines.push('Wunschtag: '+t.wished_day);
  if(t.deadline) lines.push('Frist: '+t.deadline.value.replace('T',' ')+(t.deadline.zone?' ('+t.deadline.zone+')':''));
  return lines.join('\n');
}
function clearPlanningFields(form) {
  for(const name of planningControls) form.elements[name].value='';
  updateDeadlineFields(form);
}
function updateDeadlineFields(form) {
  const timed=!!form.elements.deadline_time.value;
  for(const name of ['deadline_zone','deadline_offset']) {
    form.elements[name].disabled=!timed;
    form.elements[name].required=timed;
  }
  form.elements.deadline_day.required=timed;
  if(timed && !form.elements.deadline_zone.value) {
    form.elements.deadline_zone.value=Intl.DateTimeFormat().resolvedOptions().timeZone||'';
  }
}
function planningValues(form) {
  const value=name=>form.elements[name].value;
  const minutes=name=>value(name)===''?null:Number(value(name));
  const day=value('deadline_day'), time=value('deadline_time');
  const deadline=day?(time?{
    value:day+'T'+(time.length===5?time+':00':time)+value('deadline_offset'),
    zone:value('deadline_zone').trim()
  }:{value:day}):null;
  return {estimate_minutes:minutes('estimate_minutes'),remaining_minutes:minutes('remaining_minutes'),
    wished_day:value('wished_day')||null,deadline};
}
function openPlanEditor(t) {
  if(editSession && planEditor.querySelector('fieldset').disabled) return;
  const fields=planEditor.elements, due=t.deadline;
  fields.estimate_minutes.value=t.estimate_minutes??'';
  fields.remaining_minutes.value=t.remaining_minutes??'';
  fields.wished_day.value=t.wished_day??'';
  fields.deadline_day.value=due?.value.slice(0,10)||'';
  fields.deadline_time.value=due?.zone?due.value.slice(11,19):'';
  fields.deadline_zone.value=due?.zone||'';
  fields.deadline_offset.value=due?.zone?(due.value.endsWith('Z')?'+00:00':due.value.slice(19)):'';
  updateDeadlineFields(planEditor);
  editSession={id:t.id,initial:planningValues(planEditor)};
  el('plan-heading').textContent='Planung bearbeiten · '+t.title;
  planEditor.querySelector('.form-status').textContent='';
  planEditor.hidden=false;
  fields.estimate_minutes.focus();
}
function closePlanEditor() {
  editSession=null;
  clearPlanningFields(planEditor);
  planEditor.querySelector('fieldset').disabled=false;
  planEditor.querySelector('.form-status').textContent='';
  el('plan-heading').textContent='Planung bearbeiten';
  planEditor.hidden=true;
}
for(const form of [el('task'),planEditor]) {
  form.elements.deadline_time.addEventListener('input',()=>updateDeadlineFields(form));
  updateDeadlineFields(form);
}
el('cancel-plan').onclick=closePlanEditor;
planEditor.onsubmit=async event=>{
  event.preventDefault();
  const session=editSession, fieldset=planEditor.querySelector('fieldset');
  if(!session || fieldset.disabled || taskWrites.has(session.id) || moveState) return;
  const changes=planningValues(planEditor);
  for(const key of Object.keys(changes)) {
    if(JSON.stringify(changes[key])===JSON.stringify(session.initial[key])) delete changes[key];
  }
  if(!Object.keys(changes).length) { closePlanEditor(); return; }
  fieldset.disabled=true;
  try {
    if(await patchTask(session.id,changes,planEditor) && editSession===session) closePlanEditor();
  } finally {
    if(editSession===session) fieldset.disabled=false;
  }
};
`
