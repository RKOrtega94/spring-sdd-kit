create table customer (id bigint generated always as identity primary key, email varchar(120) not null unique);
