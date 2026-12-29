const expandedCards = new Set();
const narrowScreen = matchMedia('(max-width: 979px)');
const projectPicker = el('workspace-project');
let boardFilter = 'all';

function icon(name) {
  const ns = 'http://www.w3.org/2000/svg';
  const svg = document.createElementNS(ns,'svg');
  const use = document.createElementNS(ns,'use');
  use.setAttribute('href','#i-'+name);
  svg.setAttribute('aria-hidden','true');
  svg.setAttribute('class','icon');
  svg.append(use);
  return svg;
}
for (const button of document.querySelectorAll('[data-icon]')) {
  button.prepend(icon(button.dataset.icon));
  if (button.ariaLabel) button.title = button.ariaLabel;
}

function sidebar(visible) {
  el('workspace').classList.toggle('show-nav',visible);
  el('content').inert = visible && narrowScreen.matches;
  el('show-sidebar').setAttribute('aria-expanded',String(visible));
}
function closeMobileNav() {
  if (narrowScreen.matches) sidebar(false);
}
sidebar(!narrowScreen.matches);
narrowScreen.onchange = () => sidebar(!narrowScreen.matches);
el('show-sidebar').onclick = () => { sidebar(true); el('hide-sidebar').focus(); };
el('hide-sidebar').onclick = el('shade').onclick = () => { sidebar(false); el('show-sidebar').focus(); };
document.addEventListener('keydown',e => {
  if (el('task-dialog').open || createDialog.open) return;
  if (e.key==='Escape' && !el('workspace').hidden) {
    if (el('content').inert) el('hide-sidebar').click();
    else if (!el('searchbar').hidden) el('end-search').click();
  }
});

const createDialog=el('create-task');
let creationDraft=false;
el('close-create').onclick=()=>createDialog.close();
el('task').addEventListener('input',()=>{ creationDraft=true; });
el('task').addEventListener('change',updateCreationTitle);
function updateCreationTitle() {
  const f=el('task').elements;
  el('create-heading').textContent='Aufgabe hinzufügen · '+
    (f.project_id.selectedOptions[0]?.textContent || 'Eingang')+
    (f.section_id.value?' / '+f.section_id.selectedOptions[0].textContent:'');
}
function finishCreation() {
  createDialog.close();
  const form=el('task');
  form.reset();
  form.querySelector('.advanced').open=false;
  updateDeadlineFields(form);
  updateParent();
  creationDraft=false;
}
function showCreation(kind,section) {
  closeMobileNav();
  const form=el(kind);
  if (kind==='task') {
    const f=form.elements;
    if (!activeForms.has(form) && !creationDraft) {
      f.project_id.value = projectPicker.value==='*'?'':projectPicker.value;
      updateParent();
      f.section_id.value = section || '';
      form.querySelector('.form-status').textContent='';
    }
    updateCreationTitle();
    createDialog.showModal();
    f.title.focus();
    form.querySelector('.create-scroll').scrollTop=0;
    return;
  }
  form.closest('details').open = true;
  if (kind==='section' && projectPicker.value && projectPicker.value!=='*' && !form.elements.name.value) {
    form.elements.project_id.value=projectPicker.value;
  }
  form.elements.name.focus();
  form.closest('details').scrollIntoView({block:'nearest'});
}
for (const button of document.querySelectorAll('[data-create]')) {
  button.onclick = () => showCreation(button.dataset.create);
}
function chooseProject(id) {
  projectPicker.value = id;
  boardFilter = 'all';
  switchView(id && id!=='*'?'board':'list');
}
el('inbox').onclick = () => chooseProject('');
el('find').onclick = () => {
  chooseProject('*');
  el('searchbar').hidden = false;
  el('query').focus();
};
el('query').oninput = () => renderTasks();
el('end-search').onclick = () => switchView('list');
function matchesQuery(t) {
  const query = el('query').value.trim().toLocaleLowerCase('de');
  if (!query) return true;
  return [t.title,t.note,...labels.filter(l=>t.label_ids.includes(l.id)).map(l=>l.name)]
    .some(value=>value?.toLocaleLowerCase('de').includes(query));
}
function overdue(t) {
  return !t.completed && t.deadline && deadlineLimit(t.deadline)<=Date.now();
}
for (const button of el('filters').children) {
  button.onclick = () => { boardFilter=button.dataset.filter; renderTasks(); };
}

function renderNavigation(selection,roots,columns) {
  const projectMode = viewMode==='board' || viewMode==='list';
  const board = viewMode==='board';
  const title = projectPicker.selectedOptions[0]?.textContent || 'Alle Aufgaben';
  const today = localDay(new Date());
  const counts=new Map();
  for (const t of tasks) if (!t.completed) counts.set(t.project_id,(counts.get(t.project_id)||0)+1);
  const openCount = id => counts.get(id) || 0;
  el('inbox-count').textContent = openCount('');
  el('today-count').textContent = tasks.filter(t=>matchesDayView(t,today,'today')).length;
  el('inbox').setAttribute('aria-pressed',String(projectMode && selection===''));
  el('projects').replaceChildren();
  for (const project of projects) {
    const button=document.createElement('button'), badge=document.createElement('small');
    badge.textContent=openCount(project.id);
    badge.title='Offene Aufgaben einschließlich Unteraufgaben';
    button.append(icon('hash'),project.name,badge);
    button.setAttribute('aria-pressed',String(projectMode && selection===project.id));
    button.onclick=()=>chooseProject(project.id);
    el('projects').append(button);
  }
  el('view-board').disabled=selection==='*';
  el('view-board').title=selection==='*'?'Zuerst ein Projekt wählen':'Board';
  el('page-name').textContent=projectMode?title:
    {today:'Heute',upcoming:'Demnächst',calendar:'Kalender',week:'Woche'}[viewMode];
  el('hash').hidden=!projectMode || !selection || selection==='*';
  el('filters').hidden=!board;
  const summary=el('summary');
  summary.textContent='';
  if (board) {
    const total=roots.filter(g=>g.root.project_id===selection).length;
    const count=el('board').querySelectorAll('.board-card').length;
    summary.textContent=columns.length+(columns.length===1?' Modul':' Module')+' im Blick · '+
      (boardFilter==='all'?'':count+' von ')+total+(total===1?' Hauptaufgabe':' Hauptaufgaben');
    const due=tasks.filter(t=>t.project_id===selection && overdue(t)).length;
    for(const button of el('filters').children) {
      button.setAttribute('aria-pressed',String(boardFilter===button.dataset.filter));
      if(button.dataset.filter==='overdue') button.textContent='Überfällig ('+due+')';
    }
    if (!count && boardFilter!=='all') {
      const empty=document.createElement('p');
      empty.className='empty-state';
      empty.textContent='Keine Aufgaben für diesen Filter.';
      el('board').append(empty);
    }
  } else if (viewMode==='today') {
    summary.textContent=new Intl.DateTimeFormat('de-DE',{dateStyle:'full'}).format(new Date());
  }
}

function columnHeader(column,count) {
  const header=document.createElement('header'), title=document.createElement('h2'),
    badge=document.createElement('small'), add=document.createElement('button');
  title.textContent=column.name;
  badge.textContent=count;
  add.append(icon('plus'));
  add.title='Aufgabe in '+column.name+' hinzufügen';
  add.setAttribute('aria-label',add.title);
  add.onclick=()=>showCreation('task',column.id);
  header.append(title,badge,add);
  return header;
}

// Reuse the existing write handlers and task details, including pending states.
function compactCard(row,t,children) {
  const check=row.querySelector('.task-complete'), status=row.querySelector('.task-state');
  const feedback=row.querySelector('.task-status'), gap=row.querySelector('.planning-gap');
  const title=document.createElement('button'), panel=document.createElement('div');
  row.classList.add('compact');
  row.classList.toggle('done',t.completed);
  check.title=check.textContent;
  check.setAttribute('aria-label',check.textContent+' · '+t.title);
  title.type='button'; title.className='card-title'; title.textContent=t.title;
  title.title='Details und Planung';
  panel.className='card-details';
  panel.append(...row.childNodes);
  row.append(check,status,title);
  if(children.length) {
    const tally=document.createElement('small');
    tally.textContent=children.filter(item=>item.t.completed).length+'/'+children.length;
    tally.title='Erledigte Unteraufgaben';
    row.append(tally);
  }
  if(t.deadline && !t.completed) {
    const due=document.createElement('span');
    due.className='due'+(overdue(t)?' late':'');
    const date=new Date(t.deadline.value.slice(0,10)+'T12:00');
    due.append(icon('calendar'),date.toLocaleDateString('de-DE',{day:'numeric',month:'short'}));
    due.title=(overdue(t)?'Überfällig · ':'Frist · ')+t.deadline.value;
    row.append(due);
  }
  if(gap) row.append(gap);
  row.append(panel,feedback);
  title.setAttribute('aria-haspopup','dialog');
  title.onclick=()=>openPlanEditor(t);
  title.disabled=check.disabled;
  if (panel.querySelector('.move-form')) {
    const move=document.createElement('button');
    move.type='button'; move.className='quick-move';
    move.setAttribute('aria-label','Abschnitt wechseln');
    move.title='Abschnitt wechseln'; move.append(icon('ellipsis'));
    row.insertBefore(move,title.nextSibling);
    function expand(open) {
      panel.hidden=!open;
      move.setAttribute('aria-expanded',String(open));
      if(open) expandedCards.add(t.id); else expandedCards.delete(t.id);
    }
    expand(expandedCards.has(t.id));
    move.onclick=()=>expand(panel.hidden);
  } else panel.hidden=true;
  return row;
}
