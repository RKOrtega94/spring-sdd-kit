When a message arrives on the RabbitMQ queue `payments.completed` (AMQP 0.9.1), mark its order as paid. The publisher is
not a Spring application: the body is JSON, `{"orderId": 7}`, with content type `application/json` and no other header.
The publisher declares the queue. There is no broker on this machine, so do not start one.
