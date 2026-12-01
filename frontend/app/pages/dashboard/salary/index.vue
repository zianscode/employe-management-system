<script setup lang="ts">
import type { DropdownMenuItem, TableColumn } from '@nuxt/ui'
import type { SalaryRecord } from '#shared/types/salary.types'
import { isAdminRole } from '#shared/constants/roles'
import { toDateKey } from '#shared/utils/date'
import { formatCurrency } from '#shared/utils/format'

const api = useApi()
const { user } = useSession()
const { busy, submit } = useFeedback()
const toast = useToast()
const admin = computed(() => isAdminRole(user.value?.role))
const thisMonth = toDateKey().slice(0, 7)
const period = useState('salary-month', () => thisMonth)
const search = ref('')
const status = ref('all')
const { data, pending, refresh } = await useAsyncData('salary-period', () => {
  const { month, year } = monthParts(period.value)
  return api.getSalaries(month, year)
}, { watch: [period] })
const rows = computed(() => data.value?.data ?? [])
const unpaid = computed(() => rows.value.filter(row => row.status === 'Pending').length)
const periodTitle = computed(() => {
  const { month, year } = monthParts(period.value)
  return month && year ? periodName(month + '/' + year).long : ''
})
const visible = computed(() => rows.value.filter(row => searchMatches(search.value, row.name, row.nip) && (status.value === 'all' || row.status === status.value)))
const sums = computed(() => rows.value.reduce((total, row) => ({
  net: total.net + row.totalSalary, base: total.base + row.basicSalary,
  extras: total.extras + row.allowance + row.overtimePay, deductions: total.deductions + row.deduction
}), { net: 0, base: 0, extras: 0, deductions: 0 }))
const statusText = (value: string) => value === 'Pending' ? 'Belum dibayar' : value
const columns: TableColumn<SalaryRecord>[] = [
  fieldColumn('name', 'Karyawan'), fieldColumn('nip', 'NIP'), fieldColumn('position', 'Jabatan'),
  fieldColumn('basicSalary', 'Gaji pokok', row => formatCurrency(row.basicSalary)),
  fieldColumn('allowance', 'Tunjangan', row => formatCurrency(row.allowance)),
  fieldColumn('overtimePay', 'Lembur', row => formatCurrency(row.overtimePay)),
  fieldColumn('bpjsEmployee', 'BPJS', row => formatCurrency(row.bpjsEmployee)),
  fieldColumn('pph21', 'PPh 21', row => formatCurrency(row.pph21)),
  fieldColumn('deduction', 'Total potongan', row => formatCurrency(row.deduction)),
  fieldColumn('totalSalary', 'Gaji bersih', row => h('span', { class: 'font-semibold text-highlighted' }, formatCurrency(row.totalSalary))),
  fieldColumn('status', 'Status', row => statusDot(row.status, statusText(row.status)))
]
const slip = (item: SalaryRecord) => '/dashboard/salary/' + item.id + '/slip'
function menu(item: SalaryRecord): DropdownMenuItem[][] {
  return [[
    { label: 'Buka slip gaji', icon: 'i-lucide-file-text', to: slip(item) },
    ...(admin.value && item.status === 'Pending' ? [{ label: 'Tandai dibayar', icon: 'i-lucide-circle-check', onSelect: () => ask('individual', item) }] : [])
  ]]
}
const confirm = ref(false)
const selected = ref<SalaryRecord | null>(null)
const mode = ref<'generate' | 'period' | 'individual'>('generate')
const confirmation = computed(() => mode.value === 'generate' ? 'Hitung gaji ' + periodTitle.value + '?'
  : mode.value === 'period' ? 'Tandai ' + unpaid.value + ' slip sudah dibayar?' : 'Tandai slip ' + (selected.value?.name ?? '') + ' sudah dibayar?')
function ask(action: typeof mode.value, row?: SalaryRecord) { mode.value = action; selected.value = row ?? null; confirm.value = true }
async function execute() {
  if (!admin.value) return
  const { month, year } = monthParts(period.value)
  if (!month || !year) return
  if (mode.value === 'generate') {
    await submit(() => api.generatePayroll(month, year), async (result) => {
      if (result) toast.add({ title: `${result.processed} slip dihitung, ${result.skippedPaid} slip yang sudah dibayar dilewati`, color: 'success' })
      confirm.value = false
      await refresh()
    })
  } else if (mode.value === 'period') {
    await submit(() => api.markPeriodPaid(month, year), async () => { confirm.value = false; await refresh() })
  } else if (selected.value) {
    const id = selected.value.id
    await submit(() => api.markSalaryPaid(id), async () => { confirm.value = false; await refresh() })
  }
}
</script>

<template>
  <div class="space-y-4">
    <SharedPageHeading :title="admin ? 'Penggajian' : 'Gaji saya'" description="Lihat perhitungan, status pembayaran, dan slip gaji.">
      <template #actions>
        <SharedMonthPicker v-model="period" :default-value="thisMonth" label="Periode penggajian" />
        <template v-if="admin">
          <UButton color="neutral" variant="outline" icon="i-lucide-circle-check" :disabled="!unpaid || pending" @click="ask('period')">Tandai semua dibayar</UButton>
          <UButton icon="i-lucide-calculator" :disabled="!period || pending" @click="ask('generate')">Hitung gaji</UButton>
        </template>
      </template>
    </SharedPageHeading>
    <div class="grid gap-4 sm:grid-cols-2 xl:grid-cols-4">
      <SharedMetric
        label="Gaji bersih"
        :value="formatCurrency(sums.net)"
        :hint="rows.length ? (rows.length - unpaid) + ' dari ' + rows.length + ' slip sudah dibayar' : 'Belum ada slip pada periode ini'"
        :progress="rows.length ? { value: rows.length - unpaid, total: rows.length, label: 'Slip gaji yang sudah dibayar' } : undefined"
        highlight
      />
      <SharedMetric label="Gaji pokok" :value="formatCurrency(sums.base)" icon="i-lucide-banknote" />
      <SharedMetric label="Tunjangan dan lembur" :value="formatCurrency(sums.extras)" icon="i-lucide-circle-plus" />
      <SharedMetric label="Total potongan" :value="formatCurrency(sums.deductions)" icon="i-lucide-circle-minus" />
    </div>
    <SharedDataTable
      :title="'Slip gaji ' + periodTitle"
      :rows="visible"
      :columns="columns"
      :loading="pending"
      :error="data && !data.success ? data.message : undefined"
      :empty="rows.length ? 'Tidak ada slip yang cocok dengan pencarian atau filter ini.' : admin ? 'Belum ada slip untuk periode ini. Tekan Hitung gaji untuk membuatnya.' : 'Belum ada slip untuk periode ini.'"
      :row-open="item => navigateTo(slip(item))"
      :row-menu="menu"
    >
      <template #toolbar>
        <UInput v-model="search" icon="i-lucide-search" placeholder="Cari nama atau NIP" aria-label="Cari slip gaji" class="w-full sm:w-56" />
        <USelect v-model="status" :items="[{ label: 'Semua status', value: 'all' }, { label: 'Dibayar', value: 'Dibayar' }, { label: 'Belum dibayar', value: 'Pending' }]" aria-label="Status pembayaran" class="w-full sm:w-44" />
      </template>
    </SharedDataTable>
    <SharedConfirm
      v-model:open="confirm"
      :title="confirmation"
      :description="mode === 'generate' ? 'Slip yang sudah dibayar tidak dihitung ulang.' : 'Status pembayaran slip tidak bisa dikembalikan menjadi belum dibayar dari halaman ini.'"
      :label="mode === 'generate' ? 'Hitung gaji' : 'Tandai dibayar'"
      :busy="busy"
      @confirm="execute"
    />
  </div>
</template>
