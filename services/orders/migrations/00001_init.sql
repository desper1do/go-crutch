-- +goose Up
REVOKE ALL ON TABLE goose_db_version FROM orders_app;
REVOKE ALL ON SEQUENCE goose_db_version_id_seq FROM orders_app;

-- +goose Down
GRANT SELECT, INSERT, UPDATE, DELETE ON TABLE goose_db_version TO orders_app;
GRANT USAGE ON SEQUENCE goose_db_version_id_seq TO orders_app;
