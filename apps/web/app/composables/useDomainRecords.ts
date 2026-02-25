import type { MaybeRefOrGetter } from 'vue'

export function useDomainRecords(domainId: MaybeRefOrGetter<number>) {
  const { public: { apiBaseUrl } } = useRuntimeConfig()

  return useFetch<Subdomain[]>(() => `${apiBaseUrl}/domains/${toValue(domainId)}/records`, {
    default: () => [],
  })
}
