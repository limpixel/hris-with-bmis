import { z } from 'zod'

import { getJson } from '@/http/client'
import type { components } from '@/http/schema.gen'
import type { Readiness } from '../types'

const readinessSchema = z.object({
  status: z.literal('ok'),
  checks: z.record(z.string(), z.literal('ok')),
}) satisfies z.ZodType<components['schemas']['Readiness']>

export async function fetchReadiness(signal?: AbortSignal): Promise<Readiness> {
  const result = await getJson('/readyz', readinessSchema, { signal })

  if (result.ok) {
    return { status: 'ready', dependencies: Object.keys(result.data.checks).sort() }
  }
  if (result.error.code === 'DEPENDENCY_UNAVAILABLE') {
    return {
      status: 'not_ready',
      failing: result.error.details.map((detail) => detail.field),
      requestId: result.error.requestId,
    }
  }
  return { status: 'unreachable', message: result.error.message, requestId: result.error.requestId }
}
