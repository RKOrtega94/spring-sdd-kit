Add the Spring bean `com.acme.shop.InventoryClient` for the inventory service, whose base URL is the property
`inventory.url`:
- `int available(String sku)`: `GET /stock/{sku}` returns `{"sku": "a", "available": 4, ...}` (it may gain fields). An unknown
  sku (404) means 0. It is tried up to 3 times in total when the service answers 5xx or does not answer.
- `void reserve(String sku, int quantity)`: `POST /stock/{sku}/reservations` with `{"quantity": 2}`. It is not
  idempotent, so it is never sent twice.
A call must not hang: connecting takes at most 1 second and reading at most 2. Failures reach the caller as exceptions.
The calls must show up in the application's HTTP client metrics.
