CREATE TABLE store_settings (
    id BOOLEAN PRIMARY KEY DEFAULT TRUE CHECK (id), -- Limit table to one row
    country CHAR(2) NOT NULL
);
