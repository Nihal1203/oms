  -- name: GetItemById :one
  SELECT *
  FROM items
  WHERE id = $1
  LIMIT 1;