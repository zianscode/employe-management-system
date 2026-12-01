<script setup lang="ts">
import type { CompanySetting } from '#shared/types/settings.types'
import { JKK_RISK_GROUPS } from '#shared/constants/payroll'
import { type Field, validateFields } from '~/utils/fields'
const api = useApi()
const { busy, submit } = useFeedback()
const { data, pending, refresh } = await useAsyncData('company-settings', api.getCompanySetting)
const form = ref<CompanySetting>()
watchEffect(() => { if (data.value?.data) form.value = { ...data.value.data } })
const groups: { label: string; fields: Field<CompanySetting>[] }[] = [
  { label: 'Identitas perusahaan', fields: [
    { name: 'companyName', label: 'Nama perusahaan', required: true }, { name: 'companyCode', label: 'Kode perusahaan' },
    { name: 'npwp', label: 'NPWP' }, { name: 'phone', label: 'Telepon', type: 'tel' }
  ] },
  { label: 'Jam kerja dan cuti', fields: [
    { name: 'workStartTime', label: 'Jam masuk', type: 'time', required: true },
    { name: 'workEndTime', label: 'Jam pulang', type: 'time', required: true },
    { name: 'lateToleranceMinutes', label: 'Toleransi terlambat (menit)', type: 'number', min: 0, required: true },
    { name: 'overtimeRatePerHour', label: 'Tarif lembur per jam (Rp)', type: 'number', min: 0, required: true },
    { name: 'workingDaysPerMonth', label: 'Hari kerja per bulan', type: 'number', min: 1, max: 31, required: true },
    { name: 'annualLeaveQuota', label: 'Jatah cuti tahunan (hari)', type: 'number', min: 0, required: true }
  ] },
  { label: 'BPJS', fields: [
    { name: 'jkkRateBps', label: 'Kelompok risiko JKK', type: 'select', numeric: true, items: JKK_RISK_GROUPS.map(row => ({ label: row.label, value: String(row.bps) })) },
    { name: 'bpjsMinimumWage', label: 'Upah minimum / UMK (Rp)', type: 'number', min: 0, hint: 'Isi 0 jika tidak dipakai.' },
    { name: 'bpjsKesehatanWageCap', label: 'Batas upah BPJS Kesehatan (Rp)', type: 'number', min: 0, required: true },
    { name: 'jpWageCap', label: 'Batas upah Jaminan Pensiun (Rp)', type: 'number', min: 0, required: true }
  ] }
]
const validate = () => form.value ? validateFields(groups.flatMap(group => group.fields), form.value) : []
async function save() {
  if (form.value) {
    const setting = { ...form.value }
    await submit(() => api.updateCompanySetting(setting), async () => { await refresh() })
  }
}
</script>
<template>
  <USkeleton v-if="pending" class="h-56" />
  <UAlert v-else-if="!form" color="error" variant="soft" icon="i-lucide-circle-alert" :description="data?.message || 'Pengaturan perusahaan tidak dapat dimuat'" />
  <UForm v-else :state="form" :validate="validate" class="space-y-4" @submit="save">
    <UCard v-for="group in groups" :key="group.label">
      <template #header>{{ group.label }}</template>
      <SharedFields v-model="form" :fields="group.fields" />
    </UCard>
    <SharedFormActions>
      <UButton type="submit" :loading="busy">Simpan pengaturan</UButton>
    </SharedFormActions>
  </UForm>
</template>
