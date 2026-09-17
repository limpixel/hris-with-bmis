import { z } from 'zod'

const envSchema = z.object({
  // Empty means same origin: the Vite dev proxy or nginx forwards /api.
  VITE_API_ORIGIN: z.union([z.literal(''), z.url()]).default(''),
})

export const env = envSchema.parse(import.meta.env)
