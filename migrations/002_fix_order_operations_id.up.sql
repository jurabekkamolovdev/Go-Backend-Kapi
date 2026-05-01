CREATE SEQUENCE IF NOT EXISTS order_operations_id_seq;

ALTER TABLE order_operations 
    ALTER COLUMN id SET DEFAULT nextval('order_operations_id_seq');

ALTER SEQUENCE order_operations_id_seq
    OWNED BY order_operations.id;
