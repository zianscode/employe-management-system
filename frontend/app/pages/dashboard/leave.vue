<script setup lang="ts">
import type { LeaveRequest, LeaveRequestInput, LeavePreview } from '#shared/types/leave.types'
import type { DropdownMenuItem, TableColumn, FormError } from '@nuxt/ui'
import { UButton } from '#components'
import { isAdminRole } from '#shared/constants/roles'
import { LEAVE_TYPE_LABELS } from '#shared/constants/leave'
const api = useApi()
const route = useRoute()
const { user } = useSession()
const { busy, submit } = useFeedback()
const admin = computed(() => isAdminRole(user.value?.role))
const canRequest = computed(() => Boolean(user.value?.employeeId) || admin.value)
const { data, pending, refresh } = await useAsyncData('leave-requests', api.getLeaveRequests)
const { data: balance, refresh: refreshBalance } = await useAsyncData('leave-balance', api.getMyLeaveBalance)
const { data: metrics, refresh: refreshMetrics } = await useAsyncData('leave-metrics', api.getLeaveStats)
const search = ref('')
const type = ref('all')
const status = ref('all')
const editor = ref(false)
const detail = ref<LeaveRequest | null>(null)
const detailOpen = ref(false)
const confirm = ref(false)
const action = ref<'approve' | 'reject' | 'cancel'>('approve')
const reason = ref('')
const preview = ref<LeavePreview | null>(null)
const employees = ref<{ label: string; value: string }[]>([])
const form = reactive<LeaveRequestInput>({ type: 'ANNUAL', startDate: '', endDate: '', reason: '' })
const statuses = computed(() => [{ label: 'Semua status', value: 'all' }, ...choice([...new Set((data.value?.data ?? []).map(row => row.status))])])
const filtered = computed(() => (data.value?.data ?? []).filter(row => searchMatches(search.value, row.nama, row.nip) &&
  (type.value === 'all' || row.tipeCuti === type.value) && (status.value === 'all' || row.status === status.value)))
const columns: TableColumn<LeaveRequest>[] = [
  fieldColumn('nama', 'Karyawan', row => h(UButton, { variant: 'link', color: 'neutral', class: 'p-0 font-medium text-highlighted', onClick: () => show(row) }, () => row.nama)),
  fieldColumn('nip', 'NIP'), fieldColumn('tipeCuti', 'Jenis', row => LEAVE_TYPE_LABELS[row.tipeCuti]),
  fieldColumn('tanggalMulai', 'Mulai'), fieldColumn('tanggalSelesai', 'Selesai'), fieldColumn('durasi', 'Hari kerja'),
  fieldColumn('status', 'Status', row => statusDot(row.status)), actionsColumn()
]
async function edit() {
  Object.assign(form, { type: 'ANNUAL', startDate: '', endDate: '', reason: '', employeeId: user.value?.employeeId })
  editor.value = true
  if (admin.value && !employees.value.length) employees.value = ((await api.getEmployeesForLeave()).data ?? []).map(row => ({ label: `${row.name} (${row.nip})`, value: row.id }))
}
watch([() => form.employeeId, () => form.startDate, () => form.endDate, editor], (_, __, onCleanup) => {
  preview.value = null
  if (!editor.value || !form.startDate || (form.endDate && form.endDate < form.startDate)) return
  let stopped = false
  const timer = setTimeout(async () => {
    const result = await api.getLeavePreview({ employeeId: form.employeeId, startDate: form.startDate, endDate: form.endDate || undefined })
    if (!stopped) preview.value = result.data ?? null
  }, 200)
  onCleanup(() => { clearTimeout(timer); stopped = true })
})
const overQuota = computed(() => form.type === 'ANNUAL' && preview.value?.workingDays != null && preview.value.workingDays > preview.value.available)
function validate(): FormError[] {
  const issues: FormError[] = []
  if (admin.value && !form.employeeId) issues.push({ name: 'employeeId', message: 'Pilih karyawan' })
  if (!form.startDate) issues.push({ name: 'startDate', message: 'Pilih tanggal mulai' })
  if (!form.endDate || form.endDate < form.startDate) issues.push({ name: 'endDate', message: 'Tanggal selesai harus sama atau setelah tanggal mulai' })
  else if (overQuota.value) issues.push({ name: 'endDate', message: 'Durasi melebihi kuota yang tersedia' })
  if (!form.reason.trim()) issues.push({ name: 'reason', message: 'Alasan wajib diisi' })
  return issues
}
async function reload() {
  await Promise.all([refresh(), refreshBalance(), refreshMetrics(), refreshNuxtData('navigation-approvals')])
}
async function save() { await submit(() => api.createLeaveRequest({ ...form, reason: form.reason.trim() }), async () => { editor.value = false; await reload() }) }
function show(item: LeaveRequest) { detail.value = item; detailOpen.value = true }
function menu(item: LeaveRequest): DropdownMenuItem[][] {
  return [[{ label: 'Lihat detail', icon: 'i-lucide-file-text', onSelect: () => show(item) }],
    ...(item.canCancel ? [[{ label: 'Batalkan pengajuan', icon: 'i-lucide-x', color: 'error' as const, onSelect: () => ask(item, 'cancel') }]] : [])]
}
const steps = computed(() => {
  const item = detail.value
  if (!item) return []
  return [
    ...(item.managerApprover ? [{ icon: 'i-lucide-circle-check', tone: 'text-success', title: 'Disetujui atasan', text: [item.managerApprover.name, item.managerApprover.at].filter(Boolean).join(', ') }] : []),
    ...(item.hrApprover ? [{ icon: 'i-lucide-circle-check', tone: 'text-success', title: 'Disetujui HR', text: [item.hrApprover.name, item.hrApprover.at].filter(Boolean).join(', ') }] : []),
    ...(item.rejectedBy ? [{ icon: 'i-lucide-circle-x', tone: 'text-error', title: 'Ditolak', text: [item.rejectedBy.name, item.rejectedBy.at].filter(Boolean).join(', ') + (item.rejectionReason ? '. Alasan: ' + item.rejectionReason : '') }] : []),
    ...(item.nextStep ? [{ icon: 'i-lucide-circle-dashed', tone: 'text-muted', title: 'Berikutnya', text: item.nextStep }] : [])
  ]
})
const requested = useState('leave-request', () => 0)
watch(requested, () => { if (canRequest.value) void edit() })
onMounted(() => { if (route.hash === '#ajukan-cuti' && canRequest.value) void edit() })
function ask(item: LeaveRequest, next: typeof action.value) {
  detail.value = item; action.value = next; reason.value = ''; confirm.value = true
}
async function decide() {
  const item = detail.value
  if (!item || (action.value === 'reject' && !reason.value.trim())) return
  await submit(action.value === 'approve' ? () => api.approveLeave(item.id)
    : action.value === 'cancel' ? () => api.cancelLeave(item.id)
      : () => api.rejectLeave(item.id, reason.value.trim()), async () => { confirm.value = false; detailOpen.value = false; await reload() })
}
</script>

<template>
  <div class="space-y-4">
    <SharedPageHeading title="Cuti" description="Ajukan cuti dan pantau keputusan persetujuan.">
      <template #actions><UButton v-if="canRequest" id="ajukan-cuti" icon="i-lucide-plus" @click="edit">Ajukan cuti</UButton></template>
    </SharedPageHeading>
    <div class="grid gap-4 lg:grid-cols-12">
      <SharedMetric
        v-if="balance?.data"
        class="lg:col-span-4"
        label="Sisa cuti tahunan"
        :value="balance.data.remaining + ' hari'"
        :hint="balance.data.used + ' dari ' + balance.data.quota + ' hari terpakai pada ' + balance.data.year"
        :progress="{ value: balance.data.used, total: balance.data.quota, label: 'Kuota cuti tahunan yang sudah dipakai' }"
        highlight
      />
      <div class="grid grid-cols-2 gap-4 sm:grid-cols-4" :class="balance?.data ? 'lg:col-span-8' : 'lg:col-span-12'">
        <SharedMetric v-for="item in metrics?.data ?? []" :key="item.label" :label="item.label" :value="item.value" :hint="item.change || undefined" />
      </div>
    </div>
    <SharedDataTable
      title="Pengajuan cuti"
      :rows="filtered"
      :columns="columns"
      :loading="pending"
      :error="data && !data.success ? data.message : undefined"
      empty="Tidak ada pengajuan cuti yang cocok dengan pencarian atau filter ini."
    >
      <template #toolbar>
        <UInput v-model="search" icon="i-lucide-search" placeholder="Cari nama atau NIP" aria-label="Cari cuti" class="w-full sm:w-56" />
        <USelect v-model="type" :items="[{ label: 'Semua jenis', value: 'all' }, ...leaveOptions]" aria-label="Jenis cuti" class="w-full sm:w-44" />
        <USelect v-model="status" :items="statuses" aria-label="Status cuti" class="w-full sm:w-44" />
      </template>
      <template #actions="{ item }">
        <div class="flex items-center justify-end gap-1">
          <UButton v-if="item.canApprove" size="sm" color="success" variant="soft" @click="ask(item, 'approve')">Setujui</UButton>
          <UButton v-if="item.canReject" size="sm" color="error" variant="soft" @click="ask(item, 'reject')">Tolak</UButton>
          <SharedRowMenu :items="menu(item)" :label="'Tindakan untuk cuti ' + item.nama" />
        </div>
      </template>
    </SharedDataTable>

    <UModal v-model:open="editor" title="Ajukan cuti" description="Hari libur dan akhir pekan tidak dihitung sebagai hari kerja.">
      <template #body>
        <UForm :state="form" :validate="validate" class="space-y-4" @submit="save">
          <UFormField v-if="admin" name="employeeId" label="Karyawan" required>
            <USelectMenu v-model="form.employeeId" :items="employees" value-key="value" class="w-full" placeholder="Pilih karyawan" />
          </UFormField>
          <UFormField name="type" label="Jenis cuti" required><USelect v-model="form.type" :items="leaveOptions" class="w-full" /></UFormField>
          <div class="grid grid-cols-2 gap-3">
            <UFormField name="startDate" label="Tanggal mulai" required><SharedDatePicker v-model="form.startDate" /></UFormField>
            <UFormField name="endDate" label="Tanggal selesai" required><SharedDatePicker v-model="form.endDate" :min="form.startDate" /></UFormField>
          </div>
          <div v-if="preview" class="rounded-2xl bg-muted p-2" aria-live="polite">
            <dl class="grid grid-cols-3 gap-2">
              <div class="rounded-xl bg-default p-3">
                <dt class="text-xs text-muted">Hari kerja</dt>
                <dd class="mt-1 font-semibold tabular-nums" :class="overQuota ? 'text-error' : 'text-highlighted'">{{ preview.workingDays ?? '—' }}</dd>
              </div>
              <div class="rounded-xl bg-default p-3">
                <dt class="text-xs text-muted">Kuota {{ preview.year }} tersedia</dt>
                <dd class="mt-1 font-semibold text-highlighted tabular-nums">{{ preview.available }} hari</dd>
              </div>
              <div class="rounded-xl bg-default p-3">
                <dt class="text-xs text-muted">Masih diproses</dt>
                <dd class="mt-1 font-semibold text-highlighted tabular-nums">{{ preview.pending }} hari</dd>
              </div>
            </dl>
            <p class="px-2 pt-3 pb-1 text-xs" :class="overQuota ? 'text-error' : 'text-muted'">
              {{ overQuota
                ? 'Durasi melebihi kuota cuti tahunan yang tersedia. Kurangi tanggal atau pilih jenis cuti lain.'
                : preview.managerName ? 'Persetujuan pertama oleh ' + preview.managerName + ', lalu HR.' : 'Pengajuan langsung ditinjau HR.' }}
            </p>
          </div>
          <UFormField name="reason" label="Alasan" required><UTextarea v-model="form.reason" class="w-full" /></UFormField>
          <div class="flex justify-end gap-2 pt-1">
            <UButton color="neutral" variant="outline" @click="editor = false">Batal</UButton>
            <UButton type="submit" :loading="busy" :disabled="overQuota">Kirim pengajuan</UButton>
          </div>
        </UForm>
      </template>
    </UModal>

    <UModal v-model:open="detailOpen" :title="detail ? detail.nama : 'Detail pengajuan cuti'" :description="detail ? LEAVE_TYPE_LABELS[detail.tipeCuti] + ', NIP ' + detail.nip : undefined">
      <template #body>
        <div v-if="detail" class="space-y-5">
          <UBadge :color="statusTone(detail.status)" variant="soft">{{ statusLabel(detail.status) }}</UBadge>
          <dl class="grid grid-cols-3 gap-2 rounded-2xl bg-muted p-2">
            <div class="rounded-xl bg-default p-3"><dt class="text-xs text-muted">Mulai</dt><dd class="mt-1 text-sm font-semibold text-highlighted">{{ detail.tanggalMulai }}</dd></div>
            <div class="rounded-xl bg-default p-3"><dt class="text-xs text-muted">Selesai</dt><dd class="mt-1 text-sm font-semibold text-highlighted">{{ detail.tanggalSelesai }}</dd></div>
            <div class="rounded-xl bg-default p-3"><dt class="text-xs text-muted">Hari kerja</dt><dd class="mt-1 text-sm font-semibold text-highlighted tabular-nums">{{ detail.durasi }}</dd></div>
          </dl>
          <div>
            <p class="text-sm text-muted">Alasan</p>
            <p class="mt-1 text-sm text-highlighted">{{ detail.reason }}</p>
          </div>
          <ol v-if="steps.length" class="space-y-3" aria-label="Riwayat persetujuan">
            <li v-for="step in steps" :key="step.title" class="flex gap-3">
              <UIcon :name="step.icon" class="mt-0.5 size-5 shrink-0" :class="step.tone" aria-hidden="true" />
              <div class="min-w-0 text-sm">
                <p class="font-medium text-highlighted">{{ step.title }}</p>
                <p class="text-muted">{{ step.text }}</p>
              </div>
            </li>
          </ol>
        </div>
      </template>
      <template v-if="detail && (detail.canApprove || detail.canReject || detail.canCancel)" #footer>
        <UButton v-if="detail.canCancel" color="neutral" variant="outline" @click="ask(detail, 'cancel')">Batalkan pengajuan</UButton>
        <UButton v-if="detail.canReject" color="error" variant="soft" @click="ask(detail, 'reject')">Tolak</UButton>
        <UButton v-if="detail.canApprove" @click="ask(detail, 'approve')">Setujui</UButton>
      </template>
    </UModal>

    <SharedConfirm
      v-model:open="confirm"
      :title="action === 'approve' ? 'Setujui cuti ' + (detail?.nama ?? '') + '?' : action === 'reject' ? 'Tolak cuti ' + (detail?.nama ?? '') + '?' : 'Batalkan pengajuan cuti?'"
      :label="action === 'approve' ? 'Setujui' : action === 'reject' ? 'Tolak' : 'Batalkan pengajuan'"
      :busy="busy"
      :danger="action !== 'approve'"
      @confirm="decide"
    >
      <UFormField v-if="action === 'reject'" label="Alasan penolakan" required :error="reason.trim() ? undefined : 'Masukkan alasan penolakan'"><UTextarea v-model="reason" class="w-full" /></UFormField>
    </SharedConfirm>
  </div>
</template>
