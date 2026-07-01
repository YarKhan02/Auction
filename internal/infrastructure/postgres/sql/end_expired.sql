UPDATE auctions
SET status = 'ended'
WHERE status = 'active'
AND ends_at <= NOW()