import { z } from 'zod';
import { getJson, postJson, putJson, type ApiResult } from '../http/client';

export interface FeatureFlag {
  key: string;
  enabled: boolean;
  description: string;
  updated_at: string;
}

const flagSchema = z.object({
  key: z.string(),
  enabled: z.boolean(),
  description: z.string(),
  updated_at: z.string(),
});

const listSchema = z.object({ data: z.array(flagSchema).nullable() });

export async function featureFlagAdminList(): Promise<ApiResult<FeatureFlag[]>> {
  const result = await getJson(`/admin/feature-flags`, listSchema);
  if (!result.ok) return result;
  return { ok: true, data: result.data.data ?? [] };
}

export async function featureFlagAdminCreate(input: {
  key: string;
  description: string;
  enabled: boolean;
}): Promise<ApiResult<FeatureFlag>> {
  return postJson(`/admin/feature-flags`, input, flagSchema);
}

export async function featureFlagAdminUpdate(
  key: string,
  input: { description: string; enabled: boolean },
): Promise<ApiResult<FeatureFlag>> {
  return putJson(`/admin/feature-flags/${encodeURIComponent(key)}`, input, flagSchema);
}
