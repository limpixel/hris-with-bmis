import { useMutation } from '@tanstack/vue-query'

import { createBugReport } from '../api/createBugReport'

export function useCreateBugReport() {
  return useMutation({ mutationFn: createBugReport })
}
