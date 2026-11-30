ALTER TABLE products
    ALTER COLUMN status DROP DEFAULT,
    ALTER COLUMN status TYPE status USING status::status,
    ALTER COLUMN status SET DEFAULT 'ACTIVE'::status;

ALTER TABLE product_orders
    ALTER COLUMN status DROP DEFAULT,
    ALTER COLUMN status TYPE status USING status::status,
    ALTER COLUMN status SET DEFAULT 'ACTIVE'::status;

ALTER TABLE order_workflow_steps
    ALTER COLUMN status DROP DEFAULT,
    ALTER COLUMN status TYPE workflow_status USING status::workflow_status,
    ALTER COLUMN status SET DEFAULT 'BLOCKED'::workflow_status;