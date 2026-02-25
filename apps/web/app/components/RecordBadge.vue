<script setup lang="ts">
const { type } = defineProps<{
  type: Subdomain['record_type']
}>()

const badgeClass = computed(() => {
  const map: Record<Subdomain['record_type'], string> = {
    A: 'badge-info',
    CNAME: 'badge-secondary',
    MX: 'badge-warning',
  }
  return map[type]
})
</script>

<template>
  <span class="badge badge-sm font-mono" :class="badgeClass">
    {{ type }}
  </span>
</template>
