// Frontend sederhana tanpa framework: routing pakai hash (#/login, #/profile, dst).

const app = document.getElementById('app');
const nav = document.getElementById('nav');
let me = null; // data user yang sedang login

async function api(path, options = {}) {
  const res = await fetch('/api' + path, {
    method: options.method || 'GET',
    headers: options.body ? { 'Content-Type': 'application/json' } : {},
    body: options.body ? JSON.stringify(options.body) : undefined,
    credentials: 'same-origin',
  });
  let data = null;
  try { data = await res.json(); } catch (e) { /* body kosong */ }
  if (!res.ok) {
    const err = new Error((data && data.error) || 'Terjadi kesalahan');
    err.status = res.status;
    throw err;
  }
  return data;
}

function esc(s) {
  const d = document.createElement('div');
  d.textContent = s == null ? '' : String(s);
  return d.innerHTML;
}

function toast(msg) {
  const t = document.getElementById('toast');
  t.textContent = msg;
  t.classList.add('show');
  setTimeout(() => t.classList.remove('show'), 2500);
}

function fmtDate(iso) {
  return new Date(iso).toLocaleString('id-ID', { dateStyle: 'medium', timeStyle: 'short' });
}

function go(hash) {
  if (location.hash === hash) render(); else location.hash = hash;
}

async function loadMe() {
  try {
    me = await api('/profile');
  } catch (e) {
    me = null;
  }
}

function renderNav() {
  if (!me) {
    nav.innerHTML = '<a href="#/login">Masuk</a><a href="#/register">Daftar</a>';
    return;
  }
  let html = '<a href="#/profile">Profil</a>';
  if (me.role === 'admin') html += '<a href="#/users">Pengguna</a>';
  html += '<button id="logout-btn">Keluar</button>';
  nav.innerHTML = html;
  document.getElementById('logout-btn').onclick = async () => {
    try { await api('/auth/logout', { method: 'POST' }); } catch (e) { /* abaikan */ }
    me = null;
    toast('Anda sudah keluar');
    go('#/login');
  };
}

// ---------- halaman ----------

function viewRegister() {
  app.innerHTML = `
    <div class="card narrow">
      <h1>Buat akun</h1>
      <p class="sub">Daftar untuk memakai aplikasi internal tim.</p>
      <form id="form" novalidate>
        <label>Email<input name="email" type="email" autocomplete="email" required></label>
        <label>Username<input name="username" autocomplete="username" required></label>
        <label>Kata sandi (min. 8 karakter)<input name="password" type="password" autocomplete="new-password" required></label>
        <p class="error" id="err"></p>
        <button class="btn full" type="submit">Daftar</button>
      </form>
      <p class="alt">Sudah punya akun? <a href="#/login">Masuk</a></p>
    </div>`;

  const form = document.getElementById('form');
  form.onsubmit = async (e) => {
    e.preventDefault();
    const err = document.getElementById('err');
    const btn = form.querySelector('button');
    err.textContent = '';
    btn.disabled = true;
    try {
      await api('/auth/register', {
        method: 'POST',
        body: {
          email: form.email.value,
          username: form.username.value,
          password: form.password.value,
        },
      });
      toast('Pendaftaran berhasil, silakan masuk');
      go('#/login');
    } catch (ex) {
      err.textContent = ex.message;
    } finally {
      btn.disabled = false;
    }
  };
}

function viewLogin() {
  app.innerHTML = `
    <div class="card narrow">
      <h1>Masuk</h1>
      <p class="sub">Pakai email atau username Anda.</p>
      <form id="form" novalidate>
        <label>Email atau username<input name="identifier" autocomplete="username" required></label>
        <label>Kata sandi<input name="password" type="password" autocomplete="current-password" required></label>
        <p class="error" id="err"></p>
        <button class="btn full" type="submit">Masuk</button>
      </form>
      <p class="alt">Belum punya akun? <a href="#/register">Daftar</a></p>
    </div>`;

  const form = document.getElementById('form');
  form.onsubmit = async (e) => {
    e.preventDefault();
    const err = document.getElementById('err');
    const btn = form.querySelector('button');
    err.textContent = '';
    btn.disabled = true;
    try {
      await api('/auth/login', {
        method: 'POST',
        body: { identifier: form.identifier.value, password: form.password.value },
      });
      await loadMe();
      go('#/profile');
    } catch (ex) {
      err.textContent = ex.message;
    } finally {
      btn.disabled = false;
    }
  };
}

function viewProfile() {
  app.innerHTML = `
    <div class="card">
      <h1>Profil saya</h1>
      <p class="sub">Data akun Anda.</p>
      <dl>
        <dt>Username</dt><dd>${esc(me.username)}</dd>
        <dt>Email</dt><dd>${esc(me.email)}</dd>
        <dt>Peran</dt><dd><span class="badge ${me.role === 'admin' ? 'admin' : ''}">${esc(me.role)}</span></dd>
        <dt>Terdaftar sejak</dt><dd>${esc(fmtDate(me.created_at))}</dd>
        <dt>Sesi aktif</dt><dd>${esc(me.active_sessions)} dari 2</dd>
      </dl>
    </div>`;
}

async function viewUsers() {
  app.innerHTML = '<div class="card"><h1>Daftar pengguna</h1><p class="sub">Memuat...</p></div>';
  let users;
  try {
    users = await api('/admin/users');
  } catch (ex) {
    app.innerHTML = `<div class="card"><h1>Daftar pengguna</h1><p class="error">${esc(ex.message)}</p></div>`;
    return;
  }

  const rows = users.map((u) => `
    <tr>
      <td>${esc(u.id)}</td>
      <td>${esc(u.username)}</td>
      <td>${esc(u.email)}</td>
      <td><span class="badge ${u.role === 'admin' ? 'admin' : ''}">${esc(u.role)}</span></td>
      <td>${esc(u.active_sessions)}</td>
      <td><button class="btn danger small" data-id="${esc(u.id)}" data-name="${esc(u.username)}" ${u.active_sessions === 0 ? 'disabled' : ''}>Paksa keluar</button></td>
    </tr>`).join('');

  app.innerHTML = `
    <div class="card">
      <h1>Daftar pengguna</h1>
      <p class="sub">${users.length} akun terdaftar.</p>
      <div class="table-wrap">
        <table>
          <thead><tr><th>ID</th><th>Username</th><th>Email</th><th>Peran</th><th>Sesi</th><th></th></tr></thead>
          <tbody>${rows}</tbody>
        </table>
      </div>
    </div>`;

  app.querySelectorAll('button[data-id]').forEach((btn) => {
    btn.onclick = async () => {
      if (!confirm(`Keluarkan ${btn.dataset.name} dari semua perangkat?`)) return;
      try {
        await api(`/admin/users/${btn.dataset.id}/force-logout`, { method: 'POST' });
        toast(`${btn.dataset.name} sudah dikeluarkan`);
        viewUsers();
      } catch (ex) {
        toast(ex.message);
      }
    };
  });
}

// ---------- router ----------

async function render() {
  await loadMe();
  renderNav();

  const route = location.hash.replace(/^#/, '') || '/';

  if (route === '/register' || route === '/login') {
    if (me) return go('#/profile');
    return route === '/login' ? viewLogin() : viewRegister();
  }
  if (!me) return go('#/login');

  if (route === '/users') {
    if (me.role !== 'admin') return go('#/profile');
    return viewUsers();
  }
  if (route !== '/profile') return go('#/profile');
  viewProfile();
}

window.addEventListener('hashchange', render);
render();
