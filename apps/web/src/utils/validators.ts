export const isBlank = (value: string) => value.trim() === '';

export function isPhone(value: string): boolean {
  if (!/^\+?[\d\s-]+$/.test(value.trim())) return false;
  const digits = value.replace(/\D/g, '');
  return digits.length >= 10 && digits.length <= 15;
}
