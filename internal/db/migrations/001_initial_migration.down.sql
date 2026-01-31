BEGIN;

-- 1) Drop tables (reverse order)
DROP TABLE IF EXISTS service_purchase_histories;
DROP TABLE IF EXISTS spare_part_inventory_histories;
DROP TABLE IF EXISTS spare_part_stocks;
DROP TABLE IF EXISTS car_stocks;
DROP TABLE IF EXISTS car_inventory_histories;
DROP TABLE IF EXISTS staffs;
DROP TABLE IF EXISTS service_center_services;
DROP TABLE IF EXISTS services;
DROP TABLE IF EXISTS spare_parts;
DROP TABLE IF EXISTS cars;
DROP TABLE IF EXISTS memberships;
DROP TABLE IF EXISTS service_centers;
DROP TABLE IF EXISTS brands;
DROP TABLE IF EXISTS users;

-- 2) Drop enum types
DROP TYPE IF EXISTS sale_action_type;
DROP TYPE IF EXISTS scope_type;

-- 3) Drop trigger function
DROP FUNCTION IF EXISTS set_updated_at();

COMMIT;
