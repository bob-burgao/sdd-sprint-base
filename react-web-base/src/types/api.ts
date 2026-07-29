export interface ApiError {
  message: string;
  code?: string;
  status?: number;
  details?: Record<string, unknown>;
}

export interface ApiResponse<T> {
  data: T;
  message?: string;
  success: boolean;
}

// Envelope de erro real do iam-service (todas as respostas de erro), ver
// docs/sdd/03-INTEGRACAO-IAM-SERVICE.md
export interface ApiErrorEnvelope {
  http_code: number;
  message: string;
  internal_code: string;
}
