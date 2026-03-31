/* ═══════════════════════════════════════════════════════════════════════════
   Porton — Dev Port Manager  |  app.js
   Vanilla JS, no dependencies.  Talks to the Go backend over fetch().
   ═══════════════════════════════════════════════════════════════════════════ */

'use strict';

/* ── 1. Configuration ────────────────────────────────────────────────────── */

/** Base URL of the Go backend REST API. Change this if you run on a different port. */
const API_BASE = 'http://localhost:9090';

/* ── 2. API layer ────────────────────────────────────────────────────────── */

/**
 * fetchApps — GET /apps
 * Returns the current list of running apps from the backend.
 * @returns {Promise<Array>} Array of App objects: {name, pid, port, start_time}
 */
async function fetchApps() {
  const res = await fetch(`${API_BASE}/apps`);
  if (!res.ok) throw new Error(`Failed to load apps (${res.status})`);
  return res.json();
}

/**
 * startApp — POST /run
 * Asks the backend to launch a new process.
 * The backend auto-assigns a free port from its 9000–9999 range.
 * @param {string} name    Unique app identifier
 * @param {string} command Shell command to execute (e.g. "npm start")
 * @returns {Promise<Object>} The created App object
 */
async function startApp(name, command) {
  const res = await fetch(`${API_BASE}/run`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ name, command }),
  });

  const data = await res.json();

  // The backend returns {"error": "..."} for all error cases
  if (!res.ok) {
    throw new Error(data.error || `Start failed (${res.status})`);
  }

  return data;
}

/**
 * stopApp — POST /stop
 * Asks the backend to kill the named process.
 * @param {string} name App name to stop
 * @returns {Promise<Object>} {message: "app <name> stopped"}
 */
async function stopApp(name) {
  const res = await fetch(`${API_BASE}/stop`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ name }),
  });

  const data = await res.json();

  if (!res.ok) {
    throw new Error(data.error || `Stop failed (${res.status})`);
  }

  return data;
}

/* ── 3. UI helpers ───────────────────────────────────────────────────────── */

/** Reference to the active toast auto-dismiss timer. */
let toastTimer = null;

/**
 * showToast — displays a brief notification at the bottom-right of the screen.
 * Auto-dismisses after 3 seconds.
 * @param {string}  message  Text to display
 * @param {boolean} isError  If true, renders in red (error style); otherwise green
 */
function showToast(message, isError = false) {
  const toast = document.getElementById('toast');
  toast.textContent = message;
  toast.className = `toast toast--visible ${isError ? 'toast--error' : 'toast--success'}`;

  // Reset any existing dismiss timer
  clearTimeout(toastTimer);
  toastTimer = setTimeout(() => {
    toast.className = 'toast'; // hide it
  }, 3000);
}

/**
 * setLoading — toggles the Start button between its normal and loading states.
 * Disabling the button prevents duplicate submissions.
 * @param {HTMLButtonElement} btn
 * @param {boolean}           loading
 */
function setLoading(btn, loading) {
  btn.disabled = loading;
  btn.textContent = loading ? 'Starting…' : 'Start App';
}

/**
 * formatUptime — converts an ISO start_time string into a human-readable
 * duration such as "2m 14s". Computed fresh on each render call.
 * @param {string} isoString  e.g. "2026-03-31T10:00:00Z"
 * @returns {string}
 */
function formatUptime(isoString) {
  const elapsedMs = Date.now() - new Date(isoString).getTime();
  if (elapsedMs < 0) return '0s';

  const totalSec = Math.floor(elapsedMs / 1000);
  const hours    = Math.floor(totalSec / 3600);
  const minutes  = Math.floor((totalSec % 3600) / 60);
  const seconds  = totalSec % 60;

  if (hours > 0)   return `${hours}h ${minutes}m`;
  if (minutes > 0) return `${minutes}m ${seconds}s`;
  return `${seconds}s`;
}

/* ── 4. Render ───────────────────────────────────────────────────────────── */

/**
 * renderApps — rebuilds the #app-list section from an array of App objects.
 * Uses a <table> for structured data; falls back to a text message when empty.
 * @param {Array} apps  Array of {name, pid, port, start_time}
 */
function renderApps(apps) {
  const container = document.getElementById('app-list');

  if (!apps || apps.length === 0) {
    container.innerHTML = '<p class="empty-state">No apps running yet.</p>';
    return;
  }

  // Build table rows for each app — one row per app
  const rows = apps.map(app => {
    const uptime   = formatUptime(app.start_time);
    const localUrl = `http://localhost:${app.port}`;

    return `
      <tr>
        <td>${escapeHtml(app.name)}</td>
        <td><span class="port-badge">${app.port}</span></td>
        <td>
          <span class="status">
            <span class="status__dot"></span>
            running
          </span>
        </td>
        <td>${uptime}</td>
        <td>
          <div class="actions">
            <button
              class="btn btn--danger"
              data-action="stop"
              data-name="${escapeHtml(app.name)}"
            >Stop</button>
            <button
              class="btn btn--ghost"
              data-action="copy"
              data-url="${escapeHtml(localUrl)}"
            >Copy URL</button>
          </div>
        </td>
      </tr>
    `;
  }).join('');

  container.innerHTML = `
    <table class="app-table">
      <thead>
        <tr>
          <th>Name</th>
          <th>Port</th>
          <th>Status</th>
          <th>Uptime</th>
          <th>Actions</th>
        </tr>
      </thead>
      <tbody>${rows}</tbody>
    </table>
  `;
}

/**
 * escapeHtml — prevents XSS when interpolating user-supplied strings into HTML.
 * @param {string} str
 * @returns {string}
 */
function escapeHtml(str) {
  const div = document.createElement('div');
  div.appendChild(document.createTextNode(String(str)));
  return div.innerHTML;
}

/* ── 5. Data loading ─────────────────────────────────────────────────────── */

/**
 * loadAndRender — fetches the current app list and updates the UI.
 * Any network or server errors are shown as a toast instead of crashing.
 */
async function loadAndRender() {
  try {
    const apps = await fetchApps();
    renderApps(apps);
  } catch (err) {
    showToast(`Could not load apps: ${err.message}`, true);
    // Still clear the loading placeholder so the UI isn't stuck
    const container = document.getElementById('app-list');
    if (container.querySelector('.empty-state')?.textContent === 'Loading…') {
      container.innerHTML = '<p class="empty-state">Could not reach backend.</p>';
    }
  }
}

/* ── 6. Event wiring ─────────────────────────────────────────────────────── */

document.addEventListener('DOMContentLoaded', () => {

  // ── Refresh button ──────────────────────────────────────────────────────
  document.getElementById('btn-refresh').addEventListener('click', () => {
    loadAndRender();
  });

  // ── Start form submit ───────────────────────────────────────────────────
  const startForm = document.getElementById('start-form');
  const btnStart  = document.getElementById('btn-start');
  const inputName = document.getElementById('input-name');
  const inputCmd  = document.getElementById('input-cmd');

  startForm.addEventListener('submit', async (e) => {
    e.preventDefault(); // don't reload the page

    const name    = inputName.value.trim();
    const command = inputCmd.value.trim();

    if (!name || !command) {
      showToast('App name and command are required.', true);
      return;
    }

    setLoading(btnStart, true);
    try {
      await startApp(name, command);
      showToast(`"${name}" started successfully.`);
      // Clear form inputs after a successful start
      startForm.reset();
      // Refresh the app list so the new entry appears
      await loadAndRender();
    } catch (err) {
      showToast(err.message, true);
    } finally {
      setLoading(btnStart, false);
    }
  });

  // ── Table action buttons (event delegation) ─────────────────────────────
  // Using delegation means we don't need to re-attach listeners after each render.
  document.getElementById('app-list').addEventListener('click', async (e) => {
    const btn = e.target.closest('button[data-action]');
    if (!btn) return;

    const action = btn.dataset.action;

    if (action === 'stop') {
      const name = btn.dataset.name;
      btn.disabled = true;
      btn.textContent = 'Stopping…';
      try {
        await stopApp(name);
        showToast(`"${name}" stopped.`);
        await loadAndRender();
      } catch (err) {
        showToast(err.message, true);
        // Re-enable the button on failure so the user can retry
        btn.disabled = false;
        btn.textContent = 'Stop';
      }
    }

    if (action === 'copy') {
      const url = btn.dataset.url;
      try {
        await navigator.clipboard.writeText(url);
        showToast(`Copied: ${url}`);
      } catch {
        // Clipboard API may be blocked in some file:// contexts
        showToast(`URL: ${url} (clipboard unavailable)`, true);
      }
    }
  });

  // ── Initial load ────────────────────────────────────────────────────────
  loadAndRender();
});
