<script setup lang="ts">
const { record } = defineProps<{
  record: Subdomain
}>()

const { public: { apiBaseUrl } } = useRuntimeConfig()

const pinging = ref(false)
const pingResult = ref<PingResponse | null>(null)

const MIN_LOADING_MS = 400

async function ping() {
  pinging.value = true
  pingResult.value = null
  const start = Date.now()
  try {
    pingResult.value = await $fetch<PingResponse>(`${apiBaseUrl}/records/${record.id}/ping`, {
      method: 'POST',
    })
  }
  catch {
    pingResult.value = { status: 'timeout' }
  }
  finally {
    const elapsed = Date.now() - start
    if (elapsed < MIN_LOADING_MS)
      await new Promise(r => setTimeout(r, MIN_LOADING_MS - elapsed))
    pinging.value = false
  }
}
</script>

<template>
  <div class="flex items-center gap-2 rounded-lg bg-base-100 px-3 py-2 sm:gap-3 sm:px-4 sm:py-3">
    <div class="flex min-w-0 flex-1 items-center gap-2">
      <RecordBadge :type="record.record_type" />
      <span class="font-semibold">{{ record.prefix }}</span>
      <span class="truncate text-sm text-base-content/50">{{ record.value }}</span>
    </div>

    <div class="flex items-center gap-2">
      <Transition mode="out-in">
        <span v-if="pinging" class="loading loading-spinner loading-xs" />
        <span v-else-if="pingResult?.status === 'ok'" class="whitespace-nowrap text-sm text-success">
          ✅ Online ({{ (pingResult as PingSuccess).latency }})
        </span>
        <span v-else-if="pingResult?.status === 'timeout'" class="whitespace-nowrap text-sm text-error">
          ❌ Offline
        </span>
      </Transition>

      <button class="btn btn-outline btn-sm" :disabled="pinging" @click="ping">
        检测
      </button>
    </div>
  </div>
</template>
