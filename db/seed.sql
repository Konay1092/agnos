CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

-- =====================
-- TABLES
-- =====================

CREATE TABLE IF NOT EXISTS hospitals (
  id UUID PRIMARY KEY,
  name VARCHAR NOT NULL,
  created_at TIMESTAMP DEFAULT NOW(),
  updated_at TIMESTAMP DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS staffs (
  id UUID PRIMARY KEY,
  username VARCHAR UNIQUE NOT NULL,
  password_hash VARCHAR NOT NULL,
  hospital_id UUID NOT NULL,
  created_at TIMESTAMP DEFAULT NOW(),
  updated_at TIMESTAMP DEFAULT NOW(),
  CONSTRAINT fk_staff_hospital
    FOREIGN KEY (hospital_id)
    REFERENCES hospitals(id)
);

CREATE TABLE IF NOT EXISTS patients (
  id UUID PRIMARY KEY,
  hospital_id UUID NOT NULL,

  patient_hn VARCHAR(50),

  first_name_th VARCHAR(100),
  middle_name_th VARCHAR(100),
  last_name_th VARCHAR(100),

  first_name_en VARCHAR(100),
  middle_name_en VARCHAR(100),
  last_name_en VARCHAR(100),

  date_of_birth DATE,

  national_id VARCHAR(50),
  passport_id VARCHAR(50),

  phone_number VARCHAR(30),
  email VARCHAR(100),

  gender VARCHAR(1),

  created_at TIMESTAMP DEFAULT NOW(),
  updated_at TIMESTAMP DEFAULT NOW(),

  CONSTRAINT fk_patient_hospital
    FOREIGN KEY (hospital_id)
    REFERENCES hospitals(id)
);

-- =====================
-- SEED DATA
-- =====================

INSERT INTO hospitals (id, name)
VALUES (uuid_generate_v4(), 'Hospital A');

INSERT INTO staffs (id, username, password_hash, hospital_id)
VALUES (
  uuid_generate_v4(),
  'admin',
  '$2a$10$CwTycUXWue0Thq9StjUM0uJ8zF6hZ9erjRzCQXDpUe1koRaSPo6e.',
  (SELECT id FROM hospitals LIMIT 1)
);

INSERT INTO patients (
  id,
  hospital_id,
  patient_hn,
  first_name_th,
  last_name_th,
  first_name_en,
  last_name_en,
  date_of_birth,
  national_id,
  passport_id,
  phone_number,
  email,
  gender
)
VALUES (
  uuid_generate_v4(),
  (SELECT id FROM hospitals LIMIT 1),
  'HN0001',
  'สมชาย',
  'ใจดี',
  'Somchai',
  'Jaidee',
  '1985-05-01',
  '1234567890123',
  'AA1234567',
  '0812345678',
  'somchai.jaidee@test.com',
  'M'
);
