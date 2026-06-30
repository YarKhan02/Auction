CREATE EXTENSION IF NOT EXISTS "pgcrypto";

-- Auctions
CREATE TABLE auctions (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    seller_id           UUID NOT NULL,
    title               VARCHAR(255) NOT NULL,
    description         TEXT,
    starting_price      NUMERIC(12,2) NOT NULL,
    current_price       NUMERIC(12,2) NOT NULL,
    current_winner_id   UUID,
    status              VARCHAR(20) NOT NULL DEFAULT 'scheduled',
    starts_at           TIMESTAMPTZ NOT NULL,
    ends_at             TIMESTAMPTZ NOT NULL,
    created_at          TIMESTAMPTZ DEFAULT now(),
    updated_at          TIMESTAMPTZ DEFAULT now(),

    CONSTRAINT auctions_status_check
    CHECK (status IN ('scheduled', 'active', 'ended', 'cancelled'))
);

CREATE INDEX idx_auctions_seller_id
ON auctions(seller_id);

CREATE INDEX idx_auctions_status
ON auctions(status);

CREATE INDEX idx_auctions_ends_at
ON auctions(ends_at);

-- Bids
CREATE TABLE bids (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    auction_id          UUID NOT NULL REFERENCES auctions(id),
    bidder_id           UUID NOT NULL,
    amount              NUMERIC(12,2) NOT NULL,
    status              VARCHAR(20) NOT NULL,
    rejection_reason    VARCHAR(100),
    kafka_offset        BIGINT,
    created_at          TIMESTAMPTZ DEFAULT now(),

    CONSTRAINT bids_status_check
    CHECK (status IN ('pending', 'accepted', 'rejected'))
);

CREATE INDEX idx_bids_auction
ON bids(auction_id, created_at DESC);

CREATE INDEX idx_bids_bidder_id
ON bids(bidder_id);

CREATE INDEX idx_bids_kafka_offset
ON bids(kafka_offset);

-- Failed Events (Dead Letter Queue)
CREATE TABLE failed_events (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    original_topic      VARCHAR(100) NOT NULL,
    event_payload       JSONB NOT NULL,
    error_reason        TEXT,
    retry_count         INT DEFAULT 0,
    max_retries         INT DEFAULT 5,
    status              VARCHAR(20) DEFAULT 'pending',
    next_retry_at       TIMESTAMPTZ,
    created_at          TIMESTAMPTZ DEFAULT now(),

    CONSTRAINT failed_events_status_check
    CHECK (
        status IN (
            'pending',
            'retrying',
            'failed_permanent',
            'resolved'
        )
    )
);

CREATE INDEX idx_failed_events_status
ON failed_events(status);

CREATE INDEX idx_failed_events_next_retry
ON failed_events(next_retry_at);

-- Fraud Flags
CREATE TABLE fraud_flags (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id         UUID NOT NULL,
    auction_id      UUID NOT NULL REFERENCES auctions(id),
    reason          VARCHAR(100),
    detail          JSONB,
    created_at      TIMESTAMPTZ DEFAULT now()
);

CREATE INDEX idx_fraud_flags_user_id
ON fraud_flags(user_id);

CREATE INDEX idx_fraud_flags_auction_id
ON fraud_flags(auction_id);