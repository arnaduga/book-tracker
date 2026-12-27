import { t, hasKey } from './i18n.js';

export class ApiError extends Error {
  constructor(status, message, code = '') {
    super(message);
    this.status = status;
    this.code = code;
  }
}

export async function api(method, path, body) {
  let res;
  try {
    res = await fetch(path, {
      method,
      // A Blob (image upload) is sent as is; anything else as JSON.
      headers: body === undefined ? {} : { 'Content-Type': body instanceof Blob ? body.type : 'application/json' },
      body: body === undefined || body instanceof Blob ? body : JSON.stringify(body),
      credentials: 'same-origin',
    });
  } catch {
    throw new ApiError(0, t('err.network'));
  }
  if (res.status === 204) return null;
  let data = null;
  try { data = await res.json(); } catch { /* non-JSON body */ }
  if (!res.ok) {
    const code = (data && data.code) || '';
    throw new ApiError(res.status, hasKey(`api.${code}`) ? t(`api.${code}`) : t('err.generic'), code);
  }
  return data;
}

// Downloads a file served by the API (admin backup): returns { blob, filename }. Errors are translated like api().
export async function download(path) {
  let res;
  try {
    res = await fetch(path, { credentials: 'same-origin' });
  } catch {
    throw new ApiError(0, t('err.network'));
  }
  if (!res.ok) {
    let code = '';
    try { code = (await res.json()).code || ''; } catch { /* non-JSON body */ }
    throw new ApiError(res.status, hasKey(`api.${code}`) ? t(`api.${code}`) : t('err.generic'), code);
  }
  const m = /filename="([^"]+)"/.exec(res.headers.get('Content-Disposition') || '');
  return { blob: await res.blob(), filename: m ? m[1] : 'book-tracker.db' };
}

export const get = (p) => api('GET', p);
export const post = (p, b) => api('POST', p, b);
export const put = (p, b) => api('PUT', p, b);
export const del = (p) => api('DELETE', p);
