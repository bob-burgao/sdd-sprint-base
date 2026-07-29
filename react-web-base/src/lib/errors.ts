import type { AxiosError } from "axios";
import type { ApiErrorEnvelope } from "@/types/api";

/** Extrai o status HTTP de um erro do Axios */
export const getErrorStatus = (error: unknown): number | undefined => {
  const axiosError = error as AxiosError;
  return axiosError?.response?.status;
};

/** Retorna true se o erro for de sessão expirada (401) */
export const isUnauthorizedError = (error: unknown): boolean =>
  getErrorStatus(error) === 401;

/** Retorna true se o erro for de permissão negada (403) */
export const isForbiddenError = (error: unknown): boolean =>
  getErrorStatus(error) === 403;

/** Retorna true para qualquer erro de acesso (401 ou 403) */
export const isAccessError = (error: unknown): boolean =>
  isUnauthorizedError(error) || isForbiddenError(error);

/** Extrai o envelope de erro `{ http_code, message, internal_code }` do iam-service */
export const getErrorEnvelope = (error: unknown): ApiErrorEnvelope | undefined => {
  const axiosError = error as AxiosError<ApiErrorEnvelope>;
  return axiosError?.response?.data;
};

/** Mensagem legível do erro (message do envelope do iam-service), com fallback */
export const getErrorMessage = (error: unknown, fallback: string): string =>
  getErrorEnvelope(error)?.message || fallback;

/** internal_code estável do envelope (ex: AUTH_021, AUTH_022) para lógica condicional */
export const getErrorInternalCode = (error: unknown): string | undefined =>
  getErrorEnvelope(error)?.internal_code;
