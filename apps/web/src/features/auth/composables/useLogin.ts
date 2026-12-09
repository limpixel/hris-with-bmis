import { useMutation } from '@tanstack/vue-query'

import { login } from '../api/login'

export function useLogin() {
  return useMutation({
    mutationFn: ({ username, password }: { username: string; password: string }) =>
      login(username, password),
  })
}
