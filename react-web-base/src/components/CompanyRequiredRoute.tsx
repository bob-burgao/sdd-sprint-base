import { Navigate } from "react-router-dom";
import { ReactNode } from "react";
import { useAuth } from "@/hooks/api/useAuth";
import { tokenStorage } from "@/lib/storage";

interface CompanyRequiredRouteProps {
  children: ReactNode;
}

/**
 * Gate para rotas que exigem um token com contexto de empresa (tenant_id preenchido).
 *
 * Fluxo:
 * 1. Não autenticado → /login
 * 2. Autenticado mas sem context-switch feito ainda → /select-company
 * 3. Com contexto de empresa → renderiza conteúdo
 */
export function CompanyRequiredRoute({ children }: CompanyRequiredRouteProps) {
  const { isAuthenticated, isLoading } = useAuth();

  if (isLoading) {
    return (
      <div className="min-h-screen flex items-center justify-center bg-background">
        <div className="text-center space-y-4">
          <div className="w-12 h-12 border-4 border-primary border-t-transparent rounded-full animate-spin mx-auto" />
          <p className="text-muted-foreground">Carregando...</p>
        </div>
      </div>
    );
  }

  if (!isAuthenticated) {
    return <Navigate to="/login" replace />;
  }

  if (!tokenStorage.hasCompanyContext()) {
    return <Navigate to="/select-company" replace />;
  }

  return <>{children}</>;
}
