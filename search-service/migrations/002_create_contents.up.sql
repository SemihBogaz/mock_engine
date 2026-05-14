CREATE TABLE contents (
    id            BIGSERIAL PRIMARY KEY,
    external_id   VARCHAR(255) NOT NULL,
    provider_id   VARCHAR(100) NOT NULL,
    title         VARCHAR(500) NOT NULL,
    type          VARCHAR(20)  NOT NULL CHECK (type IN ('video', 'article')),
    views         BIGINT       DEFAULT 0,
    likes         BIGINT       DEFAULT 0,
    duration      VARCHAR(10)  DEFAULT '',
    reading_time  INT          DEFAULT 0,
    reactions     BIGINT       DEFAULT 0,
    comments      BIGINT       DEFAULT 0,
    tags          TEXT[]       DEFAULT '{}',
    published_at  TIMESTAMPTZ  NOT NULL,
    score         FLOAT        DEFAULT 0,
    created_at    TIMESTAMPTZ  DEFAULT NOW(),
    updated_at    TIMESTAMPTZ  DEFAULT NOW(),
    UNIQUE (provider_id, external_id)
);

CREATE INDEX idx_contents_score     ON contents(score DESC);
CREATE INDEX idx_contents_type      ON contents(type);
CREATE INDEX idx_contents_published ON contents(published_at DESC);
CREATE INDEX idx_contents_search    ON contents USING GIN(to_tsvector('english', title));
CREATE INDEX idx_contents_tags      ON contents USING GIN(tags);
