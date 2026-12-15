-- 007_drop_dead_perms.sql — remove 7 dead permission codes (2026-12 cleanup):
--   ops.system.write, portal.dashboard.read, portal.accounts.read,
--   portal.cdr.read, portal.packages.read, portal.webhooks.read,
--   portal.webhooks.write
-- No API route ever enforced them (the portal plane is gated by tenant_id via
-- RequirePortal; ops system routes only require ops.system.read). Runtime
-- behavior is unchanged. Idempotent: re-running after removal is a no-op,
-- so fresh databases seeded from the updated 002 also pass cleanly.

DELETE FROM console_role_permissions
WHERE permission_id IN (
  SELECT id FROM console_permissions
  WHERE code IN (
    'ops.system.write',
    'portal.dashboard.read',
    'portal.accounts.read',
    'portal.cdr.read',
    'portal.packages.read',
    'portal.webhooks.read',
    'portal.webhooks.write'));

DELETE FROM console_permissions
WHERE code IN (
  'ops.system.write',
  'portal.dashboard.read',
  'portal.accounts.read',
  'portal.cdr.read',
  'portal.packages.read',
  'portal.webhooks.read',
  'portal.webhooks.write');
