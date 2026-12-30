Add `GET /orders?customer=<name>&page=<n>&size=<n>` (page starts at 0): the orders of that customer sorted by id, as
`{"content": [...], "totalElements": <n>}`, each order with the same JSON as `GET /orders/{id}`, lines included.
Customers can have thousands of orders: the number of SQL statements must not grow with the page size, and the
database must do the paging.
