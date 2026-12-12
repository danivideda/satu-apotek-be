-- name: ProductUnitsGetByPharmacyID :many
SELECT * FROM product_units
WHERE pharmacy_id = @pharmacy_id
ORDER BY "name" ASC;

-- name: ProductUnitsGetByID :one
SELECT * FROM product_units
WHERE id = @id;

-- name: ProductUnitsCreate :one
INSERT INTO product_units (pharmacy_id, "name", label)
VALUES ($1, $2, $3) RETURNING *;

-- name: ProductUnitsDelete :exec
DELETE FROM product_units
WHERE id = @unit_id AND pharmacy_id = @pharmacy_id;