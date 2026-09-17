import { z } from 'zod'

import { getJson } from '@/http/client'
import type { components } from '@/http/schema.gen'
import type { FeatureFlags } from '../types'

// z.object drops properties it does not list, so flags added to the API later
// are ignored until this client knows them.
const featureFlagsSchema = z.object({
  flags: z.object({ bug_report: z.boolean() }),
}) satisfies z.ZodType<components['schemas']['FeatureFlags']>

const allFlagsOff: FeatureFlags = { bug_report: false }

export async function fetchFeatureFlags(signal?: AbortSignal): Promise<FeatureFlags> {
  const result = await getJson('/v1/feature-flags', featureFlagsSchema, { signal })
  // The API enforces every flag; the client only hides menus. When it cannot
  // tell which features are on, hiding them all is the safe choice.
  return result.ok ? result.data.flags : allFlagsOff
}
