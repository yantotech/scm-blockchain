// ─── Auth Helpers ────────────────────────────────────────────
function getToken() { return localStorage.getItem('token'); }
function getRole() { return localStorage.getItem('role'); }
function getUsername() { return localStorage.getItem('username'); }

function logout() {
  localStorage.clear();
  window.location.href = '/';
}

/** Cek apakah pengguna sudah login dan memiliki role yang benar */
function requireAuth(expectedRole) {
  const token = getToken();
  if (!token) { window.location.href = '/login'; return false; }
  if (expectedRole && getRole() !== expectedRole) {
    alert('Akses ditolak. Halaman ini hanya untuk: ' + expectedRole);
    const role = getRole();
    if (role === 'PRODUCER') window.location.href = '/dashboard';
    else if (role === 'DISTRIBUTOR') window.location.href = '/scan';
    else window.location.href = '/';
    return false;
  }
  return true;
}

/** Render header navigasi secara dinamis berdasarkan role */
function renderNav() {
  const navEl = document.getElementById('main-nav');
  const headerRight = document.getElementById('header-right');
  if (!navEl) return;

  const role = getRole();
  const token = getToken();
  const currentPath = window.location.pathname;

  let navLinks = '';
  if (token && role === 'PRODUCER') {
    navLinks = `
      <a href="/dashboard" class="${(currentPath === '/dashboard' || currentPath === '/') ? 'active' : ''}"><span>Dashboard</span></a>
      <a href="/register"  class="${currentPath === '/register' ? 'active' : ''}"><span>Daftarkan Produk</span></a>
      <a href="/users"     class="${currentPath === '/users' ? 'active' : ''}"><span>Kelola Distributor</span></a>
      <a href="/timeline"  class="${currentPath === '/timeline' ? 'active' : ''}"><span>Lacak Produk</span></a>`;
  } else if (token && role === 'DISTRIBUTOR') {
    navLinks = `
      <a href="/dashboard" class="${(currentPath === '/dashboard' || currentPath === '/') ? 'active' : ''}"><span>Dashboard</span></a>
      <a href="/scan"     class="${currentPath === '/scan' ? 'active' : ''}"><span>Scan QR</span></a>
      <a href="/timeline" class="${currentPath === '/timeline' ? 'active' : ''}"><span>Lacak Produk</span></a>`;
  } else {
    navLinks = `
      <a href="/dashboard" class="${(currentPath === '/dashboard' || currentPath === '/') ? 'active' : ''}"><span>Dashboard</span></a>
      <a href="/timeline" class="${currentPath === '/timeline' ? 'active' : ''}"><span>Lacak Produk</span></a>`;
  }
  navEl.innerHTML = navLinks;

  if (headerRight) {
    if (token) {
      headerRight.innerHTML = `
        <span class="header-username">${getUsername()} <span style="opacity:0.65;font-size:0.7rem">(${role})</span></span>
        <button class="btn-logout" onclick="logout()">Keluar</button>`;
    } else {
      headerRight.innerHTML = `
        <a href="/login" class="btn-logout" style="text-decoration:none">Masuk ke Sistem</a>`;
    }
  }
}

// ─── API Fetch Wrapper ────────────────────────────────────────
async function apiFetch(endpoint, options = {}) {
  const res = await fetch(endpoint, {
    headers: {
      'Content-Type': 'application/json',
      ...(getToken() ? { 'Authorization': 'Bearer ' + getToken() } : {}),
      ...options.headers,
    },
    ...options,
  });
  const text = await res.text();
  if (!text) throw new Error('Server tidak mengembalikan data (respons kosong)');
  const data = JSON.parse(text);
  if (!res.ok) throw new Error(data.error || data.message || 'Terjadi kesalahan pada server');
  return data;
}

// ─── Device ID (Browser Fingerprint) ─────────────────────────
async function getDeviceId() {
  const components = [
    navigator.userAgent,
    navigator.language,
    screen.width + 'x' + screen.height,
    screen.colorDepth,
    new Date().getTimezoneOffset(),
    navigator.hardwareConcurrency ?? '',
    navigator.platform ?? '',
  ].join('|');
  const buf = await crypto.subtle.digest('SHA-256', new TextEncoder().encode(components));
  return Array.from(new Uint8Array(buf)).map(b => b.toString(16).padStart(2, '0')).join('');
}
const getDeviceID = getDeviceId; // Alias untuk mencegah error sensitivitas huruf (case-sensitivity)

// ─── GPS ──────────────────────────────────────────────────────
function getCurrentPosition() {
  return new Promise((resolve, reject) => {
    if (!navigator.geolocation) {
      reject(new Error('Geolokasi tidak didukung oleh browser ini'));
      return;
    }
    navigator.geolocation.getCurrentPosition(
      pos => resolve({ latitude: pos.coords.latitude, longitude: pos.coords.longitude }),
      err => reject(new Error('Gagal mendapatkan lokasi: ' + err.message)),
      { enableHighAccuracy: true, timeout: 10000 }
    );
  });
}

// ─── UI Helpers ───────────────────────────────────────────────
function showAlert(containerId, message, type = 'error') {
  const el = document.getElementById(containerId);
  if (!el) return;
  const icons = { error: 'Error:', success: 'Sukses:', info: 'Info:', warning: 'Peringatan:' };
  el.innerHTML = `<div class="alert alert-${type}">${icons[type] || ''} ${message}</div>`;
}

function clearAlert(containerId) {
  const el = document.getElementById(containerId);
  if (el) el.innerHTML = '';
}

function setLoading(btnId, isLoading, loadingText = 'Memproses...') {
  const btn = document.getElementById(btnId);
  if (!btn) return;
  btn.disabled = isLoading;
  if (isLoading) {
    btn._originalText = btn.innerHTML;
    btn.innerHTML = `<span class="spinner"></span> ${loadingText}`;
  } else {
    btn.innerHTML = btn._originalText || btn.innerHTML;
  }
}
