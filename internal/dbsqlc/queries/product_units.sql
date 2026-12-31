-- name: ProductUnitsGetByPharmacyID :many
SELECT * FROM product_units
WHERE pharmacy_id = @pharmacy_id
ORDER BY "name" ASC;

-- name: ProductUnitsGetByID :one
SELECT * FROM product_units
WHERE pharmacy_id = @pharmacy_id AND id = @id;

-- name: ProductUnitsCreate :one
INSERT INTO product_units (pharmacy_id, "name", label)
VALUES ($1, $2, $3) RETURNING *;

-- name: ProductUnitsUpdate :one
UPDATE product_units
SET
  label = CASE WHEN @label_do_update::boolean THEN @label ELSE label END,
  "name" = CASE WHEN @name_do_update::boolean THEN @name ELSE "name" END,
  updated_at = CASE WHEN (@label_do_update OR @name_do_update) THEN NOW() else updated_at END
WHERE pharmacy_id = @pharmacy_id AND id = @unit_id RETURNING *;

-- name: ProductUnitsDelete :execrows
DELETE FROM product_units
WHERE id = @unit_id AND pharmacy_id = @pharmacy_id;