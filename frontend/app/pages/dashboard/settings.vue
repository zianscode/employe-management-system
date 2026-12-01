<script setup lang="ts">
import { isAdminRole } from '#shared/constants/roles'
import { LOGIN_LOCK_MINUTES, MAX_FAILED_LOGIN_ATTEMPTS } from '#shared/constants/security'
import { PASSWORD_RULE_TEXT } from '#shared/utils/password-policy'
const { user, logout } = useSession()
const { busy, submit } = useFeedback()
const admin = computed(() => isAdminRole(user.value?.role))
const active = ref(admin.value ? 'company' : 'session')
const tabs = computed(() => [
  ...(admin.value ? [
    { label: 'Perusahaan', value: 'company' }, { label: 'Hari libur', value: 'holidays' }, { label: 'Pengguna', value: 'users' },
    { label: 'Keamanan', value: 'security' }, { label: 'Riwayat aktivitas', value: 'activity' }
  ] : []), { label: 'Sesi', value: 'session' }
])
const confirm = ref(false)
async function exit() { await submit(logout, async () => { await navigateTo('/login') }) }
</script>

<template>
  <div class="space-y-4">
    <SharedPageHeading title="Pengaturan" :description="admin ? 'Kelola perusahaan dan pengaturan sistem.' : 'Kelola sesi akun Anda.'" />
    <UTabs v-model="active" :items="tabs" :content="false" />
    <SettingsCompany v-if="admin && active === 'company'" />
    <SettingsHolidays v-else-if="admin && active === 'holidays'" />
    <SettingsUsers v-else-if="admin && active === 'users'" />
    <SettingsAudit v-else-if="admin && active === 'activity'" />
    <UCard v-else-if="admin && active === 'security'">
      <template #header>Kebijakan keamanan</template>
      <SharedDescriptions
        :columns="3"
        :items="[
          { label: 'Password', value: PASSWORD_RULE_TEXT },
          { label: 'Batas login gagal', value: 'Akun dikunci ' + LOGIN_LOCK_MINUTES + ' menit setelah ' + MAX_FAILED_LOGIN_ATTEMPTS + ' kali salah password' },
          { label: 'Akun baru', value: 'Wajib mengganti password sementara saat login pertama' },
          { label: 'Registrasi', value: 'Akun dibuat HR atau Admin dari menu Karyawan' },
          { label: 'Karyawan keluar', value: 'Akun karyawan berstatus Resign atau Diberhentikan tidak dapat login' }
        ]"
      />
    </UCard>
    <UCard v-else>
      <template #header>Sesi akun</template>
      <div class="flex flex-wrap items-center justify-between gap-4">
        <div class="flex min-w-0 items-center gap-3">
          <UAvatar :src="user?.image || undefined" :alt="user?.name || user?.email" size="lg" />
          <div class="min-w-0">
            <p class="truncate font-semibold text-highlighted">{{ user?.name || user?.email }}</p>
            <p class="truncate text-sm text-muted">{{ user?.email }}</p>
          </div>
        </div>
        <div class="flex flex-wrap items-center gap-4">
          <p class="text-sm text-muted">Keluar dari perangkat ini jika Anda memakai komputer bersama.</p>
          <UButton color="error" variant="soft" icon="i-lucide-log-out" @click="confirm = true">Keluar</UButton>
        </div>
      </div>
    </UCard>
    <SharedConfirm v-model:open="confirm" title="Keluar dari EMS?" description="Anda perlu login lagi untuk membuka dashboard." label="Keluar" :busy="busy" danger @confirm="exit" />
  </div>
</template>
