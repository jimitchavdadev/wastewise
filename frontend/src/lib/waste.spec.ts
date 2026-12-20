import { describe, expect, it } from 'vitest';
import { binStatusLabel } from './waste';

describe('WasteWise Bin Thresholds', () => {
  it('classifies bin fill levels accurately', () => {
    expect(binStatusLabel(92)).toBe('OVERFLOW_RISK');
    expect(binStatusLabel(78)).toBe('PICKUP_DUE');
    expect(binStatusLabel(40)).toBe('NOMINAL');
  });
});
