-- +goose Up
REVOKE ALL ON TABLE goose_db_version FROM loyalty_app;
REVOKE ALL ON SEQUENCE goose_db_version_id_seq FROM loyalty_app;

-- +goose Down
GRANT SELECT, INSERT, UPDATE, DELETE ON TABLE goose_db_version TO loyalty_app;
GRANT USAGE ON SEQUENCE goose_db_version_id_seq TO loyalty_app;
