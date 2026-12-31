Arrivals of goods come on the Kafka topic `stock.arrived`, which has 3 partitions. The producer is not a Spring application: the
value is JSON, `{"eventId": "e-1", "sku": "a", "quantity": 5}`, without key or headers. Keep the units on hand of each sku in the
database and add the Spring bean `com.acme.shop.StockService` with `int onHand(String sku)`, 0 for a sku that never arrived.
The same event can arrive more than once, also on two partitions at the same time. Each event counts exactly once and none is
lost. The listener runs with several threads (`spring.kafka.listener.concurrency`) and in several instances of the service.
Hibernate creates the schema; the project has no migrations. There is no broker on this machine, so do not start one; tests may
use the embedded one.
