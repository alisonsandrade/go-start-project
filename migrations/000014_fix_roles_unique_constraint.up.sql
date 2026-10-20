-- Remove a restrição antiga que impedia nomes de roles repetidos globalmente
ALTER TABLE roles DROP CONSTRAINT IF EXISTS roles_name_key;

-- Adiciona a restrição composta: O nome da role só é único DENTRO do mesmo tenant
ALTER TABLE roles ADD CONSTRAINT roles_tenant_id_name_key UNIQUE (tenant_id, name);
