ALTER TABLE order_operations ALTER COLUMN id DROP DEFAULT;
DROP SEQUENCE IF EXISTS order_operations_id_seq;
