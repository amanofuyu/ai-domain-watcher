export function useDomains() {
  const { public: { apiBaseUrl } } = useRuntimeConfig()

  return useFetch<RootDomain[]>(`${apiBaseUrl}/domains`, {
    default: () => [],
  })
}
