CREATE TABLE IF NOT EXISTS users (
    id int GENERATED ALWAYS AS IDENTITY,
    name varchar(100),
    username varchar(100),
    email varchar(255),
    is_active boolean DEFAULT true,
    created_at timestamp with time zone NOT NULL,
    updated_at timestamp with time zone NOT NULL,
    
    CONSTRAINT users_primary_key PRIMARY KEY (id),
    CONSTRAINT required_name CHECK (name IS NOT NULL),
    CONSTRAINT required_username CHECK (username IS NOT NULL),
    CONSTRAINT unique_username UNIQUE (username),
    CONSTRAINT required_email CHECK (email IS NOT NULL),
    CONSTRAINT unique_email UNIQUE (email)
);

CREATE TABLE IF NOT EXISTS "authentication" (
    id int GENERATED ALWAYS AS IDENTITY,
    user_id int,
    password varchar(64),
    last_password_reset timestamp with time zone NOT NULL,
    reset_token varchar(64),
    reset_token_expires_at timestamp with time zone,
    reset_token_purpose varchar(64),

    CONSTRAINT authentication_primary_key PRIMARY KEY (id),
    CONSTRAINT user_id_fk FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,
    CONSTRAINT required_user_id CHECK (user_id IS NOT NULL),
    CONSTRAINT required_password CHECK (password IS NOT NULL),
    CONSTRAINT long_password CHECK (LENGTH(password) >= 8),
    CONSTRAINT unique_reset_token UNIQUE (reset_token)
);