CREATE TABLE providers (
    id         SERIAL PRIMARY KEY,
    name       VARCHAR(100) NOT NULL,
    url        VARCHAR(500) NOT NULL,
    format     VARCHAR(10)  NOT NULL CHECK (format IN ('json', 'xml')),
    active     BOOLEAN      DEFAULT true,
    created_at TIMESTAMPTZ  DEFAULT NOW()
);
