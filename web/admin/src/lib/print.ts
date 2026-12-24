export const MAX_PRINT = 20;

/** "11,12" → [11, 12]: angka positif unik, paling banyak 20. */
export const parseIds = (q: string | null): number[] =>
  [...new Set((q ?? "").split(",").map(Number).filter((n) => Number.isInteger(n) && n > 0))].slice(0, MAX_PRINT);
