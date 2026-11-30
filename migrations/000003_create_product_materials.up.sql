CREATE TABLE product_materials (
    id            UUID            DEFAULT gen_random_uuid() PRIMARY KEY,
    product_id    UUID            NOT NULL,
    material_name VARCHAR (255)   NOT NULL,
    unit          VARCHAR (50)    NOT NULL,
    quantity_per_product NUMERIC (10, 2) DEFAULT 1 NOT NULL,
    created_at    TIMESTAMPTZ     DEFAULT NOW(),
    updated_at    TIMESTAMPTZ     DEFAULT NOW(),
    FOREIGN KEY (product_id) REFERENCES products (id) ON DELETE CASCADE,
    UNIQUE (id, product_id)
);
