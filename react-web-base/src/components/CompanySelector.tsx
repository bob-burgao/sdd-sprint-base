import { Building2, ChevronRight } from "lucide-react";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { cn } from "@/lib/utils";
import type { CompanyListItem } from "@/types/company";

interface CompanySelectorProps {
  companies: CompanyListItem[];
  search: string;
  onSearchChange: (value: string) => void;
  page: number;
  totalPages: number;
  onPageChange: (page: number) => void;
  isFetching?: boolean;
  onSelect: (companyId: string) => void;
  isSubmitting?: boolean;
}

export function CompanySelector({
  companies,
  search,
  onSearchChange,
  page,
  totalPages,
  onPageChange,
  isFetching = false,
  onSelect,
  isSubmitting = false,
}: CompanySelectorProps) {
  return (
    <div className="space-y-3">
      <Input
        placeholder="Buscar empresa..."
        value={search}
        onChange={(e) => onSearchChange(e.target.value)}
      />

      {companies.length === 0 ? (
        <p className="text-sm text-muted-foreground text-center py-4">
          {search
            ? "Nenhuma empresa encontrada para a busca."
            : "Você ainda não tem nenhuma empresa disponível. Fale com um administrador para solicitar acesso."}
        </p>
      ) : (
        <div className={cn("space-y-2 transition-opacity", isFetching && "opacity-60")}>
          {companies.map((company) => {
            const isInactive = company.status !== "active";

            return (
              <button
                key={company.id}
                type="button"
                disabled={isSubmitting}
                onClick={() => onSelect(company.id)}
                className={cn(
                  "w-full flex items-center gap-3 p-3 rounded-lg border border-border text-left transition-colors",
                  "hover:border-primary/50 hover:bg-accent/50 disabled:opacity-60 disabled:cursor-not-allowed"
                )}
              >
                <div className="w-9 h-9 rounded-lg bg-primary/10 flex items-center justify-center shrink-0">
                  <Building2 className="w-4 h-4 text-primary" />
                </div>
                <div className="flex-1 min-w-0">
                  <p className="text-sm font-medium truncate">
                    {company.trade_name || company.corporate_name}
                  </p>
                  <p className="text-xs text-muted-foreground truncate">{company.corporate_name}</p>
                </div>
                {isInactive && (
                  <Badge variant="secondary" className="text-xs shrink-0">
                    Desativada
                  </Badge>
                )}
                <ChevronRight className="w-4 h-4 text-muted-foreground shrink-0" />
              </button>
            );
          })}
        </div>
      )}

      {totalPages > 1 && (
        <div className="flex items-center justify-between pt-1">
          <Button
            type="button"
            variant="outline"
            size="sm"
            disabled={page === 1}
            onClick={() => onPageChange(page - 1)}
          >
            Anterior
          </Button>
          <span className="text-xs text-muted-foreground">
            Página {page} de {totalPages}
          </span>
          <Button
            type="button"
            variant="outline"
            size="sm"
            disabled={page === totalPages}
            onClick={() => onPageChange(page + 1)}
          >
            Próxima
          </Button>
        </div>
      )}
    </div>
  );
}
