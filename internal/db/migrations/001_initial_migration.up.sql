BEGIN;

-- =========================
-- 1) Common updated_at trigger
-- =========================
CREATE OR REPLACE FUNCTION set_updated_at()
RETURNS TRIGGER AS $$
BEGIN
  NEW.updated_at = now();
  RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- =========================
-- 2) Enums / Types
-- =========================
DO $$
BEGIN
  IF NOT EXISTS (SELECT 1 FROM pg_type WHERE typname = 'scope_type') THEN
    CREATE TYPE scope_type AS ENUM ('GLOBAL', 'BRAND', 'SC');
  END IF;
END $$;

DO $$
BEGIN
  IF NOT EXISTS (SELECT 1 FROM pg_type WHERE typname = 'sale_action_type') THEN
    CREATE TYPE sale_action_type AS ENUM ('ПРОДАЖА', 'ЗАКУПКА');
  END IF;
END $$;
-- =========================
-- 3) Users
-- =========================
CREATE TABLE IF NOT EXISTS users (
  id BIGSERIAL PRIMARY KEY,
  name VARCHAR(255) NOT NULL,
  username VARCHAR(255) NOT NULL UNIQUE,
  password VARCHAR(255) NOT NULL,

  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

DROP TRIGGER IF EXISTS trg_users_updated_at ON users;
CREATE TRIGGER trg_users_updated_at
BEFORE UPDATE ON users
FOR EACH ROW EXECUTE FUNCTION set_updated_at();

-- =========================
-- 4) Brands
-- =========================
CREATE TABLE IF NOT EXISTS brands (
  id BIGSERIAL PRIMARY KEY,
  name VARCHAR(255) NOT NULL UNIQUE,

  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

DROP TRIGGER IF EXISTS trg_brands_updated_at ON brands;
CREATE TRIGGER trg_brands_updated_at
BEFORE UPDATE ON brands
FOR EACH ROW EXECUTE FUNCTION set_updated_at();

-- =========================
-- 5) Service Centers
-- =========================
CREATE TABLE IF NOT EXISTS service_centers (
  id BIGSERIAL PRIMARY KEY,
  brand_id BIGINT NOT NULL REFERENCES brands(id) ON DELETE CASCADE,

  name VARCHAR(255) NOT NULL,
  address VARCHAR(255) NOT NULL,
  phone_number VARCHAR(50) NOT NULL,

  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),

  UNIQUE (brand_id, name)
);

CREATE INDEX IF NOT EXISTS idx_service_centers_brand ON service_centers(brand_id);
CREATE INDEX IF NOT EXISTS idx_service_centers_brand_name ON service_centers(brand_id, name);
CREATE INDEX IF NOT EXISTS idx_service_centers_phone ON service_centers(phone_number);

-- Composite key support for brand-consistency constraints in join tables
CREATE UNIQUE INDEX IF NOT EXISTS uq_service_centers_id_brand
  ON service_centers(id, brand_id);

DROP TRIGGER IF EXISTS trg_service_centers_updated_at ON service_centers;
CREATE TRIGGER trg_service_centers_updated_at
BEFORE UPDATE ON service_centers
FOR EACH ROW EXECUTE FUNCTION set_updated_at();

-- =========================
-- 6) Memberships (RBAC)
-- =========================
CREATE TABLE IF NOT EXISTS memberships (
  id BIGSERIAL PRIMARY KEY,
  user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  scope scope_type NOT NULL,
  scope_id BIGINT NULL,         -- NULL only for GLOBAL
  role TEXT NOT NULL,

  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),

  UNIQUE (user_id, scope, scope_id),

  CONSTRAINT memberships_scope_scope_id_ck CHECK (
    (scope = 'GLOBAL' AND scope_id IS NULL)
    OR
    (scope <> 'GLOBAL' AND scope_id IS NOT NULL)
  )
);

CREATE INDEX IF NOT EXISTS idx_memberships_user ON memberships(user_id);
CREATE INDEX IF NOT EXISTS idx_memberships_scope ON memberships(scope, scope_id);
CREATE INDEX IF NOT EXISTS idx_memberships_scope_role ON memberships(scope, scope_id, role);

DROP TRIGGER IF EXISTS trg_memberships_updated_at ON memberships;
CREATE TRIGGER trg_memberships_updated_at
BEFORE UPDATE ON memberships
FOR EACH ROW EXECUTE FUNCTION set_updated_at();

-- =========================
-- 7) Cars (brand-level master)
-- =========================
CREATE TABLE IF NOT EXISTS cars (
  id BIGSERIAL PRIMARY KEY,
  brand_id BIGINT NOT NULL REFERENCES brands(id) ON DELETE CASCADE,

  name VARCHAR(255) NOT NULL,
  model VARCHAR(255) NOT NULL,
  transmission_type VARCHAR(255) NOT NULL,
  configuration VARCHAR(255) NOT NULL,
  drive_type VARCHAR(255) NOT NULL,

  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_cars_brand ON cars(brand_id);
CREATE INDEX IF NOT EXISTS idx_cars_brand_model ON cars(brand_id, model);
CREATE INDEX IF NOT EXISTS idx_cars_brand_name ON cars(brand_id, name);

DROP TRIGGER IF EXISTS trg_cars_updated_at ON cars;
CREATE TRIGGER trg_cars_updated_at
BEFORE UPDATE ON cars
FOR EACH ROW EXECUTE FUNCTION set_updated_at();

-- =========================
-- 8) Spare parts (brand-level master)
-- =========================
CREATE TABLE IF NOT EXISTS spare_parts (
  id BIGSERIAL PRIMARY KEY,
  brand_id BIGINT NOT NULL REFERENCES brands(id) ON DELETE CASCADE,

  name VARCHAR(255) NOT NULL,

  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),

  UNIQUE (brand_id, name)
);

CREATE INDEX IF NOT EXISTS idx_spare_parts_brand ON spare_parts(brand_id);

DROP TRIGGER IF EXISTS trg_spare_parts_updated_at ON spare_parts;
CREATE TRIGGER trg_spare_parts_updated_at
BEFORE UPDATE ON spare_parts
FOR EACH ROW EXECUTE FUNCTION set_updated_at();

-- =========================
-- 9) Services (brand-level catalog)
-- =========================
CREATE TABLE IF NOT EXISTS services (
  id BIGSERIAL PRIMARY KEY,
  brand_id BIGINT NOT NULL REFERENCES brands(id) ON DELETE CASCADE,

  name VARCHAR(255) NOT NULL,

  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),

  UNIQUE (brand_id, name)
);

CREATE INDEX IF NOT EXISTS idx_services_brand ON services(brand_id);

-- Composite key support for brand-consistency constraints in join tables
CREATE UNIQUE INDEX IF NOT EXISTS uq_services_id_brand
  ON services(id, brand_id);

DROP TRIGGER IF EXISTS trg_services_updated_at ON services;
CREATE TRIGGER trg_services_updated_at
BEFORE UPDATE ON services
FOR EACH ROW EXECUTE FUNCTION set_updated_at();

-- =========================
-- 10) Service Center <-> Services mapping (brand-consistent)
-- =========================
CREATE TABLE IF NOT EXISTS service_center_services (
  id BIGSERIAL PRIMARY KEY,

  service_center_id BIGINT NOT NULL,
  service_id BIGINT NOT NULL,
  brand_id BIGINT NOT NULL,

  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),

  UNIQUE (service_center_id, service_id),

  CONSTRAINT fk_scs_brand
    FOREIGN KEY (brand_id)
    REFERENCES brands(id) ON DELETE CASCADE,

  CONSTRAINT fk_scs_sc_brand
    FOREIGN KEY (service_center_id, brand_id)
    REFERENCES service_centers(id, brand_id) ON DELETE CASCADE,

  CONSTRAINT fk_scs_service_brand
    FOREIGN KEY (service_id, brand_id)
    REFERENCES services(id, brand_id) ON DELETE RESTRICT
);

CREATE INDEX IF NOT EXISTS idx_service_center_services_sc
  ON service_center_services(service_center_id);

CREATE INDEX IF NOT EXISTS idx_service_center_services_service
  ON service_center_services(service_id);

CREATE INDEX IF NOT EXISTS idx_service_center_services_brand
  ON service_center_services(brand_id);

DROP TRIGGER IF EXISTS trg_service_center_services_updated_at ON service_center_services;
CREATE TRIGGER trg_service_center_services_updated_at
BEFORE UPDATE ON service_center_services
FOR EACH ROW EXECUTE FUNCTION set_updated_at();

-- =========================
-- 11) Staffs (SC-scoped)
-- =========================
CREATE TABLE IF NOT EXISTS staffs (
  id BIGSERIAL PRIMARY KEY,
  service_center_id BIGINT NOT NULL REFERENCES service_centers(id) ON DELETE CASCADE,

  name VARCHAR(255) NOT NULL,
  position VARCHAR(255),
  hire_date DATE,
  fire_date DATE,

  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_staffs_sc ON staffs(service_center_id);
CREATE INDEX IF NOT EXISTS idx_staffs_sc_position ON staffs(service_center_id, position);
CREATE INDEX IF NOT EXISTS idx_staffs_sc_name ON staffs(service_center_id, name);

DROP TRIGGER IF EXISTS trg_staffs_updated_at ON staffs;
CREATE TRIGGER trg_staffs_updated_at
BEFORE UPDATE ON staffs
FOR EACH ROW EXECUTE FUNCTION set_updated_at();

-- =========================
-- 12) Car inventory histroies (SC-scoped)
-- =========================
CREATE TABLE IF NOT EXISTS car_inventory_histories (
  id BIGSERIAL PRIMARY KEY,
  service_center_id BIGINT NOT NULL REFERENCES service_centers(id) ON DELETE CASCADE,
  car_id BIGINT NOT NULL REFERENCES cars(id) ON DELETE RESTRICT,

  date DATE NOT NULL,
  quantity INT NOT NULL CHECK (quantity >= 0),
  action sale_action_type NOT NULL,

  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),

  UNIQUE (service_center_id, car_id, date)
);

CREATE INDEX IF NOT EXISTS idx_car_inventory_histories_sc_date
  ON car_inventory_histories(service_center_id, date);

CREATE INDEX IF NOT EXISTS idx_car_inventory_histories_car_date
  ON car_inventory_histories(car_id, date);

CREATE INDEX IF NOT EXISTS idx_car_inventory_histories_sc_car_date
  ON car_inventory_histories(service_center_id, car_id, date);

DROP TRIGGER IF EXISTS trg_car_inventory_histories_updated_at ON car_inventory_histories;
CREATE TRIGGER trg_car_inventory_histories_updated_at
BEFORE UPDATE ON car_inventory_histories
FOR EACH ROW EXECUTE FUNCTION set_updated_at();

-- =========================
-- 13) Car in stocks (SC-scoped)
-- =========================
CREATE TABLE IF NOT EXISTS car_stocks (
  id BIGSERIAL PRIMARY KEY,
  service_center_id BIGINT NOT NULL REFERENCES service_centers(id) ON DELETE CASCADE,
  car_id BIGINT NOT NULL REFERENCES cars(id) ON DELETE RESTRICT,

  quantity INT NOT NULL DEFAULT 0 CHECK (quantity >= 0),

  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),

  UNIQUE (service_center_id, car_id)
);

CREATE INDEX IF NOT EXISTS idx_car_stocks_sc ON car_stocks(service_center_id);
CREATE INDEX IF NOT EXISTS idx_car_stocks_car ON car_stocks(car_id);

DROP TRIGGER IF EXISTS trg_car_stocks_updated_at ON car_stocks;
CREATE TRIGGER trg_car_stocks_updated_at
BEFORE UPDATE ON car_stocks
FOR EACH ROW EXECUTE FUNCTION set_updated_at();

-- =========================
-- 14) Spare part stocks (SC-scoped)
-- =========================
CREATE TABLE IF NOT EXISTS spare_part_stocks (
  id BIGSERIAL PRIMARY KEY,
  service_center_id BIGINT NOT NULL REFERENCES service_centers(id) ON DELETE CASCADE,
  spare_part_id BIGINT NOT NULL REFERENCES spare_parts(id) ON DELETE RESTRICT,

  quantity INT NOT NULL DEFAULT 0 CHECK (quantity >= 0),

  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),

  UNIQUE (service_center_id, spare_part_id)
);

CREATE INDEX IF NOT EXISTS idx_spare_part_stocks_sc ON spare_part_stocks(service_center_id);
CREATE INDEX IF NOT EXISTS idx_spare_part_stocks_spare_part ON spare_part_stocks(spare_part_id);

-- Optional but often useful for "low stock" widgets; adjust threshold as needed.
CREATE INDEX IF NOT EXISTS idx_spare_part_stocks_low
  ON spare_part_stocks(service_center_id, quantity)
  WHERE quantity <= 5;

DROP TRIGGER IF EXISTS trg_spare_part_stocks_updated_at ON spare_part_stocks;
CREATE TRIGGER trg_spare_part_stocks_updated_at
BEFORE UPDATE ON spare_part_stocks
FOR EACH ROW EXECUTE FUNCTION set_updated_at();

-- =========================
-- 15) Spare part purchase histories (SC-scoped)
-- =========================
CREATE TABLE IF NOT EXISTS spare_part_inventory_histories (
  id BIGSERIAL PRIMARY KEY,
  service_center_id BIGINT NOT NULL REFERENCES service_centers(id) ON DELETE CASCADE,
  spare_part_id BIGINT NOT NULL REFERENCES spare_parts(id) ON DELETE RESTRICT,

  date DATE NOT NULL,
  quantity INT NOT NULL CHECK (quantity >= 0),
  action sale_action_type NOT NULL,

  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),

  UNIQUE (service_center_id, spare_part_id, date)
);

CREATE INDEX IF NOT EXISTS idx_spare_part_inventory_histories_sc_date
  ON spare_part_inventory_histories(service_center_id, date);

CREATE INDEX IF NOT EXISTS idx_spare_part_inventory_histories_part_date
  ON spare_part_inventory_histories(spare_part_id, date);

CREATE INDEX IF NOT EXISTS idx_spare_part_inventory_histories_sc_part_date
  ON spare_part_inventory_histories(service_center_id, spare_part_id, date);

DROP TRIGGER IF EXISTS trg_spare_part_inventory_histories_updated_at ON spare_part_inventory_histories;
CREATE TRIGGER trg_spare_part_inventory_histories_updated_at
BEFORE UPDATE ON spare_part_inventory_histories
FOR EACH ROW EXECUTE FUNCTION set_updated_at();

-- =========================
-- 16) Service purchase histories (SC-scoped)
--     minutes_spent is integer minutes for accuracy
-- =========================
CREATE TABLE IF NOT EXISTS service_purchase_histories (
  id BIGSERIAL PRIMARY KEY,
  service_center_id BIGINT NOT NULL REFERENCES service_centers(id) ON DELETE CASCADE,
  service_id BIGINT NOT NULL REFERENCES services(id) ON DELETE RESTRICT,

  date DATE NOT NULL,
  quantity INT NOT NULL CHECK (quantity >= 0),

  minutes_spent INT NULL CHECK (minutes_spent >= 0),

  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),

  UNIQUE (service_center_id, service_id, date)
);

CREATE INDEX IF NOT EXISTS idx_service_purchase_histories_sc_date
  ON service_purchase_histories(service_center_id, date);

CREATE INDEX IF NOT EXISTS idx_service_purchase_histories_service_date
  ON service_purchase_histories(service_id, date);

CREATE INDEX IF NOT EXISTS idx_service_purchase_histories_sc_service_date
  ON service_purchase_histories(service_center_id, service_id, date);

-- Optional: helps "latest N days" queries
CREATE INDEX IF NOT EXISTS idx_service_purchase_histories_sc_date_desc
  ON service_purchase_histories(service_center_id, date DESC);

DROP TRIGGER IF EXISTS trg_service_purchase_histories_updated_at ON service_purchase_histories;
CREATE TRIGGER trg_service_purchase_histories_updated_at
BEFORE UPDATE ON service_purchase_histories
FOR EACH ROW EXECUTE FUNCTION set_updated_at();

COMMIT;
