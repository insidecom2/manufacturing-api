
CREATE TABLE products (
    id           UUID          DEFAULT gen_random_uuid() PRIMARY KEY,
    product_name VARCHAR (255) NOT NULL,
    description  TEXT         ,
    status       VARCHAR (20)  DEFAULT 'ACTIVE' NOT NULL,
    created_at   TIMESTAMPTZ   DEFAULT NOW(),
    updated_at   TIMESTAMPTZ   DEFAULT NOW()
);
