import assert from 'node:assert/strict';

const goURL = process.env.GO_API_URL ?? 'http://localhost:8080';
const nodeURL = process.env.STATS_API_URL ?? 'http://localhost:3000';
const post = (url, body) => fetch(url, {
  method: 'POST',
  headers: { 'Content-Type': 'application/json' },
  body: JSON.stringify(body),
  signal: AbortSignal.timeout(10_000),
});
const close = (actual, expected) => {
  assert.ok(Math.abs(actual - expected) <= 1e-9 * Math.max(1, Math.abs(expected)),
    `Expected ${expected}, received ${actual}`);
};

for (const url of [goURL, nodeURL]) {
  const health = await fetch(`${url}/health`, { signal: AbortSignal.timeout(5000) });
  assert.equal(health.status, 200);
}

const matrices = [
  [[12, -51, 4], [6, 167, -68], [-4, 24, -41]],
  [[1, 2], [3, 4], [5, 6]],
  [[1, 2, 3], [4, 5, 6]],
  [[1, 2], [2, 4]],
  [[0, 0, 1], [0, 0, 2]],
  [[0, 0], [0, 0]],
  [[-7]],
  [[1, 2, 3]],
  [[1], [2], [3]],
];
for (const matrix of matrices) {
  const response = await post(`${goURL}/api/qr`, { matrix });
  assert.equal(response.status, 200);
  const { q, r, statistics } = await response.json();
  const rows = matrix.length;
  assert.equal(q.length, rows);
  assert.ok(q.every(row => row.length === rows));
  assert.equal(r.length, rows);
  assert.ok(r.every(row => row.length === matrix[0].length));
  for (let i = 0; i < rows; i++) {
    for (let j = 0; j < matrix[0].length; j++) {
      close(q[i].reduce((sum, value, k) => sum + value * r[k][j], 0), matrix[i][j]);
      if (i > j) close(r[i][j], 0);
    }
    for (let j = 0; j < rows; j++) {
      close(q.reduce((sum, row) => sum + row[i] * row[j], 0), i === j ? 1 : 0);
    }
  }
  const values = [...q.flat(), ...r.flat()];
  const sum = values.reduce((total, value) => total + value, 0);
  close(statistics.sum, sum);
  close(statistics.average, sum / values.length);
  close(statistics.max, Math.max(...values));
  close(statistics.min, Math.min(...values));
  const diagonal = m => m.length === m[0].length && m.every((row, i) =>
    row.every((value, j) => i === j || Math.abs(value) <= 1e-10));
  assert.deepEqual(statistics.diagonalMatrices, { q: diagonal(q), r: diagonal(r) });
  assert.equal(statistics.hasDiagonalMatrix, diagonal(q) || diagonal(r));
  const direct = await post(`${nodeURL}/api/statistics`, { q, r });
  assert.equal(direct.status, 200);
  assert.deepEqual(await direct.json(), statistics);
}
for (const matrix of [[], [[null]], [[1], [2, 3]]]) {
  assert.equal((await post(`${goURL}/api/qr`, { matrix })).status, 400);
}
console.log(`Integration passed: ${matrices.length} matrices, both real APIs, and invalid inputs.`);
