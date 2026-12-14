CREATE TABLE IF NOT EXISTS purchase_requests (
    pr_id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    company_id UUID NOT NULL,
    requester_id UUID NOT NULL,
    approver_id UUID NOT NULL,
    pr_number VARCHAR(50) UNIQUE,
    description TEXT,
    status VARCHAR(50) DEFAULT 'draft',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT fk_pr_company FOREIGN KEY (company_id) REFERENCES companies(company_id),
    CONSTRAINT fk_pr_requester FOREIGN KEY (requester_id) REFERENCES users(user_id),
    CONSTRAINT fk_pr_approver FOREIGN KEY (approver_id) REFERENCES users(user_id)
);