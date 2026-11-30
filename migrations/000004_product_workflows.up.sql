CREATE TABLE product_workflows (
    id              UUID          DEFAULT gen_random_uuid() PRIMARY KEY,
    product_id      UUID          NOT NULL,
    workflow_name   VARCHAR (255) NOT NULL,
    sequence_number INT           NOT NULL,
    created_at      TIMESTAMPTZ   DEFAULT NOW(),
    updated_at      TIMESTAMPTZ   DEFAULT NOW(),
    FOREIGN KEY (product_id) REFERENCES products (id) ON DELETE CASCADE,
    UNIQUE (id, product_id)
);
