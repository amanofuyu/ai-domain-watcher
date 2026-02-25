<script setup lang="ts">
const { data: domains, status, error } = await useDomains()
</script>

<template>
  <div class="flex flex-col gap-4 sm:gap-6">
    <div v-if="status === 'pending'" class="flex justify-center py-12">
      <span class="loading loading-dots loading-lg" />
    </div>

    <div v-else-if="error" class="alert alert-error">
      <span>加载域名列表失败：{{ error.message }}</span>
    </div>

    <template v-else>
      <DomainCard
        v-for="domain in domains"
        :key="domain.id"
        :domain="domain"
      />
      <p v-if="domains.length === 0" class="py-12 text-center text-base-content/50">
        暂无域名数据
      </p>
    </template>
  </div>
</template>
