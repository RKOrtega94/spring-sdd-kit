create table if not exists orders (
  id bigint generated always as identity primary key,
  customer_id bigint not null references customer (id),
  total numeric(10,2) not null default 0
);
create index if not exists orders_customer_idx on orders (customer_id);
