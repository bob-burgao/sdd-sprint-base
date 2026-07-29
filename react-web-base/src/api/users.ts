import { apiClient } from './client';
import type { User } from '@/types/user';

export const usersApi = {
  /** GET /users/me — 401 se token ausente/inválido, 404 USER_008 se usuário sumiu. */
  me: (): Promise<User> => {
    return apiClient.get<User>('/v1/users/me');
  },
};
