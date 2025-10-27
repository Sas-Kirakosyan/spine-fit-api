-- Initialize the database
CREATE DATABASE IF NOT EXISTS fitspine_db;

-- Create user if not exists
DO $$
BEGIN
    IF NOT EXISTS (SELECT FROM pg_catalog.pg_roles WHERE rolname = 'fitspine_user') THEN
        CREATE ROLE fitspine_user LOGIN PASSWORD 'fitspine_password';
    END IF;
END
$$;

-- Grant privileges
GRANT ALL PRIVILEGES ON DATABASE fitspine_db TO fitspine_user;
