const AUTH_KEYS = {
  access: 'tienda_access_token',
  refresh: 'tienda_refresh_token',
  user: 'tienda_user',
};

function getAccessToken() {
  return localStorage.getItem(AUTH_KEYS.access) || '';
}

function getRefreshToken() {
  return localStorage.getItem(AUTH_KEYS.refresh) || '';
}

function getUser() {
  const raw = localStorage.getItem(AUTH_KEYS.user);
  if (!raw) return null;
  try {
    return JSON.parse(raw);
  } catch {
    return null;
  }
}

function setAuth(data) {
  if (!data) return;
  if (data.access_token) localStorage.setItem(AUTH_KEYS.access, data.access_token);
  if (data.refresh_token) localStorage.setItem(AUTH_KEYS.refresh, data.refresh_token);
  if (data.user) localStorage.setItem(AUTH_KEYS.user, JSON.stringify(data.user));
  updateNavUser();
}

function clearAuth() {
  localStorage.removeItem(AUTH_KEYS.access);
  localStorage.removeItem(AUTH_KEYS.refresh);
  localStorage.removeItem(AUTH_KEYS.user);
  updateNavUser();
}

let refrescoEnCurso = null;

async function refreshAccessToken() {
  if (refrescoEnCurso) {
    return refrescoEnCurso;
  }

  const refreshToken = getRefreshToken();
  if (!refreshToken) return false;

  refrescoEnCurso = (async () => {
    try {
      const res = await fetch('/api/v1/auth/refresh', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ refresh_token: refreshToken }),
      });
      if (!res.ok) {
        clearAuth();
        return false;
      }
      const data = await res.json();
      setAuth(data);
      return true;
    } catch {
      return false;
    } finally {
      refrescoEnCurso = null;
    }
  })();

  return refrescoEnCurso;
}

async function authFetch(url, opts = {}) {
  const makeRequest = () => {
    const headers = new Headers(opts.headers || {});
    const token = getAccessToken();
    if (token) {
      headers.set('Authorization', `Bearer ${token}`);
    }
    if (opts.body && !headers.has('Content-Type')) {
      headers.set('Content-Type', 'application/json');
    }
    return fetch(url, { ...opts, headers });
  };

  let res = await makeRequest();
  if (res.status === 401 && getRefreshToken()) {
    const refreshed = await refreshAccessToken();
    if (refreshed) {
      res = await makeRequest();
    }
  }
  return res;
}

async function logoutUser() {
  const token = getAccessToken();
  const refreshToken = getRefreshToken();
  if (token) {
    try {
      await authFetch('/api/v1/auth/logout', {
        method: 'POST',
        body: JSON.stringify({ refresh_token: refreshToken }),
      });
    } catch {
      // Si falla la red igual limpiamos la sesion local
    }
  }
  clearAuth();
  window.location.href = '/login';
}

function updateNavUser() {
  const navUser = document.getElementById('nav-user');
  const logoutBtn = document.getElementById('btn-logout');
  const guestLinks = document.getElementById('nav-guest');
  const adminLink = document.getElementById('nav-admin-link');
  const user = getUser();

  if (!navUser) return;

  if (user) {
    navUser.textContent = `${user.name} (${user.role})`;
    navUser.classList.remove('hidden');
    if (logoutBtn) logoutBtn.classList.remove('hidden');
    if (guestLinks) guestLinks.classList.add('hidden');
    if (adminLink) {
      if (user.role === 'admin') {
        adminLink.classList.remove('hidden');
      } else {
        adminLink.classList.add('hidden');
      }
    }
  } else {
    navUser.textContent = '';
    navUser.classList.add('hidden');
    if (logoutBtn) logoutBtn.classList.add('hidden');
    if (guestLinks) guestLinks.classList.remove('hidden');
    if (adminLink) adminLink.classList.add('hidden');
  }
}

document.addEventListener('DOMContentLoaded', () => {
  updateNavUser();
  const logoutBtn = document.getElementById('btn-logout');
  if (logoutBtn) {
    logoutBtn.addEventListener('click', logoutUser);
  }
});
