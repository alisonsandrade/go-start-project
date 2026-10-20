-- Remove a restrição composta
ALTER TABLE roles DROP CONSTRAINT IF EXISTS roles_tenant_id_name_key;

-- Restaura a restrição global antiga
ALTER TABLE roles ADD CONSTRAINT roles_name_key UNIQUE (name);
