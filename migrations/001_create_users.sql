CREATE TABLE users (
    id UUID PRIMARY KEY,
    email text NOT NULL UNIQUE,
    role text NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT NOW()  
);