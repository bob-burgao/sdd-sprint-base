// Shape resumido usado pela tela de Seleção de Empresa (Global Admin e usuário comum).
// GET /companies/me (Dashboard) tem campos adicionais (id_company_parent, tax_id, etc.) —
// fora de escopo desta rodada, ver docs/sdd/03-INTEGRACAO-IAM-SERVICE.md.
export interface CompanyListItem {
  id: string;
  corporate_name: string;
  trade_name: string | null;
  status: string;
}

// Envelope de paginação real do iam-service (sem campo `limit`).
export interface CompanyPaginatedResponse {
  page: number;
  size: number;
  totalPages: number;
  totalItems: number;
  data: CompanyListItem[];
}

// GET /companies/me (Dashboard) — shape completo da empresa do contexto atual (tenant_id
// do token). Ver docs/sdd/03-INTEGRACAO-IAM-SERVICE.md.
export interface Company {
  id: string;
  id_company_parent: string | null;
  corporate_name: string;
  trade_name: string | null;
  tax_id: string;
  status: string;
  created_at: string;
  updated_at: string;
}

// GET /companies/me/modules — módulos ativos assinados pela empresa.
export interface CompanyModule {
  id: string;
  name: string;
  code: string;
  status: string;
  starts_at: string;
  expires_at: string | null;
}
