<script setup lang="ts">
import { formatCurrency } from '#shared/utils/format'
import { isAdminRole } from '#shared/constants/roles'

const route = useRoute()
const api = useApi()
const { user } = useSession()
const back = computed(() => ({ label: isAdminRole(user.value?.role) ? 'Penggajian' : 'Gaji', to: '/dashboard/salary' }))
const id = computed(() => String(route.params.id))
const { data, pending } = await useAsyncData(() => 'salary-slip:' + id.value, () => api.getSalarySlip(id.value))
const slip = computed(() => data.value?.data)
const paid = computed(() => slip.value?.status === 'Dibayar')
const sections = computed(() => !slip.value ? [] : [
  { label: 'Pendapatan', lines: slip.value.earnings, total: slip.value.totalEarnings },
  { label: 'Potongan', lines: slip.value.deductions, total: slip.value.totalDeductions },
  { label: 'Iuran ditanggung perusahaan', lines: slip.value.employerContributions, total: null }
])
const identity = computed(() => !slip.value ? [] : [
  { label: 'Nama', value: slip.value.employee.name }, { label: 'NIP', value: slip.value.employee.nip },
  { label: 'Jabatan', value: slip.value.employee.position }, { label: 'Divisi', value: slip.value.employee.department },
  { label: 'Status PTKP', value: slip.value.employee.ptkp }, { label: 'NPWP', value: slip.value.employee.npwp }
])
function print() { window.print() }
</script>

<template>
  <div class="space-y-4">
    <USkeleton v-if="pending" class="h-96" />
    <template v-else-if="!slip">
      <SharedPageHeading title="Slip gaji tidak dapat dibuka" :back="back" />
      <UAlert color="error" variant="soft" icon="i-lucide-circle-alert" :description="data?.message || 'Slip ini tidak tersedia untuk akun Anda.'" />
    </template>
    <template v-else>
      <SharedPageHeading :title="'Slip gaji ' + slip.periodLabel" :description="slip.employee.name" :back="back">
        <template #actions><UButton icon="i-lucide-printer" color="neutral" variant="outline" @click="print">Cetak atau simpan PDF</UButton></template>
      </SharedPageHeading>

      <UCard as="article" :ui="{ root: 'print:rounded-none', body: 'space-y-6 print:p-0' }">
        <header class="flex flex-wrap items-start justify-between gap-4">
          <div class="flex items-center gap-3">
            <SharedBrand compact />
            <div>
              <p class="font-semibold text-highlighted">{{ slip.companyName }}</p>
              <p v-if="slip.companyNpwp" class="text-sm text-muted">NPWP {{ slip.companyNpwp }}</p>
            </div>
          </div>
          <UBadge :color="paid ? 'success' : 'warning'" variant="soft" size="lg">{{ paid ? 'Dibayar' : 'Belum dibayar' }}</UBadge>
        </header>

        <dl class="grid grid-cols-2 gap-2 rounded-2xl bg-muted p-2 sm:grid-cols-3 xl:grid-cols-6 print:grid-cols-3 print:bg-transparent print:p-0">
          <div v-for="item in identity" :key="item.label" class="rounded-xl bg-default p-3 print:ring-1 print:ring-black/10">
            <dt class="text-xs text-muted">{{ item.label }}</dt>
            <dd class="mt-1 text-sm font-semibold break-words text-highlighted">{{ item.value || '—' }}</dd>
          </div>
        </dl>

        <div class="grid gap-6 md:grid-cols-2 xl:grid-cols-3">
          <section v-for="section in sections" :key="section.label" :class="section.total === null ? 'md:col-span-2 xl:col-span-1' : ''">
            <h2 class="text-sm font-semibold text-highlighted">{{ section.label }}</h2>
            <dl class="mt-3 divide-y divide-default overflow-hidden rounded-2xl ring ring-default">
              <div v-for="line in section.lines" :key="line.label" class="flex justify-between gap-4 px-4 py-3 text-sm">
                <dt class="text-default">{{ line.label }}</dt>
                <dd class="text-highlighted tabular-nums">{{ formatCurrency(line.amount) }}</dd>
              </div>
              <p v-if="!section.lines.length" class="px-4 py-3 text-sm text-muted">Tidak ada komponen</p>
              <div v-if="section.total !== null" class="flex justify-between gap-4 bg-muted px-4 py-3 text-sm font-semibold text-highlighted">
                <dt>Total {{ section.label.toLowerCase() }}</dt>
                <dd class="tabular-nums">{{ formatCurrency(section.total) }}</dd>
              </div>
            </dl>
          </section>
        </div>

        <section class="surface-highlight grid gap-6 rounded-2xl p-5 sm:p-6 lg:grid-cols-[1fr_auto] lg:items-end print:bg-none print:text-black print:ring-1 print:ring-black/20">
          <div>
            <h2 class="text-sm text-white/80 print:text-black">Gaji bersih</h2>
            <p class="mt-2 text-[2rem]/none font-semibold tracking-[-0.02em] sm:text-[2.5rem]/none">{{ formatCurrency(slip.netPay) }}</p>
          </div>
          <dl class="grid gap-x-10 gap-y-4 text-sm sm:grid-cols-3">
            <div>
              <dt class="text-white/70 print:text-black">Penghasilan kena pajak</dt>
              <dd class="mt-1 font-semibold tabular-nums">{{ formatCurrency(slip.taxableIncome) }}</dd>
            </div>
            <div>
              <dt class="text-white/70 print:text-black">Metode PPh 21</dt>
              <dd class="mt-1 font-semibold">{{ slip.pph21Method || '—' }}</dd>
            </div>
            <div>
              <dt class="text-white/70 print:text-black">Tanggal dibayar</dt>
              <dd class="mt-1 font-semibold">{{ slip.paidAt || 'Belum dibayar' }}</dd>
            </div>
          </dl>
        </section>
      </UCard>
    </template>
  </div>
</template>
