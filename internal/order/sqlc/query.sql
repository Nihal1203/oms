-- name: CreateOrder :exec
INSERT INTO orders(userid,orderdetails,status,amount) VALUES($1,$2,$3,$4);


-- name: GetItemById :one
SELECT name,price FROM items WHERE id=$1 LIMIT 1;
