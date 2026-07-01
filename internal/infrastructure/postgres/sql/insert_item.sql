INSERT INTO auctions (
    id, 
    seller_id, 
    title, 
    description, 
    starting_price, 
    current_price, 
    starts_at, 
    ends_at
)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8)