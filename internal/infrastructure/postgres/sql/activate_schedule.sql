UPDATE auctions
SET status = 'active'
WHERE status = 'scheduled'
AND starts_at <= NOW()