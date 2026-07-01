SELECT
    id, 
    seller_id, 
    title, 
    description, 
    starting_price, 
    current_price,
    status,
    starts_at, 
    ends_at,
    created_at
FROM auctions
WHERE id = $1