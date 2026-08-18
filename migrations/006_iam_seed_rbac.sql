-- 006_iam_seed_rbac.sql
-- Seeds the five roles and permission set from the RBAC matrix in
-- Technical Documentation §12.2. Permissions use module:action[:resource]
-- naming, matching the JWT "permissions" claim format shown in §6.1
-- (e.g. "attendance:write", "grades:read").

INSERT INTO iam.roles (name, code, description, is_system) VALUES
    ('Parent',    'parent',    'Parent/guardian - views own children, pays fees', true),
    ('Teacher',   'teacher',   'Teacher - own classes only', true),
    ('Registrar', 'registrar', 'Registrar - student enrollment and records', true),
    ('Bursar',    'bursar',    'Bursar - fee/invoice/payment/reconciliation', true),
    ('Admin',     'admin',     'School administrator - full access', true);

INSERT INTO iam.permissions (module, action, resource, description) VALUES
    ('profile',         'read',  'own',   'View own profile'),
    ('students',        'read',  'all',   'View all students'),
    ('students',        'read',  'class', 'View own class roster only'),
    ('grades',          'write', 'class', 'Edit grades for own class'),
    ('attendance',      'write', 'class', 'Mark attendance for own class'),
    ('invoices',        'write', NULL,    'Generate invoices'),
    ('payments',        'write', NULL,    'Process payments'),
    ('ledger',          'read',  'own',   'View own ledger/audit entries only'),
    ('ledger',          'read',  'all',   'View all ledger/audit entries'),
    ('reconciliation',  'run',   NULL,    'Run reconciliation jobs'),
    ('users',           'write', NULL,    'Manage users'),
    ('leakage_reports', 'read',  NULL,    'View revenue-leakage reports');

-- Parent: own profile + own ledger entries only
INSERT INTO iam.role_permissions (role_id, permission_id)
SELECT r.id, p.id FROM iam.roles r, iam.permissions p
WHERE r.code = 'parent' AND (p.module, p.action, p.resource) IN (
    ('profile', 'read', 'own'),
    ('ledger', 'read', 'own')
);

-- Teacher: own profile + own class roster + grade/attendance write on own class
INSERT INTO iam.role_permissions (role_id, permission_id)
SELECT r.id, p.id FROM iam.roles r, iam.permissions p
WHERE r.code = 'teacher' AND (p.module, p.action, p.resource) IN (
    ('profile', 'read', 'own'),
    ('students', 'read', 'class'),
    ('grades', 'write', 'class'),
    ('attendance', 'write', 'class')
);

-- Registrar: own profile + view all students (no edit rights yet at this phase)
INSERT INTO iam.role_permissions (role_id, permission_id)
SELECT r.id, p.id FROM iam.roles r, iam.permissions p
WHERE r.code = 'registrar' AND (p.module, p.action, p.resource) IN (
    ('profile', 'read', 'own'),
    ('students', 'read', 'all')
);

-- Bursar: own profile + all students + full finance workflow
INSERT INTO iam.role_permissions (role_id, permission_id)
SELECT r.id, p.id FROM iam.roles r, iam.permissions p
WHERE r.code = 'bursar' AND (p.module, p.action, p.resource) IN (
    ('profile', 'read', 'own'),
    ('students', 'read', 'all'),
    ('invoices', 'write', NULL),
    ('payments', 'write', NULL),
    ('ledger', 'read', 'all'),
    ('reconciliation', 'run', NULL),
    ('leakage_reports', 'read', NULL)
);

-- Admin: everything
INSERT INTO iam.role_permissions (role_id, permission_id)
SELECT r.id, p.id FROM iam.roles r, iam.permissions p
WHERE r.code = 'admin';
