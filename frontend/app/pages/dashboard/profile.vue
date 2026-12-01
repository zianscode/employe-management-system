<script setup lang="ts">
import type { PasswordData, ProfileData } from '#shared/types/profile.types'
import { type Field, validateFields } from '~/utils/fields'
const api = useApi()
const { refresh: refreshSession } = useSession()
const { busy, submit } = useFeedback()
const tab = ref('profile')
const checkingAvatar = ref(false)
const { data, pending, refresh } = await useAsyncData('profile-information', api.getProfile)
const state = ref<ProfileData>()
watchEffect(() => { if (data.value?.data) state.value = { ...data.value.data } })
const groups: { title: string; fields: Field<ProfileData>[] }[] = [
  { title: 'Data pribadi', fields: [
    { name: 'namaLengkap', label: 'Nama lengkap', required: true }, { name: 'email', label: 'Email', type: 'email', required: true },
    { name: 'nomorTelepon', label: 'Telepon', type: 'tel' }, { name: 'jenisKelamin', label: 'Jenis kelamin', type: 'select', items: [{ value: 'MALE', label: 'Laki-laki' }, { value: 'FEMALE', label: 'Perempuan' }] },
    { name: 'tempatLahir', label: 'Tempat lahir' }, { name: 'tanggalLahir', label: 'Tanggal lahir', type: 'date' }, { name: 'alamat', label: 'Alamat', type: 'textarea' }
  ] },
  { title: 'Identitas dan rekening', fields: [
    { name: 'nik', label: 'NIK', inputmode: 'numeric', pattern: /^\d{16}$/, hint: '16 digit' },
    { name: 'npwp', label: 'NPWP', inputmode: 'numeric', pattern: /^\d{15,16}$/, hint: '15 atau 16 digit' },
    { name: 'bankName', label: 'Bank' }, { name: 'bankAccount', label: 'Nomor rekening', inputmode: 'numeric', pattern: /^\d{10,18}$/ }, { name: 'bankHolderName', label: 'Atas nama' }
  ] },
  { title: 'Kontak darurat', fields: [{ name: 'emergencyName', label: 'Nama' }, { name: 'emergencyRelation', label: 'Hubungan' }, { name: 'emergencyPhone', label: 'Telepon', type: 'tel' }] },
  { title: 'Pendidikan dan keahlian', fields: [{ name: 'education', label: 'Pendidikan terakhir', type: 'textarea' }, { name: 'skills', label: 'Keahlian', type: 'textarea', hint: 'Pisahkan dengan koma' }, { name: 'bio', label: 'Tentang saya', type: 'textarea' }] }
]
const employment = computed(() => state.value ? [
  { label: 'NIP', value: state.value.idKaryawan }, { label: 'Divisi', value: state.value.departemen },
  { label: 'Jabatan', value: state.value.jabatan }, { label: 'Bergabung', value: state.value.tanggalBergabung }
] : [])
const validate = () => state.value ? validateFields(groups.flatMap(group => group.fields), state.value) : []
async function save() {
  if (!state.value || checkingAvatar.value) return
  const profile = { ...state.value }
  await submit(() => api.updateProfile(profile), async () => { await Promise.all([refresh(), refreshSession(true)]) })
}
const passwordVersion = ref(0)
async function savePassword(input: PasswordData) {
  await submit(() => api.updatePassword(input), async () => { passwordVersion.value++; await refreshSession(true) })
}
</script>
<template>
  <div class="space-y-4">
    <SharedPageHeading title="Profil saya" description="Perbarui data pribadi dan keamanan akun." />
    <UTabs v-model="tab" :items="[{ label: 'Profil', value: 'profile' }, { label: 'Password', value: 'password' }]" :content="false" />
    <UCard v-if="tab === 'password'">
      <template #header>Ubah password</template>
      <AuthPasswordForm :key="passwordVersion" :busy="busy" @submit="savePassword" />
    </UCard>
    <USkeleton v-else-if="pending" class="h-80" />
    <UAlert v-else-if="!state" color="error" variant="soft" icon="i-lucide-circle-alert" :description="data?.message || 'Profil tidak dapat dibuka'" />
    <UForm v-else :state="state" :validate="validate" class="grid items-start gap-4 lg:grid-cols-[22rem_minmax(0,1fr)] xl:grid-cols-[24rem_minmax(0,1fr)]" @submit="save">
      <UCard as="aside" class="lg:sticky lg:top-22" aria-label="Ringkasan profil">
        <SharedAvatarUpload v-model="state.avatar" v-model:checking="checkingAvatar" :name="state.namaLengkap" stacked>
          <p class="text-lg font-semibold text-pretty text-highlighted">{{ state.namaLengkap || 'Nama belum diisi' }}</p>
          <p class="mt-0.5 text-sm text-muted">{{ state.jabatan }}</p>
        </SharedAvatarUpload>
        <dl class="mt-6 space-y-3 rounded-2xl bg-muted p-4 text-sm">
          <div v-for="item in employment" :key="item.label" class="flex justify-between gap-3">
            <dt class="shrink-0 text-muted">{{ item.label }}</dt>
            <dd class="min-w-0 text-right font-medium break-all text-highlighted tabular-nums">{{ item.value || '—' }}</dd>
          </div>
        </dl>
        <p class="mt-3 text-xs text-muted">NIP, divisi, dan jabatan hanya bisa diubah HR.</p>
      </UCard>
      <div class="min-w-0 space-y-4">
        <UCard v-for="group in groups" :key="group.title">
          <template #header>{{ group.title }}</template>
          <SharedFields v-model="state" :fields="group.fields" />
        </UCard>
        <SharedFormActions>
          <UButton type="submit" :loading="busy" :disabled="checkingAvatar">Simpan perubahan</UButton>
        </SharedFormActions>
      </div>
    </UForm>
  </div>
</template>
