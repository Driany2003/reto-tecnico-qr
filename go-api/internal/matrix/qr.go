package matrix

import (
	"fmt"
	"math"

	"gonum.org/v1/gonum/mat"
)

const MaxDimension = 100
const MaxAbsoluteValue = 1e100

type Result struct {
	Q [][]float64 `json:"q"`
	R [][]float64 `json:"r"`
}

func Validate(values [][]float64) error {
	if len(values) == 0 || len(values) > MaxDimension {
		return fmt.Errorf("matrix must have between 1 and %d rows", MaxDimension)
	}
	columns := len(values[0])
	if columns == 0 || columns > MaxDimension {
		return fmt.Errorf("matrix must have between 1 and %d columns", MaxDimension)
	}
	for _, row := range values {
		if len(row) != columns {
			return fmt.Errorf("matrix must be rectangular")
		}
		for _, value := range row {
			if math.IsNaN(value) || math.IsInf(value, 0) || math.Abs(value) > MaxAbsoluteValue {
				return fmt.Errorf("matrix values must be finite and have absolute value <= 1e100")
			}
		}
	}
	return nil
}

// Factorize devuelve la descomposición QR completa: Q es m×m y R es m×n.
func Factorize(values [][]float64) (Result, error) {
	if err := Validate(values); err != nil {
		return Result{}, err
	}
	rows, columns := len(values), len(values[0])
	data := make([]float64, 0, rows*columns)
	for _, row := range values {
		data = append(data, row...)
	}
	a := mat.NewDense(rows, columns, data)
	var decomposition mat.QR
	// Gonum requiere m >= n. Para matrices anchas, se obtiene Q a partir de las
	// primeras m columnas y se proyectan todas las columnas de A sobre esa base.
	decomposition.Factorize(a.Slice(0, rows, 0, min(rows, columns)))
	var q, r mat.Dense
	decomposition.QTo(&q)
	if columns <= rows {
		decomposition.RTo(&r)
	} else {
		r.Mul(q.T(), a)
	}
	return Result{Q: toRows(&q), R: toRows(&r)}, nil
}

func toRows(value mat.Matrix) [][]float64 {
	rows, columns := value.Dims()
	result := make([][]float64, rows)
	for i := range result {
		result[i] = make([]float64, columns)
		for j := range result[i] {
			result[i][j] = value.At(i, j)
		}
	}
	return result
}
