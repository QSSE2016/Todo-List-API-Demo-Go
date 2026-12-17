CREATE TABLE users (
    id UUID PRIMARY KEY NOT NULL DEFAULT gen_random_uuid(),
    name text NOT NULL,
    email text NOT NULL UNIQUE,
    passwordHash text NOT NULL
);

CREATE TABLE todos (
    id UUID PRIMARY KEY NOT NULL DEFAULT gen_random_uuid(),
    userId UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE, 
    description text NOT NULL,
    title text NOT NULL
);