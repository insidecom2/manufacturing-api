CREATE TABLE users (
    id         UUID          DEFAULT gen_random_uuid() PRIMARY KEY,
    email      VARCHAR (100) NOT NULL UNIQUE,
    password   VARCHAR (255) NOT NULL,
    created_at TIMESTAMPTZ   DEFAULT NOW() NOT NULL,
    updated_at TIMESTAMPTZ   DEFAULT NOW() NOT NULL
);