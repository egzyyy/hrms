CREATE TABLE reviews (
    id           uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    employee_id  uuid NOT NULL REFERENCES employees(id),
    reviewer_id  uuid NOT NULL REFERENCES employees(id),
    cycle        text NOT NULL,
    ratings      jsonb NOT NULL DEFAULT '{}',
    strengths    text NOT NULL DEFAULT '',
    improvements text NOT NULL DEFAULT '',
    comments     text NOT NULL DEFAULT '',
    status       text NOT NULL DEFAULT 'Submitted'
);

CREATE TABLE holidays (
    date    date PRIMARY KEY,
    label   text NOT NULL,
    weekday text NOT NULL
);

CREATE TABLE attendance (
    id          uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    employee_id uuid NOT NULL REFERENCES employees(id),
    date        date NOT NULL,
    check_in    text,
    check_out   text,
    UNIQUE (employee_id, date)
);

CREATE TABLE payroll_runs (
    id         uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    period     text NOT NULL UNIQUE,
    run_date   date NOT NULL,
    headcount  integer NOT NULL,
    total_cost bigint NOT NULL,
    status     text NOT NULL DEFAULT 'Completed'
);

CREATE TABLE payslips (
    id          uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    run_id      uuid NOT NULL REFERENCES payroll_runs(id),
    employee_id uuid NOT NULL REFERENCES employees(id),
    base_pay    integer NOT NULL,
    allowances  integer NOT NULL,
    deductions  integer NOT NULL,
    net_pay     integer NOT NULL
);

CREATE TABLE onboarding_tasks (
    id          uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    employee_id uuid NOT NULL REFERENCES employees(id),
    task_name   text NOT NULL,
    description text NOT NULL,
    due_date    date NOT NULL,
    done        boolean NOT NULL DEFAULT false
);

CREATE TABLE activity (
    id         uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    text       text NOT NULL,
    when_label text NOT NULL,
    sort_order integer NOT NULL
);

CREATE INDEX idx_attendance_date ON attendance(date);
CREATE INDEX idx_payslips_employee ON payslips(employee_id);
CREATE INDEX idx_onboarding_employee ON onboarding_tasks(employee_id);
CREATE INDEX idx_reviews_employee ON reviews(employee_id);
