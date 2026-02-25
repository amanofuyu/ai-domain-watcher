<script setup lang="ts">
const { domain } = defineProps<{
  domain: RootDomain
}>()

const { data: records, status, error } = await useDomainRecords(() => domain.id)
</script>

<template>
  <div class="card bg-base-100 shadow-md">
    <div class="card-body gap-3 p-4 sm:gap-4 sm:p-8">
      <div class="card-title flex items-baseline justify-between">
        <h2 class="text-xl font-bold">
          {{ domain.domain_name }}
        </h2>
        <span v-if="domain.registrar" class="text-sm font-normal text-base-content/50">
          {{ domain.registrar }}
        </span>
      </div>

      <div v-if="status === 'pending'" class="flex justify-center py-4">
        <span class="loading loading-dots loading-md" />
      </div>

      <div v-else-if="error" class="alert alert-error">
        <span>加载子记录失败：{{ error.message }}</span>
      </div>

      <div v-else class="flex flex-col gap-2">
        <SubdomainItem
          v-for="rec in records"
          :key="rec.id"
          :record="rec"
        />
        <p v-if="records.length === 0" class="py-2 text-center text-sm text-base-content/50">
          暂无子记录
        </p>
      </div>
    </div>
  </div>
</template>
