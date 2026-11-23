-- 002_seeds.sql — permission codes (functional-spec §0.1) and the five
-- preset roles (§0.2) + tenant_admin. Idempotent re-run safe.
-- super_admin is modeled as the literal '*' permission (rbac wildcard).
INSERT INTO console_permissions (id, code, name, module) VALUES
  (gen_random_uuid(), 'ops.dashboard.read',    '工作台查看',   'dashboard'),
  (gen_random_uuid(), 'ops.accounts.read',     '账户查看',     'accounts'),
  (gen_random_uuid(), 'ops.accounts.write',    '账户创建',     'accounts'),
  (gen_random_uuid(), 'ops.accounts.topup',    '充值调账',     'accounts'),
  (gen_random_uuid(), 'ops.rates.read',        '费率查看',     'rates'),
  (gen_random_uuid(), 'ops.rates.write',       '费率写入',     'rates'),
  (gen_random_uuid(), 'ops.gateways.read',     '网关查看',     'gateways'),
  (gen_random_uuid(), 'ops.gateways.write',    '网关写入',     'gateways'),
  (gen_random_uuid(), 'ops.cdr.read',          '话单查看',     'cdr'),
  (gen_random_uuid(), 'ops.recording.read',    '录音查看',     'recording'),
  (gen_random_uuid(), 'ops.recording.write',   '录音开关',     'recording'),
  (gen_random_uuid(), 'ops.risk.read',         '风控查看',     'risk'),
  (gen_random_uuid(), 'ops.risk.write',        '风控写入',     'risk'),
  (gen_random_uuid(), 'ops.blocklist.read',    '黑名单查看',   'blocklist'),
  (gen_random_uuid(), 'ops.blocklist.write',   '黑名单写入',   'blocklist'),
  (gen_random_uuid(), 'ops.ipallow.read',      'IP准入查看',   'ipallow'),
  (gen_random_uuid(), 'ops.ipallow.write',     'IP准入写入',   'ipallow'),
  (gen_random_uuid(), 'ops.packages.read',     '套餐查看',     'packages'),
  (gen_random_uuid(), 'ops.packages.write',    '套餐写入',     'packages'),
  (gen_random_uuid(), 'ops.registrations.read','注册查看',     'registrations'),
  (gen_random_uuid(), 'ops.reports.read',      '报表查看',     'reports'),
  (gen_random_uuid(), 'ops.reports.write',     '报表写入',     'reports'),
  (gen_random_uuid(), 'ops.webhooks.read',     'Webhook查看',  'webhooks'),
  (gen_random_uuid(), 'ops.webhooks.write',    'Webhook写入',  'webhooks'),
  (gen_random_uuid(), 'ops.axb.read',          'AXB查看',      'axb'),
  (gen_random_uuid(), 'ops.axb.write',         'AXB写入',      'axb'),
  (gen_random_uuid(), 'ops.teardown.write',    '强制拆线',     'teardown'),
  (gen_random_uuid(), 'ops.keys.write',        'API Key管理',  'keys'),
  (gen_random_uuid(), 'ops.system.read',       '系统信息',     'system'),
  (gen_random_uuid(), 'ops.system.write',      '系统设置',     'system'),
  (gen_random_uuid(), 'ops.audit.read',        '审计查看',     'audit'),
  (gen_random_uuid(), 'ops.users.admin',       '操作员管理',   'users'),
  (gen_random_uuid(), 'portal.dashboard.read', '门户概览',     'portal'),
  (gen_random_uuid(), 'portal.accounts.read',  '门户子账户',   'portal'),
  (gen_random_uuid(), 'portal.cdr.read',       '门户话单',     'portal'),
  (gen_random_uuid(), 'portal.packages.read',  '门户套餐用量', 'portal'),
  (gen_random_uuid(), 'portal.webhooks.read',  '门户Webhook读','portal'),
  (gen_random_uuid(), 'portal.webhooks.write', '门户Webhook写','portal')
ON CONFLICT (code) DO NOTHING;

-- The wildcard pseudo-permission for super_admin.
INSERT INTO console_permissions (id, code, name, module) VALUES
  (gen_random_uuid(), '*', '全部权限（超管）', 'system')
ON CONFLICT (code) DO NOTHING;

INSERT INTO console_roles (id, code, name, description, is_system) VALUES
  (gen_random_uuid(), 'super_admin',  '超级管理员', '全部权限', true),
  (gen_random_uuid(), 'finance',      '财务运营',   '账户/充值/套餐/话单/报表/审计只读', true),
  (gen_random_uuid(), 'ops_network',  '网络运维',   '网关/IP准入/注册/拆线/话单只读', true),
  (gen_random_uuid(), 'risk',         '风控专员',   '风控规则/黑名单/话单只读/审计只读', true),
  (gen_random_uuid(), 'auditor',      '只读审计',   '所有只读权限与审计', true),
  (gen_random_uuid(), 'tenant_admin', '租户管理员', '仅门户权限', true)
ON CONFLICT (code) DO NOTHING;

-- Role → permission mapping (§0.2). super_admin gets '*'.
INSERT INTO console_role_permissions (role_id, permission_id)
SELECT r.id, p.id FROM console_roles r, console_permissions p
WHERE r.code = 'super_admin' AND p.code = '*'
ON CONFLICT DO NOTHING;

INSERT INTO console_role_permissions (role_id, permission_id)
SELECT r.id, p.id FROM console_roles r, console_permissions p
WHERE r.code = 'finance' AND p.code IN (
  'ops.dashboard.read', 'ops.accounts.read', 'ops.accounts.write',
  'ops.accounts.topup', 'ops.packages.read', 'ops.packages.write',
  'ops.cdr.read', 'ops.reports.read', 'ops.audit.read')
ON CONFLICT DO NOTHING;

INSERT INTO console_role_permissions (role_id, permission_id)
SELECT r.id, p.id FROM console_roles r, console_permissions p
WHERE r.code = 'ops_network' AND p.code IN (
  'ops.dashboard.read', 'ops.gateways.read', 'ops.gateways.write',
  'ops.ipallow.read', 'ops.ipallow.write', 'ops.registrations.read',
  'ops.teardown.write', 'ops.cdr.read', 'ops.recording.read')
ON CONFLICT DO NOTHING;

INSERT INTO console_role_permissions (role_id, permission_id)
SELECT r.id, p.id FROM console_roles r, console_permissions p
WHERE r.code = 'risk' AND p.code IN (
  'ops.dashboard.read', 'ops.risk.read', 'ops.risk.write',
  'ops.blocklist.read', 'ops.blocklist.write', 'ops.cdr.read', 'ops.audit.read')
ON CONFLICT DO NOTHING;

-- auditor = every *.read + audit.read.
INSERT INTO console_role_permissions (role_id, permission_id)
SELECT r.id, p.id FROM console_roles r, console_permissions p
WHERE r.code = 'auditor' AND (p.code LIKE 'ops.%.read' OR p.code = 'ops.audit.read')
ON CONFLICT DO NOTHING;

INSERT INTO console_role_permissions (role_id, permission_id)
SELECT r.id, p.id FROM console_roles r, console_permissions p
WHERE r.code = 'tenant_admin' AND p.code LIKE 'portal.%'
ON CONFLICT DO NOTHING;
