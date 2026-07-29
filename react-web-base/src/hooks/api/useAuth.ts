import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { useNavigate } from 'react-router-dom';
import { authApi } from '@/api/auth';
import { usersApi } from '@/api/users';
import { tokenStorage } from '@/lib/storage';
import type { LoginRequest } from '@/types/auth';
import { toast } from '@/hooks/use-toast';
import { getErrorMessage } from '@/lib/errors';

/**
 * Login devolve só um token de IDENTIDADE (sem tenant_id/permissions) — por isso
 * navega sempre para /select-company, nunca direto para o dashboard.
 * Ver docs/sdd/03-INTEGRACAO-IAM-SERVICE.md.
 */
export const useAuth = () => {
  const queryClient = useQueryClient();
  const navigate = useNavigate();

  const loginMutation = useMutation({
    mutationFn: (credentials: LoginRequest) => authApi.login(credentials),
    onSuccess: (data) => {
      tokenStorage.setToken(data.token, data.expireAt);
      navigate('/select-company');
    },
    onError: (error: unknown) => {
      toast({
        title: 'Erro ao fazer login',
        description: getErrorMessage(error, 'Verifique suas credenciais e tente novamente.'),
        variant: 'destructive',
      });
    },
  });

  const logout = () => {
    // Não há endpoint de logout confirmado no contrato — limpeza é só client-side.
    tokenStorage.clearAll();
    queryClient.clear();
    navigate('/login');
  };

  return {
    login: (credentials: LoginRequest) => loginMutation.mutate(credentials),
    isLoading: loginMutation.isPending,
    isAuthenticated: tokenStorage.isTokenValid(),
    logout,
  };
};

/** GET /users/me — dados do usuário logado (nome, email, is_global_admin). */
export const useMe = () => {
  return useQuery({
    queryKey: ['users', 'me'],
    queryFn: () => usersApi.me(),
    enabled: tokenStorage.isTokenValid(),
  });
};
