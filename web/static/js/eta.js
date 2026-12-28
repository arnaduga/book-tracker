// Estimate of the time left in a job made of many similar steps (pure, tested in eta.test.mjs).

/**
 * Tracks how long the steps take. `done()` is called each time a step ends; `remaining(n)` gives the seconds that the
 * n steps left should take, or null while there is not enough to tell. Recent steps weigh more than old ones, since a
 * run often speeds up or slows down (a source answers faster, a throttle starts).
 */
export function createEta(now = () => Date.now(), minSteps = 2) {
  let last = now();
  const durations = [];
  return {
    done() {
      const t = now();
      durations.push((t - last) / 1000);
      last = t;
    },
    remaining(n) {
      if (durations.length < minSteps) return null;
      const recent = durations.slice(-8);
      const avg = recent.reduce((s, d) => s + d, 0) / recent.length;
      return avg * n;
    },
  };
}

/** Rounds a number of seconds the way people say it: to 5 s under 2 minutes, to the minute above. */
export function roundEta(seconds) {
  if (seconds < 5) return 5;
  if (seconds < 120) return Math.ceil(seconds / 5) * 5;
  return Math.ceil(seconds / 60) * 60;
}
