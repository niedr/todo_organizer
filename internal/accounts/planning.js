// Inputs are the account snapshot and a clock in milliseconds. Date-only
// deadlines end at the next local midnight, including on DST transitions.
function deadlineLimit(due) {
  if (due.zone) return Date.parse(due.value);
  const end = new Date(due.value + 'T00:00');
  end.setHours(24,0,0,0);
  return end.getTime();
}

function planningGaps(ordered, effort, blocks, now) {
  const tasks = new Map(ordered.map(({t}) => [t.id, t]));
  const gaps = new Map(), intervals = new Map();
  for (const {t} of ordered) {
    const rest = effort.get(t.id);
    if (!t.completed && t.deadline && !rest.incomplete && rest.minutes > 0) {
      intervals.set(t.id, {limit: deadlineLimit(t.deadline), windows: []});
    }
  }
  for (const b of blocks) {
    if (b.cancelled || b.confirmed_at != null) continue;
    const start = b.start_at * 1000, end = start + b.duration_minutes * 60000;
    if (end <= now) continue;
    let task = tasks.get(b.task_id);
    // Bound traversal even for an inconsistent legacy parent chain.
    for (let i = 0; task && !task.completed && i < tasks.size; i++) {
      const group = intervals.get(task.id);
      if (group && Math.max(start, now) < Math.min(end, group.limit)) {
        group.windows.push([Math.max(start, now), Math.min(end, group.limit)]);
      }
      task = tasks.get(task.parent_id);
    }
  }
  for (const [id, {windows}] of intervals) {
    let covered = 0, cursor = now;
    for (const [start, end] of windows.sort((a,b) => a[0] - b[0])) {
      covered += Math.max(0, end - Math.max(start, cursor));
      cursor = Math.max(cursor, end);
    }
    const missing = effort.get(id).minutes - Math.floor(covered / 60000);
    if (missing > 0) gaps.set(id, missing);
  }
  return gaps;
}

// Recompute from the current snapshot instead of writing a daily job record.
function unresolvedBlocks(blocks, tasks, now) {
  const midnight = new Date(now);
  midnight.setHours(0,0,0,0);
  const open = new Set(tasks.filter(t => !t.completed).map(t => t.id));
  const groups = new Map();
  for (const b of blocks) {
    if (!open.has(b.task_id) || b.cancelled || b.confirmed_at != null ||
        b.start_at * 1000 + b.duration_minutes * 60000 > midnight) continue;
    if (!groups.has(b.task_id)) groups.set(b.task_id, []);
    groups.get(b.task_id).push(b);
  }
  return groups;
}

function confirmedWeek(blocks, anchor) {
  const start = new Date(anchor);
  start.setDate(start.getDate() - (start.getDay()+6)%7);
  start.setHours(0,0,0,0);
  const end = new Date(start);
  end.setDate(end.getDate()+7);
  end.setHours(0,0,0,0);
  const entries = new Map();
  for (const b of blocks) {
    const at = b.start_at * 1000;
    if (!b.cancelled && b.confirmed_at != null && at >= start && at < end) entries.set(b.id,b);
  }
  const items = [...entries.values()].sort((a,b) => a.start_at-b.start_at);
  return {start,end,items,minutes:items.reduce((sum,b) => sum+b.duration_minutes,0)};
}

// Timed deadlines have an absolute instant. Date-only reminders follow the
// local calendar, so crossing a DST boundary must not shift the 09:00 alert.
function deadlineReminders(tasks, now, hours, days) {
  const active=[];
  let next=Infinity;
  for(const task of tasks) {
    const due=task.deadline;
    if(task.completed || !due) continue;
    const limit=deadlineLimit(due);
    let at;
    if(due.zone) {
      at=limit-hours*3600000;
    } else {
      const morning=new Date(due.value+'T09:00');
      morning.setDate(morning.getDate()-days);
      at=morning.getTime();
    }
    if(now<at) {
      next=Math.min(next,at);
      continue;
    }
    const late=now>=limit;
    if(!late) next=Math.min(next,limit);
    active.push({task,limit,late});
  }
  // Lead with the next deadline, then the most recently missed one.
  active.sort((a,b)=>Number(a.late)-Number(b.late) ||
    (a.late ? b.limit-a.limit : a.limit-b.limit) || a.task.id.localeCompare(b.task.id));
  return {active,next};
}
