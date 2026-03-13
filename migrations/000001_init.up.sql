CREATE TABLE IF NOT EXISTS subscription (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    service_name VARCHAR(255) NOT NULL,
    price INTEGER NOT NULL CHECK (price >= 0),
    user_id UUID NOT NULL,
    start_year INTEGER NOT NULL CHECK (start_year BETWEEN 2000 AND 2100),
    start_month INTEGER NOT NULL CHECK (start_month BETWEEN 1 AND 12),
    end_year INTEGER CHECK (end_year BETWEEN 2000 AND 2100),
    end_month INTEGER CHECK (end_month BETWEEN 1 AND 12)
);