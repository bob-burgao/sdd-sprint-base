import axios, { AxiosInstance, AxiosRequestConfig, AxiosError } from 'axios';
import { tokenStorage } from '@/lib/storage';

export const API_BASE_URL = import.meta.env.DEV
  ? '/api'  // Usa proxy do nginx em desenvolvimento
  : import.meta.env.VITE_API_URL || 'https://api.production.com';

class ApiClient {
  private client: AxiosInstance;
  private isRefreshing = false;
  private failedQueue: Array<{
    resolve: (value?: unknown) => void;
    reject: (reason?: unknown) => void;
  }> = [];

  constructor() {
    this.client = axios.create({
      baseURL: API_BASE_URL,
      headers: {
        'Content-Type': 'application/json',
      },
      timeout: 30000,
    });

    this.setupInterceptors();
  }

  private processQueue(error: Error | null = null) {
    this.failedQueue.forEach((promise) => {
      if (error) {
        promise.reject(error);
      } else {
        promise.resolve();
      }
    });

    this.failedQueue = [];
  }

  private setupInterceptors() {
    // Request interceptor — só Authorization: Bearer <token>. O iam-service não tem
    // header de tenant: o contexto de empresa vive dentro do JWT.
    this.client.interceptors.request.use(
      (config) => {
        const token = tokenStorage.getToken();

        if (token) {
          config.headers.Authorization = `Bearer ${token}`;
        }

        return config;
      },
      (error) => Promise.reject(error)
    );

    // Response interceptor — 401 dispara POST /auth/refresh com { refreshToken },
    // resposta { token, refreshToken, expireAt } (rotação: refreshToken antigo é consumido).
    this.client.interceptors.response.use(
      (response) => response,
      async (error: AxiosError) => {
        const originalRequest = error.config as AxiosRequestConfig & { _retry?: boolean };

        // 401 em /auth/login (ex: credenciais erradas) e /auth/refresh (ex: token expirado/consumido)
        // não são "sessão válida que expirou" — são respostas normais de erro dessas próprias
        // rotas, então não disparam refresh nem hard redirect: o chamador (useAuth) trata o erro.
        if (
          error.response?.status === 401 &&
          (originalRequest.url?.includes('/auth/login') ||
            originalRequest.url?.includes('/auth/refresh'))
        ) {
          return Promise.reject(error);
        }

        // Qualquer outro 401 (rota de negócio) tenta refresh transparente
        if (error.response?.status === 401 && !originalRequest._retry) {
          if (this.isRefreshing) {
            // Se já está fazendo refresh, adiciona à fila
            return new Promise((resolve, reject) => {
              this.failedQueue.push({ resolve, reject });
            })
              .then(() => {
                return this.client(originalRequest);
              })
              .catch((err) => {
                return Promise.reject(err);
              });
          }

          originalRequest._retry = true;
          this.isRefreshing = true;

          const refreshToken = tokenStorage.getRefreshToken();

          if (!refreshToken) {
            tokenStorage.clearAll();
            window.location.href = '/login';
            return Promise.reject(error);
          }

          try {
            const response = await this.client.post('/v1/auth/refresh', {
              refreshToken,
            });

            const { token, refreshToken: newRefreshToken, expireAt } = response.data;

            tokenStorage.setToken(token, expireAt);
            tokenStorage.setRefreshToken(newRefreshToken);

            this.processQueue(null);

            return this.client(originalRequest);
          } catch (refreshError) {
            // 401 AUTH_034 (ou qualquer falha de refresh) — sessão expirada, refazer login
            this.processQueue(refreshError as Error);
            tokenStorage.clearAll();
            window.location.href = '/login';
            return Promise.reject(refreshError);
          } finally {
            this.isRefreshing = false;
          }
        }

        return Promise.reject(error);
      }
    );
  }

  async get<T>(url: string, config?: AxiosRequestConfig): Promise<T> {
    const response = await this.client.get<T>(url, config);
    return response.data;
  }

  async post<T>(url: string, data?: unknown, config?: AxiosRequestConfig): Promise<T> {
    const response = await this.client.post<T>(url, data, config);
    return response.data;
  }

  async put<T>(url: string, data?: unknown, config?: AxiosRequestConfig): Promise<T> {
    const response = await this.client.put<T>(url, data, config);
    return response.data;
  }

  async patch<T>(url: string, data?: unknown, config?: AxiosRequestConfig): Promise<T> {
    const response = await this.client.patch<T>(url, data, config);
    return response.data;
  }

  async delete<T>(url: string, config?: AxiosRequestConfig): Promise<T> {
    const response = await this.client.delete<T>(url, config);
    return response.data;
  }
}

export const apiClient = new ApiClient();
