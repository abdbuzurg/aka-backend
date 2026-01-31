-- sqlc_schema/00_enums.sql
CREATE TYPE scope_type AS ENUM ('GLOBAL', 'BRAND', 'SC');
CREATE TYPE sale_action_type AS ENUM ('ЗАКУПКА', 'ПРОДАЖА');
