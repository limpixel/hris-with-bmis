import type { components } from '@/http/schema.gen'

export type FeatureFlags = components['schemas']['FeatureFlags']['flags']

export type FeatureFlagKey = keyof FeatureFlags
