export function validNewPassword(password: string): boolean {
  return Array.from(password).length >= 12;
}
