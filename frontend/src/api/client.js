/**
 * API client for zifiti Go backend (replaces ZFSHIP_CGI + act= query).
 * Ref: DMM_PROD front API patterns, zfship act= routes.
 */

const API_BASE = '/api';

async function request(path, options = {}) {
  const url = `${API_BASE}${path}`;
  const res = await fetch(url, {
    ...options,
    headers: {
      'Content-Type': 'application/json',
      ...options.headers,
    },
    credentials: 'include',
  });
  if (!res.ok) {
    const err = await res.json().catch(() => ({ error: res.statusText }));
    throw new Error(err.error || err.message || res.statusText);
  }
  return res.json();
}

export const api = {
  auth: {
    login(username, password) {
      return request('/auth/login', {
        method: 'POST',
        body: JSON.stringify({ username, password }),
      });
    },
    logout() {
      return request('/auth/logout', { method: 'POST' });
    },
  },
  greet() {
    return request('/greet');
  },
  priceLab(params) {
    const q = new URLSearchParams(params).toString();
    return request(`/act/priceLab?${q}`);
  },
};

export default api;
