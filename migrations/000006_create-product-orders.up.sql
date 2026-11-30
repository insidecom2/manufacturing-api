CREATE TABLE product_orders (
    id             UUID            DEFAULT gen_random_uuid() PRIMARY KEY,
    product_id     UUID            NOT NULL,
    order_number   VARCHAR (20)    NOT NULL,
    order_quantity NUMERIC (10, 2) NOT NULL,
    status         VARCHAR (20)    DEFAULT 'ACTIVE' NOT NULL,
    started_at     TIMESTAMPTZ    ,
    completed_at   TIMESTAMPTZ    ,
    created_at     TIMESTAMPTZ     DEFAULT NOW(),
    updated_at     TIMESTAMPTZ     DEFAULT NOW(),
    FOREIGN KEY (product_id) REFERENCES products (id) ON DELETE CASCADE
);