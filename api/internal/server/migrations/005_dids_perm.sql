-- 005_dids_perm.sql — DID admin permissions (P2 productization).
INSERT INTO console_permissions (id, code, name, module) VALUES
  (gen_random_uuid(), 'ops.dids.read',  'DID查看', 'dids'),
  (gen_random_uuid(), 'ops.dids.write', 'DID写入', 'dids')
ON CONFLICT (code) DO NOTHING;

-- Network ops manage inbound numbers alongside gateways / IP allow.
INSERT INTO console_role_permissions (role_id, permission_id)
SELECT r.id, p.id FROM console_roles r, console_permissions p
WHERE r.code = 'ops_network' AND p.code IN ('ops.dids.read', 'ops.dids.write')
ON CONFLICT DO NOTHING;

-- Auditor gets every ops.*.read (including newly added dids.read).
INSERT INTO console_role_permissions (role_id, permission_id)
SELECT r.id, p.id FROM console_roles r, console_permissions p
WHERE r.code = 'auditor' AND p.code = 'ops.dids.read'
ON CONFLICT DO NOTHING;
