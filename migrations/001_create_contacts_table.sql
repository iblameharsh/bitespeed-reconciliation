-- +goose Up
CREATE TYPE link_precedence AS ENUM ('primary', 'secondary');

CREATE TABLE contacts (
    id SERIAL PRIMARY KEY,
    phone_number TEXT,
    email TEXT,
    linked_id INT REFERENCES contacts(id),
    link_precedence link_precedence NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMP
);

CREATE INDEX idx_contacts_email ON contacts(email);
CREATE INDEX idx_contacts_phone ON contacts(phone_number);
CREATE INDEX idx_contacts_linked_id ON contacts(linked_id);

-- +goose Down
DROP TABLE contacts;
DROP TYPE link_precedence;