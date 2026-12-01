-- name: ProductCategoriesCreate :one
INSERT INTO product_categories (pharmacy_id, code, "name") 
VALUES ($1, $2, $3) RETURNING *;