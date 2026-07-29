// Esquema de chaves do FrontBase para o iam-service — ver
// docs/sdd/03-INTEGRACAO-IAM-SERVICE.md § localStorage.
const AUTH_TOKEN_KEY = 'authToken';
const AUTH_TOKEN_EXPIRE_AT_KEY = 'authTokenExpireAt';
const REFRESH_TOKEN_KEY = 'refreshToken';
const SELECTED_COMPANY_ID_KEY = 'selectedCompanyId';
const USER_KEY = 'user';

export interface StoredUser {
  id: string;
  name: string;
  email: string;
  is_global_admin: boolean;
}

export const tokenStorage = {
  getToken(): string | null {
    return localStorage.getItem(AUTH_TOKEN_KEY);
  },

  getTokenExpireAt(): string | null {
    return localStorage.getItem(AUTH_TOKEN_EXPIRE_AT_KEY);
  },

  setToken(token: string, expireAt: string): void {
    localStorage.setItem(AUTH_TOKEN_KEY, token);
    localStorage.setItem(AUTH_TOKEN_EXPIRE_AT_KEY, expireAt);
  },

  getRefreshToken(): string | null {
    return localStorage.getItem(REFRESH_TOKEN_KEY);
  },

  setRefreshToken(refreshToken: string): void {
    localStorage.setItem(REFRESH_TOKEN_KEY, refreshToken);
  },

  /**
   * Espelha o `tenant_id` do token atual — só existe depois de um context-switch
   * bem-sucedido. Único sinal client-side de que o token tem contexto de empresa
   * (o cliente não decodifica o JWT).
   */
  getSelectedCompanyId(): string | null {
    return localStorage.getItem(SELECTED_COMPANY_ID_KEY);
  },

  setSelectedCompanyId(companyId: string): void {
    localStorage.setItem(SELECTED_COMPANY_ID_KEY, companyId);
  },

  hasCompanyContext(): boolean {
    return !!this.getSelectedCompanyId();
  },

  getUser(): StoredUser | null {
    const raw = localStorage.getItem(USER_KEY);
    return raw ? (JSON.parse(raw) as StoredUser) : null;
  },

  setUser(user: StoredUser): void {
    localStorage.setItem(USER_KEY, JSON.stringify(user));
  },

  isTokenValid(): boolean {
    const token = this.getToken();
    const expireAt = this.getTokenExpireAt();

    if (!token || !expireAt) {
      return false;
    }

    const expiresAtMs = new Date(expireAt).getTime();
    // Considera válido se ainda tem pelo menos 30 segundos antes de expirar
    return Date.now() < expiresAtMs - 30_000;
  },

  clearAll(): void {
    localStorage.removeItem(AUTH_TOKEN_KEY);
    localStorage.removeItem(AUTH_TOKEN_EXPIRE_AT_KEY);
    localStorage.removeItem(REFRESH_TOKEN_KEY);
    localStorage.removeItem(SELECTED_COMPANY_ID_KEY);
    localStorage.removeItem(USER_KEY);
  },
};
