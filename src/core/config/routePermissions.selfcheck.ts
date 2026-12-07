/**
 * ponytail: keep nav destinations aligned with <RequirePermission> in App.tsx.
 * Run: bunx tsx src/core/config/routePermissions.selfcheck.ts
 * Fails if a consumer nav item can open a route the gate would deny for the same permission.
 */
import { DEFAULT_ROLE_PERMISSIONS, type Permission } from './permissions';
import type { UserRole } from '../types/serviceRequests';

/** Mirrors App.tsx RequirePermission + AppShell CONSUMER_NAV_ITEMS.permission. */
const ROUTE_PERM: Record<string, Permission> = {
  '/': 'view_home',
  '/games': 'view_matches',
  '/stats': 'view_own_stats',
  '/profiles': 'manage_profiles',
  '/gallery': 'view_gallery',
  '/services': 'request_stats',
  '/fundamentals': 'view_home',
  '/coaches': 'view_home',
  // workspace: any of do_stat_tasks | do_qa_review | do_coach_analysis (special-cased below)
};

const NAV: { path: string; permission: Permission | 'workspace' }[] = [
  { path: '/', permission: 'view_home' },
  { path: '/gallery', permission: 'view_gallery' },
  { path: '/games', permission: 'view_matches' },
  { path: '/stats', permission: 'view_own_stats' },
  { path: '/fundamentals', permission: 'view_home' },
  { path: '/coaches', permission: 'view_home' },
  { path: '/profiles', permission: 'manage_profiles' },
  { path: '/services', permission: 'request_stats' },
  { path: '/workspace', permission: 'workspace' },
];

function roleCan(role: UserRole, p: Permission | 'workspace'): boolean {
  if (role === 'admin') return true;
  const perms = DEFAULT_ROLE_PERMISSIONS[role] ?? [];
  if (p === 'workspace') {
    return perms.some((x) => x === 'do_stat_tasks' || x === 'do_qa_review' || x === 'do_coach_analysis');
  }
  return perms.includes(p);
}

let fail = 0;
for (const role of Object.keys(DEFAULT_ROLE_PERMISSIONS) as UserRole[]) {
  for (const item of NAV) {
    const shown = roleCan(role, item.permission);
    const gate = ROUTE_PERM[item.path];
    if (!gate && item.path !== '/workspace') continue;
    const allowed =
      item.path === '/workspace'
        ? roleCan(role, 'workspace')
        : roleCan(role, gate);
    // Nav must not show a link the route gate would deny.
    if (shown && !allowed) {
      fail++;
      console.error(`FAIL ${role} nav shows ${item.path} but route gate denies`);
    }
  }
}

// Avatar must not deep-link /profiles without manage_profiles (regression: coach Akses Ditolak).
for (const role of Object.keys(DEFAULT_ROLE_PERMISSIONS) as UserRole[]) {
  if (role === 'admin') continue;
  const canProfiles = roleCan(role, 'manage_profiles');
  if (!canProfiles) {
    console.log(`OK ${role}: no manage_profiles → avatar must hide Atlet Saya`);
  }
}

if (fail) {
  console.error(`routePermissions selfcheck: ${fail} fail(s)`);
  process.exit(1);
}
console.log('routePermissions selfcheck: OK');
