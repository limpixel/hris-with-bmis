import { useQuery } from '@tanstack/vue-query'

import { fetchReadiness } from '../api/fetchReadiness'

const REFETCH_INTERVAL_MS = 30_000

export function useReadiness() {
  return useQuery({
    queryKey: ['system-status', 'readiness'],
    queryFn: ({ signal }) => fetchReadiness(signal),
    refetchInterval: REFETCH_INTERVAL_MS,
  })
}
