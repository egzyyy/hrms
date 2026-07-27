CREATE EXTENSION IF NOT EXISTS pgcrypto;

CREATE TABLE employees (
    id              uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    name            text NOT NULL,
    email           text NOT NULL UNIQUE,
    phone           text NOT NULL,
    department      text NOT NULL,
    title           text NOT NULL,
    manager_id      uuid REFERENCES employees(id),
    start_date      date NOT NULL,
    status          text NOT NULL DEFAULT 'Active',
    base_salary     integer NOT NULL,
    role            text NOT NULL,
    attendance_rate integer NOT NULL DEFAULT 96
);

CREATE TABLE users (
    id            uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    email         text NOT NULL UNIQUE,
    password_hash text NOT NULL,
    role          text NOT NULL,
    employee_id   uuid NOT NULL REFERENCES employees(id)
);
