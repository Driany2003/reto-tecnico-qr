package matrix

import (
	"math"
	"math/rand"
	"testing"

	"gonum.org/v1/gonum/mat"
)

func TestFactorize(t *testing.T) {
	cases := map[string][][]float64{
		"classic":              {{12, -51, 4}, {6, 167, -68}, {-4, 24, -41}},
		"tall":                 {{1, 2}, {3, 4}, {5, 6}},
		"wide":                 {{1, 2, 3}, {4, 5, 6}},
		"singular":             {{1, 2}, {2, 4}},
		"wide singular prefix": {{0, 0, 1}, {0, 0, 2}},
		"zero":                 {{0, 0}, {0, 0}, {0, 0}},
		"single":               {{-7}},
		"one row":              {{1, 2, 3}},
		"one column":           {{1}, {2}, {3}},
		"large":                {{1e100, -1e100}, {1e100, 1e100}},
		"tiny":                 {{1e-100, 2e-100}, {3e-100, 4e-100}},
	}
	for name, values := range cases {
		t.Run(name, func(t *testing.T) { assertQR(t, values) })
	}
}

func TestFactorizeRandomMatrices(t *testing.T) {
	random := rand.New(rand.NewSource(42))
	for rows := 1; rows <= 12; rows++ {
		for columns := 1; columns <= 12; columns++ {
			values := make([][]float64, rows)
			for i := range values {
				values[i] = make([]float64, columns)
				for j := range values[i] {
					values[i][j] = random.NormFloat64()
				}
			}
			assertQR(t, values)
		}
	}
}

func assertQR(t *testing.T, values [][]float64) {
	t.Helper()
	result, err := Factorize(values)
	if err != nil {
		t.Fatal(err)
	}
	rows, columns := len(values), len(values[0])
	if len(result.Q) != rows || len(result.Q[0]) != rows || len(result.R) != rows || len(result.R[0]) != columns {
		t.Fatal("unexpected Q or R dimensions")
	}
	q, r, a := dense(result.Q), dense(result.R), dense(values)
	var reconstructed, orthogonal mat.Dense
	reconstructed.Mul(q, r)
	orthogonal.Mul(q.T(), q)
	scale := mat.Norm(a, 2)
	if scale == 0 {
		scale = 1
	}
	for i := 0; i < rows; i++ {
		for j := 0; j < columns; j++ {
			if math.IsNaN(reconstructed.At(i, j)) || math.Abs(reconstructed.At(i, j)-a.At(i, j))/scale > 1e-12 {
				t.Fatalf("Q*R does not reconstruct A at (%d,%d)", i, j)
			}
			if i > j && math.Abs(r.At(i, j))/scale > 1e-12 {
				t.Fatal("R is not upper trapezoidal")
			}
		}
		for j := 0; j < rows; j++ {
			expected := 0.0
			if i == j {
				expected = 1
			}
			if math.IsNaN(orthogonal.At(i, j)) || math.Abs(orthogonal.At(i, j)-expected) > 1e-12 {
				t.Fatal("Q is not orthogonal")
			}
		}
	}
}

func dense(values [][]float64) *mat.Dense {
	data := make([]float64, 0)
	for _, row := range values {
		data = append(data, row...)
	}
	return mat.NewDense(len(values), len(values[0]), data)
}

func TestRejectsInvalidMatrices(t *testing.T) {
	for _, values := range [][][]float64{
		nil, {}, {{}}, {{1}, {2, 3}}, {{math.NaN()}}, {{math.Inf(1)}}, {{1e101}},
		make([][]float64, 101), {make([]float64, 101)},
	} {
		if _, err := Factorize(values); err == nil {
			t.Errorf("accepted invalid matrix: %v", values)
		}
	}
}
