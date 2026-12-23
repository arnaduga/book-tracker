import test from 'node:test';
import assert from 'node:assert/strict';
import { niceTicks } from './charts.js';

test('ticks are round numbers covering the max', () => {
  assert.deepEqual(niceTicks(1686), [0, 500, 1000, 1500, 2000]);
  assert.deepEqual(niceTicks(0), [0, 1]);
  assert.ok(niceTicks(83).at(-1) >= 83);
});

test('integer ticks never go fractional', () => {
  assert.deepEqual(niceTicks(2, true), [0, 1, 2]);
  assert.deepEqual(niceTicks(1, true), [0, 1]);
  assert.ok(niceTicks(7, true).every(Number.isInteger));
});
