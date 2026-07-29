/**
 * Converte "YYYY-MM-DD" (retorno do input type=date) para RFC3339,
 * formato esperado pelo Go time.Time no backend.
 * Retorna undefined se a string estiver vazia.
 */
export const toRFC3339 = (date: string): string | undefined =>
  date ? `${date}T00:00:00Z` : undefined;
