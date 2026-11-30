ALTER TABLE product_workflows
    DROP CONSTRAINT product_workflows_output_fields_paired,
    DROP CONSTRAINT product_workflows_output_quantity_positive,
    DROP COLUMN output_unit,
    DROP COLUMN output_quantity_per_product;
