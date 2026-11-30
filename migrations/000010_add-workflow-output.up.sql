ALTER TABLE product_workflows
    ADD COLUMN output_quantity_per_product NUMERIC (10, 2),
    ADD COLUMN output_unit VARCHAR (50),
    ADD CONSTRAINT product_workflows_output_quantity_positive
        CHECK (output_quantity_per_product IS NULL OR output_quantity_per_product > 0),
    ADD CONSTRAINT product_workflows_output_fields_paired
        CHECK (
            (output_quantity_per_product IS NULL AND output_unit IS NULL)
            OR (
                output_quantity_per_product IS NOT NULL
                AND output_unit IS NOT NULL
                AND btrim(output_unit) <> ''
            )
        );
