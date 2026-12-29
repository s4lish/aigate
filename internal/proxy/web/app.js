(() => {
  'use strict';

  const ICONS = {
    dashboard: '<rect x="3" y="3" width="7" height="7" rx="1.6"/><rect x="14" y="3" width="7" height="7" rx="1.6"/><rect x="3" y="14" width="7" height="7" rx="1.6"/><rect x="14" y="14" width="7" height="7" rx="1.6"/>',
    providers: '<rect x="3" y="4" width="18" height="7" rx="2"/><rect x="3" y="13" width="18" height="7" rx="2"/><path d="M7 7.5h.01M7 16.5h.01M11 7.5h6M11 16.5h6"/>',
    models: '<path d="M12 3l8 4.5v9L12 21l-8-4.5v-9L12 3z"/><path d="M12 12l8-4.5M12 12v9M12 12L4 7.5"/>',
    code: '<path d="M8 9l-4 3 4 3M16 9l4 3-4 3M13.5 6l-3 12"/>',
    settings: '<path d="M4 7h10M18 7h2M4 17h2M10 17h10"/><circle cx="16" cy="7" r="2"/><circle cx="8" cy="17" r="2"/>',
    copy: '<rect x="9" y="9" width="11" height="11" rx="2"/><path d="M5 15H4a1 1 0 01-1-1V4a1 1 0 011-1h10a1 1 0 011 1v1"/>',
    check: '<path d="M5 12.5l4.5 4.5L19 7.5"/>',
    eye: '<path d="M2.5 12S6 5.5 12 5.5 21.5 12 21.5 12 18 18.5 12 18.5 2.5 12 2.5 12z"/><circle cx="12" cy="12" r="3"/>',
    eyeOff: '<path d="M3 3l18 18M10.6 5.7A9.8 9.8 0 0112 5.5c6 0 9.5 6.5 9.5 6.5a16.6 16.6 0 01-3.2 4M6.2 6.8A16.7 16.7 0 002.5 12s3.5 6.5 9.5 6.5c1.4 0 2.7-.3 3.9-.8"/><path d="M9.9 9.9a3 3 0 004.2 4.2"/>',
    plus: '<path d="M12 5v14M5 12h14"/>',
    refresh: '<path d="M20 11a8 8 0 10-2.3 6.3M20 5v6h-6"/>',
    trash: '<path d="M4 7h16M10 11v6M14 11v6M6 7l1 12a2 2 0 002 2h6a2 2 0 002-2l1-12M9 7V4a1 1 0 011-1h4a1 1 0 011 1v3"/>',
    edit: '<path d="M4 20h4L19 9l-4-4L4 16v4zM13.5 6.5l4 4"/>',
    link: '<path d="M10 13a5 5 0 007.5.5l2-2a5 5 0 00-7-7l-1.2 1.2M14 11a5 5 0 00-7.5-.5l-2 2a5 5 0 007 7l1.2-1.2"/>',
    key: '<circle cx="8" cy="15" r="4"/><path d="M11 12l8-8 3 3-2 2 2 2-3 3-2-2-3 3"/>',
    shield: '<path d="M12 3l8 3v6c0 5-3.5 8-8 9-4.5-1-8-4-8-9V6l8-3z"/><path d="M9 12l2 2 4-4"/>',
    zap: '<path d="M13 2L4 14h6l-1 8 9-12h-6l1-8z"/>',
    activity: '<path d="M3 12h4l2.5-7 5 14L17 12h4"/>',
    clock: '<circle cx="12" cy="12" r="9"/><path d="M12 7v5l3 2"/>',
    tokens: '<ellipse cx="12" cy="5.5" rx="7.5" ry="3"/><path d="M4.5 5.5v6c0 1.7 3.4 3 7.5 3s7.5-1.3 7.5-3v-6M4.5 11.5v6c0 1.7 3.4 3 7.5 3s7.5-1.3 7.5-3v-6"/>',
    search: '<circle cx="11" cy="11" r="7"/><path d="M20 20l-3.5-3.5"/>',
    close: '<path d="M6 6l12 12M18 6L6 18"/>',
    alert: '<path d="M12 3l9.5 17h-19L12 3z"/><path d="M12 9v5M12 17h.01"/>',
    info: '<circle cx="12" cy="12" r="9"/><path d="M12 11v5M12 8h.01"/>',
    terminal: '<path d="M5 7l5 5-5 5M12 17h7"/>',
    sparkles: '<path d="M12 3l1.8 5.2L19 10l-5.2 1.8L12 17l-1.8-5.2L5 10l5.2-1.8L12 3zM19 15l.8 2.2L22 18l-2.2.8L19 21l-.8-2.2L16 18l2.2-.8L19 15z"/>',
    logout: '<path d="M10 4H5a2 2 0 00-2 2v12a2 2 0 002 2h5M15 8l4 4-4 4M19 12H9"/>',
    lock: '<rect x="5" y="11" width="14" height="10" rx="2"/><path d="M8 11V8a4 4 0 018 0v3"/>',
    moon: '<path d="M20 15.5A8.5 8.5 0 018.5 4 8.5 8.5 0 1020 15.5z"/>',
    sun: '<circle cx="12" cy="12" r="4"/><path d="M12 2v2M12 20v2M4.9 4.9l1.4 1.4M17.7 17.7l1.4 1.4M2 12h2M20 12h2M4.9 19.1l1.4-1.4M17.7 6.3l1.4-1.4"/>',
    chevronLeft: '<path d="M15 6l-6 6 6 6"/>',
    globe: '<circle cx="12" cy="12" r="9"/><path d="M3 12h18M12 3a14 14 0 010 18M12 3a14 14 0 000 18"/>',
    plug: '<path d="M9 3v5M15 3v5M6 8h12v3a6 6 0 01-12 0V8zM12 17v4"/>',
  };

  const PAGES = {
    dashboard: { title: 'داشبورد', subtitle: 'نمای کلی ترافیک، مصرف و سلامت پرووایدرها' },
    providers: { title: 'پرووایدرها', subtitle: 'ثبت و مدیریت API Keyها، مدل‌ها و اتصال بالادستی' },
    models: { title: 'مدل‌ها', subtitle: 'همهٔ مدل‌های یکپارچه و نحوهٔ توزیع Round-Robin بین پرووایدرها' },
    clients: { title: 'اتصال کلاینت‌ها', subtitle: 'آمادهٔ اتصال Claude Desktop، Claude Code و SDKهای OpenAI' },
    settings: { title: 'تنظیمات', subtitle: 'کلیدهای دسترسی، سیاست تلاش مجدد و امنیت پنل' },
  };

  const CLIENT_TABS = [
    { id: 'claude-desktop', label: 'Claude Desktop', icon: 'sparkles' },
    { id: 'claude-code', label: 'Claude Code', icon: 'terminal' },
    { id: 'openai-sdk', label: 'OpenAI SDK', icon: 'code' },
    { id: 'anthropic-api', label: 'Anthropic API', icon: 'plug' },
  ];

  const THEME_KEY = 'aigate-theme';
  const state = {
    auth: { authenticated: false, requires_login: false, loopback: true, version: '1.0.0' },
    overview: null,
    keys: [],
    page: 'dashboard',
    lastRenderedPage: null,
    searchModels: '',
    modelsFilter: 'all',
    clientTab: 'claude-desktop',
    clientModel: '',
    revealMainKey: false,
    revealedKeys: new Set(),
    revealAdminToken: false,
    adminToken: undefined,
    modal: null,
    timer: null,
    codeSeq: 0,
    refreshing: false,
  };

  const $ = (sel, root = document) => root.querySelector(sel);
  const $$ = (sel, root = document) => Array.from(root.querySelectorAll(sel));

  function esc(v) {
    return String(v == null ? '' : v).replace(/[&<>"']/g, (c) => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' }[c]));
  }

  function icon(name, size = 18, cls = '') {
    return `<svg class="icon ${cls}" width="${size}" height="${size}" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">${ICONS[name] || ''}</svg>`;
  }

  const faNumber = new Intl.NumberFormat('fa-IR');
  const faCompactNumber = new Intl.NumberFormat('fa-IR', { notation: 'compact', maximumFractionDigits: 1 });
  const faMoney = new Intl.NumberFormat('fa-IR', { minimumFractionDigits: 2, maximumFractionDigits: 2 });
  const faTime = new Intl.DateTimeFormat('fa-IR', { hour: '2-digit', minute: '2-digit', second: '2-digit', hour12: false });
  const faDate = new Intl.DateTimeFormat('fa-IR', { year: 'numeric', month: 'short', day: 'numeric', hour: '2-digit', minute: '2-digit', hour12: false });
  const faHour = new Intl.DateTimeFormat('fa-IR', { hour: '2-digit', hour12: false });

  const faNum = (n) => faNumber.format(Number(n) || 0);
  const faCompact = (n) => faCompactNumber.format(Number(n) || 0);
  const fmtTokens = (n) => (Number(n) || 0) < 100000 ? faNum(n) : faCompact(n);
  const faPct = (part, total) => (total > 0 ? Math.round((part / total) * 100) : 0);

  function fmtDuration(ms) {
    if (ms == null || Number.isNaN(Number(ms))) return '—';
    const n = Number(ms);
    if (n < 1000) return `${faNum(Math.round(n))} ms`;
    return `${faNum((n / 1000).toFixed(n < 10000 ? 1 : 0))} s`;
  }

  function fmtTime(iso) {
    const d = new Date(iso);
    if (Number.isNaN(d.getTime())) return '—';
    return faTime.format(d);
  }

  function fmtDate(iso) {
    const d = new Date(iso);
    if (Number.isNaN(d.getTime())) return '—';
    return faDate.format(d);
  }

  function fmtHour(unixSeconds) {
    return faHour.format(new Date(Number(unixSeconds) * 1000));
  }

  function maskKey(k) {
    if (!k) return '—';
    if (k.length <= 10) return '•'.repeat(k.length);
    return `${k.slice(0, 4)}••••••••${k.slice(-4)}`;
  }

  function originUrl() {
    return window.location.origin;
  }

  function primaryKey() {
    return state.keys[0] ? state.keys[0].key : '';
  }

  function providers() {
    return (state.overview && state.overview.providers) || [];
  }

  function models() {
    return (state.overview && state.overview.models) || [];
  }

  function activeModels() {
    return models().filter((m) => m.enabled_providers > 0);
  }

  function totals() {
    return (state.overview && state.overview.totals) || {};
  }

  function providerColor(name) {
    const palette = ['#5eead4', '#60a5fa', '#a78bfa', '#fbbf24', '#fb7185', '#34d399', '#38bdf8', '#f472b6'];
    let sum = 0;
    for (const ch of String(name || '?')) sum += ch.codePointAt(0);
    return palette[sum % palette.length];
  }

  function avatar(name, size = 38) {
    const letter = (String(name || '?').trim().charAt(0) || '?').toUpperCase();
    return `<span class="avatar" style="--av:${providerColor(name)};width:${size}px;height:${size}px;font-size:${Math.round(size * 0.4)}px">${esc(letter)}</span>`;
  }

  function providerStatus(p) {
    if (!p.enabled) return { key: 'disabled', label: 'غیرفعال', pill: 'muted', dot: 'muted' };
    const h = p.health || {};
    switch (h.status) {
      case 'healthy':
        return { key: 'healthy', label: 'سالم', pill: 'success', dot: 'success' };
      case 'degraded':
        return { key: 'degraded', label: 'نیازمند بررسی', pill: 'warning', dot: 'warning' };
      case 'cooldown': {
        const until = h.cooldown_until ? new Date(h.cooldown_until).getTime() : 0;
        const rem = Math.max(0, Math.ceil((until - Date.now()) / 1000));
        return { key: 'cooldown', label: rem > 0 ? `استراحت ${faNum(rem)} ثانیه` : 'در حال بازیابی', pill: 'warning', dot: 'warning' };
      }
      default:
        return { key: 'idle', label: 'آماده', pill: 'info', dot: 'info' };
    }
  }

  function successRate(st) {
    if (!st || !st.requests) return null;
    return Math.round((st.successes / st.requests) * 100);
  }

  function avgLatency(st) {
    if (!st || !st.requests) return null;
    return Math.round(st.total_latency_ms / st.requests);
  }

  function typeLabel(type) {
    return type === 'anthropic' ? 'Anthropic' : 'OpenAI';
  }

  function pickModel() {
    const list = activeModels().map((m) => m.id);
    if (state.clientModel && list.includes(state.clientModel)) return state.clientModel;
    const chosen = list.find((id) => /sonnet/i.test(id)) || list.find((id) => /claude/i.test(id)) || list[0] || '';
    state.clientModel = chosen;
    return chosen;
  }

  function pickSmallModel() {
    const list = activeModels().map((m) => m.id);
    return list.find((id) => /haiku/i.test(id)) || list.find((id) => /flash|mini|small|lite/i.test(id)) || pickModel();
  }

  function billingSourceLabel(source) {
    switch (source) {
      case 'cantrust': return 'CanTrust';
      case 'openrouter': return 'OpenRouter';
      case 'openai-billing': return 'OpenAI Billing';
      default: return 'نامشخص';
    }
  }

  function fmtBillingAmount(b, v) {
    if (v == null || Number.isNaN(Number(v))) return '—';
    const n = Number(v);
    if (b && b.currency === 'USD') return `$${faMoney.format(n)}`;
    return `${faNum(Math.round(n * 100) / 100)} credits`;
  }

  function renderProviderBilling(p) {
    const b = p.billing;
    const refreshBtn = `<button class="copy-btn sm" type="button" data-action="refresh-provider-billing" data-id="${esc(p.id)}" title="به‌روزرسانی اعتبار و مصرف" aria-label="به‌روزرسانی اعتبار و مصرف">${icon('refresh', 14)}</button>`;
    if (!b) {
      return `<div class="billing-box">
        <div class="billing-head"><span class="billing-title">${icon('tokens', 14)} اعتبار و مصرف پرووایدر</span>${refreshBtn}</div>
        <div class="billing-empty"><span class="spinner"></span><span>در حال دریافت اطلاعات اعتبار از پرووایدر...</span></div>
      </div>`;
    }
    if (!b.ok) {
      const needs = !!b.needs_session;
      const msg = b.error || b.note || 'اطلاعات اعتبار در دسترس نیست.';
      return `<div class="billing-box ${needs ? 'needs-session' : ''}">
        <div class="billing-head"><span class="billing-title">${icon('tokens', 14)} اعتبار و مصرف پرووایدر</span>${refreshBtn}</div>
        <div class="billing-empty">${icon(needs ? 'key' : 'info', 15)}<span>${esc(msg)}</span></div>
        ${b.note && b.error ? `<div class="billing-note">${icon('info', 12)}<span>${esc(b.note)}</span></div>` : ''}
        ${needs ? `<button class="btn sm" type="button" data-action="open-provider-modal" data-mode="edit" data-id="${esc(p.id)}">${icon('edit', 13)} ثبت کوکی نشست وب</button>` : ''}
      </div>`;
    }
    const remaining = b.credits_remaining;
    const used = b.credits_used;
    const total = b.credits_total;
    const tokensKnown = b.usage_input_tokens != null || b.usage_output_tokens != null;
    const tokens = (Number(b.usage_input_tokens) || 0) + (Number(b.usage_output_tokens) || 0);
    const pctUsed = total != null && Number(total) > 0 && used != null ? Math.max(0, Math.min(100, Math.round((Number(used) / Number(total)) * 100))) : null;
    return `<div class="billing-box">
      <div class="billing-head">
        <span class="billing-title">${icon('tokens', 14)} اعتبار و مصرف پرووایدر <span class="pill muted">${esc(billingSourceLabel(b.source))}</span></span>
        ${refreshBtn}
      </div>
      <div class="billing-grid">
        <div class="billing-cell"><div class="billing-label">اعتبار باقی‌مانده</div><div class="billing-value accent">${fmtBillingAmount(b, remaining)}</div></div>
        <div class="billing-cell"><div class="billing-label">مصرف‌شده</div><div class="billing-value">${fmtBillingAmount(b, used)}</div></div>
        <div class="billing-cell"><div class="billing-label">مصرف توکن (بالادستی)</div><div class="billing-value">${tokensKnown ? fmtTokens(tokens) : '—'}</div></div>
      </div>
      ${pctUsed != null ? `<div class="billing-bar" title="${faNum(pctUsed)}٪ از اعتبار مصرف شده"><span style="width:${pctUsed}%"></span></div>` : ''}
      <div class="billing-foot">
        <span>${b.usage_requests != null ? `${faNum(b.usage_requests)} درخواست در تاریخچهٔ پرووایدر` : 'مصرف محلی AIGate در پایین کارت'}</span>
        <span>${b.updated_at ? `به‌روزرسانی ${esc(fmtTime(b.updated_at))}` : ''}</span>
      </div>
      ${b.note ? `<div class="billing-note">${icon('info', 12)}<span>${esc(b.note)}</span></div>` : ''}
      ${b.error ? `<div class="billing-note err">${icon('alert', 12)}<span>${esc(b.error)}</span></div>` : ''}
    </div>`;
  }

  function emptyState(iconName, title, text, actionHtml = '', small = false) {
    return `<div class="empty ${small ? 'sm' : ''}"><div class="empty-icon">${icon(iconName, small ? 24 : 28)}</div><h3>${esc(title)}</h3><p>${esc(text)}</p>${actionHtml}</div>`;
  }

  // ---------- theme ----------
  function initTheme() {
    let saved = 'dark';
    try {
      saved = localStorage.getItem(THEME_KEY) || 'dark';
    } catch (_) { /* ignore */ }
    document.documentElement.dataset.theme = saved === 'light' ? 'light' : 'dark';
    updateThemeIcon();
  }

  function toggleTheme() {
    const next = document.documentElement.dataset.theme === 'light' ? 'dark' : 'light';
    document.documentElement.dataset.theme = next;
    try { localStorage.setItem(THEME_KEY, next); } catch (_) { /* ignore */ }
    updateThemeIcon();
  }

  function updateThemeIcon() {
    const btn = $('#theme-btn');
    if (!btn) return;
    const isDark = document.documentElement.dataset.theme !== 'light';
    btn.innerHTML = icon(isDark ? 'sun' : 'moon', 17);
    btn.title = isDark ? 'تغییر به تم روشن' : 'تغییر به تم تاریک';
  }

  // ---------- toast & copy ----------
  function toast(message, type = 'info', duration = 3200) {
    const root = $('#toast-root');
    if (!root) return;
    const el = document.createElement('div');
    el.className = `toast ${type}`;
    const ic = type === 'success' ? 'check' : type === 'error' ? 'alert' : 'info';
    el.innerHTML = `${icon(ic, 16)}<span>${esc(message)}</span>`;
    root.appendChild(el);
    window.setTimeout(() => {
      el.classList.add('out');
      window.setTimeout(() => el.remove(), 220);
    }, duration);
  }

  async function copyText(text, btn) {
    if (!text) {
      toast('مقداری برای کپی وجود ندارد', 'error', 2200);
      return;
    }
    try {
      if (navigator.clipboard && window.isSecureContext) {
        await navigator.clipboard.writeText(text);
      } else {
        const ta = document.createElement('textarea');
        ta.value = text;
        ta.setAttribute('readonly', '');
        ta.style.position = 'fixed';
        ta.style.opacity = '0';
        document.body.appendChild(ta);
        ta.select();
        document.execCommand('copy');
        ta.remove();
      }
      if (btn) {
        const prev = btn.innerHTML;
        btn.classList.add('copied');
        btn.innerHTML = icon('check', 15);
        window.setTimeout(() => {
          btn.classList.remove('copied');
          btn.innerHTML = prev;
        }, 1300);
      }
      toast('کپی شد', 'success', 1700);
    } catch (_) {
      toast('کپی ناموفق بود؛ متن را دستی انتخاب و کپی کنید', 'error');
    }
  }

  // ---------- API ----------
  async function api(path, opts = {}) {
    const init = {
      method: opts.method || 'GET',
      headers: { Accept: 'application/json' },
      credentials: 'same-origin',
    };
    if (opts.body !== undefined) {
      init.headers['Content-Type'] = 'application/json';
      init.body = JSON.stringify(opts.body);
    }
    const res = await fetch(path, init);
    const text = await res.text();
    let data = null;
    try { data = text ? JSON.parse(text) : null; } catch (_) { data = { error: text }; }
    if (res.status === 401 && !path.startsWith('/api/auth/')) {
      showLogin();
    }
    if (!res.ok) {
      let msg = `HTTP ${res.status}`;
      if (data) {
        if (typeof data.error === 'string') msg = data.error;
        else if (data.error && typeof data.error.message === 'string') msg = data.error.message;
        else if (typeof data.message === 'string') msg = data.message;
      }
      const err = new Error(msg);
      err.status = res.status;
      err.data = data;
      throw err;
    }
    return data;
  }

  async function loadAll() {
    const [overview, keysRes] = await Promise.all([api('/api/overview'), api('/api/keys')]);
    state.overview = overview;
    state.keys = keysRes.keys || [];
    pickModel();
  }

  // ---------- modal helpers ----------
  function closeModal() {
    state.modal = null;
    const root = $('#modal-root');
    if (root) root.innerHTML = '';
    document.body.classList.remove('modal-open');
  }

  function openConfirm({ title, message, confirmLabel = 'تأیید', danger = true, action }) {
    state.modal = { type: 'confirm', action, loading: false };
    $('#modal-root').innerHTML = `<div class="modal-backdrop" data-action="modal-backdrop">
      <div class="modal sm" role="dialog" aria-modal="true" aria-labelledby="confirm-title">
        <div class="modal-head">
          <div><h3 id="confirm-title">${esc(title)}</h3><p>${message}</p></div>
          <button class="icon-btn sm" type="button" data-action="close-modal" aria-label="بستن">${icon('close', 16)}</button>
        </div>
        <div class="modal-foot">
          <button class="btn ghost" type="button" data-action="close-modal">انصراف</button>
          <button class="btn ${danger ? 'danger' : 'primary'}" type="button" id="confirm-btn" data-action="confirm-modal">${esc(confirmLabel)}</button>
        </div>
      </div>
    </div>`;
    document.body.classList.add('modal-open');
  }

  function renderProviderModal() {
    const m = state.modal;
    const p = m.provider;
    const isEdit = m.mode === 'edit';
    const type = (p && p.type) || 'openai';
    const modelsText = p ? p.models.map((x) => (x.aliased ? `${x.name} => ${x.upstream}` : x.name)).join('\n') : '';
    $('#modal-root').innerHTML = `<div class="modal-backdrop" data-action="modal-backdrop">
      <div class="modal" role="dialog" aria-modal="true" aria-labelledby="provider-modal-title">
        <div class="modal-head">
          <div>
            <h3 id="provider-modal-title">${isEdit ? 'ویرایش پرووایدر' : 'افزودن پرووایدر'}</h3>
            <p>${isEdit ? 'مشخصات اتصال، کلید و مدل‌های این پرووایدر را به‌روزرسانی کنید.' : 'API Key پرووایدر را ثبت کنید تا مدل‌هایش در یک آدرس واحد و به‌صورت Round-Robin در دسترس قرار بگیرند.'}</p>
          </div>
          <button class="icon-btn sm" type="button" data-action="close-modal" aria-label="بستن">${icon('close', 16)}</button>
        </div>
        <form id="provider-form" autocomplete="off" novalidate>
          <div class="modal-body">
            <div class="form-grid">
              <div class="field">
                <label class="field-label" for="provider-name">نام پرووایدر</label>
                <input class="input" id="provider-name" name="name" type="text" placeholder="مثلاً CanTrust AI" value="${esc(p ? p.name : '')}" maxlength="80" required>
              </div>
              <div class="field">
                <span class="field-label">نوع پروتکل</span>
                <div class="segmented">
                  <label class="seg-option">
                    <input type="radio" name="type" value="openai" ${type === 'openai' ? 'checked' : ''}>
                    <span class="seg-card"><span class="seg-title">${icon('zap', 13)} OpenAI</span><span class="seg-desc">سازگار با OpenAI؛ OpenRouter، CanTrust، DeepSeek و مشابه آن</span></span>
                  </label>
                  <label class="seg-option">
                    <input type="radio" name="type" value="anthropic" ${type === 'anthropic' ? 'checked' : ''}>
                    <span class="seg-card"><span class="seg-title">${icon('sparkles', 13)} Anthropic</span><span class="seg-desc">API بومی Anthropic یا گیت‌وی سازگار با Claude</span></span>
                  </label>
                </div>
              </div>
              <div class="field span-2">
                <label class="field-label" for="provider-base">Base URL</label>
                <input class="input" id="provider-base" name="base_url" type="url" dir="ltr" placeholder="https://api.cantrustai.xyz/v1" value="${esc(p ? p.base_url : '')}" required>
                <p class="field-hint">آدرس پایهٔ API؛ برای سرویس‌های OpenAI-compatible معمولاً با <span class="mono">/v1</span> تمام می‌شود. اگر فقط دامنه بدهید، <span class="mono">/v1</span> خودکار اضافه می‌شود.</p>
              </div>
              <div class="field span-2">
                <label class="field-label" for="provider-key"><span>API Key</span>${isEdit ? `<span class="faint-text" style="font-weight:400">کلید فعلی: ${esc(p.has_api_key ? p.api_key_masked : 'ندارد')}</span>` : ''}</label>
                <div class="input-wrap">
                  <input class="input" id="provider-key" name="api_key" type="password" dir="ltr" placeholder="${isEdit ? 'برای حفظ کلید فعلی خالی بگذارید' : 'کلید API پرووایدر'}" autocomplete="new-password">
                  <button class="copy-btn input-action" type="button" data-action="toggle-input-password" data-target="provider-key" aria-label="نمایش یا پنهان‌کردن کلید">${icon('eye', 16)}</button>
                </div>
                <p class="field-hint">کلید فقط روی همین دستگاه در <span class="mono">data/config.json</span> ذخیره می‌شود و در پاسخ‌های API نمایش داده نمی‌شود. برای پرووایدرهای محلی می‌توانید خالی بگذارید.</p>
              </div>
              <div class="field span-2">
                <label class="field-label" for="provider-cookie"><span>کوکی نشست وب <span class="faint-text" style="font-weight:400">(اختیاری — برای نمایش Credits و Usage)</span></span>${isEdit && p.has_session_cookie ? '<span class="pill success"><span class="dot"></span>کوکی ثبت شده</span>' : ''}</label>
                <div class="input-wrap">
                  <input class="input" id="provider-cookie" name="session_cookie" type="password" dir="ltr" placeholder="${isEdit && p.has_session_cookie ? 'برای حفظ کوکی فعلی خالی بگذارید' : 'مثلاً session=... یا کل هدر Cookie'}" autocomplete="off">
                  <button class="copy-btn input-action" type="button" data-action="toggle-input-password" data-target="provider-cookie" aria-label="نمایش یا پنهان‌کردن کوکی">${icon('eye', 16)}</button>
                </div>
                <p class="field-hint">برای CanTrust: در مرورگر وارد <span class="mono">cantrustai.xyz</span> شوید، DevTools → Network → یکی از درخواست‌های <span class="mono">api.cantrustai.xyz</span> را باز کنید و مقدار هدر <span class="mono">Cookie</span> را کپی و اینجا بگذارید. این مقدار فقط محلی ذخیره می‌شود، در پاسخ‌های API نمایش داده نمی‌شود و برای خواندن اعتبار و تاریخچهٔ مصرف استفاده می‌شود.</p>
                ${isEdit && p.has_session_cookie ? '<label class="form-check"><input type="checkbox" id="provider-clear-cookie"> حذف کوکی نشست ذخیره‌شده</label>' : ''}
              </div>
              <div class="field span-2">
                <label class="field-label" for="provider-models"><span>مدل‌ها</span><span class="count-badge" id="provider-models-count">${faNum(p ? p.models_count : 0)} مدل</span></label>
                <textarea class="textarea" id="provider-models" name="models" dir="ltr" rows="6" spellcheck="false" placeholder="anthropic/claude-haiku-5.5&#10;anthropic/claude-sonnet-5.5">${esc(modelsText)}</textarea>
                <p class="field-hint">هر خط یک مدل است. برای اتصال یک نام دلخواه به شناسهٔ بالادستی از <span class="mono">alias =&gt; upstream-model-id</span> استفاده کنید؛ مثلاً <span class="mono">claude-sonnet =&gt; anthropic/claude-sonnet-5.5</span>. اگر خالی بماند، مدل‌ها خودکار کشف می‌شوند.</p>
                <div class="probe-row">
                  <button class="btn sm" type="button" id="probe-btn" data-action="probe-provider">${icon('refresh', 14)} کشف مدل‌ها از پرووایدر</button>
                  <span class="probe-status" id="probe-status"></span>
                </div>
              </div>
              <label class="form-check span-2"><input type="checkbox" id="provider-enabled" ${!p || p.enabled ? 'checked' : ''}> پرووایدر فعال باشد و در Round-Robin شرکت کند</label>
              <div class="form-error hidden span-2" id="provider-error"></div>
            </div>
          </div>
          <div class="modal-foot">
            <button class="btn ghost" type="button" data-action="close-modal">انصراف</button>
            <span class="spacer"></span>
            <button class="btn primary" type="submit" id="provider-submit">${icon('check', 15)} ${isEdit ? 'ذخیره تغییرات' : 'افزودن پرووایدر'}</button>
          </div>
        </form>
      </div>
    </div>`;
    document.body.classList.add('modal-open');
    window.setTimeout(() => { const el = $('#provider-name'); if (el) el.focus(); }, 40);
  }

  function openProviderModal(mode, id) {
    let provider = null;
    if (mode === 'edit') {
      provider = providers().find((p) => p.id === id) || null;
      if (!provider) {
        toast('پرووایدر پیدا نشد', 'error');
        return;
      }
    }
    state.modal = { type: 'provider', mode, id: id || null, provider, probing: false };
    renderProviderModal();
  }

  function updateProviderModelsCount() {
    const ta = $('#provider-models');
    const badge = $('#provider-models-count');
    if (!ta || !badge) return;
    const lines = ta.value.split('\n').map((s) => s.trim()).filter(Boolean);
    badge.textContent = `${faNum(lines.length)} مدل`;
  }

  function showProviderFormError(msg) {
    const box = $('#provider-error');
    if (!box) return;
    box.textContent = msg;
    box.classList.remove('hidden');
    box.scrollIntoView({ block: 'nearest', behavior: 'smooth' });
  }

  function setProbeStatus(kind, html) {
    const el = $('#probe-status');
    if (!el) return;
    el.className = `probe-status${kind ? ' ' + kind : ''}`;
    el.innerHTML = html;
  }

  async function probeProvider() {
    const m = state.modal;
    if (!m || m.type !== 'provider' || m.probing) return;
    const base = ($('#provider-base') || {}).value ? $('#provider-base').value.trim() : '';
    const apiKey = ($('#provider-key') || {}).value ? $('#provider-key').value.trim() : '';
    const typeEl = document.querySelector('input[name="type"]:checked');
    const type = typeEl ? typeEl.value : 'openai';
    if (!base) {
      setProbeStatus('err', 'ابتدا Base URL را وارد کنید.');
      const el = $('#provider-base');
      if (el) el.focus();
      return;
    }
    m.probing = true;
    const btn = $('#probe-btn');
    const old = btn ? btn.innerHTML : '';
    if (btn) {
      btn.disabled = true;
      btn.innerHTML = '<span class="spinner"></span> در حال بررسی اتصال...';
    }
    setProbeStatus('', 'در حال اتصال به پرووایدر و خواندن فهرست مدل‌ها...');
    try {
      const res = await api('/api/providers/probe', {
        method: 'POST',
        body: { id: m.mode === 'edit' ? m.id : undefined, type, base_url: base, api_key: apiKey },
      });
      if (!res.ok) {
        setProbeStatus('err', esc(`کشف مدل‌ها ناموفق بود: ${res.error || 'خطای نامشخص'}`));
        return;
      }
      const ta = $('#provider-models');
      const lines = ta.value.split('\n').map((s) => s.trim()).filter(Boolean);
      const names = new Set();
      const upstreams = new Set();
      for (const line of lines) {
        const parts = line.split('=>');
        names.add(parts[0].trim());
        if (parts[1]) upstreams.add(parts[1].trim());
      }
      let added = 0;
      for (const id of res.models || []) {
        if (!names.has(id) && !upstreams.has(id)) {
          lines.push(id);
          names.add(id);
          added += 1;
        }
      }
      ta.value = lines.join('\n');
      updateProviderModelsCount();
      const addedText = added > 0 ? `${faNum(added)} مدل جدید اضافه شد` : 'همهٔ مدل‌ها از قبل در فهرست بودند';
      setProbeStatus('ok', `${icon('check', 13)} ${faNum(res.count)} مدل دریافت شد؛ ${addedText} • ${esc(fmtDuration(res.latency_ms))}`);
    } catch (err) {
      setProbeStatus('err', esc(`کشف مدل‌ها ناموفق بود: ${err.message}`));
    } finally {
      m.probing = false;
      if (btn) {
        btn.disabled = false;
        btn.innerHTML = old || `${icon('refresh', 14)} کشف مدل‌ها از پرووایدر`;
      }
    }
  }

  async function submitProviderForm() {
    const m = state.modal;
    if (!m || m.type !== 'provider') return;
    const name = ($('#provider-name') || {}).value ? $('#provider-name').value.trim() : '';
    const base = ($('#provider-base') || {}).value ? $('#provider-base').value.trim() : '';
    const apiKey = ($('#provider-key') || {}).value ? $('#provider-key').value.trim() : '';
    const sessionCookie = ($('#provider-cookie') || {}).value ? $('#provider-cookie').value.trim() : '';
    const clearSessionCookie = $('#provider-clear-cookie') ? $('#provider-clear-cookie').checked : false;
    const modelsRaw = ($('#provider-models') || {}).value || '';
    const enabled = $('#provider-enabled') ? $('#provider-enabled').checked : true;
    const typeEl = document.querySelector('input[name="type"]:checked');
    const type = typeEl ? typeEl.value : 'openai';
    const errBox = $('#provider-error');
    if (errBox) errBox.classList.add('hidden');
    if (!name) { showProviderFormError('نام پرووایدر را وارد کنید.'); return; }
    if (!base) { showProviderFormError('آدرس Base URL را وارد کنید.'); return; }
    const lines = modelsRaw.split('\n').map((s) => s.trim()).filter(Boolean);
    const payload = { name, type, base_url: base, api_key: apiKey, session_cookie: sessionCookie, clear_session_cookie: clearSessionCookie, models: lines, enabled };
    const btn = $('#provider-submit');
    const old = btn ? btn.innerHTML : '';
    if (btn) {
      btn.disabled = true;
      btn.innerHTML = '<span class="spinner"></span> در حال ذخیره...';
    }
    try {
      let res;
      if (m.mode === 'edit') {
        res = await api(`/api/providers/${encodeURIComponent(m.id)}`, { method: 'PUT', body: payload });
      } else {
        res = await api('/api/providers', { method: 'POST', body: payload });
      }
      const wasEdit = m.mode === 'edit';
      const pid = res && res.provider ? res.provider.id : null;
      closeModal();
      toast(wasEdit ? 'پرووایدر ویرایش شد' : 'پرووایدر با موفقیت اضافه شد', 'success');
      await refreshAfterMutation();
      if (pid) refreshBillingInBackground(pid);
    } catch (err) {
      if (btn) {
        btn.disabled = false;
        btn.innerHTML = old;
      }
      showProviderFormError(err.message);
    }
  }

  async function refreshAfterMutation() {
    try {
      await loadAll();
      render();
    } catch (err) {
      toast(err.message, 'error');
    }
  }

  async function refreshBillingInBackground(id) {
    try {
      await api(`/api/providers/${encodeURIComponent(id)}/billing/refresh`, { method: 'POST' });
    } catch (_) { /* billing errors are displayed inside the provider card */ }
    if (!state.modal) await refreshAfterMutation();
  }

  async function refreshProviderBilling(id, btn) {
    if (btn) {
      btn.disabled = true;
      btn.innerHTML = '<span class="spinner"></span>';
    }
    try {
      await api(`/api/providers/${encodeURIComponent(id)}/billing/refresh`, { method: 'POST' });
      toast('اعتبار و مصرف به‌روزرسانی شد', 'success', 2200);
      await refreshAfterMutation();
    } catch (err) {
      toast(err.message, 'error', 4200);
      if (btn) {
        btn.disabled = false;
        btn.innerHTML = icon('refresh', 14);
      }
    }
  }

  function renderKeyModal() {
    const m = state.modal;
    if (!m || m.type !== 'key') return;
    const created = m.created;
    const origin = originUrl();
    const openaiBase = `${origin}/v1`;
    let body;
    if (!created) {
      body = `<form id="key-modal-form" autocomplete="off">
        <div class="modal-body">
          <div class="field">
            <label class="field-label" for="new-key-name">نام کلید <span class="faint-text" style="font-weight:400">(اختیاری)</span></label>
            <input class="input" id="new-key-name" type="text" placeholder="مثلاً OpenCode، Claude Desktop، لپ‌تاپ دوم" maxlength="60">
            <p class="field-hint">این نام فقط برای تشخیص راحت‌تر کلید در پنل است. کلید ساخته‌شده برای همهٔ کلاینت‌های سازگار با OpenAI و Anthropic قابل استفاده است.</p>
          </div>
          <div class="form-error hidden" id="key-modal-error"></div>
        </div>
        <div class="modal-foot">
          <button class="btn ghost" type="button" data-action="close-modal">انصراف</button>
          <span class="spacer"></span>
          <button class="btn primary" type="submit" id="key-modal-submit">${icon('key', 15)} ساخت کلید دسترسی</button>
        </div>
      </form>`;
    } else {
      body = `<div class="modal-body">
        <div class="note">${icon('check', 15)}<span>کلید دسترسی ساخته شد و از همین حالا فعال است. هر زمان خواستید می‌توانید از تنظیمات دوباره آن را ببینید یا کپی کنید.</span></div>
        <div class="field"><span class="field-label">نام کلید</span><div class="value-box" style="margin-top:0"><code>${esc(created.name)}</code></div></div>
        <div class="field"><span class="field-label">کلید دسترسی (API Key)</span><div class="value-box" style="margin-top:0"><code>${esc(created.key)}</code><button class="copy-btn sm" type="button" data-action="copy-text" data-copy="${esc(created.key)}" title="کپی کلید">${icon('copy', 15)}</button></div></div>
        <div class="field"><span class="field-label">آدرس OpenAI (برای OpenCode و SDKها)</span><div class="value-box" style="margin-top:0"><code>${esc(openaiBase)}</code><button class="copy-btn sm" type="button" data-action="copy-text" data-copy="${esc(openaiBase)}" title="کپی">${icon('copy', 15)}</button></div></div>
        <div class="field"><span class="field-label">آدرس Anthropic (برای Claude Desktop / Claude Code)</span><div class="value-box" style="margin-top:0"><code>${esc(origin)}</code><button class="copy-btn sm" type="button" data-action="copy-text" data-copy="${esc(origin)}" title="کپی">${icon('copy', 15)}</button></div></div>
        <div class="note warn">${icon('info', 15)}<span>AIGate فقط دروازهٔ API است و رابط چت ندارد. در OpenCode یک Provider سازگار با OpenAI با آدرس و کلید بالا بسازید؛ برای Claude Desktop یا Claude Code هم آدرس Anthropic و همین کلید را وارد کنید.</span></div>
      </div>
      <div class="modal-foot">
        <button class="btn ghost" type="button" data-action="open-client-tab" data-tab="claude-code">${icon('terminal', 14)} راهنمای Claude Code</button>
        <span class="spacer"></span>
        <button class="btn primary" type="button" data-action="close-modal">${icon('check', 15)} بستن</button>
      </div>`;
    }
    $('#modal-root').innerHTML = `<div class="modal-backdrop" data-action="modal-backdrop">
      <div class="modal" role="dialog" aria-modal="true" aria-labelledby="key-modal-title">
        <div class="modal-head">
          <div><h3 id="key-modal-title">${created ? 'کلید دسترسی جدید' : 'ساخت کلید دسترسی جدید'}</h3><p>${created ? 'این کلید برای OpenCode، Claude Desktop/Code و هر کلاینت سازگار قابل استفاده است.' : 'یک کلید داخلی برای اتصال OpenCode، Claude Desktop/Code یا هر کلاینت سازگار با OpenAI/Anthropic بسازید.'}</p></div>
          <button class="icon-btn sm" type="button" data-action="close-modal" aria-label="بستن">${icon('close', 16)}</button>
        </div>
        ${body}
      </div>
    </div>`;
    document.body.classList.add('modal-open');
    if (!created) window.setTimeout(() => { const el = $('#new-key-name'); if (el) el.focus(); }, 40);
  }

  function openKeyModal() {
    state.modal = { type: 'key', created: null, submitting: false };
    renderKeyModal();
  }

  async function submitKeyModal() {
    const m = state.modal;
    if (!m || m.type !== 'key' || m.submitting) return;
    const name = ($('#new-key-name') || {}).value ? $('#new-key-name').value.trim() : '';
    const errBox = $('#key-modal-error');
    const btn = $('#key-modal-submit');
    const old = btn ? btn.innerHTML : '';
    if (errBox) errBox.classList.add('hidden');
    m.submitting = true;
    if (btn) {
      btn.disabled = true;
      btn.innerHTML = '<span class="spinner"></span> در حال ساخت کلید...';
    }
    try {
      const res = await api('/api/keys', { method: 'POST', body: { name } });
      m.submitting = false;
      m.created = res.key;
      state.revealedKeys.add(res.key.id);
      await loadAll();
      render();
      renderKeyModal();
      toast('کلید دسترسی جدید ساخته شد', 'success', 2500);
    } catch (err) {
      m.submitting = false;
      if (btn) {
        btn.disabled = false;
        btn.innerHTML = old;
      }
      if (errBox) {
        errBox.textContent = err.message;
        errBox.classList.remove('hidden');
      }
    }
  }

  function goToClientTab(tab) {
    state.clientTab = tab || 'claude-desktop';
    closeModal();
    if (state.page === 'clients') {
      render();
    } else {
      window.location.hash = '#/clients';
    }
  }

  // ---------- login ----------
  function showLogin() {
    stopPolling();
    closeModal();
    $('#shell').classList.add('hidden');
    $('#login-screen').classList.remove('hidden');
    const input = $('#login-token');
    if (input) window.setTimeout(() => input.focus(), 40);
  }

  function hideLogin() {
    $('#login-screen').classList.add('hidden');
    $('#shell').classList.remove('hidden');
  }

  async function handleLoginSubmit() {
    const input = $('#login-token');
    const err = $('#login-error');
    const btn = $('#login-submit');
    const token = input ? input.value.trim() : '';
    if (err) err.classList.add('hidden');
    if (!token) {
      if (err) { err.textContent = 'توکن مدیریت را وارد کنید.'; err.classList.remove('hidden'); }
      return;
    }
    if (btn) { btn.disabled = true; btn.innerHTML = '<span class="spinner"></span> در حال ورود...'; }
    try {
      await api('/api/auth/login', { method: 'POST', body: { token } });
      state.auth = { ...state.auth, authenticated: true, requires_login: false };
      hideLogin();
      await loadAll();
      routeFromHash();
      startPolling();
      toast('خوش آمدید', 'success', 1800);
    } catch (e) {
      if (err) { err.textContent = e.message; err.classList.remove('hidden'); }
    } finally {
      if (btn) { btn.disabled = false; btn.textContent = 'ورود به پنل'; }
    }
  }

  async function logout() {
    try { await api('/api/auth/logout', { method: 'POST' }); } catch (_) { /* ignore */ }
    state.auth = { ...state.auth, authenticated: false, requires_login: true };
    state.overview = null;
    showLogin();
  }

  // ---------- rendering: chrome ----------
  function renderChrome() {
    const meta = PAGES[state.page] || PAGES.dashboard;
    const title = $('#page-title');
    const sub = $('#page-subtitle');
    if (title) title.textContent = meta.title;
    if (sub) sub.textContent = meta.subtitle;
    $$('.nav-item').forEach((el) => el.classList.toggle('active', el.dataset.nav === state.page));
    const pc = $('#nav-providers-count');
    const mc = $('#nav-models-count');
    if (pc) pc.textContent = faNum(providers().length);
    if (mc) mc.textContent = faNum(models().length);
    const so = $('#side-origin');
    if (so) so.textContent = originUrl();
    const sv = $('#side-version');
    if (sv) sv.textContent = `v${(state.overview && state.overview.version) || state.auth.version || '1.0.0'}`;
    updateThemeIcon();
  }

  function render() {
    if (!state.overview) return;
    const view = $('#view');
    if (!view) return;
    renderChrome();
    const changed = state.lastRenderedPage !== state.page;
    view.className = `view${changed ? ' page-enter' : ''}`;
    state.lastRenderedPage = state.page;
    hideChartTip();
    view.innerHTML = renderPage();
    if (changed) window.scrollTo(0, 0);
  }

  function renderPage() {
    switch (state.page) {
      case 'providers': return renderProviders();
      case 'models': return renderModels();
      case 'clients': return renderClients();
      case 'settings': return renderSettings();
      default: return renderDashboard();
    }
  }

  function routeFromHash() {
    const raw = window.location.hash.replace(/^#\/?/, '').split('?')[0];
    const page = PAGES[raw] ? raw : 'dashboard';
    state.page = page;
    if (!window.location.hash) {
      try { history.replaceState(null, '', '#/dashboard'); } catch (_) { /* ignore */ }
    }
    render();
  }

  // ---------- rendering: dashboard ----------
  function renderDashboard() {
    const ov = state.overview;
    const t = totals();
    const provs = providers();
    const mdls = models();
    const key = primaryKey();
    const origin = originUrl();
    const openaiBase = `${origin}/v1`;
    const activeCount = ov.enabled_providers || 0;
    const enabledModels = mdls.filter((m) => m.enabled_providers > 0).length;
    const rate = faPct(t.successes || 0, t.requests || 0);
    const tokenTotal = (t.input_tokens || 0) + (t.output_tokens || 0);
    const masked = key ? (state.revealMainKey ? key : maskKey(key)) : '—';
    const keyLabel = key ? (state.revealMainKey ? 'پنهان‌کردن' : 'نمایش کلید') : 'کلیدی ثبت نشده';

    const hero = `<section class="hero">
      <div>
        <span class="hero-eyebrow">${icon('sparkles', 13)} یک آدرس، همه مدل‌ها</span>
        <h2>همهٔ مدل‌هایت، پشت <span class="grad-text">یک دروازه</span>.</h2>
        <p>کلاینت‌ها فقط یک Base URL می‌بینند؛ AIGate درخواست را به‌صورت چرخشی (Round-Robin) بین پرووایدرها و حساب‌هایی که آن مدل را دارند پخش می‌کند، خطاهای موقت را با پرووایدر بعدی جبران می‌کند و پاسخ را با همان پروتکل برمی‌گرداند.</p>
        <div class="hero-meta">
          <span class="meta-pill">${icon('providers', 14)} ${faNum(activeCount)} پرووایدر فعال</span>
          <span class="meta-pill">${icon('models', 14)} ${faNum(enabledModels)} مدل در دسترس</span>
          <span class="meta-pill">${icon('zap', 14)} OpenAI + Anthropic</span>
          <span class="meta-pill">${icon('plug', 14)} فقط API، بدون رابط چت</span>
        </div>
      </div>
      <div class="endpoint-panel">
        <div class="endpoint-panel-head"><strong>دسترسی سریع</strong><button class="btn sm" type="button" data-action="open-key-modal">${icon('plus', 13)} کلید جدید</button></div>
        <div class="endpoint-row">
          <div class="endpoint-info">
            <div class="endpoint-label"><span class="dot" style="background:var(--sky)"></span>OpenAI Base URL</div>
            <div class="endpoint-value" title="${esc(openaiBase)}">${esc(openaiBase)}</div>
          </div>
          <button class="copy-btn" type="button" data-action="copy-text" data-copy="${esc(openaiBase)}" aria-label="کپی آدرس OpenAI" title="کپی">${icon('copy', 16)}</button>
        </div>
        <div class="endpoint-row">
          <div class="endpoint-info">
            <div class="endpoint-label"><span class="dot" style="background:var(--accent)"></span>Anthropic Base URL</div>
            <div class="endpoint-value" title="${esc(origin)}">${esc(origin)}</div>
          </div>
          <button class="copy-btn" type="button" data-action="copy-text" data-copy="${esc(origin)}" aria-label="کپی آدرس Anthropic" title="کپی">${icon('copy', 16)}</button>
        </div>
        <div class="endpoint-row">
          <div class="endpoint-info">
            <div class="endpoint-label">${icon('key', 11)} Access Key</div>
            <div class="endpoint-value ${state.revealMainKey ? '' : 'masked'}" title="${esc(state.revealMainKey ? key : 'برای نمایش کلیک کنید')}">${esc(masked)}</div>
          </div>
          <button class="copy-btn" type="button" data-action="toggle-main-key" aria-label="${keyLabel}" title="${keyLabel}">${icon(state.revealMainKey ? 'eyeOff' : 'eye', 16)}</button>
          <button class="copy-btn" type="button" data-action="copy-main-key" aria-label="کپی کلید دسترسی" title="کپی کلید">${icon('copy', 16)}</button>
        </div>
      </div>
    </section>`;

    const kpis = [
      { label: 'درخواست‌ها', value: faNum(t.requests || 0), sub: `${faNum(t.successes || 0)} موفق • ${faNum(t.failures || 0)} ناموفق`, iconName: 'activity', color: 'var(--accent)', bar: (t.requests || 0) > 0 ? rate : 0 },
      { label: 'نرخ موفقیت', value: (t.requests || 0) > 0 ? `${faNum(rate)}٪` : '—', sub: 'بر پایهٔ درخواست‌های کلاینت', iconName: 'shield', color: 'var(--sky)', bar: rate },
      { label: 'توکن‌های مصرف‌شده', value: fmtTokens(tokenTotal), sub: `ورودی ${fmtTokens(t.input_tokens || 0)} • خروجی ${fmtTokens(t.output_tokens || 0)}`, iconName: 'tokens', color: 'var(--violet)', bar: 0 },
      { label: 'میانگین تأخیر', value: (t.requests || 0) > 0 ? fmtDuration(ov.avg_latency_ms) : '—', sub: 'از زمان راه‌اندازی سرویس', iconName: 'clock', color: 'var(--amber)', bar: 0 },
    ];
    const kpiHtml = `<section class="grid kpi-grid section-gap">${kpis.map((k) => `<div class="kpi" style="--kpi-color:${k.color}">
      <div class="kpi-top"><span class="kpi-label">${k.label}</span><span class="kpi-icon">${icon(k.iconName, 18)}</span></div>
      <div class="kpi-value">${k.value}</div>
      <div class="kpi-sub">${k.sub}</div>
      ${k.bar ? `<div class="kpi-bar"><span style="width:${Math.max(0, Math.min(100, k.bar))}%"></span></div>` : ''}
    </div>`).join('')}</section>`;

    const chartCard = `<section class="card">
      <div class="card-head">
        <h3 class="card-title">${icon('activity', 16)} ترافیک ۲۴ ساعت گذشته</h3>
        <div class="chart-legend">
          <span class="legend-item"><span class="legend-dot" style="background:var(--accent)"></span>موفق</span>
          <span class="legend-item"><span class="legend-dot" style="background:var(--danger)"></span>ناموفق</span>
        </div>
      </div>
      ${renderChart(ov.buckets || [])}
    </section>`;

    const healthCard = `<section class="card flex-col">
      <div class="card-head">
        <h3 class="card-title">${icon('shield', 16)} سلامت پرووایدرها</h3>
        <a class="text-link" href="#/providers">مدیریت ${icon('chevronLeft', 13)}</a>
      </div>
      ${renderHealthList(provs)}
      ${provs.length ? renderHealthSummary(provs) : ''}
    </section>`;

    const sortedModels = [...mdls].sort((a, b) => (b.enabled_providers - a.enabled_providers) || (b.providers.length - a.providers.length));
    const routingCard = `<section class="card section-gap">
      <div class="card-head">
        <h3 class="card-title">${icon('models', 16)} مسیریابی مدل‌ها</h3>
        <a class="text-link" href="#/models">مشاهدهٔ همهٔ ${faNum(mdls.length)} مدل ${icon('chevronLeft', 13)}</a>
      </div>
      ${renderRoutingTable(sortedModels.slice(0, 6))}
    </section>`;

    const recentCard = `<section class="card section-gap">
      <div class="card-head">
        <h3 class="card-title">${icon('terminal', 16)} لاگ درخواست‌های API</h3>
        <span class="card-sub">${faNum((ov.recent || []).length)} مورد اخیر • AIGate رابط چت ندارد</span>
      </div>
      ${renderRecentTable(ov.recent || [], 12)}
    </section>`;

    return `${hero}${kpiHtml}<div class="grid dash-grid section-gap">${chartCard}${healthCard}</div>${routingCard}${recentCard}`;
  }

  function renderChart(buckets) {
    const W = 760, H = 236, left = 8, right = 46, top = 14, bottom = 30;
    const plotW = W - left - right;
    const plotH = H - top - bottom;
    const maxReq = Math.max(1, ...buckets.map((b) => b.requests || 0));
    const slotW = plotW / 24;
    const barW = 15;
    const totalReq = buckets.reduce((s, b) => s + (b.requests || 0), 0);
    const yTicks = [...new Set([0, Math.round(maxReq / 2), maxReq])].sort((a, b) => a - b);
    let grid = '';
    for (const v of yTicks) {
      const y = top + plotH - (v / maxReq) * plotH;
      grid += `<line class="chart-grid-line" x1="${left}" y1="${y.toFixed(1)}" x2="${W - right}" y2="${y.toFixed(1)}"/>`;
      grid += `<text class="chart-axis-label" x="${W - 4}" y="${(y + 3.5).toFixed(1)}" text-anchor="end">${esc(faCompact(v))}</text>`;
    }
    let bars = '';
    let labels = '';
    buckets.forEach((b, i) => {
      const req = b.requests || 0, ok = b.successes || 0, fail = b.failures || 0;
      const center = left + i * slotW + slotW / 2;
      const x = center - barW / 2;
      const baseY = top + plotH;
      const okH = (ok / maxReq) * plotH;
      const failH = (fail / maxReq) * plotH;
      let rects = '';
      if (ok > 0) rects += `<rect class="chart-bar-ok" x="${x.toFixed(1)}" y="${(baseY - okH).toFixed(1)}" width="${barW}" height="${Math.max(1, okH).toFixed(1)}" rx="3"/>`;
      if (fail > 0) rects += `<rect class="chart-bar-fail" x="${x.toFixed(1)}" y="${(baseY - okH - failH).toFixed(1)}" width="${barW}" height="${Math.max(1, failH).toFixed(1)}" rx="3"/>`;
      bars += `<g class="chart-bar-group">${rects}<rect class="chart-bar-hit" x="${(left + i * slotW).toFixed(1)}" y="${top}" width="${slotW.toFixed(1)}" height="${plotH}" data-hour="${Number(b.hour) || 0}" data-req="${req}" data-ok="${ok}" data-fail="${fail}" data-in="${b.input_tokens || 0}" data-out="${b.output_tokens || 0}"/></g>`;
      if (i % 4 === 0 || i === 23) {
        labels += `<text class="chart-axis-label" x="${center.toFixed(1)}" y="${H - 7}" text-anchor="middle">${esc(fmtHour(b.hour))}</text>`;
      }
    });
    const empty = totalReq === 0 ? `<div class="chart-empty">${icon('activity', 22)}<span>هنوز ترافیکی ثبت نشده است. اولین درخواست را از «اتصال کلاینت‌ها» بفرست.</span></div>` : '';
    return `<div class="chart-wrap">
      <svg class="chart-svg" viewBox="0 0 ${W} ${H}" role="img" aria-label="نمودار ترافیک ۲۴ ساعت گذشته">
        <defs><linearGradient id="barOk" x1="0" y1="0" x2="0" y2="1"><stop offset="0" style="stop-color:var(--accent)"/><stop offset="1" style="stop-color:var(--accent-2)"/></linearGradient></defs>
        ${grid}${bars}${labels}
      </svg>${empty}
    </div>`;
  }

  function renderHealthList(provs) {
    if (!provs.length) {
      return emptyState('providers', 'هنوز پرووایدری ثبت نشده', 'اولین API Key را اضافه کنید تا مدل‌هایش اینجا نمایش داده شوند.', `<button class="btn primary sm" type="button" data-action="open-provider-modal" data-mode="create">${icon('plus', 14)} افزودن پرووایدر</button>`, true);
    }
    const rows = provs.map((p) => {
      const hs = providerStatus(p);
      const st = p.stats || {};
      const lat = avgLatency(st);
      const b = p.billing;
      const creditMeta = b && b.ok && b.credits_remaining != null ? `<span>•</span><span>اعتبار ${esc(fmtBillingAmount(b, b.credits_remaining))}</span>` : '';
      return `<a class="health-row" href="#/providers">
        ${avatar(p.name, 36)}
        <div class="health-info">
          <div class="health-name">${esc(p.name)}</div>
          <div class="health-meta"><span>${esc(typeLabel(p.type))}</span><span>•</span><span>${faNum(p.models_count || 0)} مدل</span><span>•</span><span>${faNum(st.requests || 0)} درخواست</span>${creditMeta}</div>
        </div>
        <div class="health-right">
          <span class="pill ${hs.pill}"><span class="dot"></span>${esc(hs.label)}</span>
          <span class="health-latency">${lat == null ? 'بدون ترافیک' : `میانگین ${fmtDuration(lat)}`}</span>
        </div>
      </a>`;
    }).join('');
    return `<div class="health-list">${rows}</div>`;
  }

  function renderHealthSummary(provs) {
    let ok = 0, issue = 0, off = 0;
    for (const p of provs) {
      const k = providerStatus(p).key;
      if (k === 'healthy' || k === 'idle') ok += 1;
      else if (k === 'disabled') off += 1;
      else issue += 1;
    }
    const parts = [`${faNum(ok)} آماده`];
    if (issue) parts.push(`${faNum(issue)} نیازمند بررسی`);
    if (off) parts.push(`${faNum(off)} غیرفعال`);
    return `<div class="health-summary"><span>${parts.join(' • ')}</span><span>${icon('refresh', 12)} به‌روزرسانی خودکار هر ۵ ثانیه</span></div>`;
  }

  function renderRoutingTable(list) {
    if (!list.length) {
      return emptyState('models', 'هنوز مدلی در دسترس نیست', 'یک پرووایدر اضافه کنید یا مدل‌های پرووایدر را فعال کنید.', `<button class="btn primary sm" type="button" data-action="open-provider-modal" data-mode="create">${icon('plus', 14)} افزودن پرووایدر</button>`, true);
    }
    const rows = list.map((m) => {
      const enabledProvs = m.providers.filter((p) => p.enabled);
      const showProvs = enabledProvs.length ? enabledProvs : m.providers;
      let badge;
      if (m.enabled_providers > 1) badge = `<span class="rr-badge">${icon('refresh', 12)} Round-Robin <span dir="ltr">×${faNum(m.enabled_providers)}</span></span>`;
      else if (m.enabled_providers === 1) badge = `<span class="single-badge">${icon('zap', 12)} تک‌پرووایدر</span>`;
      else badge = '<span class="pill muted">غیرفعال</span>';
      const chips = showProvs.map((p) => {
        const cls = p.enabled ? (p.type === 'anthropic' ? 'accent' : 'info') : 'disabled';
        const tip = `${p.name}${p.upstream && p.upstream !== m.id ? ` → ${p.upstream}` : ''}`;
        return `<span class="chip ${cls}" title="${esc(tip)}"><span class="dot"></span><span class="chip-name">${esc(p.name)}</span></span>`;
      }).join('');
      const aliases = [...new Set(m.providers.filter((p) => p.upstream && p.upstream !== m.id).map((p) => p.upstream))];
      return `<tr>
        <td>
          <span class="model-cell"><span class="model-id" title="${esc(m.id)}">${esc(m.id)}</span><button class="copy-btn sm" type="button" data-action="copy-text" data-copy="${esc(m.id)}" aria-label="کپی شناسهٔ مدل" title="کپی">${icon('copy', 13)}</button></span>
          ${aliases.length ? `<div class="faint-text mono" style="font-size:10px;margin-top:-2px">→ ${esc(aliases.join(', '))}</div>` : ''}
        </td>
        <td><div class="chips">${chips || '<span class="faint-text">—</span>'}</div></td>
        <td>${badge}</td>
      </tr>`;
    }).join('');
    return `<div class="table-wrap"><table class="table"><thead><tr><th>مدل</th><th>پرووایدرها</th><th>مسیریابی</th></tr></thead><tbody>${rows}</tbody></table></div>`;
  }

  function renderRecentTable(recent, limit) {
    if (!recent.length) {
      return emptyState('terminal', 'هنوز درخواستی به API نرسیده', 'AIGate هیچ رابط چتی ندارد؛ این بخش فقط لاگ درخواست‌هایی است که OpenCode، Claude Desktop/Code یا SDKهای شما به دروازه می‌فرستند.', '', true);
    }
    const rows = recent.slice(0, limit).map((r) => {
      const protoPill = r.protocol === 'anthropic' ? '<span class="pill accent">Anthropic</span>' : '<span class="pill info">OpenAI</span>';
      const statusPill = r.success
        ? '<span class="pill success"><span class="dot"></span>موفق</span>'
        : `<span class="pill danger" title="${esc(r.error || '')}"><span class="dot"></span>ناموفق</span>`;
      const tokens = (r.input_tokens || r.output_tokens) ? `<span class="tokens-cell">${fmtTokens(r.input_tokens || 0)} / ${fmtTokens(r.output_tokens || 0)}</span>` : '<span class="faint-text">—</span>';
      const provider = r.provider_name ? `<span class="truncate" title="${esc(r.provider_name)}">${esc(r.provider_name)}</span>` : '<span class="faint-text">—</span>';
      return `<tr>
        <td class="nowrap faint-text num" title="${esc(fmtDate(r.time))}">${esc(fmtTime(r.time))}</td>
        <td>${protoPill}</td>
        <td><span class="model-id" title="${esc(r.model)}" style="max-width:190px">${esc(r.model)}</span></td>
        <td>${provider}</td>
        <td class="nowrap">${statusPill}${r.status ? ` <span class="faint-text num" style="font-size:10px">${r.status}</span>` : ''}</td>
        <td class="nowrap num">${r.latency_ms != null ? esc(fmtDuration(r.latency_ms)) : '—'}</td>
        <td>${tokens}</td>
      </tr>`;
    }).join('');
    return `<div class="table-wrap"><table class="table"><thead><tr><th>زمان</th><th>مسیر</th><th>مدل</th><th>پرووایدر</th><th>وضعیت</th><th>تأخیر</th><th>توکن ورودی / خروجی</th></tr></thead><tbody>${rows}</tbody></table></div>`;
  }

  // ---------- rendering: providers ----------
  function renderProviders() {
    const provs = providers();
    const enabled = provs.filter((p) => p.enabled).length;
    const modelCount = provs.reduce((s, p) => s + (p.models_count || 0), 0);
    const head = `<div class="page-head">
      <div class="page-head-info">
        <span class="pill accent">${icon('providers', 12)} ${faNum(provs.length)} پرووایدر</span>
        <span class="pill success"><span class="dot"></span>${faNum(enabled)} فعال</span>
        <span class="pill muted">${faNum(modelCount)} مدل ثبت‌شده</span>
      </div>
      <div class="page-head-actions">
        <button class="btn primary" type="button" data-action="open-provider-modal" data-mode="create">${icon('plus', 16)} افزودن پرووایدر</button>
      </div>
    </div>`;
    if (!provs.length) {
      return `${head}<div class="card">${emptyState('providers', 'اولین پرووایدر خود را وصل کنید', 'آدرس Base URL و API Key را وارد کنید؛ AIGate مدل‌های پرووایدر را کشف می‌کند و همه را پشت یک آدرس واحد در دسترس قرار می‌دهد.', `<button class="btn primary" type="button" data-action="open-provider-modal" data-mode="create">${icon('plus', 16)} افزودن پرووایدر</button>`)}</div>`;
    }
    return `${head}<div class="grid providers-grid">${provs.map(renderProviderCard).join('')}</div>`;
  }

  function renderProviderCard(p) {
    const st = p.stats || {};
    const hs = providerStatus(p);
    const rate = successRate(st);
    const lat = avgLatency(st);
    const shown = p.models.slice(0, 3);
    const more = p.models.length - shown.length;
    const showError = p.health && p.health.last_error && (hs.key === 'degraded' || hs.key === 'cooldown');
    return `<article class="provider-card ${p.enabled ? '' : 'disabled'}" data-provider-id="${esc(p.id)}">
      <div class="provider-head">
        ${avatar(p.name, 42)}
        <div class="provider-title">
          <div class="provider-name-row">
            <h3 class="provider-name">${esc(p.name)}</h3>
            <span class="provider-type">${esc(p.type === 'anthropic' ? 'anthropic' : 'openai')}</span>
            <span class="pill ${hs.pill}"><span class="dot"></span>${esc(hs.label)}</span>
          </div>
          <div class="provider-endpoint" title="${esc(p.base_url)}">${esc(p.base_url)}</div>
        </div>
        <label class="switch" title="${p.enabled ? 'غیرفعال‌کردن پرووایدر' : 'فعال‌کردن پرووایدر'}">
          <input type="checkbox" data-action="toggle-provider" data-id="${esc(p.id)}" ${p.enabled ? 'checked' : ''} aria-label="فعال بودن پرووایدر ${esc(p.name)}">
          <span class="switch-track"></span>
        </label>
      </div>
      <div class="provider-url">
        ${icon('link', 14)}
        <span title="${esc(p.chat_endpoint || p.base_url)}">${esc(p.chat_endpoint || p.base_url)}</span>
        <button class="copy-btn sm" type="button" data-action="copy-text" data-copy="${esc(p.chat_endpoint || p.base_url)}" aria-label="کپی آدرس API" title="کپی آدرس API">${icon('copy', 14)}</button>
      </div>
      <div class="provider-keyline">${icon('key', 13)}<span>API Key:</span><span class="mono">${p.has_api_key ? esc(p.api_key_masked) : 'no key'}</span></div>
      <div class="provider-models">
        ${shown.map((m) => `<span class="model-mini" title="${esc(m.aliased ? `${m.name} → ${m.upstream}` : m.name)}">${esc(m.name)}</span>`).join('')}
        ${more > 0 ? `<span class="count-badge"><span dir="ltr">+${faNum(more)}</span> مدل</span>` : ''}
        ${p.models.length === 0 ? '<span class="faint-text">بدون مدل</span>' : ''}
      </div>
      ${showError ? `<div class="provider-error">${icon('alert', 14)}<span>${esc(p.health.last_error)}</span></div>` : ''}
      ${renderProviderBilling(p)}
      <div class="provider-stats">
        <div><div class="pstat-label">درخواست</div><div class="pstat-value">${faNum(st.requests || 0)}</div></div>
        <div><div class="pstat-label">موفقیت</div><div class="pstat-value">${rate == null ? '—' : `${faNum(rate)}٪`}</div></div>
        <div><div class="pstat-label">میانگین تأخیر</div><div class="pstat-value">${lat == null ? '—' : fmtDuration(lat)}</div></div>
        <div><div class="pstat-label">توکن</div><div class="pstat-value">${fmtTokens((st.input_tokens || 0) + (st.output_tokens || 0))}</div></div>
      </div>
      <div class="provider-foot">
        <button class="btn sm" type="button" data-action="open-provider-modal" data-mode="edit" data-id="${esc(p.id)}">${icon('edit', 14)} ویرایش</button>
        <button class="btn sm ghost" type="button" data-action="refresh-provider-models" data-id="${esc(p.id)}">${icon('refresh', 14)} کشف مدل‌ها</button>
        <span class="spacer"></span>
        <button class="btn sm danger" type="button" data-action="ask-delete-provider" data-id="${esc(p.id)}">${icon('trash', 14)} حذف</button>
      </div>
    </article>`;
  }

  async function refreshProviderModels(id, btn) {
    if (btn) {
      btn.disabled = true;
      btn.innerHTML = '<span class="spinner"></span> در حال کشف...';
    }
    try {
      const res = await api(`/api/providers/${encodeURIComponent(id)}/refresh-models`, { method: 'POST' });
      if (res.added > 0) toast(`${faNum(res.added)} مدل جدید اضافه شد؛ مجموع ${faNum(res.total)} مدل`, 'success');
      else toast(`همهٔ ${faNum(res.discovered)} مدل از قبل ثبت شده بودند`, 'info');
      await refreshAfterMutation();
    } catch (err) {
      toast(err.message, 'error', 4200);
      if (btn) {
        btn.disabled = false;
        btn.innerHTML = `${icon('refresh', 14)} کشف مدل‌ها`;
      }
    }
  }

  // ---------- rendering: models ----------
  function filteredModels() {
    const q = state.searchModels.trim().toLowerCase();
    return models().filter((m) => {
      if (state.modelsFilter === 'rr' && !(m.enabled_providers > 1)) return false;
      if (state.modelsFilter === 'single' && m.enabled_providers !== 1) return false;
      if (state.modelsFilter === 'disabled' && m.enabled_providers !== 0) return false;
      if (!q) return true;
      if (m.id.toLowerCase().includes(q)) return true;
      return m.providers.some((p) => String(p.name).toLowerCase().includes(q));
    });
  }

  function renderModelsListHTML() {
    const all = models();
    if (!all.length) {
      return `<div class="card">${emptyState('models', 'هنوز مدلی ثبت نشده است', 'با افزودن یک پرووایدر، مدل‌های آن به‌صورت خودکار کشف و اینجا نمایش داده می‌شوند.', `<button class="btn primary" type="button" data-action="open-provider-modal" data-mode="create">${icon('plus', 16)} افزودن پرووایدر</button>`)}</div>`;
    }
    const list = filteredModels();
    if (!list.length) {
      return `<div class="card">${emptyState('search', 'مدلی با این فیلتر پیدا نشد', 'عبارت جست‌وجو یا فیلتر را تغییر دهید.', '', true)}</div>`;
    }
    return `<div class="card" style="padding:8px 14px">${renderRoutingTable(list)}</div>`;
  }

  function renderModels() {
    const all = models();
    const filtered = filteredModels();
    const rrCount = all.filter((m) => m.enabled_providers > 1).length;
    const filters = [
      { id: 'all', label: 'همه' },
      { id: 'rr', label: 'چندپرووایدری (RR)' },
      { id: 'single', label: 'تک‌پرووایدری' },
      { id: 'disabled', label: 'غیرفعال' },
    ];
    return `<div class="card">
      <div class="page-head" style="margin-bottom:14px">
        <div class="page-head-info">
          <span class="pill accent">${icon('models', 12)} ${faNum(all.length)} مدل</span>
          <span class="pill info">${icon('refresh', 12)} ${faNum(rrCount)} مدل Round-Robin</span>
          <span class="faint-text" id="models-count-label">${faNum(filtered.length)} از ${faNum(all.length)} مدل</span>
        </div>
        <div class="page-head-actions">
          <div class="search-wrap">
            ${icon('search', 15)}
            <input class="input" id="models-search" type="search" placeholder="جست‌وجوی مدل یا پرووایدر..." value="${esc(state.searchModels)}" aria-label="جست‌وجوی مدل">
          </div>
        </div>
      </div>
      <div class="filter-chips" style="margin-bottom:14px">
        ${filters.map((f) => `<button class="filter-chip ${state.modelsFilter === f.id ? 'active' : ''}" type="button" data-action="filter-models" data-filter="${f.id}">${esc(f.label)}</button>`).join('')}
      </div>
      <div id="models-list">${renderModelsListHTML()}</div>
      <div class="note" style="margin-top:14px">${icon('info', 15)}<span>وقتی یک مدل در چند پرووایدر فعال ثبت شده باشد، هر درخواست به‌ترتیب بین آن‌ها می‌چرخد (Round-Robin). اگر پرووایدری خطای موقت مثل ۴۲۹ یا ۵xx بدهد، همان درخواست روی پرووایدر بعدی دوباره امتحان می‌شود.</span></div>
    </div>`;
  }

  function renderModelsList() {
    const box = $('#models-list');
    if (!box) return;
    box.innerHTML = renderModelsListHTML();
    const all = models();
    const label = $('#models-count-label');
    if (label) label.textContent = `${faNum(filteredModels().length)} از ${faNum(all.length)} مدل`;
  }

  // ---------- rendering: clients ----------
  function codeBlock(lang, code) {
    state.codeSeq += 1;
    const id = `code-${state.codeSeq}`;
    return `<div class="code-block">
      <div class="code-head">
        <span class="code-lang">${icon('terminal', 12)} ${esc(lang)}</span>
        <button class="copy-btn sm" type="button" data-action="copy-code" data-target="${id}" aria-label="کپی کد" title="کپی کد">${icon('copy', 14)}</button>
      </div>
      <pre><code id="${id}">${esc(code)}</code></pre>
    </div>`;
  }

  function valueBox(value, label, copyAttrs) {
    const attrs = copyAttrs || `data-copy="${esc(value)}"`;
    return `<div class="value-box"><code>${esc(value)}</code><button class="copy-btn sm" type="button" data-action="copy-text" ${attrs} aria-label="کپی ${esc(label || '')}" title="کپی">${icon('copy', 14)}</button></div>`;
  }

  function renderClients() {
    const key = primaryKey();
    const keyText = key || 'sk-aigate-...';
    const origin = originUrl();
    const openaiBase = `${origin}/v1`;
    const model = pickModel() || 'your-model-id';
    const smallModel = pickSmallModel() || model;
    const list = activeModels();
    const tab = state.clientTab;
    const tabsHtml = CLIENT_TABS.map((t) => `<button class="tab ${tab === t.id ? 'active' : ''}" type="button" data-action="select-client-tab" data-tab="${t.id}">${icon(t.icon, 14)} ${esc(t.label)}</button>`).join('');
    const modelSelect = list.length
      ? `<select class="select" id="client-model-select" aria-label="انتخاب مدل نمونه">${list.map((m) => `<option value="${esc(m.id)}" ${m.id === model ? 'selected' : ''}>${esc(m.id)}</option>`).join('')}</select>`
      : '<span class="pill warning">هنوز مدلی ثبت نشده</span>';
    let content = '';

    if (tab === 'claude-desktop') {
      const curl = `curl ${origin}/v1/messages \\\n  -H "x-api-key: ${keyText}" \\\n  -H "anthropic-version: 2023-06-01" \\\n  -H "Content-Type: application/json" \\\n  -d '{\n    "model": "${model}",\n    "max_tokens": 512,\n    "messages": [{"role": "user", "content": "سلام!"}]\n  }'`;
      content = `<div class="client-grid">
        <section class="card">
          <div class="card-head"><h3 class="card-title">${icon('sparkles', 16)} اتصال Claude Desktop</h3><span class="pill accent">Anthropic-compatible</span></div>
          <div class="steps">
            <div class="step"><span class="step-num">۱</span><div class="step-body"><div class="step-title">کلید دسترسی دروازه را کپی کنید</div><div class="step-desc">این کلید مخصوص AIGate است، نه کلید پرووایدر بالادستی.</div>${valueBox(keyText, 'کلید دسترسی')}</div></div>
            <div class="step"><span class="step-num">۲</span><div class="step-body"><div class="step-title">در Claude Desktop به بخش اتصال به دروازه/API شخص ثالث بروید</div><div class="step-desc">اگر نسخهٔ شما گزینهٔ Base URL دلخواه ندارد، از تب «Claude Code» استفاده کنید؛ همان دروازه با متغیرهای محیطی کار می‌کند.</div></div></div>
            <div class="step"><span class="step-num">۳</span><div class="step-body"><div class="step-title">Base URL را بدون <span class="mono">/v1</span> وارد کنید</div><div class="step-desc">Claude خودش مسیر <span class="mono">/v1/messages</span> را اضافه می‌کند.</div>${valueBox(origin, 'Base URL')}</div></div>
            <div class="step"><span class="step-num">۴</span><div class="step-body"><div class="step-title">مدل را انتخاب یا وارد کنید</div><div class="step-desc">هر شناسه‌ای از فهرست مدل‌های AIGate قابل استفاده است.</div>${valueBox(model, 'شناسهٔ مدل')}</div></div>
          </div>
          <div class="note warn" style="margin-top:14px">${icon('alert', 15)}<span>بعضی نسخه‌های Claude Desktop امکان تغییر Base URL را نمی‌دهند. در آن صورت Claude Code (تب کناری) یا هر کلاینتی که <code>ANTHROPIC_BASE_URL</code> را می‌پذیرد جایگزین مطمئنی است.</span></div>
        </section>
        <div class="code-stack">
          ${codeBlock('bash • تست سریع endpoint', curl)}
          <div class="note">${icon('info', 15)}<span>AIGate هم هدر <code>x-api-key</code> و هم <code>Authorization: Bearer</code> را می‌پذیرد. پاسخ‌ها، استریم SSE، Tool Calling و <code>/v1/messages/count_tokens</code> با پروتکل Anthropic سازگارند.</span></div>
        </div>
      </div>`;
    } else if (tab === 'claude-code') {
      const ps = `$env:ANTHROPIC_BASE_URL = "${origin}"\n$env:ANTHROPIC_AUTH_TOKEN = "${keyText}"\n$env:ANTHROPIC_MODEL = "${model}"\n$env:ANTHROPIC_SMALL_FAST_MODEL = "${smallModel}"\nclaude`;
      const cmd = `set ANTHROPIC_BASE_URL=${origin}\nset ANTHROPIC_AUTH_TOKEN=${keyText}\nset ANTHROPIC_MODEL=${model}\nset ANTHROPIC_SMALL_FAST_MODEL=${smallModel}\nclaude`;
      content = `<div class="client-grid">
        <section class="card">
          <div class="card-head"><h3 class="card-title">${icon('terminal', 16)} اتصال Claude Code</h3><span class="pill accent">Anthropic-compatible</span></div>
          <div class="steps">
            <div class="step"><span class="step-num">۱</span><div class="step-body"><div class="step-title">Base URL دروازه</div><div class="step-desc">بدون <span class="mono">/v1</span>؛ Claude Code خودش مسیر پیام‌ها را می‌سازد.</div>${valueBox(origin, 'Base URL')}</div></div>
            <div class="step"><span class="step-num">۲</span><div class="step-body"><div class="step-title">توکن دسترسی</div><div class="step-desc">در متغیر <span class="mono">ANTHROPIC_AUTH_TOKEN</span> قرار می‌گیرد.</div>${valueBox(keyText, 'کلید دسترسی')}</div></div>
            <div class="step"><span class="step-num">۳</span><div class="step-body"><div class="step-title">مدل اصلی و مدل سریع</div><div class="step-desc">مدل اصلی: <span class="mono">${esc(model)}</span> • مدل سریع: <span class="mono">${esc(smallModel)}</span></div></div></div>
            <div class="step"><span class="step-num">۴</span><div class="step-body"><div class="step-title">دستور مناسب ترمینال را اجرا کنید</div><div class="step-desc">در ویندوز از PowerShell یا CMD استفاده کنید. اگر <span class="mono">ANTHROPIC_API_KEY</span> از قبل تنظیم است، آن را روی همین کلید بگذارید یا حذف کنید تا تداخلی پیش نیاید.</div></div></div>
          </div>
        </section>
        <div class="code-stack">
          ${codeBlock('powershell', ps)}
          ${codeBlock('cmd', cmd)}
          <div class="note">${icon('info', 15)}<span>برای تست بدون باز کردن Claude Code، دستور <code>claude --model "${esc(model)}"</code> را بعد از تنظیم متغیرها اجرا کنید.</span></div>
        </div>
      </div>`;
    } else if (tab === 'openai-sdk') {
      const py = `from openai import OpenAI\n\nclient = OpenAI(\n    base_url="${openaiBase}",\n    api_key="${keyText}",\n)\n\nresp = client.chat.completions.create(\n    model="${model}",\n    messages=[{"role": "user", "content": "سلام! خودت را معرفی کن."}],\n)\nprint(resp.choices[0].message.content)`;
      const js = `import OpenAI from "openai";\n\nconst client = new OpenAI({\n  baseURL: "${openaiBase}",\n  apiKey: "${keyText}",\n});\n\nconst resp = await client.chat.completions.create({\n  model: "${model}",\n  messages: [{ role: "user", content: "سلام!" }],\n});\nconsole.log(resp.choices[0].message.content);`;
      const curl = `curl ${openaiBase}/chat/completions \\\n  -H "Authorization: Bearer ${keyText}" \\\n  -H "Content-Type: application/json" \\\n  -d '{\n    "model": "${model}",\n    "messages": [{"role": "user", "content": "سلام!"}]\n  }'`;
      content = `<div class="client-grid">
        <section class="card">
          <div class="card-head"><h3 class="card-title">${icon('code', 16)} اتصال OpenAI SDK</h3><span class="pill info">OpenAI-compatible</span></div>
          <div class="steps">
            <div class="step"><span class="step-num">۱</span><div class="step-body"><div class="step-title">Base URL</div><div class="step-desc">این آدرس را در <span class="mono">base_url</span> / <span class="mono">baseURL</span> کتابخانه بگذارید.</div>${valueBox(openaiBase, 'OpenAI Base URL')}</div></div>
            <div class="step"><span class="step-num">۲</span><div class="step-body"><div class="step-title">API Key</div><div class="step-desc">در هدر <span class="mono">Authorization: Bearer</span> ارسال می‌شود.</div>${valueBox(keyText, 'کلید دسترسی')}</div></div>
            <div class="step"><span class="step-num">۳</span><div class="step-body"><div class="step-title">مدل</div><div class="step-desc">شناسهٔ مدل را دقیقاً همان‌طور که در صفحهٔ مدل‌ها آمده استفاده کنید.</div>${valueBox(model, 'شناسهٔ مدل')}</div></div>
          </div>
          <div class="note" style="margin-top:14px">${icon('info', 15)}<span>مسیرهای <code>/v1/chat/completions</code>، <code>/v1/models</code> و استریم <code>stream: true</code> پشتیبانی می‌شوند. Tool Calling در هر دو جهت OpenAI ↔ Anthropic ترجمه می‌شود.</span></div>
        </section>
        <div class="code-stack">
          ${codeBlock('python', py)}
          ${codeBlock('javascript', js)}
          ${codeBlock('bash', curl)}
        </div>
      </div>`;
    } else {
      const curl = `curl ${origin}/v1/messages \\\n  -H "x-api-key: ${keyText}" \\\n  -H "anthropic-version: 2023-06-01" \\\n  -H "Content-Type: application/json" \\\n  -d '{\n    "model": "${model}",\n    "max_tokens": 1024,\n    "messages": [{"role": "user", "content": "سلام!"}]\n  }'`;
      const py = `import anthropic\n\nclient = anthropic.Anthropic(\n    base_url="${origin}",\n    api_key="${keyText}",\n)\n\nmessage = client.messages.create(\n    model="${model}",\n    max_tokens=1024,\n    messages=[{"role": "user", "content": "سلام!"}],\n)\nprint(message.content[0].text)`;
      content = `<div class="client-grid">
        <section class="card">
          <div class="card-head"><h3 class="card-title">${icon('plug', 16)} Anthropic Messages API</h3><span class="pill accent">Anthropic-compatible</span></div>
          <div class="steps">
            <div class="step"><span class="step-num">۱</span><div class="step-body"><div class="step-title">Base URL</div><div class="step-desc">مسیر نهایی: <span class="mono">POST ${esc(origin)}/v1/messages</span></div>${valueBox(origin, 'Base URL')}</div></div>
            <div class="step"><span class="step-num">۲</span><div class="step-body"><div class="step-title">احراز هویت</div><div class="step-desc">هدر <span class="mono">x-api-key</span> یا <span class="mono">Authorization: Bearer</span> هر دو پذیرفته می‌شوند.</div>${valueBox(keyText, 'کلید دسترسی')}</div></div>
            <div class="step"><span class="step-num">۳</span><div class="step-body"><div class="step-title">مدل و پارامترها</div><div class="step-desc">فیلدهای <span class="mono">system</span>، <span class="mono">tools</span>، <span class="mono">tool_choice</span>، <span class="mono">stop_sequences</span> و <span class="mono">stream</span> پشتیبانی می‌شوند.</div>${valueBox(model, 'شناسهٔ مدل')}</div></div>
          </div>
          <div class="note" style="margin-top:14px">${icon('info', 15)}<span>مسیرهای <code>/v1/messages</code>، <code>/v1/messages/count_tokens</code> و <code>/v1/models</code> (با هدر <code>anthropic-version</code>) در دسترس‌اند.</span></div>
        </section>
        <div class="code-stack">
          ${codeBlock('bash', curl)}
          ${codeBlock('python • anthropic sdk', py)}
        </div>
      </div>`;
    }

    return `<div class="client-top">
      <div class="tabs" role="tablist" aria-label="نوع کلاینت">${tabsHtml}</div>
      <div class="model-select-wrap"><span>مدل نمونه:</span>${modelSelect}</div>
    </div>
    ${!list.length ? `<div class="note warn" style="margin-bottom:14px">${icon('alert', 15)}<span>هنوز هیچ مدل فعالی ندارید. ابتدا از صفحهٔ «پرووایدرها» یک پرووایدر اضافه کنید تا نمونه‌کدها با مدل واقعی پر شوند.</span></div>` : ''}
    ${content}`;
  }

  // ---------- rendering: settings ----------
  function renderSettings() {
    const ov = state.overview;
    const s = ov.settings || {};
    const keys = state.keys || [];
    const keysHtml = keys.map((k, idx) => {
      const revealed = state.revealedKeys.has(k.id);
      const shown = revealed ? k.key : maskKey(k.key);
      return `<div class="key-row">
        <div class="key-main">
          <div class="key-name">${icon('key', 14)} ${esc(k.name)} ${idx === 0 ? '<span class="pill accent">اصلی</span>' : ''}</div>
          <div class="key-value" data-key-value="${esc(k.id)}">${esc(shown)}</div>
          <div class="key-meta">ساخته‌شده ${esc(fmtDate(k.created_at))}${k.last_used_at ? ` • آخرین استفاده ${esc(fmtDate(k.last_used_at))}` : ' • هنوز استفاده نشده'}</div>
        </div>
        <div class="key-actions">
          <button class="copy-btn sm" type="button" data-action="reveal-access-key" data-id="${esc(k.id)}" aria-label="${revealed ? 'پنهان‌کردن کلید' : 'نمایش کلید'}" title="${revealed ? 'پنهان‌کردن' : 'نمایش'}">${icon(revealed ? 'eyeOff' : 'eye', 15)}</button>
          <button class="copy-btn sm" type="button" data-action="copy-access-key" data-id="${esc(k.id)}" aria-label="کپی کلید" title="کپی">${icon('copy', 15)}</button>
          <button class="copy-btn sm" type="button" data-action="ask-rotate-key" data-id="${esc(k.id)}" aria-label="چرخاندن کلید" title="ساخت کلید جدید؛ کلید قبلی باطل می‌شود">${icon('refresh', 15)}</button>
          <button class="copy-btn sm" type="button" data-action="ask-delete-key" data-id="${esc(k.id)}" aria-label="حذف کلید" title="حذف" ${keys.length <= 1 ? 'disabled' : ''}>${icon('trash', 15)}</button>
        </div>
      </div>`;
    }).join('');

    let adminTokenHtml = '';
    if (state.adminToken === undefined) {
      adminTokenHtml = `<button class="btn sm" type="button" data-action="load-admin-token">${icon('eye', 14)} نمایش توکن مدیریت</button>`;
    } else {
      const shown = state.revealAdminToken ? state.adminToken : maskKey(state.adminToken);
      adminTokenHtml = `<div class="value-box" style="margin-top:0">
        <code>${esc(shown)}</code>
        <button class="copy-btn sm" type="button" data-action="reveal-admin-token" aria-label="نمایش یا پنهان‌کردن توکن مدیریت" title="${state.revealAdminToken ? 'پنهان‌کردن' : 'نمایش'}">${icon(state.revealAdminToken ? 'eyeOff' : 'eye', 15)}</button>
        <button class="copy-btn sm" type="button" data-action="copy-admin-token" aria-label="کپی توکن مدیریت" title="کپی">${icon('copy', 15)}</button>
      </div>`;
    }

    return `<div class="settings-grid">
      <div style="display:flex;flex-direction:column;gap:18px;min-width:0">
        <section class="card">
          <div class="card-head">
            <h3 class="card-title">${icon('key', 16)} کلیدهای دسترسی</h3>
            <span class="card-sub">${faNum(keys.length)} کلید فعال</span>
          </div>
          <p class="field-hint" style="margin-bottom:12px">کلاینت‌ها با این کلیدها به دروازه وصل می‌شوند. با ساخت کلید جدید می‌توانید دسترسی‌ها را جدا کنید یا کلید قبلی را با «چرخاندن» باطل کنید.</p>
          <div class="key-list">${keysHtml}</div>
          <form class="key-add-form" id="key-add-form" autocomplete="off">
            <input class="input" id="key-name" type="text" placeholder="نام کلید جدید (اختیاری)" maxlength="60" aria-label="نام کلید جدید">
            <button class="btn primary" type="submit">${icon('plus', 15)} افزودن کلید</button>
          </form>
        </section>

        <section class="card">
          <div class="card-head">
            <h3 class="card-title">${icon('refresh', 16)} سیاست مسیریابی و تلاش مجدد</h3>
            <span class="card-sub">اعمال فوری</span>
          </div>
          <form id="settings-form" autocomplete="off">
            <div class="settings-form">
              <div class="field">
                <label class="field-label" for="set-retries">حداکثر تلاش مجدد</label>
                <input class="input" id="set-retries" type="number" min="0" max="10" step="1" value="${esc(s.max_retries != null ? s.max_retries : 2)}" required>
                <p class="field-hint">اگر پرووایدر خطای موقت داد، حداکثر چند پرووایدر دیگر امتحان شود؟ (۰ تا ۱۰)</p>
              </div>
              <div class="field">
                <label class="field-label" for="set-cooldown">مدت استراحت پرووایدر (ثانیه)</label>
                <input class="input" id="set-cooldown" type="number" min="1" max="600" step="1" value="${esc(s.cooldown_seconds != null ? s.cooldown_seconds : 30)}" required>
                <p class="field-hint">پرووایدر خطادار بعد از رسیدن به آستانهٔ خطا، این مدت در اولویت آخر قرار می‌گیرد. (۱ تا ۶۰۰)</p>
              </div>
              <div class="field">
                <label class="field-label" for="set-threshold">آستانهٔ خطا برای استراحت</label>
                <input class="input" id="set-threshold" type="number" min="1" max="20" step="1" value="${esc(s.failure_threshold != null ? s.failure_threshold : 2)}" required>
                <p class="field-hint">بعد از چند خطای پشت‌سرهم (شبکه، ۵xx یا ۴۲۹) پرووایدر به حالت استراحت برود. (۱ تا ۲۰)</p>
              </div>
              <div class="field">
                <label class="field-label" for="set-maxtokens">حداکثر توکن پیش‌فرض</label>
                <input class="input" id="set-maxtokens" type="number" min="1" max="200000" step="1" value="${esc(s.default_max_tokens != null ? s.default_max_tokens : 4096)}" required>
                <p class="field-hint">وقتی درخواست OpenAI فاقد <span class="mono">max_tokens</span> باشد و به پرووایدر Anthropic تبدیل شود، این مقدار استفاده می‌شود.</p>
              </div>
            </div>
            <div class="form-actions">
              <button class="btn primary" type="submit">${icon('check', 15)} ذخیرهٔ تنظیمات</button>
              <span class="field-hint">تغییرات بلافاصله روی درخواست‌های بعدی اعمال می‌شوند.</span>
            </div>
          </form>
        </section>
      </div>

      <div style="display:flex;flex-direction:column;gap:18px;min-width:0">
        <section class="card">
          <div class="card-head"><h3 class="card-title">${icon('shield', 16)} امنیت پنل مدیریت</h3></div>
          <div class="info-list">
            <div><strong>دسترسی محلی:</strong> وقتی AIGate روی <code>127.0.0.1</code> اجرا شود، پنل بدون ورود در دسترس است.</div>
            <div><strong>دسترسی از شبکه:</strong> با اجرای <code>-addr 0.0.0.0:8080</code>، ورود به پنل نیازمند توکن مدیریت است. این توکن هنگام اجرا در کنسول چاپ می‌شود.</div>
          </div>
          <div class="info-row" style="margin-top:12px">
            <div><strong>توکن مدیریت</strong><div class="field-hint">برای ورود از دستگاه‌های دیگر شبکه</div></div>
            ${adminTokenHtml}
          </div>
          ${!state.auth.loopback ? `<div class="form-actions"><button class="btn sm ghost" type="button" data-action="logout">${icon('logout', 14)} خروج از پنل</button></div>` : ''}
        </section>

        <section class="card danger-card">
          <div class="card-head"><h3 class="card-title">${icon('alert', 16)} داده‌ها و آمار</h3></div>
          <div class="danger-row">
            <div>
              <div class="danger-title">پاک‌سازی آمار و درخواست‌های اخیر</div>
              <div class="danger-desc">همهٔ شمارنده‌ها، نمودار ۲۴ ساعته و لاگ‌های اخیر صفر می‌شود. پرووایدرها و کلیدها حذف نمی‌شوند.</div>
            </div>
            <button class="btn sm danger" type="button" data-action="ask-reset-stats">${icon('trash', 14)} پاک‌سازی آمار</button>
          </div>
          <hr class="divider" style="margin:14px 0">
          <div class="info-list">
            <div>تنظیمات در <code>data/config.json</code> و آمار در <code>data/stats.json</code> ذخیره می‌شوند.</div>
            <div>نسخهٔ AIGate: <code>${esc(ov.version || '1.0.0')}</code> • مدت روشن‌بودن: ${esc(fmtDuration((ov.uptime_seconds || 0) * 1000))}</div>
          </div>
        </section>
      </div>
    </div>`;
  }

  // ---------- actions ----------
  async function toggleProvider(id, input) {
    const enabled = !!input.checked;
    input.disabled = true;
    try {
      await api(`/api/providers/${encodeURIComponent(id)}/toggle`, { method: 'POST', body: { enabled } });
      toast(enabled ? 'پرووایدر فعال شد' : 'پرووایدر غیرفعال شد', 'success', 2000);
      await refreshAfterMutation();
    } catch (err) {
      input.checked = !enabled;
      input.disabled = false;
      toast(err.message, 'error');
    }
  }

  function askDeleteProvider(id) {
    const p = providers().find((x) => x.id === id);
    if (!p) return;
    openConfirm({
      title: 'حذف پرووایدر',
      message: `پرووایدر <strong>${esc(p.name)}</strong> و ${faNum(p.models_count || 0)} مدل آن حذف می‌شود. آمار این پرووایدر هم پاک خواهد شد. این کار قابل بازگشت نیست.`,
      confirmLabel: 'حذف پرووایدر',
      danger: true,
      action: async () => {
        await api(`/api/providers/${encodeURIComponent(id)}`, { method: 'DELETE' });
        toast('پرووایدر حذف شد', 'success');
        await refreshAfterMutation();
      },
    });
  }

  async function submitSettings() {
    const val = (id) => Number(($(id) || {}).value);
    const payload = {
      max_retries: val('#set-retries'),
      cooldown_seconds: val('#set-cooldown'),
      failure_threshold: val('#set-threshold'),
      default_max_tokens: val('#set-maxtokens'),
    };
    if (Object.values(payload).some((v) => !Number.isFinite(v))) {
      toast('همهٔ مقادیر تنظیمات باید عدد معتبر باشند', 'error');
      return;
    }
    try {
      await api('/api/settings', { method: 'PUT', body: payload });
      toast('تنظیمات ذخیره شد', 'success');
      await refreshAfterMutation();
    } catch (err) {
      toast(err.message, 'error', 4200);
    }
  }

  async function addKey() {
    const input = $('#key-name');
    const name = input ? input.value.trim() : '';
    try {
      const res = await api('/api/keys', { method: 'POST', body: { name } });
      toast('کلید دسترسی جدید ساخته شد', 'success');
      state.revealedKeys.add(res.key.id);
      await refreshAfterMutation();
    } catch (err) {
      toast(err.message, 'error');
    }
  }

  function askRotateKey(id) {
    const k = state.keys.find((x) => x.id === id);
    if (!k) return;
    openConfirm({
      title: 'چرخاندن کلید دسترسی',
      message: `برای کلید <strong>${esc(k.name)}</strong> یک مقدار جدید ساخته می‌شود و کلید قبلی بلافاصله باطل می‌شود. کلاینت‌هایی که از کلید قبلی استفاده می‌کنند باید به‌روزرسانی شوند.`,
      confirmLabel: 'چرخاندن کلید',
      danger: false,
      action: async () => {
        const res = await api(`/api/keys/${encodeURIComponent(id)}/rotate`, { method: 'POST' });
        state.revealedKeys.add(res.key.id);
        toast('کلید جدید ساخته شد؛ کلید قبلی دیگر کار نمی‌کند', 'success', 4200);
        await refreshAfterMutation();
      },
    });
  }

  function askDeleteKey(id) {
    const k = state.keys.find((x) => x.id === id);
    if (!k) return;
    if (state.keys.length <= 1) {
      toast('حداقل یک کلید دسترسی باید باقی بماند', 'error');
      return;
    }
    openConfirm({
      title: 'حذف کلید دسترسی',
      message: `کلید <strong>${esc(k.name)}</strong> حذف می‌شود و کلاینت‌هایی که از آن استفاده می‌کنند دیگر وصل نمی‌شوند.`,
      confirmLabel: 'حذف کلید',
      danger: true,
      action: async () => {
        await api(`/api/keys/${encodeURIComponent(id)}`, { method: 'DELETE' });
        state.revealedKeys.delete(id);
        toast('کلید حذف شد', 'success');
        await refreshAfterMutation();
      },
    });
  }

  function askResetStats() {
    openConfirm({
      title: 'پاک‌سازی آمار',
      message: 'همهٔ شمارنده‌ها، نمودار ترافیک ۲۴ ساعته و فهرست درخواست‌های اخیر پاک می‌شوند. پرووایدرها، مدل‌ها و کلیدهای دسترسی دست‌نخورده می‌مانند.',
      confirmLabel: 'پاک‌سازی آمار',
      danger: true,
      action: async () => {
        await api('/api/stats/reset', { method: 'POST' });
        toast('آمار پاک شد', 'success');
        await refreshAfterMutation();
      },
    });
  }

  async function confirmModalAction() {
    const m = state.modal;
    if (!m || m.type !== 'confirm' || m.loading) return;
    const btn = $('#confirm-btn');
    const old = btn ? btn.innerHTML : '';
    m.loading = true;
    if (btn) {
      btn.disabled = true;
      btn.innerHTML = '<span class="spinner"></span> در حال انجام...';
    }
    try {
      await m.action();
      closeModal();
    } catch (err) {
      m.loading = false;
      if (btn) {
        btn.disabled = false;
        btn.innerHTML = old;
      }
      toast(err.message, 'error', 4200);
    }
  }

  async function loadAdminToken() {
    try {
      const res = await api('/api/admin-token');
      state.adminToken = res.admin_token || '';
      render();
    } catch (err) {
      toast(err.message, 'error');
    }
  }

  async function refreshData(manual) {
    if (state.refreshing) return;
    state.refreshing = true;
    const btn = $('#refresh-btn');
    if (btn) btn.classList.add('spinning');
    try {
      await loadAll();
      render();
      if (manual) toast('داده‌ها به‌روزرسانی شد', 'success', 1700);
    } catch (err) {
      if (manual) toast(err.message, 'error');
    } finally {
      state.refreshing = false;
      if (btn) btn.classList.remove('spinning');
    }
  }

  // ---------- chart tooltip ----------
  function hideChartTip() {
    const tip = $('#chart-tip');
    if (tip) tip.classList.add('hidden');
  }

  function handleChartMove(e) {
    const tip = $('#chart-tip');
    if (!tip) return;
    const target = e.target instanceof Element ? e.target.closest('.chart-bar-hit') : null;
    if (!target) {
      tip.classList.add('hidden');
      return;
    }
    const req = Number(target.dataset.req) || 0;
    const ok = Number(target.dataset.ok) || 0;
    const fail = Number(target.dataset.fail) || 0;
    const inp = Number(target.dataset.in) || 0;
    const out = Number(target.dataset.out) || 0;
    tip.innerHTML = `<strong>ساعت ${esc(fmtHour(target.dataset.hour))}</strong>${faNum(req)} درخواست • ${faNum(ok)} موفق • ${faNum(fail)} ناموفق<br>${fmtTokens(inp + out)} توکن (${fmtTokens(inp)} ورودی / ${fmtTokens(out)} خروجی)`;
    tip.classList.remove('hidden');
    const w = tip.offsetWidth;
    const h = tip.offsetHeight;
    let x = e.clientX + 14;
    let y = e.clientY - h - 10;
    if (x + w > window.innerWidth - 8) x = e.clientX - w - 14;
    if (y < 8) y = e.clientY + 16;
    if (x < 8) x = 8;
    tip.style.left = `${x}px`;
    tip.style.top = `${y}px`;
  }

  // ---------- event binding ----------
  function handleClick(e) {
    const el = e.target instanceof Element ? e.target.closest('[data-action]') : null;
    if (!el) return;
    const action = el.dataset.action;

    switch (action) {
      case 'modal-backdrop':
        if (e.target === el) closeModal();
        return;
      case 'close-modal':
        closeModal();
        return;
      case 'copy-text':
        e.preventDefault();
        copyText(el.dataset.copy || '', el);
        return;
      case 'copy-code': {
        e.preventDefault();
        const target = document.getElementById(el.dataset.target || '');
        copyText(target ? target.textContent : '', el);
        return;
      }
      case 'copy-origin':
        e.preventDefault();
        copyText(originUrl(), el);
        return;
      case 'copy-main-key':
        e.preventDefault();
        copyText(primaryKey(), el);
        return;
      case 'toggle-main-key':
        state.revealMainKey = !state.revealMainKey;
        render();
        return;
      case 'copy-access-key': {
        e.preventDefault();
        const k = state.keys.find((x) => x.id === el.dataset.id);
        copyText(k ? k.key : '', el);
        return;
      }
      case 'reveal-access-key': {
        const id = el.dataset.id;
        if (state.revealedKeys.has(id)) state.revealedKeys.delete(id);
        else state.revealedKeys.add(id);
        const k = state.keys.find((x) => x.id === id);
        const box = document.querySelector(`[data-key-value="${CSS.escape(id)}"]`);
        if (k && box) box.textContent = state.revealedKeys.has(id) ? k.key : maskKey(k.key);
        const revealed = state.revealedKeys.has(id);
        el.innerHTML = icon(revealed ? 'eyeOff' : 'eye', 15);
        el.title = revealed ? 'پنهان‌کردن' : 'نمایش';
        el.setAttribute('aria-label', revealed ? 'پنهان‌کردن کلید' : 'نمایش کلید');
        return;
      }
      case 'copy-admin-token':
        e.preventDefault();
        copyText(state.adminToken || '', el);
        return;
      case 'reveal-admin-token':
        state.revealAdminToken = !state.revealAdminToken;
        render();
        return;
      case 'load-admin-token':
        loadAdminToken();
        return;
      case 'toggle-input-password': {
        const target = document.getElementById(el.dataset.target || '');
        if (!target) return;
        const show = target.type === 'password';
        target.type = show ? 'text' : 'password';
        el.innerHTML = icon(show ? 'eyeOff' : 'eye', 16);
        el.setAttribute('aria-label', show ? 'پنهان‌کردن کلید' : 'نمایش کلید');
        return;
      }
      case 'open-provider-modal':
        openProviderModal(el.dataset.mode || 'create', el.dataset.id);
        return;
      case 'probe-provider':
        e.preventDefault();
        probeProvider();
        return;
      case 'refresh-provider-models':
        e.preventDefault();
        refreshProviderModels(el.dataset.id, el);
        return;
      case 'refresh-provider-billing':
        e.preventDefault();
        refreshProviderBilling(el.dataset.id, el);
        return;
      case 'open-key-modal':
        openKeyModal();
        return;
      case 'open-client-tab':
        goToClientTab(el.dataset.tab);
        return;
      case 'ask-delete-provider':
        askDeleteProvider(el.dataset.id);
        return;
      case 'ask-rotate-key':
        askRotateKey(el.dataset.id);
        return;
      case 'ask-delete-key':
        askDeleteKey(el.dataset.id);
        return;
      case 'ask-reset-stats':
        askResetStats();
        return;
      case 'confirm-modal':
        confirmModalAction();
        return;
      case 'select-client-tab':
        state.clientTab = el.dataset.tab || 'claude-desktop';
        render();
        return;
      case 'filter-models':
        state.modelsFilter = el.dataset.filter || 'all';
        render();
        return;
      case 'theme-toggle':
        toggleTheme();
        return;
      case 'refresh-data':
        refreshData(true);
        return;
      case 'logout':
        logout();
        return;
      default:
        return;
    }
  }

  function handleSubmit(e) {
    const form = e.target;
    if (!(form instanceof HTMLFormElement)) return;
    if (form.id === 'login-form') {
      e.preventDefault();
      handleLoginSubmit();
    } else if (form.id === 'provider-form') {
      e.preventDefault();
      submitProviderForm();
    } else if (form.id === 'settings-form') {
      e.preventDefault();
      submitSettings();
    } else if (form.id === 'key-add-form') {
      e.preventDefault();
      addKey();
    } else if (form.id === 'key-modal-form') {
      e.preventDefault();
      submitKeyModal();
    }
  }

  function handleChange(e) {
    const target = e.target;
    if (!(target instanceof HTMLElement)) return;
    if (target.dataset.action === 'toggle-provider') {
      toggleProvider(target.dataset.id, target);
    } else if (target.id === 'client-model-select') {
      state.clientModel = target.value;
      render();
    }
  }

  function handleInput(e) {
    const target = e.target;
    if (!(target instanceof HTMLElement)) return;
    if (target.id === 'models-search') {
      state.searchModels = target.value;
      renderModelsList();
    } else if (target.id === 'provider-models') {
      updateProviderModelsCount();
    }
  }

  function handleKeydown(e) {
    if (e.key === 'Escape' && state.modal) {
      if (state.modal.probing) return;
      closeModal();
    }
  }

  function bindEvents() {
    document.addEventListener('click', handleClick);
    document.addEventListener('submit', handleSubmit);
    document.addEventListener('change', handleChange);
    document.addEventListener('input', handleInput);
    document.addEventListener('keydown', handleKeydown);
    document.addEventListener('mousemove', handleChartMove);
    window.addEventListener('hashchange', () => {
      if (!state.overview) return;
      routeFromHash();
    });
    document.addEventListener('visibilitychange', () => {
      if (!document.hidden && state.overview && !state.modal) refreshData(false);
    });
  }

  // ---------- polling ----------
  function stopPolling() {
    if (state.timer) {
      window.clearInterval(state.timer);
      state.timer = null;
    }
  }

  function startPolling() {
    stopPolling();
    state.timer = window.setInterval(async () => {
      if (document.hidden || state.modal || !$('#login-screen').classList.contains('hidden')) return;
      if (state.page !== 'dashboard' && state.page !== 'models') return;
      try {
        await loadAll();
        renderChrome();
        const active = document.activeElement;
        if (state.page === 'models' && active && active.id === 'models-search') {
          renderModelsList();
          return;
        }
        if (state.page === 'models' && active && active.id === 'client-model-select') return;
        render();
      } catch (_) { /* polling errors are ignored; manual refresh shows them */ }
    }, 5000);
  }

  // ---------- boot ----------
  async function boot() {
    initTheme();
    bindEvents();
    const so = $('#side-origin');
    if (so) so.textContent = originUrl();
    let status = null;
    try {
      const res = await fetch('/api/auth/status', { credentials: 'same-origin', headers: { Accept: 'application/json' } });
      status = await res.json();
    } catch (_) {
      status = null;
    }
    if (!status) {
      const view = $('#view');
      if (view) view.innerHTML = `<div class="card">${emptyState('alert', 'ارتباط با سرویس برقرار نشد', 'AIGate در حال اجراست؟ صفحه را دوباره بارگذاری کنید یا در کنسول اجرای برنامه را بررسی کنید.')}</div>`;
      $('#shell').classList.remove('hidden');
      return;
    }
    state.auth = status;
    const sv = $('#side-version');
    if (sv) sv.textContent = `v${status.version || '1.0.0'}`;
    if (status.requires_login && !status.authenticated) {
      showLogin();
      return;
    }
    try {
      await loadAll();
      hideLogin();
      routeFromHash();
      startPolling();
    } catch (_) {
      showLogin();
    }
  }

  if (document.readyState === 'loading') {
    document.addEventListener('DOMContentLoaded', boot);
  } else {
    boot();
  }
})();
