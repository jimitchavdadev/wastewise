export function binStatusLabel(fillPct: number): 'OVERFLOW_RISK' | 'PICKUP_DUE' | 'NOMINAL' {
  if (fillPct >= 90) return 'OVERFLOW_RISK';
  if (fillPct >= 75) return 'PICKUP_DUE';
  return 'NOMINAL';
}
