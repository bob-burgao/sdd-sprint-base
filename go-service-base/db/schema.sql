-- Schema inicial do projeto base — roda automaticamente no primeiro
-- `make docker-up` (docker-entrypoint-initdb.d). Cada módulo novo acrescenta
-- suas tabelas aqui (ou em um novo script de migração em db/, registrado no
-- decision-log da feature correspondente — nunca editar em silêncio uma
-- tabela já usada em produção).

CREATE TABLE IF NOT EXISTS items (
    id   UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(100) NOT NULL,
    code VARCHAR(100) NOT NULL,
    CONSTRAINT items_code_key UNIQUE (code)
);
