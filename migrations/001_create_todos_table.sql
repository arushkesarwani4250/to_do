-- +goose Up
create table todos(
    id serial primary key,
    title varchar(255) not null, 
    description text, 
    completed boolean default false, 
    created_at timestamp with time zone default now(),
    updated_at timestamp with time zone default now()
);

-- +goose Down 
drop table todos;
