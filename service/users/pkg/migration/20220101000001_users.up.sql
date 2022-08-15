-- Users
CREATE TABLE IF NOT EXISTS users (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    name TEXT NOT NULL,
    email TEXT NOT NULL UNIQUE,
    password TEXT NOT NULL
);

-- Investors
CREATE TABLE IF NOT EXISTS investors (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    version INT NOT NULL DEFAULT 1,
    user_id UUID NOT NULL UNIQUE REFERENCES users (id) ON DELETE CASCADE,
    balance INT NOT NULL
);

CREATE FUNCTION investors_version() RETURNS trigger AS $investors_version$
    BEGIN
        NEW.version := NEW.version + 1;
        RETURN NEW;
    END;
$investors_version$ LANGUAGE plpgsql;

CREATE TRIGGER investors_version BEFORE INSERT OR UPDATE ON investors
    FOR EACH ROW EXECUTE FUNCTION investors_version();

-- Issuers
CREATE TABLE IF NOT EXISTS issuers (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    version INT NOT NULL DEFAULT 1,
    user_id UUID NOT NULL UNIQUE REFERENCES users (id) ON DELETE CASCADE, 
    balance INT NOT NULL
);

CREATE FUNCTION issuers_version() RETURNS trigger AS $issuers_version$
    BEGIN
        NEW.version := NEW.version + 1;
        RETURN NEW;
    END;
$issuers_version$ LANGUAGE plpgsql;

CREATE TRIGGER issuers_version BEFORE INSERT OR UPDATE ON issuers
    FOR EACH ROW EXECUTE FUNCTION issuers_version();
