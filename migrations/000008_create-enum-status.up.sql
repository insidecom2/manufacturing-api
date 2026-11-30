CREATE TYPE workflow_status AS ENUM (
    'BLOCKED',
    'READY',
    'IN_PROGRESS',
    'COMPLETED',
    'CANCELLED'
);

CREATE TYPE status AS ENUM (
    'ACTIVE',
    'INACTIVE'
);