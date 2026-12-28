// Inputs are the account snapshot and a clock in milliseconds. Date-only
// deadlines end at the next local midnight, including on DST transitions.
function deadlineLimit(due) {
  if (due.zone) return Date.parse(due.value);
  const end = new Date(due.value + 'T00:00');
  end.setDate(end.getDate() + 1);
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
