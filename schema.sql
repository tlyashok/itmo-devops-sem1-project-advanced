CREATE TABLE IF NOT EXISTS prices (
    id bigint NOT NULL,
    name text NOT NULL,
    category text NOT NULL,
    price numeric(18,2) NOT NULL,
    create_date date NOT NULL
);
