-- +goose Up
REVOKE ALL ON TABLE goose_db_version FROM catalog_app;
REVOKE ALL ON SEQUENCE goose_db_version_id_seq FROM catalog_app;

-- +goose Down
GRANT SELECT, INSERT, UPDATE, DELETE ON TABLE goose_db_version TO catalog_app;
GRANT USAGE ON SEQUENCE goose_db_version_id_seq TO catalog_app;
