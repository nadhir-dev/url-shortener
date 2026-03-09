
ALTER TABLE users 
ALTER COLUMN created_at SET DEFAULT now();
ALTER TABLE users 
ALTER COLUMN updated_at SET DEFAULT now();

create type  visibility as enum('public','private');

CREATE TABLE IF NOT EXISTS links (
    id int GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id int,
    title text,
    description text,
    original_url text,
    signature text,
    visibility visibility default "public" not null,
    is_active boolean DEFAULT true,
    is_paused boolean DEFAULT false,
    clicks int DEFAULT 0,
    expires_at timestamp with time zone,
    created_at timestamp with time zone NOT NULL DEFAULT now(),
    updated_at timestamp with time zone NOT NULL DEFAULT now(),

    CONSTRAINT required_title CHECK (title IS NOT NULL),
    CONSTRAINT required_user_id CHECK (user_id IS NOT NULL),
    CONSTRAINT required_original_url CHECK (original_url IS NOT NULL),
    CONSTRAINT unique_signature UNIQUE (signature),
    CONSTRAINT required_signature CHECK (signature IS NOT NULL),
    CONSTRAINT users_fk FOREIGN KEY (user_id) REFERENCES users(id)
);

CREATE TABLE IF NOT EXISTS clicks (
    id int GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    link_id int,
    clicked_at timestamp with time zone NOT NULL DEFAULT now(),
    ip_address text,
    
    CONSTRAINT required_link_id CHECK (link_id IS NOT NULL),
    CONSTRAINT links_fk FOREIGN KEY (link_id) REFERENCES links(id) ON DELETE CASCADE,
    CONSTRAINT required_ip_address CHECK (ip_address IS NOT NULL)
);

CREATE OR REPLACE FUNCTION increment_number_of_clicks()
RETURNS TRIGGER
LANGUAGE plpgsql
AS $$
BEGIN
    UPDATE links
    SET clicks = clicks + 1
    WHERE id = NEW.link_id;
    RETURN NEW;
END;
$$;

CREATE TRIGGER increment_number_of_clicks
AFTER INSERT ON clicks
FOR EACH ROW
EXECUTE FUNCTION increment_number_of_clicks();

CREATE TABLE plans (
    id int GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name varchar(20),
    price float,
    -- max_links int,
    max_clicks int,
    created_at timestamp with time zone NOT NULL DEFAULT now(),
    updated_at timestamp with time zone NOT NULL DEFAULT now(),
    
    CONSTRAINT required_name CHECK (name IS NOT NULL),
    CONSTRAINT unique_name UNIQUE (name),
    CONSTRAINT required_price CHECK (price IS NOT NULL)
);

INSERT INTO plans (name, price, max_clicks) VALUES 
('free', 0, 500),
('plus', 0, 5000),
('pro', 0, NULL);

ALTER TABLE users 
ADD COLUMN plan varchar(20) DEFAULT 'free';

ALTER TABLE users 
ADD CONSTRAINT plans_fk 
FOREIGN KEY (plan) REFERENCES plans(name)
ON UPDATE CASCADE
ON DELETE SET DEFAULT;
