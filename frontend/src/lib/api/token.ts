// JWT storage for the real (httpApi) backend. Persisted so a page reload keeps
// the session. No-op cost for the mock, which never sets a token.
const KEY = "hrms_token";

export const getToken = (): string | null => localStorage.getItem(KEY);
export const setToken = (t: string): void => localStorage.setItem(KEY, t);
export const clearToken = (): void => localStorage.removeItem(KEY);
