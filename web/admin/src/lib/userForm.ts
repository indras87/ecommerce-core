export interface UserInput {
  firstName: string;
  lastName: string;
  username: string;
  /** Backend menerima tepat satu email. */
  email: string;
  password: string;
}

const hasControl = (s: string) => /\p{Cc}/u.test(s);
const text = (v: string, lo: number, hi: number) => {
  const n = [...v.trim()].length;
  return !hasControl(v) && n >= lo && n <= hi;
};

// Aturan sama dengan userAdminHandler.create di backend. Pesan kosong = valid.
export function validateUser(u: UserInput): Record<string, string> {
  const e: Record<string, string> = {};
  if (!text(u.firstName, 2, 50)) e.firstName = "Harus 2 sampai 50 karakter";
  if (!text(u.lastName, 2, 50)) e.lastName = "Harus 2 sampai 50 karakter";
  if (!text(u.username, 2, 50)) e.username = "Harus 2 sampai 50 karakter";
  if (!/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(u.email.trim()) || u.email.trim().length > 254) e.email = "Format email tidak valid";
  const n = [...u.password].length;
  if (n < 8 || n > 50) e.password = "Harus 8 sampai 50 karakter";
  return e;
}
