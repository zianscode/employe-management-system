<script setup lang="ts">
import { CITIES, COUNTRY_OPTIONS, STEPS, SUGGESTED_SKILLS, type OnboardingFormData } from '#shared/constants/onboarding'
import { type Field, validateFields } from '~/utils/fields'
import { toDateKey } from '#shared/utils/date'

definePageMeta({ layout: 'auth', authWide: true })
const api = useApi()
const { refresh, logout, user } = useSession()
const { busy, submit } = useFeedback()
const step = ref(0)
const country = ref('+62')
const skills = ref<string[]>([])
const avatar = ref('')
const checkingAvatar = ref(false)
const state = ref<OnboardingFormData>({
  phone: '', gender: '', placeOfBirth: '', birthDate: '', address: '', identityNumber: '', npwpNumber: '',
  bankName: '', bankAccount: '', bankHolderName: '', emergencyName: '', emergencyRelation: '', emergencyPhone: '',
  eduLevel: '', eduMajor: '', eduUniv: '', eduStartYear: '', eduEndYear: '', bio: ''
})
const bankDigits: Record<string, number> = { BCA: 10, Mandiri: 13, BNI: 10, BRI: 15, BTN: 16, 'CIMB Niaga': 13, Permata: 10 }
const years = Array.from({ length: 41 }, (_, i) => String(2030 - i))
const gender = [{ label: 'Laki-laki', value: 'MALE' }, { label: 'Perempuan', value: 'FEMALE' }]
const fieldSets = computed<Field<OnboardingFormData>[][]>(() => [[
  { name: 'phone', label: 'Nomor WhatsApp', type: 'tel', required: true, pattern: /^\d{8,13}$/, hint: '8–13 digit tanpa kode negara' },
  { name: 'gender', label: 'Jenis kelamin', type: 'select', items: gender, required: true },
  { name: 'placeOfBirth', label: 'Tempat lahir', type: 'combobox', items: choice(CITIES), required: true },
  { name: 'birthDate', label: 'Tanggal lahir', type: 'date', max: toDateKey(), required: true },
  { name: 'address', label: 'Alamat lengkap', type: 'textarea', required: true }
], [
  { name: 'identityNumber', label: 'NIK (KTP)', inputmode: 'numeric', maxLength: 16, pattern: /^\d{16}$/, hint: '16 digit', required: true },
  { name: 'npwpNumber', label: 'NPWP', inputmode: 'numeric', maxLength: 16, pattern: /^\d{15,16}$/, hint: 'Opsional, 15 atau 16 digit' },
  { name: 'bankName', label: 'Bank', type: 'select', items: choice([...Object.keys(bankDigits), 'Lainnya']), required: true },
  { name: 'bankAccount', label: 'Nomor rekening', inputmode: 'numeric', maxLength: 18, required: true,
    pattern: bankDigits[state.value.bankName] ? new RegExp('^\\d{' + bankDigits[state.value.bankName] + '}$') : /^\d{10,18}$/,
    hint: bankDigits[state.value.bankName] ? bankDigits[state.value.bankName] + ' digit' : '10–18 digit' },
  { name: 'bankHolderName', label: 'Nama pemilik rekening', required: true }
], [
  { name: 'emergencyName', label: 'Nama kontak darurat', required: true },
  { name: 'emergencyRelation', label: 'Hubungan', type: 'select', items: choice(['Orang Tua', 'Pasangan', 'Saudara Kandung', 'Anak', 'Keluarga Besar', 'Teman / Kerabat']), required: true },
  { name: 'emergencyPhone', label: 'Nomor telepon darurat', type: 'tel', required: true, pattern: /^\d{9,}$/, hint: 'Minimal 9 digit' }
], [
  { name: 'eduLevel', label: 'Jenjang pendidikan', type: 'select', items: choice(['SMA/SMK', 'D3', 'S1', 'S2', 'S3']), required: true },
  { name: 'eduMajor', label: 'Jurusan atau bidang studi', required: true },
  { name: 'eduUniv', label: 'Sekolah atau universitas', required: true },
  { name: 'eduStartYear', label: 'Tahun masuk', type: 'combobox', items: choice(years), required: true },
  { name: 'eduEndYear', label: 'Tahun lulus', type: 'combobox', items: choice(years), required: true },
  { name: 'bio', label: 'Tentang saya', type: 'textarea' }
]])
const fields = computed(() => fieldSets.value[step.value] ?? [])
const validate = () => validateFields(fields.value, state.value)
async function save() {
  if (checkingAvatar.value) return
  if (step.value < STEPS.length - 1) { step.value++; return }
  const form = new FormData()
  for (const [name, input] of Object.entries(state.value)) {
    if (!name.startsWith('edu')) form.set(name, name === 'phone' ? country.value + input : input)
  }
  const { eduLevel, eduMajor, eduUniv, eduStartYear, eduEndYear } = state.value
  form.set('education', `${eduLevel} ${eduMajor} - ${eduUniv} (${eduStartYear} - ${eduEndYear})`)
  form.set('skills', skills.value.join(', '))
  if (avatar.value) form.set('avatar', avatar.value)
  await submit(() => api.completeOnboarding(form), async () => { await refresh(true); await navigateTo('/dashboard') })
}
async function exit() { await submit(logout, async () => { await navigateTo('/login') }) }
</script>
<template>
  <div class="space-y-8">
    <SharedPageHeading title="Lengkapi profil Anda" description="Isi data karyawan sebelum memakai dashboard EMS." />
    <UStepper :model-value="step" :items="STEPS" disabled />
    <UForm :state="state" :validate="validate" class="space-y-5" @submit="save">
      <UCard variant="subtle" :ui="{ root: 'bg-muted ring-0 divide-y-0' }">
        <template #header>{{ STEPS[step]?.title }}</template>
        <div class="space-y-4">
          <SharedAvatarUpload v-if="step === 0" v-model="avatar" v-model:checking="checkingAvatar" :name="user?.name || undefined" />
          <UFormField v-if="step === 0" label="Kode negara">
            <USelect v-model="country" class="w-full sm:w-72" :items="COUNTRY_OPTIONS.map(option => ({ label: option.name + ' ' + option.code, value: option.code }))" />
          </UFormField>
          <SharedFields v-model="state" :fields="fields" />
          <UFormField v-if="step === 3" label="Keahlian">
            <USelectMenu v-model="skills" :items="SUGGESTED_SKILLS" multiple class="w-full" placeholder="Pilih keahlian" />
          </UFormField>
        </div>
      </UCard>
      <div class="flex flex-wrap justify-between gap-3">
        <UButton v-if="step" type="button" color="neutral" variant="outline" @click="step--">Sebelumnya</UButton>
        <UButton v-else type="button" color="neutral" variant="ghost" @click="exit">Keluar</UButton>
        <UButton type="submit" :loading="busy" :disabled="checkingAvatar">{{ step < STEPS.length - 1 ? 'Lanjutkan' : 'Simpan profil' }}</UButton>
      </div>
    </UForm>
  </div>
</template>
