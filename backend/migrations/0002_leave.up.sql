CREATE TABLE leave_policies (
    type        text PRIMARY KEY,
    entitlement integer NOT NULL
);

CREATE TABLE leave_balances (
    employee_id uuid NOT NULL REFERENCES employees(id),
    type        text NOT NULL,
    entitlement integer NOT NULL,
    used        integer NOT NULL DEFAULT 0,
    PRIMARY KEY (employee_id, type)
);

CREATE TABLE leave_requests (
    id          uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    employee_id uuid NOT NULL REFERENCES employees(id),
    type        text NOT NULL,
    start_date  date NOT NULL,
    end_date    date NOT NULL,
    days        integer NOT NULL,
    reason      text NOT NULL,
    status      text NOT NULL DEFAULT 'Pending',
    approver_id uuid REFERENCES employees(id),
    applied_on  date NOT NULL,
    note        text
);

CREATE INDEX idx_leave_requests_employee ON leave_requests(employee_id);
CREATE INDEX idx_leave_requests_approver ON leave_requests(approver_id);
