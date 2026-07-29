import { keepPreviousData, useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { useNavigate } from 'react-router-dom';
import { authApi } from '@/api/auth';
import { companiesApi } from '@/api/companies';
import { tokenStorage } from '@/lib/storage';
import { toast } from '@/hooks/use-toast';
import { getErrorMessage } from '@/lib/errors';

/** Chama context-switch de verdade e grava o token completo (tenant_id + permissions). */
export const useContextSwitch = () => {
  const navigate = useNavigate();
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (companyId: string) => authApi.contextSwitch(companyId),
    onSuccess: (data, companyId) => {
      tokenStorage.setToken(data.token, data.expireAt);
      tokenStorage.setRefreshToken(data.refreshToken);
      tokenStorage.setSelectedCompanyId(companyId);
      queryClient.clear();
      navigate('/');
    },
    onError: (error: unknown) => {
      // AUTH_020 (company_id ausente), AUTH_021 (empresa não existe), AUTH_022 (sem vínculo)
      toast({
        title: 'Não foi possível selecionar a empresa',
        description: getErrorMessage(error, 'Tente novamente em instantes.'),
        variant: 'destructive',
      });
    },
  });
};

export interface UseCompanySelectionParams {
  page: number;
  size: number;
  search?: string;
}

/**
 * GET /users/me/companies resolve os dois papéis (Global Admin e usuário comum) no
 * próprio servidor — ver docs/sdd/features/my-companies-role-signal.md. Uma única
 * query paginada/filtrável, sem fallback por 403.
 */
export const useCompanySelection = ({ page, size, search }: UseCompanySelectionParams) => {
  return useQuery({
    queryKey: ['companies', 'mine', { page, size, search: search || undefined }],
    queryFn: () => companiesApi.listMyCompanies({ page, size, search: search || undefined }),
    enabled: tokenStorage.isTokenValid(),
    placeholderData: keepPreviousData,
  });
};

/** GET /companies/me — empresa do contexto atual (tenant_id do token). */
export const useMyCompany = () => {
  return useQuery({
    queryKey: ['companies', 'me'],
    queryFn: () => companiesApi.getMe(),
    enabled: tokenStorage.isTokenValid(),
  });
};

/** GET /companies/me/modules — módulos ativos assinados pela empresa do contexto atual. */
export const useMyModules = () => {
  return useQuery({
    queryKey: ['companies', 'me', 'modules'],
    queryFn: () => companiesApi.getModules(),
    enabled: tokenStorage.isTokenValid(),
  });
};
