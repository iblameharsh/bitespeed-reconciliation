-- name: GetContactsByEmailOrPhone :many
SELECT * FROM contacts
WHERE (email = $1 OR phone_number = $2)
AND deleted_at IS NULL;

-- name: CreateContact :one
INSERT INTO contacts (
    phone_number,
    email,
    linked_id,
    link_precedence
) VALUES ($1, $2, $3, $4)
RETURNING *;

-- name: GetAllLinkedContacts :many
SELECT * FROM contacts
WHERE (id = $1 OR linked_id = $1)
AND deleted_at IS NULL;

-- name: MakeSecondary :exec
UPDATE contacts
SET linked_id = $1,
    link_precedence = 'secondary',
    updated_at = NOW()
WHERE id = $2;