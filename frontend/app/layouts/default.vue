<script setup lang="ts">
import { APPROVER_ROLES, isAdminRole, type RoleName } from '#shared/constants/roles'
import type { CommandPaletteGroup, CommandPaletteItem } from '@nuxt/ui'
import type { Employee } from '#shared/types/employee.types'

const route = useRoute()
const { user, logout } = useSession()
const api = useApi()
const toast = useToast()
const menuOpen = ref(false)
const bellOpen = ref(false)
const search = ref(false)
const exiting = ref(false)
const leaving = ref(false)
const people = ref<Employee[] | null>(null)
const role = computed(() => user.value?.role || 'EMPLOYEE')
const roleNames: Record<string, string> = { SUPER_ADMIN: 'Super admin', HR: 'HR', MANAGER: 'Manajer', EMPLOYEE: 'Karyawan' }
const links = computed(() => navigationFor(role.value))
const work = computed(() => links.value.filter(link => link.area === 'work'))
const account = computed(() => links.value.filter(link => link.area === 'account'))
const approver = computed(() => APPROVER_ROLES.includes(role.value as RoleName))
const { data: pending, refresh: refreshPending } = useAsyncData('navigation-approvals', async () => {
  if (!approver.value) return { leave: 0, attendanceCorrection: 0 }
  return (await api.getPendingApprovals()).data ?? { leave: 0, attendanceCorrection: 0 }
})
const waiting = computed(() => (pending.value?.leave ?? 0) + (pending.value?.attendanceCorrection ?? 0))
const approvals = computed(() => [
  { label: 'Pengajuan cuti', icon: 'i-lucide-calendar-days', to: '/dashboard/leave', count: pending.value?.leave ?? 0 },
  { label: 'Koreksi absensi', icon: 'i-lucide-clock', to: '/dashboard/attendance#koreksi', count: pending.value?.attendanceCorrection ?? 0 }
].filter(item => item.count))
watch(() => route.fullPath, () => {
  menuOpen.value = false
  bellOpen.value = false
  void refreshPending()
})
watch(search, async (value) => {
  if (value && isAdminRole(role.value) && !people.value) people.value = (await api.getEmployees()).data ?? []
})
function active(to: string) {
  return isActiveLink(route.path, to)
}
async function signOut() {
  leaving.value = true
  const result = await logout()
  leaving.value = false
  if (result.success) {
    exiting.value = false
    await navigateTo('/login')
  } else toast.add({ title: result.message, color: 'error' })
}
const leaveRequest = useState('leave-request', () => 0)
function requestLeave() {
  search.value = false
  if (route.path === '/dashboard/leave') leaveRequest.value++
  else void navigateTo('/dashboard/leave#ajukan-cuti')
}
function go(path: string) {
  search.value = false
  void navigateTo(path)
}
const groups = computed<CommandPaletteGroup<CommandPaletteItem>[]>(() => [
  { id: 'pages', label: 'Halaman', items: links.value.map(link => ({ label: link.label, icon: link.icon, onSelect: () => go(link.to) })) },
  { id: 'actions', label: 'Aksi cepat', items: [
    { label: 'Ajukan cuti', icon: 'i-lucide-calendar-plus', onSelect: requestLeave },
    ...(isAdminRole(role.value) ? [
      { label: 'Tambah karyawan', icon: 'i-lucide-user-plus', onSelect: () => go('/dashboard/employees/new') },
      { label: 'Hitung gaji', icon: 'i-lucide-calculator', onSelect: () => go('/dashboard/salary') }
    ] : []),
    { label: 'Keluar', icon: 'i-lucide-log-out', onSelect: () => { search.value = false; exiting.value = true } }
  ] },
  { id: 'people', label: 'Karyawan', items: (people.value ?? []).map(person => ({ label: person.name, suffix: person.nip, icon: 'i-lucide-user-round', onSelect: () => go('/dashboard/employees/' + person.id) })) }
])
defineShortcuts({ meta_k: () => { search.value = !search.value } })
const railItem = 'grid size-10 place-items-center rounded-full outline-primary/40 transition-colors focus-visible:outline-2'
</script>

<template>
  <div class="min-h-dvh">
    <a href="#utama" class="sr-only z-50 rounded-full bg-pill px-4 py-2 text-on-pill focus:not-sr-only focus:fixed focus:top-3 focus:left-3">Lewati ke konten utama</a>

    <header class="print-hidden sticky top-0 z-40 bg-canvas">
      <div class="mx-auto flex h-18 max-w-[100rem] items-center gap-3 px-4 sm:px-6 lg:grid lg:grid-cols-[1fr_auto_1fr] lg:gap-4">
        <NuxtLink to="/dashboard" class="flex w-fit shrink-0 items-center rounded-full bg-default py-1.5 ps-1.5 pe-4 outline-primary/40 focus-visible:outline-2" aria-label="EMS, buka Dashboard">
          <SharedBrand />
        </NuxtLink>

        <nav aria-label="Navigasi utama" class="hidden lg:block">
          <ul class="flex items-center gap-0.5 rounded-full bg-default p-1.5">
            <li v-for="link in work" :key="link.to">
              <NuxtLink
                :to="link.to"
                :aria-current="active(link.to) ? 'page' : undefined"
                class="flex items-center rounded-full px-3.5 py-2 text-sm font-medium whitespace-nowrap outline-primary/40 transition-colors focus-visible:outline-2 xl:px-4"
                :class="active(link.to) ? 'bg-pill text-on-pill' : 'text-muted hover:bg-muted hover:text-highlighted'"
              >
                {{ link.label }}
              </NuxtLink>
            </li>
          </ul>
        </nav>

        <div class="ms-auto flex items-center gap-2 lg:justify-self-end">
          <div class="flex items-center gap-0.5 rounded-full bg-default p-1.5">
            <UTooltip text="Cari halaman, aksi, atau karyawan" :kbds="['meta', 'K']">
              <UButton color="neutral" variant="ghost" icon="i-lucide-search" aria-label="Cari" @click="search = true" />
            </UTooltip>
            <UPopover v-if="approver" v-model:open="bellOpen" :content="{ align: 'end', sideOffset: 10 }">
              <UButton
                color="neutral"
                variant="ghost"
                icon="i-lucide-bell"
                class="relative"
                :aria-label="waiting ? waiting + ' pengajuan menunggu persetujuan Anda' : 'Persetujuan'"
              >
                <span v-if="waiting" class="absolute top-1.5 right-2 size-2 rounded-full bg-error ring-2 ring-(--ui-bg)" aria-hidden="true" />
              </UButton>
              <template #content>
                <div class="w-72 p-2">
                  <p class="px-2 pt-1 pb-2 text-sm font-semibold text-highlighted">Menunggu persetujuan Anda</p>
                  <ul v-if="approvals.length" class="space-y-1">
                    <li v-for="item in approvals" :key="item.to">
                      <NuxtLink :to="item.to" class="flex items-center gap-3 rounded-xl p-2 outline-primary/40 transition-colors hover:bg-muted focus-visible:outline-2">
                        <span class="grid size-9 shrink-0 place-items-center rounded-full bg-muted text-highlighted"><UIcon :name="item.icon" class="size-[18px]" aria-hidden="true" /></span>
                        <span class="flex-1 text-sm text-default">{{ item.label }}</span>
                        <span class="rounded-full bg-error/10 px-2 py-0.5 text-xs font-semibold text-error tabular-nums">{{ item.count }}</span>
                      </NuxtLink>
                    </li>
                  </ul>
                  <p v-else class="px-2 pb-2 text-sm text-muted">Tidak ada pengajuan yang perlu Anda setujui.</p>
                </div>
              </template>
            </UPopover>
            <UButton class="lg:hidden" color="neutral" variant="ghost" icon="i-lucide-menu" aria-label="Buka menu" @click="menuOpen = true" />
          </div>
          <NuxtLink
            v-if="user"
            to="/dashboard/profile"
            class="hidden items-center gap-2.5 rounded-full bg-default p-1.5 outline-primary/40 focus-visible:outline-2 lg:flex xl:pe-4"
            :aria-label="'Profil saya, ' + (user.name || user.email)"
          >
            <UAvatar :src="user.image || undefined" :alt="user.name || user.email" size="md" />
            <span class="hidden min-w-0 leading-tight xl:block">
              <span class="block max-w-40 truncate text-sm font-semibold text-highlighted">{{ user.name || user.email }}</span>
              <span class="block text-xs text-muted">{{ roleNames[user.role] }}</span>
            </span>
          </NuxtLink>
        </div>
      </div>
    </header>

    <div class="mx-auto flex max-w-[100rem] gap-6 px-4 pb-16 sm:px-6">
      <div class="hidden w-13 shrink-0 lg:block" aria-hidden="true" />
      <aside class="print-hidden fixed top-22 bottom-6 left-[max(1.5rem,calc((100%_-_100rem)/2_+_1.5rem))] z-30 hidden w-13 flex-col items-center gap-4 lg:flex" aria-label="Akun">
        <nav class="flex flex-col gap-1 rounded-full bg-default p-1.5" aria-label="Akun">
          <UTooltip v-for="link in account" :key="link.to" :text="link.label" :content="{ side: 'right' }">
            <NuxtLink
              :to="link.to"
              :aria-label="link.label"
              :aria-current="active(link.to) ? 'page' : undefined"
              :class="[railItem, active(link.to) ? 'bg-pill text-on-pill' : 'text-muted hover:bg-muted hover:text-highlighted']"
            >
              <UIcon :name="link.icon" class="size-5" aria-hidden="true" />
            </NuxtLink>
          </UTooltip>
        </nav>
        <div class="mt-auto rounded-full bg-default p-1.5">
          <UTooltip text="Keluar" :content="{ side: 'right' }">
            <UButton color="neutral" variant="ghost" icon="i-lucide-log-out" aria-label="Keluar" class="size-10 justify-center text-muted hover:bg-error/10 hover:text-error" @click="exiting = true" />
          </UTooltip>
        </div>
      </aside>

      <main id="utama" tabindex="-1" class="min-w-0 flex-1 space-y-6 pt-3 outline-none">
        <slot />
      </main>
    </div>

    <USlideover v-model:open="menuOpen" title="Menu" description="Pindah halaman atau keluar dari EMS.">
      <template #body>
        <div class="flex min-h-full flex-col gap-6">
          <NuxtLink v-if="user" to="/dashboard/profile" class="flex items-center gap-3 rounded-2xl bg-muted p-3 outline-primary/40 focus-visible:outline-2">
            <UAvatar :src="user.image || undefined" :alt="user.name || user.email" size="lg" />
            <span class="min-w-0 leading-tight">
              <span class="block truncate font-semibold text-highlighted">{{ user.name || user.email }}</span>
              <span class="mt-0.5 block text-sm text-muted">{{ roleNames[user.role] }}</span>
            </span>
          </NuxtLink>
          <nav aria-label="Navigasi utama">
            <ul class="space-y-1">
              <li v-for="link in links" :key="link.to">
                <NuxtLink
                  :to="link.to"
                  :aria-current="active(link.to) ? 'page' : undefined"
                  class="flex items-center gap-3 rounded-full px-4 py-2.5 text-sm font-medium outline-primary/40 focus-visible:outline-2"
                  :class="active(link.to) ? 'bg-pill text-on-pill' : 'text-default hover:bg-muted'"
                >
                  <UIcon :name="link.icon" class="size-5 shrink-0" aria-hidden="true" />{{ link.label }}
                </NuxtLink>
              </li>
            </ul>
          </nav>
          <div class="mt-auto space-y-3">
            <UButton block color="neutral" variant="outline" icon="i-lucide-log-out" @click="exiting = true">Keluar</UButton>
          </div>
        </div>
      </template>
    </USlideover>

    <UModal v-model:open="search" title="Cari" description="Cari halaman, aksi cepat, atau karyawan">
      <template #content><UCommandPalette :groups="groups" placeholder="Cari halaman, aksi, atau karyawan…" /></template>
    </UModal>
    <SharedConfirm v-model:open="exiting" title="Keluar dari EMS?" description="Anda perlu login lagi untuk membuka dashboard." label="Keluar" :busy="leaving" @confirm="signOut" />
  </div>
</template>
