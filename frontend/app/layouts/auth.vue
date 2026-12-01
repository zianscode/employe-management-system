<script setup lang="ts">
const route = useRoute()
const wide = computed(() => route.meta.authWide === true)
const now = ref<Date>()
let timer: ReturnType<typeof setInterval> | undefined
onMounted(() => {
  now.value = new Date()
  timer = setInterval(() => { now.value = new Date() }, 10000)
})
onUnmounted(() => clearInterval(timer))
const time = computed(() => now.value ? new Intl.DateTimeFormat('en-GB', { timeZone: 'Asia/Jakarta', hour: '2-digit', minute: '2-digit', hourCycle: 'h23' }).format(now.value) : '--:--')
const day = computed(() => now.value ? new Intl.DateTimeFormat('id-ID', { timeZone: 'Asia/Jakarta', dateStyle: 'full' }).format(now.value) : '')
</script>

<template>
  <main class="grid min-h-dvh gap-3 p-3 lg:grid-cols-[minmax(0,0.85fr)_minmax(0,1fr)]">
    <aside class="surface-highlight hidden flex-col justify-between rounded-[2rem] p-10 lg:flex xl:p-12">
      <span class="w-fit rounded-full bg-white/10 py-1.5 ps-1.5 pe-4"><SharedBrand inverted tagline /></span>
      <div>
        <p class="flex items-baseline gap-3 font-semibold tracking-[-0.04em]">
          <time class="text-7xl/none tabular-nums xl:text-8xl/none">{{ time }}</time>
          <span class="text-xl tracking-normal text-white/70">WIB</span>
        </p>
        <p class="mt-3 min-h-6 text-white/75">{{ day }}</p>
        <p class="mt-14 max-w-md text-3xl/tight font-semibold tracking-[-0.02em] text-balance">Absensi, cuti, dan penggajian dalam satu tempat.</p>
        <p class="mt-3 max-w-md text-white/75">Catat kehadiran, ajukan cuti, dan akses slip gaji dari akun EMS Anda.</p>
      </div>
    </aside>
    <div class="flex min-h-[calc(100dvh-1.5rem)] flex-col rounded-[2rem] bg-default px-5 py-6 sm:px-10 sm:py-8">
      <div class="flex items-center justify-between gap-3 lg:hidden">
        <SharedBrand />
        <span class="rounded-full bg-muted px-3 py-1.5 text-sm font-semibold text-highlighted tabular-nums">{{ time }} WIB</span>
      </div>
      <section class="m-auto w-full py-10" :class="wide ? 'max-w-2xl' : 'max-w-md'">
        <slot />
      </section>
    </div>
  </main>
</template>
