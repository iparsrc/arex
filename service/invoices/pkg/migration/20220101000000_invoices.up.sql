CREATE TYPE invoice_status AS ENUM (
    'OPEN',
    'CONFIRMED',
    'LOCKED',
    'COMPLETE',
    'CANCELED'
);

CREATE TABLE IF NOT EXISTS invoices (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    status invoice_status NOT NULL DEFAULT 'OPEN',
    issuer_id UUID NOT NULL,
    investor_id UUID,
    value INT NOT NULL
);

CREATE TABLE IF NOT EXISTS bids (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    invoice_id UUID NOT NULL REFERENCES invoices (id) ON DELETE CASCADE,
    investor_id UUID NOT NULL
);
