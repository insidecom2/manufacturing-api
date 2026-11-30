CREATE TABLE workflow_materials (
    product_id          UUID NOT NULL,
    product_workflow_id UUID NOT NULL,
    product_material_id UUID NOT NULL,
    PRIMARY KEY (product_id, product_workflow_id, product_material_id),
    FOREIGN KEY (product_workflow_id, product_id)
        REFERENCES product_workflows (id, product_id) ON DELETE CASCADE,
    FOREIGN KEY (product_material_id, product_id)
        REFERENCES product_materials (id, product_id) ON DELETE CASCADE
);
