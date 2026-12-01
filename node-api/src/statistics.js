const MAX_DIMENSION = 100;
// QR puede aumentar la magnitud de un valor hasta la raíz cuadrada del número de filas.
const MAX_ABSOLUTE_VALUE = 1e102;
const DIAGONAL_TOLERANCE = 1e-10;

export class ValidationError extends Error {}

function validateMatrix(matrix, name) {
  if (!Array.isArray(matrix) || matrix.length === 0 || matrix.length > MAX_DIMENSION) {
    throw new ValidationError(`${name} must have between 1 and ${MAX_DIMENSION} rows`);
  }
  const columns = matrix[0]?.length;
  if (!Number.isInteger(columns) || columns < 1 || columns > MAX_DIMENSION) {
    throw new ValidationError(`${name} must have between 1 and ${MAX_DIMENSION} columns`);
  }
  for (const row of matrix) {
    if (!Array.isArray(row) || row.length !== columns) {
      throw new ValidationError(`${name} must be rectangular`);
    }
    for (const value of row) {
      if (typeof value !== 'number' || !Number.isFinite(value) || Math.abs(value) > MAX_ABSOLUTE_VALUE) {
        throw new ValidationError(`${name} values must be finite numbers with absolute value <= 1e102`);
      }
    }
  }
}

function isDiagonal(matrix) {
  if (matrix.length !== matrix[0].length) return false;
  return matrix.every((row, i) =>
    row.every((value, j) => i === j || Math.abs(value) <= DIAGONAL_TOLERANCE),
  );
}

export function calculateStatistics(input) {
  const { q, r } = input ?? {};
  validateMatrix(q, 'q');
  validateMatrix(r, 'r');

  let max = -Infinity;
  let min = Infinity;
  let sum = 0;
  let correction = 0;
  let count = 0;

  for (const matrix of [q, r]) {
    for (const row of matrix) {
      for (const value of row) {
        max = Math.max(max, value);
        min = Math.min(min, value);
        // La suma compensada conserva los términos pequeños cuando las magnitudes difieren.
        const next = sum + value;
        correction += Math.abs(sum) >= Math.abs(value)
          ? (sum - next) + value
          : (value - next) + sum;
        sum = next;
        count += 1;
      }
    }
  }
  sum += correction;
  const diagonalMatrices = { q: isDiagonal(q), r: isDiagonal(r) };
  return {
    max,
    min,
    average: sum / count,
    sum,
    hasDiagonalMatrix: diagonalMatrices.q || diagonalMatrices.r,
    diagonalMatrices,
  };
}
