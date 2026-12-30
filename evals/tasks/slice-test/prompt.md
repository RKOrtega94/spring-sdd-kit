Write `OrderControllerTest`: a web-layer slice test of `OrderController` with `OrderService` mocked, so that JPA does
not start. Cover: an existing order (200 and its JSON), an unknown order (404), creating an order (201 and the
Location header) and creating one with an invalid body (400, and the service is not called).
