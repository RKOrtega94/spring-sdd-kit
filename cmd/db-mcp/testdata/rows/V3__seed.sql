insert into customer (email) select 'a' || count(*) from customer;
