import assert from 'node:assert/strict';
import test from 'node:test';
import { calculateStatistics, ValidationError } from '../src/statistics.js';

test('aggregates every entry of both matrices, including zeros', () => {
  assert.deepEqual(calculateStatistics({ q: [[1, 0], [0, 1]], r: [[2, 3], [0, 4]] }), {
    max: 4, min: 0, average: 11 / 8, sum: 11,
    hasDiagonalMatrix: true, diagonalMatrices: { q: true, r: false },
  });
});

test('handles negative numbers and rectangular matrices', () => {
  const result = calculateStatistics({ q: [[-5, -2]], r: [[-3], [-4]] });
  assert.equal(result.max, -2);
  assert.equal(result.min, -5);
  assert.equal(result.sum, -14);
  assert.equal(result.average, -3.5);
  assert.equal(result.hasDiagonalMatrix, false);
});

test('diagonal detection tolerates numerical noise but requires a square matrix', () => {
  const result = calculateStatistics({ q: [[1, 1e-12], [-1e-12, 2]], r: [[1, 0, 0], [0, 2, 0]] });
  assert.deepEqual(result.diagonalMatrices, { q: true, r: false });
  assert.equal(calculateStatistics({ q: [[1, 1e-8], [0, 1]], r: [[1, 2]] }).hasDiagonalMatrix, false);
});

test('zero matrix and 1x1 matrix are diagonal', () => {
  assert.deepEqual(calculateStatistics({ q: [[0, 0], [0, 0]], r: [[-3]] }).diagonalMatrices,
    { q: true, r: true });
});

test('preserves small terms in a sum with cancellation', () => {
  assert.equal(calculateStatistics({ q: [[1e16, 1, -1e16]], r: [[0]] }).sum, 1);
});

for (const invalid of [null, [], [[]], [[1], [2, 3]], [[null]], [['1']], [[true]], [[Infinity]], [[NaN]], [[1e103]], Array.from({ length: 101 }, () => [1]), [Array(101).fill(1)]]) {
  test(`rejects invalid matrix: ${JSON.stringify(invalid)?.slice(0, 60)}`, () => {
    assert.throws(() => calculateStatistics({ q: invalid, r: [[1]] }), ValidationError);
    assert.throws(() => calculateStatistics({ q: [[1]], r: invalid }), ValidationError);
  });
}

test('requires both matrices', () => {
  assert.throws(() => calculateStatistics({}), ValidationError);
  assert.throws(() => calculateStatistics(null), ValidationError);
});
