import { apiClient } from './client';
import type { Company, CompanyModule, CompanyPaginatedResponse } from '@/types/company';

export const companiesApi = {
  /** Global Admin — GET /companies/paginated, já existe no iam-service (RequireGlobalAdmin()). Aceita `search` (contains, case-insensitive, corporate_name ou trade_name). */
  listPaginated: (params?: { page?: number; size?: number; search?: string }): Promise<CompanyPaginatedResponse> => {
    return apiClient.get<CompanyPaginatedResponse>('/v1/companies/paginated', { params });
  },

  /**
   * GET /users/me/companies — endpoint único paginado/filtrável para os dois papéis
   * (ver docs/sdd/features/my-companies-role-signal.md). Global Admin recebe o mesmo
   * dataset paginado de listPaginated; usuário comum recebe só as empresas com vínculo
   * ativo. O servidor decide o dataset por papel, sem fallback por 403 no cliente.
   */
  listMyCompanies: (params?: { page?: number; size?: number; search?: string }): Promise<CompanyPaginatedResponse> => {
    return apiClient.get<CompanyPaginatedResponse>('/v1/users/me/companies', { params });
  },

  /** GET /companies/me — empresa do contexto atual (tenant_id do token). 400 COMPANY_040 se o token não tem tenant_id, 404 COMPANY_041. */
  getMe: (): Promise<Company> => {
    return apiClient.get<Company>('/v1/companies/me');
  },

  /** GET /companies/me/modules — módulos ativos assinados pela empresa do contexto atual. */
  getModules: (): Promise<CompanyModule[]> => {
    return apiClient.get<CompanyModule[]>('/v1/companies/me/modules');
  },
};
