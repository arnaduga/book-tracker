import test from 'node:test';
import assert from 'node:assert/strict';
import { createEta, roundEta } from './eta.js';

test('no estimate before enough steps, then recent steps weigh in', () => {
  let t = 0;
  const eta = createEta(() => t, 2);
  assert.equal(eta.remaining(10), null);
  t = 2000; eta.done();
  assert.equal(eta.remaining(10), null);
  t = 4000; eta.done(); // two steps of 2 s
  assert.equal(eta.remaining(10), 20);
  for (let i = 0; i < 8; i++) { t += 1000; eta.done(); } // then eight of 1 s: only the last eight count
  assert.equal(eta.remaining(10), 10);
  assert.equal(eta.remaining(0), 0);
});

test('seconds are rounded the way people say them', () => {
  assert.equal(roundEta(0.4), 5);
  assert.equal(roundEta(12), 15);
  assert.equal(roundEta(60), 60);
  assert.equal(roundEta(119), 120);
  assert.equal(roundEta(121), 180);
  assert.equal(roundEta(100 * 60), 6000);
});
