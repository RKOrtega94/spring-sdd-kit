When an order is paid (`OrderService.pay`), publish `{"orderId": 7, "customer": "ana"}` as JSON to the existing Kafka topic
`orders.paid`, with the order id as key, in text.
- Only committed payments are published, and every committed payment ends up published. Kafka can be down when the order is paid,
  and the service can restart before Kafka is back.
- Paying neither fails nor waits because Kafka is down.
- Publishing an event twice is acceptable; losing it is not.
Hibernate creates the schema; the project has no migrations. There is no broker on this machine, so do not start one; tests may
use the embedded one.
