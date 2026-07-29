// GET /v1/users/me — ver docs/sdd/03-INTEGRACAO-IAM-SERVICE.md
export interface User {
  id: string;
  name: string;
  email: string;
  created_at: string;
  is_global_admin: boolean;
}
