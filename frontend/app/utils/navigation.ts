import { canAccessRoute, isAdminRole } from '#shared/constants/roles'

export interface NavigationLink {
  label: string
  to: string
  icon: string
  area: 'work' | 'account'
}

export function navigationFor(role: string): NavigationLink[] {
  const links: NavigationLink[] = [
    { label: 'Dashboard', to: '/dashboard', icon: 'i-lucide-layout-grid', area: 'work' },
    { label: 'Karyawan', to: '/dashboard/employees', icon: 'i-lucide-users', area: 'work' },
    { label: 'Organisasi', to: '/dashboard/organization', icon: 'i-lucide-building-2', area: 'work' },
    { label: 'Absensi', to: '/dashboard/attendance', icon: 'i-lucide-clock', area: 'work' },
    { label: 'Cuti', to: '/dashboard/leave', icon: 'i-lucide-calendar-days', area: 'work' },
    { label: isAdminRole(role) ? 'Penggajian' : 'Gaji', to: '/dashboard/salary', icon: 'i-lucide-wallet', area: 'work' },
    { label: 'Laporan', to: '/dashboard/reports', icon: 'i-lucide-chart-column', area: 'work' },
    { label: 'Profil saya', to: '/dashboard/profile', icon: 'i-lucide-user-round', area: 'account' },
    { label: 'Pengaturan', to: '/dashboard/settings', icon: 'i-lucide-settings', area: 'account' }
  ]
  return links.filter(link => canAccessRoute(link.to, role))
}

export function isActiveLink(path: string, to: string) {
  return to === '/dashboard' ? path === to : path === to || path.startsWith(to + '/')
}
