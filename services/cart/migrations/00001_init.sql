-- +goose Up
REVOKE ALL ON TABLE goose_db_version FROM cart_app;
REVOKE ALL ON SEQUENCE goose_db_version_id_seq FROM cart_app;

-- +goose Down
GRANT SELECT, INSERT, UPDATE, DELETE ON TABLE goose_db_version TO cart_app;
GRANT USAGE ON SEQUENCE goose_db_version_id_seq TO cart_app;
