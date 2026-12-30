1. Every error of the API is an RFC 9457 problem (`application/problem+json`). `instance` holds the request path, for
   example `/orders/999`. Validation errors also have `errors`, an object from field name to message.
2. The service runs behind a reverse proxy that serves it as `https://shop.example/api/...`, removes `/api` and sends
   `X-Forwarded-Proto`, `X-Forwarded-Host` and `X-Forwarded-Prefix`. The Location header of `POST /orders` must be the
   public URL.
