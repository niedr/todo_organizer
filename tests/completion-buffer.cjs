// Serialized by Playwright into a page. This holds the real fetch Response,
// not a Playwright Route: no HTTP headers/cookies are delayed or reconstructed.
function installCompletionBuffer({ taskPath, requestMethod = 'PATCH' }) {
  const original = window.fetch.bind(window);
  let release;
  const gate = new Promise(resolve => { release = resolve; });
  const state = window.__completionBuffer = {
    count: 0, ready: false, status: null, error: '', delivered: false,
    failNextList: false, injected401s: 0,
    release,
    restore() { window.fetch = original; },
  };
  window.fetch = async (...args) => {
    const path = String(args[0]), method = args[1]?.method || 'GET';
    if (path === '/api/v1/workspace/tasks' && method === 'GET' && state.failNextList) {
      state.failNextList = false;
      state.injected401s++;
      return new Response('{"error":"authentication required"}', {
        status: 401, headers: { 'Content-Type': 'application/json' },
      });
    }
    if (path !== taskPath || method !== requestMethod) return original(...args);
    state.count++;
    if (state.count !== 1) return original(...args);
    let response;
    try {
      response = await original(...args);
      state.status = response.status;
    } catch (error) {
      state.error = String(error);
      throw error;
    } finally { state.ready = true; }
    await gate;
    state.delivered = true;
    // In particular, a 204 Response must not be rebuilt with a non-null body.
    return response;
  };
}

module.exports = { installCompletionBuffer };
