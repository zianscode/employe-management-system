<script setup lang="ts">
const emit = defineEmits<{ change: [] }>()
const api = useApi()
const route = useRoute()
const requested = useState('correction-request', () => 0)
const { busy, submit } = useFeedback()
const { data, pending, refresh } = await useAsyncData('my-attendance-today', api.getMyTodayAttendance)
const today = computed(() => data.value?.data)
const clock = ref('')
let timer: ReturnType<typeof setInterval> | undefined
const formatter = new Intl.DateTimeFormat('en-GB', { timeZone: 'Asia/Jakarta', hour: '2-digit', minute: '2-digit', second: '2-digit', hourCycle: 'h23' })
onMounted(() => {
  const tick = () => { clock.value = formatter.format(new Date()) }
  tick()
  timer = setInterval(tick, 1000)
})
onUnmounted(() => clearInterval(timer))
const lateAfter = computed(() => {
  const [hour, minute] = (today.value?.workStartTime ?? '00:00').split(':').map(Number)
  const total = (hour ?? 0) * 60 + (minute ?? 0) + (today.value?.lateToleranceMinutes ?? 0)
  return `${String(Math.floor(total / 60) % 24).padStart(2, '0')}:${String(total % 60).padStart(2, '0')}`
})
const action = computed(() => {
  const row = today.value
  if (!row || row.onLeave || row.checkOut) return null
  return row.checkIn ? { label: 'Check-out', icon: 'i-lucide-log-out' } : { label: 'Check-in', icon: 'i-lucide-log-in' }
})
const note = computed(() => {
  const row = today.value
  if (!row) return ''
  if (row.onLeave) return 'Anda sedang cuti hari ini, jadi tidak perlu check-in.'
  if (row.checkIn && row.checkOut) return 'Absensi hari ini sudah lengkap.'
  if (row.checkIn) return `Check-out sebelum ${row.workEndTime} tercatat pulang cepat. Setelah ${row.workEndTime} dihitung lembur.`
  return `Toleransi terlambat ${row.lateToleranceMinutes} menit dari jam masuk ${row.workStartTime}.`
})
function requestCorrection() {
  if (route.path === '/dashboard/attendance') requested.value++
  else void navigateTo('/dashboard/attendance#ajukan-koreksi')
}
async function update() {
  await submit(today.value?.checkIn ? api.clockOut : api.clockIn, async () => {
    await refresh()
    emit('change')
  })
}
</script>

<template>
  <SharedPanel title="Absensi saya hari ini" :description="today ? fullDateLabel(today.date) : undefined">
    <template v-if="today" #actions>
      <UBadge :color="statusTone(today.status)" variant="soft" :label="statusLabel(today.status)" />
    </template>
    <USkeleton v-if="pending" class="h-64" />
    <UAlert
      v-else-if="!today"
      color="neutral"
      variant="soft"
      :description="data?.message || 'Absensi belum dapat dimuat.'"
      :actions="[{ label: 'Coba lagi', onClick: () => refresh() }]"
    />
    <template v-else>
      <p class="flex items-baseline gap-2">
        <time class="text-5xl/none font-semibold tracking-[-0.04em] text-highlighted tabular-nums sm:text-6xl/none">{{ clock || '--:--:--' }}</time>
        <span class="text-sm font-medium text-muted">WIB</span>
      </p>
      <p class="mt-3 text-sm text-muted">Jam kerja {{ today.workStartTime }} sampai {{ today.workEndTime }}</p>
      <div class="mt-6 grid gap-3" :class="action ? 'sm:grid-cols-2' : ''">
        <UButton v-if="action" size="lg" block :icon="action.icon" :loading="busy" @click="update">{{ action.label }}</UButton>
        <UButton size="lg" block color="neutral" variant="soft" icon="i-lucide-file-clock" @click="requestCorrection">Ajukan koreksi</UButton>
      </div>
      <div class="mt-5 rounded-2xl bg-muted p-2">
        <dl class="grid grid-cols-3 gap-2">
          <div class="rounded-xl bg-default p-3">
            <dt class="text-xs text-muted">Masuk</dt>
            <dd class="mt-1 font-semibold tabular-nums" :class="today.checkIn ? 'text-highlighted' : 'text-muted'">{{ today.checkIn || 'Belum' }}</dd>
          </div>
          <div class="rounded-xl bg-default p-3">
            <dt class="text-xs text-muted">Pulang</dt>
            <dd class="mt-1 font-semibold tabular-nums" :class="today.checkOut ? 'text-highlighted' : 'text-muted'">{{ today.checkOut || 'Belum' }}</dd>
          </div>
          <div class="rounded-xl bg-default p-3">
            <dt class="text-xs text-muted">Terlambat setelah</dt>
            <dd class="mt-1 font-semibold text-highlighted tabular-nums">{{ lateAfter }}</dd>
          </div>
        </dl>
        <p class="px-2 pt-3 pb-1 text-xs text-muted">{{ note }}</p>
      </div>
    </template>
  </SharedPanel>
</template>
