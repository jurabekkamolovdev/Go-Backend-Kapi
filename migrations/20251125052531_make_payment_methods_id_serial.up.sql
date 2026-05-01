-- Migration: add_auto_increment_to_payment_methods
-- Up migration

-- 1. Добавляем PRIMARY KEY с auto-increment (если его нет)
ALTER TABLE payment_methods 
ADD COLUMN IF NOT EXISTS id SERIAL PRIMARY KEY;

-- Или если колонка id уже существует, но не auto-increment:
-- Сначала удаляем существующую колонку id
ALTER TABLE payment_methods DROP COLUMN IF EXISTS id CASCADE;

-- Добавляем заново с auto-increment
ALTER TABLE payment_methods ADD COLUMN id SERIAL PRIMARY KEY;

-- Down migration (для отката)
-- ALTER TABLE payment_methods DROP COLUMN id;