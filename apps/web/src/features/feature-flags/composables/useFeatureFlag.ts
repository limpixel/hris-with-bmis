import { computed } from 'vue'
import { useQuery } from '@tanstack/vue-query'

import { fetchFeatureFlags } from '../api/fetchFeatureFlags'
import type { FeatureFlagKey } from '../types'

// Every component shares one cached request. A flag switched on in the
// database shows up after a reload, or on window focus once this has passed.
const STALE_TIME_MS = 60_000

export function useFeatureFlag(key: FeatureFlagKey) {
  const query = useQuery({
    queryKey: ['feature-flags'],
    queryFn: ({ signal }) => fetchFeatureFlags(signal),
    staleTime: STALE_TIME_MS,
  })

  return {
    // A response that breaks the contract leaves data empty, which reads as off.
    enabled: computed(() => query.data.value?.[key] ?? false),
    isPending: query.isPending,
  }
}
