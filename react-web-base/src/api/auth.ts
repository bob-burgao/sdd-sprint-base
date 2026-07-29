import { apiClient } from './client';
import type {
  LoginRequest,
  LoginResponse,
  ContextSwitchResponse,
  RefreshResponse,
} from '@/types/auth';

export const authApi = {
  login: (credentials: LoginRequest): Promise<LoginResponse> => {
    return apiClient.post<LoginResponse>('/v1/auth/login', credentials);
  },

  contextSwitch: (companyId: string): Promise<ContextSwitchResponse> => {
    return apiClient.post<ContextSwitchResponse>('/v1/auth/context-switch', {
      company_id: companyId,
    });
  },

  refresh: (refreshToken: string): Promise<RefreshResponse> => {
    return apiClient.post<RefreshResponse>('/v1/auth/refresh', { refreshToken });
  },
};
