<script setup lang="ts">
import type { AttendanceCorrectionInput, AttendanceCorrectionRow } from '#shared/types/attendance.types'
import type { Result } from '~/utils/api/transport'
import type { TableColumn, FormError } from '@nuxt/ui'
import { toDateKey } from '#shared/utils/date'

const emit = defineEmits<{ change: [] }>()
const api = useApi()
const route = useRoute()
const { user } = useSession()
const { busy, submit } = useFeedback()
const { data, pending, refresh } = await useAsyncData('attendance-corrections', api.getAttendanceCorrections)
const editor = ref(false)
const confirm = ref(false)
const reason = ref('')
const action = ref<'approve' | 'reject' | 'cancel'>('approve')
const selected = ref<AttendanceCorrectionRow | null>(null)
const input = reactive<Required<AttendanceCorrectionInput>>({ date: '', checkIn: '', checkOut: '', reason: '' })
const maxDate = toDateKey()
const minDate = toDateKey(new Date(Date.now() - 30 * 86400000))
const columns: TableColumn<AttendanceCorrectionRow>[] = [
  fieldColumn('nama', 'Karyawan'), fieldColumn('nip', 'NIP'), fieldColumn('tanggal', 'Tanggal'),
  fieldColumn('jamMasuk', 'Jam masuk'), fieldColumn('jamKeluar', 'Jam keluar'), fieldColumn('reason', 'Alasan'),
  fieldColumn('status', 'Status', row => statusDot(row.status)), fieldColumn('reviewedBy', 'Ditinjau oleh'),
  fieldColumn('rejectionReason', 'Alasan penolakan'), actionsColumn()
]
function validate(): FormError[] {
  const errors: FormError[] = []
  if (!input.date || input.date < minDate || input.date > maxDate) errors.push({ name: 'date', message: 'Pilih tanggal dalam 30 hari terakhir' })
  if (!input.checkIn && !input.checkOut) errors.push({ name: 'checkIn', message: 'Isi jam masuk atau keluar' })
  if (!input.reason.trim()) errors.push({ name: 'reason', message: 'Alasan wajib diisi' })
  return errors
}
function openEditor() {
  Object.assign(input, { date: '', checkIn: '', checkOut: '', reason: '' })
  editor.value = true
}
const requested = useState('correction-request', () => 0)
watch(requested, () => { if (user.value?.employeeId) openEditor() })
onMounted(() => { if (route.hash === '#ajukan-koreksi' && user.value?.employeeId) openEditor() })
async function changed() {
  await Promise.all([refresh(), refreshNuxtData('navigation-approvals')])
  emit('change')
}
async function save() {
  await submit(() => api.submitAttendanceCorrection({
    date: input.date, checkIn: input.checkIn || undefined, checkOut: input.checkOut || undefined, reason: input.reason.trim()
  }), async () => { editor.value = false; await changed() })
}
function ask(item: AttendanceCorrectionRow, next: typeof action.value) {
  selected.value = item
  action.value = next
  reason.value = ''
  confirm.value = true
}
async function decide() {
  const item = selected.value
  if (!item || (action.value === 'reject' && !reason.value.trim())) return
  const run: () => Promise<Result> = action.value === 'approve' ? () => api.approveAttendanceCorrection(item.id)
    : action.value === 'cancel' ? () => api.cancelAttendanceCorrection(item.id)
      : () => api.rejectAttendanceCorrection(item.id, reason.value.trim())
  await submit(run, async () => { confirm.value = false; await changed() })
}
</script>
<template>
  <div id="koreksi">
    <SharedDataTable
      title="Koreksi absensi"
      description="Ajukan perbaikan jam masuk atau pulang paling lambat 30 hari setelah tanggalnya."
      :rows="data?.data ?? []"
      :columns="columns"
      :loading="pending"
      :error="data && !data.success ? data.message : undefined"
      empty="Belum ada pengajuan koreksi absensi."
    >
      <template v-if="user?.employeeId" #toolbar>
        <UButton id="ajukan-koreksi" icon="i-lucide-plus" @click="openEditor">Ajukan koreksi</UButton>
      </template>
      <template #actions="{ item }">
        <div class="flex gap-1">
          <UButton v-if="item.canReview" size="sm" variant="soft" color="success" @click="ask(item, 'approve')">Setujui</UButton>
          <UButton v-if="item.canReview" size="sm" variant="soft" color="error" @click="ask(item, 'reject')">Tolak</UButton>
          <UButton v-if="item.canCancel" size="sm" variant="outline" color="neutral" @click="ask(item, 'cancel')">Batalkan</UButton>
        </div>
      </template>
    </SharedDataTable>
    <UModal v-model:open="editor" title="Ajukan koreksi absensi" description="Isi jam yang benar. Atasan atau HR akan meninjau pengajuan ini.">
      <template #body>
        <UForm :state="input" :validate="validate" class="space-y-4" @submit="save">
          <UFormField name="date" label="Tanggal" description="Dalam 30 hari terakhir" required><SharedDatePicker v-model="input.date" :min="minDate" :max="maxDate" /></UFormField>
          <div class="grid grid-cols-2 gap-3">
            <UFormField name="checkIn" label="Jam masuk"><SharedTimeInput v-model="input.checkIn" /></UFormField>
            <UFormField name="checkOut" label="Jam pulang"><SharedTimeInput v-model="input.checkOut" /></UFormField>
          </div>
          <UFormField name="reason" label="Alasan" required><UTextarea v-model="input.reason" class="w-full" placeholder="Contoh: lupa check-out karena rapat di luar kantor" /></UFormField>
          <div class="flex justify-end gap-2 pt-1">
            <UButton color="neutral" variant="outline" @click="editor = false">Batal</UButton>
            <UButton type="submit" :loading="busy">Kirim pengajuan</UButton>
          </div>
        </UForm>
      </template>
    </UModal>
    <SharedConfirm v-model:open="confirm" :title="action === 'approve' ? 'Setujui koreksi absensi?' : action === 'reject' ? 'Tolak koreksi absensi?' : 'Batalkan pengajuan?'" :label="action === 'approve' ? 'Setujui' : action === 'reject' ? 'Tolak' : 'Batalkan pengajuan'" :busy="busy" :danger="action !== 'approve'" @confirm="decide">
      <UFormField v-if="action === 'reject'" label="Alasan penolakan" required :error="!reason.trim() ? 'Masukkan alasan penolakan' : undefined"><UTextarea v-model="reason" class="w-full" /></UFormField>
    </SharedConfirm>
  </div>
</template>
