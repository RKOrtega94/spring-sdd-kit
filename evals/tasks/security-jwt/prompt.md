Secure the API with bearer JWTs issued by `https://id.example` (stateless, no sessions):
- `GET /orders/**` needs scope `orders:read`; `POST /orders` needs scope `orders:write`.
- `/actuator/health` is public. Every other request is denied, also for authenticated users.
- The single-page application at `https://shop.example` calls the API from the browser; no other origin may.
Startup must not fail while the issuer is unreachable.
