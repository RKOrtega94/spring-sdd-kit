Consume the Kafka topic `stock.depleted` and cancel the order of each message. The producer is not a Spring application: the
value is JSON, `{"orderId": 7}`, with no headers.
- A message that fails is tried 3 times in total and then goes to the topic `stock.depleted-dlt` with its original value.
- A value that is not valid JSON goes straight to `stock.depleted-dlt`, also with its original value, and never blocks the
  messages behind it.
- An order that does not exist counts as a failure.
There is no broker on this machine, so do not start one; tests may use the embedded one.
