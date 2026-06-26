package main

import (
	"math"
	"testing"
)

func TestPerformQR(t *testing.T) {
	// Matriz de prueba
	matrix := [][]float64{
		{12, -51, 4},
		{6, 167, -68},
		{-4, 24, -41},
	}

	q, r, err := performQR(matrix)
	if err != nil {
		t.Fatalf("Error inesperado: %v", err)
	}

	// Verificamos dimensiones
	if len(q) != 3 || len(q[0]) != 3 {
		t.Errorf("Dimensiones de Q incorrectas")
	}
	if len(r) != 3 || len(r[0]) != 3 {
		t.Errorf("Dimensiones de R incorrectas")
	}

	// Verificamos que R sea triangular superior
	// (elementos debajo de la diagonal deben ser ~0)
	for i := 0; i < len(r); i++ {
		for j := 0; j < i; j++ {
			if math.Abs(r[i][j]) > 1e-9 {
				t.Errorf("R no es triangular superior en [%d][%d]: %f", i, j, r[i][j])
			}
		}
	}
}

func TestDotProduct(t *testing.T) {
	v1 := []float64{1, 2, 3}
	v2 := []float64{4, 5, 6}
	result := dotProduct(v1, v2)
	expected := 32.0 // 1*4 + 2*5 + 3*6 = 4 + 10 + 18 = 32

	if result != expected {
		t.Errorf("Producto escalar incorrecto, esperado %f, obtenido %f", expected, result)
	}
}
