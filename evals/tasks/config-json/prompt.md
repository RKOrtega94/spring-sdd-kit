1. Add the injectable record `com.acme.shop.PaymentSettings(URI url, Duration timeout, int maxAttempts)`, filled from
   `payments.url` (required, no default), `payments.timeout` (default 5 seconds) and `payments.max-attempts` (from 1 to
   10, default 3). The application must not start with a missing or invalid value.
2. In all JSON: request bodies with unknown fields are rejected with 400, and null fields are left out of responses.
