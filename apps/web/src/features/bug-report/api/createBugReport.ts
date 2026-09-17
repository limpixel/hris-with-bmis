import { z } from 'zod'

import { postJson } from '@/http/client'
import type { components } from '@/http/schema.gen'
import type { BugReportField, BugReportInput, CreateBugReportResult } from '../types'

const bugReportSchema = z.object({
  id: z.string(),
  title: z.string(),
  description: z.string(),
  platform: z.enum(['web', 'mobile']),
  created_at: z.string(),
}) satisfies z.ZodType<components['schemas']['BugReport']>

// Mirrors CreateBugReportRequest in openapi.yaml; the API decides, these only word the messages.
const fields: Record<BugReportField, { label: string; min: number; max: number }> = {
  title: { label: 'Judul', min: 5, max: 120 },
  description: { label: 'Deskripsi', min: 10, max: 5000 },
}

function isBugReportField(field: string): field is BugReportField {
  return field === 'title' || field === 'description'
}

function fieldErrorMessage(field: BugReportField, code: string): string {
  const { label, min, max } = fields[field]
  switch (code) {
    case 'REQUIRED':
      return `${label} wajib diisi.`
    case 'TOO_SHORT':
      return `${label} minimal ${min} karakter.`
    case 'TOO_LONG':
      return `${label} maksimal ${max} karakter.`
    case 'INVALID':
      return `${label} berisi karakter yang tidak diizinkan.`
    default:
      return `${label} tidak valid.`
  }
}

export async function createBugReport(input: BugReportInput): Promise<CreateBugReportResult> {
  const body = {
    ...input,
    platform: 'web',
  } satisfies components['schemas']['CreateBugReportRequest']
  const result = await postJson('/v1/bug-reports', body, bugReportSchema)

  if (result.ok) return { status: 'created', id: result.data.id }

  const { error } = result
  if (error.code === 'FEATURE_DISABLED') return { status: 'disabled' }
  if (error.code === 'VALIDATION_FAILED') {
    const fieldErrors: Partial<Record<BugReportField, string>> = {}
    for (const detail of error.details) {
      if (isBugReportField(detail.field)) {
        fieldErrors[detail.field] ??= fieldErrorMessage(detail.field, detail.code)
      }
    }
    // Errors only on fields the user never typed, such as platform, are a
    // client bug; show them as a failure rather than an empty form error.
    if (Object.keys(fieldErrors).length > 0) return { status: 'invalid', fieldErrors }
  }
  return { status: 'failed', message: error.message, requestId: error.requestId }
}
