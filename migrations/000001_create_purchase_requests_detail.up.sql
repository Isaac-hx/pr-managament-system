CREATE TABLE IF NOT EXISTS purchase_requests_detail (
    pr_req_id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    pr_id UUID NOT NULL,
    item_name VARCHAR(150) NOT NULL,
    specification TEXT,
    quantity INT NOT NULL DEFAULT 1,
    user_req VARCHAR(150),
    price_item NUMERIC(15, 2),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT fk_detail_pr FOREIGN KEY (pr_id) REFERENCES purchase_requests(pr_id)
);