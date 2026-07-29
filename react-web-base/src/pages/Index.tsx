import { motion } from "framer-motion";
import { AlertCircle, Boxes, Building2 } from "lucide-react";
import { AppLayout } from "@/components/AppLayout";
import { Alert, AlertDescription, AlertTitle } from "@/components/ui/alert";
import { Skeleton } from "@/components/ui/skeleton";
import { useMe } from "@/hooks/api/useAuth";
import { useMyCompany, useMyModules } from "@/hooks/api/useCompany";
import { getErrorMessage } from "@/lib/errors";

const Dashboard = () => {
  const meQuery = useMe();
  const companyQuery = useMyCompany();
  const modulesQuery = useMyModules();

  const company = companyQuery.data;
  const modules = modulesQuery.data ?? [];

  return (
    <AppLayout>
      <motion.div initial={{ opacity: 0 }} animate={{ opacity: 1 }} className="space-y-6">
        <div>
          {meQuery.isLoading ? (
            <Skeleton className="h-9 w-64" />
          ) : meQuery.isError ? (
            <h1 className="text-3xl font-display font-bold">Olá</h1>
          ) : (
            <h1 className="text-3xl font-display font-bold">Olá, {meQuery.data.name}</h1>
          )}

          <div className="flex items-center gap-2 text-muted-foreground text-sm mt-1">
            <Building2 className="w-4 h-4 shrink-0" />
            {companyQuery.isLoading ? (
              <Skeleton className="h-4 w-40" />
            ) : companyQuery.isError ? (
              <span>Não foi possível carregar a empresa</span>
            ) : (
              <span>{company.trade_name || company.corporate_name}</span>
            )}
          </div>
        </div>

        {meQuery.isError && (
          <Alert variant="destructive">
            <AlertCircle className="w-4 h-4" />
            <AlertTitle>Erro ao carregar usuário</AlertTitle>
            <AlertDescription>
              {getErrorMessage(meQuery.error, "Tente novamente em instantes.")}
            </AlertDescription>
          </Alert>
        )}

        {companyQuery.isError && (
          <Alert variant="destructive">
            <AlertCircle className="w-4 h-4" />
            <AlertTitle>Erro ao carregar empresa</AlertTitle>
            <AlertDescription>
              {getErrorMessage(companyQuery.error, "Tente novamente em instantes.")}
            </AlertDescription>
          </Alert>
        )}

        <div>
          <h2 className="font-display font-semibold mb-4">Módulos</h2>

          {modulesQuery.isLoading ? (
            <div className="grid grid-cols-2 md:grid-cols-3 lg:grid-cols-4 gap-4">
              {Array.from({ length: 4 }).map((_, i) => (
                <Skeleton key={i} className="h-24 rounded-xl" />
              ))}
            </div>
          ) : modulesQuery.isError ? (
            <Alert variant="destructive">
              <AlertCircle className="w-4 h-4" />
              <AlertTitle>Erro ao carregar módulos</AlertTitle>
              <AlertDescription>
                {getErrorMessage(modulesQuery.error, "Tente novamente em instantes.")}
              </AlertDescription>
            </Alert>
          ) : modules.length === 0 ? (
            <div className="p-5 rounded-xl bg-card border border-border text-sm text-muted-foreground">
              Nenhum módulo ativo para esta empresa.
            </div>
          ) : (
            <div className="grid grid-cols-2 md:grid-cols-3 lg:grid-cols-4 gap-4">
              {modules.map((module, i) => (
                <motion.div
                  key={module.id}
                  initial={{ opacity: 0, y: 20 }}
                  animate={{ opacity: 1, y: 0 }}
                  transition={{ delay: i * 0.05 }}
                  className="p-4 rounded-xl bg-card border border-border hover:border-primary/30 hover:shadow-md transition-all"
                >
                  <Boxes className="w-5 h-5 text-primary mb-2" />
                  <p className="text-sm font-medium">{module.name}</p>
                  <p className="text-xs text-muted-foreground">{module.code}</p>
                </motion.div>
              ))}
            </div>
          )}
        </div>
      </motion.div>
    </AppLayout>
  );
};

export default Dashboard;
