CREATE TABLE order_workflow_steps (
    id                  UUID            DEFAULT gen_random_uuid() PRIMARY KEY,
    product_order_id    UUID            NOT NULL,
    product_workflow_id UUID            NOT NULL,
    workflow_name       VARCHAR (255)   NOT NULL,
    sequence_number     INT             NOT NULL,
    required_quantity   NUMERIC (12, 2) NOT NULL,
    completed_quantity  NUMERIC (12, 2) DEFAULT 0,
    defect_quantity     NUMERIC (12, 2) DEFAULT 0,
    status              VARCHAR (20)    DEFAULT 'BLOCKED' NOT NULL,
    started_at          TIMESTAMPTZ    ,
    completed_at        TIMESTAMPTZ    ,
    created_at          TIMESTAMPTZ     DEFAULT NOW(),
    updated_at          TIMESTAMPTZ     DEFAULT NOW(),
    FOREIGN KEY (product_order_id) REFERENCES product_orders (id) ON DELETE CASCADE,
    FOREIGN KEY (product_workflow_id) REFERENCES product_workflows (id) ON DELETE CASCADE
);