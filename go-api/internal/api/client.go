package api

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"reto-tecnico/go-api/internal/matrix"
)

type Statistics struct {
	Max               float64 `json:"max"`
	Min               float64 `json:"min"`
	Average           float64 `json:"average"`
	Sum               float64 `json:"sum"`
	HasDiagonalMatrix bool    `json:"hasDiagonalMatrix"`
	DiagonalMatrices  struct {
		Q bool `json:"q"`
		R bool `json:"r"`
	} `json:"diagonalMatrices"`
}

type StatisticsClient struct {
	URL  string
	HTTP *http.Client
}

func (client StatisticsClient) Calculate(result matrix.Result) (Statistics, error) {
	body, err := json.Marshal(result)
	if err != nil {
		return Statistics{}, err
	}
	response, err := client.HTTP.Post(client.URL+"/api/statistics", "application/json", bytes.NewReader(body))
	if err != nil {
		return Statistics{}, fmt.Errorf("statistics request: %w", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return Statistics{}, fmt.Errorf("statistics service returned status %d", response.StatusCode)
	}
	var stats Statistics
	if err := json.NewDecoder(io.LimitReader(response.Body, 64*1024)).Decode(&stats); err != nil {
		return Statistics{}, fmt.Errorf("invalid statistics response: %w", err)
	}
	return stats, nil
}
