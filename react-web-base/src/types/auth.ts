export interface LoginRequest {
  email: string;
  password: string;
}

export interface LoginResponse {
  token: string;
  expireAt: string;
}

export interface ContextSwitchResponse {
  token: string;
  refreshToken: string;
  expireAt: string;
}

export interface RefreshResponse {
  token: string;
  refreshToken: string;
  expireAt: string;
}
