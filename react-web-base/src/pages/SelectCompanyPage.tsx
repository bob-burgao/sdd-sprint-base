import { useEffect, useRef, useState } from "react";
import { Building2 } from "lucide-react";
import { CompanySelector } from "@/components/CompanySelector";
import { useCompanySelection, useContextSwitch } from "@/hooks/api/useCompany";
import { useDebouncedValue } from "@/hooks/useDebouncedValue";
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card";
import { Alert, AlertDescription } from "@/components/ui/alert";

const PAGE_SIZE = 10;

export default function SelectCompanyPage() {
  const [page, setPage] = useState(1);
  const [search, setSearch] = useState("");
  const debouncedSearch = useDebouncedValue(search);
  const isFirstRender = useRef(true);

  useEffect(() => {
    if (isFirstRender.current) {
      isFirstRender.current = false;
      return;
    }
    setPage(1);
  }, [debouncedSearch]);

  const selection = useCompanySelection({ page, size: PAGE_SIZE, search: debouncedSearch });
  const contextSwitch = useContextSwitch();
  const autoSelectedRef = useRef(false);

  const companies = selection.data?.data ?? [];
  const totalPages = selection.data?.totalPages ?? 1;
  const totalItems = selection.data?.totalItems ?? 0;

  // Empresa única pula a tela: seleciona automaticamente, como se o usuário tivesse
  // escolhido. Vale para os dois papéis (ver decision-log D-8).
  const isSingleCompany = page === 1 && !debouncedSearch && totalItems === 1;

  useEffect(() => {
    if (isSingleCompany && !autoSelectedRef.current && !contextSwitch.isPending) {
      autoSelectedRef.current = true;
      contextSwitch.mutate(companies[0].id);
    }
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [isSingleCompany]);

  const isBusy = selection.isLoading || contextSwitch.isPending || isSingleCompany;

  if (isBusy) {
    return (
      <div className="min-h-screen flex items-center justify-center bg-background">
        <div className="text-center space-y-4">
          <div className="w-12 h-12 border-4 border-primary border-t-transparent rounded-full animate-spin mx-auto" />
          <p className="text-muted-foreground">
            {contextSwitch.isPending ? "Selecionando empresa..." : "Carregando empresas..."}
          </p>
        </div>
      </div>
    );
  }

  return (
    <div className="min-h-screen flex items-center justify-center bg-background p-4">
      <Card className="w-full max-w-md">
        <CardHeader className="space-y-1">
          <div className="flex items-center justify-center mb-4">
            <div className="p-3 bg-primary/10 rounded-full">
              <Building2 className="h-8 w-8 text-primary" />
            </div>
          </div>
          <CardTitle className="text-2xl text-center">Selecione uma Empresa</CardTitle>
          <CardDescription className="text-center">
            Escolha a empresa que deseja acessar.
          </CardDescription>
        </CardHeader>
        <CardContent className="space-y-4">
          {selection.isError && (
            <Alert variant="destructive">
              <AlertDescription>
                Não foi possível carregar suas empresas. Tente novamente em instantes.
              </AlertDescription>
            </Alert>
          )}

          {!selection.isError && (
            <CompanySelector
              companies={companies}
              search={search}
              onSearchChange={setSearch}
              page={page}
              totalPages={totalPages}
              onPageChange={setPage}
              isFetching={selection.isFetching}
              onSelect={(companyId) => contextSwitch.mutate(companyId)}
              isSubmitting={contextSwitch.isPending}
            />
          )}
        </CardContent>
      </Card>
    </div>
  );
}
